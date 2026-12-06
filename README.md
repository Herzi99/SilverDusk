# Silver Dusk

Mod builder and editor for **Golden Sun: Dark Dawn** (Nintendo DS, Europe and
USA/Australia), based on [DawnLab](NOTICE.md).

*Deutsch weiter unten.*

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

## Build
Needs Go 1.24 and Python 3 (`cryptography` only for locked test versions).

    ./build.sh

Output in `build/`: `silverdusk`, `SilverDusk.exe`, `SilverDusk_Baukasten.html`
(and the AppImage when `appimagetool` is installed). The builder's sources are
in `builder/` (`template.html`, `i18n_bk.js`, `build.py`); `web/baukasten.html`
and `docs/baukasten/` are generated from them.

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

Bauen: `./build.sh`, die Ergebnisse liegen in `build/`.
