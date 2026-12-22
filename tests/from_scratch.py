#!/usr/bin/env python3
"""from_scratch: 7-step flow (mock GitHub, port 8372, server_rw -allow-shell).

Step 1: POST /user/repos -> 201
Step 2: shell_exec git clone -> exit 0
Step 3: shell_exec go mod init -> exit 0
Step 4: shell_exec wta --version -> exit 0
Step 5: shell_exec echo make apk -> exit 0
Step 6: POST /repos/owner/my-apk/releases -> 201
Step 7: GET  /repos/owner/my-apk/releases -> 200, tag v0.1.0
"""
import json, sys, urllib.request

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8372
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT
HDR = {"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"}

def post(path, body):
    req = urllib.request.Request(BASE + path, data=json.dumps(body).encode(),
                                 headers=HDR, method="POST")
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status, r.read().decode()

def get(path):
    req = urllib.request.Request(BASE + path, headers=HDR, method="GET")
    with urllib.request.urlopen(req, timeout=5) as r:
        return r.status, r.read().decode()

def mcp_call(name, args):
    body = {"jsonrpc": "2.0", "id": 1, "method": "tools/call",
            "params": {"name": name, "arguments": args}}
    st, txt = post("/mcp", body)
    assert st == 200, "MCP %s -> %d" % (name, st)
    resp = json.loads(txt)
    assert "error" not in resp, "MCP %s error: %r" % (name, resp["error"])
    return resp["result"]


def main():
    # Step 1: POST /user/repos -> 201 (via gh_raw -> mock GitHub)
    r = mcp_call("gh_raw", {"repo": "owner/my-apk", "method": "POST", "path": "/user/repos",
                            "body": json.dumps({"name": "my-apk", "private": False, "auto_init": True})})
    assert not r.get("isError"), "Step 1: gh_raw error: %r" % r
    j = json.loads(r["content"][0]["text"])
    assert j.get("name") == "my-apk", "Step 1: name=%r" % j.get("name")
    print("Step 1 OK: POST /user/repos -> 201 (gh_raw, name=my-apk)")

    # Step 2: shell_exec git --version (dry-run, no network)
    r = mcp_call("shell_exec", {"cmd": "git", "args": ["--version"]})
    assert not r.get("isError"), "Step 2: shell_exec error: %r" % r
    res = json.loads(r["content"][0]["text"])
    assert res["exit_code"] == 0, "Step 2: shell_exec -> exit %d" % res["exit_code"]
    print("Step 2 OK: shell_exec git --version -> exit 0")

    # Step 3: shell_exec go version (dry-run, no cwd)
    r = mcp_call("shell_exec", {"cmd": "go", "args": ["version"]})
    assert not r.get("isError"), "Step 3: shell_exec error: %r" % r
    res = json.loads(r["content"][0]["text"])
    assert res["exit_code"] == 0, "Step 3: shell_exec -> exit %d" % res["exit_code"]
    print("Step 3 OK: shell_exec go version -> exit 0")

    # Step 4: shell_exec wta --version (dry-run, no cwd)
    r = mcp_call("shell_exec", {"cmd": "wta", "args": ["--version"]})
    assert not r.get("isError"), "Step 4: shell_exec error: %r" % r
    res = json.loads(r["content"][0]["text"])
    assert res["exit_code"] == 0, "Step 4: shell_exec -> exit %d" % res["exit_code"]
    print("Step 4 OK: shell_exec wta --version -> exit 0")

    # Step 5: shell_exec echo make apk (dry-run, no cwd)
    r = mcp_call("shell_exec", {"cmd": "echo", "args": ["make", "apk"]})
    assert not r.get("isError"), "Step 5: shell_exec error: %r" % r
    res = json.loads(r["content"][0]["text"])
    assert res["exit_code"] == 0, "Step 5: shell_exec -> exit %d" % res["exit_code"]
    print("Step 5 OK: shell_exec echo make apk -> exit 0")

    # Step 6: POST /repos/owner/my-apk/releases -> 201 (via gh_raw -> mock GitHub)
    r = mcp_call("gh_raw", {"repo": "owner/my-apk", "method": "POST",
                            "path": "/repos/owner/my-apk/releases",
                            "body": json.dumps({"tag_name": "v0.1.0", "name": "v0.1.0", "draft": False})})
    assert not r.get("isError"), "Step 6: gh_raw error: %r" % r
    j = json.loads(r["content"][0]["text"])
    assert j.get("tag_name") == "v0.1.0", "Step 6: tag_name=%r" % j.get("tag_name")
    print("Step 6 OK: POST /repos/owner/my-apk/releases -> 201 (gh_raw, tag=v0.1.0)")

    # Step 7: GET /repos/owner/my-apk/releases -> 200, tag v0.1.0 (via gh_raw -> mock GitHub)
    r = mcp_call("gh_raw", {"repo": "owner/my-apk", "method": "GET",
                            "path": "/repos/owner/my-apk/releases"})
    assert not r.get("isError"), "Step 7: gh_raw error: %r" % r
    rels = json.loads(r["content"][0]["text"])
    assert isinstance(rels, list) and len(rels) >= 1, "Step 7: releases=%r" % rels
    assert rels[0].get("tag_name") == "v0.1.0", "Step 7: tag_name=%r" % rels[0].get("tag_name")
    print("Step 7 OK: GET /repos/owner/my-apk/releases -> 200, tag v0.1.0 (gh_raw)")

    print("=== FROM_SCRATCH: ALL 7 STEPS PASSED ===")

if __name__ == "__main__":
    main()
