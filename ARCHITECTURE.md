# goshell Architecture

`goshell` — Android-бэкенд на Go. Использует архитектуру «Матрешка» (5 уровней сборки).

## 🏗 Уровни сборки

1. **base.apk** — пустой скелет (без WebView, минимальные разрешения).
2. **goRO.apk** — на базе `base` + Headless Go Server (Read-Only).
3. **goRW.apk** — на базе `goRO` + SAF Write.
4. **webRO.apk** — на базе `goRO` + WebView UI (Read-Only).
5. **webRW.apk** — на базе `webRO` + SAF Write.

## 📂 Go Build Tags

- `//go:build !rw` (По умолчанию) — только `fs` (локальные файлы).
- `//go:build rw` — подключает `safblob` (прямой Unix-сокет без тяжелых библиотек).
- `//go:build web` — включает `embed` с HTML/CSS/JS для дашборда.

## 🔌 REST API
Защищено токеном (Bearer Header или `?token=`).
- `GET /api/logs`
- `GET /api/files`
- `GET /api/options`
- `GET /api/saf` — planned (не реализовано, 404).
