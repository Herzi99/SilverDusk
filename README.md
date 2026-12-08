# Silver Dusk

[![Download für Windows](https://img.shields.io/badge/Download-Windows-2ea44f?style=for-the-badge&logo=windows)](SilverDusk-Windows.zip?raw=1)
[![Download für Linux](https://img.shields.io/badge/Download-Linux-2ea44f?style=for-the-badge&logo=linux&logoColor=white)](SilverDusk-Linux.tar.gz?raw=1)
[![Download Baukasten (Browser)](https://img.shields.io/badge/Download-Browser%20%28HTML%29-2ea44f?style=for-the-badge)](SilverDusk_Baukasten.html?raw=1)

*Ein Klick auf einen der grünen Knöpfe lädt die Datei direkt herunter. / One click on a green button downloads the file directly.*

Mod builder and editor for **Golden Sun: Dark Dawn** (Nintendo DS, Europe and
USA/Australia), based on [DawnLab](NOTICE.md).

*Deutsch weiter unten.*

## Download
| | |
|---|---|
| **Windows** | [SilverDusk-Windows.zip](SilverDusk-Windows.zip?raw=1) – unzip, start `SilverDusk.exe` |
| **Linux** | [SilverDusk-Linux.tar.gz](SilverDusk-Linux.tar.gz?raw=1) – unpack, start `silverdusk` |
| **Browser** | [SilverDusk_Baukasten.html](SilverDusk_Baukasten.html?raw=1) – the builder alone, one file |

Nothing else to install: no Go, no Python. All three need a personal access
code (preview version). /
Sonst muss nichts installiert werden, kein Go, kein Python. Alle drei brauchen
einen persönlichen Zugangscode (Vorschau-Version).

## What it does
- **Town builder**: own towns (ground, heights, paths, buildings, people),
  world map places and bridges, missions with talks, battles, riddles and
  rewards, new people and buildings in Dark Dawn's own places, own characters,
  a register of every enemy and person.
- **Editors** (from DawnLab): enemies, formations, items and moves, texts,
  maps, models, music, camera, difficulty.
- **Patches**: the result is shared as an `.xdelta` patch; players apply it to
  their own ROM. No game data is part of this repository or of the patches'
  own data.

## Use
- `SilverDusk.exe` (Windows) or `silverdusk` / the AppImage (Linux): opens the
  builder in your browser; pick your ROM there. The editors are behind
  "🛠 Editors".
- `SilverDusk_Baukasten.html`: the builder alone, a single file for any
  browser.

Output in `build/`: `silverdusk`, `SilverDusk.exe`, `SilverDusk_Baukasten.html`
(and the AppImage when `appimagetool` is installed).

## Folders
- `src/` – the program (Go): game data, building, editors, the app's server
- `builder/` – the builder page (`template.html`, `i18n_bk.js`, `build.py`);
  `src/web/baukasten.html` and `docs/baukasten/` are generated from it
- `docs/` – documentation and the locked builder page
- `tools/` – helpers (emulator tests, small ARM code)
- `AppDir/` – files for the Linux AppImage

More: [docs/BAUKASTEN.md](docs/BAUKASTEN.md) (builder and project format),
[docs/RESEARCH.md](docs/RESEARCH.md) (what we found out about the game).

---

## Deutsch
Silver Dusk ist ein Baukasten und Editor für **Golden Sun: Dark Dawn**
(Europa und USA/Australien), aufgebaut auf [DawnLab](NOTICE.md).

- **Baukasten**: eigene Städte, Weltkarten-Orte und Brücken, Missionen,
  Orte aus Dark Dawn erweitern, eigene Figuren, Register aller Gegner und
  Bewohner.
- **Editoren** (aus DawnLab): Gegner, Formationen, Gegenstände, Texte, Karten,
  Modelle, Musik und mehr.
- **Weitergeben** nur als Patch (`.xdelta`); Spieler brauchen ihre eigene ROM
  und ein Patch-Programm wie Rom Patcher JS.

Selbst bauen (nur für Entwickler, zum Benutzen nicht nötig): `./build.sh` mit Go 1.24 und Python 3, die Ergebnisse liegen in `build/`.
