#!/usr/bin/env python3
"""SSE /api/events: POST /api/files -> event: file с path.

1. Открыть GET /api/events (Bearer) -> text/event-stream.
2. В отдельном потоке POST /api/files (requestId).
3. Прочитать из потока event: file + data: {...}.
4. Проверить, что path == "sse.md".
"""
import sys, json, threading, urllib.request, urllib.error, http.client

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8340
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

def post_file(path, content, rid):
    req = urllib.request.Request(
        BASE + "/api/files",
        method="POST",
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps({"path": path, "content": content, "requestId": rid}).encode(),
    )
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status

# SSE: raw HTTP, читаем построчно
conn = http.client.HTTPConnection("127.0.0.1", PORT, timeout=10)
conn.request("GET", "/api/events?topic=file",
             headers={"Authorization": "Bearer " + TOKEN, "Accept": "text/event-stream"})
resp = conn.getresponse()
expect(resp.status == 200, "GET /api/events -> 200 (сейчас %d)" % resp.status)
ct = resp.getheader("Content-Type", "")
expect("text/event-stream" in ct, "Content-Type: text/event-stream (сейчас %r)" % ct)

# POST в отдельном потоке, пока читаем SSE
def do_post():
    import time; time.sleep(0.2)
    post_file("sse.md", "hello-sse", "sse-1")

t = threading.Thread(target=do_post, daemon=True)
t.start()

# Читаем до event: file (таймаут 5с)
event = None
data = None
for _ in range(50):
    line = resp.readline()
    if not line:
        break
    s = line.decode("utf-8", "replace").rstrip("\n")
    if s.startswith("event:"):
        event = s.split(":", 1)[1].strip()
    elif s.startswith("data:"):
        data = s.split(":", 1)[1].strip()
        if event == "file":
            break

conn.close()
t.join(timeout=2)

expect(event == "file", "получено event: file (сейчас %r)" % event)
expect(data is not None, "получено data:")
try:
    payload = json.loads(data) if data else None
except Exception as e:
    payload = None
    print("data parse error: %r (%s)" % (data, e))
expect(isinstance(payload, dict) and isinstance(payload.get("data"), dict) and payload["data"].get("path") == "sse.md",
       "data.path == 'sse.md' (сейчас %r)" % (payload,))

print("=== EVENTS_SSE: ALL PASSED ===")
