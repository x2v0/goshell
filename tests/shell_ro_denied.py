#!/usr/bin/env python3
"""BUG-021: server_ro -allow-shell -> log.Fatal (shell requires rw).

1. Запустить server_ro с -allow-shell, -port, -token.
2. Ожидать exit != 0 и "shell requires rw" в stderr/stdout.
3. Запустить server_ro без -allow-shell (контроль) — стартует, /api/options 200.
"""
import subprocess, sys, time, urllib.request, json

BIN = "build/server_roF"
PORT = int(sys.argv[1]) if len(sys.argv) > 1 else 8365
TOKEN = sys.argv[2] if len(sys.argv) > 2 else "secret123"

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

# 1. -allow-shell на ro -> exit != 0
p = subprocess.run([BIN, "-port", str(PORT), "-token", TOKEN, "-allow-shell"],
                   capture_output=True, text=True, timeout=10)
out = (p.stdout or "") + (p.stderr or "")
expect(p.returncode != 0, "server_ro -allow-shell: exit != 0 (got %d)" % p.returncode)
expect("shell requires rw" in out, "stderr: 'shell requires rw'")

# 2. Контроль: без -allow-shell — стартует
proc = subprocess.Popen([BIN, "-port", str(PORT+1), "-token", TOKEN],
                        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
try:
    ok = False
    for _ in range(40):
        try:
            req = urllib.request.Request("http://127.0.0.1:%d/api/options" % (PORT+1),
                                         headers={"Authorization": "Bearer " + TOKEN})
            with urllib.request.urlopen(req, timeout=1) as res:
                opts = json.loads(res.read().decode())
                ok = (res.status == 200 and opts.get("mode") == "ro")
            break
        except Exception:
            time.sleep(0.05)
    expect(ok, "server_ro без -allow-shell: /api/options 200, mode=ro")
finally:
    proc.terminate()
    try:
        proc.wait(timeout=3)
    except subprocess.TimeoutExpired:
        proc.kill()

print("=== SHELL_RO_DENIED: ALL PASSED ===")
