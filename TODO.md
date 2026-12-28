# TODO.md — goshell (локальные/текущие задачи)

> **GOALS.md** — глобальная цель (куда идём). **TODO.md** — локальные/текущие задачи.
> **ROADMAP.md** — тактика (шаги). **TODO.md** — что делаем **сейчас**.

## Сейчас — доделать все goshell plugins (`ctx`, `stc-go`)

> **Плагины — внешние** (`github.com/x2v0/goshell-plugins`) — **не** в deepsick. deepsick — **оркестратор** (`root.Load(...)` — импорт из `goshell-plugins`).

- [ ] **Плагины `ctx` (stc-go)** — доделать все кубики goshell как `ctx`-плагины:
  - [x] `mesh` (`ygg`) — 3 MCP (`mesh_status`/`mesh_lan`/`mesh_direct`) — ✅ (deepsick `cmd/core/mesh_plugin.go`)
  - [x] `android-api` (71) — MCP `android`+`android_methods` — ✅ (`android_plugin.go`)
  - [x] `dns` (DoH) — DoH для `github` — ✅ (`dns_plugin.go`)
  - [x] `github` — `gh_*` 19 MCP — ✅ (`github_plugin.go`)
  - [x] `fs` — локальная ФС (Repository) — ✅ (`fs_plugin.go`)
  - [x] `webview-dbg` (CDP) — 6 `ui_*` MCP — ✅ (`goshell-plugins/webview-dbg` — Component + Eval/HTML/Query/Click/Type/DomTree + Handler/Pages/JS)
  - [ ] `shell` — `shell_exec` (MCP), `/shell` REST — ⏳ **ОТЛОЖЕНО** (см. `docs/SHELL-PLUGIN.md`: TTY — future, proot ❌, плагины `shell-*`)
  - [x] `events` — `Bus`, `emit_event`/`wait_for_event`, SSE/WS — ✅ (`pkg/events/` — `cec90bd`, `goshell-plugins/events`)
  - [ ] `mcp` — `/mcp` JSON-RPC 2.0 — ⏳
  - [ ] `safblob` — SAF (Unix-сокет), IPC v1 — ⏳
  - [ ] `files` / `repository` — `fs`, `safblob`, `github` — ⏳
  - [x] `sick` — базис APK (rw+web+shell allow) — **не** `stc-go` плагин (APK-базис; убрать из списка плагинов)

### Вопросы по плагинам (уточнить)

- [x] `sick` — **убрать** из списка плагинов (это **базис APK**, не `stc-go` плагин) — ✅
- [x] `files`/`repository` — `fs` + `github` + `safblob` — ✅ (в `goshell-plugins`)


### pkg/events + pkg/mcp (ядро) — ✅

- [x] `pkg/events/` — `events.go`, `ws.go`, `android_events.go`, `sse.go`, `events_test.go` (`cec90bd`)
- [x] `pkg/mcp/` — `types.go`, `mcp.go`, `options.go`, `idem.go` (`b14fad4`) — ядро: `MCP` + `Register` + `Handle`
- [x] 33 tools через `Register` (`mcp_tools_*.go`); `/mcp` → `m.Handle`; `mcp.go`/`idempotency.go` удалены (`dd6a3ee`)

### goshell-plugins — создан

- [x] `goshell-plugins` — `github.com/x2v0/goshell-plugins` (public) — 8 плагинов: `mesh`, `android`, `dns`, `github`, `fs`, `events`, `safblob`, `webview-dbg`
- [x] `deepsick` — оркестратор (`501bc8a`): 8 плагинов из `goshell-plugins` (`main.go` — импорт; `/api/devtools/json`; `-tags rw`)
- [ ] `goshell` `v0.3.0` (тег — с `pkg/events`) + `go get` в deepsick (вместо `replace` локально)

## Далее — документация (`docs/`)

- [ ] `docs/<кубик>.md` ↔ `docs/<plug>.md` — для каждого кубика/плагина (что делает, **все функции**, примеры использования)
- [ ] `docs/uc-<кубик>.md` ↔ `docs/uc-<plug>.md` — use cases (примеры использования)
- [ ] `docs/tests.md` — описания **всех** CLI-тестов (что проверяют, как запускать)
- [ ] `docs/demos.md` — описания **всех** WebView-demo (что показывают, как открыть)
- [ ] `docs/PLUGINS.md` — единый индекс: кубик ↔ `stc-go` плагин (две реализации)
- [ ] `docs/CUBES.md` — единый индекс кубиков (build tags)
- [ ] **Вопрос:** `docs/<кубик>.md` + `docs/<plug>.md` (**два** файла на каждый — кубик compile-time, плагин runtime) — **или** один `docs/<name>.md` (описание) + `docs/uc-<name>.md` (use cases)? — **уточнить**

## Далее — `all` / APK / `goROF` / demo

- [ ] `all:` — **все** возможные APK (сейчас 5: base, goRO, goRW, webRO, webRW; **+ goROF + sick** → 7; **+ demo** — если есть `wta-demo*.yaml`)
- [ ] `goROF` — добавить в `all`/`release` (сейчас отдельная цель) **или** `gh release upload`
- [ ] `sick` — добавить в `all` (сейчас отдельная цель)
- [ ] demo APK — проверить `wta-demo*.yaml` (если нет — demo = `docs/demo/` GitHub Pages, **не** APK)
- [ ] `verify_apks.py` — обновить под 7 APK (сейчас 5)
- [ ] `make all` = 7 APK (base, goRO, goROF, goRW, webRO, webRW, sick) — **согласен?**

### Разведка перед `all`/`docs` (batch)

- [ ] `ls docs/`, `ls docs/demo/`, `ls tests/`, `ls wta*.yaml`
- [ ] `cat wta-demo*.yaml` (если есть)
- [ ] `Makefile` — `all:`, `release:`, `demo`, `apk:`
- [ ] `ls pkg/`, `ls pkg/*/` — API-функции кубиков
- [ ] `rg -n "stc-go|plugin|плагин" .` (без `node_modules`)
- [ ] `cat ~/deepsick/PLUGINS.md` (референс), `README.md` (раздел «Плагины»)

## Отложено

- [ ] **`shell` plugin** — отложено (TTY — future, proot ❌; см. `docs/SHELL-PLUGIN.md`). Плагины: `shell` (core), `shell-whitelist`, `shell-deny-list`, `shell-deny-args`, `shell-paths`, `shell-env-clean`, `shell-timeout`, `shell-maxoutput`, `shell-audit-ring`, `shell-audit-jsonl`, `shell-approval-auto`, `shell-sandbox-none`, `shell-preset` — **потом** (`mcp`/`webview-dbg`/`safblob` — ✅)
- [ ] **TTY** (будущее, `ctx`-plugin) — лёгкий встроенный интерпретатор (no subprocess, no env leak, no path escape, no network, no fork, audit, sandbox built-in). Замена Termux. **Proot — ❌**
- [ ] Старые теги (`v0.1.0`…`v0.1.5` goshell, `v0.1.1`…`v0.5.1` deepsick) — `fetch --tags` rejected (локальные новые hash vs GitHub старые) — **не** трогать (мой выбор) / перезаписать (`push --force --tags`) / удалить
- [ ] `goshell` сокращения (`pkg/android-api` → `pkg/andr`, `pkg/repository/github` → `pkg/gh`, `pkg/repository/fs` → `pkg/fs`, `pkg/repository/safblob` → `pkg/saf`, `pkg/repository` → `pkg/repo`) — **ломает deepsick** (оба репо сразу)
- [ ] `app/go/` → корень в deepsick — не сейчас (deepsick — не goshell)
- [ ] `bridge/` — DeepSeek-мост: `webview`/`browser` транспорты, парсер — заглушки (README: TODO)
- [ ] sandbox (SHELL.md TODO #1) — приоритет средний
- [ ] GitHub Actions — CI workflow
- [ ] Regression corpus 1000+ (TEST.md §9)

## Ссылки

- `GOALS.md` — глобальная цель
- `ROADMAP.md` — тактика
- `ARCHITECTURE.md` — LEGO, API, MCP
- `BUGS.txt` — реестр
- `SHELL.md` — политика `shell_exec`
- `docs/IPC-v1.md` — контракт Go ↔ Java
- `docs/from-scratch-to-apk.md` — пример
- `deepsick/PLUGINS.md` — референс (плагины `stc-go`)
