#!/usr/bin/env python3
"""RED-тест BUG-015: пустой token -> отказ старта (SRS API-03).

На a8eeaab: server_ro -token "" стартует и слушает (FAIL).
После фикса: log.Fatal -> exit != 0 (PASS).

SRS API-03: «The service shall reject startup when the session credential
is missing or empty.»
"""
from pathlib import Path
import tempfile
import subprocess, socket, time, sys

ROOT = Path.cwd()
SERVER = ROOT / "build" / "server_roF"
if not SERVER.is_file():
    print(f"FAIL: {SERVER} не найден — сначала `make build/server_roF`")
    sys.exit(1)

with socket.socket() as s:
    s.bind(("127.0.0.1", 0))
    port = str(s.getsockname()[1])

proc = subprocess.Popen(
    [str(SERVER), "-port", port, "-token", "", "-root", str(Path(tempfile.mkdtemp()))],
    stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
try:
    try:
        rc = proc.wait(timeout=3)
        print(f"server exited rc={rc}")
        out = proc.stdout.read() if proc.stdout else ""
        print(out)
        if rc != 0:
            print("PASS: пустой token -> отказ старта")
        else:
            print("FAIL: пустой token -> сервер стартовал (rc=0)")
            sys.exit(1)
    except subprocess.TimeoutExpired:
        # Сервер живёт — проверяем, слушает ли порт
        proc.terminate()
        proc.wait(timeout=5)
        print("FAIL: пустой token -> сервер стартовал и слушает (ожидался отказ)")
        sys.exit(1)
finally:
    if proc.poll() is None:
        proc.terminate()
        proc.wait(timeout=5)

print("=== TOKEN_REQUIRED: PASSED ===")
