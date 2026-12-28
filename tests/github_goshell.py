#!/usr/bin/env python3
"""GitHub: пример на самом x2v0/goshell (реальный API, сеть).

Требует: GITHUB_TOKEN (env, опционально — public repo работает и без),
server_ro на PORT+1 с -storage-url github://x2v0/goshell?branch=main.
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8346
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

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

code, body = req("/api/files")
expect(code == 200, "GET /api/files -> 200 (got %d)" % code)
entries = json.loads(body)
paths = [e["Path"] for e in entries]
expect("README.md" in paths, "README.md в списке x2v0/goshell: %r" % (paths[:10],))

code, body = req("/api/files?path=README.md")
expect(code == 200, "GET ?path=README.md -> 200 (got %d)" % code)
expect(b"goshell" in body, "README.md содержит 'goshell' (%d bytes)" % len(body))

code, body = req("/api/files?path=BUGS.txt")
expect(code == 200, "GET ?path=BUGS.txt -> 200")
expect(b"BUG-010" in body, "BUGS.txt содержит 'BUG-010'")

code, body = req("/api/files?path=no-such-file.md")
expect(code == 404, "GET ?path=no-such-file.md -> 404 (got %d)" % code)

code, body = req("/api/files", method="POST", data={"path": "x.md", "content": "x", "requestId": "gh-shell-1"})
expect(code == 405, "POST -> 405 (RO, got %d)" % code)

print("=== GITHUB_GOSHELL: ALL PASSED ===")
