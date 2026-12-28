# goshell

**Универсальный Android-бэкенд на Go** — LEGO-модель: кубики (build tags) комбинируются.

**`sick`** — базис **`deepsick`** (template): все кубики для hardware + software + externals.

## Что умеет (фичи смартфона) — с минимальными permissions

- **android-api (71 метод):** battery, wifi, sms, camera, sensors, apps, logcat, theme, screenLock, lowMemory, biometrics, secureStorage, openURL, … — `Process` + JSON-RPC (`JavaBridge`, пакет `dev.mtapi`).
- **REST `/api/andr/<method>`** — те же 71 метод по HTTP.
- **MCP `android` + `android_methods`** — те же методы для LLM.
- **webview-dbg** — CDP (`ui_dom_html`, `ui_dom_query`, `ui_js_eval`, `ui_click`, `ui_type`, `ui_screenshot_dom`) — 6 `ui_*` MCP.
- **events.Android.*** — 5 типов (battery, network, theme, screen-lock, low-memory) — polling (`-poll-events`, `-poll-interval`).
- **shell_exec** (`rw` + `-allow-shell`, в `sick` — auto) — whitelist (`go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta`), без `sh -c`, cwd внутри root.
- **mesh (`ygg`)**: встроенный Yggdrasil-нод — `mesh_status`, `mesh_lan`, `mesh_direct` (MCP, `sick`).
- **GitHub** (`gh_*`, 19 tools) + **DoH** (без VPN).
- **MCP `/mcp`** — JSON-RPC 2.0 (stateless 2026-07-28) — **33 tools** (с `-gh` + `-allow-shell`).
- **SSE/WS** — `/api/events`, `/api/ws` (три представления `Bus`).
- **Externals:** `go`, `python3`, `node`, `wta` — через `pkg install` (не embedded); `wta` — external, не кубик.

**Минимальные permissions:** в манифесте — только `INTERNET` + `FOREGROUND_SERVICE`. Остальные — runtime, по запросу (`AndroidPermissions.java`, 18+ dangerous). Файлы — SAF (Unix-сокет) без `READ_EXTERNAL_STORAGE`/`MANAGE_EXTERNAL_STORAGE`.

## 🏗 APK (7)

| APK | Пакет | Что |
|---|---|---|
| `base` | `com.x2v0.goshell.base` | Пустой скелет |
| `goRO` | `com.x2v0.goshell.ro` | Headless, clean (шаблон) |
| `goROF` | `com.x2v0.goshell.rof` | Headless, full |
| `goRW` | `com.x2v0.goshell.rw` | Headless + SAF Write |
| `webRO` | `com.x2v0.goshell.webr` | WebView UI + RO |
| `webRW` | `com.x2v0.goshell.webrw` | WebView UI + SAF Write |
| `sick` | `com.x2v0.goshell.sick` | webRW + shell allow (базис `deepsick`) |

Build tags: `rw` (SAF), `web` (embed UI), `sick` (shell allow). `variant`/`mode` — compile-time, `/api/options` отдаёт.

## 🚀 Сборка

    make release   # clean + 5 APK + verify + inspect
    make all       # 5 APK (base, goRO, goRW, webRO, webRW)
    make help      # список целей

## 🧪 Тесты

    make tests     # Go unit ×4 + Python integration (25+ целей)

**MCP:** `test-mcp` (13), `test-mcp-github` (32), `test-mcp-shell` (15), `test-mcp-android` (71), `test-mcp-events` (emit_event/wait_for_event), `test-mcp-ui` (6 ui_*), `test-options` (33).

**События:** `test-sse`, `test-events`, `test-ws`, `test-events-android` (5 android.*).

**GitHub:** `test-github`, `test-github-write`, `test-github-cache` (+ real).

**Demo/reactive:** `test-demo-pages` (docs/demo/), `test-reactive-ui` (EventSource).

**Другое:** `test-ipc`, `test-token`, `test-contract`, `test-idem`, `test-shell-ro`, `test-bindings-events`, `test-doctor`.

## 🔌 REST API

Защищено токеном: `Authorization: Bearer <token>` (`?token=` → 401). Пустой `-token ""` → `log.Fatal`.

- `GET /api/logs` — до 500 строк (in-memory ring).
- `GET /api/files` — список (`dir`); `?path=` — содержимое; `POST /api/files` — сохранить (`requestId` обязателен).
- `GET /api/options` — `root`, `mode`, `variant`, `version`, `endpoints`, `github`, `shell`, `storage`.
- `GET /api/events` — SSE (`?topic=`, `?lastId=`, `?wait=25s` long-poll).
- `GET /api/ws` — WebSocket (RFC 6455).
- `GET /api/devtools/json` — webview-dbg (abstract socket).
- `GET /api/andr/<method>` — 71 метод android-api.
- `GET /api/saf` — planned.
- Неизвестные `/api/*` → 404.

## 🔔 События (`events.go`)

`Bus` — in-memory: `subs`, `ring` (100), `nextID`. `Emit(topic, data)` → `Event{ID, Topic, TS, Data}` → ring + subs (`*` wildcard). `Subscribe(topics, lastID)` — replay. `RegisterEventType` / `EventTypes` — реестр (W-2).

**Топики:** `file`, `log`, `build`, `repo`, `ui.error`, `android.battery`, `android.network`, `android.theme`, `android.screen-lock`, `android.low-memory`. `*` — wildcard.

**events.Android.*** — 5 типов (battery, network, theme, screen-lock, low-memory) — polling (`-poll-events`, `-poll-interval`).

**Транспорт:** SSE, long-polling, WebSocket.

## 🧠 MCP (`/mcp`, JSON-RPC 2.0, stateless `2026-07-28`)

> **Ядро** — `pkg/mcp/` (`MCP`, `Register`, `Handle`). **33 tools** — плагины (`mcp_tools_*.go` — `Register`). Новый tool — `m.Register(mcp.Tool{...})`.

`POST /mcp` — auth Bearer; `GET` → 405; без Bearer → 401.

- `server/discover` — `protocolVersion`, `serverInfo`, `capabilities`.
- `tools/list` — **33 tools** (с `-gh` + `-allow-shell`): `file_*` (3), `gh_*` (19), `android`+`android_methods` (2), `shell_exec` (1), `emit_event`+`wait_for_event` (2), `ui_*` (6).
- `tools/call` — вызов.

**`ui_*`** (webview-dbg CDP): `ui_dom_html`, `ui_dom_query`, `ui_js_eval`, `ui_click`, `ui_type`, `ui_screenshot_dom`.

**`shell_exec`** (rw + `-allow-shell`, в `sick` — auto): `{cmd, args?, cwd?, timeout?}` → `{stdout, stderr, exit_code, truncated?, timed_out?}`.

**Stateless** — без сессий; `_meta` в запросе.

## 🐚 Shell (`shell.go`, `shellcfg.go`, `mcp_shell.go`)

`shell_exec` — MCP (только `rw` + `-allow-shell`; в `sick` — `allow=true`).
Whitelist: `go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta` + `-shell-allow`.
Deny: `rm`/`rmdir`/`shutdown`/`reboot`/`kill`/`killall`/`pkill`/`dd`/`mkfs`/`chmod`/`chown`/`chroot`/`mount`/`umount`; `git --force`/`-f`/`--mirror`, `git push --delete`/`-d`.
Без `sh -c`; cwd внутри `-root`; timeout 30s (max 120s); max-output 256KB.

## 🌐 webview-dbg (`x2v0/webview-dbg`, отдельный модуль)

CDP-клиент: `Pages`, `Handler`, `JS`, `Eval`, `HTML`, `Query`, `Click`, `Type`, `DomTree` (`cdp.go`), свой WS-клиент (`ws.go`, abstract socket).
В `goshell`: `/api/devtools/json` + 6 `ui_*` MCP.

## 🔐 Безопасность

- `Authorization: Bearer <token>` — единственный способ (`?token=` → 401).
- Пустой `-token ""` → отказ старта.
- `/api/files`: `GET`/`POST`; прочие → 405 + `Allow`.
- `/api/options`: `mode`, `variant`, `version`, `root`, `endpoints`.
- `/api/ws`: `GET` только (405); auth как REST.

## 📊 Статус (v0.1.8)

- **7 APK**: `base`, `goRO`, `goROF`, `goRW`, `webRO`, `webRW`, `sick`.
- **android-api** — 71 метод.
- **MCP** — 33 tools (с `-gh` + `-allow-shell`).
- **events.Android.*** — 5 типов.
- **reactive UI** — EventSource (`app.js`, `mock.js` FakeEventSource).
- **demo** — `docs/demo/` (GitHub Pages).
- **doctor** — `make doctor`.
- **typed events** — `RegisterEventType`, `events.d.ts`.
- **webview-dbg** — CDP клиент.

## 🧩 Философия

- **100% Termux** — без ПК, без `/tmp`.
- **Zero dependencies** — stdlib.
- **Универсальность** — любой топик, любой транспорт, один `Bus`.
- **RO-семантика на сборке** — `goRO` физически не может писать.
- **Хипп** — любая ошибка → тест.
- **все кубики goshell = `ctx`-плагины (`stc-go` fibers)** — **внешние** (`github.com/x2v0/goshell-plugins`), **не** в deepsick — пример: `mesh` (`ygg`, 3 MCP), `events` (`Bus`, SSE/WS)
- **deepsick — оркестратор** — `root.Load(...)` — импорт из `goshell-plugins`
- **`sick` — базис `deepsick`** — `deepsick = sick + ctx`.

## 📚 Документация

- `ARCHITECTURE.md` — LEGO, build tags, API, MCP, events, ws, github, dns, shell, webview-dbg, android-api.
- `ROADMAP.md` — фокус `sick` → `deepsick`.
- `docs/IPC-v1.md` — контракт Go ↔ Java (safblob).
- `docs/SHELL-PLUGIN.md` — `shell` как платформа плагинов (Termux → TTY, proot ❌).
- `BUGS.txt` — реестр.
- `goshell-plugins` — внешние `stc-go` плагины (`https://github.com/x2v0/goshell-plugins`).
