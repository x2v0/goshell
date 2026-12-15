# IPC v1 — контракт между Go (safblob) и Java (ServerService)

Статус: черновик, 15.12.2026. Заменяет неявный протокол `LIST`/`WRITE`/`READ`/`ATTR`
(строки, разделённые пробелом). Закрывает BUG-010, BUG-011, BUG-012, BUG-013.
Основание: GS-SRS-001 (IPC-01, IPC-02, WRT-04, DAT-01, DAT-02).

## 1. Транспорт

- Unix domain socket, имя `@goshell-saf` (константа в Go и Java).
- **Открытый вопрос (IPC-01):** Go `net.Dial("unix", "@goshell-saf")` превращает
  ведущий `@` в NUL-байт; Android `LocalServerSocket("@goshell-saf")` добавляет
  NUL **перед** именем. Одинаковая строка → разные адреса. Требует проверки на
  устройстве; v1 фиксирует **логическое** имя, байты адреса — отдельно.
- Одно соединение — одна операция (как сейчас). Политика переподключения —
  в Go (`withConn`), но **без слепого повтора** (BUG-014 / WRT-06).

## 2. Формат запроса

    <op> <relLen> <rel>\n
    <op> <relLen> <rel> <off> <len>\n     (READ, WRITE — с телом)

- `<op>` — `LIST` | `READ` | `WRITE` | `ATTR`.
- `<relLen>` — длина `<rel>` в **байтах UTF-8** (не `String.length()`).
- `<rel>` — путь как **одно поле**, ровно `<relLen>` байт. Пробелы, кириллица,
  комбинирующие символы сохраняются байт-в-байт. `relLen=0` → корень.
- `<off>`, `<len>` — десятичные, для `READ`/`WRITE`.
- Для `WRITE` после `\n` идут ровно `<len>` байт тела.

Примеры:

    LIST 0\n                     → корень
    LIST 8\n        sample A      → dir "sample A" (8 байт UTF-8)
    LIST 8\n        тест          → dir "тест" (8 байт UTF-8: D1 82 D0 B5 D1 81 D1 82)
    WRITE 11\n      two words.md 0 3\nabc
    WRITE 7\n       т.md 0 3\nabc


### Разбор заголовка (побайтово, не `split`)

1. `readToken(in, ' ')` -> `<op>` (до первого пробела)
2. `readToken(in, ' ')` -> `<relLen>` (int)
3. `readNBytes(in, relLen)` -> `<rel>` (ровно `relLen` байт; пробелы внутри сохраняются)
4. Для `READ`/`WRITE`: `readToken(in, ' ')` -> `<off>`, `readToken(in, '\n')` -> `<len>`
   Для `LIST`/`ATTR`: `readToken(in, '\n')` -> пусто (проверка конца строки)

При `relLen=0` поле `<rel>` пустое, но пробел остаётся: `"LIST 0 \n"`.
Go: `fmt.Sprintf("LIST %d %s\n", len(dir), dir)` -> при `dir=""` -> `"LIST 0 \n"`.
`rel` с пробелами (например `two words.md`) читается ровно `relLen` байт — не режется.
## 3. Формат ответа

    OK <n>\n                              (LIST: n строк; READ: n байт; WRITE/ATTR: n=0)
    <n строк LIST>                        (имя\tразмер\tmtime\tisdir\n)
    <n байт READ>
    ERR <code> <msg>\n

Коды ошибок:

| code | смысл |
|---|---|
| `bad request` | не разобрать заголовок (нет полей, неверный relLen) |
| `not found` | путь отсутствует (LIST/READ/ATTR) |
| `incomplete` | тело WRITE короче `<len>` — файл **не изменён** |
| `unsupported` | неизвестный `<op>` |
| `readonly` | запись в RO-сборке (WRT-01) |
| `internal` | внутренняя ошибка SAF/сокета (не `not found`/`incomplete`) |

## 4. Семантика по операциям

### LIST
- `relLen=0` → корень (BUG-013: три формы корня — omitted, `/`, `""` — совпадают).
- Отсутствующий каталог → `ERR not found` **без** `mkdirs` (BUG-012).
- Побочных эффектов нет (DAT-02).
- Ответ: `OK <n>\n`, затем `n` строк `имя\tразмер\tmtime\tisdir`.

### READ
- `off` за пределами файла → `OK 0\n` (пусто), не ошибка.
- Чанк ≤ 256 КиБ; Go крутит цикл по `off += len(chunk)` (как сейчас).
- Отсутствует → `ERR not found`.

### WRITE
- Читать ровно `<len>` байт. Недобор → `ERR incomplete`, **файл не менять**
  (BUG-011: сейчас `fos.write(wbuf)` пишет нулевой хвост).
- `relLen=0` → `ERR bad request` (нельзя писать в корень).
- Путь с пробелом/кириллицей → сохраняется байт-в-байт (BUG-010).
- **SAF-ветка:** `openOutputStream(docUri, "wt")` — перезапись существующего;
  создание нового (`createDocument`) — **вне v1**, отдельно (WRT-02).
  Недобор в SAF-ветке → `ERR incomplete` (сейчас `OK 0` — BUG-017).

### ATTR
- `OK <size> <mtime> <isdir>\n`. Отсутствует → `ERR not found`.

## 5. Совместимость и переход

- Текущий протокол (строка через пробел) — **v0**, несовместим с v1.
- Переход: Go (`safblob.go`) и Java (`ServerService.java`) обновляются **вместе**;
  APK-варианты, собранные из разных ревизий, несовместимы.
- `HELLO <version>\n` handshake (IPC-01) — **отложен** до v2; v1 полагается на
  то, что оба конца из одной сборки.
- `currentTree == null` → `handleLocal` (локальный fallback); v1 не меняет выбор.

## 6. Что НЕ входит в v1 (отдельные задачи)

- `HELLO`/версия/аутентификация handshake (IPC-01).
- `createDocument` / create-only / revision precondition (WRT-02, WRT-03).
- Request ID / reconciliation (WRT-06, BUG-014).
- SHA-256 read-back после WRITE (WRT-04).
- `LIST` для несуществующего пути — политика «not found» vs «пустой» (DAT-02).
- Байты адреса сокета на Android (IPC-01, открытый вопрос §1).

## 7. Трассировка

| Требование | Раздел v1 |
|---|---|
| IPC-01 | §1 (частично), §5 (handshake отложен) |
| IPC-02 | §2 (relLen + UTF-8 поле) |
| DAT-01 | §4 LIST (relLen=0 = корень) |
| DAT-02 | §4 LIST (без побочных эффектов) |
| WRT-04 | §4 WRITE (incomplete → ERR) |
| BUG-010 | §2 |
| BUG-011 | §4 WRITE |
| BUG-012 | §4 LIST |
| BUG-013 | §4 LIST + §2 |
| BUG-014 | §5, §6 (отложен) |
| BUG-017 | §4 WRITE (SAF incomplete) |
| BUG-018 | §4 (ERR вместо молчаливого обрыва) |
