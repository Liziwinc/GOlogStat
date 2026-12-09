## Задание 5. Тесты `logstat`
**Зачем:** без тестов ты не можешь доказать ни один крайний случай, а на собеседовании
именно тесты отличают «писал код» от «отвечал за код».

**Тема:** `testing`, табличные тесты, `t.Run`, `errors.Is`.
- https://pkg.go.dev/testing#hdr-Examples
- https://go.dev/doc/tutorial/add-a-test

**Сделать:**
1. `internal/logstat/app_test.go`, package `logstat` (белый ящик: нужны `correctLine`,
   `spaceLine`).
2. `TestPrepareLine` — таблица, минимум 8 кейсов:
   пустая строка; строка из пробелов; валидная `INFO`; валидная `ERROR` с сообщением
   из трёх слов; несколько пробелов между словами; `TRACE`; невалидная дата; два токена.
   В каждом кейсе проверяй все три поля `LineResult` целиком, а не только `Kind`.
3. `TestScanFile` — на `strings.NewReader`. Считай вручную: 4 строка `INFO/ERROR/WARN/DEBUG`,
   2 битых, 1 неизвестный уровень → проверяй `LevelType`, `MessageError`, `BrokenCount`
   точными значениями.
4. `TestScanFileScannerError` — `strings.NewReader` со строкой 100 КиБ;
   утверждай `errors.Is(err, bufio.ErrTooLong)` и **нулевой** `Result`
   (`res.LevelType == nil`, `res.MessageError == nil`, `res.BrokenCount == 0`).
5. `TestMapToSortSliceTieBreak` — две пары с равным счётчиком; проверяй точный
   порядок (счётчик по убыванию, затем ключ по возрастанию).

**Ограничения:**
- Только `testing` + `strings`, без testify и testify-подобных хелперов.
- Никаких `reflect.DeepEqual` на мапы там, где хватает сравнения двух ключей —
  иначе тест не объяснит, что сломалось.
- Не подгоняй ожидания под текущее поведение. Если тест падает — сначала решай,
  чей баг: теста или кода.

**Definition of Done:**
- [ ] `go test ./... -v` зелёный
- [ ] `go vet ./...` чистый, `gofmt -l .` пустой
- [ ] покрыты все 8 кейсов `PrepareLine` и точный `Result` в `ScanFile`
- [ ] могу объяснить вслух: почему `package logstat`, а не `logstat_test`;
      что делает `t.Run` и как из него прочитать имя кейса;
      почему в тесте ошибки проверяется `errors.Is`, а не `err != nil`;
      почему `Result{}` сравнивается с nil-мапами, а не с `len() == 0`

**Сдача:** ветка `task/05-tests` (или два коммита в `master`, если ветки лень — реши и скажи),
`go test ./... -v > /tmp/test.log`, присылай путь к файлу тестов.

**Ориентир по времени:** 2–3 часа.