#!/usr/bin/env python3
"""MCP events: emit_event + wait_for_event (Bus, variant A: events[] + timed_out).

1. server_rw -port 8368 -token TOKEN.
2. tools/list -> emit_event, wait_for_event.
3. emit_event -> ok.
4. SSE /api/events?topic=file + emit_event -> SSE receives event.
5. wait_for_event(topic=file, timeout=3s) + background POST /api/files -> events[], timed_out=false.
6. wait_for_event(topic=nope, timeout=1s) -> events=[], timed_out=true.
7. wait_for_event(topic=file, lastId=0) replay -> events.
8. wait_for_event без topic (wildcard *) -> все события.
"""
import sys, json, threading, time, urllib.request, urllib.error, http.client

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8368
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT
RPC = BASE + "/mcp"

def rpc(method, params=None, req_id=1):
    body = {"jsonrpc": "2.0", "id": req_id, "method": method}
    if params is not None:
        body["params"] = params
    r = urllib.request.Request(RPC, method="POST",
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps(body).encode())
    try:
        with urllib.request.urlopen(r, timeout=30) as res:
            return res.status, json.loads(res.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()

def tool(name, args, req_id=1):
    code, resp = rpc("tools/call", {"name": name, "arguments": args}, req_id)
    assert code == 200, (code, resp)
    return resp["result"]

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

def post_file(path, content, rid):
    req = urllib.request.Request(
        BASE + "/api/files", method="POST",
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps({"path": path, "content": content, "requestId": rid}).encode(),
    )
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status

def sse_open(topic):
    conn = http.client.HTTPConnection("127.0.0.1", PORT, timeout=10)
    conn.request("GET", "/api/events?topic=" + topic,
                 headers={"Authorization": "Bearer " + TOKEN, "Accept": "text/event-stream"})
    resp = conn.getresponse()
    return conn, resp

def sse_read_event(resp, timeout=5.0):
    deadline = time.time() + timeout
    event = None
    data = None
    while time.time() < deadline:
        try:
            line = resp.readline()
        except (TimeoutError, OSError):
            break
        if not line:
            break
        s = line.decode("utf-8", "replace").rstrip("\n")
        if s == "":
            if event is not None:
                return event, data
            continue
        if s.startswith("event:"):
            event = s.split(":", 1)[1].strip()
        elif s.startswith("data:"):
            data = s.split(":", 1)[1].strip()
            if event is not None:
                return event, data
    return None, None

# 1. tools/list
code, resp = rpc("tools/list", req_id=1)
names = [t["name"] for t in resp["result"]["tools"]]
expect("emit_event" in names, "tools/list: emit_event есть (%r)" % (names,))
expect("wait_for_event" in names, "tools/list: wait_for_event есть")

# 2. emit_event
r = tool("emit_event", {"topic": "test", "data": {"x": 1}}, 2)
expect(not r.get("isError"), "emit_event -> ok")
ev = json.loads(r["content"][0]["text"])
expect(ev.get("id", 0) > 0, "emit_event: id > 0 (%r)" % (ev,))
expect(ev.get("topic") == "test", "emit_event: topic=test")
expect(ev.get("data") == {"x": 1}, "emit_event: data={x:1}")

# 3. SSE + emit_event
conn, resp = sse_open("file")
threading.Thread(target=lambda: (time.sleep(0.3), tool("emit_event", {"topic": "file", "data": {"path": "e1.md"}}, 3)), daemon=True).start()
ev, dt = sse_read_event(resp, timeout=5.0)
conn.close()
expect(ev == "file", "SSE got file event (ev=%r)" % (ev,))
expect(dt is not None and "e1.md" in dt, "SSE data contains e1.md")

# 4. wait_for_event(topic=file) + background POST /api/files
def bg_post():
    time.sleep(0.4)
    post_file("w1.md", "w", "w1-1")
threading.Thread(target=bg_post, daemon=True).start()
r = tool("wait_for_event", {"topic": "file", "timeout": "3s"}, 4)
expect(not r.get("isError"), "wait_for_event(file) -> ok")
res = json.loads(r["content"][0]["text"])
expect(isinstance(res.get("events"), list) and len(res["events"]) >= 1, "wait_for_event(file): events >= 1 (%r)" % (res,))
expect(res.get("timed_out") is False, "wait_for_event(file): timed_out=false")
# find w1.md
found = any("w1.md" in json.dumps(e) for e in res["events"])
expect(found, "wait_for_event(file): w1.md в events")

# 5. wait_for_event(topic=nope, timeout=1s) -> timed_out=true
r = tool("wait_for_event", {"topic": "nope", "timeout": "1s"}, 5)
expect(not r.get("isError"), "wait_for_event(nope) -> ok")
res = json.loads(r["content"][0]["text"])
expect(res.get("events") == [], "wait_for_event(nope): events=[] (%r)" % (res,))
expect(res.get("timed_out") is True, "wait_for_event(nope): timed_out=true")

# 6. replay via id (emit_event returns Event with id)
r = tool("emit_event", {"topic": "file", "data": {"path": "r1.md"}}, 6)
ev1 = json.loads(r["content"][0]["text"])
id1 = ev1["id"]
expect(id1 > 0, "emit_event r1: id1 > 0 (%d)" % id1)
r = tool("emit_event", {"topic": "file", "data": {"path": "r2.md"}}, 7)
ev2 = json.loads(r["content"][0]["text"])
id2 = ev2["id"]
expect(id2 > id1, "emit_event r2: id2 > id1 (%d > %d)" % (id2, id1))
r = tool("wait_for_event", {"topic": "file", "lastId": id1, "timeout": "1s"}, 8)
expect(not r.get("isError"), "wait_for_event(lastId=id1) -> ok")
res = json.loads(r["content"][0]["text"])
expect(any(e["id"] == id2 for e in res["events"]), "replay: id2 (%d) в events" % id2)
expect(not any(e["id"] == id1 for e in res["events"]), "replay: id1 (%d) НЕ в events" % id1)

# 7. wait_for_event без topic (wildcard *)
def bg_post2():
    time.sleep(0.4)
    tool("emit_event", {"topic": "custom", "data": {"k": "v"}}, 8)
threading.Thread(target=bg_post2, daemon=True).start()
r = tool("wait_for_event", {"timeout": "3s"}, 9)
expect(not r.get("isError"), "wait_for_event(*) -> ok")
res = json.loads(r["content"][0]["text"])
expect(isinstance(res.get("events"), list), "wait_for_event(*): events list")
expect(any(e.get("topic") == "custom" for e in res["events"]), "wait_for_event(*): custom topic event")

print("=== MCP_EVENTS: ALL PASSED ===")
