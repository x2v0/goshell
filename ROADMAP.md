# ROADMAP.md — goshell (LEGO) + mtapi → goshell

> **Правило квот:** DeepSeek могут кончиться в любой момент. Каждый шаг атомарный: `go build` → `go test` → `make tests` → коммит. Остановился — обнови статус в этом файле. Продолжил — `cat ROADMAP.md` → первый `⏳` с `P0`, у которого все зависимости `✅`.

## Легенда

- **P0** — блокер (без него нельзя двигаться).
- **P1** — важно (следующий шаг).
- **P2** — потом.
- **P3** — TODO (не сейчас).
- Статусы: `✅ done`, `🔄 in progress`, `⏳ todo`, `⛔ blocked`.

## Где мы (текущее состояние)

- **`goshell` v0.1.9**, LEGO-модель (две оси: права `ro`/`rw` × UI `headless`/`web` + кубики).
- **Кубики:** `rw` (safblob), `web` (embed UI), `shell` (= `rw` + `-allow-shell`), `events`, `github`, `mcp`.
- **`make tests`** — 20 целей, `rc=0`.
- **`BUGS.md`** — BUG-007…021 + CFG-02.
- **`SHELL.md`** — политика shell (compile-time + runtime, честно «чего нет», сравнение, TODO).
- **`ARCHITECTURE.md`** — LEGO (от Матрёшки к Конструктору).
- **Рабочее дерево:** чистое (A/B закрыты: `928652a`/`05b254c`/`93df173`).
- **`gh_*`:** 22 tools (`gh_release_*`/`gh_commit_*`/`gh_branch_*`/`gh_file_delete`).
- **`webview-dbg`:** `github.com/x2v0/webview-dbg` (отдельный модуль); в `goshell` — `/api/devtools/json` (`9b5a7f5`).
- **`make tests`:** 20/20 (все зелёные).
- **5 APK:** `make all` → `verify` OK (`93df173`). `keystore.pem` (PEM; `wta 4.5.0` — только PEM, P3).
- **6 APK (sick):** `make sick` → `build/sick.apk` (web + rw + shell allow, package `com.x2v0.goshell.sick`, для `deepsick`).
- **`android-api` (план D):** `dev.mtapi` (Java, из `mtapi`), `pkg/android-api/` (Go), `Process` + JSON-RPC (`JavaBridge`), MCP `android`+`android_methods`, REST `/api/andr/<method>`.

## Этапы

### P0 — A. Закрыть `gh_*` (начатое, «висящее»)

| # | Шаг | Статус | Критерий готовности | Зависит |
|---|---|---|---|---|
| A1 | `go build` (4 тега) — `api.go` + импорты | ✅ | `rc=0` | — |
| A2 | `mcp.go` +8 tools (`gh_release_list`/`get`/`create`, `gh_commit_list`/`get`, `gh_branch_list`/`create`, `gh_file_delete`) | ✅ | 22 tools в `tools/list` | A1 |
| A3 | `tests/mcp_github.py` +8 тестов + mock-ответы | ✅ | `test-mcp-github` PASS | A2 |
| A4 | `go vet && go test` (4 тега) + `make tests` | ✅ | 20/20, `rc=0` | A3 |
| A5 | Коммит `feat: gh_* +8 (22 tools)` + push | ✅ | push | A4 |
| A6 | `ARCHITECTURE.md`/`README.md` — 14 → 22 tools | ✅ | доки | A5 |

### P1 — B. `make verify` (5 APK)

| # | Шаг | Статус | Критерий готовности | Зависит |
|---|---|---|---|---|
| B1 | `make verify` — 5 APK, `jniLibs.sha256` ×4 уникальных | ✅ | PASS | A5 |
| B2 | (опц.) `make release` — bump + 5 APK | ⏳ | APK на GitHub | B1 |

### P1 — C. `webview-dbg` (отдельный Go-модуль `x2v0/webview-dbg`)

| # | Шаг | Статус | Критерий готовности | Зависит |
|---|---|---|---|---|
| C1 | `git init` / `go.mod` (`github.com/x2v0/webview-dbg`, Go 1.21+) | ✅ | `go build` | — |
| C2 | `debug.go` — `Pages(ctx, pid)`, `NormalizeWS`, `Handler(pidFn)`, `JS()` | ✅ | `go build` | C1 |
| C3 | `debug_test.go` — mock abstract socket (`net.Listen("unix", "@...")`) + `httptest` | ✅ | `go test` | C2 |
| C4 | `js/debug.js` — DOM tree, inspect element, `console.log` → ring | ✅ | `node --check` | C2 |
| C5 | `README.md`, `Makefile`, `LICENSE` (MIT) | ✅ | — | C4 |
| C6 | Импорт в `goshell` (`import "github.com/x2v0/webview-dbg"`) | ✅ | `go build` | C5 |
| C7 | `go vet && go test` + `make tests` | ✅ | 20/20 | C6 |

### P2 — D. `android-api` кубик (внутри `goshell`, `Process` + JSON-RPC)

| # | Шаг | Статус | Критерий готовности | Зависит |
|---|---|---|---|---|
| D1 | Java: `AndroidAPI`/`AndroidApiImpl`/`JavaBridge`/`MainActivity` (`dev.mtapi`, из `mtapi`) → `goshell/android/` | ✅ | `javac`/`d8` | C7 |
| D2 | Go: `app/go/pkg/android-api/` — `//go:build android` (JSON-RPC через `Process` + `JavaBridge`) + `android_mock.go` (`!android`) | ✅ | `go build` (4 тега + `android`) | D1 |
| D3 | `goshell`: `ServerService.java` — `ProcessBuilder` (как сейчас) + `JavaBridge` (`readerLoop`, JSON-RPC через stdio) | ✅ | 5 APK | D2 |
| D4 | MCP: `android` (1 tool + `method`) + `android_methods` (список 60+) — 60+ методов (`AndroidAPI`) | ✅ | `tools/list` | D2 |
| D5 | REST: `/api/andr/<method>` (60+ endpoints: `battery`, `wifi`, `sms_list`, ...) | ✅ | `httptest` | D2 |
| D6 | Тесты: mock (хост) + device (Android) | ✅ (mock) | PASS | D4 |
| D7 | `ARCHITECTURE.md` — секция `android-api` (кубик, `Process`+JSON-RPC, MCP `android`, REST `/api/andr/`) | ✅ | доки | D6 |
### P2 — E. `mtapi` на основе `goshell`

| # | Шаг | Статус | Критерий готовности | Зависит |
|---|---|---|---|---|
| E1 | `mtapi` = `goshell`-сборка (`android` + `web` + свой `mtapi.yaml`) | ⏳ | APK | D7 |
| E2 | `README.md` — «`mtapi` — пример использования `goshell`» | ⏳ | доки | E1 |

### P3 — TODO (не сейчас)

| # | Шаг | Статус | Заметка |
|---|---|---|---|
| F1 | `events`/`github`/`mcp` — отдельные build tags? | ⏳ | Сейчас всегда включены. Решить после E. |
| F2 | `shell_explain` (гипотеза по stderr) | ⏳ | Уникально (GitVerse MCP). |
| F3 | `gh_bulk_*` (массовые операции) | ⏳ | Идея из GitVerse MCP. |
| F4 | `webview-dbg` UI (debug overlay, DOM tree, inspect) | ⏳ | «Потом расширим» (C — только ядро). |
| F5 | `sandbox` для shell (OS-level) | ⏳ | `SHELL.md` TODO #1. |
| F6 | `audit log` для shell (JSONL) | ⏳ | `SHELL.md` TODO #2. |

## Приоритеты (сводно)

| Приоритет | Этап | Почему |
|---|---|---|
| **P0** | A (gh_*) | Начато, «висит» в рабочем дереве, `go build` не проверен |
| **P1** | B (verify) | 5 APK после LEGO — убедиться, что не сломано |
| **P1** | C (webview-dbg) | Отдельный кубик (самое ценное из `mtapi`), дёшево |
| **P2** | D (android) | Большой кубик (30+ tools, Java bridge) |
| **P2** | E (mtapi) | Пример использования `goshell` |
| **P3** | F (TODO) | Потом |

## Правило остановки (квоты)

1. **Любой шаг** — атомарный: `go build` → `go test` → `make tests` → коммит.
2. **Остановился** — обнови `статус` шага в этом файле (`⏳` → `🔄` → `✅`), `cat ROADMAP.md` (в clipboard).
3. **Продолжил** — `cat ROADMAP.md` → возьми **первый** `⏳` с `P0`, у которого **все** `зависит` — `✅`.
4. **Если `⛔ blocked`** — запиши **почему** (в заметке), переходи к следующему `⏳` с `P0` (если есть).

## Открытые вопросы (решено)

- `webview-dbg` — **отдельный Go-модуль** `x2v0/webview-dbg` (B). `pidFn`. **Да.**
- `android` — **внутри** `goshell` (`pkg/android/`), `//go:build android` + `android_mock.go` (`!android`). **Да.**
- `mtapi` — `goshell`-сборка (A). **Да.**
- `webview-dbg` JS — `/devtools/json` + JS-инъекция (`console.log` → ring), **не** `/api/logs`. **Да.**
- `webview-dbg` — **самое ценное: DOM inspector**. UI — потом. **Да.**
- `android-api` — **Java-пакет `dev.mtapi`** (из `mtapi`, как есть), **Go `pkg/android-api/`**, **`Process` + JSON-RPC** (`JavaBridge`, из `mtapi`), **MCP `android` + `android_methods`** (1 tool + method, 60+ методов), **REST `/api/andr/<method>`**. **Да.**
