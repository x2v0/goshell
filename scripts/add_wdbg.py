#!/usr/bin/env python3
"""add_wdbg.py — автоматически добавить webview-dbg (wdbg) в WebView-UI goshell.

Идемпотентно (повторный запуск — skip, если уже есть).
Что делает:
  1. cmd/server/ui_web.go — /ui/debug.js handler -> webviewdbg.JS() + import
  2. cmd/server/ui/index.html — <script src="/ui/debug.js"> + #wdbg-fab + #wdbg-panel
  3. cmd/server/ui/style.css — .wdbg-fab + .wdbg-panel
  4. cmd/server/ui/app.js — IIFE wdbg (toggle + panel: DOM/logs/net/eval)

Usage:
  python3 scripts/add_wdbg.py            # cwd = goshell root
  python3 scripts/add_wdbg.py --root DIR
"""
import argparse
import os
import sys


def read(p):
    with open(p, "r", encoding="utf-8") as f:
        return f.readlines()


def write(p, L):
    with open(p, "w", encoding="utf-8") as f:
        f.writelines(L)


def insert_after(L, anchor, block):
    assert anchor in L, "anchor not found: %r" % anchor
    i = L.index(anchor)
    L[i + 1:i + 1] = block
    assert L[i + 1] == block[0], "insert failed"
    return L


def insert_before(L, anchor, block):
    assert anchor in L, "anchor not found: %r" % anchor
    i = L.index(anchor)
    L[i:i] = block
    assert L[i] == block[0], "insert failed"
    return L


def add_ui_web(root):
    P = os.path.join(root, "cmd/server/ui_web.go")
    L = read(P)
    text = "".join(L)
    changed = False
    if '"github.com/x2v0/webview-dbg"' not in text:
        L = insert_after(L, '\t"strings"\n', ['\twebviewdbg "github.com/x2v0/webview-dbg"\n'])
        changed = True
    if "/ui/debug.js" not in text:
        block = [
            '\tmux.HandleFunc("/ui/debug.js", func(w http.ResponseWriter, r *http.Request) {\n',
            '\t\tw.Header().Set("Content-Type", "application/javascript")\n',
            '\t\tw.Write([]byte(webviewdbg.JS()))\n',
            '\t})\n',
            '\n',
        ]
        L = insert_before(L, "\tif dev {\n", block)
        changed = True
    if changed:
        write(P, L)
        print("OK: ui_web.go — /ui/debug.js + import")
    else:
        print("skip: ui_web.go (already)")


def add_index(root):
    P = os.path.join(root, "cmd/server/ui/index.html")
    L = read(P)
    text = "".join(L)
    changed = False
    if "/ui/debug.js" not in text:
        L = insert_before(L, '    <script src="/ui/mock.js"></script>\n', ['    <script src="/ui/debug.js"></script>\n'])
        changed = True
    if "wdbg-fab" not in text:
        block = [
            '    <button id="wdbg-fab" title="webview-dbg (CDP: DOM/logs/net/eval)">🪲 wdbg</button>\n',
            '    <div id="wdbg-panel" class="wdbg-panel" style="display:none;">\n',
            '        <div class="wdbg-head"><span>wdbg — __WEBVIEW_DBG__</span><button id="wdbg-close">×</button></div>\n',
            '        <div class="wdbg-tabs">\n',
            '            <button data-wtab="dom">DOM</button>\n',
            '            <button data-wtab="logs">Logs</button>\n',
            '            <button data-wtab="net">Net</button>\n',
            '            <button data-wtab="eval">Eval</button>\n',
            '        </div>\n',
            '        <pre id="wdbg-out" class="terminal"></pre>\n',
            '        <div id="wdbg-eval-row" style="display:none;">\n',
            '            <input id="wdbg-eval-in" placeholder="JS expr" style="flex:1; padding:6px;">\n',
            '            <button id="wdbg-eval-btn" class="btn">Run</button>\n',
            '        </div>\n',
            '    </div>\n',
        ]
        L = insert_before(L, "</body>\n", block)
        changed = True
    if changed:
        write(P, L)
        print("OK: index.html — debug.js + wdbg-fab + wdbg-panel")
    else:
        print("skip: index.html (already)")


def add_css(root):
    P = os.path.join(root, "cmd/server/ui/style.css")
    L = read(P)
    if ".wdbg-fab" in "".join(L):
        print("skip: style.css (already)")
        return
    L.append("\n")
    L.append("/* wdbg — floating button + panel (webview-dbg / CDP) */\n")
    L.append(".wdbg-fab {\n    position: fixed; right: 16px; bottom: 16px; z-index: 1000;\n    background: var(--accent); color: #fff; border: none; border-radius: 999px;\n    padding: 10px 14px; font-weight: 700; cursor: pointer;\n    box-shadow: 0 4px 12px rgba(0,0,0,0.2);\n}\n")
    L.append(".wdbg-panel {\n    position: fixed; right: 16px; bottom: 70px; z-index: 1001;\n    width: min(92vw, 420px); max-height: 70vh; overflow: auto;\n    background: var(--surface); border: 1px solid var(--border);\n    border-radius: var(--radius); box-shadow: 0 8px 24px rgba(0,0,0,0.25);\n    padding: 10px;\n}\n")
    L.append(".wdbg-head { display: flex; justify-content: space-between; align-items: center; font-weight: 700; margin-bottom: 6px; }\n")
    L.append(".wdbg-head button { background: transparent; border: none; font-size: 18px; cursor: pointer; }\n")
    L.append(".wdbg-tabs { display: flex; gap: 6px; margin-bottom: 6px; flex-wrap: wrap; }\n")
    L.append(".wdbg-tabs button { border: 1px solid var(--border); background: var(--bg); border-radius: 6px; padding: 4px 8px; cursor: pointer; font-size: 0.8rem; }\n")
    write(P, L)
    print("OK: style.css — .wdbg-fab + .wdbg-panel")


def add_app_js(root):
    P = os.path.join(root, "cmd/server/ui/app.js")
    L = read(P)
    if "wdbg-fab" in "".join(L):
        print("skip: app.js (already)")
        return
    L.append("\n")
    L.append("// ---- wdbg (webview-dbg: __WEBVIEW_DBG__ — DOM/logs/net/eval) ----\n")
    L.append("(function(){\n")
    L.append("  var fab = document.getElementById('wdbg-fab');\n")
    L.append("  var panel = document.getElementById('wdbg-panel');\n")
    L.append("  if (!fab || !panel) return;\n")
    L.append("  var out = document.getElementById('wdbg-out');\n")
    L.append("  var evalRow = document.getElementById('wdbg-eval-row');\n")
    L.append("  var evalIn = document.getElementById('wdbg-eval-in');\n")
    L.append("  var evalBtn = document.getElementById('wdbg-eval-btn');\n")
    L.append("  var cur = 'dom';\n")
    L.append("  function dbg() { return window.__WEBVIEW_DBG__; }\n")
    L.append("  function render(tab) {\n")
    L.append("    cur = tab;\n")
    L.append("    if (!dbg()) { out.textContent = 'debug.js not loaded'; return; }\n")
    L.append("    if (tab === 'dom') { try { out.textContent = JSON.stringify(dbg().domTree(4), null, 2); } catch(e) { out.textContent = 'err: '+e; } }\n")
    L.append("    else if (tab === 'logs') { out.textContent = JSON.stringify(dbg().logs().slice(-50), null, 2); }\n")
    L.append("    else if (tab === 'net') { out.textContent = JSON.stringify(dbg().net().slice(-30), null, 2); }\n")
    L.append("    else if (tab === 'eval') { evalRow.style.display = 'flex'; out.textContent = 'Enter JS and press Run'; }\n")
    L.append("    if (tab !== 'eval') evalRow.style.display = 'none';\n")
    L.append("  }\n")
    L.append("  fab.addEventListener('click', function(){ var open = panel.style.display !== 'none'; panel.style.display = open ? 'none' : 'block'; if (!open) render(cur); });\n")
    L.append("  document.getElementById('wdbg-close').addEventListener('click', function(){ panel.style.display = 'none'; });\n")
    L.append("  panel.querySelectorAll('[data-wtab]').forEach(function(b){ b.addEventListener('click', function(){ render(b.dataset.wtab); }); });\n")
    L.append("  if (evalBtn) evalBtn.addEventListener('click', async function(){ if (!dbg()) { out.textContent = 'debug.js not loaded'; return; } try { var v = await dbg().eval(evalIn.value); out.textContent = typeof v === 'string' ? v : JSON.stringify(v, null, 2); } catch(e) { out.textContent = 'err: '+e; } });\n")
    L.append("})();\n")
    write(P, L)
    print("OK: app.js — wdbg IIFE (toggle + panel)")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=".", help="goshell root (default: cwd)")
    args = ap.parse_args()
    root = args.root
    for f in ("cmd/server/ui_web.go", "cmd/server/ui/index.html",
              "cmd/server/ui/style.css", "cmd/server/ui/app.js"):
        if not os.path.exists(os.path.join(root, f)):
            print("ERROR: not goshell root (missing %s)" % f)
            sys.exit(1)
    add_ui_web(root)
    add_index(root)
    add_css(root)
    add_app_js(root)
    print("OK: add_wdbg — done")
    print("next: go build -tags web ./... && make release")


if __name__ == "__main__":
    main()
