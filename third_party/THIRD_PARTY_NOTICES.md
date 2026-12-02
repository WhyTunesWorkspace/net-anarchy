# Third-party notices

Net Anarchy itself is licensed under the MIT License (see `LICENSE`).

Official release archives and installers bundle third-party components needed for
DPI bypass. The source repository does not commit these binaries; they are
downloaded from the official upstream release during packaging.

## zapret / winws

- Project: <https://github.com/bol-van/zapret>
- Windows bundle used for packaging: <https://github.com/Flowseal/zapret-discord-youtube>
- License: MIT (see `zapret-LICENSE.txt`)
- Copyright: bol-van, Flowseal and contributors
- Included files: `bin/winws.exe`, WinDivert runtime files, fake/TLS/QUIC binary
  templates, and the `lists/` directory from the Flowseal Windows bundle.

## WinDivert

- Project: <https://github.com/basil00/WinDivert>
- License: dual-licensed under LGPL v3 or GPL v2 (see `windivert-LICENSE.txt`)
- Included files: `bin/WinDivert.dll`, `bin/WinDivert64.sys`

## Notes

- Binaries are redistributed unmodified as obtained from the official upstream
  release selected at packaging time.
- The exact zapret bundle version is recorded in `zapret-VERSION.txt` in this
  directory.
- Antivirus software may flag WinDivert as a risk tool. This is a known
  false-positive class for packet-capture/filtering drivers.
- No warranty is provided. Use at your own risk and only where permitted by law.
