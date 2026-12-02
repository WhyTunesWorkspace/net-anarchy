# Установка Net Anarchy

## Вариант 1: установщик (рекомендуется)

1. Откройте [Releases](https://github.com/WhyTunesWorkspace/net-anarchy/releases/latest).
2. Скачайте `netanarchy-vX.Y.Z-setup.exe`.
3. Запустите установщик.
4. Выберите папку установки (по умолчанию `C:\Program Files\Net Anarchy`).
5. При желании отметьте «Создать ярлык на рабочем столе».
6. Завершите установку и запустите **Net Anarchy**.

Установщик уже содержит:

- `netanarchy.exe`;
- `winws.exe`, `WinDivert.dll`, `WinDivert64.sys`, `cygwin1.dll` и fake/TLS/QUIC-файлы;
- списки `lists/`;
- `config.json` с рабочими путями;
- документацию и лицензии.

> Установщик не подписан цифровой подписью. SmartScreen может показать предупреждение — проверяйте, что скачали файл из официального Releases.

Ярлык запускает `netanarchy-admin.cmd`, который запрашивает UAC и стартует приложение с правами администратора.

## Вариант 2: portable-архив

1. Скачайте `netanarchy-vX.Y.Z-windows-amd64.zip`.
2. Распакуйте в папку без кириллицы и пробелов, например `C:\NetAnarchy`.
3. Запустите `netanarchy-admin.cmd` — он запросит права администратора.

Структура:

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

## Вариант 3: сборка из исходников

Требуется Go 1.22+ и доступ к GitHub.

```powershell
git clone https://github.com/WhyTunesWorkspace/net-anarchy.git
cd net-anarchy

# Скачать zapret, собрать приложение и упаковать всё в dist\package
.\scripts\package-release.ps1 -Version dev

# Запустить
.\dist\package\netanarchy-admin.cmd
```

Если нужен только бинарник без бандла:

```powershell
go build -trimpath -ldflags "-s -w" -o netanarchy.exe ./cmd/netanarchy
```

В этом случае `winws` и зависимости нужно добавить вручную — см. [WINWS_SETUP.md](WINWS_SETUP.md).

### Сборка установщика

1. Установите [Inno Setup 6](https://jrsoftware.org/isdl.php).
2. Выполните:

```powershell
.\scripts\build-installer.ps1 -Version v0.2.1
```

Готовый файл появится в `dist\netanarchy-v0.2.1-setup.exe`.

## Запуск и панель

`netanarchy.exe` сам открывает браузер:

```text
http://127.0.0.1:16789
```

Если браузер не открылся — перейдите по адресу вручную. Отключить автооткрытие:

```powershell
.\netanarchy.exe -no-browser
```

Если порт занят:

```powershell
.\netanarchy.exe -listen 127.0.0.1:16790
```

## Первый запуск

1. Откройте вкладку **Сервисы** — там уже есть Discord, YouTube и Cloudflare.
2. Перейдите во вкладку **Тест** и нажмите **«Тест всех сервисов»**.
3. Смотрите прогресс: текущий сервис, стратегия и `done/total`.
4. Для каждого сервиса будет выбрана и сохранена своя стратегия в `data\strategies.json`.
5. Включите **авто-переключение** на вкладке **Обзор**.

## Свои сервисы

Вкладка **Сервисы** → **Добавить сервис**:

- URL можно указывать с путём (`https://example.com/page`) — для проверки путь сохранится.
- Домены можно не заполнять: хост берётся из URL.
- Поддомены подхватываются автоматически: `example.com` покрывает `www.example.com` и другие поддомены.
- Режим `DPI` — отдельный процесс `winws` с hostlist профиля.
- Режим `Туннель` — домены уходят в локальный SOCKS5 через upstream-прокси.

## Туннель

Вкладка **Туннель**:

1. Укажите upstream: `socks5://user:pass@host:1080` или `http://host:8080`.
2. Включите туннель.
3. В браузере или системе пропишите PAC URL: `http://127.0.0.1:16789/proxy.pac`.
4. Для приложений без PAC используйте локальный SOCKS5 `127.0.0.1:1080`.

## Автозапуск (необязательно)

Net Anarchy пока не устанавливается как служба Windows. Простой вариант — ярлык в папке автозагрузки:

1. `Win+R` → `shell:startup`.
2. Создайте ярлык на `netanarchy-admin.cmd` в папке установки.
3. При входе в Windows появится запрос UAC.

## Диагностика

### `winws executable not found`

В панели появится красный блок «winws не найден» с путями `winws`, `exe` и `config`. Проверьте, что рядом с `netanarchy.exe` есть папка `bin\winws.exe`. Не копируйте только exe — нужен весь архив или установщик.

Если приложение собрано без бандла, укажите полный путь в `config.json`:

```json
{
  "winws_path": "C:\\zapret\\bin\\winws.exe"
}
```

### Тест идёт долго или «застревает»

Каждая стратегия проверяется с таймаутом `test_timeout_seconds` (по умолчанию 8 секунд). Полный перебор нескольких сервисов может занимать минуты. Прогресс показывает текущий сервис, стратегию и `done/total`. Кнопка **«Остановить всё»** отменяет текущий тест и останавливает процессы.

Если `winws` не найден, тест завершается быстро с ошибками — смотрите красный блок в панели.

### `Access is denied` / процесс сразу завершается

Запустите `netanarchy-admin.cmd` или терминал от администратора. Проверьте, что WinDivert не заблокирован антивирусом.

### Антивирус удаляет WinDivert

Добавьте папку установки в исключения. WinDivert — легитимный инструмент перехвата трафика, но антивирусы часто помечают его как RiskTool.

### Порт 16789 занят

```powershell
.\netanarchy.exe -listen 127.0.0.1:16790
```

### Ни одна стратегия не проходит

- Проверьте, что `winws.exe` запускается вручную с теми же аргументами.
- Добавьте `--hostlist`/`--ipset` в `winws_extra_args` (в установщике уже прописаны `lists/list-general.txt` и `lists/ipset-all.txt`).
- Убедитесь, что цели доступны без обхода (иногда проблема не в DPI, а в самом сервисе).
- Для YouTube включите Secure DNS (DoH) в браузере или Windows 11.
- Для Telegram Web может понадобиться обновление `hosts`; desktop-версия надёжнее.
- Spotify может ограничивать регион аккаунта — это не DPI-блокировка.

### Где логи

В веб-панели, блок «Логи winws». Также процесс пишет в stdout/stderr, если запускать из терминала.

## Лицензии

Официальные сборки включают сторонние компоненты. Их лицензии и версия zapret лежат в `third_party/`.
