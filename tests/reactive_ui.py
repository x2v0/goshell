#!/usr/bin/env python3
"""reactive_ui: W-14 — app.js uses EventSource (SSE) for log/file; mock.js has FakeEventSource.

Checks:
- app.js contains EventSource(/api/events?topic=log)
- app.js contains EventSource(/api/events?topic=file)
- app.js does NOT contain setInterval(loadLogs
- mock.js contains FakeEventSource
- docs/demo/app.js and docs/demo/mock.js are in sync with ui/ (W-8 demo)
"""
import sys, os

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

app = open("app/go/cmd/server/ui/app.js", encoding="utf-8").read()
mock = open("app/go/cmd/server/ui/mock.js", encoding="utf-8").read()

expect("EventSource('/api/events?topic=log')" in app, "app.js: EventSource(topic=log)")
expect("EventSource('/api/events?topic=file')" in app, "app.js: EventSource(topic=file)")
expect("setInterval(loadLogs" not in app, "app.js: no setInterval(loadLogs)")
expect("FakeEventSource" in mock, "mock.js: FakeEventSource")
expect("window.EventSource = FakeEventSource" in mock, "mock.js: window.EventSource = FakeEventSource")

# docs/demo sync
demo_app = "docs/demo/app.js"
demo_mock = "docs/demo/mock.js"
expect(os.path.exists(demo_app), "docs/demo/app.js exists")
expect(os.path.exists(demo_mock), "docs/demo/mock.js exists")
a = open(demo_app, encoding="utf-8").read()
m = open(demo_mock, encoding="utf-8").read()
expect("EventSource('/api/events?topic=log')" in a, "docs/demo/app.js synced (EventSource log)")
expect("FakeEventSource" in m, "docs/demo/mock.js synced (FakeEventSource)")

print("=== REACTIVE_UI: ALL PASSED ===")
