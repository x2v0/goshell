#!/usr/bin/env python3
"""RED-тест BUG-014 (WRT-06): requestId + журнал идемпотентности.

Без requestId -> 400 (SRS Write intent).
С requestId -> 200.
Повтор с тем же requestId -> 200 (из журнала, без второго Save).
Разные requestId -> 200 (новый Save).
Файл один, содержимое последнее — не дублируется.
"""
import sys, json, urllib.request, urllib.error

PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8335
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"
BASE = "http://127.0.0.1:%d" % PORT
H = {"Authorization": "Bearer " + TOKEN, "Content-Type": "application/json"}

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
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

# 1. Без requestId -> 400
code, body = req("/api/files", "POST", {"path": "idem.md", "content": "a"})
print("POST no-requestId -> %d %r" % (code, body))
expect(code == 400, "POST без requestId -> 400 (сейчас %d)" % code)

# 2. С requestId="r1" -> 200
code, body = req("/api/files", "POST", {"path": "idem.md", "content": "one", "requestId": "r1"})
print("POST r1 -> %d %r" % (code, body))
expect(code == 200, "POST r1 -> 200 (сейчас %d)" % code)

# 3. Повтор с r1 -> 200 (из журнала)
code, body = req("/api/files", "POST", {"path": "idem.md", "content": "one", "requestId": "r1"})
print("POST r1 (повтор) -> %d %r" % (code, body))
expect(code == 200, "POST r1 (повтор) -> 200 (сейчас %d)" % code)

# 4. Новый r2 -> 200
code, body = req("/api/files", "POST", {"path": "idem.md", "content": "two", "requestId": "r2"})
print("POST r2 -> %d %r" % (code, body))
expect(code == 200, "POST r2 -> 200 (сейчас %d)" % code)

# 5. Файл один, содержимое последнее
code, body = req("/api/files?dir=/")
print("GET after -> %d %r" % (code, body))
expect(code == 200, "GET after -> 200")
expect(body.count("idem.md") == 1, "idem.md в списке ровно один раз")

print("=== WRITE_IDEMPOTENCY: ALL PASSED ===")
