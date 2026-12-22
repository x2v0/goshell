#!/usr/bin/env python3
"""shell REST: POST /shell (sick — allow=true; whitelist, deny, cwd, timeout)."""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8371
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT

def req(method, path, data=None):
    r = urllib.request.Request(BASE + path, method=method,
        headers={"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"},
        data=json.dumps(data).encode() if data is not None else None)
    try:
        with urllib.request.urlopen(r, timeout=15) as res:
            body = res.read().decode()
            try: body = json.loads(body or "{}")
            except Exception: pass
            return res.status, body
    except urllib.error.HTTPError as e:
        body = e.read().decode()
        try: body = json.loads(body)
        except Exception: pass
        return e.code, body

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

# 1. echo hi
code, res = req("POST", "/shell", {"cmd": "echo", "args": ["hi"]})
expect(code == 200, "echo hi -> 200 (got %d: %r)" % (code, res))
expect(res.get("exit_code") == 0, "echo hi: exit_code 0")
expect(res.get("stdout", "").strip() == "hi", "echo hi: stdout 'hi'")

# 2. go version
code, res = req("POST", "/shell", {"cmd": "go", "args": ["version"]})
expect(code == 200, "go version -> 200")
expect("go version" in res.get("stdout", ""), "go version: in stdout")

# 3. rm -> denied
code, res = req("POST", "/shell", {"cmd": "rm", "args": ["-rf", "/"]})
expect(code == 400, "rm -> 400 (got %d)" % code)
expect("denied" in str(res), "rm: denied")

# 4. wget -> not allowed
code, res = req("POST", "/shell", {"cmd": "wget", "args": ["http://x"]})
expect(code == 400, "wget -> 400")
expect("not allowed" in str(res), "wget: not allowed")

# 5. cwd outside root -> 400
code, res = req("POST", "/shell", {"cmd": "echo", "args": ["x"], "cwd": "../../etc"})
expect(code == 400, "cwd ../../etc -> 400")
expect("outside root" in str(res), "cwd: outside root")

# 6. GET /shell -> 405
code, res = req("GET", "/shell")
expect(code == 405, "GET /shell -> 405 (got %d)" % code)

# 7. empty cmd -> 400
code, res = req("POST", "/shell", {})
expect(code == 400, "empty cmd -> 400")
expect("cmd is required" in str(res), "empty cmd: cmd is required")

print("=== SHELL_REST: ALL PASSED ===")
