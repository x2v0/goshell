# goshell Architecture

`goshell` — Android-бэкенд на Go. **LEGO-модель**: кубики (build tags) комбинируются, а не вкладываются.

**`sick`** — базис **`deepsick`** (`deepsick = sick + ctx`: DeepSeek-мост, stc-go, плагины, UI).

## 🎛 Две оси

| Ось | Значения | Что даёт |
|---|---|---|
| **Права** | `ro` / `rw` | RO-семантика (BUG-007): `readOnlyRepo`, `ErrReadOnly` → 405 |
| **UI** | headless / `web` | WebView + `embed` (HTML/CSS/JS) |

**APK** (7):

| APK | Пакет | Права | UI | Build tags |
|---|---|---|---|---|
| `base` | `com.x2v0.goshell.base` | — | — | (пустой скелет) |
| `goRO` | `com.x2v0.goshell.ro` | `ro` | headless | `!rw && !web` (clean) |
| `goROF` | `com.x2v0.goshell.rof` | `ro` | headless | `!rw && !web` (full) |
| `goRW` | `com.x2v0.goshell.rw` | `rw` | headless | `rw && !web` |
| `webRO` | `com.x2v0.goshell.webr` | `ro` | `web` | `!rw && web` |
| `webRW` | `com.x2v0.goshell.webrw` | `rw` | `web` | `rw && web` |
| `sick` | `com.x2v0.goshell.sick` | `rw` | `web` | `rw && web && sick` |

`variant`/`mode` — compile-time, `/api/options` отдаёт.

## 🧩 Кубики (build tags)

| Кубик | Build tag | Что включает | APK |
|---|---|---|---|
| **RO/RW** | `rw` | `safblob`, `shell.go`, `mcp_shell.go` | `goRW`/`webRW`/`sick` |
| **UI** | `web` | `embed` (HTML/CSS/JS) | `webRO`/`webRW`/`sick` |
| **sick** | `sick` | shell allow (auto) | `sick` |
| **webview-dbg** | отдельный модуль (`x2v0/webview-dbg`) | `Pages`, `Handler`, `JS`, CDP-клиент | `/api/devtools/json`, 6 `ui_*` |
| **mesh** | `sick` (`pkg/mesh`, `ygg`) | Yggdrasil-нод (встроенный, без демона) | `sick` (3 MCP: `mesh_status`, `mesh_lan`, `mesh_direct`) |
| **android-api** | отдельный модуль (`pkg/android-api/`) | `Process` + JSON-RPC | `/api/andr/*`, MCP `android`+`android_methods` |

**`shell` = `rw` + `-allow-shell` (runtime); `sick` — `allow = true` (compile-time).** `ro + -allow-shell` → `log.Fatal` (SRS SHELL-01).

## 🕸 Mesh (`pkg/mesh`, `ygg`, `sick`)

`ygg` (MIT, чистый Go) — встроенный Yggdrasil-нод. `mesh_sick.go` (`//go:build rw && web && sick`): `initMesh` + `initMCPMesh` (хуки).
- MCP: `mesh_status` (`{ok,address,connected}`), `mesh_lan` (`enabled,password`), `mesh_direct` (`action,peer`).
- `Makefile`: `server_sick` — `-ldflags="-s -w -checklinkname=0"` (нужно для `wlynxg/anet`).
- `AndroidApiImpl.java`: `biometrics`, `secureStorage`, `openURL` (W-6).

## 🪝 Compile-time hooks

`mcp.go` (общий) не знает про shell — хуки-переменные (`nil` в `ro`), `init()` в `rw`:

| Hook | Где | В `ro` | В `rw` |
|---|---|---|---|
| `mcpShellToolsFn` | `mcp.go` | `nil` | `func(ghRepos) []toolSpec` |
| `mcpShellCallFn` | `mcp.go` | `nil` | `func(ctx, w, req) bool` |
| `initMCPShellFn` | `mcp.go` | `nil` | `initMCPShell(shCfg)` |

`main.go` после `newShellCfg`: `if initMCPShellFn != nil { initMCPShellFn(shCfg) }`.

## 📂 Build Tags

- `//go:build !rw` — только `fs` (локальные файлы); `shellExec` нет.
- `//go:build rw` — `safblob`, `shell.go` (`shellExec`/`shellDenied`/`truncate`), `mcp_shell.go`.
- `//go:build web` — `embed` UI.
- `shellcfg.go` — без тега (`shellCfg`, `newShellCfg`, `defaultShellAllow`).
- `variant_*.go` — `goRO`/`goRW`/`webRO`/`webRW`/`sick`.

## 📡 IPC v1 (Go ↔ Java, `safblob`)

Контракт — `docs/IPC-v1.md`: `<op> <relLen> <rel>\n` + тело; `READ`/`WRITE`/`LIST`; ответ `OK <n>` / `ERR <code> <msg>`; побайтовый разбор.

## 🔌 REST API

Защищено токеном: `Authorization: Bearer <token>` (`?token=` → 401). Пустой `-token ""` → `log.Fatal`.

- `GET /api/logs` — до 500 строк.
- `GET /api/files` — список (`dir`); `?path=` — содержимое; `POST /api/files` (`requestId` обязателен).
- `GET /api/options` — `Options` (root, mode, variant, version, endpoints, github, shell, storage).
- `GET /api/events` — SSE (`?topic=`, `?lastId=`, `?wait=25s` long-poll).
- `GET /api/ws` — WebSocket (RFC 6455).
- `GET /api/devtools/json` — webview-dbg.
- `GET /api/andr/<method>` — 71 android-api.
- `GET /api/saf` — planned.
- Неизвестные `/api/*` → 404.

## 🔔 События (`events.go`)

`Bus` — `subs map[string][]chan Event`, `ring` (100), `nextID`.
- `Emit(topic, data any)` — `Event{ID, Topic, TS, Data}` → ring + subs (`*` wildcard, дедуп, non-blocking).
- `Subscribe(topics, lastID)` — `lastID > 0` → replay.
- `RegisterEventType(EventType{Topic, Data, Comment})` / `EventTypes()` — реестр.

**Топики:** `file`, `log`, `build`, `repo`, `ui.error`, `android.battery`, `android.network`, `android.theme`, `android.screen-lock`, `android.low-memory`. `*` — wildcard.

**events.Android.*** — 5 типов (battery, network, theme, screen-lock, low-memory) — polling (`-poll-events`, `-poll-interval`).

**Транспорт:** SSE, long-polling, WebSocket.

## 🌐 WebSocket (`ws.go`)

`/api/ws` — stdlib, zero deps. Handshake (SHA-1+GUID), фреймы 7/16/64-bit, mask/unmask, `wmu` mutex, `?read=0`, Close (1000/1009), `maxFrameSize` (1 MiB), `sync.Pool`, Ping (30s).

## 🐙 GitHub Repository (`pkg/repository/github`) + DoH (`pkg/dns`)

`Repository` — второй источник (`github://owner/repo?branch=main`).
- `List(ctx, dir)` — tree recursive → фильтр.
- `Get(ctx, path)` — `doETag` (`If-None-Match` → 304 → кэш) → base64/raw.
- `Save(ctx, path, data)` → commit (GET sha → PUT contents). Без `GITHUB_TOKEN` → `ErrReadOnly`. 409 → `ErrUnknownResult`.
- Кэш tree (TTL 60s), content (TTL 30s), ETag, `ensureBranch` (default_branch).
- `GITHUB_TOKEN` (env), `GITHUB_API_BASE` (mock), `User-Agent: goshell`, timeout 30s.
- **DoH** (`pkg/dns`): `https://1.1.1.1/dns-query`, `DialContext`, кэш 5m, fallback.

## 🧠 MCP (`/mcp`, JSON-RPC 2.0, stateless `2026-07-28`)

`POST /mcp` — auth Bearer; `GET` → 405; без Bearer → 401.
- `server/discover` — `protocolVersion`, `serverInfo`, `capabilities`.
- `tools/list` — **33 tools** (с `-gh` + `-allow-shell`).
- `tools/call` — вызов.

**Tools:** `file_*` (3), `gh_*` (19), `android`+`android_methods` (2), `shell_exec` (hook, rw), `emit_event`/`wait_for_event` (2), `ui_*` (6).

**`ui_*`** (webview-dbg CDP): `ui_dom_html`, `ui_dom_query`, `ui_js_eval`, `ui_click`, `ui_type`, `ui_screenshot_dom`.

**Stateless** — без сессий; `_meta` в запросе.

## 🧩 MCP (`pkg/mcp/`, `Register` — everything is plugin)

- `pkg/mcp/` — ядро: `MCP` (`New`, `Register(Tool)`, `Tools()`, `Handle`), `Tool` (`ToolSpec` + `Handler`), `Options`, `IdemResult`/`IdemGet`/`IdemPut`.
- **33 tools** — плагины (`Register`): `mcp_tools_file.go` (3), `mcp_tools_gh.go` (19), `mcp_tools_andr.go` (2), `mcp_tools_events.go` (2), `mcp_tools_ui.go` (6), `mcp_shell.go` (1, `rw`), `mesh_sick.go` (3, `sick`).
- `/mcp` → `m.Handle` (`server/discover`, `tools/list`, `tools/call`).
- Новый tool — `m.Register(mcp.Tool{...})` — без правки ядра.

## 🔔 Events (`pkg/events/`)

- `pkg/events/` — `events.go` (`Bus`, `Emit`, `Subscribe`, `RegisterEventType`, `EventTypes`), `ws.go` (`Handler`), `android_events.go` (`StartAndroidEvents`), `sse.go` (`SSEHandler`), `events_test.go`.
- `cmd/server/main.go` — `/api/events` → `events.SSEHandler(bus)`, `/api/ws` → `events.Handler(bus)`.

## 🐚 Shell (`shell.go`, `shellcfg.go`, `mcp_shell.go`)

`shell_exec` — MCP (только `rw` + `-allow-shell`; в `sick` — `allow=true`).
- `shellcfg.go` — `shellCfg`, `defaultShellAllow`, `newShellCfg`.
- `shell.go` (`//go:build rw`) — `shellDenied`, `shellExec`, `truncate`, `shellResult`.
- `mcp_shell.go` (`//go:build rw`) — `initMCPShell(shCfg)`.
- Whitelist: `go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta` + `-shell-allow`.
- Deny: `rm`/`rmdir`/`shutdown`/`reboot`/`kill`/`killall`/`pkill`/`dd`/`mkfs`/`chmod`/`chown`/`chroot`/`mount`/`umount`; `git --force`/`-f`/`--mirror`, `git push --delete`/`-d`.
- Без `sh -c`; cwd внутри `root`; timeout 30s (max 120s); max-output 256KB.

## 🌐 webview-dbg (`x2v0/webview-dbg`)

CDP-клиент: `Pages`, `Handler`, `JS`, `NormalizeWS`, `Eval`, `HTML`, `Query`, `Click`, `Type`, `DomTree` (`cdp.go`), свой WS-клиент (`ws.go`, abstract socket).
В `goshell`: `/api/devtools/json` + 6 `ui_*` MCP.

## 🤖 android-api (`pkg/android-api/`, `Process` + JSON-RPC, `dev.mtapi`)

71 метод: battery, wifi, sms, camera, sensors, apps, logcat, theme, screenLock, lowMemory, biometrics, secureStorage, openURL, …
- Java (`goshell/android/`, `dev.mtapi`): `AndroidAPI`, `AndroidApiImpl`, `JavaBridge`, `MainActivity`.
- Go (`pkg/android-api/`): `android_api.go` (`//go:build android`), `android_mock.go` (`!android`).
- `Methods()` — 71 метод (в `android_api.go` и `android_mock.go`).
- MCP: `android` + `android_methods`.
- REST: `/api/andr/<method>`.

## 🧩 Plugin-идеология (deepsick)

`goshell` — ядро (Go server + `Repository` + Java bridge). Расширения — рядом: `webview-dbg`, `dsh-deepseek`.
`deepsick = sick + ctx` (`ctx`: DeepSeek-мост, stc-go, плагины, UI).
**Контракт:** `docs/IPC-v1.md`, REST API, MCP (`/mcp`, 33 tools).
**Build tags:** `rw`, `web`, `sick`. `shell` — не тег (`rw` + `-allow-shell`). RO-семантика на сборке.

**Архитектура `ctx`-плагинов (`stc-go`):** все кубики `goshell` = `ctx`-плагины (`stc-go` fibers). Пример — `mesh`:

| Кубик `goshell` | `stc-go` плагин (`goshell-plugins`) | Что даёт |
|---|---|---|
| `mesh` (`ygg`) | `mesh` | 3 MCP (`mesh_status`/`mesh_lan`/`mesh_direct`) |
| `android-api` (71) | `android` | MCP `android`+`android_methods`, REST `/api/andr/*` |
| `dns` (DoH) | `dns` | DoH для `github` |
| `webview-dbg` (CDP) | `webview-dbg` | 6 `ui_*` MCP |
| `shell` | `shell` | MCP `shell_exec`, REST `/shell` |
| `events` | `events` | `Bus`, `emit_event`/`wait_for_event`, SSE/WS |
| `github` | `github` | `gh_*` 19 MCP |
| `mcp` | `mcp` | `/mcp` JSON-RPC 2.0 |
| `safblob` | `safblob` | SAF (Unix-сокет) |
| `sick` | `sick` | базис APK (rw+web+shell allow) |


**Правило:** каждый кубик `goshell` (`sick`) — `stc-go` fiber (`Component`/`Inverse`) — revertible effects (LIFO), reactive coeffects (`Inject`), hot-reload. Не меняем ядро — добавляем fiber. Внутри плагина — свои MCP-инструменты.

**Плагины — внешние** (`github.com/x2v0/goshell-plugins`), **не** в deepsick. deepsick — **оркестратор** (`root.Load(...)` — импорт из `goshell-plugins`). Кубики `goshell` (`pkg/<name>`) — compile-time; плагины `goshell-plugins` — runtime (импорт кубика).

**Плагин использует `import` кубика** (не переписывает логику): `github.com/x2v0/goshell/pkg/<name>` → `stc.Component{Name, Apply}` → `ctx.Effect(func() stc.Inverse { ... return func() error { return Close() } })`. Пример — `mesh`: `cmd/core/mesh_plugin.go` → `import "github.com/x2v0/goshell/pkg/mesh"` → `mesh.Init()` / `mesh.Close()`.
Если кубик ещё в `cmd/server/` (`package main` — `shell`, `mcp`, ...) — сначала вынести в `pkg/<name>/`, затем плагин в **`goshell-plugins`** (как `mesh`/`events`).

**Универсальность:** параметры плагина — env (не хардкод; `GITHUB_URL`, ...); если не задано — плагин пропускается (log), не падает; ошибка init — log, не падает (как `mesh`/`android-api`/`dns`).

## 🧪 Тесты

- Go unit: `test-unit` (4 tag-комбинации).
- REST: `test-goRO`, `test-goRW`, `test-webRO`, `test-webRW`, `test-andr`.
- IPC: `test-ipc`, `test-token`, `test-contract`, `test-idem`.
- События: `test-sse`, `test-events`, `test-ws`, `test-events-android`.
- GitHub: `test-github`, `test-github-write`, `test-github-cache` (+ real).
- MCP: `test-mcp`, `test-mcp-github`, `test-mcp-shell`, `test-mcp-android`, `test-mcp-events`, `test-mcp-ui`, `test-options`, `test-shell-ro`.
- Demo/reactive: `test-demo-pages`, `test-reactive-ui`.
- Другое: `test-bindings-events`, `test-doctor`.
- `make tests` — 25+ целей.

## 📚 Ссылки

- `goshell-plugins` — внешние `stc-go` плагины (`https://github.com/x2v0/goshell-plugins`).
- `BUGS.txt` — реестр (BUG-007…021 + CFG-02).
- `docs/IPC-v1.md` — контракт Go ↔ Java.
- `docs/SHELL-PLUGIN.md` — `shell` как платформа плагинов (Termux → TTY, proot ❌).
- `ROADMAP.md` — фокус `sick` → `deepsick`.
