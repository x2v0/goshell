# goshell

**Универсальный Android-бэкенд на Go.** Собирается в 5 разных APK из одного кода.

## 🚀 Сборка
```bash
make clean && make all
```

## 🧪 Тесты
```bash
make tests
```

## 🔐 Безопасность
Все запросы требуют токен, генерируемый при первом запуске.

## 📊 Статус (v0.1.5)

- **5 APK**: `base`, `goRO`, `goRW`, `webRO`, `webRW` (разные package names — ставятся одновременно).
- **RO-семантика (BUG-007)**: `goRO`/`webRO` отдают `405` на `POST /api/files` (`readOnlyRepo`, `ErrReadOnly`). `goRW`/`webRW` пишут (`200`).
- **Тесты**: `make tests` — RO (`405`) + RW (`200`) + webRO/webRW; критерий Хиппа (RED→GREEN).
- **Web demos**: `make demo-webRO` / `demo-webRW` — WebView + `/ui/*` (embed) + токен из `/`.
- **`-root` fix**: RO-варианты читают `getExternalFilesDir()/content` (совпадает с Java-локальным fallback).
- **`make help`** — список целей.
- **Реестр инцидентов**: `BUGS.md`.

## 📚 Документация

- `ARCHITECTURE.md` — 5 уровней, package names, build tags.
- `BUGS.md` — реестр (BUG-007).
- `STEPS.md`, `RESURRECT.md` — в `~/deepsick` (там же Phase 4/5).
