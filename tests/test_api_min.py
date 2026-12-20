import sys
import urllib.request
import urllib.error
import json

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8334
BASE = f"http://127.0.0.1:{PORT}"

def check(name, url, method="GET", data=None, expected=200):
    req = urllib.request.Request(url, method=method)
    if data is not None:
        req.data = json.dumps(data).encode()
        req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req) as res:
            code = res.status
            body = res.read().decode()
    except urllib.error.HTTPError as e:
        code = e.code
        body = e.read().decode()
    except Exception as e:
        print(f"FAIL: {name} - {e}")
        sys.exit(1)
    if code != expected:
        print(f"FAIL: {name} - expected {expected}, got {code}")
        sys.exit(1)
    print(f"PASS: {name}")
    return body

print(f"=== Testing goshell-min-raw on {BASE} ===")
b = check("GET /api/hello", f"{BASE}/api/hello")
assert "hello" in b, f"bad hello: {b}"
b = check("GET /api/info", f"{BASE}/api/info")
assert "app" in b and "version" in b, f"bad info: {b}"
b = check("GET /api/options", f"{BASE}/api/options")
assert "endpoints" in b and "/api/hello" in b, f"bad options: {b}"
b = check("GET /api/files", f"{BASE}/api/files")
assert b.strip().startswith("["), f"bad files: {b}"
check("RO: POST /api/files -> 405", f"{BASE}/api/files", method="POST",
      data={"path": "should_not_exist.md", "content": "hi", "requestId": "api-min-ro-1"},
      expected=405)
b = check("GET / (UI)", f"{BASE}/")
assert "<!DOCTYPE html>" in b, f"bad /: {b[:100]}"
b = check("GET /ui/app.js", f"{BASE}/ui/app.js")
assert "function run" in b or "fetch" in b, f"bad app.js: {b[:100]}"
b = check("GET /ui/style.css", f"{BASE}/ui/style.css")
assert ":root" in b or "body" in b, f"bad style.css: {b[:100]}"
print("=== ALL MIN TESTS PASSED ===")
