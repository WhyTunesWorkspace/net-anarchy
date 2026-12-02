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
  - `internal/config` — JSON-конфиг схемы 2, профили сервисов, домены, миграция v1, туннель, пути относительно config.json.
  - `internal/strategy` — модель стратегии и встроенный каталог из 8 шаблонов.
  - `internal/probe` — HTTP-проверки, в том числе через dialer туннеля.
  - `internal/winws` — запуск/остановка `winws.exe`, кольцевой буфер логов, Windows-специфичные атрибуты процесса.
  - `internal/engine` — параллельные профили, отдельный `winws` на сервис, автоподбор, health-check, прогресс теста.
  - `internal/tunnel` — локальный SOCKS5, upstream SOCKS5/HTTP CONNECT, PAC.
  - `internal/api` — JSON API, профили, тесты, туннель, PAC.
  - `internal/web` — встроенный `index.html` с вкладками.
  - `cmd/netanarchy` — точка входа, автооткрытие браузера, config.json рядом с exe.
- Добавлены `README.md`, `LICENSE`, `configs/config.example.json`, `configs/config.installer.json`, `docs/*`.
- Добавлены упаковка и установщик: `scripts/package-release.ps1`, `scripts/build-installer.ps1`, `installer/netanarchy.iss`, `third_party/*`.
- `go build ./...`, `go test ./...`, `go vet ./...` проходят (2026-12-02).
- Репозиторий опубликован, CI зелёный.

## Принятые решения

- **Не писать свой DPI-движок.** Используем проверенный `winws`/zapret, а Net Anarchy — оркестратор.
- **Go + встроенный Web UI.** Один бинарник, без внешних зависимостей и CDN.
- **Бинарники не хранятся в git, но входят в релизы.** `package-release.ps1` скачивает официальный Flowseal-бандл и кладёт `bin/` + `lists/` в portable-zip и установщик.
- **Имя проекта:** Net Anarchy. Репозиторий: `WhyTunesWorkspace/net-anarchy`, локальная папка — `zapret-auto`.
- **Модуль:** `github.com/WhyTunesWorkspace/net-anarchy`.

## Текущий статус

| Область | Статус |
|---------|--------|
| Сборка Go | OK (`go build ./...`, `go test ./...`, `go vet ./...`) |
| Веб-интерфейс | Вкладки Обзор/Сервисы/Тест/Туннель/Логи, прогресс теста |
| Управление winws | Отдельный процесс на каждый DPI-профиль, проверено на ошибке elevation |
| Автоподбор | По профилям, с прогрессом, таймаутом теста и отменой через «Остановить всё» |
| Диагностика winws | Статус `winws_exists`, авто-fallback рядом с exe, красный блок с путями |
| Туннель | SOCKS5 + upstream SOCKS5/HTTP + PAC, проверен через curl |
| Упаковка с winws | Готово: `package-release.ps1` скачивает Flowseal 1.10.4, кладёт `bin/` и `lists/` |
| Установщик | Готово: Inno Setup, выбор папки, ярлыки, UAC-лаунчер |
| GitHub | Репозиторий `WhyTunesWorkspace/net-anarchy` создан, `main` запушен |
| Релиз | Актуальный: `v0.2.1` (portable zip + setup.exe) |
| Служба Windows | Не реализована (осознанно отложено) |

## Следующие шаги

1. Проверить `v0.2.1` с реальным `winws.exe` под администратором:
   - параллельный запуск Discord/YouTube/Cloudflare;
   - подбор стратегии для каждого профиля;
   - авто-переключение;
   - сохранение `data/strategies.json`.
2. Проверить туннель с реальным upstream-прокси.
3. Опционально: режим службы Windows, горячая перезагрузка конфига, экспорт логов.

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
