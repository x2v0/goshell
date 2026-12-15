# goshell

**Универсальный Android-бэкенд на Go.** Собирается в 5 разных APK из одного кода.

## 🚀 Сборка

    make release   # clean + 5 APK + verify + inspect
    make all       # 5 APK (base, goRO, goRW, webRO, webRW)

## 🧪 Тесты

    make tests     # Go 4 варианта + HTTP RO/RW/web + IPC v1 + token + contract + idem + events

Состав: `test-unit` (go test ×4), `test-goRO`/`test-goRW`/`test-webRO`/`test-webRW`,
`test-ipc` (`probe_java` + `bridge_api`), `test-token` (`token_required`),
`test-contract` (`api_contract`), `test-idem` (`write_idempotency`),
`test-sse` (`events_sse`, UC-1), `test-events` (`events_uc`, UC-2…UC-8),
`test-ws` (`ws_uc`, UC-WS-1…15).

## 🔐 Безопасность

- `Authorization: Bearer <token>` — **единственный** способ (query `?token=` → 401, SRS API-02).
  Scheme case-insensitive (RFC 7235, `EqualFold`); сравнение — constant-time (`subtle.ConstantTimeCompare`).
- Пустой `-token ""` → отказ старта (`log.Fatal`, SRS API-03).
- `TOKEN ?= secret123` в `Makefile` — один источник для всех целей.
- `/api/files`: `GET` (список), `POST` (сохранить); прочие методы → 405 + `Allow`.
- Неизвестные `/api/*` → 404 (SRS DAT-06).
- `/api/options`: `mode`, `variant`, `version`, `root` (alias, не абсолютный путь), `endpoints` (вкл. `/api/ws`).
- `/api/ws`: `GET` только (иначе 405); auth — как REST (401 без Bearer); `?token=` → 401.

## 📊 Статус (v0.1.8)

- **5 APK**: `base`, `goRO`, `goRW`, `webRO`, `webRW` (разные package names — ставятся одновременно).
- **IPC v1** (`docs/IPC-v1.md`): длина-префикс + UTF-8 поле; `LIST 0` = корень; `ERR <code> <msg>`.
- **RO-семантика**: `goRO`/`webRO` → `405` на `POST /api/files` (`readOnlyRepo`, `ErrReadOnly`).
- **Тесты**: `make tests` — всё зелёное. Критерий Хиппа (RED→GREEN) — `tests/*.py` + `BUGS.md`.
- **Web demos**: `make demo-webRO` / `demo-webRW` — WebView + `/ui/*` (embed) + токен из `/`.
- **`-root` fix**: RO-варианты читают `getExternalFilesDir()/content`.
- **`make help`** — список целей.
- **SSE + long-polling** (`/api/events`): `Bus` (ring 100, топики, wildcard `*`, `lastId` replay);
  `?topic=file|log|*` (пусто = все), `?lastId=N` (400 на не-int), `?wait=25s` (long-poll: 200 JSON / 204).
- **Идемпотентность** (`BUG-014`): `requestId` обязателен, `idemLog` (100), `ErrUnknownResult` → 503.
- **WebSocket** (`/api/ws`, stdlib, **zero deps**): handshake (RFC 6455), фреймы (mask/unmask),
  `wmu` (goroutine-safe запись), `?read=0` (CloseRead), close-код в лог, `maxFrameSize` + overflow (CVE-2020-27813),
  `sync.Pool` (zero-alloc), ping-горутина, `wsReadMessage` (фрагментация 0x0), close 1009 при overflow.
  `?topic=&lastId=` — как у SSE/long-poll.
- **Реестр инцидентов**: `BUGS.md` (BUG-010…019 + CFG-02).

## 📚 Документация

- `ARCHITECTURE.md` — 5 уровней, package names, build tags, `variant_*.go`, API, `events.go` (Bus/топики/транспорт), `ws.go` (WebSocket).
- `docs/IPC-v1.md` — контракт Go ↔ Java (safblob).
- `BUGS.md` — реестр (BUG-010…019 + CFG-02).
- `STEPS.md`, `RESURRECT.md` — в `~/deepsick`.
