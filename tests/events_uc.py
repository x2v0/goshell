#!/usr/bin/env python3
"""UC-2..UC-8: универсальные свойства Bus + /api/events."""
import sys, json, threading, time, urllib.request, urllib.error, http.client

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8341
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
        data=json.dumps({"path": path, "content": content, "requestId": rid}).encode(),
    )
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status

def sse_open(query):
    conn = http.client.HTTPConnection("127.0.0.1", PORT, timeout=10)
    conn.request("GET", "/api/events?" + query,
                 headers={"Authorization": "Bearer " + TOKEN, "Accept": "text/event-stream"})
    resp = conn.getresponse()
    return conn, resp

def sse_read_event(resp, timeout=5.0):
    """Читаем одно событие (до пустой строки). Возвращает (event, data)."""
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

# ================= UC-2: replay =================
print("=== UC-2: replay ===")
conn, resp = sse_open("topic=file&lastId=0")
expect(resp.status == 200, "UC-2: SSE open 200")
threading.Thread(target=lambda: (time.sleep(0.3), post_file("u2a.md", "a", "u2-1")), daemon=True).start()
ev, dt = sse_read_event(resp)
expect(ev == "file", "UC-2: got first event")
last_id = json.loads(dt)["id"] if dt else 0
conn.close()
# пока отключены — ещё 2 события
post_file("u2b.md", "b", "u2-2")
post_file("u2c.md", "c", "u2-3")
# переподключаемся с lastId
conn, resp = sse_open("topic=file&lastId=%d" % last_id)
got = []
for _ in range(2):
    ev, dt = sse_read_event(resp)
    if dt: got.append(json.loads(dt)["data"]["path"])
conn.close()
expect(got == ["u2b.md", "u2c.md"], "UC-2: replay 2 missed: %r" % (got,))

# ================= UC-3: topic filter =================
print("=== UC-3: topic filter ===")
conn, resp = sse_open("topic=log")
post_file("u3.md", "x", "u3-1")
# читаем с таймаутом — не должно быть file
got_ev = None
deadline = time.time() + 2.0
while time.time() < deadline:
    ev, dt = sse_read_event(resp, timeout=0.5)
    if ev: got_ev = ev; break
conn.close()
expect(got_ev is None, "UC-3: topic=log not receive file (got %r)" % got_ev)

# ================= UC-4: long-polling =================
print("=== UC-4: long-polling ===")
def lp_post_later():
    time.sleep(0.4)
    post_file("u4.md", "l", "u4-1")
threading.Thread(target=lp_post_later, daemon=True).start()
req = urllib.request.Request(BASE + "/api/events?topic=file&wait=3",
                             headers={"Authorization": "Bearer " + TOKEN})
t0 = time.time()
with urllib.request.urlopen(req, timeout=10) as r:
    code = r.status; body = r.read().decode()
dt_lp = time.time() - t0
expect(code == 200, "UC-4: long-poll 200 (got %d)" % code)
arr = json.loads(body)
expect(isinstance(arr, list) and len(arr) == 1 and arr[0]["data"]["path"] == "u4.md",
       "UC-4: long-poll event u4.md: %r" % (arr,))
expect(dt_lp < 2.5, "UC-4: woke on event (%.2fs)" % dt_lp)
# таймаут -> 204
req = urllib.request.Request(BASE + "/api/events?topic=file&wait=1&lastId=999999",
                             headers={"Authorization": "Bearer " + TOKEN})
try:
    with urllib.request.urlopen(req, timeout=10) as r:
        code = r.status; body = r.read().decode()
except urllib.error.HTTPError as e:
    code = e.code; body = e.read().decode()
expect(code == 204, "UC-4: long-poll timeout -> 204 (got %d)" % code)

# ================= UC-5: multi =================
print("=== UC-5: multi subscribers ===")
c1, r1 = sse_open("topic=file")
c2, r2 = sse_open("topic=file")
threading.Thread(target=lambda: (time.sleep(0.3), post_file("u5.md", "m", "u5-1")), daemon=True).start()
e1, d1 = sse_read_event(r1)
e2, d2 = sse_read_event(r2)
c1.close(); c2.close()
expect(e1 == "file" and d1 is not None, "UC-5: subscriber 1 got event")
expect(e2 == "file" and d2 is not None, "UC-5: subscriber 2 got event")

# ================= UC-6: slow client =================
print("=== UC-6: slow client not blocking ===")
cs, rs = sse_open("topic=file")   # не читаем
# 100 POST быстро, разные requestId
for i in range(100):
    post_file("u6-%d.md" % i, "s", "u6-%d" % i)
# сервер жив -> GET /api/options 200
req = urllib.request.Request(BASE + "/api/options",
                             headers={"Authorization": "Bearer " + TOKEN})
with urllib.request.urlopen(req, timeout=5) as r:
    expect(r.status == 200, "UC-6: server alive after 100 POST with slow client")
cs.close()

# ================= UC-7: auth/method =================
print("=== UC-7: auth/method ===")
# POST -> 405
req = urllib.request.Request(BASE + "/api/events", method="POST",
                             headers={"Authorization": "Bearer " + TOKEN})
try:
    with urllib.request.urlopen(req, timeout=5) as r:
        code = r.status
except urllib.error.HTTPError as e:
    code = e.code
expect(code == 405, "UC-7: POST /api/events -> 405 (got %d)" % code)
# без Bearer -> 401
try:
    with urllib.request.urlopen(BASE + "/api/events?topic=file", timeout=5) as r:
        code = r.status
except urllib.error.HTTPError as e:
    code = e.code
expect(code == 401, "UC-7: no Bearer -> 401 (got %d)" % code)
# ?token= -> 401
try:
    with urllib.request.urlopen(BASE + "/api/events?topic=file&token=" + TOKEN, timeout=5) as r:
        code = r.status
except urllib.error.HTTPError as e:
    code = e.code
expect(code == 401, "UC-7: query token -> 401 (got %d)" % code)

# ================= UC-8: ring lastId =================
print("=== UC-8: lastId edge ===")
conn, resp = sse_open("topic=file&lastId=999999")
# подключение ок, replay пуст -> событие не приходит само
ev, dt = sse_read_event(resp, timeout=1.0)
expect(ev is None, "UC-8: lastId=999999 -> no replay")
conn.close()
# lastId=abc -> 400
try:
    req = urllib.request.Request(BASE + "/api/events?topic=file&lastId=abc",
                                 headers={"Authorization": "Bearer " + TOKEN})
    with urllib.request.urlopen(req, timeout=5) as r:
        code = r.status
except urllib.error.HTTPError as e:
    code = e.code
expect(code == 400, "UC-8: lastId=abc -> 400 (got %d)" % code)

print("=== EVENTS_UC: ALL PASSED ===")
