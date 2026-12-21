#!/usr/bin/env python3
"""MCP android: android + android_methods (mock !android)."""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8366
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
        with urllib.request.urlopen(r, timeout=10) as res:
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

# 1. tools/list -> android + android_methods
code, resp = rpc("tools/list", req_id=1)
names = [t["name"] for t in resp["result"]["tools"]]
expect("android" in names and "android_methods" in names, "tools/list: android + android_methods (%r)" % (names,))

# 2. android_methods -> 65
r = tool("android_methods", {}, 2)
methods = json.loads(r["content"][0]["text"])
expect(len(methods) == 71, "android_methods: 71 (%d)" % len(methods))
expect("batteryStatus" in methods, "android_methods: batteryStatus")

# 3. android batteryStatus (mock) -> 77
r = tool("android", {"method": "batteryStatus"}, 3)
expect(not r.get("isError"), "android batteryStatus -> ok")
bat = json.loads(r["content"][0]["text"])
expect(bat.get("percentage") == 77, "android batteryStatus: percentage=77 (%r)" % (bat,))

# 4. android nope -> isError
r = tool("android", {"method": "nope"}, 4)
expect(r.get("isError") is True, "android nope -> isError")

print("=== MCP_ANDROID: ALL PASSED ===")
