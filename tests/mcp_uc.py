#!/usr/bin/env python3
"""MCP UC: POST /mcp (JSON-RPC 2.0, stateless 2026-07-28).

- server/discover -> protocolVersion, serverInfo, capabilities
- tools/list -> file_list, file_read, file_write
- tools/call file_list -> entries (JSON)
- tools/call file_read -> content
- tools/call file_read (nope) -> isError
- tools/call file_write (path, content, requestId) -> ok
- tools/call file_write (повтор requestId) -> idempotent replay
- GET /mcp -> 405
- без Bearer -> 401
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8357
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

def rpc(method, params=None, req_id=1, auth=True):
    body = {"jsonrpc": "2.0", "id": req_id, "method": method}
    if params is not None:
        body["params"] = params
    headers = {"Content-Type": "application/json"}
    if auth:
        headers["Authorization"] = "Bearer " + TOKEN
    r = urllib.request.Request(BASE + "/mcp", method="POST", headers=headers,
                               data=json.dumps(body).encode())
    try:
        with urllib.request.urlopen(r, timeout=10) as res:
            return res.status, json.loads(res.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

def tool(name, args, req_id=1):
    code, resp = rpc("tools/call", {"name": name, "arguments": args}, req_id)
    assert code == 200, (code, resp)
    return resp["result"]

# 1. server/discover
code, resp = rpc("server/discover")
expect(code == 200 and "result" in resp, "server/discover -> result")
expect(resp["result"]["protocolVersion"] == "2026-07-28", "protocolVersion 2026-07-28")
expect(resp["result"]["serverInfo"]["name"] == "goshell", "serverInfo.name = goshell")

# 2. tools/list
code, resp = rpc("tools/list", req_id=2)
names = [t["name"] for t in resp["result"]["tools"]]
expect(names == ["file_list", "file_read", "file_write", "android", "android_methods", "emit_event", "wait_for_event", "ui_dom_html", "ui_dom_query", "ui_js_eval", "ui_click", "ui_type", "ui_screenshot_dom"], "tools/list: %r" % (names,))

# 3. file_list
r = tool("file_list", {}, 3)
expect(r["content"][0]["type"] == "text", "file_list -> text")
entries = json.loads(r["content"][0]["text"])
expect(isinstance(entries, list), "file_list -> JSON array")

# 4. file_write
r = tool("file_write", {"path": "mcp_test.md", "content": "hello mcp", "requestId": "mcp-1"}, 4)
expect(not r.get("isError"), "file_write -> ok (not isError)")
expect(r["content"][0]["text"] == "ok", "file_write text = ok")

# 5. file_read
r = tool("file_read", {"path": "mcp_test.md"}, 5)
expect(r["content"][0]["text"] == "hello mcp", "file_read -> hello mcp")

# 6. file_read nope -> isError
r = tool("file_read", {"path": "nope.md"}, 6)
expect(r.get("isError") is True, "file_read nope -> isError")
expect(r["content"][0]["text"] == "not found", "file_read nope -> 'not found'")

# 7. file_write idempotent replay
r = tool("file_write", {"path": "mcp_test.md", "content": "hello mcp", "requestId": "mcp-1"}, 7)
expect("idempotent replay" in r["content"][0]["text"], "file_write replay -> idempotent")

# 8. GET /mcp -> 405
req = urllib.request.Request(BASE + "/mcp", method="GET",
                             headers={"Authorization": "Bearer " + TOKEN})
try:
    with urllib.request.urlopen(req, timeout=5) as res:
        code = res.status
except urllib.error.HTTPError as e:
    code = e.code
expect(code == 405, "GET /mcp -> 405 (got %d)" % code)

# 9. без Bearer -> 401
req = urllib.request.Request(BASE + "/mcp", method="POST",
                             headers={"Content-Type": "application/json"},
                             data=b'{"jsonrpc":"2.0","id":1,"method":"server/discover"}')
try:
    with urllib.request.urlopen(req, timeout=5) as res:
        code = res.status
except urllib.error.HTTPError as e:
    code = e.code
expect(code == 401, "без Bearer -> 401 (got %d)" % code)

print("=== MCP_UC: ALL PASSED ===")
