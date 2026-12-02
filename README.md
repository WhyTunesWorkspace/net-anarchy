# Net Anarchy

**Net Anarchy** — локальное Windows-приложение, которое автоматически подбирает и параллельно запускает разные стратегии обхода DPI для разных сервисов. Вместо ручного перебора `.bat`-файлов — одна панель в браузере, health-check, автопереключение и локальный SOCKS5-туннель для сервисов, которые нельзя стабилизировать DPI.

Репозиторий: <https://github.com/WhyTunesWorkspace/net-anarchy>

[![CI](https://github.com/WhyTunesWorkspace/net-anarchy/actions/workflows/ci.yml/badge.svg)](https://github.com/WhyTunesWorkspace/net-anarchy/actions/workflows/ci.yml)

> Проект не является VPN и не меняет ваш IP. Он работает на уровне локального обхода DPI через `winws`/WinDivert и локального прокси. Используйте только там, где это законно, и соблюдайте правила провайдера и законодательство.

## Что умеет

- **Разные стратегии для разных сервисов одновременно.** Discord, YouTube и Cloudflare могут работать на разных стратегиях параллельно.
- **Автоподбор под каждый сервис.** Для каждого профиля перебираются стратегии и проверяется именно его URL.
- **Параллельный запуск.** Для каждого DPI-профиля создаётся отдельный процесс `winws` с собственным hostlist.
- **Авто-переключение.** После серии ошибок профиль заново подбирает стратегию.
- **Свои сервисы.** Добавление по URL или домену; поддомены подхватываются автоматически.
- **Локальный SOCKS5-туннель.** Для сервисов в режиме «Туннель» можно указать upstream SOCKS5/HTTP-прокси и использовать PAC-файл.
- **Веб-интерфейс по вкладкам:** Обзор, Сервисы, Тест, Туннель, Логи.
- **Автооткрытие панели.** При запуске `netanarchy.exe` браузер открывается сам.
- **Понятный прогресс теста.** Видно текущий сервис, стратегию, счётчик и результаты по мере выполнения.

## Требования

- Windows 10/11 (x64).
- Права администратора для `winws`/WinDivert.
- Официальный установщик и portable-архив уже включают `winws`, WinDivert, `cygwin1.dll`, fake-файлы и `lists/`.
- Для сборки из исходников — Go 1.22+ и доступ к GitHub.

## Установка

Подробная инструкция: [docs/INSTALL.md](docs/INSTALL.md).

### Установщик (рекомендуется)

1. Откройте [Releases](https://github.com/WhyTunesWorkspace/net-anarchy/releases/latest).
2. Скачайте `netanarchy-vX.Y.Z-setup.exe`.
3. Выберите папку установки.
4. Запустите **Net Anarchy** из меню «Пуск» или с рабочего стола.

Установщик кладёт приложение, `winws`, WinDivert, списки, конфиг и документацию. Ярлык запускает `netanarchy-admin.cmd`, который запрашивает UAC.

### Portable

1. Скачайте `netanarchy-vX.Y.Z-windows-amd64.zip`.
2. Распакуйте, например в `C:\NetAnarchy`.
3. Запустите `netanarchy-admin.cmd`.

### Из исходников

```powershell
git clone https://github.com/WhyTunesWorkspace/net-anarchy.git
cd net-anarchy
.\scripts\package-release.ps1 -Version dev
.\dist\package\netanarchy-admin.cmd
```

Установщик:

```powershell
.\scripts\build-installer.ps1 -Version v0.2.5
```

Нужен [Inno Setup 6](https://jrsoftware.org/isdl.php).

## Первый запуск

`netanarchy.exe` сам открывает `http://127.0.0.1:16789`. Если браузер не открылся — перейдите вручную.

1. Вкладка **Сервисы** — проверьте профили Discord, YouTube, Cloudflare.
2. Вкладка **Тест** — нажмите **«Тест всех сервисов»**.
3. Смотрите прогресс: текущий сервис, стратегия, `done/total`.
4. После теста у каждого сервиса будет своя выбранная стратегия.
5. Вкладка **Обзор** — статус процессов и авто-переключение.

Тест может занимать минуты: каждая стратегия проверяется с таймаутом `test_timeout_ms` (по умолчанию 3500 мс), а сервисы тестируются параллельно. Кнопка **«Остановить всё»** отменяет текущий тест.

Чтобы отключить автооткрытие браузера:

```powershell
.\netanarchy.exe -no-browser
```

## Обновление

Перед установкой новой версии закройте приложение. Установщик сам останавливает `netanarchy.exe`, `winws.exe` и драйвер WinDivert. Если Windows не даёт заменить `WinDivert64.sys`, нажмите в панели **«Остановить всё + драйвер»** или запустите от администратора:

```powershell
.\kill-all.cmd
```

## Как это работает

Для каждого DPI-профиля:

1. Из списка доменов генерируется отдельный hostlist: `data/hostlists/<id>.txt`.
2. Запускается отдельный `winws.exe` с многосекционными аргументами стратегии, где `{HOSTLIST}` заменяется на файл профиля, а `{BIN}` — на папку с `winws.exe` и fake-файлами.
3. Проверяется URL профиля (при включённом `dns_over_https` — через DoH).
4. При автоподборе стратегии перебираются параллельно по сервисам, а выбранная сохраняется в `data/strategies.json`.
5. Разные профили работают одновременно, каждый со своим процессом и hostlist.

В каталоге есть общие стратегии (`general`, `general_alt`, `general_simple`, `general_fake`, `general_split`) и специализированные: `discord_voice` только для Discord и `youtube_quic` только для YouTube. В карточке сервиса можно вручную выбрать конкретную стратегию из списка.

По умолчанию:

| Сервис | Домены | Проверка |
|--------|--------|----------|
| Discord | `discord.com`, `discord.gg`, `discordapp.com`, ... | `https://discord.com/api/v10/gateway` |
| YouTube | `youtube.com`, `youtu.be`, `googlevideo.com`, ... | `https://www.youtube.com/generate_204` |
| Cloudflare | `cloudflare.com`, `cloudflare-dns.com`, ... | `https://www.cloudflare.com/cdn-cgi/trace` |

Telegram, Spotify и SoundCloud убраны из стандартных профилей: они либо требуют отдельного прокси/аккаунта, либо не лечатся DPI. Их можно добавить вручную.

## Свои сервисы

Вкладка **Сервисы** → **Добавить сервис**:

- **Название** — произвольное.
- **URL для проверки** — например `https://www.reddit.com/`.
- **Домены** — можно не заполнять: хост берётся из URL.
- **Режим** — `DPI` или `Туннель`.

Поддомены подхватываются автоматически: для `example.com` в hostlist попадает `example.com`, что покрывает `www.example.com` и другие поддомены. Если в URL есть путь (`https://example.com/page`), для проверки используется полный URL, а для hostlist — только домен.

## Туннель

Вкладка **Туннель**:

- локальный SOCKS5-сервер (по умолчанию `127.0.0.1:1080`);
- upstream `socks5://user:pass@host:1080` или `http://user:pass@host:8080`;
- PAC-файл `http://127.0.0.1:16789/proxy.pac` направляет в туннель только домены профилей с режимом «Туннель»;
- остальной трафик идёт напрямую.

Для приложений без PAC используйте локальный SOCKS5 `127.0.0.1:1080`.

## Конфигурация

При первом запуске создаётся `config.json` рядом с `netanarchy.exe`. Пример: [`configs/config.example.json`](configs/config.example.json).

Основные поля:

| Поле | Назначение |
|------|------------|
| `schema_version` | Версия схемы конфига (сейчас `3`). |
| `listen_addr` | Адрес панели. |
| `bin_dir` | Папка с `winws.exe` и зависимостями. |
| `winws_path` | Явный путь к `winws.exe`. |
| `winws_extra_args` | Дополнительные флаги для всех стратегий. |
| `data_dir` | `strategies.json`, hostlist и runtime-данные. |
| `auto_start` | Запускать сохранённые стратегии при старте. |
| `auto_switch` | Автоподбор после серии ошибок. |
| `check_interval_seconds` | Интервал health-check. |
| `fail_threshold` | Ошибок подряд до автоподбора. |
| `strategy_timeout_seconds` | Таймаут проверки URL. |
| `test_timeout_ms` | Таймаут одной проверки при автоподборе. |
| `test_start_delay_ms` | Пауза после запуска `winws` во время теста (по умолчанию 700 мс). |
| `dns_over_https` | Резолвить имена для проверок через DoH. |
| `doh_endpoint` | DoH-endpoint (по умолчанию Cloudflare). |
| `start_delay_seconds` | Пауза после запуска `winws`. |
| `targets` | Профили сервисов: `id`, `name`, `url`, `domains`, `enabled`, `mode`, `strategy_id`. |
| `tunnel` | `enabled`, `listen_addr`, `upstream`. |

Пример профиля:

```json
{
  "id": "reddit",
  "name": "Reddit",
  "url": "https://www.reddit.com/",
  "domains": ["reddit.com", "redd.it"],
  "enabled": true,
  "mode": "dpi"
}
```

## API

```text
GET  /api/status
GET  /api/catalog
GET  /api/targets
POST /api/targets              {"name":"...","url":"...","domains":["..."],"mode":"dpi"}
DELETE /api/targets/<id>
POST /api/start                {"target_id":"...","strategy_id":"..."}
POST /api/stop                 {"target_id":"..."}  // пусто = остановить всё
POST /api/test                 {"target_id":"..."}  // пусто = тест всех
GET  /api/logs?target_id=...
GET  /api/config
PUT  /api/config
POST /api/autoswitch           {"enabled":true}
GET  /api/tunnel
POST /api/tunnel               {"enabled":true,"listen_addr":"...","upstream":"..."}
GET  /proxy.pac
```

## Ограничения

- **Spotify** ограничивает часть функций по региону аккаунта; DPI-обход это не исправляет.
- **Telegram Web** может требовать обновления `hosts`; desktop-версия надёжнее.
- **YouTube** может требовать Secure DNS (DoH).
- `winws`/WinDivert часто вызывают ложные срабатывания антивирусов.
- Установщик не подписан; SmartScreen может предупредить.
- Несколько процессов `winws` используют WinDivert одновременно; на некоторых конфигурациях это может конфликтовать. Если так — отключите лишние профили.
- Приложение не ставится как служба Windows; UAC запрашивается через `netanarchy-admin.cmd`.

## Сборка и релизы

```powershell
go build ./...
go vet ./...
go test ./...

.\scripts\package-release.ps1 -Version v0.2.5
.\scripts\build-installer.ps1 -Version v0.2.5
```

Релизный workflow по тегу `v*` скачивает актуальный zapret-бандл Flowseal, собирает portable-zip и установщик, публикует оба файла.

## Структура проекта

```text
cmd/netanarchy/        точка входа, автооткрытие браузера
internal/api/          HTTP API
internal/config/       конфиг, профили, миграция схемы
internal/engine/       параллельные профили, автоподбор, health-check
internal/probe/        HTTP-проверки
internal/strategy/     каталог стратегий
internal/tunnel/       SOCKS5-сервер, upstream, PAC
internal/web/          встроенный веб-интерфейс
internal/winws/        управление процессами winws и логи
installer/             Inno Setup
configs/               примеры конфига
docs/                  установка, архитектура, состояние, заметки
scripts/               сборка, упаковка, установщик
third_party/           лицензии zapret и WinDivert
```

## Сторонние компоненты

Официальные релизы включают `winws.exe` и файлы zapret из [Flowseal/zapret-discord-youtube](https://github.com/Flowseal/zapret-discord-youtube) (MIT), WinDivert (LGPLv3/GPLv2) и списки `lists/`. Версия zapret записывается в `third_party/zapret-VERSION.txt`. Лицензии — в `third_party/`.

## Лицензия

MIT. См. [LICENSE](LICENSE).
