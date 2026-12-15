#!/usr/bin/env python3
"""GitHub cache: List -> tree (TTL 60s) -> повторный List без запроса.

1. Mock GitHub API считает GET /git/trees/.
2. server_ro -port 8356 -storage-url github://owner/repo (GITHUB_API_BASE).
3. GET /api/files (List) -> tree #1.
4. GET /api/files?dir=docs (List) -> из кэша (tree не запрошен).
5. GET ?path=README.md (Get) -> tree не нужен.
6. POST (Save, server_rw) -> инвалидация -> следующий List -> tree #2.
"""
import sys, json, threading, urllib.request, urllib.error
from http.server import BaseHTTPRequestHandler, HTTPServer

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8355
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

TREE_HITS = {"n": 0}

class MockGitHub(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass
    def _json(self, code, obj):
        b = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)
    def do_GET(self):
        if "/git/trees/" in self.path:
            TREE_HITS["n"] += 1
            self._json(200, {"tree": [
                {"path": "README.md", "type": "blob", "size": 5},
                {"path": "docs", "type": "tree", "size": 0},
                {"path": "docs/a.md", "type": "blob", "size": 3},
            ]})
            return
        if "/contents/" in self.path:
            self._json(200, {"content": "aGVsbG8=", "encoding": "base64", "sha": "s1"})
            return
        self._json(404, {"message": "Not Found"})

    def do_PUT(self):
        n = int(self.headers.get("Content-Length", "0"))
        self.rfile.read(n)
        self._json(200, {"content": {"path": "new.md"}, "commit": {"sha": "abc"}})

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

code, body = req("/api/files")
expect(code == 200, "List #1 -> 200")
expect(TREE_HITS["n"] == 1, "tree запрошен 1 раз (сейчас %d)" % TREE_HITS["n"])

code, body = req("/api/files?dir=docs")
expect(code == 200, "List #2 (dir=docs) -> 200")
expect(TREE_HITS["n"] == 1, "List #2 из кэша — tree не запрошен (сейчас %d)" % TREE_HITS["n"])

code, body = req("/api/files?path=README.md")
expect(code == 200, "Get ?path=README.md -> 200")
expect(TREE_HITS["n"] == 1, "Get не трогает tree (сейчас %d)" % TREE_HITS["n"])

# Save (server_rw) -> инвалидация -> List -> tree #2
code, body = req("/api/files", "POST", {"path": "new.md", "content": "x", "requestId": "cache-1"})
expect(code == 200, "POST new.md -> 200 (got %d: %s)" % (code, body[:200]))

code, body = req("/api/files")
expect(code == 200, "List #3 после Save -> 200")
expect(TREE_HITS["n"] == 2, "после Save tree перезапрошен (сейчас %d)" % TREE_HITS["n"])

print("=== GITHUB_CACHE: ALL PASSED ===")
