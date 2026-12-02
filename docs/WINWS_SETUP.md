# Net Anarchy: подготовка winws

Net Anarchy не распространяет сторонние бинарники. Нужно положить файлы zapret в `bin/`.

## Вариант 1: Flowseal/zapret-discord-youtube

1. Откройте <https://github.com/Flowseal/zapret-discord-youtube/releases/latest>.
2. Скачайте архив релиза.
3. Распакуйте.
4. Скопируйте содержимое папки `bin` в `C:\Users\whytu\zapret-auto\bin`.
5. Убедитесь, что существует `bin\winws.exe`.

Ожидаемая структура:

```text
bin\
  winws.exe
  WinDivert.dll
  WinDivert64.sys
  lua\
  ...
```

## Вариант 2: bol-van/zapret-win-bundle

1. Откройте <https://github.com/bol-van/zapret-win-bundle>.
2. Скачайте `zapret-winws` из релизов.
3. Скопируйте `winws.exe`, `WinDivert.dll`, `WinDivert64.sys`, `lua\` и fake-файлы в `bin\`.

## Если путь другой

Укажите его в `config.json`:

```json
{
  "winws_path": "C:\\zapret\\bin\\winws.exe"
}
```

## Проверка

```powershell
Test-Path .\bin\winws.exe
```

Если `False` — файл не на месте. Без него Net Anarchy запустится, но стратегии не будут стартовать.
