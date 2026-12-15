#!/usr/bin/env python3
"""RED-тест IPC v1: Go safblob + Java handleLocal через unix-сокет.

BUG-012 (LIST создаёт каталоги), BUG-013 (GET no-dir -> 500; dir=/ -> ведущий /).

Поднимает:
  - server_rw (build/server_rw) с -storage-url safblob://app/default
  - Probe.java (handleLocal из android/ServerService.java, по маркерам)
  - Python-адаптер: unix abstract socket \0goshell-saf -> stdio Probe.java

На a8eeaab падает:
  GET /api/files          -> 500 (ожидается 200)
  GET /api/files?dir=/    -> ['/тест', '/sample A'] (ожидается без /)
  GET /api/files?dir=/ после 3 POST -> 7 записей (ожидается 5)

Правило #27 (Хипп): тест падает на старом, проходит на новом.
"""
from pathlib import Path
import tempfile, subprocess, socket, threading, time
import secrets, json, urllib.request, urllib.error, os, sys

ROOT = Path.cwd()
SERVER = ROOT / "build" / "server_rw"
if not SERVER.is_file():
    print(f"FAIL: {SERVER} не найден — сначала `make build/server_rw`")
    sys.exit(1)

SRC = ROOT / "android" / "ServerService.java"
lines = SRC.read_text(encoding="utf-8").splitlines()

def find(marker):
    for i, l in enumerate(lines):
        if marker in l:
            return i
    raise AssertionError(f"маркер не найден: {marker!r}")

def block(a, b):
    s = find(a); e = find(b) if b else len(lines)
    return lines[s:e]

# handleLocal + safHandle (без handleSaf — заглушка), readLine + writeErr
core = block("private void safHandle", "private void handleSaf")
io = block("private static String readToken", "private Uri docUriForRel")

probe_template = r"""
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.Arrays;

public class Probe {
  String currentTree = null;
  File sandbox;
  File getExternalFilesDir(String ignored) { return sandbox; }
  void handleSaf(OutputStream out, InputStream in, String op, String rel, long off, long len) throws IpcException {
    throw new AssertionError("handleSaf not expected");
  }
  void logv(String message) { System.err.println(message); }

  static class LocalSocket implements Closeable {
    InputStream getInputStream() { return System.in; }
    OutputStream getOutputStream() { return System.out; }
    public void close() {}
  }

  public static void main(String[] args) throws Exception {
    Probe p = new Probe();
    p.sandbox = new File(args[0]);
    p.safHandle(new LocalSocket());
  }

  // __METHODS__
}
"""

probe_src = probe_template.replace("  // __METHODS__",
                                    "\n".join(core) + "\n" + "\n".join(io))

def run(cmd, **kw):
    return subprocess.run(cmd, check=True, timeout=60, **kw)

def expect(cond, msg):
    if not cond:
        print(f"FAIL: {msg}")
        sys.exit(1)
    print(f"PASS: {msg}")

with tempfile.TemporaryDirectory(prefix="bridge-api-") as td:
    root = Path(td)
    # Probe.java
    Path(root, "Probe.java").write_text(probe_src, encoding="utf-8")
    # content: sample A/index.md, тест/index.md
    content = root / "content"
    for sub in ["sample A", "тест"]:
        (content / sub).mkdir(parents=True)
        (content / sub / "index.md").write_bytes(b"A")

    # unix abstract socket
    lsock = socket.socket(socket.AF_UNIX)
    lsock.bind("\0goshell-saf")
    lsock.listen(5)
    lsock.settimeout(0.3)
    stop = threading.Event()

    def relay():
        while not stop.is_set():
            try:
                c, _ = lsock.accept()
            except socket.timeout:
                continue
            with c:
                try:
                    run(["java", "-Dfile.encoding=UTF-8", "--source", "11",
                         str(root / "Probe.java"), str(root)],
                        stdin=c, stdout=c)
                except Exception as e:
                    print(f"relay error: {e}")

    th = threading.Thread(target=relay, daemon=True)
    th.start()

    # server_rw
    tok = secrets.token_hex(16)
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        port = str(s.getsockname()[1])
    proc = subprocess.Popen(
        [str(SERVER), "-port", port, "-root", str(content), "-token", tok,
         "-storage-url", "safblob://app/default"],
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    time.sleep(0.5)

    def req(path, data=None):
        url = f"http://127.0.0.1:{port}{path}"
        headers = {"Authorization": f"Bearer {tok}", "Content-Type": "application/json"}
        r = urllib.request.Request(url, headers=headers,
                                   data=json.dumps(data).encode() if data else None)
        try:
            with urllib.request.urlopen(r, timeout=18) as res:
                body = res.read()
                return res.status, (body.decode() if not body.startswith(b"[")
                                    else [x["Path"] for x in json.loads(body)])
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode().strip()

    try:
        # --- BUG-013: GET no-dir -> 200 (сейчас 500) ---
        code, body = req("/api/files")
        print(f"GET /api/files -> {code} {body!r}")
        expect(code == 200, "BUG-013: GET no-dir -> 200 (сейчас 500)")

        # --- BUG-013: dir=/ -> без ведущего / ---
        code, body = req("/api/files?dir=/")
        print(f"GET ?dir=/ -> {code} {body!r}")
        expect(code == 200, "BUG-013: GET dir=/ -> 200")
        expect(all(not p.startswith("/") for p in body),
               "BUG-013: dir=/ без ведущего /")

        # --- POST 3 файла ---
        for fn in ["ok.md", "two words.md", "т.md"]:
            c, b = req("/api/files", {"path": fn, "content": "abc", "requestId": "bridge-" + fn})
            print(f"POST {fn} -> {c}")
        # --- BUG-012: GET after -> 5 (сейчас 7) ---
        code, body = req("/api/files?dir=/")
        print(f"GET after -> {code} {body!r}")
        expect(code == 200, "BUG-012: GET after -> 200")
        expect(len(body) == 5,
               f"BUG-012: GET after -> 5 (сейчас {len(body)}; LIST не должен mkdirs)")

    finally:
        proc.terminate()
        proc.wait(timeout=5)
        stop.set()
        th.join(3)
        lsock.close()

print("=== BRIDGE_API: ALL PASSED ===")
