# goshell Architecture: от Матрёшки к LEGO

`goshell` — Android-бэкенд на Go. **LEGO-модель**: кубики (build tags) комбинируются, а не вкладываются.

## 🧱 Почему не Матрёшка

Раньше было 5 вложенных APK (`base → goRO → goRW → webRO → webRW`). Фичи (SSE, WS, GitHub, MCP, shell) «просочились» в них без новых слоёв:

- `shell.go` без build-тега → `shell_exec` работал на `ro` (обходил RO-семантику, **BUG-021**).
- Линейка `ro → rw → sse → ws → gh → mcp → shell` = 30+ APK (комбинаторный взрыв, ×N тестов, иллюзорная permissions-минимизация — манифест один).
- `mcp.go` знал про `shCfg` (`*shellCfg`) → `ro` компилировался с shell-кодом.

**LEGO** — две оси + кубики. Каждый кубик — **build tag**; compile-time гарантии (не runtime-флаги там, где это важно).

## 🎛 Две оси

| Ось | Значения | Что даёт |
|---|---|---|
| **Права** | `ro` / `rw` | RO-семантика (BUG-007): `readOnlyRepo`, `ErrReadOnly` → 405 |
| **UI** | headless / `web` | WebView + `embed` (HTML/CSS/JS) |

**4 базовых APK** (плюс `base` — пустая плата):

| APK | Права | UI | Build tags |
|---|---|---|---|
| `base.apk` | — | — | (пустой скелет, без Go-сервера) |
| `goRO.apk` | `ro` | headless | `!rw && !web` |
| `goRW.apk` | `rw` | headless | `rw && !web` |
| `webRO.apk` | `ro` | `web` | `!rw && web` |
| `webRW.apk` | `rw` | `web` | `rw && web` |


## 🧼 goRO (clean) vs goROF (full)

Две сборки `goRO`:

| APK | Пакет | Go-сервер | Что внутри | Для кого |
|---|---|---|---|---|
| `goRO` | `com.x2v0.goshell.ro` | `cmd/server-min` | `/api/hello`, `/api/info`, `/api/options`, `/api/files` (RO). Только stdlib + `net/http`. Без `mcp`, `github`, `android-api`, `webview-dbg`, `events`, `ws`. | **Шаблон для внешних APK** (напр. `nsvca-go`) |
| `goROF` | `com.x2v0.goshell.rof` | `cmd/server` | Всё, что в `goRO`, + `mcp` (`gh_*`, `file_*`, `android`, `shell_exec`), `github`, `android-api`, `webview-dbg`, `events` (SSE), `ws` (WebSocket). | Наш полный headless RO |

**Зачем:** внешнему пользователю не нужны `mcp`/`github`/`android-api`/`events`/`ws` — ему нужен минимальный Go-сервер, который можно взять за основу и адаптировать. `goRO` (clean) — это он. `goROF` — наш полный, для `deepsick`/внутренних задач.

**`cmd/server-min`:** читаемый, с комментариями, без внешних пакетов (только stdlib). `/api/files` — read-only (`GET`, `dir?`), без `storage_ro.go`/`github`. `Makefile`: `server_ro` → `cmd/server-min`, `server_roF` → `cmd/server`; `wta-goRO.yaml` (clean), `wta-goROF.yaml` (full).

## 🧩 Кубики (build tags)

| Кубик | Build tag | Требует | Что включает | APK |
|---|---|---|---|---|
| **RO/RW** | `rw` | — | `safblob`, `shell.go` (`shellExec`), `mcp_shell.go` | `goRW`/`webRW` |
| **UI** | `web` | — | `embed` (HTML/CSS/JS) | `webRO`/`webRW` |
| **shell** | **`rw`** (не отдельный тег) | `rw` | `shell.go`, `mcp_shell.go` | `goRW`/`webRW` + `-allow-shell` |
| **webview-dbg** | **отдельный модуль** (`x2v0/webview-dbg`) | — | `Pages` (abstract socket), `Handler`, `JS` (`__WEBVIEW_DBG__`) | `/api/devtools/json` (в `goshell`) |
| **android-api** | **отдельный модуль** (`pkg/android-api/`, `Process` + JSON-RPC) | — | `AndroidAPI` (60+), `AndroidApiImpl`, `JavaBridge` (`dev.mtapi`) | MCP `android`+`android_methods`, REST `/api/andr/` |

**`shell` = `rw` + `-allow-shell` (runtime).** Отдельного тега `shell` нет: `shell.go` и `mcp_shell.go` — под `//go:build rw`. `ro + -allow-shell` → `log.Fatal("shell requires rw build")` (SRS SHELL-01). Так compile-time гарантирует: **на `ro` shell-кода нет**.

## 🪝 Compile-time hooks

`mcp.go` (общий, без тега) не знает про shell. Хуки — переменные, `nil` в `ro`, устанавливаются в `rw`-файлах через `init()`:

| Hook | Где объявлен | Где устанавливается | В `ro` | В `rw` |
|---|---|---|---|---|
| `mcpShellToolsFn` | `mcp.go` | `mcp_shell.go` (`initMCPShell`) | `nil` | `func(ghRepos) []toolSpec` |
| `mcpShellCallFn` | `mcp.go` | `mcp_shell.go` (`initMCPShell`) | `nil` | `func(ctx, w, req) bool` |
| `initMCPShellFn` | `mcp.go` | `mcp_shell.go` (`init()`) | `nil` | `initMCPShell(shCfg)` |

`main.go` после `newShellCfg`: `if initMCPShellFn != nil { initMCPShellFn(shCfg) }`.

## 📂 Go Build Tags (файлы)

- `//go:build !rw` (по умолчанию) — только `fs` (локальные файлы); `shellExec` **нет**.
- `//go:build rw` — `safblob` (Unix-сокет), `shell.go` (`shellExec`/`shellDenied`/`truncate`), `mcp_shell.go`.
- `//go:build web` — `embed` UI.
- `shellcfg.go` — **без тега**: `shellCfg` (тип), `newShellCfg`, `defaultShellAllow` (данные, без `exec`).

## 🎚 Variant / mode (`variant_*.go`)

| Файл | Build tags | variant | mode |
|---|---|---|---|
| `variant_goRO.go` | `!rw && !web` | `goRO` | `ro` |
| `variant_goRW.go` | `rw && !web` | `goRW` | `rw` |
| `variant_webRO.go` | `!rw && web` | `webRO` | `ro` |
| `variant_webRW.go` | `rw && web` | `webRW` | `rw` |

`variant`/`mode` — compile-time константы. `/api/options` отдаёт их.

## 📡 IPC v1 (Go ↔ Java, `safblob`)

Контракт — `docs/IPC-v1.md`:
- Заголовок: `<op> <relLen> <rel>\n`, `relLen` — байты UTF-8; `rel` читается ровно `relLen` байт.
- `READ`/`WRITE`: `<op> <relLen> <rel> <off> <len>\n` + тело для `WRITE`.
- `LIST 0` = корень; ответ: `OK <n>\n` + данные или `ERR <code> <msg>\n`.
- Побайтовый разбор (`readToken`/`readNBytes`), **не** `split(" ")`.

## 🔌 REST API

Защищено токеном: только `Authorization: Bearer <token>` (`?token=` в query → **401**, SRS API-02).
Пустой `-token ""` → отказ старта (`log.Fatal`, SRS API-03).

- `GET /api/logs` — до 500 строк журнала (in-memory ring).
- `GET /api/files` — список (`dir`); `?path=<path>` — содержимое (`repo.Get`, 404 если нет).
  `POST /api/files` — сохранить (`path`,`content`). Прочие методы → **405** + `Allow: GET, POST`.
- `GET /api/options` — `Options`: `root`, `mode`, `variant`, `version`, `endpoints`, `github` (если `-gh`), `shell` (только `rw` + `-allow-shell`), `storage`. Единый источник с `server/discover`.
- `POST /api/files` — `requestId` **обязателен** (SRS Write intent, 400); `idemLog` (100), повтор → из журнала; `ErrUnknownResult` → 503.
- `GET /api/events` — **SSE**: `?topic=a,b` (пусто = `*`), `?lastId=N` (replay из ring), `?wait=25s` — **long-polling** (200 JSON / 204). `POST` → 405.
- `GET /api/ws` — **WebSocket** (RFC 6455, stdlib, zero deps): `?topic=&lastId=&read=0`; `GET` только (405); auth как REST.
- `GET /api/devtools/json` — **webview-dbg**: `Pages(ctx, os.Getpid())` → JSON-список WebView-страниц (abstract socket `@webview_devtools_remote_<pid>`); auth как REST.
- `GET /api/andr/<method>` — **android-api**: 60+ endpoints (`battery`, `wifi`, `sms_list`, `camera_photo`, ...); auth как REST.
- `GET /api/saf` — planned (404).
- Неизвестные `/api/*` → **404**.

## 🔔 События (`events.go`)

`Bus` — in-memory шина: `subs map[string][]chan Event`, `ring` (100), `nextID`.
- `Emit(topic, data any)` — `Event{ID, Topic, TS, Data}`, в ring, в `subs[topic]` + `subs["*"]` (дедуп, неблокирующе: `select/default`).
- `Subscribe(topics, lastID)` — `lastID > 0` → replay из ring. Возвращает `(ch, unsub)`.
- **Топики** — любые строки (`file`; `log`, `build`, `repo` — без правок `Bus`). `"*"` — wildcard.
- **Транспорт** — три представления одного `Bus`: SSE, long-polling, WebSocket.
- `Emit("file", {"path": ...})` — на успешный `POST /api/files`.

## 🌐 WebSocket (`ws.go`)

`/api/ws` — третье представление `Bus` (stdlib, zero deps).
- **Handshake**: `Sec-WebSocket-Key` → `Sec-WebSocket-Accept` (SHA-1 + GUID), `101`, version 13.
- **Фреймы**: 7/16/64-bit длина, mask/unmask (клиент обязан маскировать); `wsReadMessage` склеивает фрагменты (`0x0`).
- **`wmu sync.Mutex`** — сериализация записи. **`?read=0`** — CloseRead.
- **Close** — код/причина из `0x8` (`1000` normal, `1009` message too big); overflow → `closeWith(1009)`.
- **`maxFrameSize`** (1 MiB) + overflow-проверка `ln > math.MaxInt32` до `make` (CVE-2020-27813).
- **`sync.Pool`** для payload-буферов. **Ping** — своя горутина (`30s`).
- **Топики / replay** — как у SSE. **Auth** — как REST.

## 🐙 GitHub Repository (`pkg/repository/github`) + DoH (`pkg/dns`)

`Repository` — второй источник (рядом с `fs` и `safblob`). `-storage-url github://owner/repo?branch=main`.
- **`ParseURL`** — `github://owner/repo?branch=main` (branch пуст → `ensureBranch` → `GET /repos/{o}/{r}` → `default_branch`, **GH-27**).
- **`List(ctx, dir)`** — `GET /repos/{owner}/{repo}/git/trees/{branch}?recursive=1` → фильтр по `dir`.
- **`Get(ctx, path)`** — `doETag` (`If-None-Match` → 304 → из `contentCache`) → base64/raw (**GH-26**).
- **`Save(ctx, path, data)`** → commit: `GET /contents/{path}?ref={branch}` (sha) → `PUT /contents/{path}`.
  Без `GITHUB_TOKEN` → `ErrReadOnly`. 409 → `ErrUnknownResult`.
- **Кэш `tree`** — TTL 60s (`treeMu`, `treeCache`, `treeExp`, `treeETag`, `ttlTree`). `tree()`: из кэша → иначе `doETag` (`304` → из кэша, `treeExp` обновлён).
  `Refresh()` (**BUG-020** deadlock fix) и `Save()` инвалидируют.
- **Кэш `content`** — TTL 30s (`contentMu`, `contentCache`, `contentEntry{etag, data, exp}`, `ttlContent`). `Get()` — `doETag` (`304` → из кэша), base64 и raw кэшируются.
- **ETag** (**GH-26**): `doETag(ctx, method, path, etag)` — `If-None-Match`; 304 → данные из кэша.
- **`default_branch`** (**GH-27**): `ensureBranch(ctx)` — лениво, если `branch == ""`.
- **Тесты:** `github_test.go` — `TestRefreshNoDeadlock` (2s timeout), `TestRefreshClearsCache`, `TestGetETag304`.
- **Токен:** `GITHUB_TOKEN` (env). **`GITHUB_API_BASE`** — для mock.
- **`User-Agent: goshell`**, `Accept: application/vnd.github+json`, `X-GitHub-Api-Version: 2022-11-28`, `Client.Timeout = 30s`.
- **`storage_ro.go` / `storage_rw.go`** — `github://` → `github.New` (до `fs`/`safblob`); в `ro` — `readOnlyRepo{gh}`.

### DoH (`pkg/dns`)

`DoH` — DNS over HTTPS (`https://1.1.1.1/dns-query`, TCP/443). Нужен, когда UDP/53 заблокирован.
- `DialContext` для `http.Transport`, кэш 5 минут, fallback на `net.Dialer`.
- `buildQuery`/`parseA` — минимальный DNS-клиент (A-запись, zero deps).
- Подключён в `github.go`: `Transport: &http.Transport{DialContext: dns.NewDoH().DialContext}`.

## 🧠 MCP (`mcp.go`, JSON-RPC 2.0, stateless `2026-07-28`)

`POST /mcp` — JSON-RPC 2.0; auth как REST; `GET /mcp` → 405; без Bearer → 401.
- **`server/discover`** — `protocolVersion` (`2026-07-28`), `serverInfo` (`goshell`, version), `capabilities.tools`.
  `capabilities.experimental.goshell` = `Options` — единый источник с `/api/options`.
- **`tools/list`** — 22 инструмента (если `ghRepos > 0`): 3 `file_*` + 19 `gh_*` (+ `shell_exec` через hook, `rw` only).
- **`android`** — 1 tool + `method` (60+ методов `AndroidAPI`: `battery`, `wifi`, `sms_list`, ...); **`android_methods`** — список методов по запросу.
- **`file_*`** — обёртки над `repo` (`file_list`, `file_read`, `file_write`; `idemLog`, `Emit("file")`).
- **`gh_*`** — обёртки над `github.Repo` (несколько репо: `-gh owner/repo1,owner/repo2`, `repo?` — 1 default, >1 required):
  `gh_list`, `gh_read`, `gh_write`; `gh_issue_list`, `gh_issue_create`, `gh_pr_list`, `gh_pr_create`, `gh_search_code`, `gh_graphql`, `gh_raw`, `gh_rate`; `gh_release_list`, `gh_release_get`, `gh_release_create`, `gh_commit_list`, `gh_commit_get`, `gh_branch_list`, `gh_branch_create`, `gh_file_delete` (`destructiveHint`).
- **`shell_exec`** — через hook (`mcpShellToolsFn`/`mcpShellCallFn`, `nil` в `ro`); при `-allow-shell` + `rw` (`annotations.destructiveHint: true`):
  `{cmd, args?, cwd?, timeout?}` → `{stdout, stderr, exit_code, truncated?, timed_out?}`.
- **Stateless** — без сессий/`Mcp-Session-Id`; `_meta` в запросе.
- **Тесты:** `test-mcp` (`mcp_uc`, 14 PASS, 8357), `test-mcp-github` (`mcp_github`, 47 PASS, 22 tools, 8358/8359), `test-mcp-shell` (`mcp_shell`, 15 PASS, 8361/8362), `test-options` (`options_uc`, 23 tools, 8363/8364), `test-shell-ro` (`shell_ro_denied`, BUG-021, 8365).

## 🐚 Shell (`shell.go`, `shellcfg.go`, `mcp_shell.go`)

`shell_exec` — MCP-инструмент (**только `rw` + `-allow-shell`**; default `false`).
- **`shellcfg.go`** (без тега) — `shellCfg` (`Allow`, `AllowSet`, `Timeout`, `MaxOut`, `Root`), `defaultShellAllow`, `newShellCfg`.
- **`shell.go`** (`//go:build rw`) — `shellDenied`, `shellExec`, `truncate`, `shellResult`.
- **`mcp_shell.go`** (`//go:build rw`) — `init()` → `initMCPShellFn`; `initMCPShell(shCfg)` ставит hooks.
- **`defaultShellAllow`** — `go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta` + `-shell-allow`.
- **`shellDenied`** — `rm`/`rmdir`/`shutdown`/`reboot`/`kill`/`killall`/`pkill`/`dd`/`mkfs`/`chmod`/`chown`/`chroot`/`mount`/`umount`;
  `git --force`/`-f`/`--mirror`, `git push --delete`/`-d` (deny **до** whitelist).
- **`shellExec`** — `exec.CommandContext` (без `sh -c`), `cwd` внутри `root`, timeout 30s (max 120s), truncate по `MaxOut`, `exit_code`, `timed_out`.
- **`-allow-shell` на `ro` → `log.Fatal`** (SRS SHELL-01, **BUG-021**).

## 🌐 webview-dbg (`x2v0/webview-dbg`, отдельный модуль)

**DOM inspector + JS logs для Android WebView — без adb, без ПК.** Отдельный Go-модуль (LEGO-кубик), импортируется в `goshell`/`mtapi`/любое WebView-приложение.
- **`Pages(ctx, pid)`** — `GET http://127.0.0.1/json` через abstract socket `@webview_devtools_remote_<pid>` → `[]Page` (`id`, `title`, `url`, `webSocketDebuggerUrl`, `type`).
- **`NormalizeWS(ws)`** — `ws://localhost/...` → `ws://localhost:9222/...` (Chrome DevTools).
- **`Handler(pidFn)`** — `/devtools/json`.
- **`JS()`** — встроенный `js/debug.js` (`//go:embed`): `window.__WEBVIEW_DBG__` — `domTree(maxDepth)`, `inspect(selector)`, `logs()`, `clearLogs()`, `onLog(fn)`, `net()`, `clearNet()`, `eval(code)`; `console.log/warn/error/info/debug` → ring (500); `uncaught`/`unhandledrejection` → ring; `fetch()` → net buffer (100).
- **В `goshell`:** `import webviewdbg "github.com/x2v0/webview-dbg"`; `mux.HandleFunc("/api/devtools/json", auth(webviewdbg.Handler(os.Getpid)))`.
- **Ограничения:** только Android/Linux (abstract socket); полный Chrome DevTools UI — через `adb forward tcp:9222 localabstract:webview_devtools_remote_<pid>`; UI (floating DOM tree, debug overlay) — **потом** (`ROADMAP.md` F4).
- **Тесты:** `debug_test.go` — `TestNormalizeWS`, `TestJS`, `TestPagesMock` (abstract socket + `/json`), `TestPagesNotFound`, `TestHandler`.

## 🤖 android-api (`pkg/android-api/`, `Process` + JSON-RPC, `dev.mtapi`)

**Минимальные permissions:** в манифесте — только `INTERNET` + `FOREGROUND_SERVICE`. Остальные (CAMERA, RECORD_AUDIO, READ_SMS, READ_CONTACTS, …) — runtime, запрашиваются **по запросу** при вызове (`AndroidPermissions.java`, 18+ dangerous). Файлы — SAF через Unix-сокет, без `READ_EXTERNAL_STORAGE`/`MANAGE_EXTERNAL_STORAGE`.

**Android API (60+ методов: battery, wifi, sms, camera, sensors, apps, logcat, ...) — из `mtapi` в `goshell`.** Отдельный кубик (LEGO), **`Process` + JSON-RPC** (`JavaBridge`, из `mtapi`).
- **Java** (`goshell/android/`, пакет `dev.mtapi` — из `mtapi`): `AndroidAPI` (интерфейс, 60+ методов), `AndroidApiImpl` (реализация), `JavaBridge` (JNI-мост), `MainActivity` (`requestAllPermissions`, 18+ dangerous).
- **Go** (`app/go/pkg/android-api/`): `android-api.go` (`//go:build android` — JSON-RPC через `Process` + `JavaBridge`), `android_mock.go` (`!android` — фейковые данные).
- **`Process` + JSON-RPC:** `ServerService.java` — `ProcessBuilder` (как сейчас) + `JavaBridge` (`readerLoop`, JSON-RPC через stdio, из `mtapi`); `safblob` — Unix-сокет остаётся.
- **MCP:** `android` (1 tool + `method`) + `android_methods` (список 60+ методов).
- **REST:** `/api/andr/<method>` (короткий префикс `andr`, 60+ endpoints).
- **Java-пакет `dev.mtapi`** — как есть (из `mtapi`), не переименовываем.

## 🧩 Plugin-идеология (deepsick)

`goshell` — **ядро** (Go server + `Repository` + Java bridge). Расширения — **рядом**:

| Компонент | Роль | Где |
|---|---|---|
| `goshell` | файлы (SAF), shell, APK-сборка | **ядро** |
| `mtapi` | REST API к Android (батарея, камера, Wi-Fi) | **рядом** |
| `webview-dbg` | DOM, JS, Playwright | **рядом** |
| `dsh-deepseek` | WebView к DeepSeek | **рядом** |

**Контракт:** `docs/IPC-v1.md`, REST API, MCP (`/mcp`, JSON-RPC 2.0, stateless `2026-07-28`, 22 tools + `shell_exec` при `rw` + `-allow-shell`).

**YAML:** только `wta-*.yaml`. **Не** вводим `plugins/*.yaml`.

**Build tags:** `rw`, `web` — явно. **`shell` — не тег** (`rw` + `-allow-shell`). **RO-семантика:** на уровне сборки (`goRO` без `rw`), не runtime (**BUG-007**).

## 🧪 Тесты

- **Go unit:** `make test-unit` — 4 tag-комбинации.
- **REST:** `test-goRO`, `test-goRW`, `test-webRO`, `test-webRW`.
- **IPC:** `test-ipc` (`probe_java`, `bridge_api`).
- **Контракт/идемпотентность:** `test-token`, `test-contract`, `test-idem`.
- **События:** `test-sse`, `test-events`, `test-ws`.
- **GitHub:** `test-github`, `test-github-write`, `test-github-cache` (+ real).
- **MCP:** `test-mcp`, `test-mcp-github`, `test-mcp-shell`, `test-options`, `test-shell-ro` (**BUG-021**).
- **Всего:** `make tests` — 20 целей.

## 📚 Ссылки

- `BUGS.md` — реестр (BUG-007…021 + CFG-02).
- `docs/IPC-v1.md` — контракт Go ↔ Java.
- `GOALS.md`, `STEPS.md`, `RESURRECT.md` — в `~/deepsick`.
