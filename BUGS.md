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
