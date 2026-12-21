#!/usr/bin/env python3
"""Options: единый источник — /api/options (REST) + server/discover (MCP).

1. server_rw на 8363 с -gh owner/repo1 -allow-shell (mock GITHUB_API_BASE).
2. GET /api/options -> github=["owner/repo1"], shell={allow:true,...}, storage.
3. server/discover -> capabilities.experimental.goshell == options.
4. tools/list -> 3 (file_*) + 19 (gh_*) + shell_exec = 23.
5. server_rw на 8364 без -gh/-allow-shell -> github/shell отсутствуют, tools/list = 3.
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8363
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT
RPC = BASE + "/mcp"
NO_BASE = "http://127.0.0.1:%d" % (PORT + 1)
NO_RPC = NO_BASE + "/mcp"

def req(url, method="GET", data=None):
    r = urllib.request.Request(url, method=method,
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps(data).encode() if data else None)
    try:
        with urllib.request.urlopen(r, timeout=10) as res:
            return res.status, json.loads(res.read().decode())
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()

def rpc(url, method, params=None, req_id=1):
    body = {"jsonrpc": "2.0", "id": req_id, "method": method}
    if params is not None:
        body["params"] = params
    return req(url, "POST", body)

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

# 1. /api/options
code, opts = req(BASE + "/api/options")
expect(code == 200, "/api/options -> 200")
expect(opts.get("github") == ["owner/repo1"], "options.github = ['owner/repo1'] (%r)" % (opts.get("github"),))
sh = opts.get("shell") or {}
expect(sh.get("allow") is True, "options.shell.allow = true")
expect("go" in sh.get("allowSet", []), "options.shell.allowSet содержит go (%r)" % (sh.get("allowSet"),))
if "storage" in opts:
    expect(opts["storage"] in ("safblob", "file", "github"), "options.storage = %r" % (opts["storage"],))

# 2. server/discover -> capabilities.experimental.goshell == options
code, resp = rpc(RPC, "server/discover", req_id=1)
expect(code == 200 and "result" in resp, "server/discover -> result")
caps = resp["result"]["capabilities"]
exp = (caps.get("experimental") or {}).get("goshell") or {}
expect(exp.get("github") == ["owner/repo1"], "discover options.github = ['owner/repo1']")
expect((exp.get("shell") or {}).get("allow") is True, "discover options.shell.allow = true")
if "storage" in exp:
    expect(exp["storage"] in ("safblob", "file", "github"), "discover options.storage = %r" % (exp["storage"],))

# 3. tools/list -> 23 (3 file_* + 19 gh_* + shell_exec)
code, resp = rpc(RPC, "tools/list", req_id=2)
names = [t["name"] for t in resp["result"]["tools"]]
expect(len(names) == 33, "tools/list: 33 инструментов (%r)" % (names,))
expect("shell_exec" in names and "gh_list" in names, "tools/list: shell_exec + gh_*")

# 4. без -gh/-allow-shell: /api/options без github/shell, tools/list = 3
code, opts2 = req(NO_BASE + "/api/options")
expect(code == 200, "no-base /api/options -> 200")
expect("github" not in opts2, "no-base: github отсутствует")
expect("shell" not in opts2, "no-base: shell отсутствует")
code, resp = rpc(NO_RPC, "tools/list", req_id=3)
names2 = [t["name"] for t in resp["result"]["tools"]]
expect(names2 == ["file_list", "file_read", "file_write", "android", "android_methods", "emit_event", "wait_for_event", "ui_dom_html", "ui_dom_query", "ui_js_eval", "ui_click", "ui_type", "ui_screenshot_dom"], "no-base tools/list: 5 (%r)" % (names2,))

print("=== OPTIONS_UC: ALL PASSED ===")
