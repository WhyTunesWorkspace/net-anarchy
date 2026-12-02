# Состояние проекта Net Anarchy

Дата: 2026-12-02

## Цель

Сделать Windows-приложение, которое избавляет пользователя от ручного перебора стратегий zapret/winws:

- автоматически тестирует набор стратегий;
- проверяет доступность конкретных сервисов (YouTube, Discord, Telegram, Spotify, SoundCloud);
- выбирает рабочую стратегию и держит её запущенной;
- периодически перепроверяет и переключается при деградации;
- даёт локальную веб-панель и логи.

## Что уже сделано

- Go-проект в `C:\Users\whytu\zapret-auto`.
- Модуль: `github.com/WhyTunesWorkspace/net-anarchy` (репозиторий `net-anarchy`, продукт Net Anarchy).
- Реализованы пакеты:
  - `internal/config` — JSON-конфиг, значения по умолчанию, `winws_path`, `winws_extra_args`, тайминги, цели.
  - `internal/strategy` — модель стратегии и встроенный каталог из 8 шаблонов.
  - `internal/probe` — HTTP-проверки и `AllCriticalOK`.
  - `internal/winws` — запуск/остановка `winws.exe`, кольцевой буфер логов, Windows-специфичные атрибуты процесса.
  - `internal/engine` — автоподбор, health-check, авто-переключение, сохранение выбранной стратегии.
  - `internal/api` — JSON API.
  - `internal/web` — встроенный `index.html` (go:embed).
  - `cmd/netanarchy` — точка входа.
- Добавлены `README.md`, `LICENSE`, `configs/config.example.json`, `docs/ARCHITECTURE.md`.
- `go build ./...` проходит (проверено 2026-12-02).
- Git-репозиторий инициализирован, коммитов пока нет.

## Принятые решения

- **Не писать свой DPI-движок.** Используем проверенный `winws`/zapret, а Net Anarchy — оркестратор.
- **Go + встроенный Web UI.** Один бинарник, без внешних зависимостей и CDN.
- **Не включать сторонние бинарники в репозиторий.** Пользователь сам кладёт `winws.exe` и файлы zapret в `bin/`.
- **Имя проекта:** Net Anarchy. Репозиторий: `WhyTunesWorkspace/net-anarchy`, локальная папка — `zapret-auto`.
- **Модуль:** `github.com/WhyTunesWorkspace/net-anarchy`.

## Текущий статус

| Область | Статус |
|---------|--------|
| Сборка Go | OK (`go build ./...`) |
| Веб-интерфейс | Готов, но не проверен в браузере с реальным winws |
| Управление winws | Реализовано, требует проверки на реальном `winws.exe` |
| Автоподбор | Реализован, требует проверки на реальных блокировках |
| GitHub | Репозиторий `WhyTunesWorkspace/net-anarchy` создан, `main` запушен |
| Релиз | `v0.1.0` опубликован, asset `netanarchy-v0.1.0-windows-amd64.zip` |
| Служба Windows | Не реализована (осознанно отложено) |

## Следующие шаги

1. Создать публичный репозиторий `net-anarchy` и запушить `main`.
2. Создать тег `v0.1.0` и GitHub Release.
3. Проверить, что GitHub Actions собирает проект.
4. Проверить приложение с реальным `winws.exe` из Flowseal/zapret:
   - запуск от администратора;
   - тест всех стратегий;
   - сохранение `data/selected.json`;
   - авто-переключение.
5. Расширить каталог стратегий и добавить `--hostlist`/`--ipset` в пример конфига.
6. Опционально: режим службы Windows, горячая перезагрузка конфига, экспорт логов.

## Полезные команды

```powershell
# сборка
& 'C:\Program Files\Go\bin\go.exe' build ./...

# проверка
& 'C:\Program Files\Go\bin\go.exe' vet ./...

# запуск
.\netanarchy.exe

# git (git не в PATH текущей сессии)
& 'C:\Program Files\Git\cmd\git.exe' status
& 'C:\Program Files\Git\cmd\git.exe' add .
& 'C:\Program Files\Git\cmd\git.exe' commit -m "..."
```

## Важно

- Для реального запуска нужен `winws.exe` и права администратора.
- Spotify может блокировать по региону аккаунта; DPI-обход это не исправляет.
- Telegram Web может требовать обновления `hosts`; desktop надёжнее.
- Антивирус может ругаться на WinDivert — это ожидаемо.
