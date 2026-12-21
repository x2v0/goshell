#!/usr/bin/env python3
"""demo_pages: docs/demo/ (GitHub Pages mock demo).

Checks:
- docs/demo/index.html exists
- no absolute /ui/ paths (must be relative for GitHub Pages)
- GOSHELL_MOCK = true set (auto-mock)
- all referenced assets exist: style.css, mock.js, bindings.js, app.js
- README.md exists with Pages instructions
"""
import sys, os, re

DST = "docs/demo"

def expect(cond, msg):
    if not cond:
        print("FAIL: " + msg)
        sys.exit(1)
    print("PASS: " + msg)

expect(os.path.isdir(DST), "docs/demo/ exists")
idx = os.path.join(DST, "index.html")
expect(os.path.exists(idx), "docs/demo/index.html exists")

html = open(idx, encoding="utf-8").read()
expect("/ui/" not in html, "no absolute /ui/ paths in index.html")
expect("window.GOSHELL_MOCK = true" in html, "GOSHELL_MOCK = true (auto-mock)")
expect("mock.js" in html, "mock.js referenced")

for name in ("style.css", "mock.js", "bindings.js", "app.js"):
    expect(os.path.exists(os.path.join(DST, name)), "docs/demo/%s exists" % name)

readme = os.path.join(DST, "README.md")
expect(os.path.exists(readme), "docs/demo/README.md exists")
r = open(readme, encoding="utf-8").read()
expect("Settings" in r and "Pages" in r, "README: Pages instructions")
expect("x2v0.github.io/goshell/demo/" in r, "README: demo URL")

print("=== DEMO_PAGES: ALL PASSED ===")
