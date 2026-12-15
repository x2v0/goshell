#!/usr/bin/env python3
"""MCP shell_exec: whitelist, deny, cwd, timeout, destructiveHint.

1. server_rw на 8360 с -allow-shell (порт 8361).
2. tools/list -> shell_exec (с annotations.destructiveHint).
3. shell_exec echo hi -> exit 0, stdout "hi".
4. shell_exec go version -> exit 0, "go version".
5. shell_exec rm -rf / -> isError (denied).
6. shell_exec git push --force -> isError (denied).
7. shell_exec wget -> isError (not allowed).
8. shell_exec cwd=../../etc -> isError (outside root).
9. сервер без -allow-shell (8362) -> tools/list без shell_exec.
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8361
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
RPC = "http://127.0.0.1:%d/mcp" % PORT
NOALLOW_RPC = "http://127.0.0.1:%d/mcp" % (PORT + 1)

def rpc(url, method, params=None, req_id=1):
    body = {"jsonrpc": "2.0", "id": req_id, "method": method}
    if params is not None:
        body["params"] = params
    r = urllib.request.Request(url, method="POST",
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps(body).encode())
    try:
        with urllib.request.urlopen(r, timeout=30) as res:
            return res.status, json.loads(res.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()

def tool(name, args, req_id=1, url=RPC):
    code, resp = rpc(url, "tools/call", {"name": name, "arguments": args}, req_id)
    assert code == 200, (code, resp)
    return resp["result"]

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

# 1. tools/list -> shell_exec + destructiveHint
code, resp = rpc(RPC, "tools/list", req_id=1)
tools = resp["result"]["tools"]
names = [t["name"] for t in tools]
expect("shell_exec" in names, "tools/list: shell_exec есть (%r)" % (names,))
se = next(t for t in tools if t["name"] == "shell_exec")
expect(se.get("annotations", {}).get("destructiveHint") is True, "shell_exec: destructiveHint=true")

# 2. echo hi
r = tool("shell_exec", {"cmd": "echo", "args": ["hi"]}, 2)
expect(not r.get("isError"), "echo hi -> ok (not isError)")
res = json.loads(r["content"][0]["text"])
expect(res["exit_code"] == 0 and res["stdout"].strip() == "hi", "echo hi: stdout 'hi' (%r)" % (res,))

# 3. go version
r = tool("shell_exec", {"cmd": "go", "args": ["version"]}, 3)
expect(not r.get("isError"), "go version -> ok")
res = json.loads(r["content"][0]["text"])
expect(res["exit_code"] == 0 and "go version" in res["stdout"], "go version: %r" % (res["stdout"][:80],))

# 4. rm -> denied
r = tool("shell_exec", {"cmd": "rm", "args": ["-rf", "/"]}, 4)
expect(r.get("isError") is True, "rm -> isError")
expect("denied" in r["content"][0]["text"], "rm: denied (%r)" % (r["content"][0]["text"],))

# 5. git push --force -> denied
r = tool("shell_exec", {"cmd": "git", "args": ["push", "--force"]}, 5)
expect(r.get("isError") is True, "git push --force -> isError")
expect("denied" in r["content"][0]["text"], "git push --force: denied")

# 6. wget -> not allowed (не в whitelist)
r = tool("shell_exec", {"cmd": "wget", "args": ["http://x"]}, 6)
expect(r.get("isError") is True, "wget -> isError (not allowed)")
expect("not allowed" in r["content"][0]["text"], "wget: not allowed (%r)" % (r["content"][0]["text"],))

# 7. cwd outside root -> isError
r = tool("shell_exec", {"cmd": "echo", "args": ["x"], "cwd": "../../etc"}, 7)
expect(r.get("isError") is True, "cwd ../../etc -> isError")
expect("outside root" in r["content"][0]["text"], "cwd: outside root")

# 8. без -allow-shell -> shell_exec нет
code, resp = rpc(NOALLOW_RPC, "tools/list", req_id=8)
names2 = [t["name"] for t in resp["result"]["tools"]]
expect("shell_exec" not in names2, "без -allow-shell: shell_exec нет (%r)" % (names2,))

print("=== MCP_SHELL: ALL PASSED ===")
