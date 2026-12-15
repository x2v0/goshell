import sys
import urllib.request
import urllib.error
import json

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8333
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = f"http://127.0.0.1:{PORT}"

def check(name, url, method="GET", headers=None, data=None, expected=200):
    req = urllib.request.Request(url, method=method, headers=headers or {})
    if data:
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

print(f"=== Testing REST API on {BASE} ===")
check("401 Unauthorized", f"{BASE}/api/options", expected=401)
check("200 OK (Bearer)", f"{BASE}/api/options", headers={"Authorization": f"Bearer {TOKEN}"})
check("401 Query rejected (API-02)", f"{BASE}/api/options?token={TOKEN}", expected=401)
body = check("200 OK (files)", f"{BASE}/api/files", headers={"Authorization": f"Bearer {TOKEN}"})
if not body.strip().startswith("["):
    print(f"FAIL: unexpected /api/files body: {body}")
    sys.exit(1)

# Тест записи
# RW (EXPECT_RO не задан): POST должен вернуть 200 (пишет файл)
# RO (EXPECT_RO=1):       POST должен вернуть 405 (BUG-007, read-only)
import os
if os.environ.get("EXPECT_RO") == "1":
    check("RO: POST /api/files -> 405", f"{BASE}/api/files", method="POST",
          headers={"Authorization": f"Bearer {TOKEN}"},
          data={"path": "should_not_exist.md", "content": "hi", "requestId": "api-ro-1"},
          expected=405)
else:
    check("RW: POST /api/files -> 200", f"{BASE}/api/files", method="POST",
          headers={"Authorization": f"Bearer {TOKEN}"},
          data={"path": "test_write.md", "content": "hello", "requestId": "api-rw-1"},
          expected=200)
if os.environ.get("EXPECT_WEB") == "1":
    body = check("WEB: GET / (200)", f"{BASE}/")
    if f"window.API_TOKEN = '{TOKEN}'" not in body:
        print("FAIL: WEB: token not injected into /")
        sys.exit(1)
    print("PASS: WEB: token injected")

    body = check("WEB: GET /ui/app.js (200)", f"{BASE}/ui/app.js")
    if "window.API_TOKEN" not in body:
        print("FAIL: WEB: app.js missing")
        sys.exit(1)
    print("PASS: WEB: app.js served")

    check("WEB: GET /ui/style.css (200)", f"{BASE}/ui/style.css")

print("=== ALL PYTHON TESTS PASSED ===")