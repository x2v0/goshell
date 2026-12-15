#!/usr/bin/env python3
"""RED-тест BUG-016: контракт API (DAT-06, CFG-05).

Проверки:
  - PUT/DELETE /api/files -> 405 (сейчас 200 — идёт в List)
  - GET /api/saf -> 404 (сейчас 200 headless / 404 web)
  - GET /api/nonexistent -> 404 (сейчас 200 headless)
  - GET /api/options -> mode, variant, version; root = "content" (alias)

На a8eeaab: FAIL на первом же PUT.
После фикса: все PASS.

Ожидается запущенный server_ro (или web_ro) на PORT с TOKEN.
Использование: python3 api_contract.py <port> <token>
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8333
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = f"http://127.0.0.1:{PORT}"
H = {"Authorization": f"Bearer {TOKEN}", "Content-Type": "application/json"}

def req(path, method="GET", data=None):
    r = urllib.request.Request(BASE + path, method=method, headers=H,
                               data=json.dumps(data).encode() if data else None)
    try:
        with urllib.request.urlopen(r, timeout=10) as res:
            return res.status, res.read().decode()
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()

def expect(cond, msg):
    if not cond:
        print(f"FAIL: {msg}")
        sys.exit(1)
    print(f"PASS: {msg}")

# 1. PUT /api/files -> 405
code, body = req("/api/files", "PUT", {"path": "x.md", "content": "y"})
print(f"PUT /api/files -> {code} {body!r}")
expect(code == 405, f"PUT /api/files -> 405 (сейчас {code})")

# 2. DELETE /api/files -> 405
code, body = req("/api/files", "DELETE")
print(f"DELETE /api/files -> {code} {body!r}")
expect(code == 405, f"DELETE /api/files -> 405 (сейчас {code})")

# 3. GET /api/saf -> 404
code, body = req("/api/saf")
print(f"GET /api/saf -> {code} {body!r}")
expect(code == 404, f"GET /api/saf -> 404 (сейчас {code})")

# 4. GET /api/nonexistent -> 404
code, body = req("/api/nonexistent")
print(f"GET /api/nonexistent -> {code} {body!r}")
expect(code == 404, f"GET /api/nonexistent -> 404 (сейчас {code})")

# 5. GET /api/options -> mode, variant, version, root alias
code, body = req("/api/options")
print(f"GET /api/options -> {code} {body!r}")
expect(code == 200, f"GET /api/options -> 200 (сейчас {code})")
opts = json.loads(body)
for k in ("mode", "variant", "version"):
    expect(k in opts, f"options содержит {k} (сейчас нет: {list(opts)})")
expect(opts.get("root") == "content",
       f"options.root = 'content' (alias, не абсолютный; сейчас {opts.get('root')!r})")

print("=== API_CONTRACT: ALL PASSED ===")
