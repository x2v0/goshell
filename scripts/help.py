#!/usr/bin/env python3
import pathlib

files = ["Makefile", "test-unit.mk", "test-go.mk", "test-web.mk",
         "test-api.mk", "test-github.mk", "test-mcp.mk", "test-misc.mk"]

rows = []
for fn in files:
    f = pathlib.Path(fn)
    if not f.exists():
        continue
    for line in f.read_text(encoding="utf-8").splitlines():
        if "##" not in line:
            continue
        if line.startswith("#") or line.startswith("\t") or line.startswith(" "):
            continue
        head, _, desc = line.partition("##")
        if ":" not in head:
            continue
        target = head.split(":", 1)[0].strip()
        if not target:
            continue
        rows.append((target, desc.strip(), fn))

print("Usage: make <target>")
print()
print("Targets:")
for target, desc, fn in rows:
    print("  %-22s %s" % (target, desc))
print()
print("Build dir: build")
