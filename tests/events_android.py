#!/usr/bin/env python3
"""Android events via Bus: battery/network/theme/screen-lock/low-memory.

Requires server started with -poll-events -poll-interval 1s.
Checks:
- SSE /api/events?topic=android.battery -> event (percentage, charging)
- SSE /api/events?topic=android.network -> event (ssid, rssi)
- SSE /api/events?topic=android.theme -> event (theme)
- SSE /api/events?topic=android.screen-lock -> event (locked)
- SSE /api/events?topic=android.low-memory -> event (low)
- wildcard ?topic=android.* -> at least one event
"""
import sys, json, time, urllib.request, urllib.error, http.client

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8370
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

def sse_open(query):
    conn = http.client.HTTPConnection("127.0.0.1", PORT, timeout=15)
    conn.request("GET", "/api/events?" + query,
                 headers={"Authorization": "Bearer " + TOKEN, "Accept": "text/event-stream"})
    resp = conn.getresponse()
    return conn, resp

def sse_read_event(resp, timeout=8.0):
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

def recv_topic(topic, expect_key):
    conn, resp = sse_open("topic=" + topic)
    expect(resp.status == 200, "SSE %s -> 200" % topic)
    ev, dt = sse_read_event(resp, timeout=10.0)
    conn.close()
    expect(ev == topic, "SSE %s: got event %r" % (topic, ev))
    expect(dt is not None, "SSE %s: got data" % topic)
    obj = json.loads(dt)
    d = obj.get("data") or {}
    expect(expect_key in d, "SSE %s: data has %s (%r)" % (topic, expect_key, d))

# 1. battery
recv_topic("android.battery", "percentage")
# 2. network
recv_topic("android.network", "ssid")
# 3. theme
recv_topic("android.theme", "theme")
# 4. screen-lock
recv_topic("android.screen-lock", "locked")
# 5. low-memory
recv_topic("android.low-memory", "low")

# 6. global wildcard * (Bus: only global `*`, not prefix `android.*`)
conn, resp = sse_open("topic=*")
expect(resp.status == 200, "SSE * -> 200")
ev, dt = sse_read_event(resp, timeout=10.0)
conn.close()
expect(ev is not None and ev.startswith("android."), "SSE *: got android.* event %r" % (ev,))
expect(dt is not None, "SSE *: got data")
print("=== EVENTS_ANDROID: ALL PASSED ===")
