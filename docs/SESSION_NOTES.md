# Заметки по сессии и восстановлению контекста

## Исходная сессия

- ID: `ses_dca56ba4bffe4uwGkIlD18txFI`
- Заголовок в базе: `zapret-auto`
- Рабочая папка сессии: `C:/Windows/system32`
- База OpenCode: `C:\Users\whytu\.local\share\opencode\opencode.db`
- Таблицы: `session_v2`, `session_message`, `session_part`

### Как восстановить содержимое

Если контекст снова потерян, можно выгрузить сообщения сессии через SQLite. В Windows удобно использовать `winsqlite3.dll` из PowerShell (как это уже делалось) или любой SQLite-клиент.

Ключевой запрос:

```sql
SELECT m.seq, m.type, m.id, p.ordinal, p.type, p.data
FROM session_part p
JOIN session_message m ON p.message_id = m.id
WHERE p.session_id = 'ses_dca56ba4bffe4uwGkIlD18txFI'
ORDER BY m.seq, p.ordinal;
```

## Что было в исходной сессии

- Обсуждалось создание приложения для обхода блокировок Discord, YouTube, Telegram, Spotify, SoundCloud и др.
- Пользователь не хочет вручную искать рабочую стратегию; нужен автоподбор.
- Выбран подход: оркестратор над `winws` (zapret), стек Go + Web UI.
- Проект начат как `zapret-auto` в `C:\Users\whytu\zapret-auto`.
- Были созданы каркасы `config`, `probe`, `strategy`, `engine`.
- Go установлен: `go1.27.4 windows/amd64`, путь `C:\Program Files\Go\bin\go.exe`.
- Git установлен: `C:\Program Files\Git\cmd\git.exe`, репозиторий инициализирован, коммитов не было.

## Решения текущей сессии

- Проект переименован в **Net Anarchy** (UI, README), репозиторий — `net-anarchy`.
- Модуль Go: `github.com/WhyTunesWorkspace/net-anarchy`.
- Реализован полноценный MVP: управление процессом, API, веб-панель, автоподбор, сохранение выбранной стратегии.
- Официальные релизы собираются с `winws`, WinDivert, `cygwin1.dll`, fake-файлами и `lists/` из Flowseal/zapret.
- Добавлен установщик Inno Setup с выбором папки, ярлыками и UAC-лаунчером.
- Бинарники не коммитятся в git; `scripts/package-release.ps1` скачивает их при упаковке.
- Лицензии сторонних компонентов лежат в `third_party/`.
- Документация хранится в `docs/`, чтобы контекст не терялся.

## Требования пользователя (актуальные)

1. Доделать программу.
2. Выложить на GitHub.
3. Добавить README, инструкцию по установке и использованию.
4. Поставлять winws и зависимости в архиве.
5. Сделать инсталлятор с выбором места установки.
6. Сохранять текстовые дампы/документацию, чтобы не терять контекст.

## Что осталось

- Проверить установщик и запуск с реальным `winws.exe` под администратором.
- Проверить авто-переключение на реальных блокировках.
- Опционально: служба Windows, горячая перезагрузка конфига, экспорт логов.

## Ограничения окружения

- В текущей PowerShell-сессии `go` и `git` могут не быть в `PATH`; используйте полные пути:
  - `C:\Program Files\Go\bin\go.exe`
  - `C:\Program Files\Git\cmd\git.exe`
- `gh` установлен и авторизован (`WhyTunesWorkspace`).
- `winws.exe` есть в `dist\package`, но реальный обход под администратором ещё не проверялся.
