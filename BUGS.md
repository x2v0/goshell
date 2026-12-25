# BUGS.md — реестр инцидентов (правило #27, Хипп)

## BUG-007: goRO/webRO не read-only — Save пишет файлы

**Симптом:** `POST /api/files` на `goRO` возвращает `200` и пишет в `content/`.
**Причина:** `storage_ro.go` возвращал `fs.NewFS(root)`, а `fs.FS.Save` пишет на диск.
           RO-семантика не enforced ни в `main.go`, ни в `Repository`.
**Тест:** `tests/test_api.py::check("RO: POST /api/files -> 405")` при `EXPECT_RO=1`.
**Фикс:** `readOnlyRepo{fs}` в `storage_ro.go`; `ErrReadOnly` в `repository.go`;
         `main.go` отдаёт `405` на `ErrReadOnly`.
**Дополнительно:** старый `go run ./cmd/server` (`$WORK/b001/exe/server`) держит порт 8334.
**Статус:** закрыт (v0.1.3).

## BUG-008: RO-сервер падал на Android — `root="content"` относительный

**Симптом (потенциальный):** `webRO`/`goRO` на устройстве — `Storage init failed`
в `logcat -s goshell-server:*`, WebView `waitForServer` таймаутит 15 с,
показывает «Server did not start».

**Причина:** `ServerService.startServer()` запускал Go с `-root` по умолчанию
(`"content"`). `flag.String("root", "content", ...)` резолвится относительно
`os.Getwd()` процесса, а CWD Android-процесса ≠ `getExternalFilesDir()`.
`fs.NewFS("content")` мог падать при `MkdirAll` (нет прав в CWD).

**Тест:** `tests/test_api.py` + `tests/verify_apks.py` (на хосте CWD пишется,
поэтому тест не ловит; на Android ловится только `logcat`).

**Фикс:** `ServerService.startServer()` передаёт явный `-root`:
`new File(getExternalFilesDir(null) ?? getFilesDir(), "content")`.

**Дополнительно:** unit-тесты (`make test-unit`, 4 tag-комбинации) и
`make verify` (`wta inspect --json`: `versionCode=2`, `versionName=0.1.5`,
4 уникальных `jniLibs.sha256`) — для раннего детекта регрессий.

**Статус:** закрыт (v0.1.5).

---

## BUG-009: Template.apk кэширует jniLibs — goRO=goRW по размеру

**Симптом:** `goRO.apk` и `goRW.apk` — оба ровно `2810365` байт
(подозрение, что `wta` вшил один `.so` в оба).

**Проверка:** `make verify` (Hipp: 4 уникальных `jniLibs.sha256`).

**Результат:** **ложная тревога.** 4 уникальных sha256:
`b85a1e78...` (goRO), `bf3edf54...` (goRW), `1738ec83...` (webRO), `fdf33525...` (webRW).
Совпал только сжатый размер APK — случайность.

**Тест:** `tests/verify_apks.py` (защита от будущих регрессий: если `wta`
однажды перестанет перезаписывать `jniLibs`, тест упадёт на `SHARED sha256`).

**Статус:** не баг (v0.1.5).

---

## BUG-010: safHandle разбивает строку по пробелу — J3/J4/J6/J9

**Симптом:** `LIST sample A` → `OK 0` (пустой список); `LIST тест` → `OK 0`;
`WRITE two words.md 0 3` → `OK 0`, на диске `two []`; `WRITE т.md` → `OK 0`,
на диске `Ñ\x82.md [97,98,99]`.

**Причина:** `android/ServerService.java` `safHandle`:
`String[] parts = line.split(" "); String rel = parts[1];`
Пробел в имени режет путь; `parts.length < 2` для `LIST ` (пустой dir);
`readLine` читает байты как `char` (`sb.append((char) c)`) — UTF-8 `D1 82`
превращается в два `char` → двойное кодирование.

**Тест (внешний):** `probe.py` J3, J4, J6, J9 (`java-results.txt`).

**Тест (в репо, RED):** `tests/probe_java.py` — падает на `a8eeaab`
(CASE 1 `OK 0`, CASE 3 `two []`, CASE 5 `Ñ\x82.md`). GREEN: имена с пробелом
и кириллицей сохраняются байт-в-байт.

**Фикс:** длина-префикс (или таб-разделитель) + путь как одно UTF-8 поле;
`readLine` → `InputStreamReader(in, UTF_8)` (или читать байты до `\n`).
См. IPC-02.

**Статус:** фикс (v0.1.6), GREEN (probe_java J3/J4/J6/J9).

## BUG-011: короткое чтение тела WRITE — нулевой хвост (J7)

**Симптом:** `WRITE part.md 0 5` + 3 байта → `OK 0`, на диске
`[97,98,99,0,0]`.

**Причина:** `handleLocal` `case "WRITE"`:
`byte[] wbuf = new byte[(int) wlen]; while (total < wlen) { r=in.read(...); if (r<=0) break; total+=r; } fos.write(wbuf);`
`total` не используется при записи — буфер уходит целиком с нулевым хвостом.

**Тест (внешний):** `probe.py` J7 (`java-results.txt`).

**Тест (в репо, RED):** `tests/probe_java.py` CASE 4 — падает на `a8eeaab`
(`part.md [97,98,99,0,0]` при `OK 0`). GREEN: неполное тело → `ERR incomplete`,
файл не меняется.

**Фикс:** `if (total < wlen) { writeErr(out, "incomplete"); return; }` **до**
`f.getParentFile().mkdirs()` и `new FileOutputStream(f)` (файл не создаётся при недоборе).
См. WRT-04 (success только после сверки длины).

**Статус:** фикс (v0.1.6), GREEN (probe_java CASE 4).

## BUG-012: LIST создаёт каталоги (mkdirs) — E3 рост дерева

**Симптом:** `GET ?dir=sample A` → 200 `[]`; `GET after` → 200, **7 записей**
вместо 2 (`/тест`, `/sample`, `/two`, `/sample A`, `/Ñ\x82ÐµÑ\x81Ñ\x82`, `/Ñ\x82.md`).

**Причина:** `handleLocal` `case "LIST"`: `if (!f.exists()) f.mkdirs();`
Просмотр списка создаёт отсутствующие каталоги — побочный эффект.

**Тест (внешний):** `bridge.py` MODE java, `GET after` (`bridge-results.txt`).

**Тест (в репо, RED):** `tests/bridge_api.py` — падает на `a8eeaab`
(`GET after` -> 7 записей вместо 5). GREEN: `LIST` не создаёт каталогов,
`not found` для отсутствующих.

**Фикс:** `if (!f.exists()) { writeErr(out, "not found: " + rel); return; }` без `mkdirs`.
См. DAT-02 (listing без побочных эффектов).

**Статус:** фикс (v0.1.6), GREEN (bridge_api GET after = 5).

## BUG-013: `GET /api/files` без dir → 500; `dir=/` → ведущий `/`

**Симптом:** `GET /api/files` (no dir) → 500 `safblob: bad request`;
`GET ?dir=/` → 200 `['/тест', '/sample A']` (ведущий `/`);
`GET ?dir=sample A` → 200 `[]`.

**Причина:** `safblob.go` `List`: `io.WriteString(c.conn, "LIST "+dir+"\n")` —
при `dir=""` шлёт `"LIST \n"`, Java `split(" ")` → `parts.length=1` → `ERR bad request`.
При `dir="/"`: `strings.TrimSuffix("/","/") + "/" + parts[0]` = `"/" + parts[0]` — ведущий `/`,
форма пути отличается от `dir=""`.

**Тест (внешний):** `bridge.py` MODE java, `GET` и `GET ?dir=/` (`bridge-results.txt`).

**Тест (в репо, RED):** `tests/bridge_api.py` — падает на `a8eeaab`
(`GET /api/files` -> 500). GREEN: три формы корня совпадают.

**Фикс:** `safblob.go` шлёт `LIST /` при `dir==""` (или нормализует dir);
Java принимает `LIST` без rel как корень. См. DAT-01.

**Статус:** фикс (v0.1.6), GREEN (bridge_api 200 / без /).

## BUG-014: `withConn` слепой повтор WRITE при ошибке транспорта

**Симптом (потенциальный):** `Save` может записать дважды при ошибке
транспорта — повтор `fn()` после `closeLocked` + `dialLocked`.

**Причина:** `safblob.go` `withConn`:
`err := fn(); if err == nil { return nil }; c.closeLocked(); ... return fn()`
Повтор без сверки результата по ID (WRT-06).

**Тест (в репо):** `tests/write_idempotency.py` — 5 PASS (POST без requestId → 400;
POST с requestId → 200; повтор с тем же → 200 из журнала; новый → 200;
файл один — не дублируется). GREEN: requestId + журнал (100).

**Фикс:** `main.go` — `requestId` (обязательный, SRS Write intent) + `idemLog` (100)
+ `ErrUnknownResult` → 503; `idempotency.go` (idemGet/idemPut); `safblob.go`
`Save` → `withConn` (retry идемпотентно); `mock_saf` LIST из files;
`Makefile` test-idem. См. WRT-06.

**Статус:** фикс (v0.1.8), GREEN (write_idempotency.py).

## BUG-015: пустой token отключает auth

**Симптом (потенциальный):** `-token ""` → все запросы проходят без `Authorization`.

**Причина:** `main.go` `auth`:
`if token == "" { h(w, r); return }` — проверка отключена.

**Тест (в репо, RED):** `tests/token_required.py` — на `a8eeaab` сервер
стартует с пустым токеном (FAIL). GREEN: `log.Fatal`, exit != 0.

**Фикс:** `log.Fatal("token is required (SRS API-03)")` после `flag.Parse()` в `main()`.
См. API-03.

**Статус:** фикс (v0.1.6), GREEN (token_required.py).

## BUG-016: не-POST → List; `/api/saf` нет; options без mode

**Симптом (потенциальный):** `PUT`/`DELETE` на `/api/files` идут в ветку списка;
`/api/saf` описан в `ARCHITECTURE.md`, обработчика нет;
`/api/options` не содержит `mode`/`variant`/`version`.

**Причина:** `main.go` `setupMux`: `if r.Method == http.MethodPost { ... }` —
все остальные методы → `dir := ...; repo.List(...)`. `/api/saf` в `setupMux` отсутствует.
`/api/options` → `map` из `root` + `endpoints` (без mode).

**Тест (в репо, RED):** `tests/api_contract.py` — на `a8eeaab`
PUT → 200 (FAIL). GREEN: PUT/DELETE → 405, `/api/*` → 404,
options mode/variant/version/root="content".

**Фикс:** `main.go`: `switch r.Method` (405 + `Allow`), `/api/` catch-all (404),
`/api/options` → mode/variant/version/root=alias; `variant_*.go` (4 файла,
build tags); `ARCHITECTURE.md` `/api/saf` → planned. См. DAT-06, CFG-05.

**Статус:** фикс (v0.1.7), GREEN (api_contract.py).

---

## BUG-017: handleWrite (SAF) — OK 0 при недоборе тела

**Симптом (потенциальный):** `handleWrite` в SAF-ветке при недоборе тела
пишет `OK 0` вместо `ERR incomplete`; файл может остаться частичным.

**Причина:** `ServerService.java` `handleWrite`:
`while (totalRead < len) { int n = body.read(buf, 0, toRead); if (n <= 0) break; os.write(buf, 0, n); totalRead += n; }`
после цикла — безусловный `out.write("OK 0\n")`. Аналог BUG-011, но в SAF-ветке.

**Тест (в репо):** `tests/probe_java.py` J10 — readExact (incomplete → null,
exact → abcde, 3 → abc). **PENDING-DEVICE:** SAF `handleWrite` целиком
(ContentResolver — на устройстве).

**Фикс:** `if (totalRead < len) { writeErr(out, "incomplete"); return; }` до `OK 0`;
для SAF — не открывать `openOutputStream("wt")` до проверки длины либо
писать во временный и подменять после сверки. См. WRT-04, WRT-05.

**Статус:** фикс (v0.1.8), PENDING-DEVICE (probe_java J10 — readExact).

## BUG-018: docUriForRel бросает IOException — молчаливый обрыв

**Симптом (потенциальный):** `LIST`/`READ`/`ATTR` на отсутствующий путь в SAF-ветке →
`IOException("not found: ...")` → `safHandle` ловит `Exception` → `logv` →
**ответа нет** → Go висит до таймаута.

**Причина:** `docUriForRel` бросает `IOException` при отсутствующем сегменте;
`safHandle` `catch (Exception e) { logv("saf handle failed: " + e); }` —
не пишет `ERR` в `out`.

**Тест (в репо):** SAF-ветка — `handleSaf` `throws IpcException` (компилируется
в `probe_java.py`/`bridge_api.py` с заглушкой `throws IpcException`).
**PENDING-DEVICE:** SAF целиком (ContentResolver — на устройстве).

**Фикс:** `IpcException(code, msg)` (static class); `docUriForRel` —
`throw new IpcException("not found", seg)`; `safHandle` — `try` внутри
`try-with-resources` + `catch IpcException` → `writeErr(e.code, e.getMessage())`,
`catch Exception` → `ERR internal`, внешний `catch IOException` → `logv`;
`handleSaf` `throws IOException, IpcException`; `docs/IPC-v1.md` §3 +`internal`.

**Статус:** фикс (v0.1.8), PENDING-DEVICE (SAF целиком на устройстве).

## BUG-019: API принимает `?token=` в query (SRS API-02 запрещает)

**Симптом (потенциальный):** `GET /api/files?token=<t>` проходит авторизацию;
SRS API-02 требует только `Authorization` header, query credentials disallowed.

**Причина:** `main.go` `auth`:
`t = r.URL.Query().Get("token")` — fallback на query.

**Тест (в репо, RED):** `tests/test_api.py` `401 Query rejected (API-02)`
+ `api_test.go` `TestAuthQueryRejected` — на `a8eeaab` `?token=` → 200 (FAIL).
GREEN: `?token=` → 401.

**Фикс:** `main.go` `auth`: убран `else { t = r.URL.Query().Get("token") }` — только `Authorization: Bearer`. См. API-02, API-04.

**Статус:** фикс (v0.1.8), GREEN (test_api.py + api_test.go).

## CFG-02: process.pid() — API 37.2+ при minApi 26

**Симптом (потенциальный):** `startServer()` вызывает `process.pid()`;
Android указывает метод в публичном API с уровня 37.2. На API 26 возможен
сбой при выполнении или ошибка сборки со старыми SDK.

**Причина:** `ServerService.java` `startServer()`:
`logv("server started pid=" + process.pid());` — необязательный вызов.

**Тест:** PENDING-DEVICE — DEX-инспекция (нет вызова process.pid()),
старт на API 26/34/36 (4 и 16 КБ). См. CFG-02.

**Фикс:** `process.pid()` удалён; `logv("server started")` — без PID.
См. CFG-02.

**Статус:** фикс (v0.1.8), PENDING-DEVICE (DEX + API 26/34/36).

---

## BUG-020: Refresh() deadlock — дубль treeMu.Lock

**Симптом (потенциальный):** вызов `Refresh()` зависает навсегда (горутина
блокируется на втором `r.treeMu.Lock()` без `Unlock`).

**Причина:** `github.go` `Refresh()` — два патча наложились: первый добавил
`treeMu.Lock/Unlock` + `r.mu.Lock`, второй вставил ещё один `treeMu.Lock`
внутри `r.mu.Lock()` (без `Unlock`). Go-компилятор deadlock не ловит,
`go vet` тоже (не проверяет lock-order).

**Тест (в репо, RED):** `github_test.go` `TestRefreshNoDeadlock` (горутина +
`time.After(2s)` → `t.Fatal`) + `TestRefreshClearsCache` (`treeCache`/`treeExp`
обнуляются). На старом коде — таймаут 2s → FAIL.

**Фикс:** `Refresh()` переписать целиком (`#30`): один `treeMu.Lock/Unlock`
(без дубля), `r.mu.Lock` → `last = time.Now()` → `Unlock`.

**Коммит:** `979d14e` (fix: Refresh deadlock + TestRefreshNoDeadlock).
`make tests` — 19/19 целей зелёные (rc=0).

**Статус:** фикс (v0.1.9), GREEN (github_test.go TestRefreshNoDeadlock).

---

## BUG-021: shell_exec на goRO обходит RO-семантику

**Симптом (потенциальный):** `goRO.apk` + `-allow-shell` → `shell_exec` работает
на read-only сборке; `shellExec` не ходит через `Repository` → обходит `ErrReadOnly`
(команда `go build`/`git commit`/`wta` пишет на диск, хотя `mode == "ro"`).

**Причина:** `shell.go` без build-тега (компилируется и в `ro`, и в `rw`);
`mcp.go` добавлял `shell_exec` в `tools/list` при `shCfg.Allow` (runtime-флаг,
не `rw`); `shellExec` не проверял `mode`. `Makefile:test-mcp-shell` гонял на
`server_rw` (случайно правильно), `server_ro -allow-shell` не тестировался.

**Тест (в репо, RED):** `tests/shell_ro_denied.py` — на старом коде
`server_ro -allow-shell` стартует (exit 0) → FAIL. GREEN: `log.Fatal`,
exit != 0, stderr `shell requires rw`. `Makefile:test-shell-ro`.

**Фикс (A3, compile-time):**
- `shellcfg.go` (без тега) — `shellCfg`, `newShellCfg`, `defaultShellAllow`.
- `shell.go` (`//go:build rw`) — `shellExec`, `shellDenied`, `truncate`, `shellResult`.
- `mcp.go` — убран `shCfg` из сигнатур `mcpTools`/`mcpHandler`/`mcpToolCall`;
  hooks `mcpShellToolsFn`, `mcpShellCallFn`, `initMCPShellFn` (nil в `ro`).
- `mcp_shell.go` (`//go:build rw`) — `init()` → `initMCPShellFn = initMCPShell`,
  `initMCPShell(shCfg)` устанавливает hooks.
- `main.go` — `-allow-shell` на `ro` → `log.Fatal` (SRS SHELL-01);
  `if initMCPShellFn != nil { initMCPShellFn(shCfg) }`.
- `options.go` — `buildOptions`: `opts.Shell` только при `mode == "rw"`.
- `Makefile` — `test-shell-ro` (20-я цель в `tests:`).

**Статус:** фикс (v0.1.9), GREEN (shell_ro_denied.py + mcp_shell.py 15 PASS).

---

## BUG-022: SIGSYS (faccessat2) на server_host (GOOS=linux) при `shellExec` → `LookPath`

**Симптом:** `make test-shell-rest` — `RemoteDisconnected` (сервер закрывает соединение).
Ручной запуск `server_host -port 8371 -allow-shell` + `POST /shell` → `SIGSYS: bad system call`
(stack: `os/exec.LookPath("echo")` → `Eaccess` → `faccessat2` → `syscall` 0x1b7).

**Причина:** `server_host` собран с `GOOS=linux` (для тестов на хосте).
Go 1.27 `os/exec.LookPath` → `internal/syscall/unix.Eaccess` → `faccessat2` (439).
Android seccomp блокирует `faccessat2` → SIGSYS.
`server_rw` (`GOOS=android`) использует старые syscall → обход.

**Тест (в репо):** `tests/shell_rest.py` — `echo hi` → 200 (падал с RemoteDisconnected
на `server_host`; PASS на `server_rw`).

**Фикс:** `test-misc.mk` `test-shell-rest` — `server_host` → `server_rw` (`GOOS=android`).
Для exec-тестов (shell_exec, /shell, wta) — **`server_rw`**; `server_host` (linux) — только
для тестов без exec (android-api mock, options, mcp-ui, mcp-events).

**Статус:** фикс (v0.1.9), GREEN (`make test-shell-rest` 7 PASS).

---

## BUG-023: go vet — setupMux 9→10 args (тесты не обновлены при изменении сигнатуры)

**Симптом:** `go vet ./...` → `cmd/server/api_test.go:21:83: not enough arguments in call to setupMux`.
`make test-shell-rest` — `make` собрал `server_host` (go build не проверяет тесты), но `go vet`/`go test` упали.

**Причина:** добавлен параметр `shCfg *shellCfg` в `setupMux` (для `/shell`).
`main.go` обновлён, `api_test.go` — нет (9 args, want 10).

**Тест (в репо):** `go vet ./... && go test ./...` — `api_test.go` компиляция.

**Фикс:** `api_test.go` — `setupMux(..., "", nil)` — +`nil` (10-й arg — `shCfg`).
Правило `#31-ext` (go vet + go test после изменения сигнатуры) — снова нарушено
(`go build` не ловит тесты). Урок: после любой смены сигнатуры — `go vet ./... && go test ./...`
и **все** callers (включая `*_test.go`).

**Статус:** фикс (v0.1.9), GREEN (`go vet`/`go test` PASS).

---

## BUG-024: `AndroidApiImpl` не реализует `openURL`/`biometrics`/`secureStorage` (W-6) — javac падает

**Симптом:** `make sick` → `goRO.apk` — `javac failed: AndroidApiImpl is not abstract and does not override abstract method openURL(String) in AndroidAPI`.

**Причина:** `android/AndroidAPI.java` (интерфейс) получил `openURL`/`biometrics`/`secureStorage` (W-6), но `android/AndroidApiImpl.java` — нет. `goRO.apk` не собирался → `sick.apk` не собирался.

**Фикс:** `android/AndroidApiImpl.java` — добавлены `biometrics()` (`KeyguardManager.isDeviceSecure`), `secureStorage(key,value)` (`SharedPreferences`), `openURL(url)` (`Intent.ACTION_VIEW`).

**Статус:** фикс (v0.1.9), `make sick` — EXIT 0, `sick.apk` 14.2 MB.
