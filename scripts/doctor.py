#!/usr/bin/env python3
"""doctor: check goshell environment (tools, files, versions).

Exit 0 if all present, 1 otherwise. Pure stdlib (no grep/awk/head/tail).
"""
import shutil
import subprocess
import sys
import pathlib

# (name, version_cmd)
TOOLS = [
    ("go",      ["go", "version"]),
    ("python3", ["python3", "--version"]),
    ("node",    ["node", "--version"]),
    ("make",    ["make", "--version"]),
    ("wta",     ["wta", "--version"]),
    ("git",     ["git", "--version"]),
    ("bash",    ["bash", "--version"]),
]

# files / dirs required for goshell
PATHS = [
    "app/go",
    "app/go/cmd/server",
    "tests",
    "scripts",
    "Makefile",
    "wta-base.yaml",
    "wta-goRO.yaml",
    "wta-goROF.yaml",
    "wta-goRW.yaml",
    "wta-sick.yaml",
    "wta-webRO.yaml",
    "wta-webRW.yaml",
]

missing = 0

def check_tool(name, cmd):
    global missing
    if shutil.which(name) is None:
        print("[missing] %s (not in PATH)" % name)
        missing += 1
        return
    ver = "?"
    try:
        r = subprocess.run(cmd, capture_output=True, text=True, timeout=5)
        out = (r.stdout or r.stderr or "").strip()
        # first line, trimmed
        ver = out.splitlines()[0].strip() if out else "?"
    except Exception as e:
        ver = "error: %s" % e
    print("[ok] %s (%s)" % (name, ver))

def check_path(p):
    global missing
    if pathlib.Path(p).exists():
        print("[ok] %s" % p)
    else:
        print("[missing] %s" % p)
        missing += 1

print("=== doctor: tools ===")
for name, cmd in TOOLS:
    check_tool(name, cmd)

print("")
print("=== doctor: files ===")
for p in PATHS:
    check_path(p)

print("")
if missing:
    print("DOCTOR: %d missing" % missing)
    sys.exit(1)
print("DOCTOR: ALL OK")
sys.exit(0)
