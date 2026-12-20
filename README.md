# goshell

**Что умеет (фичи смартфона) — с минимальными permissions:**

- **android-api (60+ методов):** battery, wifi, sms_list, camera_photo, sensors, apps, logcat, … — через `Process` + JSON-RPC (`JavaBridge`, пакет `dev.mtapi`).
- **REST `/api/andr/<method>`** — те же 60+ методов по HTTP.
- **MCP `android` + `android_methods`** — те же методы для LLM (DeepSeek).
- **webview-dbg** — DOM/JS/логи WebView (abstract socket, без adb/ПК).
- **shell_exec** (`rw` + `-allow-shell`) — whitelist-команды, без `sh -c`, cwd внутри root.
- **GitHub** (`gh_*`, 22 инструмента) + **DoH** (без VPN).
- **MCP `/mcp`** — JSON-RPC 2.0 (stateless 2026-07-28).
- **SSE/WS** — `/api/events`, `/api/ws` (три представления одного `Bus`).

**Минимальные permissions:** в манифесте — **только** `INTERNET` + `FOREGROUND_SERVICE`. Остальные (камера, микрофон, SMS, контакты, …) — **runtime**, запрашиваются **по запросу** при вызове (`AndroidPermissions.java`, 18+ dangerous). Файлы — через **SAF (Unix-сокет)** — **без** `READ_EXTERNAL_STORAGE`/`MANAGE_EXTERNAL_STORAGE`.


**Универсальный Android-бэкенд на Go.** Собирается в **5 разных APK из одного кода** (архитектура «Матрешка»).

## 🏗 Уровни сборки

| APK | Пакет | Что | `rw` | `web` | Фичи смартфона |
|---|---|---|---|---|---|
| `base` | `com.x2v0.goshell.base` | Пустой скелет (минимальные разрешения) | — | — | — |
| `goRO` | `com.x2v0.goshell.ro` | Headless Go-сервер, **clean** (шаблон: `/api/hello`, `/api/info`, `/api/options`, `/api/files` RO) | ❌ | ❌ | — (шаблон) |
| `goROF` | `com.x2v0.goshell.rof` | Headless Go-сервер, **full** | ❌ | ❌ | **android-api 60+**, mcp, github, webview-dbg, events, ws |
| `goRW` | `com.x2v0.goshell.rw` | Headless + SAF Write | ✅ | ❌ | **android-api 60+**, mcp, github, webview-dbg, events, ws, shell |
| `webRO` | `com.x2v0.goshell.webr` | WebView UI + RO | ❌ | ✅ | **android-api 60+**, mcp, github, webview-dbg, events, ws |
| `webRW` | `com.x2v0.goshell.webrw` | WebView UI + SAF Write | ✅ | ✅ | **android-api 60+**, mcp, github, webview-dbg, events, ws, shell |
| `sick` | `com.x2v0.goshell.sick` | webRW + shell allow (для deepsick) | ✅ | ✅ | **android-api 60+**, mcp, github, webview-dbg, events, ws, shell |

Build tags: `rw` (SAF), `web` (embed UI), `sick` (shell allow). `variant`/`mode` — compile-time константы, `/api/options` их отдаёт.

**`goRO` (clean) vs `goROF` (full):** `goRO` — минимальный (`cmd/server-min`, только stdlib + `net/http`), шаблон для внешних APK (напр. `nsvca-go`). `goROF` — полный (`cmd/server`), с `mcp`/`github`/`android-api`/`webview-dbg`/`events`/`ws`. Подробнее — в `ARCHITECTURE.md`.

## 🚀 Сборка

    make release   # clean + 5 APK + verify + inspect
    make all       # 5 APK (base, goRO, goRW, webRO, webRW)
    make help      # список целей

## 🧪 Тесты

    make tests     # 18 целей: Go 4 варианта + HTTP RO/RW/web + IPC v1 + token + contract + idem + sse + events + ws + github + github-write + github-cache + mcp + mcp-github + mcp-shell (mock)
    make test-github-real        # GitHub read: x2v0/goshell (сеть, DoH — без VPN)
    make test-github-write-real  # GitHub write: commit в ветку goshell-test (сеть, GITHUB_TOKEN)

Состав: `test-unit` (go test ×4), `test-goRO`/`test-goRW`/`test-webRO`/`test-webRW`,
`test-ipc` (`probe_java` + `bridge_api`), `test-token` (`token_required`),
`test-contract` (`api_contract`), `test-idem` (`write_idempotency`),
`test-sse` (`events_sse`, UC-1), `test-events` (`events_uc`, UC-2…UC-8),
`test-ws` (`ws_uc`, UC-WS-1…15), `test-github` (`github_repo`, mock API),
`test-github-write` (`github_write`, mock PUT), `test-github-cache` (`github_cache`, TTL 60s),
`test-mcp` (`mcp_uc`, /mcp — 14 PASS), `test-mcp-github` (`mcp_github` — 27 PASS, 13 tools),
`test-mcp-shell` (`mcp_shell`, `shell_exec` — 15 PASS).
`test-github-real` (`github_goshell`, реальный x2v0/goshell, сеть) — вне `tests:`.

Критерий Хиппа: любая ошибка → тест (RED→GREEN). Реестр — `BUGS.md` (BUG-010…019 + CFG-02).

## 🔌 REST API

Защищено токеном: только `Authorization: Bearer <token>` (`?token=` в query → **401**, SRS API-02).
Пустой `-token ""` → отказ старта (`log.Fatal`, SRS API-03).

- `GET /api/logs` — до 500 строк журнала (in-memory ring).
- `GET /api/files` — список (query `dir`); `?path=<path>` — содержимое одного файла (`repo.Get`, 404 если нет).
  `POST /api/files` — сохранить (`path`,`content`).
  Прочие методы → **405** + `Allow: GET, POST` (SRS DAT-06).
- `POST /api/files` — `requestId` **обязателен** (SRS Write intent, 400); `idemLog` (100),
  повтор с тем же `requestId` → из журнала; `ErrUnknownResult` → 503.
- `GET /api/options` — `{"root":"<alias>","mode":"ro|rw","variant":"goRO|...","version":"0.1.8","endpoints":[...]}`.
- `GET /api/events` — **SSE** (`text/event-stream`): `?topic=a,b` (пусто = `*`), `?lastId=N` (replay из ring),
  `?wait=25s` — **long-polling** (200 JSON-массив / 204 по таймауту). `POST` → 405.
- `GET /api/ws` — **WebSocket** (RFC 6455, stdlib, zero deps): `?topic=&lastId=&read=0`; `GET` только (405); auth как REST.
- `GET /api/devtools/json` — **webview-dbg**: `Pages(ctx, os.Getpid())` → JSON-список WebView-страниц (abstract socket `@webview_devtools_remote_<pid>`); auth как REST.
- `GET /api/saf` — planned (не реализовано, 404).
- Неизвестные `/api/*` → **404** (SRS DAT-06).

## 🔔 События (`events.go`)

`Bus` — in-memory шина: `subs map[string][]chan Event`, `ring` (100), `nextID`.
- `Emit(topic, data any)` — создаёт `Event{ID, Topic, TS, Data}`, кладёт в ring, шлёт в `subs[topic]` + `subs["*"]`
  (дедуп каналов, неблокирующе: `select/default`).
- `Subscribe(topics, lastID)` — подписка; `lastID > 0` → replay из ring (для `"*"` — все, для топика — по `e.Topic`).
- **Топики** — любые строки (`file` сейчас; `log`, `build`, `repo` — без правок `Bus`). `"*"` — wildcard.
- **Транспорт** — три представления одного `Bus`: SSE, long-polling и WebSocket.
- `Emit("file", {"path": ...})` — на успешный `POST /api/files` (после `Save`, до `idemPut`).

## 🌐 WebSocket (`ws.go`, stdlib, zero deps)

- **Handshake**: `Sec-WebSocket-Key` → `Sec-WebSocket-Accept` (SHA-1 + GUID), `101 Switching Protocols`, version 13.
- **Фреймы**: 7/16/64-bit длина, mask/unmask (клиент обязан маскировать), `wsReadMessage` склеивает фрагменты (`0x0`).
- **`wmu sync.Mutex`** — сериализация записи (горутина чтения + основной цикл + ping).
- **`?read=0`** — CloseRead: клиент только слушает, читающая горутина не запускается.
- **Close** — код/причина из `0x8` (`1000` normal, `1009` message too big) в лог; overflow → `closeWith(1009)`.
- **`maxFrameSize`** (1 MiB) + overflow-проверка `ln > math.MaxInt32` до `make` (CVE-2020-27813).
- **`sync.Pool`** для payload-буферов (zero-alloc). **Ping** — своя горутина (`30s`).

## 🐙 GitHub Repository (`pkg/repository/github`) + DoH (`pkg/dns`)

- **Источник:** `-storage-url github://owner/repo?branch=main` (read-only через REST API).
- **`List(dir)`** — `GET /repos/{owner}/{repo}/git/trees/{branch}?recursive=1` → плоский список по `dir`.
- **`Get(path)`** — `GET /repos/{owner}/{repo}/contents/{path}?ref={branch}` → base64 decode.
- **`Save`** → commit: `GET sha` (если файл есть) → `PUT /contents/{path}` (base64, `sha` для существующего, `branch`).
  Без `GITHUB_TOKEN` → `ErrReadOnly` (405). 409 → `ErrUnknownResult` (503). **RO** (`goRO`) → `readOnlyRepo{gh}` → 405.
- **Кэш `tree`** — TTL 60s (`treeMu`/`treeCache`/`treeExp`); `List`/`Get` из кэша; `Refresh`/`Save` инвалидируют.
- **Токен:** `GITHUB_TOKEN` (env, не query — API-02). **`GITHUB_API_BASE`** — для mock-тестов.
- **`User-Agent: goshell`** — GitHub API требует. **Таймаут** 30s, `context.Background()` в `do()`.
- **DoH** (`pkg/dns`): резолв через `https://1.1.1.1/dns-query` (TCP/443 — тот же канал, что HTTPS).
  Нужен, когда UDP/53 заблокирован (мобильные сети, VPN split). `DialContext` для `http.Transport`, кэш 5m, fallback на `net.Dialer`.
- **Пример:** `github://x2v0/goshell` — читает `README.md`, `BUGS.md` без VPN (DoH).

## 🧠 MCP (`/mcp`, JSON-RPC 2.0, stateless 2026-07-28)

- **POST /mcp** — JSON-RPC 2.0; auth как REST (Bearer); `GET /mcp` → 405; без Bearer → 401.
- **`server/discover`** — `protocolVersion` (`2026-07-28`), `serverInfo` (`goshell`, `0.1.8`), `capabilities.tools`.
- **`tools/list`** — 22 инструмента (если `-gh` задан): 3 `file_*` + 19 `gh_*` (+ `shell_exec`).
- **`file_*`** — обёртки над `repo`: `file_list(dir?)`, `file_read(path)`, `file_write(path, content, requestId)`.
- **`gh_*`** — обёртки над `github.Repo` (несколько репо через `-gh owner/repo1,owner/repo2`):
  `gh_list`, `gh_read`, `gh_write` (repo? — 1 по умолчанию, >1 обязателен; requestId? — idempotent);
  `gh_issue_list`/`gh_issue_create`, `gh_pr_list`/`gh_pr_create`, `gh_search_code`, `gh_graphql`, `gh_raw` (method, path, body?); `gh_release_list`/`gh_release_get`/`gh_release_create`, `gh_commit_list`/`gh_commit_get`, `gh_branch_list`/`gh_branch_create`, `gh_file_delete`.
- **GitHub API (`pkg/repository/github/api.go`)** — `ListIssues`, `CreateIssue`, `ListPRs`, `CreatePR`, `SearchCode`, `GraphQL`, `Raw`.
- **`shell_exec`** — если `-allow-shell`: `{cmd, args?, cwd?, timeout?}` → `{stdout, stderr, exit_code, truncated?, timed_out?}`.
  Whitelist (`go,git,make,ls,cat,pwd,echo,python3,wta`), deny (`rm`/`rmdir`/`kill`/`dd`/`mkfs`/`chmod`/`chown`/`mount`, `git --force`/`--mirror`/`push --delete`),
  без `sh -c` (`exec.CommandContext`), `cwd` внутри root, timeout 30s (max 120s), max-output 256KB, `annotations.destructiveHint: true`.
- **Stateless** — никаких сессий/`Mcp-Session-Id`; `_meta` в запросе.
- **Тесты:** `test-mcp` (`mcp_uc`, 14 PASS), `test-mcp-github` (`mcp_github`, 47 PASS, 22 tools), `test-mcp-shell` (`mcp_shell`, 15 PASS), `test-options` (`options_uc`, 23 tools), `test-shell-ro` (`shell_ro_denied`, BUG-021).


## 🐚 Shell (`shell.go`, MCP `shell_exec`)

- **Флаг:** `-allow-shell` (default `false`) — без него `shell_exec` нет в `tools/list`.
- **Whitelist:** `go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta` + `-shell-allow` (доп. список).
- **Deny:** `rm`, `rmdir`, `shutdown`, `reboot`, `kill`, `killall`, `pkill`, `dd`, `mkfs`, `chmod`, `chown`, `chroot`, `mount`, `umount`;
  `git --force`/`-f`/`--mirror`, `git push --delete`/`-d` (deny **до** whitelist).
- **Без `sh -c`:** только `exec.CommandContext(cmd, args...)` — никакой shell-интерпретации (`;`, `|`, `$()`).
- **`cwd`** — внутри `-root` (`filepath.Rel` → `..` → отказ). **Timeout** — 30s default (max 120s), `-shell-timeout`.
- **Вывод** — `{stdout, stderr, exit_code, truncated?, timed_out?}`; max-output 256KB (`-shell-max-output`).
- **MCP:** `annotations.destructiveHint: true`; `test-mcp-shell` (15 PASS, port 8361/8362).

## 🌐 webview-dbg (`x2v0/webview-dbg`, отдельный модуль)

**DOM inspector + JS logs для Android WebView — без adb, без ПК.** Отдельный Go-модуль (LEGO-кубик), импортируется в `goshell`/`mtapi`/любое WebView-приложение.
- **`Pages(ctx, pid)`** — `GET http://127.0.0.1/json` через abstract socket `@webview_devtools_remote_<pid>` → `[]Page` (`id`, `title`, `url`, `webSocketDebuggerUrl`, `type`).
- **`NormalizeWS(ws)`** — `ws://localhost/...` → `ws://localhost:9222/...` (Chrome DevTools).
- **`Handler(pidFn)`** — `/devtools/json`.
- **`JS()`** — встроенный `js/debug.js` (`//go:embed`): `window.__WEBVIEW_DBG__` — `domTree(maxDepth)`, `inspect(selector)`, `logs()`, `clearLogs()`, `onLog(fn)`, `net()`, `clearNet()`, `eval(code)`; `console.log/warn/error/info/debug` → ring (500); `uncaught`/`unhandledrejection` → ring; `fetch()` → net buffer (100).
- **В `goshell`:** `import webviewdbg "github.com/x2v0/webview-dbg"`; `mux.HandleFunc("/api/devtools/json", auth(webviewdbg.Handler(os.Getpid)))`.
- **Ограничения:** только Android/Linux (abstract socket); полный Chrome DevTools UI — через `adb forward tcp:9222 localabstract:webview_devtools_remote_<pid>`; UI (floating DOM tree, debug overlay) — **потом** (`ROADMAP.md` F4).
- **Тесты:** `debug_test.go` — `TestNormalizeWS`, `TestJS`, `TestPagesMock` (abstract socket + `/json`), `TestPagesNotFound`, `TestHandler`.

## 🔐 Разрешения (permissions)

**В манифесте — только `INTERNET` + `FOREGROUND_SERVICE`.** Это минимум, необходимый для работы локального HTTP-сервера и foreground-сервиса.

**Остальные — runtime, по запросу:**

- `CAMERA`, `RECORD_AUDIO`, `ACCESS_FINE_LOCATION`, `READ_SMS`, `SEND_SMS`, `READ_CONTACTS`, `CALL_PHONE`, … — запрашиваются **при вызове** соответствующего метода (`AndroidPermissions.java`, 18+ dangerous), **не** при старте.
- Если метод не вызывался — разрешение **не** запрашивается.
- Отказ — **не** блокирует остальные функции (остаётся статистика устройства/диагностика).

**Файлы — SAF через Unix-сокет** (`@app-saf`) — **без** `READ_EXTERNAL_STORAGE`/`MANAGE_EXTERNAL_STORAGE`. Пользователь сам выбирает папку (`ACTION_OPEN_DOCUMENT`), приложение получает доступ к ней.

**Почему так:** Android 6+ (runtime permissions) + Android 10+ (scoped storage) требуют запрашивать доступ **в момент использования**. `goshell` следует этому: минимум в манифесте, остальное — по факту вызова. Это **не** «нет доступа к фичам» — это **«доступ по запросу»**.

## 🔐 Безопасность

- `Authorization: Bearer <token>` — **единственный** способ (query `?token=` → 401, SRS API-02).
  Scheme case-insensitive (RFC 7235, `EqualFold`); сравнение — constant-time (`subtle.ConstantTimeCompare`).
- Пустой `-token ""` → отказ старта (`log.Fatal`, SRS API-03).
- `TOKEN ?= secret123` в `Makefile` — один источник для всех целей.
- `/api/files`: `GET` (список), `POST` (сохранить); прочие методы → 405 + `Allow`.
- Неизвестные `/api/*` → 404 (SRS DAT-06).
- `/api/options`: `mode`, `variant`, `version`, `root` (alias, не абсолютный путь), `endpoints` (вкл. `/api/ws`).
- `/api/ws`: `GET` только (иначе 405); auth — как REST (401 без Bearer); `?token=` → 401.

## 📡 IPC v1 (Go ↔ Java, `safblob`)

Контракт — `docs/IPC-v1.md`:
- Заголовок: `<op> <relLen> <rel>\n`, `relLen` — байты UTF-8; `rel` читается ровно `relLen` байт.
- `READ`/`WRITE`: `<op> <relLen> <rel> <off> <len>\n` + тело для `WRITE`.
- `LIST 0` = корень; ответ: `OK <n>\n` + данные или `ERR <code> <msg>\n`.
- Побайтовый разбор (`readToken`/`readNBytes`), **не** `split(" ")`.

## 📊 Статус (v0.1.8)

- **5 APK**: `base`, `goRO`, `goRW`, `webRO`, `webRW` (разные package names — ставятся одновременно).
- **IPC v1**: длина-префикс + UTF-8 поле; `LIST 0` = корень; `ERR <code> <msg>`.
- **RO-семантика**: `goRO`/`webRO` → `405` на `POST /api/files` (`readOnlyRepo`, `ErrReadOnly`).
- **Тесты**: `make tests` — всё зелёное.
- **Web demos**: `make demo-webRO` / `demo-webRW` — WebView + `/ui/*` (embed) + токен из `/`.
- **`-root` fix**: RO-варианты читают `getExternalFilesDir()/content`.
- **`make help`** — список целей.
- **SSE + long-polling** (`/api/events`): `Bus` (ring 100, топики, wildcard `*`, `lastId` replay);
  `?topic=file|log|*` (пусто = все), `?lastId=N` (400 на не-int), `?wait=25s` (long-poll: 200 JSON / 204).
- **Идемпотентность** (`BUG-014`): `requestId` обязателен, `idemLog` (100), `ErrUnknownResult` → 503.
- **WebSocket** (`/api/ws`, stdlib, zero deps): UC-WS-1…15 зелёные.
- **GitHub Repository** (read + write commit) + **DoH** (без VPN) + **кэш tree** (TTL 60s):
  `test-github` (10 PASS), `test-github-write` (9 PASS), `test-github-cache` (9 PASS), `test-github-real` (8 PASS), `test-github-write-real` (3 PASS).
- **MCP** (`/mcp`, JSON-RPC 2.0, stateless `2026-07-28`): `server/discover`, `tools/list`, `tools/call` — 22 tools (`file_*` + `gh_*`, `-gh` репозитории) + `shell_exec` (`-allow-shell`); `test-mcp` (14 PASS), `test-mcp-github` (47 PASS, 22 tools), `test-mcp-shell` (15 PASS), `test-options` (23 tools).
- **Реестр инцидентов**: `BUGS.md` (BUG-010…019 + CFG-02).
- **webview-dbg** (`x2v0/webview-dbg`): `Pages`/`NormalizeWS`/`Handler`/`JS`; в `goshell` — `/api/devtools/json` (abstract socket).

## 🧩 Философия

- **100% Termux** — без ПК, без `/tmp` (`~/tmp`).
- **Zero dependencies** — только stdlib (WS, SSE, GraphQL — своими руками).
- **Универсальность** — любой топик, любой транспорт, один `Bus`.
- **RO-семантика на сборке** — `goRO` физически не может писать.
- **Хипп** — любая ошибка → тест; фикс без теста не принимается.

## 📚 Документация

- `ARCHITECTURE.md` — 5 уровней, package names, build tags, `variant_*.go`, API, `events.go`, `ws.go`, `github.go` + `api.go` (Issues/PR/Search/GraphQL/Raw), `dns` (DoH), `mcp.go` (MCP), `shell.go` (shell_exec).
- `docs/IPC-v1.md` — контракт Go ↔ Java (safblob).
- `BUGS.md` — реестр (BUG-010…019 + CFG-02).
- `STEPS.md`, `RESURRECT.md` — в `~/deepsick`.
