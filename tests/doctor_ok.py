#!/usr/bin/env python3
"""doctor_ok: `python3 scripts/doctor.py` exits 0 in this env; all tools ok."""
import subprocess, sys

r = subprocess.run(["python3", "scripts/doctor.py"], capture_output=True, text=True, timeout=30)
print(r.stdout, end="")
if r.returncode != 0:
    print(r.stderr, end="")
    print("FAIL: doctor.py exit=%d" % r.returncode)
    sys.exit(1)

out = r.stdout
for line in ("[ok] go ", "[ok] python3 ", "[ok] node ", "[ok] make ", "[ok] wta ", "[ok] git ", "[ok] bash "):
    if line not in out:
        print("FAIL: missing %r in doctor output" % line)
        sys.exit(1)
if "DOCTOR: ALL OK" not in out:
    print("FAIL: no 'DOCTOR: ALL OK' in doctor output")
    sys.exit(1)

print("PASS: doctor exit 0, all tools ok")
print("=== DOCTOR_OK: ALL PASSED ===")
