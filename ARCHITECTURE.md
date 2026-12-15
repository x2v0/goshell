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
- `GET /api/files` — список (query `dir`); `POST /api/files` — сохранить (`path`,`content`).
  Прочие методы → **405** + `Allow: GET, POST` (SRS DAT-06).
- `GET /api/options` — `{"root":"<alias>","mode":"ro|rw","variant":"goRO|...","version":"0.1.8","endpoints":[...]}`
- `POST /api/files` — `requestId` **обязателен** (SRS Write intent, 400); `idemLog` (100), повтор с тем же `requestId` → из журнала; `ErrUnknownResult` → 503.
- `GET /api/events` — **SSE** (`text/event-stream`): `?topic=a,b` (пусто = `*`), `?lastId=N` (replay из ring), `?wait=25s` — **long-polling** (200 JSON-массив / 204 по таймауту). `POST` → 405.
- `GET /api/saf` — planned (не реализовано, 404).
- Неизвестные `/api/*` → **404** (SRS DAT-06).

## 🔔 События (`events.go`)

`Bus` — in-memory шина: `subs map[string][]chan Event`, `ring` (100), `nextID`.
- `Emit(topic, data any)` — создаёт `Event{ID, Topic, TS, Data}`, кладёт в ring, шлёт в `subs[topic]` + `subs["*"]` (дедуп каналов, неблокирующе: `select/default`).
- `Subscribe(topics, lastID)` — подписка; `lastID > 0` → replay из ring (для `"*"` — все, для топика — по `e.Topic`). Возвращает `(ch, unsub)`.
- **Топики** — любые строки (`file` сейчас; `log`, `build`, `repo` — без правок `Bus`). `"*"` — wildcard.
- **Транспорт** — два представления одного `Bus`: SSE (`GET /api/events`, `?topic=&lastId=`) и long-polling (`?wait=` → 200 JSON / 204). WS — в планах (stdlib, без зависимостей).
- `Emit("file", {"path": ...})` — на успешный `POST /api/files` (после `Save`, до `idemPut`).

## 🧩 Plugin-идеология (deepsick)

`goshell` — **ядро** (Go server + `Repository` + Java bridge). Расширения — **рядом**, не внутри:

| Компонент | Роль | Где |
|---|---|---|
| `goshell` | файлы (SAF), shell, APK-сборка | **ядро** |
| `mtapi` | REST API к Android (батарея, камера, Wi-Fi) | **рядом** (отдельный репо) |
| `webview-dbg` | DOM, JS, Playwright | **рядом** |
| `dsh-deepseek` | WebView к DeepSeek | **рядом** |

**Контракт:** `docs/IPC-v1.md` (Go ↔ Java), REST API (Go ↔ клиенты), MCP (Go ↔ LLM) — **в планах**.

**YAML:** только `wta-*.yaml` (описание APK). **Не** вводим `plugins/*.yaml` — это дублирует.

**Build tags:** `rw`, `web` — явно. **Не** runtime registry (простота ядра, #18).

**RO-семантика:** на уровне сборки (`goRO` без `rw`), не runtime (BUG-007).
