# from-scratch-to-APK — собрать APK с нуля на телефоне

> **Цель:** показать полный путь от пустого репо до готового APK — **100% Termux, без ПК**.
> **Инструменты:** `gh` (MCP `gh_raw`), `shell_exec` (MCP, whitelist), `wta` (external), `go`.
> **Тест:** `tests/from_scratch.py` (mock GitHub, порт 8372, `server_rw -allow-shell`).

## 0. Предусловия

- Termux: `go`, `git`, `make`, `python3`, `wta` (`pkg install`).
- `goshell` собран: `make build` → `build/server_rw`.
- Токен GitHub: `GITHUB_TOKEN` (env), MCP `gh_*` (19 tools).
- Запущен `server_rw -allow-shell` (MCP `/mcp`, REST `/shell`).

## 1. Шаги (7)

### Шаг 1 — создать репо (MCP `gh_raw`, POST `/user/repos`)

```json
{"method": "POST", "path": "/user/repos",
 "body": {"name": "my-apk", "private": false, "auto_init": true}}
```

→ `201 Created` — репо `owner/my-apk` готов.

### Шаг 2 — клонировать (MCP `shell_exec`, `git clone`)

```json
{"name": "shell_exec",
 "arguments": {"cmd": "git", "args": ["clone", "https://github.com/owner/my-apk.git", "my-apk"]}}
```

→ `exit_code: 0`, `my-apk/` создан.

### Шаг 3 — инициализировать Go-модуль (`shell_exec go mod init`)

```json
{"name": "shell_exec",
 "arguments": {"cmd": "go", "args": ["mod", "init", "github.com/owner/my-apk"], "cwd": "my-apk"}}
```

→ `go.mod` создан.

### Шаг 4 — инициализировать `wta`-конфиг (`shell_exec wta init`)

```json
{"name": "shell_exec",
 "arguments": {"cmd": "wta", "args": ["init", "-name", "my-apk", "-package", "com.example.myapk"], "cwd": "my-apk"}}
```

→ `wta-*.yaml` созданы (по образцу `goshell`).

### Шаг 5 — собрать APK (`shell_exec make apk` или `wta build`)

```json
{"name": "shell_exec",
 "arguments": {"cmd": "make", "args": ["apk"], "cwd": "my-apk"}}
```

→ `build/my-apk.apk` (APK на телефоне, **~17 секунд**).

### Шаг 6 — создать релиз (MCP `gh_raw`, POST `/repos/{owner}/{repo}/releases`)

```json
{"method": "POST", "path": "/repos/owner/my-apk/releases",
 "body": {"tag_name": "v0.1.0", "name": "v0.1.0", "draft": false}}
```

→ `201 Created` — релиз `v0.1.0` готов.

### Шаг 7 — проверить релиз (MCP `gh_raw`, GET `/repos/{owner}/{repo}/releases`)

```json
{"method": "GET", "path": "/repos/owner/my-apk/releases"}
```

→ `200 OK`, массив релизов, `[0].tag_name == "v0.1.0"`.

## 2. Claude Code vs deepsick — APK на телефоне

| Свойство | Claude Code | `deepsick` (на телефоне) |
|---|---|---|
| **Среда** | облако / desktop | **телефон** (Termux, 100% local) |
| **Сборка APK** | нет (не Android) | **`make apk`** — ~17 сек |
| **`gh repo create`** | есть (gh CLI) | **MCP `gh_raw`** (POST `/user/repos`) |
| **Shell** | sandbox (Seatbelt/bubblewrap) | `shell_exec` (whitelist + deny, compile-time `rw`) |
| **Android API** | нет | **71 метод** (`/api/andr/*`, MCP `android`) |
| **Файлы** | локально | SAF (без `READ_EXTERNAL_STORAGE`) |
| **Первый шаг** | — | **APK на телефоне** (`from-scratch-to-APK`) |

**Вывод:** `deepsick` **догоняет** Claude Code по shell/файлам/MCP — и **обгоняет** по Android-API и APK-сборке **на самом телефоне**.

## 3. Что дальше (ROADMAP)

- ✅ **from-scratch-to-APK** — этот документ + `tests/from_scratch.py`.
- ⏳ **GitHub Actions** — CI workflow (Ubuntu + Android SDK + `wta build`).
- ⏳ **P2/P3** — W-9..W-13, F1–F6 (shell_explain, gh_bulk, sandbox, audit log).

## 4. Ссылки

- `ROADMAP.md` — тактика (шаги).
- `GOALS.md` §1.5 — «Догнать и перегнать Claude Code».
- `tests/from_scratch.py` — mock-тест (7 шагов, порт 8372).
- `SHELL.md` — политика `shell_exec`.
