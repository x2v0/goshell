#!/usr/bin/env python3
"""GitHub Repository: mock API + server_ro -storage-url github://owner/repo.

1. Mock GitHub API на 127.0.0.1:8343 (tree + contents).
2. server_ro -port 8344 -storage-url github://owner/repo?branch=main (GITHUB_API_BASE).
3. GET /api/files -> список из tree.
4. GET /api/files?dir=docs -> фильтр.
5. POST /api/files -> 405 (RO).
"""
import sys, json, base64, threading, urllib.request, urllib.error
from http.server import BaseHTTPRequestHandler, HTTPServer

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8343
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

TREE = {
    "tree": [
        {"path": "README.md", "type": "blob", "size": 5},
        {"path": "docs", "type": "tree", "size": 0},
        {"path": "docs/a.md", "type": "blob", "size": 3},
        {"path": "main.go", "type": "blob", "size": 10},
    ]
}

CONTENTS = {
    "README.md": b"hello",
    "docs/a.md": b"abc",
    "main.go": b"package m\n",
}

class MockGitHub(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass
    def do_GET(self):
        if "/git/trees/" in self.path:
            body = json.dumps(TREE).encode()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
            return
        if "/contents/" in self.path:
            path = self.path.split("/contents/", 1)[1].split("?", 1)[0]
            if path in CONTENTS:
                data = CONTENTS[path]
                body = json.dumps({
                    "content": base64.b64encode(data).decode(),
                    "encoding": "base64",
                }).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)
                return
            self.send_response(404)
            self.end_headers()
            return
        self.send_response(404)
        self.end_headers()

def start_mock():
    srv = HTTPServer(("127.0.0.1", PORT), MockGitHub)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv

def req(path, method="GET", data=None):
    r = urllib.request.Request("http://127.0.0.1:%d" % (PORT + 1) + path, method=method,
                               headers={"Authorization": "Bearer " + TOKEN,
                                        "Content-Type": "application/json"},
                               data=json.dumps(data).encode() if data else None)
    try:
        with urllib.request.urlopen(r, timeout=10) as res:
            return res.status, res.read().decode()
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

start_mock()
# server_ro поднимается Makefile-целью на PORT+1 (8344) с GITHUB_API_BASE=http://127.0.0.1:PORT

code, body = req("/api/files")
expect(code == 200, "GET /api/files -> 200 (got %d)" % code)
entries = json.loads(body)
paths = sorted(e["Path"] for e in entries)
expect(paths == ["README.md", "docs", "main.go"], "root entries: %r" % (paths,))

code, body = req("/api/files?dir=docs")
expect(code == 200, "GET ?dir=docs -> 200")
entries = json.loads(body)
paths = sorted(e["Path"] for e in entries)
expect(paths == ["docs/a.md"], "docs entries: %r" % (paths,))

# --- Get (?path=) ---
code, body = req("/api/files?path=README.md")
expect(code == 200, "GET ?path=README.md -> 200 (got %d)" % code)
expect(body == "hello", "README.md content = hello (got %r)" % (body,))

code, body = req("/api/files?path=docs/a.md")
expect(code == 200, "GET ?path=docs/a.md -> 200")
expect(body == "abc", "docs/a.md content = abc")

code, body = req("/api/files?path=nope.md")
expect(code == 404, "GET ?path=nope.md -> 404 (got %d)" % code)

code, body = req("/api/files", method="POST", data={"path": "x.md", "content": "x", "requestId": "gh-1"})
expect(code == 405, "POST -> 405 (RO, got %d)" % code)

print("=== GITHUB_REPO: ALL PASSED ===")
