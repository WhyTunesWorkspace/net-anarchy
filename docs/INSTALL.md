# Установка Net Anarchy

## 1. Скачайте Net Anarchy

Вариант А — готовый архив:

1. Откройте раздел **Releases** репозитория.
2. Скачайте `netanarchy-vX.Y.Z-windows-amd64.zip`.
3. Распакуйте в папку без кириллицы и пробелов, например `C:\NetAnarchy`.

Вариант Б — сборка из исходников:

```powershell
git clone <repo-url> netanarchy
cd netanarchy
go build -trimpath -ldflags "-s -w" -o netanarchy.exe ./cmd/netanarchy
```

Требуется Go 1.22+.

## 2. Добавьте winws

Net Anarchy не включает сторонние бинарники. Нужен `winws.exe` из zapret.

1. Скачайте архив [Flowseal/zapret-discord-youtube](https://github.com/Flowseal/zapret-discord-youtube/releases/latest) или [bol-van/zapret-win-bundle](https://github.com/bol-van/zapret-win-bundle).
2. Распакуйте.
3. Скопируйте содержимое папки `bin` в `C:\NetAnarchy\bin`.

Проверка:

```powershell
Test-Path C:\NetAnarchy\bin\winws.exe
```

Должно быть `True`. Подробнее — в [WINWS_SETUP.md](WINWS_SETUP.md).

## 3. Запустите от администратора

`winws` использует WinDivert и обычно требует прав администратора.

1. Нажмите `Win`, введите `PowerShell`.
2. ПКМ → **Запуск от имени администратора**.
3. Перейдите в папку:

```powershell
cd C:\NetAnarchy
```

4. Запустите:

```powershell
.\netanarchy.exe
```

Или используйте скрипт:

```powershell
.\scripts\run.ps1
```

## 4. Откройте панель

В браузере:

```text
http://127.0.0.1:16789
```

Если порт занят, запустите с другим портом:

```powershell
.\netanarchy.exe -listen 127.0.0.1:16790
```

## 5. Первый запуск

1. Убедитесь, что в карточке «Процесс winws» отображается статус.
2. Нажмите **«Тест всех стратегий»**.
3. Дождитесь окончания теста (может занять несколько минут).
4. Стратегия, прошедшая критические проверки, будет выбрана и сохранена.
5. Включите **авто-переключение**, если хотите автоматическое восстановление.

## 6. Автозапуск (необязательно)

Net Anarchy пока не устанавливается как служба Windows. Простой вариант — ярлык в папке автозагрузки:

1. `Win+R` → `shell:startup`.
2. Создайте ярлык на `C:\NetAnarchy\netanarchy.exe`.
3. В свойствах ярлыка включите запуск от администратора (если требуется).

## Диагностика

### `winws executable not found`

Проверьте `bin\winws.exe` или укажите полный путь в `config.json`:

```json
{
  "winws_path": "C:\\zapret\\bin\\winws.exe"
}
```

### `Access is denied` / процесс сразу завершается

Запустите терминал от администратора. Проверьте, что WinDivert не заблокирован антивирусом.

### Антивирус удаляет WinDivert

Добавьте папку `C:\NetAnarchy` в исключения. WinDivert — легитимный инструмент перехвата трафика, но антивирусы часто помечают его как RiskTool.

### Порт 16789 занят

```powershell
.\netanarchy.exe -listen 127.0.0.1:16790
```

### Ни одна стратегия не проходит

- Проверьте, что `winws.exe` запускается вручную с теми же аргументами.
- Добавьте `--hostlist`/`--ipset` в `winws_extra_args`.
- Убедитесь, что цели доступны без обхода (иногда проблема не в DPI, а в самом сервисе).
- Для YouTube включите Secure DNS (DoH) в браузере или Windows 11.
- Для Telegram Web может понадобиться обновление `hosts`; desktop-версия надёжнее.
- Spotify может ограничивать регион аккаунта — это не DPI-блокировка.

### Где логи

В веб-панели, блок «Логи winws». Также процесс пишет в stdout/stderr, если запускать из терминала.
