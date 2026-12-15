# goshell Architecture

`goshell` — Android-бэкенд на Go. Использует архитектуру «Матрешка» (5 уровней сборки).

## 🏗 Уровни сборки

1. **base.apk** — пустой скелет (без WebView, минимальные разрешения).
2. **goRO.apk** — на базе `base` + Headless Go Server (Read-Only).
3. **goRW.apk** — на базе `goRO` + SAF Write.
4. **webRO.apk** — на базе `goRO` + WebView UI (Read-Only).
5. **webRW.apk** — на базе `webRO` + SAF Write.

## 📂 Go Build Tags

- `//go:build !rw` (По умолчанию) — только `fs` (локальные файлы).
- `//go:build rw` — подключает `safblob` (прямой Unix-сокет без тяжелых библиотек).
- `//go:build web` — включает `embed` с HTML/CSS/JS для дашборда.

## 🎚 Variant / mode (`variant_*.go`)

| Файл | Build tags | variant | mode |
|---|---|---|---|
| `variant_goRO.go` | `!rw && !web` | `goRO` | `ro` |
| `variant_goRW.go` | `rw && !web` | `goRW` | `rw` |
| `variant_webRO.go` | `!rw && web` | `webRO` | `ro` |
| `variant_webRW.go` | `rw && web` | `webRW` | `rw` |

`variant`/`mode` — compile-time константы (по build tags). `/api/options` отдаёт их.

## 📡 IPC v1 (Go ↔ Java, `safblob`)

Контракт — `docs/IPC-v1.md`. Кратко:

- Заголовок: `<op> <relLen> <rel>\n`, `relLen` — байты UTF-8; `rel` читается ровно `relLen` байт.
- `READ`/`WRITE`: `<op> <relLen> <rel> <off> <len>\n` + тело для `WRITE`.
- `LIST 0` = корень (`relLen=0` → пустой `rel`).
- Ответ: `OK <n>\n` + данные; `ERR <code> <msg>\n` (`bad request` / `not found` / `incomplete` / `unsupported`).
- Побайтовый разбор (`readToken`/`readNBytes`), **не** `split(" ")`.

## 🔌 REST API

Защищено токеном: только `Authorization: Bearer <token>` (`?token=` в query → **401**, SRS API-02).
Пустой `-token ""` → отказ старта (`log.Fatal`, SRS API-03).

- `GET /api/logs` — до 500 строк журнала (in-memory ring).
- `GET /api/files` — список (query `dir`); `?path=<path>` — содержимое одного файла (`repo.Get`, 404 если нет).
  `POST /api/files` — сохранить (`path`,`content`).
  Прочие методы → **405** + `Allow: GET, POST` (SRS DAT-06).
- `GET /api/options` — `{"root":"<alias>","mode":"ro|rw","variant":"goRO|...","version":"0.1.8","endpoints":[...]}`
- `POST /api/files` — `requestId` **обязателен** (SRS Write intent, 400); `idemLog` (100), повтор с тем же `requestId` → из журнала; `ErrUnknownResult` → 503.
- `GET /api/events` — **SSE** (`text/event-stream`): `?topic=a,b` (пусто = `*`), `?lastId=N` (replay из ring), `?wait=25s` — **long-polling** (200 JSON-массив / 204 по таймауту). `POST` → 405.
- `GET /api/ws` — **WebSocket** (RFC 6455, stdlib, zero deps): `?topic=&lastId=&read=0`; `GET` только (405); auth как REST. См. `ws.go`.
- `GET /api/saf` — planned (не реализовано, 404).
- Неизвестные `/api/*` → **404** (SRS DAT-06).

## 🔔 События (`events.go`)

`Bus` — in-memory шина: `subs map[string][]chan Event`, `ring` (100), `nextID`.
- `Emit(topic, data any)` — создаёт `Event{ID, Topic, TS, Data}`, кладёт в ring, шлёт в `subs[topic]` + `subs["*"]` (дедуп каналов, неблокирующе: `select/default`).
- `Subscribe(topics, lastID)` — подписка; `lastID > 0` → replay из ring (для `"*"` — все, для топика — по `e.Topic`). Возвращает `(ch, unsub)`.
- **Топики** — любые строки (`file` сейчас; `log`, `build`, `repo` — без правок `Bus`). `"*"` — wildcard.
- **Транспорт** — три представления одного `Bus`: SSE (`GET /api/events`, `?topic=&lastId=`), long-polling (`?wait=` → 200 JSON / 204) и WebSocket (`GET /api/ws`, stdlib, zero deps).
- `Emit("file", {"path": ...})` — на успешный `POST /api/files` (после `Save`, до `idemPut`).

## 🌐 WebSocket (`ws.go`)

`/api/ws` — третье представление `Bus` (stdlib, zero deps, без внешних пакетов).
- **Handshake**: `Sec-WebSocket-Key` → `Sec-WebSocket-Accept` (SHA-1 + GUID), `101 Switching Protocols`, `Sec-WebSocket-Version: 13`.
- **Фреймы**: чтение (7/16/64-bit длина, mask/unmask, клиент обязан маскировать), запись (сервер не маскирует); `wsReadMessage` склеивает фрагменты (`0x0` continuation).
- **`wmu sync.Mutex`** — сериализация записи (горутина чтения + основной цикл + ping).
- **`?read=0`** — CloseRead: клиент только слушает, читающая горутина не запускается.
- **Close** — код и причина читаются из `0x8` (`1000` normal, `1009` message too big), логируются; при overflow (`> maxFrameSize`) → `closeWith(1009)`.
- **`maxFrameSize`** (1 MiB) + overflow-проверка `ln > math.MaxInt32` до `make` (CVE-2020-27813).
- **`sync.Pool`** для payload-буферов (zero-alloc, `wszero`-стиль).
- **Ping** — своя горутина (`30s`), pong клиента → ответ из читающей горутины.
- **Топики / replay** — как у SSE: `?topic=a,b` (пусто = `*`), `?lastId=N`.
- **Auth** — как REST: `Authorization: Bearer`, `?token=` → 401; `POST` → 405.

## 🐙 GitHub Repository (`pkg/repository/github`) + DoH (`pkg/dns`)

`Repository` — второй источник (рядом с `fs` и `safblob`). `-storage-url github://owner/repo?branch=main`.
- **`ParseURL`** — `github://owner/repo?branch=main` (branch по умолчанию `main`).
- **`List(ctx, dir)`** — `GET /repos/{owner}/{repo}/git/trees/{branch}?recursive=1` → фильтр по `dir`, верхний уровень.
- **`Get(ctx, path)`** — `GET /repos/{owner}/{repo}/contents/{path}?ref={branch}` → base64 decode.
- **`Save(ctx, path, data)`** → commit: `GET /contents/{path}?ref={branch}` (sha, если есть; 404 → новый) → `PUT /contents/{path}` (`{message, content: base64, branch, sha?}`).
  Без `GITHUB_TOKEN` → `ErrReadOnly`. 409 → `ErrUnknownResult`. Ошибка → `github: put ...`.
- **Кэш `tree`** — TTL 60s (`treeMu`, `treeCache`, `treeExp`, `ttlTree`). `tree()` берёт из кэша, иначе fetch + сохранить.
  `Refresh()` и `Save()` инвалидируют (`treeCache = nil`, `treeExp = zero`).
- **Токен:** `GITHUB_TOKEN` (env). **`GITHUB_API_BASE`** — для mock (`tests/github_repo.py`).
- **`User-Agent: goshell`** (GitHub API требует), `Accept: application/vnd.github+json`, `X-GitHub-Api-Version: 2022-11-28`, `Client.Timeout = 30s`, `do()` — `context.Background()`.
- **`storage_ro.go` / `storage_rw.go`** — `github://` → `github.New` (до `fs`/`safblob`); в `ro` — обёрнут в `readOnlyRepo{gh}` (goRO не пишет в GitHub).
- **`main.go`** — `GET /api/files?path=` → `repo.Get` (200/404), иначе `List(dir)`.

### DoH (`pkg/dns`)

`DoH` — DNS over HTTPS (`https://1.1.1.1/dns-query`, TCP/443). Нужен, когда UDP/53 заблокирован (мобильные сети, VPN split).
- `DialContext` — для `http.Transport`: резолвит host через DoH, затем `net.Dialer.DialContext` по IP.
- Кэш 5 минут (`map[string]cacheEntry`), fallback на обычный `net.Dialer` при ошибке DoH.
- `buildQuery` / `parseA` — минимальный DNS-клиент (A-запись, без внешних пакетов).
- Подключён в `github.go`: `Transport: &http.Transport{DialContext: dns.NewDoH().DialContext}`.

## 🧠 MCP (`mcp.go`, JSON-RPC 2.0, stateless `2026-07-28`)

`POST /mcp` — JSON-RPC 2.0; auth как REST (`Authorization: Bearer`); `GET /mcp` → 405; без Bearer → 401.
- **`server/discover`** — `protocolVersion` (`2026-07-28`), `serverInfo` (`goshell`, version), `capabilities.tools`.
- **`tools/list`** — 13 инструментов (если `ghRepos > 0`): 3 `file_*` + 10 `gh_*`.
- **`file_*`** — обёртки над `repo` (`file_list`, `file_read`, `file_write`; `idemLog`, `Emit("file")`).
- **`gh_*`** — обёртки над `github.Repo` (несколько репо: `-gh owner/repo1,owner/repo2`, `repo?` — 1 default, >1 required):
  `gh_list`, `gh_read`, `gh_write` (requestId? — idempotent);
  `gh_issue_list`, `gh_issue_create`, `gh_pr_list`, `gh_pr_create`, `gh_search_code`, `gh_graphql`, `gh_raw`.
- **GitHub API (`pkg/repository/github/api.go`)** — `ListIssues`, `CreateIssue`, `ListPRs`, `CreatePR`, `SearchCode`, `GraphQL`, `Raw`
  (через `do`/`doBody`: DoH, `GITHUB_TOKEN`, `User-Agent`, timeout, кэш tree).
- **`shell_exec`** — если `-allow-shell` (`annotations.destructiveHint: true`):
  `{cmd, args?, cwd?, timeout?}` → `{stdout, stderr, exit_code, truncated?, timed_out?}`.
  Whitelist (`go,git,make,ls,cat,pwd,echo,python3,wta` + `-shell-allow`), deny (`rm`/`rmdir`/`kill`/`dd`/`mkfs`/`chmod`/`chown`/`mount`,
  `git --force`/`--mirror`/`push --delete`) **до** whitelist; без `sh -c`; `cwd` внутри root; timeout 30s (max 120s).
- **Stateless** — без сессий/`Mcp-Session-Id`; `_meta` в запросе (protocolVersion, clientCapabilities).
- **Тесты:** `test-mcp` (`mcp_uc`, 14 PASS, port 8357), `test-mcp-github` (`mcp_github`, 27 PASS, port 8358/8359).

## 🐚 Shell (`shell.go`)

`shell_exec` — MCP-инструмент (если `-allow-shell`; default `false`).
- **`shellCfg`** — `Allow`, `AllowSet`, `Timeout` (30s), `MaxOut` (256KB), `Root`.
- **`defaultShellAllow`** — `go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta` + `-shell-allow` (доп.).
- **`shellDenied`** — `rm`/`rmdir`/`shutdown`/`reboot`/`kill`/`killall`/`pkill`/`dd`/`mkfs`/`chmod`/`chown`/`chroot`/`mount`/`umount`;
  `git --force`/`-f`/`--mirror`, `git push --delete`/`-d`. Проверяется **до** `AllowSet` (deny важнее whitelist).
- **`shellExec`** — `exec.CommandContext` (без `sh -c`), `cwd` внутри `root` (`filepath.Rel` → `..` → отказ),
  timeout (default 30s, max 120s), `stdout`/`stderr` (truncate по `MaxOut`), `exit_code`, `timed_out`.
- **MCP** — `toolSpec.Annotations` (`destructiveHint: true`); `test-mcp-shell` (15 PASS, port 8361/8362).

## 🧩 Plugin-идеология (deepsick)

`goshell` — **ядро** (Go server + `Repository` + Java bridge). Расширения — **рядом**, не внутри:

| Компонент | Роль | Где |
|---|---|---|
| `goshell` | файлы (SAF), shell, APK-сборка | **ядро** |
| `mtapi` | REST API к Android (батарея, камера, Wi-Fi) | **рядом** (отдельный репо) |
| `webview-dbg` | DOM, JS, Playwright | **рядом** |
| `dsh-deepseek` | WebView к DeepSeek | **рядом** |

**Контракт:** `docs/IPC-v1.md` (Go ↔ Java), REST API (Go ↔ клиенты), MCP (`/mcp` — JSON-RPC 2.0, stateless `2026-07-28`, 13 tools + `shell_exec` при `-allow-shell`).

**YAML:** только `wta-*.yaml` (описание APK). **Не** вводим `plugins/*.yaml` — это дублирует.

**Build tags:** `rw`, `web` — явно. **Не** runtime registry (простота ядра, #18).

**RO-семантика:** на уровне сборки (`goRO` без `rw`), не runtime (BUG-007).
