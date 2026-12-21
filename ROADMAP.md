# ROADMAP.md — goshell (LEGO) + mtapi → goshell

> **Правило квот:** DeepSeek могут кончиться в любой момент. Каждый шаг атомарный: `go build` → `go test` → `make tests` → коммит. Остановился — обнови статус в этом файле. Продолжил — `cat ROADMAP.md` → первый `⏳` с `P0`, у которого все зависимости `✅`.

## Легенда

- **P0** — блокер (без него нельзя двигаться).
- **P1** — важно (следующий шаг).
- **P2** — потом.
- **P3** — TODO (не сейчас).
- Статусы: `✅ done`, `🔄 in progress`, `⏳ todo`, `⛔ blocked`.
- **Сложность:** 🟢 низкая, 🟡 средняя, 🔴 высокая.
- **Скорость:** ⚡ <30 мин, ⏱ 1–2 ч, 🐢 >2 ч.

## Где мы (текущее состояние, 2026-12-20)

- **`goshell` v0.1.8**, LEGO-модель (оси `ro`/`rw` × `headless`/`web` + кубики).
- **Кубики:** `rw` (safblob), `web` (embed UI), `shell` (= `rw` + `-allow-shell`), `events`, `github`, `mcp`, `android-api`, `webview-dbg`.
- **7 APK-целей:** `base`, `goRO` (clean min-raw), `goROF` (full RO), `goRW`, `webRO`, `webRW`, `sick`.
- **Go-серверы:** `cmd/server` (full), `cmd/server-min-raw` (clean).
- **Тесты:** `make tests` — 20 целей; Go unit ×4 тега; Python integration.
- **`BUGS.md`:** BUG-007…021 + CFG-02.
- **`gh_*`:** 22 tools.
- **`android-api`:** `dev.mtapi` (Java), `pkg/android-api/` (Go), `Process` + JSON-RPC, MCP `android`+`android_methods`, REST `/api/andr/<method>`.
- **`webview-dbg`:** отдельный модуль `x2v0/webview-dbg`, в `goshell` — `/api/devtools/json`.
- **Сделано (2026-12-20):**
  - `scripts/help.py` + `make help` (без `grep`/`awk`); `demo-*` → `*`.
  - Hot Reload: `-dev`/`-ui-dir`, `/api/dev-version`, `GOSHELL_DEV` poll, `make dev`/`make dev-apk`.
  - Bindings: `scripts/gen_bindings.py` → `ui/bindings.js` + `bindings.d.ts` (REST, MCP, android).
  - `goROF` наследует `goRO.apk`; `goRO` без UI (убран `embed`).

## Приоритет: Wails-подход (jsdom/node) vs Playwright

**Playwright на Termux/Android — НЕ работает.** `npx playwright --version` → `Error: Unsupported platform: android`.
Значит M-2 (Playwright) и W-4/W-15 (Playwright) — **на Termux недоступны**.

**Wails-подход (работает на Termux):**
- `jsdom` (npm) + `node --test` — DOM без браузера (вкладки, `runApi`, `loadFiles`, `btn-test-auth`, `btn-save`).
- `node --check` — синтаксис JS (работает, `v26.13.1`).
- `acorn` (npm) — парсинг JS.
- `eslint` (npm) — линтер.
- `mock.js` — UI без Go-сервера (уже есть, M-1 ✅).

**Приоритет:** M-2/M-3 — **jsdom + `node --test`** (Wails-подход), **не** Playwright.
**Playwright** — на ПК/CI (если будет), **не** на Termux.
**W-4/W-15** (Playwright) — пересмотреть: **`webview-dbg`** (на устройстве) или **jsdom**.

## Этапы

### P0 — Wails-max + mtapi tests (Волна 1)

| # | Шаг | Откуда | Сложность | Скорость | Статус | Критерий |
|---|---|---|---|---|---|---|
| M-1 | Mock-бэкенд для `ui/` (`mock.js` / `?mock=1`: перехват `fetch('/api/*')`, `/mcp`, `/andr/*`) | `mtapi/demo/` | 🟢 | ⚡ | ✅ | UI открывается без Go-сервера (`mock.js`, 97 строк) |
| M-2 | **Wails-подход:** `jsdom` + `node --test` для UI (`tests/e2e/ui.test.js`: вкладки, `runApi`, `loadFiles`, `loadLogs`, `btn-test-auth`, `btn-save`, `bindings.js`) — **НЕ Playwright** (`Unsupported platform: android`) | `mtapi/tests/` + Wails | 🟢 | ⚡ | ⛔ | `make test-ui` (node --test) зелёный | — cancelled: jsdom/acorn/eslint — external, не в продукте; UI-тесты — `webview-dbg` (на устройстве), если понадобится
| M-3 | JS-линтеры/структурные тесты (`jsdom`, `eslint`, `acorn`, `node --check`) | `mtapi/tests/` | 🟢 | ⚡ | ⛔ | `make test-ui` + lint PASS | — cancelled: acorn/eslint — external, не в продукте
| W-1 | MCP `emit_event` / `wait_for_event` (через `Bus`) | Wails `examples/mcp` | 🟢 | ⚡ | ✅ | `/mcp` tools/list содержит оба; тест `mcp_events.py` |
| W-2 | Typed Events: реестр `RegisterEventType` + `events.d.ts` в `gen_bindings.py` | Wails `pkg/events` | 🟢 | ⚡ | ✅ | `events.d.ts` генерируется, `make bindings` ок |
| W-3 | `make doctor` (`scripts/doctor.py`) | Wails `doctor` | 🟢 | ⚡ | ✅ | exit 0 при полном наборе |

### P1 — Wails-max (Волна 2)

| # | Шаг | Откуда | Сложность | Скорость | Статус | Критерий |
|---|---|---|---|---|---|---|
| W-4 | MCP UI-инструменты (`ui_dom_html`, `ui_dom_query`, `ui_js_eval`, `ui_click`, `ui_type`, `ui_screenshot_dom`) поверх `webview-dbg` | Wails MCP | 🟡 | ⏱ | ✅ | тест `mcp_ui.py` |
| W-5 | `events.Android.*` → `events.Common.*` (battery, network, theme, screen-lock, low-memory) | Wails `ANDROID.md` | 🟡 | ⏱ | ✅ | тест `events_android.py` |
| W-6 | Сверка `android-api` с Wails `Android.*` (Torch, Biometrics, TTS, SecureStorage, Notify, Haptics, Brightness, Orientation, StatusBar, KeepAwake, Share, OpenURL, Keyboard insets, Screen protect) | Wails `ANDROID.md` | 🟡 | ⏱ | ✅ | `andr_endpoints.py`/`mcp_android.py` PASS |
| W-7 | `shouldInterceptRequest` / in-process UI | Wails `ANDROID.md` | 🟡 | ⏱ | ⛔ | тест `webRO`/`webRW` | | — cancelled: goshell — HTTP-сервер (Go — отдельный процесс); in-process — Wails-архитектура (gobind/JNI), не применима; UI-инструменты — W-4 (webview-dbg CDP)
| W-8 | GitHub Pages demo (`x2v0.github.io/goshell/demo/`) на mock-бэкенде | `mtapi/demo/` | 🟢 | ⚡ | ⏳ | демо открывается |

### P2 — потом

| # | Шаг | Откуда | Сложность | Скорость | Статус | Критерий |
|---|---|---|---|---|---|---|
| W-9 | Auto-updater (MCP `update_check`/`update_download` через GitHub Releases + UI-кнопка) | Wails `pkg/updater` | 🔴 | 🐢 | ⏳ | самообновление APK |
| W-10 | Profiles в одном YAML (генератор `wta-*.yaml` из `goshell.yaml`) | Wails `profiles` | 🟡 | ⏱ | ⏳ | один YAML |
| W-11 | File associations (`intent-filter` text/plain, application/json) | Wails | 🟡 | ⏱ | ⏳ | «Открыть с помощью goshell» |
| W-12 | `AGENTS.md` в `goshell` | Wails `AGENTS.md` | 🟢 | ⚡ | ⏳ | файл есть |
| W-13 | `application.Mobile`-обёртка (Android/iOS/desktop) | Wails `ANDROID.md` | 🔴 | 🐢 | ⏳ | не приоритет |
| W-14 | Reactive store + подписки на `Bus` (замена `setInterval`) | Flutter `StreamBuilder` | 🟢 | ⚡ | ⏳ | `app.js` обновляется по событиям |
| W-15 | Golden tests (Playwright `toHaveScreenshot`) | Flutter golden tests | 🟢 | ⚡ | ⏳ | `make test-ui` включает скриншот-сравнение |
| W-16 | DevTools-расширение: timeline/memory/network | Flutter DevTools | 🟡 | ⏱ | ⏳ | `/debug` показывает timeline/memory/network |
| W-17 | State-preserving hot reload (`sessionStorage` + soft reload; `make dev` vs `make dev-restart`) | Flutter Hot Reload | 🟢 | ⚡ | ⏳ | состояние UI сохраняется при `make dev` |
| W-18 | Split APK по ABI (`abis:` в `wta-*.yaml`, `--split-per-abi`) | Flutter `--split-per-abi` | 🟡 | ⏱ | ⏳ | отдельные APK arm64/x86_64 |
| W-19 | Error boundary + crash reporting (`window.onerror` → `Bus.Emit("ui.error")`) | Flutter `FlutterError.onError` | 🟢 | ⚡ | ⏳ | ошибки UI видны в `/debug` |

### P2 — E. `mtapi` на основе `goshell`

| # | Шаг | Статус | Критерий готовности | Зависит |
|---|---|---|---|---|
| E1 | `mtapi` = `goshell`-сборка (`android` + `web` + свой `mtapi.yaml`) | ⏳ | APK | D7 (✅) |
| E2 | `README.md` — «`mtapi` — пример использования `goshell`» | ⏳ | доки | E1 |

### P3 — TODO (не сейчас)

| # | Шаг | Статус | Заметка |
|---|---|---|---|
| F1 | `events`/`github`/`mcp` — отдельные build tags? | ⏳ | Сейчас всегда включены. |
| F2 | `shell_explain` (гипотеза по stderr) | ⏳ | Уникально (GitVerse MCP). |
| F3 | `gh_bulk_*` (массовые операции) | ⏳ | Идея из GitVerse MCP. |
| F4 | `webview-dbg` UI (debug overlay, DOM tree, inspect) | ⏳ | «Потом расширим». |
| F5 | `sandbox` для shell (OS-level) | ⏳ | `SHELL.md` TODO #1. |
| F6 | `audit log` для shell (JSONL) | ⏳ | `SHELL.md` TODO #2. |
| B2 | (опц.) `make release` — bump + 5 APK | ⏳ | APK на GitHub |

## Волны выполнения

1. **Волна 1 (🟢⚡):** M-1 → M-2 → M-3 → W-1 → W-2 → W-3.
2. **Волна 2 (🟡⏱):** W-4 → W-5 → W-6 → W-7 → W-8.
3. **Волна 2.5 (🟢⚡/🟡⏱):** W-14 → W-15 → W-19 → W-17 → W-16 → W-18.
4. **Волна 3 (🔴🐢 / P2):** W-9 → W-10 → W-11 → W-12 → W-13.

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
- **Playwright на Termux** — `Unsupported platform: android`. **Замена:** `jsdom` + `node --test` (Wails-подход). Playwright — ПК/CI. **Да.**
