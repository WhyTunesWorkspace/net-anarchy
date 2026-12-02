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
- Официальный установщик и portable-архив **уже включают** `winws.exe`, WinDivert, `cygwin1.dll`, fake-файлы и списки `lists/`.
- Для сборки из исходников — Go 1.22+ и доступ к GitHub (скрипт упаковки скачивает zapret).

## Установка

Подробная пошаговая инструкция: [docs/INSTALL.md](docs/INSTALL.md).

### Вариант 1: установщик (рекомендуется)

1. Откройте [Releases](https://github.com/WhyTunesWorkspace/net-anarchy/releases/latest).
2. Скачайте `netanarchy-vX.Y.Z-setup.exe`.
3. Запустите установщик и выберите папку установки.
4. Установщик кладёт рядом приложение, `winws`, WinDivert, списки, конфиг и документацию.
5. Запустите **Net Anarchy** из меню «Пуск» или с рабочего стола.

Установщик создаёт ярлык на `netanarchy-admin.cmd` — он сам запрашивает UAC и запускает приложение с нужными правами.

### Вариант 2: portable-архив

1. Скачайте `netanarchy-vX.Y.Z-windows-amd64.zip`.
2. Распакуйте в папку без кириллицы и пробелов, например `C:\NetAnarchy`.
3. Запустите `netanarchy-admin.cmd` (запросит права администратора).

Структура архива:

```text
netanarchy.exe
netanarchy-admin.cmd
config.json
bin\
  winws.exe
  WinDivert.dll
  WinDivert64.sys
  cygwin1.dll
  ...
lists\
docs\
third_party\
```

### Вариант 3: сборка из исходников

```powershell
git clone https://github.com/WhyTunesWorkspace/net-anarchy.git
cd net-anarchy
.\scripts\package-release.ps1 -Version dev
.\dist\package\netanarchy-admin.cmd
```

`package-release.ps1` скачивает актуальный zapret-бандл Flowseal, собирает `netanarchy.exe` и складывает всё в `dist\package`. Для сборки установщика:

```powershell
.\scripts\build-installer.ps1 -Version v0.1.2
```

Нужен [Inno Setup 6](https://jrsoftware.org/isdl.php).

### После запуска

Откройте в браузере:

```text
http://127.0.0.1:16789
```

Нажмите **«Тест всех стратегий»**. Net Anarchy по очереди запустит стратегии, проверит сервисы и оставит рабочую. Дальше можно включить авто-переключение и пользоваться.

> `winws` требует администратора. Если процесс не запускается, используйте `netanarchy-admin.cmd` или запустите терминал «от имени администратора».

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
    "--hostlist=lists/list-general.txt",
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
- Установщик не подписан цифровой подписью, поэтому Windows SmartScreen может показать предупреждение.
- Стратегии со временем перестают работать: DPI меняется. Каталог можно расширять в `internal/strategy/catalog.go`.
- Приложение не устанавливается как служба Windows. UAC запрашивается через `netanarchy-admin.cmd` или ярлык установщика.

## Сборка и релизы

```powershell
go build ./...
go vet ./...
go test ./...

# portable-архив с winws, WinDivert, списками и документацией
.\scripts\package-release.ps1 -Version v0.1.2

# установщик (нужен Inno Setup 6)
.\scripts\build-installer.ps1 -Version v0.1.2
```

CI собирает проект на каждый push. Релизный workflow по тегу `v*`:

1. скачивает актуальный zapret-бандл Flowseal;
2. собирает `netanarchy.exe`;
3. пакует portable-zip;
4. собирает установщик Inno Setup;
5. публикует оба файла в GitHub Release.

## Структура проекта

```text
cmd/netanarchy/        точка входа
internal/api/          HTTP API
internal/config/       конфиг и значения по умолчанию
internal/engine/       автоподбор, health-check, авто-переключение
internal/probe/        HTTP-проверки сервисов
internal/strategy/     модель и встроенный каталог стратегий
internal/web/          встроенный веб-интерфейс
internal/winws/        управление процессом winws и логи
installer/             Inno Setup-скрипт установщика
configs/               примеры конфига
docs/                  архитектура, установка, состояние проекта, заметки сессии
scripts/               сборка, упаковка, установщик
third_party/           лицензии zapret и WinDivert, third-party notices
```

## Сторонние компоненты

Официальные релизы включают:

- `winws.exe` и файлы zapret из [Flowseal/zapret-discord-youtube](https://github.com/Flowseal/zapret-discord-youtube) (MIT);
- WinDivert (`WinDivert.dll`, `WinDivert64.sys`) — dual license LGPLv3/GPLv2;
- списки `lists/` из того же бандла.

Точная версия zapret записывается в `third_party/zapret-VERSION.txt`. Лицензии лежат в `third_party/`. Исходный репозиторий не хранит бинарники — они добавляются на этапе упаковки.

## Лицензия

MIT. См. [LICENSE](LICENSE).
