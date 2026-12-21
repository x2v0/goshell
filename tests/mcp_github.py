#!/usr/bin/env python3
"""MCP GitHub: ghRepos (2 repo) + gh_* (list/read/write).

1. Mock GitHub API на 8358 (tree, contents, PUT) — считает запросы.
2. server_rw -port 8359 -gh owner/repo1,owner/repo2 (GITHUB_API_BASE).
3. tools/list -> 13 инструментов (file_* + gh_*).
4. gh_list без repo -> isError «repo required» (2 repo).
5. gh_list repo=owner/repo1 -> tree.
6. gh_read repo=owner/repo2 path=README.md -> content.
7. gh_write repo=owner/repo1 (без requestId) -> PUT.
8. gh_write repo=owner/repo1 (с requestId) -> idempotent replay.
"""
import sys, json, base64, threading, urllib.request, urllib.error
from http.server import BaseHTTPRequestHandler, HTTPServer

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8358
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT
RPC = "http://127.0.0.1:%d/mcp" % (PORT + 1)

TREE = {"tree": [
    {"path": "README.md", "type": "blob", "size": 5},
    {"path": "docs", "type": "tree", "size": 0},
    {"path": "docs/a.md", "type": "blob", "size": 3},
]}
CONTENTS = {"README.md": b"hello", "docs/a.md": b"abc"}
PUTS = []
DELETES = []

class MockGitHub(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass
    def _json(self, code, obj):
        b = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.send_header("X-RateLimit-Remaining", "4999")
        self.send_header("X-RateLimit-Reset", "1797369000")
        self.end_headers()
        self.wfile.write(b)
    def do_GET(self):
        # --- Releases / Commits / Branches / Git refs ---
        if "/releases/" in self.path:
            self._json(200, {"id": 1, "tag_name": "v1.0.0", "name": "Release 1", "body": "b", "draft": False, "html_url": "u1"})
            return
        if "/releases" in self.path:
            self._json(200, [{"id": 1, "tag_name": "v1.0.0", "name": "Release 1", "body": "b", "draft": False, "html_url": "u1"}])
            return
        if "/commits/" in self.path:
            self._json(200, {"sha": "abc123", "commit": {"message": "init", "author": {"name": "x", "date": "2026-01-01"}}, "html_url": "u2"})
            return
        if "/commits" in self.path:
            self._json(200, [{"sha": "abc123", "commit": {"message": "init", "author": {"name": "x", "date": "2026-01-01"}}, "html_url": "u2"}])
            return
        if "/branches" in self.path:
            self._json(200, [{"name": "main", "commit": {"sha": "abc"}, "protected": True}])
            return
        if "/git/ref/heads/" in self.path:
            self._json(200, {"object": {"sha": "abc"}})
            return
        # --- Tree / Contents ---
        if "/git/trees/" in self.path:
            self._json(200, TREE); return
        if "/contents/" in self.path:
            p = self.path.split("/contents/", 1)[1].split("?", 1)[0]
            if p in CONTENTS:
                self._json(200, {"content": base64.b64encode(CONTENTS[p]).decode(),
                                 "encoding": "base64", "sha": "s-" + p})
                return
            self._json(404, {"message": "Not Found"}); return
        # --- Issues / Pulls / Search ---
        if "/issues" in self.path:
            self._json(200, [{"number": 1, "title": "bug", "state": "open", "body": "b", "html_url": "u1"}])
            return
        if "/pulls" in self.path:
            self._json(200, [{"number": 2, "title": "pr", "state": "open", "html_url": "u2"}])
            return
        if "/search/code" in self.path:
            self._json(200, {"total_count": 1, "items": [{"name": "main.go", "path": "main.go", "html_url": "u3"}]})
            return
        # --- default_branch (fallback, в конце) ---
        if "/repos/" in self.path:
            self._json(200, {"default_branch": "main"}); return
        self._json(404, {"message": "Not Found"})
    def do_POST(self):
        n = int(self.headers.get("Content-Length", "0"))
        body = json.loads(self.rfile.read(n) or b"{}")
        if "/releases" in self.path:
            self._json(201, {"id": 2, "tag_name": body.get("tag_name", ""), "name": body.get("name", ""), "body": body.get("body", ""), "draft": False, "html_url": "u4"})
            return
        if "/git/refs" in self.path:
            self._json(201, {"ref": body.get("ref", ""), "object": {"sha": body.get("sha", "")}})
            return
        if "/issues" in self.path:
            self._json(201, {"number": 10, "title": body.get("title", ""), "state": "open", "body": body.get("body", ""), "html_url": "u10"})
            return
        if "/pulls" in self.path:
            self._json(201, {"number": 20, "title": body.get("title", ""), "state": "open", "html_url": "u20"})
            return
        if "/graphql" in self.path:
            self._json(200, {"data": {"viewer": {"login": "x2v0"}}})
            return
        self._json(404, {"message": "Not Found"})
    def do_PUT(self):
        n = int(self.headers.get("Content-Length", "0"))
        body = json.loads(self.rfile.read(n) or b"{}")
        PUTS.append({"path": self.path, "body": body})
        self._json(200, {"content": {"path": self.path}, "commit": {"sha": "abc"}})

    def do_DELETE(self):
        n = int(self.headers.get("Content-Length", "0"))
        body = json.loads(self.rfile.read(n) or b"{}")
        DELETES.append({"path": self.path, "body": body})
        self._json(200, {"content": None, "commit": {"sha": "del"}})

def start_mock():
    srv = HTTPServer(("127.0.0.1", PORT), MockGitHub)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv

def rpc(method, params=None, req_id=1):
    body = {"jsonrpc": "2.0", "id": req_id, "method": method}
    if params is not None:
        body["params"] = params
    r = urllib.request.Request(RPC, method="POST",
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps(body).encode())
    try:
        with urllib.request.urlopen(r, timeout=15) as res:
            return res.status, json.loads(res.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()

def tool(name, args, req_id=1):
    code, resp = rpc("tools/call", {"name": name, "arguments": args}, req_id)
    assert code == 200, (code, resp)
    return resp["result"]

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

start_mock()

# 1. tools/list -> 6
code, resp = rpc("tools/list", req_id=1)
names = [t["name"] for t in resp["result"]["tools"]]
expect(len(names) == 26, "tools/list: 26 инструментов (%r)" % (names,))
expect("gh_list" in names and "gh_read" in names and "gh_write" in names,
       "tools/list: gh_* (list/read/write) есть")

# 2. gh_list без repo -> isError (2 repo)
r = tool("gh_list", {}, 2)
expect(r.get("isError") is True, "gh_list без repo -> isError")
expect("repo required" in r["content"][0]["text"], "repo required: %r" % (r["content"][0]["text"],))

# 3. gh_list repo=owner/repo1
r = tool("gh_list", {"repo": "owner/repo1"}, 3)
expect(not r.get("isError"), "gh_list repo=owner/repo1 -> ok")
entries = json.loads(r["content"][0]["text"])
paths = sorted(e["Path"] for e in entries)
expect(paths == ["README.md", "docs"], "repo1 entries: %r" % (paths,))

# 4. gh_read repo=owner/repo2 path=README.md
r = tool("gh_read", {"repo": "owner/repo2", "path": "README.md"}, 4)
expect(r["content"][0]["text"] == "hello", "gh_read repo2 README.md = hello")

# 5. gh_write repo=owner/repo1 (без requestId)
r = tool("gh_write", {"repo": "owner/repo1", "path": "new.md", "content": "hi"}, 5)
expect(r["content"][0]["text"] == "ok", "gh_write ok")
expect(len(PUTS) == 1, "PUT вызван 1 раз")

# 6. gh_write с requestId -> idempotent replay
r = tool("gh_write", {"repo": "owner/repo1", "path": "new.md", "content": "hi", "requestId": "ghm-1"}, 6)
expect(r["content"][0]["text"] == "ok", "gh_write requestId ok")
r = tool("gh_write", {"repo": "owner/repo1", "path": "new.md", "content": "hi", "requestId": "ghm-1"}, 7)
expect("idempotent replay" in r["content"][0]["text"], "gh_write replay -> idempotent")
expect(len(PUTS) == 2, "PUT вызван 2 раза (replay не PUT)")

# --- gh_* (issue/pr/search/graphql/raw) ---
expect("gh_issue_list" in names and "gh_pr_list" in names and "gh_search_code" in names
       and "gh_graphql" in names and "gh_raw" in names, "tools/list: gh_* есть")

r = tool("gh_issue_list", {"repo": "owner/repo1"}, 8)
expect(not r.get("isError"), "gh_issue_list -> ok")
issues = json.loads(r["content"][0]["text"])
expect(issues[0]["number"] == 1 and issues[0]["title"] == "bug", "gh_issue_list: issue #1 bug")

r = tool("gh_issue_create", {"repo": "owner/repo1", "title": "new bug", "body": "desc"}, 9)
expect(not r.get("isError"), "gh_issue_create -> ok")
is_ = json.loads(r["content"][0]["text"])
expect(is_["title"] == "new bug", "gh_issue_create: title")

r = tool("gh_pr_list", {"repo": "owner/repo2"}, 10)
expect(not r.get("isError"), "gh_pr_list -> ok")
prs = json.loads(r["content"][0]["text"])
expect(prs[0]["number"] == 2, "gh_pr_list: pr #2")

r = tool("gh_pr_create", {"repo": "owner/repo1", "title": "my pr", "head": "feat", "base": "main"}, 11)
expect(not r.get("isError"), "gh_pr_create -> ok")
pr = json.loads(r["content"][0]["text"])
expect(pr["title"] == "my pr", "gh_pr_create: title")

r = tool("gh_search_code", {"repo": "owner/repo1", "q": "func main"}, 12)
expect(not r.get("isError"), "gh_search_code -> ok")
sr = json.loads(r["content"][0]["text"])
expect(sr["total_count"] == 1 and sr["items"][0]["name"] == "main.go", "gh_search_code: main.go")

r = tool("gh_graphql", {"repo": "owner/repo1", "query": "{ viewer { login } }"}, 13)
expect(not r.get("isError"), "gh_graphql -> ok")
expect("x2v0" in r["content"][0]["text"], "gh_graphql: viewer x2v0")

r = tool("gh_raw", {"repo": "owner/repo1", "method": "GET", "path": "/repos/owner/repo1/issues"}, 14)
expect(not r.get("isError"), "gh_raw -> ok")
expect("bug" in r["content"][0]["text"], "gh_raw: issues body")

# --- gh_rate (rate-limit headers) ---
r = tool("gh_rate", {"repo": "owner/repo1"}, 15)
expect(not r.get("isError"), "gh_rate -> ok")
rl = json.loads(r["content"][0]["text"])
expect(rl.get("remaining") == 4999, "gh_rate: remaining=4999 (%r)" % (rl,))
expect("reset" in rl, "gh_rate: reset есть")

# --- GH-27: default_branch (без ?branch= -> GET /repos/owner/repo1) ---
expect("gh_rate" in names, "tools/list: gh_rate есть")

# --- gh_release/commit/branch/file_delete (+8 tools) ---
expect("gh_release_list" in names and "gh_commit_list" in names and "gh_branch_list" in names
       and "gh_file_delete" in names, "tools/list: gh_release/commit/branch/file_delete есть")

r = tool("gh_release_list", {"repo": "owner/repo1"}, 16)
expect(not r.get("isError"), "gh_release_list -> ok")
rels = json.loads(r["content"][0]["text"])
expect(rels[0]["tag_name"] == "v1.0.0", "gh_release_list: v1.0.0")

r = tool("gh_release_get", {"repo": "owner/repo1", "id": 1}, 17)
expect(not r.get("isError"), "gh_release_get -> ok")
rel = json.loads(r["content"][0]["text"])
expect(rel["tag_name"] == "v1.0.0", "gh_release_get: v1.0.0")

r = tool("gh_release_create", {"repo": "owner/repo1", "tag": "v2.0.0", "name": "Release 2"}, 18)
expect(not r.get("isError"), "gh_release_create -> ok")
rel = json.loads(r["content"][0]["text"])
expect(rel["tag_name"] == "v2.0.0", "gh_release_create: v2.0.0")

r = tool("gh_commit_list", {"repo": "owner/repo1"}, 19)
expect(not r.get("isError"), "gh_commit_list -> ok")
commits = json.loads(r["content"][0]["text"])
expect(commits[0]["sha"] == "abc123", "gh_commit_list: abc123")

r = tool("gh_commit_get", {"repo": "owner/repo1", "sha": "abc123"}, 20)
expect(not r.get("isError"), "gh_commit_get -> ok")
c = json.loads(r["content"][0]["text"])
expect(c.get("commit", {}).get("message") == "init", "gh_commit_get: commit.message=init")

r = tool("gh_branch_list", {"repo": "owner/repo1"}, 21)
expect(not r.get("isError"), "gh_branch_list -> ok")
branches = json.loads(r["content"][0]["text"])
expect(branches[0]["name"] == "main", "gh_branch_list: main")

r = tool("gh_branch_create", {"repo": "owner/repo1", "name": "feat"}, 22)
expect(not r.get("isError"), "gh_branch_create -> ok")
br = json.loads(r["content"][0]["text"])
expect(br["name"] == "feat", "gh_branch_create: feat")

r = tool("gh_file_delete", {"repo": "owner/repo1", "path": "README.md", "message": "rm"}, 23)
expect(not r.get("isError"), "gh_file_delete -> ok")
expect(r["content"][0]["text"] == "ok", "gh_file_delete: ok")
expect(len(DELETES) == 1, "DELETE вызван 1 раз")

print("=== MCP_GITHUB: ALL PASSED ===")
