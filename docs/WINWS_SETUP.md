# Подготовка winws

Официальные установщик и portable-архив Net Anarchy **уже содержат** `winws.exe` и зависимости. Этот документ нужен, если вы:

- собираете приложение из исходников без `package-release.ps1`;
- хотите обновить zapret вручную;
- используете свой набор стратегий/файлов.

> Net Anarchy сам генерирует отдельный hostlist для каждого сервиса в `data/hostlists/<id>.txt` и передаёт его в `winws` как `--hostlist=...`. Не добавляйте глобальный `--hostlist` в `winws_extra_args`, если не хотите применять его ко всем профилям.

## Ручная установка

1. Откройте <https://github.com/Flowseal/zapret-discord-youtube/releases/latest>.
2. Скачайте zip-архив релиза.
3. Распакуйте.
4. Скопируйте содержимое папки `bin` в `<папка Net Anarchy>\bin`.
5. Скопируйте папку `lists` в `<папка Net Anarchy>\lists` (если используете `--hostlist`/`--ipset`).

Ожидаемая структура:

```text
bin\
  winws.exe
  WinDivert.dll
  WinDivert64.sys
  cygwin1.dll
  *.bin
lists\
  list-general.txt
  ipset-all.txt
  ...
```

## Автоматическая упаковка

Скрипт сам скачивает актуальный Flowseal-бандл, собирает приложение и складывает всё в `dist\package`:

```powershell
.\scripts\package-release.ps1 -Version dev
```

Можно закрепить версию zapret:

```powershell
.\scripts\package-release.ps1 -Version dev -ZapretVersion 1.10.4
```

## Если путь другой

Укажите его в `config.json`:

```json
{
  "winws_path": "C:\\zapret\\bin\\winws.exe"
}
```

Относительные пути в `config.json` считаются от папки, где лежит `config.json`.

## Проверка

```powershell
Test-Path .\bin\winws.exe
```

Если `False` — файл не на месте. Без него приложение запустится, но стратегии не будут стартовать.
