#!/usr/bin/env python3
"""RED-тест IPC v1 для safHandle/handleLocal (BUG-010, BUG-011).

Извлекает блоки из android/ServerService.java ПО МАРКЕРАМ (не по номерам строк).
Запускает через `java --source 11`.

На a8eeaab падает:
  J3 LIST sample A       -> OK 0 (ожидается OK 1)
  J4 LIST тест           -> OK 0 (ожидается OK 1)
  J6 WRITE two words.md  -> диск two [] (ожидается two words.md [97,98,99])
  J7 WRITE part.md 0 5   -> диск [97,98,99,0,0] (ожидается ERR incomplete)
  J9 WRITE т.md          -> диск Ñ\x82.md (ожидается т.md)

Правило #27 (Хипп): тест падает на старом коде, проходит на новом.
Правило #12-ext: маркеры, не номера строк.
"""
from pathlib import Path
import tempfile, subprocess, sys

SRC = Path("android/ServerService.java")
lines = SRC.read_text(encoding="utf-8").splitlines()

def find(marker):
    for i, l in enumerate(lines):
        if marker in l:
            return i
    raise AssertionError(f"маркер не найден: {marker!r}")

def block(start_marker, end_marker):
    s = find(start_marker)
    e = find(end_marker) if end_marker else len(lines)
    return lines[s:e]

# readExact (BUG-017, SAF) — читает ровно len байт, при недоборе null
saf_io = block("private static byte[] readExact", "private void handleWrite")
assert saf_io, "пустой блок readExact"

# safHandle + handleLocal (без handleSaf — он зовёт handleList/Attr/Read/Write,
# которых нет; для J3/J4/J6/J7/J9 хватает handleLocal)
core = block("private void safHandle", "private void handleSaf")
# readLine + writeErr
io = block("private static String readToken", "private Uri docUriForRel")

assert core, "пустой блок safHandle/handleLocal"
assert io, "пустой блок readLine/writeErr"

# Шаблон Probe: // __METHODS__ ВНУТРИ класса, перед закрывающей }
probe = r"""
import java.io.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.util.Arrays;

public class Probe {
  String currentTree = null;
  File sandbox;
  File getExternalFilesDir(String ignored) { return sandbox; }
  void handleSaf(OutputStream out, InputStream in, String op, String rel, long off, long len) throws IpcException {
    throw new AssertionError("handleSaf не должен вызываться в этом тесте");
  }
  void logv(String message) { System.out.println(message); }

  static class LocalSocket implements Closeable {
    ByteArrayInputStream in;
    ByteArrayOutputStream out = new ByteArrayOutputStream();
    LocalSocket(String line) {
      in = new ByteArrayInputStream(line.getBytes(StandardCharsets.UTF_8));
    }
    InputStream getInputStream() { return in; }
    OutputStream getOutputStream() { return out; }
    public void close() {}
  }

  public static void main(String[] args) throws Exception {
    String[] cases = {
      "LIST 8 sample A\n",
      "LIST 8 \u0442\u0435\u0441\u0442\n",
      "WRITE 12 two words.md 0 3\nabc",
      "WRITE 7 part.md 0 5\nabc",
      "WRITE 5 \u0442.md 0 3\nabc"
    };
    for (int j = 0; j < cases.length; j++) {
      Probe p = new Probe();
      p.sandbox = new File(args[0], "test" + (j + 1));
      File tree = new File(p.sandbox, "content");
      for (String name : new String[]{"sample A", "\u0442\u0435\u0441\u0442"}) {
        File dir = new File(tree, name);
        dir.mkdirs();
        Files.write(new File(dir, "index.md").toPath(), new byte[]{65});
      }
      LocalSocket s = new LocalSocket(cases[j]);
      p.safHandle(s);
      String answer = s.out.toString("UTF-8");
      System.out.println("CASE " + (j + 1) + " REPLY " + answer.replace("\n", "|"));
      for (File f : tree.listFiles()) {
        if (f.isFile()) {
          System.out.println("CASE " + (j + 1) + " DISK " + f.getName()
              + " " + Arrays.toString(Files.readAllBytes(f.toPath())));
        }
      }
    }

    // J10: readExact (BUG-017, SAF) — incomplete / exact / ok
    byte[] a = Probe.readExact(new ByteArrayInputStream("abc".getBytes(StandardCharsets.UTF_8)), 5);
    System.out.println("CASE 10 REPLY " + (a == null ? "null" : "len=" + a.length));
    byte[] b = Probe.readExact(new ByteArrayInputStream("abcde".getBytes(StandardCharsets.UTF_8)), 5);
    System.out.println("CASE 10 EXACT " + (b == null ? "null" : new String(b, StandardCharsets.UTF_8)));
    byte[] c = Probe.readExact(new ByteArrayInputStream("abc".getBytes(StandardCharsets.UTF_8)), 3);
    System.out.println("CASE 10 OK " + (c == null ? "null" : new String(c, StandardCharsets.UTF_8)));
  }

  // __METHODS__
}
"""

methods = "\n".join(core) + "\n" + "\n".join(io) + "\n" + "\n".join(saf_io)
probe_src = probe.replace("  // __METHODS__", methods)

# --- assertions на v1-поведение ---
def expect(cond, msg):
    if not cond:
        print(f"FAIL: {msg}")
        sys.exit(1)
    print(f"PASS: {msg}")

with tempfile.TemporaryDirectory() as d:
    Path(d, "Probe.java").write_text(probe_src, encoding="utf-8")
    r = subprocess.run(
        ["java", "-Dfile.encoding=UTF-8", "--source", "11",
         str(Path(d, "Probe.java")), d],
        capture_output=True, text=True, timeout=30)
    out = r.stdout + r.stderr

print(out)

# J3: LIST sample A -> OK 1 (index.md)
expect("CASE 1 REPLY OK 1" in out, "J3: LIST sample A -> OK 1 (index.md)")
expect("index.md" in out, "J3: index.md в списке")

# J4: LIST тест -> OK 1
expect("CASE 2 REPLY OK 1" in out, "J4: LIST тест -> OK 1 (index.md)")

# J6: WRITE two words.md -> файл two words.md [97,98,99]
expect("CASE 3 DISK two words.md [97, 98, 99]" in out,
       "J6: two words.md сохранён [97,98,99]")

# J7: WRITE part.md 0 5 с 3 байтами -> ERR incomplete, файл не создан
expect("CASE 4 REPLY ERR incomplete" in out,
       "J7: недобор -> ERR incomplete")
expect("CASE 4 DISK part.md" not in out,
       "J7: part.md не создан при недоборе")

# J9: WRITE т.md -> т.md [97,98,99]
expect("CASE 5 DISK \u0442.md [97, 98, 99]" in out,
       "J9: т.md сохранён с правильным именем")


# J10: readExact (BUG-017, SAF)
expect("CASE 10 REPLY null" in out, "J10: readExact incomplete -> null")
expect("CASE 10 EXACT abcde" in out, "J10: readExact exact -> abcde")
expect("CASE 10 OK abc" in out, "J10: readExact 3 bytes -> abc")
print("=== PROBE_JAVA: ALL PASSED ===")
