# Архитектура Net Anarchy

## Общая схема

```text
┌──────────────────────────────────────┐
│          Браузер (UI, вкладки)       │
│  Обзор / Сервисы / Тест / Туннель    │
└──────────────────┬───────────────────┘
                   │ JSON API
┌──────────────────▼───────────────────┐
│             internal/api             │
│ статус, профили, тесты, туннель, PAC │
└──────────────────┬───────────────────┘
                   │
┌──────────────────▼───────────────────┐
│            internal/engine           │
│ профили, health-check, автоподбор,   │
│ параллельные процессы, прогресс      │
└───────┬───────────────┬──────────────┘
        │               │
┌───────▼──────┐ ┌──────▼────────┐ ┌──▼──────────┐
│ internal/    │ │ internal/     │ │ internal/   │
│ probe        │ │ winws         │ │ tunnel      │
│ HTTP-проверки│ │ процесс+логи  │ │ SOCKS5/PAC  │
└──────────────┘ └──────┬────────┘ └──┬──────────┘
                        │             │
                  winws.exe+hostlist  upstream proxy
```

## Компоненты

### `internal/config`
JSON-конфиг со схемой `schema_version: 2`.

- `Target` — профиль сервиса: `id`, `name`, `url`, `domains`, `enabled`, `mode` (`dpi`/`tunnel`), `strategy_id`.
- `TunnelConfig` — `enabled`, `listen_addr`, `upstream`.
- `Normalize()` заполняет ID, домены из URL, режимы и миграцию старой схемы.
- `DomainsFromURL()` вытаскивает хост из URL, включая вариант без `www.`.
- `Resolve()` делает пути относительно папки `config.json`.
- `SaveRelative()` сохраняет конфиг без абсолютных путей.

### `internal/strategy`
`Strategy` — ID, имя, описание, аргументы для `winws`, теги. `DefaultCatalog()` — встроенный набор шаблонов.

### `internal/probe`
HTTP-проверки профилей. `NewWithDialer()` позволяет проверять URL через локальный туннель. `AllOK()` требует успеха всех результатов.

### `internal/winws`
`Manager` управляет одним процессом `winws.exe`: запуск, остановка, stdout/stderr, кольцевой буфер логов. В движке создаётся отдельный `Manager` на каждый DPI-профиль.

### `internal/engine`
Центральная логика:

- `New()` создаёт состояние для каждого профиля, отдельный `winws.Manager` и загружает выбранные стратегии из `data/strategies.json`.
- `Start()` запускает туннель (если включён) и все включённые DPI-профили.
- `runCycle()` проверяет каждый профиль отдельно.
- `autoSelectTarget()` перебирает стратегии только для одного профиля и пишет hostlist `data/hostlists/<id>.txt`.
- `RunTestAll()` последовательно тестирует профили и обновляет `TestProgress` (текущий сервис, стратегия, `done/total`).
- `RunTestTarget()` тестирует один профиль.
- `AddTarget()` / `RemoveTarget()` — динамические профили.
- `PAC()` собирает домены tunnel-профилей для PAC.
- `shouldTunnel()` маршрутизирует SOCKS5-соединения в upstream.

Разные DPI-профили работают параллельно: у каждого свой процесс `winws` и свой `--hostlist`.

### `internal/tunnel`
Локальный SOCKS5-сервер:

- принимает CONNECT;
- для доменов tunnel-профилей использует upstream `socks5://` или `http://`;
- остальное пускает напрямую;
- отдаёт PAC, который направляет в прокси только нужные домены.

### `internal/api`
Тонкий HTTP-слой. Тесты запускаются асинхронно. Прогресс отдаётся через `/api/status`. Добавление/удаление профилей сохраняет конфиг. `/proxy.pac` отдаёт PAC.

### `internal/web`
Встроенный `index.html` через `go:embed`. Вкладки: Обзор, Сервисы, Тест, Туннель, Логи. UI опрашивает `/api/status` и `/api/logs`, показывает прогресс теста и результаты по каждому профилю.

### `cmd/netanarchy`
Точка входа:

- определяет `config.json` рядом с exe;
- запускает HTTP-сервер;
- автоматически открывает браузер (`-no-browser` отключает);
- корректно останавливает процессы по сигналу.

## Поток автоподбора для профиля

```text
health-check fail × fail_threshold
        │
        ▼
  autoSelectTarget(profile)
        │
        ├─ strategy 1: winws start --hostlist=profile.txt → delay → probe URL
        │     ├─ OK → select, save, keep running
        │     └─ fail → winws stop
        ├─ strategy 2 ...
        └─ ...
```

## Параллельная работа

```text
Discord  → winws (strategy A, hostlist discord.txt)
YouTube  → winws (strategy B, hostlist youtube.txt)
Cloudflare → winws (strategy C, hostlist cloudflare.txt)
Custom   → SOCKS5 tunnel → upstream proxy
```

## Упаковка и установка

- `scripts/package-release.ps1` — собирает `netanarchy.exe`, скачивает Flowseal/zapret, извлекает `bin/` и `lists/`, копирует документацию и лицензии, создаёт `dist/package` и portable-zip.
- `scripts/build-installer.ps1` — запускает упаковку и компилирует Inno Setup.
- `installer/netanarchy.iss` — установщик: выбор папки, ярлыки, UAC-лаунчер, лицензии.
- `third_party/` — лицензии zapret/WinDivert, notices и версия бандла.
- Релизный workflow собирает zip и setup.exe по тегу `v*`.

## Ограничения

- Нет режима службы Windows.
- `PUT /api/config` применяет часть настроек после перезапуска.
- Несколько `winws` используют WinDivert одновременно; на редких конфигурациях возможны конфликты.
- Проверки — HTTP GET; сервисы, блокирующие такие запросы, могут выглядеть недоступными.
- Туннель требует внешнего upstream-прокси; без него tunnel-профили идут напрямую.
