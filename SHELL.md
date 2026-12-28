# SHELL.md — политика безопасности `shell_exec`

`shell_exec` — MCP-инструмент (JSON-RPC 2.0, `/mcp`). Запускает команды **на телефоне**, от имени процесса `goshell`. Это **самый опасный** инструмент. Документ описывает: как он ограничен у нас, как у других harness, что ещё не сделано.

> **Стратегия (см. `docs/SHELL-PLUGIN.md`):** Termux — **временное** решение. **TTY** (будущее, `ctx`-plugin) — лёгкий встроенный интерпретатор, безопасность **встроена**. **Proot — ❌** (тяжёлый, выкидываем). `shell` — платформа плагинов (policy/sandbox/audit/approval/env/output/interpreter).

## 1. Как у нас

Два уровня: **compile-time** (BUG-021, A3) и **runtime** (внутри `rw`).

### 1.1. Compile-time — `shell` только в `rw`-сборке

| Механизм | Где | Что даёт |
|---|---|---|
| `//go:build rw` | `shell.go`, `mcp_shell.go` | В `goRO`/`webRO` кода `shellExec` **физически нет** |
| `shellcfg.go` (без тега) | `shellCfg`, `newShellCfg`, `defaultShellAllow` | Только данные (тип, конструктор) — без `exec` |
| hooks (`nil` в `ro`) | `mcp.go`: `mcpShellToolsFn`, `mcpShellCallFn`, `initMCPShellFn` | `mcp.go` не знает про shell; `ro` → hook nil |
| `init()` в `rw` | `mcp_shell.go`: `initMCPShellFn = initMCPShell` | `rw` → `initMCPShell(shCfg)` ставит hooks |
| `-allow-shell` на `ro` | `main.go` | `log.Fatal("shell requires rw build")` (SRS SHELL-01) |
| `opts.Shell` | `options.go` | Только при `mode == "rw"` |

**Гарантия:** на `goRO`/`webRO` `shell_exec` **не существует** — не «выключен», а **не скомпилирован**. `make test-shell-ro` (BUG-021) проверяет: `server_ro -allow-shell` → `exit != 0`.

### 1.2. Runtime — внутри `rw`

| Механизм | Где | Что даёт |
|---|---|---|
| `-allow-shell` (default `false`) | `main.go` | Без флага `shell_exec` **нет** в `tools/list` |
| **Whitelist** | `defaultShellAllow`: `go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta` (+ `-shell-allow`) | Только эти команды |
| **Deny** (`shellDenied`) | `rm`/`rmdir`/`shutdown`/`reboot`/`kill`/`killall`/`pkill`/`dd`/`mkfs`/`chmod`/`chown`/`chroot`/`mount`/`umount`; `git --force`/`-f`/`--mirror`, `git push --delete`/`-d` | **До** whitelist (deny важнее) |
| **Без `sh -c`** | `exec.CommandContext(cmd, args...)` | Никакой shell-интерпретации (`;`, `|`, `$()`) |
| **`cwd` внутри root** | `filepath.Rel` → `..` → отказ | Команда не стартует вне `-root` |
| **Timeout** | 30s default (max 120s) | Зависшая команда убивается |
| **MaxOut** | 256KB, truncate | Нет OOM от вывода |
| **`destructiveHint: true`** | `toolSpec.Annotations` | LLM/UI видит, что инструмент опасен |

### 1.3. Чего **нет** (честно)

- **Sandbox (OS-level)** — нет. `shellExec` запускает команду в **том же** процессе/правах, что и сервер. `cwd` внутри root — **не** изоляция ФС: команда может писать вне `root`, если есть права (у процесса есть `getExternalFilesDir()` + SAF).
- **Сеть-политика** (egress proxy) — нет. `go get`, `git clone`, `python3 -c 'urllib...'` — могут в сеть.
- **Audit log** — только `log` в ring (500 строк), не структурированный (кто/когда/что).
- **`ask`-режим** — нет. Только allow/deny.
- **Deny по аргументам** — только `git`-флаги. `go run ./malicious`, `go build`, `wta` — можно.
- **Fail-closed при недоступном sandbox** — не применимо (sandbox нет).

## 2. Как у других harness

| Harness | Механизм | Уровень | Изоляция |
|---|---|---|---|
| **Claude Code** | Permission rules (`allow`/`ask`/`deny`, deny → ask → allow); sandboxed Bash; sandbox runtime (`@anthropic-ai/sandbox-runtime`); auto mode (классификатор); `strictAllowlist` (сеть); deny по имени тула | Policy + OS-level | Seatbelt (macOS) / bubblewrap (Linux) — ФС и сеть **на уровне процесса** |
| **OpenAI Codex** | Restrictive-by-default; kernel sandbox; egress proxy; permission profiles; `require_escalated`; safe/unsafe правила | OS-level + policy | Kernel sandbox + egress proxy |
| **DeepSeek Harness (DSH)** | `dsh-shell` (`ShellExecRequest.sandboxPolicy`); `SandboxMode`/`SandboxEnforcement`; `secret_cli` (без shell, один approval, clean env, writable root); `sandbox_permissions` + justification; `SANDBOX_UNAVAILABLE` (fail-closed) | Policy + sandbox | Sandbox с writable root; fail-closed |
| **Microsoft Agent Framework** | `ShellPolicy` (regex allow/deny, deny важнее, pre-filter); `LocalShellTool` (без изоляции); `DockerShellTool` (OCI); `Hyperlight CodeAct` (microVM) | Regex + контейнер/microVM | Docker / Hyperlight |
| **Gemini CLI** | `--approval-mode` (`auto_edit`), `tools.allowed`/`tools.exclude`, `mcp.excluded`, policy engine | Policy | — (нет OS-level sandbox) |
| **goshell (у нас)** | `//go:build rw` + `-allow-shell` + whitelist/deny + `cwd` внутри root + timeout + `destructiveHint` | Compile-time + policy | **Нет** OS-level sandbox |

**Вывод:** Claude/Codex/DSH — **OS-level sandbox** (Seatbelt/bubblewrap/kernel/microVM) + egress. У нас — **compile-time** (shell только в `rw`) + **policy** (whitelist/deny). Это **слабее** по изоляции, но **сильнее** по compile-time гарантии (в `ro` shell-кода нет).

## 3. TODO (что стоит добавить)

| # | Что | Приоритет | Почему |
|---|---|---|---|
| 1 | **Sandbox (OS-level)** — `unshare`/`chroot`/SELinux domain (root) или отдельный процесс с ограниченными правами | Высокий | Главный разрыв с Claude/Codex/DSH |
| 2 | **Audit log** — JSONL (ts, cmd, args, cwd, exit, user) | Средний | Кто/когда/что запустил |
| 3 | **`ask`-режим** — «спросить человека» (как Claude `ask`) | Средний | Не всё можно решить allow/deny |
| 4 | **Deny по аргументам** — `go run`, `go get`, `go install`, `wta` (?) | Средний | Whitelist по имени — дыра |
| 5 | **Fail-closed** — если sandbox недоступен → не запускать | Низкий | После #1 |
| 6 | **Egress proxy** — сеть только через allowlist | Низкий | После #1 |

## 5. Изоляция профилей Android (SberTech, 2026-12-09)

Статья: [«Кто видит ваши приложения в Android»](https://habr.com/ru/companies/sberbank/articles/1114612/) — изоляция пользователей/профилей.

### 5.1. Три барьера (DAC, SELinux, FBE)

- **DAC** — Unix-права (`UID = userId * 100000 + appId`). Приложение профиля A (UID 10247) **не** читает файлы профиля B (UID 1010247) → `EACCES`.
- **SELinux** — MAC (контекст `untrusted_app`). Работает **поверх** DAC.
- **FBE** — пофайловое шифрование (AES-256-XTS, CE/DE-ключи). Без ключа — шифротекст.

**Вывод:** `shell` `goshell` — **свой UID** (`u0_aXXX`), **не** `root` → **не** читает чужие профили. **Даже root** — **не** обходит SELinux/FBE, **не** даёт `INTERACT_ACROSS_USERS` (signature-барьер).

### 5.2. Куда ставить `deepsick` (с `shell`)

**Не в Owner.** `deepsick` с `shell` — **недоверенное** приложение. **Рекомендация:** **Secondary User** (свой UID, своё шифрование, соседи не видят) **или** **Private Space** (Android 15+, скрыт, но **profile group**).

| Вариант | Свой userId | Обнаружение | Своё шифрование |
|---|---|---|---|
| Secondary User | да | нет | да |
| Private Space | да (profile) | виден в profile group | да |
| Work Profile / Shelter | да (profile) | да (managed) | да |
| Hidden Space (вендоры) | **нет** | — | **нет** |

**Вывод:** **Secondary User** — **максимум** (соседи не видят `deepsick`). **Private Space** — **компромисс**. **Work Profile** — **детектируется** (managed).

### 5.3. Что **не** изолируется (общее)

- **`localhost`** (`127.0.0.1`) — **общий** между профилями. `goshell` слушает `127.0.0.1:8333` → **доступен** из **любого** профиля. **Митигация:** `-token` (уже), **или** `Network permission` (GrapheneOS).
- **`VPN`** (`tun0`) — **общий** (виден из другого профиля). `goshell` `shellExec` — **не** скрывает VPN.
- **`ADB`** — видит **все** профили (при включённой отладке). **Митигация:** отключать ADB вне использования.

**Вывод:** `shell` **не** даёт **полной** изоляции — `localhost`/VPN/ADB — **общие**. **Для `deepsick`:** `-token` + Secondary User + отключённый ADB.

### 5.4. `shell` + `Shizuku` (ADB-level)

`Shizuku` (UID 2000) — **видит все профили**, все пакеты, все процессы. **`goshell` `shellExec`** — **обычный UID** (`u0_aXXX`), **не** `Shizuku`. **`Shizuku`** — **расширенный режим** (как `rish`), **P3** (`ROADMAP.md` F?).

**Вывод:** **`shell` в `goshell` — безопаснее `Shizuku`** (UID приложения, **не** ADB). **`Shizuku`** — **потом** (если нужно — **P3**).

## 4. Ссылки

- `BUG-021` — `shell_exec` на `goRO` обходил RO (A3 compile-time фикс).
- `ARCHITECTURE.md` — LEGO-модель, `shell` = `rw` + `-allow-shell`.
- `docs/IPC-v1.md` — контракт Go ↔ Java.
