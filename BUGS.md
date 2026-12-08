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
