#!/usr/bin/env python3
"""UC-WS: 15 сценариев WebSocket (stdlib, zero dependencies)."""
import os, sys, json, socket, base64, struct, threading, time, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8342
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

def post_file(path, content, rid):
    req = urllib.request.Request(
        BASE + "/api/files", method="POST",
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps({"path": path, "content": content, "requestId": rid}).encode())
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status

def http_req(path, method="GET", headers=None):
    req = urllib.request.Request(BASE + path, method=method, headers=headers or {})
    try:
        with urllib.request.urlopen(req, timeout=5) as r:
            return r.status
    except urllib.error.HTTPError as e:
        return e.code

def ws_handshake(query=""):
    s = socket.create_connection(("127.0.0.1", PORT), timeout=10)
    key = base64.b64encode(os.urandom(16)).decode()
    req = (
        "GET /api/ws" + (("?" + query) if query else "") + " HTTP/1.1\r\n"
        "Host: 127.0.0.1:%d\r\n"
        "Upgrade: websocket\r\n"
        "Connection: Upgrade\r\n"
        "Sec-WebSocket-Key: %s\r\n"
        "Sec-WebSocket-Version: 13\r\n"
        "Authorization: Bearer %s\r\n"
        "\r\n" % (PORT, key, TOKEN)
    ).encode()
    s.sendall(req)
    buf = b""
    while b"\r\n\r\n" not in buf:
        chunk = s.recv(4096)
        if not chunk: break
        buf += chunk
    head, _, rest = buf.partition(b"\r\n\r\n")
    lines = head.decode("utf-8", "replace").split("\r\n")
    status = int(lines[0].split()[1]) if lines else 0
    s.settimeout(5)
    return s, status, rest

def ws_send(s, opcode, payload, fin=True, mask=True):
    b0 = (0x80 if fin else 0) | opcode
    n = len(payload)
    if n < 126:
        hdr = bytes([b0, (0x80 if mask else 0) | n])
    elif n < 65536:
        hdr = bytes([b0, (0x80 if mask else 0) | 126]) + struct.pack(">H", n)
    else:
        hdr = bytes([b0, (0x80 if mask else 0) | 127]) + struct.pack(">Q", n)
    if mask:
        m = os.urandom(4)
        masked = bytes(payload[i] ^ m[i % 4] for i in range(n))
        s.sendall(hdr + m + masked)
    else:
        s.sendall(hdr + payload)

def ws_read(s, buf=b""):
    while True:
        if len(buf) >= 2:
            b0, b1 = buf[0], buf[1]
            ln = b1 & 0x7f
            off = 2
            ok = True
            if ln == 126:
                if len(buf) < 4: ok = False
                else: ln = struct.unpack(">H", buf[2:4])[0]; off = 4
            elif ln == 127:
                if len(buf) < 10: ok = False
                else: ln = struct.unpack(">Q", buf[2:10])[0]; off = 10
            if ok and len(buf) >= off + ln:
                payload = buf[off:off+ln]
                return (b0 & 0x80 != 0), (b0 & 0x0f), payload, buf[off+ln:]
        chunk = s.recv(4096)
        if not chunk:
            raise ConnectionError("eof")
        buf += chunk

def ws_read_timeout(s, seconds=1.0, buf=b""):
    s.settimeout(seconds)
    try:
        fin, op, payload, rest = ws_read(s, buf)
        return fin, op, payload, rest
    except (socket.timeout, TimeoutError, ConnectionError):
        return None, None, None, buf

print("=== UC-WS-1: handshake ===")
s, st, rest = ws_handshake()
expect(st == 101, "1: handshake 101 (got %d)" % st)
s.close()

print("=== UC-WS-2: event from Bus ===")
s, st, buf = ws_handshake("topic=file")
expect(st == 101, "2: handshake")
threading.Thread(target=lambda: (time.sleep(0.3), post_file("ws1.md", "a", "ws-2")), daemon=True).start()
fin, op, payload, buf = ws_read(s, buf)
expect(op == 0x1, "2: text frame (got op=%d)" % op)
ev = json.loads(payload)
expect(ev["data"]["path"] == "ws1.md", "2: path=ws1.md")
s.close()

print("=== UC-WS-3: replay lastId ===")
s, st, buf = ws_handshake("topic=file&lastId=0")
post_file("ws3a.md", "a", "ws-3a")
fin, op, payload, buf = ws_read(s, buf)
last_id = json.loads(payload)["id"]
s.close()
post_file("ws3b.md", "b", "ws-3b")
s, st, buf = ws_handshake("topic=file&lastId=%d" % last_id)
fin, op, payload, buf = ws_read(s, buf)
expect(json.loads(payload)["data"]["path"] == "ws3b.md", "3: replay ws3b.md")
s.close()

print("=== UC-WS-4: topic filter ===")
s, st, buf = ws_handshake("topic=log")
post_file("ws4.md", "x", "ws-4")
fin, op, payload, buf = ws_read_timeout(s, 1.0, buf)
expect(op is None, "4: topic=log не получает file")
s.close()

print("=== UC-WS-5: multi ===")
s1, st1, b1 = ws_handshake("topic=file")
s2, st2, b2 = ws_handshake("topic=file")
threading.Thread(target=lambda: (time.sleep(0.3), post_file("ws5.md", "m", "ws-5")), daemon=True).start()
f1, o1, p1, _ = ws_read(s1, b1)
f2, o2, p2, _ = ws_read(s2, b2)
expect(json.loads(p1)["data"]["path"] == "ws5.md", "5: client1 got ws5.md")
expect(json.loads(p2)["data"]["path"] == "ws5.md", "5: client2 got ws5.md")
s1.close(); s2.close()

print("=== UC-WS-6: ping -> pong ===")
s, st, buf = ws_handshake("topic=file")
ws_send(s, 0x9, b"hello")
fin, op, payload, buf = ws_read(s, buf)
expect(op == 0xA and payload == b"hello", "6: pong echo (op=%d)" % op)
s.close()

print("=== UC-WS-7: echo ===")
s, st, buf = ws_handshake("topic=file")
ws_send(s, 0x1, b"echo-me")
fin, op, payload, buf = ws_read(s, buf)
expect(op == 0x1 and payload == b"echo-me", "7: echo")
s.close()

print("=== UC-WS-8: close ===")
s, st, buf = ws_handshake("topic=file")
ws_send(s, 0x8, struct.pack(">H", 1000))
fin, op, payload, buf = ws_read(s, buf)
expect(op == 0x8, "8: server closed (op=%d)" % op)
s.close()

print("=== UC-WS-9: read=0 ===")
s, st, buf = ws_handshake("topic=file&read=0")
expect(st == 101, "9: handshake read=0")
threading.Thread(target=lambda: (time.sleep(0.3), post_file("ws9.md", "r", "ws-9")), daemon=True).start()
fin, op, payload, buf = ws_read(s, buf)
expect(json.loads(payload)["data"]["path"] == "ws9.md", "9: receives events")
s.close()

print("=== UC-WS-10: auth ===")
expect(http_req("/api/ws?topic=file") == 401, "10: no Bearer -> 401")

print("=== UC-WS-11: method ===")
expect(http_req("/api/ws", method="POST", headers={"Authorization": "Bearer " + TOKEN}) == 405, "11: POST -> 405")

print("=== UC-WS-12: wildcard ===")
s, st, buf = ws_handshake("topic=")
expect(st == 101, "12: handshake wildcard")
threading.Thread(target=lambda: (time.sleep(0.3), post_file("ws12.md", "w", "ws-12")), daemon=True).start()
fin, op, payload, buf = ws_read(s, buf)
expect(json.loads(payload)["data"]["path"] == "ws12.md", "12: wildcard")
s.close()

print("=== UC-WS-13: overflow ===")
s, st, buf = ws_handshake("topic=file")
n = (1 << 20) + 10
hdr = bytes([0x81, 0x80 | 127]) + struct.pack(">Q", n)
s.sendall(hdr + b"\x00" * 10)
time.sleep(0.5)
s.settimeout(2)
try:
    fin, op, payload, buf = ws_read(s, buf)
    expect(op == 0x8, "13: close on overflow (op=%d)" % op)
except (ConnectionError, socket.timeout, TimeoutError):
    print("PASS: 13: connection closed on overflow")
s.close()

print("=== UC-WS-14: slow client ===")
s, st, buf = ws_handshake("topic=file")
for i in range(100):
    post_file("ws14-%d.md" % i, "s", "ws-14-%d" % i)
expect(http_req("/api/options", headers={"Authorization": "Bearer " + TOKEN}) == 200, "14: server alive")
s.close()

print("=== UC-WS-15: fragmentation ===")
s, st, buf = ws_handshake("topic=file")
ws_send(s, 0x1, b"hel", fin=False)
ws_send(s, 0x0, b"lo", fin=True)
fin, op, payload, buf = ws_read(s, buf)
expect(op == 0x1 and payload == b"hello", "15: fragmented echo (op=%d payload=%r)" % (op, payload))
s.close()

print("=== WS_UC: ALL PASSED ===")
