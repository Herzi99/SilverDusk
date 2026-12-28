# Silver Dusk

[![Download für Windows](https://img.shields.io/badge/Download-Windows-2ea44f?style=for-the-badge&logo=windows)](https://github.com/Herzi99/SilverDusk/releases/download/v0.2.14Beta/SilverDusk-Windows.zip)
[![Download für Linux](https://img.shields.io/badge/Download-Linux-2ea44f?style=for-the-badge&logo=linux&logoColor=white)](https://github.com/Herzi99/SilverDusk/releases/download/v0.2.14Beta/SilverDusk-Linux.tar.gz)
[![Download Baukasten (Browser)](https://img.shields.io/badge/Download-Browser%20%28HTML%29-2ea44f?style=for-the-badge)](https://github.com/Herzi99/SilverDusk/releases/download/v0.2.14Beta/SilverDusk_Baukasten.html)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-blue?style=for-the-badge)](LICENSE)

*Ein Klick auf einen der grünen Knöpfe lädt die Datei der aktuellen Beta (0.2.14 Beta) direkt herunter. / One click on a green button downloads the file of the current beta (0.2.14 Beta).*

Mod builder and editor for **Golden Sun: Dark Dawn** (Nintendo DS, Europe and
USA/Australia), based on [DawnLab](NOTICE.md). A **non-commercial fan project**:
free, no donations, no game data – mods are shared as patches only.

![Start screen](docs/img/start_en.png)

*Deutsch weiter unten.*

## Download
| | |
|---|---|
| **Windows** | [SilverDusk-Windows.zip](https://github.com/Herzi99/SilverDusk/releases/download/v0.2.14Beta/SilverDusk-Windows.zip) – unzip, start `SilverDusk.exe` |
| **Linux** | [SilverDusk-Linux.tar.gz](https://github.com/Herzi99/SilverDusk/releases/download/v0.2.14Beta/SilverDusk-Linux.tar.gz) – unpack, start `silverdusk` |
| **Browser** | [SilverDusk_Baukasten.html](https://github.com/Herzi99/SilverDusk/releases/download/v0.2.14Beta/SilverDusk_Baukasten.html) – the builder alone, one file |

All versions: [Releases](https://github.com/Herzi99/SilverDusk/releases) · What changed: [CHANGELOG](CHANGELOG.md)

## Supported ROMs
Patches only work on exactly this ROM (untrimmed dump). The builder checks the
game code when you open a ROM.

| Version | Game code | SHA-1 |
|---|---|---|
| Europe | BO5P | `0b60543279fcd04c437ee22906e10887475a48ea` |
| USA/Australia | BO5E | `298541e857fff37c29f45c043e50d3ae7da00015` |

## Bugs and ideas
Please open an [issue](https://github.com/Herzi99/SilverDusk/issues): the
version (EU/US), the place, what you did, and your project file (`.json`) if
you can. / Fehler und Ideen bitte als [Issue](https://github.com/Herzi99/SilverDusk/issues)
melden: Fassung (EU/US), Ort, was du getan hast, und wenn möglich dein Projekt (`.json`).

Nothing else to install: no Go, no Python, no access code. Silver Dusk is a
**beta**: many parts are tested, some are still in the works (see the help in
the builder). /
Sonst muss nichts installiert werden, kein Go, kein Python, kein Zugangscode.
Silver Dusk ist eine **Beta**: vieles ist getestet, manches noch in Arbeit
(siehe Hilfe im Baukasten).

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
- **Silver Dawn or emulators**: a mod is built for Silver Dawn, for DS
  emulators and phones (melonDS, DeSmuME, DraStic, NooDS; within a real DS's
  limits), or for both: [docs/EMULATOREN.md](docs/EMULATOREN.md).
- **Mods to play**: the [mod list](docs/MODS.md) links to mods made with
  Silver Dusk; authors add theirs with the issue form "Submit a mod".
- **File packages for other patchers**: a built mod can also be exported as
  the list of ROM files it changes and adds (`.sdexport`), for programs that
  patch a fresh ROM themselves; `silverdusk apply-export` puts it onto a ROM:
  [docs/EXPORT.md](docs/EXPORT.md).

## Use
- `SilverDusk.exe` (Windows) or `silverdusk` / the AppImage (Linux): opens the
  builder in your browser; pick your ROM there. The editors are behind
  "🛠 Editors".
- `SilverDusk_Baukasten.html`: the builder alone, a single file for any
  browser.

Output in `build/`: `silverdusk`, `SilverDusk.exe`, `SilverDusk_Baukasten.html`
(and the AppImage when `appimagetool` is installed).

![Help: beta and in progress](docs/img/hilfe_de.png)

## How this is made
Silver Dusk is developed by Herzi99 with the help of an AI coding assistant
(Claude by Anthropic), which writes much of the program code under his
direction. Herzi99 decides what is built, tests everything in the game and is
responsible for the project. Stories, characters and scenes made with Silver
Dusk are written by people; no AI wrote or writes any of the story.

## Folders
- `src/` – the program (Go): game data, building, editors, the app's server
- `builder/` – the builder page (`template.html`, `i18n_bk.js`, `build.py`);
  `src/web/baukasten.html` and `docs/baukasten/` are generated from it
- `docs/` – documentation and the locked builder page
- `tools/` – helpers (emulator tests, small ARM code)
- `.github/workflows/release.yml` – builds the downloads for each tag (`v…`) and publishes them as a release
- `AppDir/` – files for the Linux AppImage

More: [docs/BAUKASTEN.md](docs/BAUKASTEN.md) (builder and project format),
[docs/RESEARCH.md](docs/RESEARCH.md) (what we found out about the game).

---

## Deutsch
Silver Dusk ist ein Baukasten und Editor für **Golden Sun: Dark Dawn**
(Europa und USA/Australien), aufgebaut auf [DawnLab](NOTICE.md). Ein
**nicht-kommerzielles Fanprojekt**: kostenlos, ohne Spenden, ohne Spieldaten.
Lizenz: [MIT](LICENSE).

- **Baukasten**: eigene Städte, Weltkarten-Orte und Brücken, Missionen,
  Orte aus Dark Dawn erweitern, eigene Figuren, Register aller Gegner und
  Bewohner.
- **Editoren** (aus DawnLab): Gegner, Formationen, Gegenstände, Texte, Karten,
  Modelle, Musik und mehr.
- **Weitergeben** nur als Patch (`.xdelta`); Spieler brauchen ihre eigene ROM
  und ein Patch-Programm wie Rom Patcher JS.
- **Silver Dawn oder Emulatoren**: eine Mod wird für Silver Dawn, für
  DS-Emulatoren und Handys (in den Grenzen eines echten DS) oder für beide
  gebaut: [docs/EMULATOREN.md](docs/EMULATOREN.md).
- **Mods zum Spielen**: die [Mod-Liste](docs/MODS.md) verlinkt Mods, die mit
  Silver Dusk gebaut wurden; Autoren tragen ihre mit dem Issue-Formular
  „Mod einreichen“ ein.
- **Dateipakete für andere Patcher**: eine gebaute Mod lässt sich auch als
  Liste der ROM-Dateien exportieren, die sie ändert und hinzufügt
  (`.sdexport`), für Programme, die selbst eine frische ROM patchen;
  `silverdusk apply-export` legt sie auf eine ROM: [docs/EXPORT.md](docs/EXPORT.md).

Selbst bauen (nur für Entwickler, zum Benutzen nicht nötig): `./build.sh` mit Go 1.24 und Python 3, die Ergebnisse liegen in `build/`.

**Wie das gemacht wird:** Silver Dusk entwickelt Herzi99 mit Hilfe eines
KI-Programmierassistenten (Claude von Anthropic), der einen großen Teil des
Programmcodes nach seinen Vorgaben schreibt. Herzi99 entscheidet, was gebaut
wird, testet alles im Spiel und ist für das Projekt verantwortlich. Storys,
Figuren und Szenen, die mit Silver Dusk entstehen, schreiben Menschen; keine
KI hat an der Story geschrieben oder schreibt daran.
