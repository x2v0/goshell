#!/usr/bin/env python3
"""GitHub real write: Save -> commit в ветку goshell-test (main не трогаем).

Требует: GITHUB_TOKEN (env), ветка goshell-test существует.
server_rw на PORT с -storage-url github://x2v0/goshell?branch=goshell-test.
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8354
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT
RID = "gh-real-%d" % (int(__import__("time").time()))

def req(path, method="GET", data=None):
    r = urllib.request.Request(BASE + path, method=method,
                               headers={"Authorization": "Bearer " + TOKEN,
                                        "Content-Type": "application/json"},
                               data=json.dumps(data).encode() if data else None)
    try:
        with urllib.request.urlopen(r, timeout=45) as res:
            return res.status, res.read()
    except urllib.error.HTTPError as e:
        return e.code, e.read()

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

content = "goshell github real write test\n" + RID + "\n"

code, body = req("/api/files", method="POST",
                 data={"path": "GITHUB_WRITE_TEST.md", "content": content, "requestId": RID})
expect(code == 200, "POST GITHUB_WRITE_TEST.md -> 200 (got %d: %s)" % (code, body[:200]))

code, body = req("/api/files?path=GITHUB_WRITE_TEST.md")
expect(code == 200, "GET ?path=GITHUB_WRITE_TEST.md -> 200 (got %d)" % code)
expect(body.decode("utf-8", "replace") == content,
       "content совпадает (%d bytes)" % len(body))

print("=== GITHUB_REAL_WRITE: ALL PASSED (branch=goshell-test, rid=%s) ===" % RID)
