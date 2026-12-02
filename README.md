# Net Anarchy

**Net Anarchy** — локальное Windows-приложение, которое автоматически подбирает, проверяет и переключает стратегии обхода DPI для `winws` (zapret). Вместо ручного перебора десятков `.bat`-файлов вы получаете одну панель в браузере, health-check сервисов и авто-переключение при деградации.

Репозиторий: <https://github.com/WhyTunesWorkspace/net-anarchy>

[![CI](https://github.com/WhyTunesWorkspace/net-anarchy/actions/workflows/ci.yml/badge.svg)](https://github.com/WhyTunesWorkspace/net-anarchy/actions/workflows/ci.yml)

> Проект не является VPN и не меняет ваш IP. Он работает на уровне локального обхода DPI с помощью `winws`/WinDivert. Используйте только там, где это законно, и соблюдайте правила вашего провайдера и законодательство.

## Что умеет

- Запускает `winws.exe` с выбранной стратегией и следит за процессом.
- Проверяет доступность YouTube, Discord, Telegram, Spotify, SoundCloud и Cloudflare.
- Последовательно тестирует встроенный каталог стратегий: запуск → пауза → проверка сервисов → оценка.
- Автоматически выбирает первую стратегию, которая проходит все **критические** проверки.
- Периодически перепроверяет сервисы и после серии ошибок запускает автоподбор заново.
- Показывает статус, результаты проверок, каталог стратегий и логи `winws` в локальном веб-интерфейсе.
- Сохраняет выбранную стратегию в `data/selected.json`.

## Требования

- Windows 10/11 (x64).
- Права администратора для запуска `winws`/WinDivert.
- `winws.exe` и файлы zapret (WinDivert, lua, fake-файлы) в папке `bin/`.
- Для сборки из исходников — Go 1.22+.

## Быстрый старт

Подробная пошаговая инструкция: [docs/INSTALL.md](docs/INSTALL.md).

### 1. Подготовьте `winws`

Net Anarchy **не включает** сторонние бинарники. Скачайте актуальный архив zapret, например:

- [Flowseal/zapret-discord-youtube](https://github.com/Flowseal/zapret-discord-youtube/releases/latest)
- или [bol-van/zapret-win-bundle](https://github.com/bol-van/zapret-win-bundle)

Распакуйте архив и положите содержимое его папки `bin` рядом с `netanarchy.exe`:

```text
netanarchy.exe
bin\
  winws.exe
  WinDivert.dll
  WinDivert64.sys
  lua\
  ...
```

Если структура отличается, укажите путь в `config.json`:

```json
{
  "winws_path": "C:\\zapret\\bin\\winws.exe"
}
```

### 2. Соберите или скачайте Net Anarchy

Скачайте готовый архив из [Releases](../../releases) или соберите сами:

```powershell
go build -trimpath -ldflags "-s -w" -o netanarchy.exe ./cmd/netanarchy
```

### 3. Запустите от администратора

```powershell
.\netanarchy.exe
```

Откройте в браузере:

```text
http://127.0.0.1:16789
```

Нажмите **«Тест всех стратегий»**. Net Anarchy по очереди запустит стратегии, проверит сервисы и оставит рабочую. Дальше можно включить авто-переключение и пользоваться.

> `winws` может требовать администратора. Если процесс не запускается, закройте Net Anarchy и запустите терминал «от имени администратора».

## Как работает автоподбор

1. Для каждой стратегии из каталога вызывается `winws.exe` с её аргументами плюс `winws_extra_args` из конфига.
2. Приложение ждёт `start_delay_seconds`, чтобы стратегия успела примениться.
3. Выполняется HTTP-проверка целей из `targets`.
4. Если все критические цели доступны — стратегия выбирается, процесс остаётся запущенным, ID сохраняется в `data/selected.json`.
5. Если нет — процесс останавливается и берётся следующая стратегия.
6. В фоне раз в `check_interval_seconds` выполняется проверка. После `fail_threshold` неудач подряд запускается автоподбор заново.

Критические цели по умолчанию: **YouTube, Discord, Telegram**. Spotify, SoundCloud и Cloudflare — некритические: они показываются в статусе, но не блокируют выбор стратегии.

## Конфигурация

При первом запуске создаётся `config.json`. Пример есть в [`configs/config.example.json`](configs/config.example.json).

| Поле | Назначение |
|------|------------|
| `listen_addr` | Адрес локальной панели, по умолчанию `127.0.0.1:16789`. |
| `bin_dir` | Папка с `winws.exe` и файлами zapret. |
| `winws_path` | Явный путь к `winws.exe`; пусто = `<bin_dir>/winws.exe`. |
| `winws_extra_args` | Дополнительные аргументы для каждой стратегии, например `--hostlist=...`, `--ipset=...`. |
| `data_dir` | Папка для `selected.json` и будущих данных. |
| `auto_start` | Запускать сохранённую стратегию при старте приложения. |
| `auto_switch` | Включать автоподбор после серии ошибок. |
| `check_interval_seconds` | Интервал фоновой проверки. |
| `fail_threshold` | Сколько неудачных проверок подряд до автоподбора. |
| `strategy_timeout_seconds` | Таймаут HTTP-проверки одной цели. |
| `start_delay_seconds` | Пауза после запуска `winws` перед проверкой. |
| `targets` | Список сервисов для проверки: `name`, `url`, `enabled`, `critical`. |

### Пример `winws_extra_args`

```json
{
  "winws_extra_args": [
    "--hostlist=lists/list-general-user.txt",
    "--ipset=lists/ipset-all.txt"
  ]
}
```

Пути в аргументах лучше указывать относительно рабочей папки, из которой запускается Net Anarchy, либо абсолютными.

## Веб-интерфейс

- **Карточки статуса** — процесс, текущая стратегия, время проверки, серия ошибок, авто-переключение.
- **Проверка сервисов** — таблица целей с HTTP-кодом, задержкой и ошибкой.
- **Стратегии** — каталог с кнопкой запуска.
- **Результаты теста** — оценка, время и причина отказа.
- **Логи winws** — stdout/stderr процесса, последние 600 строк.

API (локально):

```text
GET  /api/status
GET  /api/catalog
POST /api/start       {"id":"multisplit_sni"}
POST /api/stop
POST /api/test
GET  /api/logs
GET  /api/config
PUT  /api/config
POST /api/autoswitch  {"enabled":true}
```

## Ограничения и честные предупреждения

- **Spotify** ограничивает часть функций по региону аккаунта. DPI-обход не исправляет региональные ограничения самого сервиса.
- **Telegram Web** может требовать обновления `hosts`; desktop-версия обычно надёжнее. Для Telegram также существуют отдельные MTProto-прокси.
- **YouTube** может требовать Secure DNS (DoH) в браузере или Windows 11; без этого возможны ошибки «нет интернета».
- `winws`/WinDivert часто вызывают ложные срабатывания антивирусов. Добавьте папку в исключения, если доверяете источнику бинарников.
- Стратегии со временем перестают работать: DPI меняется. Каталог можно расширять в `internal/strategy/catalog.go`.
- Приложение не устанавливает службу Windows и не обходит UAC. Запускайте его от администратора.

## Сборка и релизы

```powershell
go build ./...
go vet ./...
go build -trimpath -ldflags "-s -w -X main.version=v0.1.0" -o dist/netanarchy.exe ./cmd/netanarchy
```

CI собирает проект на каждый push, релизный workflow создаёт GitHub Release по тегу `v*`.

## Структура проекта

```text
cmd/netanarchy/          точка входа
internal/api/          HTTP API
internal/config/       конфиг и значения по умолчанию
internal/engine/       автоподбор, health-check, авто-переключение
internal/probe/        HTTP-проверки сервисов
internal/strategy/     модель и встроенный каталог стратегий
internal/web/          встроенный веб-интерфейс
internal/winws/        управление процессом winws и логи
configs/               пример конфига
docs/                  архитектура, состояние проекта, заметки сессии
scripts/               вспомогательные PowerShell-скрипты
```

## Лицензия

MIT. См. [LICENSE](LICENSE).
