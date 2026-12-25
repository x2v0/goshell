# ROADMAP.md — goshell (LEGO) → sick (базис deepsick)

> **Фокус:** `sick` — все кубики для `deepsick` (hardware + software + externals).
> **`deepsick` = `sick` + `ctx`** (DeepSeek-мост, stc-go, плагины, UI).
> **WebView** — отложено (после deepsick).
> **`wta`** — external (`pkg install`), не кубик.

## Сделано (✅)
- W-1..W-6, W-8, W-14 — MCP (`emit_event`/`wait_for_event`, `ui_*`), typed events, doctor, `android.*` events, `android-api` 71, demo, reactive UI.
- M-2/M-3 (jsdom) — ⛔ cancelled.
- W-7 (Wails in-process) — ⛔ cancelled.

## Отложено (после deepsick)
- W-15 (golden Playwright) — не работает (Chromium ≠ WebView).
- W-16 (DevTools — через webview-dbg).
- W-17 (hot reload state).
- W-19 (error boundary).

## Сейчас — sick (базис deepsick)

### Hardware
- ✅ `android-api` 71 метод (`/andr/*`, MCP `android`+`android_methods`).
- ✅ `events.Android.*` (battery/network/theme/screen-lock/low-memory) — polling.
- ✅ `webview-dbg` — CDP (`ui_*` MCP).

### Software
- ✅ `shell` — MCP `shell_exec` (whitelist: `go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta`).
- ✅ `github` — `gh_*` 22 tools.
- ✅ `MCP` — 33 tools.
- ✅ `REST` — `/api/*`, `/api/events` SSE, `/api/ws` WS, `/mcp`.
- ✅ **`mesh`** (`ygg`) — Yggdrasil-нод, 3 MCP tools (`mesh_status`/`mesh_lan`/`mesh_direct`); `-checklinkname=0`.
- ✅ **`/shell` REST** — для автоматизации (deepsick Go) — `POST /shell` (`{cmd, args, cwd, timeout}` → `{stdout, stderr, exit_code}`).
- ✅ **Пример «from scratch to APK»** — документ + тест (`gh repo create` → `go mod init` → `make apk` → `gh release create` → GitHub Actions).
- ⏳ **GitHub Actions** — CI workflow (Ubuntu + Android SDK + `wta build`).

### Externals (универсальность)
- `go`, `python3`, `node`, `wta` — через `pkg install` (не embedded).
- `shell_exec` (MCP) — whitelist — `go`, `python3`, `wta` уже есть.
- `/shell` (REST) — тот же whitelist, для автоматизации.

## P2/P3 (остальное)
- W-9..W-13 (auto-updater, profiles, file assoc, AGENTS.md, application.Mobile).
- F1–F6 (shell_explain, gh_bulk, webview-dbg UI, sandbox, audit log, release).
