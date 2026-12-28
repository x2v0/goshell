# SHELL-PLUGIN.md — `shell` как платформа плагинов

> **SHELL.md** — политика `shell_exec` (как сейчас). **SHELL-PLUGIN.md** — архитектура `shell` как платформы плагинов (Termux → TTY, всё через плагины).
>
> **Стратегия:** Termux — **временное** решение. **TTY** (будущее, `ctx`-plugin) — лёгкий встроенный интерпретатор, безопасность **встроена** внутри. **Proot — ❌** (тяжёлый, выкидываем).

## 1. Стратегия: Termux → TTY

| Этап | Executor | Что | Безопасность |
|---|---|---|---|
| **Сейчас** | `shell-exec-terminal` | `exec.CommandContext` → внешние бинарники (Termux `pkg install`) | policy-плагины (whitelist/deny/args/paths/env) |
| **Будущее** | `shell-exec-tty` | встроенный интерпретатор (no subprocess) | **встроена** в интерпретатор (env-clean, path-resolve, net-deny, no-fork, audit, sandbox) |

**Интерфейс — один и тот же:** `shell.Executor`. `Shell.Exec` не меняется — меняется только `executor` (плагин).

**Proot — ❌.** Не используем. TTY лёгкий (Go-интерпретатор, ~1–2 MB кода), без rootfs, без внешних бинарей. Sandbox — сам интерпретатор.

## 2. Core — `goshell/pkg/shell` (`//go:build rw`)

```
pkg/shell/
├── shell.go        — Shell (оркестратор), Exec()
├── executor.go     — Executor interface, Request, Result
├── policy.go       — Policy interface, Decision (Allow/Deny/Ask)
├── sandbox.go      — Sandbox interface
├── audit.go        — Audit interface, AuditEntry
├── approval.go     — Approval interface
├── command.go      — CommandProvider interface
├── env.go          — EnvProvider interface
├── output.go       — OutputProcessor interface
└── shellcfg.go     — shellCfg, newShellCfg, defaultShellAllow (данные, без тега)
```

**`Shell.Exec` (порядок):**
```
1. audit start (все audit-плагины)
2. policy chain: любой Deny → Deny; любой Ask → Ask; все Allow → Allow
3. Ask → approval (первый, кто ответил)
4. sandbox (первый, кто успешно Wrap)
5. executor.Exec(ctx, req)   ← now: exec.CommandContext; future: builtin
6. output process (truncate → redact)
7. audit end
```

**Default — deny-all (fail-closed).** Пустой `Shell{}` — никаких команд. `goshell-plugins/shell-*` — добавляют политики.

## 3. Перенос SHELL.md → плагины

### 3.1. Compile-time (BUG-021)

| SHELL.md | Плагин/код |
|---|---|
| `//go:build rw` | `pkg/shell/*` — `//go:build rw`; `goshell-plugins/shell*` — все `//go:build rw` |
| `shellcfg.go` (без тега) | `pkg/shell/shellcfg.go` — данные (`shellCfg`, `defaultShellAllow`), **без** `exec` |
| hooks (`nil` в `ro`) | `goshell-plugins/shell-mcp` — `//go:build rw` — MCP `shell_exec`; `ro` — `shell_exec` **не скомпилирован** |
| `init()` в `rw` | `init()` в `goshell-plugins/shell-mcp` — регистрация MCP |
| `-allow-shell` на `ro` | `main.go` — `log.Fatal("shell requires rw build")` (SRS SHELL-01) — **остаётся в goshell cmd/server** |
| `opts.Shell` | `Options` — из `shellcfg` (core) |
| `test-shell-ro` | `server_ro -allow-shell` → `exit != 0` (как сейчас) |

### 3.2. Runtime — всё плагинами

| SHELL.md | Плагин | Что |
|---|---|---|
| `-allow-shell` (default false) | `shell-preset` | Загружается только с `-allow-shell`; без него — core deny-all |
| Whitelist (`go`, `git`, `make`, `ls`, `cat`, `pwd`, `echo`, `python3`, `wta`) | `shell-whitelist` | `CommandProvider` — external (Termux) now → built-in (TTY) future |
| Deny (`rm`, `rmdir`, `shutdown`, `reboot`, `kill`, ...) | `shell-deny-list` | `Deny > Allow` |
| Deny args (`git --force`, `git push --delete`, **+ NEW** `go run`, `go get`, `go install`, `wta`) | `shell-deny-args` | Расширение SHELL.md TODO #4 |
| No `sh -c` | `shell-exec-terminal` (core) | `exec.CommandContext(cmd, args...)` |
| `cwd` внутри root | `shell-paths` | cwd + **NEW**: deny absolute paths, resolve symlinks (SHELL.md дыры 5, 6) |
| Timeout 30s (max 120s) | `shell-timeout` | |
| MaxOut 256KB | `shell-maxoutput` | truncate |
| `destructiveHint: true` | `shell-mcp` | MCP tool annotation |
| **NEW** — env-clean | `shell-env-clean` | `PATH`, `HOME` только (SHELL.md дыра 7) |

### 3.3. SHELL.md TODO → плагины

| # | TODO (SHELL.md) | Плагин | Приоритет |
|---|---|---|---|
| 1 | **Sandbox (OS-level)** | `shell-sandbox-unshare` (namespaces) / **`shell-sandbox-tty`** (future — built-in). **Proot — ❌** | **Высокий** |
| 2 | **Audit log JSONL** | `shell-audit-jsonl` | Средний |
| 3 | **`ask`-режим** | `shell-approval-webview` / `shell-approval-tty` / policy `Ask` | Средний |
| 4 | **Deny по аргументам** (`go run`, `go get`, `go install`, `wta`) | `shell-deny-args` | Средний |
| 5 | **Fail-closed** | core + `shell-sandbox-*` — sandbox unavailable → Deny | Низкий (после #1) |
| 6 | **Egress proxy** | `shell-net-deny` / `shell-net-proxy` | Низкий (после #1) |

### 3.4. Android isolation (SHELL.md §5) — **не плагин**

Документация/рекомендация по деплою: Secondary User, Private Space, localhost/VPN/ADB — общие (`-token`, Network permission), Shizuku — P3. **Не** код.

## 4. Полный список `shell`-плагинов (без proot)

**Core** — `goshell/pkg/shell` (Shell, Executor, интерфейсы).

**Core-плагины** — `goshell-plugins`:
- `shell` — core Component (создаёт `Shell`, `Provide`)
- `shell-mcp` — MCP `shell_exec` (`//go:build rw`)
- `shell-rest` — REST `/shell` (`//go:build rw`)

**Policy** — `shell-whitelist`, `shell-deny-list`, `shell-deny-args`, `shell-paths`, `shell-env-clean`, `shell-ratelimit`.

**Resource** — `shell-timeout`, `shell-maxoutput`.

**Audit** — `shell-audit-ring`, `shell-audit-jsonl`, `shell-audit-webhook` (future).

**Approval** — `shell-approval-auto`, `shell-approval-webview`, `shell-approval-tty`.

**Sandbox** — `shell-sandbox-none` (now), `shell-sandbox-unshare` (next, опционально), **`shell-sandbox-tty`** (future — built-in). **Proot — ❌**.

**Network** — `shell-net-deny`, `shell-net-proxy` (future).

**Executor** — **`shell-exec-terminal`** (Termux, now) / **`shell-exec-tty`** (future, built-in).

**CommandProvider** — `shell-cmd-external` (Termux), `shell-cmd-builtin` (future TTY).

**Preset** — `shell-preset`: whitelist + deny-list + deny-args + paths + env-clean + timeout + maxoutput + audit-ring + approval-auto + sandbox-none (**одна строка** для deepsick).

## 5. TTY — почему это работает (без proot)

```
TTY (future):
  shell-exec-tty → builtin interpreter → no subprocess
     ├── env-clean      — свой env (PATH, HOME) — no leak
     ├── path-resolve   — symlink → root — no escape
     ├── net-deny       — no socket syscalls — no egress
     ├── no-fork        — один процесс — no fork bomb
     ├── no-sh-c        — интерпретатор, не shell — no `;`, `|`, `$()`
     ├── audit          — каждая команда, до/после
     └── sandbox        — сам интерпретатор (no OS dependency)
```

**Proot не нужен** — TTY сам себе sandbox. **Лёгкий** — Go-интерпретатор, без rootfs, без внешних бинарей.

## 6. Everything is plugin — `Shell` = контейнер плагинов

```go
s := shell.New()  // deny-all, no executor

// Policy — плагины
s.AddPolicy(shell.NewWhitelist(shell.DefaultAllow))
s.AddPolicy(shell.NewDenyList(shell.DefaultDeny))
s.AddPolicy(shell.NewDenyArgs(...))
s.AddPolicy(shell.NewPaths(root))
s.AddPolicy(shell.NewEnvClean())
s.AddPolicy(shell.NewRateLimit(10, time.Minute))

// Resource — плагины
s.SetTimeout(30 * time.Second)
s.SetMaxOutput(256 * 1024)

// Audit — плагины
s.AddAudit(shell.NewAuditRing(500))
s.AddAudit(shell.NewAuditJSONL("audit.jsonl"))

// Approval — плагины
s.AddApproval(shell.NewApprovalAuto())

// Sandbox — плагины
s.AddSandbox(shell.NewSandboxNone())   // now
// s.AddSandbox(shell.NewSandboxUnshare()) // next
// s.AddSandbox(shell.NewSandboxTTY())    // future

// Executor — плагин
s.SetExecutor(shell.NewExecTerminal()) // now — Termux
// s.SetExecutor(shell.NewExecTTY())    // future — built-in
```

**Через stc-go:**
```go
// Core plugin
func Component() stc.Component {
    return stc.Component{
        Name: "shell",
        Apply: func(ctx *stc.Context) (stc.Inverse, error) {
            s := shell.New()
            ctx.Provide("shell", s)
            return func() error { s.Close(); return nil }, nil
        },
    }
}

// Policy plugin
func Whitelist() stc.Component {
    return stc.Component{
        Name: "shell-whitelist",
        Apply: func(ctx *stc.Context) (stc.Inverse, error) {
            ctx.Inject("shell", func(s *shell.Shell) {
                p := shell.NewWhitelist(shell.DefaultAllow)
                s.AddPolicy(p)
                // Inverse — rollback (LIFO)
            })
            return func() error { return nil }, nil
        },
    }
}
```

**Dynamic (hot reload):** `root.Load(shell.Component())` → `root.Load(shell-whitelist.Component())` → `root.Load(shell-deny-args.Component())` → runtime `root.Load(shell-ratelimit.Component())` → unload → `Inverse` → `s.RemovePolicy(p)` — capability removed.

## 7. Fail-closed

- **Core** — deny-all
- **Sandbox unavailable** → Deny (fail-closed)
- **Approval unavailable** → Deny
- **Audit unavailable** → warning (не блокировать; audit post-facto)
- **Любой Policy Deny** → Deny
- **No executor** → Deny (error)

## 8. Build tags

- `pkg/shell/*` — `//go:build rw` (BUG-021)
- `goshell-plugins/shell*` — `//go:build rw`
- `deepsick` — `go build -tags rw`
- `goRO`/`webRO` — `pkg/shell` не компилируется — `shellExec` физически нет

## 9. Ссылки

- `SHELL.md` — политика `shell_exec` (как сейчас)
- `ARCHITECTURE.md` — LEGO-модель, `shell` = `rw` + `-allow-shell`
- `BUG-021` — `shell_exec` на `goRO` обходил RO (compile-time фикс)
- `docs/IPC-v1.md` — контракт Go ↔ Java
- `goshell-plugins` — внешние плагины (`https://github.com/x2v0/goshell-plugins`)
