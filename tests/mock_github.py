#!/usr/bin/env python3
"""mock_github: minimal GitHub REST mock (port 8373).

Endpoints:
  POST /user/repos                -> 201 {"name": "my-apk"}
  POST /repos/*/releases          -> 201 {"tag_name": "v0.1.0"}
  GET  /repos/*/releases          -> 200 [{"tag_name": "v0.1.0"}]
"""
import json
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8373

RELEASES = []

class Handler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass  # quiet

    def _send(self, code, obj):
        body = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0") or "0")
        raw = self.rfile.read(n) if n else b"{}"
        try:
            req = json.loads(raw.decode() or "{}")
        except Exception:
            req = {}
        if self.path == "/user/repos":
            self._send(201, {"id": 1, "name": req.get("name", "my-apk"),
                             "full_name": "owner/" + req.get("name", "my-apk")})
            return
        if self.path.startswith("/repos/") and self.path.endswith("/releases"):
            rel = {"id": len(RELEASES) + 1,
                   "tag_name": req.get("tag_name", "v0.1.0"),
                   "name": req.get("name", req.get("tag_name", "v0.1.0"))}
            RELEASES.append(rel)
            self._send(201, rel)
            return
        self._send(404, {"message": "not found", "path": self.path})

    def do_GET(self):
        if self.path.startswith("/repos/") and self.path.endswith("/releases"):
            self._send(200, RELEASES)
            return
        self._send(404, {"message": "not found", "path": self.path})

def main():
    srv = ThreadingHTTPServer(("127.0.0.1", PORT), Handler)
    print("mock_github: listening on 127.0.0.1:%d" % PORT, flush=True)
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        srv.server_close()

if __name__ == "__main__":
    main()
