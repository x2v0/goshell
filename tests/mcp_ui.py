#!/usr/bin/env python3
"""MCP ui_*: 6 UI tools via webview-dbg CDP.

On Termux/host without WebView: ui_* -> isError (no abstract socket).
Checks:
- tools/list contains 6 ui_*
- ui_dom_query without selector -> isError
- ui_dom_html -> isError (no WebView)
- ui_js_eval with code -> isError (no WebView)
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8369
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
RPC = "http://127.0.0.1:%d/mcp" % PORT

def rpc(method, params=None, req_id=1):
    body = {"jsonrpc": "2.0", "id": req_id, "method": method}
    if params is not None:
        body["params"] = params
    r = urllib.request.Request(RPC, method="POST",
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps(body).encode())
    try:
        with urllib.request.urlopen(r, timeout=30) as res:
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

code, resp = rpc("tools/list", req_id=1)
names = [t["name"] for t in resp["result"]["tools"]]
ui_names = ["ui_dom_html", "ui_dom_query", "ui_js_eval", "ui_click", "ui_type", "ui_screenshot_dom"]
for n in ui_names:
    expect(n in names, "tools/list: %s" % n)
expect("ui_call_bound" not in names, "tools/list: ui_call_bound removed (universality)")

r = tool("ui_dom_query", {}, 2)
expect(r.get("isError") is True, "ui_dom_query without selector -> isError")
expect("selector is required" in r["content"][0]["text"], "ui_dom_query: selector required")

r = tool("ui_dom_html", {}, 3)
expect(r.get("isError") is True, "ui_dom_html -> isError (no WebView)")

r = tool("ui_js_eval", {"code": "1+1"}, 4)
expect(r.get("isError") is True, "ui_js_eval -> isError (no WebView)")

r = tool("ui_click", {}, 5)
expect(r.get("isError") is True, "ui_click without selector -> isError")

r = tool("ui_type", {"selector": "#x"}, 6)
expect(r.get("isError") is True, "ui_type -> isError (no WebView)")

r = tool("ui_screenshot_dom", {"depth": 2}, 7)
expect(r.get("isError") is True, "ui_screenshot_dom -> isError (no WebView)")

print("=== MCP_UI: ALL PASSED ===")
