# GOALS.md — goshell (LEGO-конструктор)

> **GOALS** — стратегия (куда идём). **ROADMAP.md** — тактика (шаги сейчас).
> **`goshell`** — LEGO-конструктор кубиков для разных типов приложений.

## 0. Супер-цель

**`goshell` — LEGO-конструктор кубиков для разных типов приложений.** Из кубиков (build tags) собирается **любой** APK — не только `deepsick`. Как в LEGO-конструкторе: кубики комбинируются, а не вкладываются.

**`sick`** — **самый толстый кубик** (все кубики вместе: `rw` + `web` + `shell allow`) — **базис `deepsick`** (`deepsick = sick + ctx`: DeepSeek-мост, stc-go, плагины, UI).

**`goshell`** — **новый Android-API**: REST API к Android (батарея, Wi-Fi, SMS, камера, датчики, logcat, ... — 71 метод) + файлы (SAF) + shell + APK-сборка + MCP.

## 1. Две главные цели

1. **LEGO-конструктор** — кубики (build tags) комбинируются, не вкладываются. Любой тип приложения собирается из кубиков: `ro`/`rw` × `headless`/`web` + `shell`, `android-api`, `events`, `github`, `mcp`, `webview-dbg`.
2. **`sick` — самый толстый кубик** — все кубики вместе (rw + web + shell allow) — базис `deepsick`.

## 1.5. Догнать и перегнать Claude Code

**Цель:** `deepsick` на **телефоне** — не хуже Claude Code по shell/файлам/MCP, и **лучше** по Android-API + APK.

### Что догоняем (паритет с Claude Code)

| Свойство | Claude Code | `deepsick` (сейчас) | Статус |
|---|---|---|---|
| **Shell** | sandbox (Seatbelt/bubblewrap) | `shell_exec` (whitelist + deny, compile-time `rw`) | ⏳ sandbox (SHELL.md TODO #1) |
| **Файлы** | локально | SAF (без `READ_EXTERNAL_STORAGE`) | ✅ |
| **MCP** | MCP-клиент | `/mcp` (33 tools, JSON-RPC 2.0) | ✅ |
| **GitHub** | `gh` CLI | `gh_*` (19 tools, MCP `gh_raw`) | ✅ |
| **APK-сборка** | нет | `make apk` (~17 сек) | ✅ **обгон** |
| **Android API** | нет | 71 метод (`/api/andr/*`, MCP `android`) | ✅ **обгон** |
| **Среда** | облако / desktop | **телефон** (Termux, 100% local) | ✅ **обгон** |

### Первый шаг — APK на телефоне

**`from-scratch-to-APK`** — `gh repo create` → `go mod init` → `wta init` → `make apk` → `gh release create`.
Документ: `docs/from-scratch-to-apk.md`. Тест: `tests/from_scratch.py` (mock GitHub, порт 8372, 7 шагов).

### Что не делаем

- Не заменяем Claude Code (это **другой** инструмент — облако/desktop).
- Не гонимся за sandbox сейчас (SHELL.md TODO #1 — приоритет **средний**).
- Не тащим Playwright/Chromium (W-15 — ⛔, Chromium ≠ WebView).

## 2. Архитектура

`goshell` — Android-бэкенд на Go. **LEGO-модель**: кубики (build tags) комбинируются, а не вкладываются.

### 2.1. LEGO-модель (две оси + кубики)

**Две оси:**
- **Права:** `ro` / `rw` — RO-семантика на сборке (`goRO` физически не может писать, BUG-007).
- **UI:** `headless` / `web` — WebView + `embed` (HTML/CSS/JS).

**Кубики (build tags):**
- `rw` — `safblob`, `shell.go`, `mcp_shell.go`.
- `web` — `embed` (HTML/CSS/JS).
- `sick` — shell allow (auto).
- `webview-dbg` — отдельный модуль (`x2v0/webview-dbg`, CDP-клиент).
- `android-api` — отдельный модуль (`Process` + JSON-RPC, 71 метод) — **`goshell`** (Android-API).

**7 APK:** `base`, `goRO`, `goROF`, `goRW`, `webRO`, `webRW`, `sick`.

**`sick`** — webRW + shell allow (все кубики) — template для `deepsick`.

### 2.2. Compile-time hooks

`mcp.go` (общий, без тега) не знает про shell — хуки-переменные (`nil` в `ro`, `init()` в `rw`):
- `mcpShellToolsFn`, `mcpShellCallFn`, `initMCPShellFn` — shell (MCP `shell_exec`).
- `initShellRestFn` — `/shell REST`.

**Гарантия:** на `ro` кода `shellExec`/`/shell` **физически нет** (compile-time). `ro + -allow-shell` → `log.Fatal` (SRS SHELL-01, BUG-021).

### 2.3. Чего НЕ делаем

- Не вкладываем кубики (Матрёшка — `base → goRO → goRW → webRO → webRW` → 30+ APK).
- Не делаем runtime-флаги там, где compile-time гарантии (RO-семантика — на сборке).
- Не тащим внешние зависимости (stdlib — WS, SSE, GraphQL — своими руками).
- Не используем `/tmp` (100% Termux — `~/` или `$TMPDIR`).
- Не держим отдельный Android-API-репо — **`goshell` — Android-API** (`android-api` внутри).

### 2.4. Универсальность над простотой

- **Любой топик `Bus`** — не только `file` (`log`, `build`, `repo`, `ui.error`, `android.*`).
- **Любой транспорт** — SSE, long-poll, WebSocket (три представления одного `Bus`).
- **Один `Bus`** — `Emit`/`Subscribe` — не правки ядра для нового топика.

### 2.5. `goshell` как LEGO-конструктор

`goshell` — не «только для deepsick». Любой разработчик собирает **свой** APK из кубиков:
- **`goRO` (clean)** — шаблон для внешних APK (stdlib + `net/http`, `/api/hello`, `/api/info`, `/api/options`, `/api/files` RO).
- **`goROF` (full)** — полный headless RO.
- **`goRW`/`webRW`** — с SAF Write.
- **`sick`** — все кубики (базис `deepsick`).

### 2.6. Совместимость с deepsick

| Свойство | deepsick | goshell |
|---|---|---|
| **Роль** | meta-harness (интегратор) | LEGO-кубики (файлы, shell, APK, Android API) |
| **Ядро** | `stc-go` (Cordis на Go) | Go-сервер + `Repository` + Java bridge |
| **UI** | WebView + HTML/JS | WebView + HTML/JS (embed) |
| **MCP** | MCP-сервер (`/mcp`, 33 tools) | MCP-сервер (`/mcp`, 33 tools) |
| **Плагины** | `dsh-deepseek`, `webview-dbg`, `goshell` | `sick` — базис deepsick |
| **Контракт** | `docs/IPC-v1.md`, REST, MCP | `docs/IPC-v1.md`, REST, MCP |

**`sick`** — самый толстый кубик (все кубики вместе) — **template** для `deepsick`. `deepsick = sick + ctx` (DeepSeek-мост, stc-go, плагины, UI).

### 2.7. Совместимость кубиков

**Кубики goshell — для любых приложений.** `webview-dbg`, `android-api` — отдельные модули (не привязаны к goshell). Любое WebView-приложение может импортировать `webview-dbg`; любое Android-приложение — `android-api`.

## 3. Кубики (для разных приложений)

| Кубик | Build tag | Что включает | APK |
|---|---|---|---|
| RO/RW | `rw` | `safblob`, `shell.go`, `mcp_shell.go` | `goRW`/`webRW`/`sick` |
| UI | `web` | `embed` (HTML/CSS/JS) | `webRO`/`webRW`/`sick` |
| sick | `sick` | shell allow (auto) | `sick` |
| webview-dbg | отдельный модуль | CDP-клиент | `/api/devtools/json`, 6 `ui_*` |
| mesh | `sick` (`pkg/mesh`, `ygg`) | Yggdrasil-нод (MIT) | `sick` (`mesh_*` 3 tools) |
| android-api | отдельный модуль | `Process` + JSON-RPC (71 метод) | `/api/andr/*`, MCP `android`+`android_methods` |

### 3.1. Референсы (идеи, не код)

- `goshell` — LEGO-конструктор (этот репо) + Android-API (`android-api` 71 метод).
- `deepsick` — `sick` + `ctx` (DeepSeek-мост, stc-go, плагины, UI).
- `webview-dbg` — отдельный Go-модуль (`x2v0/webview-dbg`).

## 4. Externals (универсальность)

- `go`, `python3`, `node`, `wta` — через `pkg install` (не embedded).
- `shell_exec` (MCP) + `/shell REST` — whitelist (`go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta`).
- Deny: `rm`, `rmdir`, `shutdown`, `reboot`, `kill`, `killall`, `pkill`, `dd`, `mkfs`, `chmod`, `chown`, `chroot`, `mount`, `umount`; `git --force`/`-f`/`--mirror`, `git push --delete`/`-d`.
- Без `sh -c` (`exec.CommandContext`); `cwd` внутри root; timeout 30s (max 120s); max-output 256KB.

## 5. MCP (33 tools)

- `file_*` (3): `file_list`, `file_read`, `file_write`.
- `gh_*` (19): issues, PRs, search, graphql, raw, rate, releases, commits, branches, file_delete.
- `android` + `android_methods` (2): 71 метод.
- `shell_exec` (1): whitelist (`-allow-shell`, `rw`; `sick` — auto).
- `emit_event` + `wait_for_event` (2): `Bus`.
- `ui_*` (6): `ui_dom_html`, `ui_dom_query`, `ui_js_eval`, `ui_click`, `ui_type`, `ui_screenshot_dom` — через `webview-dbg` CDP.

**Stateless** — без сессий; `_meta` в запросе.

## 6. REST

- `/api/logs`, `/api/files`, `/api/options`, `/api/events` (SSE), `/api/ws` (WS), `/api/devtools/json`, `/api/andr/<method>` (71), `/shell REST` (POST), `/mcp` (JSON-RPC).
- Auth: только `Authorization: Bearer <token>` (`?token=` → 401).
- Пустой `-token ""` → `log.Fatal`.

## 7. RO-семантика (BUG-007)

- `goRO`/`webRO` — `readOnlyRepo`, `ErrReadOnly` → 405.
- `shell` — только `rw` (`ro + -allow-shell` → `log.Fatal`, BUG-021).
- `/shell REST` — только `rw` (`initShellRestFn` — nil в `ro`).

## 8. Минимальные permissions

- Манифест: только `INTERNET` + `FOREGROUND_SERVICE`.
- Остальные (`CAMERA`, `RECORD_AUDIO`, `READ_SMS`, `READ_CONTACTS`, ...) — runtime, по запросу (`AndroidPermissions.java`, 18+ dangerous).
- Файлы — SAF (Unix-сокет) без `READ_EXTERNAL_STORAGE`/`MANAGE_EXTERNAL_STORAGE`.

## 9. Zero dependencies

- Только stdlib: WS (`ws.go`), SSE, GraphQL, DoH (`pkg/dns`), CDP (`webview-dbg` `ws.go`).
- `go.mod` — `github.com/x2v0/webview-dbg` (отдельный модуль), `android-api` — stdlib.

## 10. 100% Termux

- Без ПК, без `/tmp` (`~/` или `$TMPDIR`).
- Тяжёлые сборки — на GitHub Actions (`wta build`).
- `make apk` — ~17 секунд.

## 11. Контроль качества (Хипп)

- **Любая ошибка → тест** (`BUGS.txt`, `BUG-007…023 + CFG-02`).
- **Фикс без теста не принимается.**
- **Хипп:** `test-unit`, `test-goRO`/`goRW`/`webRO`/`webRW`, `test-ipc`, `test-token`, `test-contract`, `test-idem`, `test-sse`, `test-events`, `test-ws`, `test-github`, `test-github-write`, `test-github-cache`, `test-mcp`, `test-mcp-github`, `test-mcp-shell`, `test-mcp-android`, `test-mcp-events`, `test-mcp-ui`, `test-options`, `test-shell-ro`, `test-events-android`, `test-demo-pages`, `test-reactive-ui`, `test-bindings-events`, `test-doctor`, `test-shell-rest` — 25+ целей.
- **Измерять, не гадать** — тест/лог/отчёт.

## 12. Everything is plugin

- Новая функциональность — кубик (build tag) или отдельный модуль (`webview-dbg`, `android-api`), не правка ядра.
- `sick` — самый толстый кубик (все кубики вместе).

## 13. Статус (v0.1.9)

- **7 APK**: `base`, `goRO`, `goROF`, `goRW`, `webRO`, `webRW`, `sick`.
- **android-api** — 71 метод.
- **MCP** — 33 tools (с `-gh` + `-allow-shell`).
- **events.Android.*** — 5 типов (battery, network, theme, screen-lock, low-memory).
- **reactive UI** — EventSource.
- **demo** — `docs/demo/` (GitHub Pages).
- **`/shell REST`** — POST (whitelist, deny, cwd, timeout).
- **`BUGS.txt`** — BUG-007…023 + CFG-02.

## 13.5. pkg/events + pkg/mcp (v0.2.x)

- `pkg/events/` — `Bus`, `Emit`, `Subscribe`, `SSEHandler`, `Handler` (WS), `StartAndroidEvents`.
- `pkg/mcp/` — ядро (`MCP`, `Register`, `Handle`, `Options`, `Idem`); 33 tools через `Register` (`mcp_tools_*.go`).
- `goshell-plugins` — 8 плагинов: `mesh`, `android`, `dns`, `github`, `fs`, `events`, `safblob`, `webview-dbg`.
- `deepsick` — оркестратор: 8 плагинов + `/api/devtools/json`.

## 14. Отложено

- **WebView** (W-15..W-19) — после `deepsick`.
- **from-scratch-to-APK** — ⏳ (следующий шаг).
- **GitHub Actions** — ⏳ (CI workflow).

## 15. Ссылки

- `ROADMAP.md` — тактика (шаги).
- `ARCHITECTURE.md` — LEGO, API, MCP.
- `BUGS.txt` — реестр (BUG-007…023 + CFG-02).
- `README.md` — что умеет.
- `docs/IPC-v1.md` — контракт Go ↔ Java.
