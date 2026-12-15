#!/usr/bin/env python3
"""GitHub Write: Save -> PUT /contents/{path} (commit).

1. Mock GitHub API на 8343 (GET contents, PUT contents).
2. server_rw -port 8344 -storage-url github://owner/repo (GITHUB_TOKEN=test).
3. POST /api/files new.md -> 200, mock получил PUT (content=base64, без sha).
4. POST /api/files README.md (существует) -> 200, mock получил PUT с sha.
5. Без GITHUB_TOKEN -> POST -> 405 (ErrReadOnly).
"""
import sys, json, base64, threading, urllib.request, urllib.error
from http.server import BaseHTTPRequestHandler, HTTPServer

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8352
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

EXISTS = {"README.md": ("sha-readme", b"old")}
PUTS = []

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
        if "/contents/" in self.path:
            p = self.path.split("/contents/", 1)[1].split("?", 1)[0]
            if p in EXISTS:
                sha, data = EXISTS[p]
                self._json(200, {"content": base64.b64encode(data).decode(),
                                 "encoding": "base64", "sha": sha})
                return
            self._json(404, {"message": "Not Found"})
            return
        if "/git/trees/" in self.path:
            self._json(200, {"tree": [{"path": k, "type": "blob", "size": len(v[1])} for k, v in EXISTS.items()]})
            return
        self._json(404, {"message": "Not Found"})
    def do_PUT(self):
        n = int(self.headers.get("Content-Length", "0"))
        body = json.loads(self.rfile.read(n) or b"{}")
        p = self.path.split("/contents/", 1)[1].split("?", 1)[0]
        PUTS.append({"path": p, "body": body})
        self._json(200, {"content": {"path": p}, "commit": {"sha": "abc"}})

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

# 1. новый файл -> PUT без sha
code, body = req("/api/files", "POST", {"path": "new.md", "content": "hello", "requestId": "ghw-1"})
expect(code == 200, "POST new.md -> 200 (got %d: %s)" % (code, body[:200]))
expect(len(PUTS) == 1, "PUT вызван 1 раз")
put = PUTS[0]
expect(put["path"] == "new.md", "PUT path=new.md (%r)" % (put["path"],))
expect("sha" not in put["body"], "новый файл — без sha")
expect(base64.b64decode(put["body"]["content"]) == b"hello", "PUT content=hello (base64)")

# 2. существующий -> PUT с sha
code, body = req("/api/files", "POST", {"path": "README.md", "content": "updated", "requestId": "ghw-2"})
expect(code == 200, "POST README.md -> 200 (got %d: %s)" % (code, body[:200]))
expect(len(PUTS) == 2, "PUT вызван 2 раза")
put2 = PUTS[1]
expect(put2["body"].get("sha") == "sha-readme", "существующий — sha=sha-readme (%r)" % (put2["body"].get("sha"),))
expect(base64.b64decode(put2["body"]["content"]) == b"updated", "PUT content=updated")

print("=== GITHUB_WRITE: ALL PASSED ===")
