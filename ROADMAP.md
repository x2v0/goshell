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

## План: Wails-max + mtapi tests (2026-12-20)

> Цель: взять всё лучшее у Wails v3 (MCP, typed events, Android-фичи) + прикрутить `mtapi` tests (Playwright/jsdom/eslint/acorn), используя 1:1 mock UI.

### Легенда
- **P0** — блокер / самое ценное.
- **P1** — важно.
- **P2** — потом.
- **Сложность:** 🟢 низкая, 🟡 средняя, 🔴 высокая.
- **Скорость:** ⚡ <30 мин, ⏱ 1–2 ч, 🐢 >2 ч.

### P0 — быстрые и ценные

| # | Шаг | Откуда | Сложность | Скорость | Статус | Критерий |
|---|---|---|---|---|---|---|
| M-1 | Mock-бэкенд для `ui/` (`mock.js` / `?mock=1`: перехват `fetch('/api/*')`, `/mcp`, `/andr/*`) | `mtapi/demo/` | 🟢 | ⚡ | ⏳ | UI открывается в браузере/Playwright без Go-сервера |
| M-2 | Playwright-тесты UI (`tests/e2e/`: вкладки, `runApi`, `loadFiles`, `loadLogs`, `btn-test-auth`, `btn-save`, `bindings.js`) | `mtapi/tests/` | 🟢 | ⚡ | ⏳ | `make test-ui` зелёный |
| M-3 | JS-линтеры/структурные тесты (`jsdom`, `eslint`, `acorn`, `node --check` для `app.js`/`bindings.js`) | `mtapi/tests/` | 🟢 | ⚡ | ⏳ | `make test-ui` + lint PASS |
| W-1 | MCP `emit_event` / `wait_for_event` (через `Bus`) | Wails `examples/mcp` | 🟢 | ⚡ | ⏳ | `/mcp` tools/list содержит оба; тест `mcp_events.py` |
| W-2 | Typed Events: реестр `RegisterEventType` + `events.d.ts` в `gen_bindings.py` | Wails `pkg/events` | 🟢 | ⚡ | ⏳ | `events.d.ts` генерируется, `make bindings` ок |
| W-3 | `make doctor` (`scripts/doctor.py`: go, wta, termux-open, base.apk, keystore.pem, adb/rish, место) | Wails `doctor` | 🟢 | ⚡ | ⏳ | exit 0 при полном наборе |

### P1 — важные, средние

| # | Шаг | Откуда | Сложность | Скорость | Статус | Критерий |
|---|---|---|---|---|---|---|
| W-4 | MCP UI-инструменты (`ui_dom_html`, `ui_dom_query`, `ui_js_eval`, `ui_click`, `ui_type`, `ui_screenshot_dom`, `ui_call_bound`) поверх `webview-dbg`/Playwright | Wails MCP (16 tools) | 🟡 | ⏱ | ⏳ | тест `mcp_ui.py` |
| W-5 | `events.Android.*` → `events.Common.*` (battery, network, theme, screen-lock, low-memory) через `JavaBridge` → `Bus.Emit` | Wails `ANDROID.md` | 🟡 | ⏱ | ⏳ | тест `events_android.py` |
| W-6 | Сверка `android-api` с Wails `Android.*`: Torch, BiometricAuthenticate, TTS, SecureSet/Get, Notify, Haptics, Brightness, Orientation, StatusBar, KeepAwake, Share, OpenURL, Keyboard insets, Screen protect | Wails `ANDROID.md` | 🟡 | ⏱ | ⏳ | `andr_endpoints.py`/`mcp_android.py` PASS |
| W-7 | `shouldInterceptRequest` / in-process UI (UI из памяти Go, без localhost для `/ui/*`) | Wails `ANDROID.md` | 🟡 | ⏱ | ⏳ | тест `webRO`/`webRW` |
| W-8 | GitHub Pages demo (`x2v0.github.io/goshell/demo/`) на mock-бэкенде | `mtapi/demo/` | 🟢 | ⚡ | ⏳ | демо открывается |

### P2 — потом

| # | Шаг | Откуда | Сложность | Скорость | Статус | Критерий |
|---|---|---|---|---|---|---|
| W-9 | Auto-updater (MCP `update_check`/`update_download` через GitHub Releases + UI-кнопка) | Wails `pkg/updater` | 🔴 | 🐢 | ⏳ | самообновление APK |
| W-10 | Profiles в одном YAML (генератор `wta-*.yaml` из `goshell.yaml`) | Wails `profiles` | 🟡 | ⏱ | ⏳ | один YAML |
| W-11 | File associations (`intent-filter` text/plain, application/json) | Wails | 🟡 | ⏱ | ⏳ | «Открыть с помощью goshell» |
| W-12 | `AGENTS.md` в `goshell` (инструкция для LLM-агентов) | Wails `AGENTS.md`/`CLAUDE.md` | 🟢 | ⚡ | ⏳ | файл есть |
| W-13 | `application.Mobile`-обёртка (Android/iOS/desktop) | Wails `ANDROID.md` | 🔴 | 🐢 | ⏳ | не приоритет (iOS не нужен) |

### Волны выполнения
1. **Волна 1 (🟢⚡):** M-1 → M-2 → M-3 → W-1 → W-2 → W-3.
2. **Волна 2 (🟡⏱):** W-4 → W-5 → W-6 → W-7 → W-8.
3. **Волна 3 (🔴🐢 / P2):** W-9 → W-10 → W-11 → W-12 → W-13.


### P2 — Идеи из Flutter (W-14…W-19)

| # | Шаг | Откуда | Сложность | Скорость | Статус | Критерий |
|---|---|---|---|---|---|---|
| W-14 | Reactive store + подписки на `Bus` (замена ручных `setInterval(loadLogs, 3000)`; `subscribe(fn)` → обновление DOM по SSE/WS) | Flutter `StreamBuilder`/`ValueNotifier` | 🟢 | ⚡ | ⏳ | `app.js` обновляется по событиям, а не по таймеру |
| W-15 | Golden tests (Playwright `toHaveScreenshot`) — визуальные регрессии UI | Flutter golden tests | 🟢 | ⚡ | ⏳ | `make test-ui` включает скриншот-сравнение |
| W-16 | DevTools-расширение: timeline (события `Bus` с TS), memory (Go heap), network (fetch в `webview-dbg`) | Flutter DevTools | 🟡 | ⏱ | ⏳ | `/debug` показывает timeline/memory/network |
| W-17 | State-preserving hot reload (`sessionStorage` + soft reload; `make dev` vs `make dev-restart`) | Flutter Hot Reload | 🟢 | ⚡ | ⏳ | состояние UI сохраняется при `make dev` |
| W-18 | Split APK по ABI (`abis:` в `wta-*.yaml`, `--split-per-abi`) | Flutter `--split-per-abi` | 🟡 | ⏱ | ⏳ | отдельные APK arm64/x86_64 |
| W-19 | Error boundary + crash reporting (`window.onerror` → `Bus.Emit("ui.error")` → `/api/logs`/`/debug`) | Flutter `FlutterError.onError` | 🟢 | ⚡ | ⏳ | ошибки UI видны в `/debug` |

**Волна 2.5 (🟢⚡/🟡⏱):** W-14 → W-15 → W-19 → W-17 → W-16 → W-18.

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
