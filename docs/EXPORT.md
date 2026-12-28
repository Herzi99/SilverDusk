# File packages for other patchers / Dateipakete für andere Patcher

[English](#english) · [Deutsch](#deutsch)

## English

A mod built with Silver Dusk is normally shared as an `.xdelta` patch against
the clean ROM. Another program that patches a fresh ROM itself (a randomiser
that makes a new ROM for every seed, for example) cannot stack such a patch
under its own changes. For that, Silver Dusk exports a mod as a **file
package**: the list of the ROM's files the mod replaces or adds, with their
new contents, so that the other program can put them onto a fresh ROM before
it makes its own changes.

> **The package contains game data.** The changed files are the game's own
> files, changed by the mod, made from *your* ROM. A package is your output:
> share it only the way mods are shared, by you and at your own
> responsibility, and never as a ROM. It is never part of Silver Dusk, of
> this repository or of its documentation.

### Making a package

- **Builder:** build the mod (🎮 Build mod), then press
  **🧩 Export as file package (for other patchers)**. In the browser the
  package is downloaded as `SilverDusk_EU.sdexport` (or `_US`, `_Emulator`);
  the app writes it next to the built ROM.
- **Command line:** `silverdusk export <base.nds> <built.nds> <out.sdexport>`
  (a path ending in `/` writes a plain folder instead of a zip).

Build for the target **For emulators / phones** when the package is meant for
emulators or other tools: the Silver Dawn target may use placeholder textures
whose full pictures lie in a `.textures` folder beside the ROM, which the
package does not contain.

The European (BO5P) and the American (BO5E) release each get their own
package, built from that release's ROM; both hold the same mod.

### Applying a package

    silverdusk apply-export [--force] [--with-mark] <rom.nds> <package> [<out.nds>]

`<package>` is the `.sdexport` file or the folder. The result is written to
`<out.nds>` (default: `<rom>_mod.nds`); the input ROM is not changed. From Go
(inside the `silverdusk` package): `ReadExport(path)` / `ReadExportZip(bytes)`,
then `ApplyExport(rom, export, ApplyOptions{Force, WithMark})`, which returns
the new ROM and a report (notes, files changed by someone else, the conflict
notes). `MakeExport(base, built)` makes a package.

What applying does, in the order the builder writes its own ROMs (so that on
the clean ROM the result is the builder's ROM byte for byte):

1. checks the game code (BO5P or BO5E) and the base ROM's SHA-1. Another SHA-1
   is allowed: then every file is checked on its own (step 2).
2. replaces files: each replaced file must still have the SHA-1 it had in the
   base ROM (`originalSha1`). If it does not, someone else changed it, and
   applying is refused unless `--force` is given. A file that already has the
   package's contents is left as it is.
3. writes new files with exactly the file ids they were built with (from
   `fileSystem.firstAddedFid` on): the mod's code and tables name them by
   their ids. A ROM that already has more files than the base ROM is refused
   (apply the package first, then make changes that add files).
4. writes the arm9 (uncompressed) and the changed and added rows of the arm9
   overlay table.
5. rebuilds the file name table (FNT) and the file allocation table (FAT)
   with the new and changed directories, and writes them, the moved files and
   the overlay table behind the used part of the ROM, as the builder does.
   The header fields of the new places and the header CRC are set.
6. only with `--with-mark`: writes Silver Dusk's block at the end of the ROM
   (the base ROM's SHA-1 and the project). Without it, the result differs from
   the builder's ROM only in that block. Leave it out when another tool
   changes the ROM afterwards: Silver Dusk and Silver Dawn treat a ROM with
   the block as their own build and may build it again from the base ROM,
   which would drop the other tool's changes.

Then the conflict notes are listed.

### The format

A `.sdexport` file is a zip (or the same as a plain folder):

    manifest.json
    conflicts.json
    files/fs/<path in the ROM's file system>
    files/overlay/overlay_NNNN.bin     overlays of the base ROM (they have no name)
    files/arm9.bin
    files/silverdusk_mark.bin          Silver Dusk's block (see --with-mark)

`manifest.json` (format version 1):

- `format` (`"silverdusk-export"`), `formatVersion`, `silverDusk.version`,
  `silverDusk.buildRevision`.
- `base`: `gameCode` (BO5P/BO5E), `region`, `sha1` and `size` of the ROM the
  mod was built from, `clean` (it is the unchanged release), and its counts of
  `files`, `directories` and `overlays`.
- `result`: `sha1` and `size` of Silver Dusk's own build.
- `files[]`: `path` (in the ROM file system; empty for an overlay of the base
  ROM), `fid` (file id), `action` (`replace` or `add`), `size`, `sha1` of the
  new contents, `originalSize` and `originalSha1` for replaced files,
  `content` (the file inside the package), `overlay` (`id`, `codeChanged`) for
  overlay files, and for replaced NARC archives `narc`: `compressed`,
  `members`, `originalMembers` and `changedMembers[]` (`index`, `name`,
  `change`: changed/added/removed). A NARC is always replaced as a whole; the
  member list says where inside it the mod changed something.
- `arm9`: `size`, `sha1`, `originalSize`, `originalSha1`, `content`,
  `relocated` (written behind the used part of the ROM; the 12-byte footer
  after the arm9 stays the base ROM's). Silver Dusk writes the arm9
  uncompressed; its module parameters say so.
- `overlayTable[]`: rows of the arm9 overlay table: `id`, `action` (`add` or
  `change`), `entry` and `originalEntry` (the 32-byte row as hex), `fid`,
  `codeChanged`. New overlays follow the last one without a gap; their files
  are among the added files.
- `fileSystem`: `firstAddedFid`, `addedFiles`, and `directories[]`: every
  directory that is new or changed, with `path` (`""` is the root), `new`,
  `firstFid`, its full list of `entries` (`name`, `dir`) in order, and for
  changed ones `originalFirstFid` and `originalEntries`. File ids in a
  directory follow from `firstFid` and the order of its file entries.
- `header[]`: the header fields the build changes (`offset`, `field`): arm9
  offset and size, FNT, FAT and overlay table offsets and sizes, the used ROM
  size, the header CRC. They follow from where things are written.
- `marker`: the content name of Silver Dusk's block.

`conflicts.json` lists, for every file of the game the package replaces (and
for the arm9 and changed overlay table rows), `path`, `fid` (-1 for the arm9 and table rows), `kind` and a short
`note` on what Silver Dusk changed: for example an area's code and event
script (overlay), a text bank, a map of an unused test area replaced by a
built place, the world map archive and its changed members, the area table
rows in the arm9.

### Conflict rules

- **Same file, both tools:** a file listed in `conflicts.json` that the other
  tool changes too is a conflict. Apply the package first, then let the other
  tool change the result, if it can change the file as it is after the mod;
  otherwise one of the two changes is lost.
- **Already changed:** applying refuses a replaced file whose contents are no
  longer the base ROM's, and an overlay table row or a changed directory that
  is no longer as in the base ROM. `--force` applies anyway: the package's
  contents win (in a changed directory, subdirectories the other tool added
  are kept; files it added there cannot be, as file ids follow from the order
  of the entries).
- **New files:** they need exactly their file ids. A ROM that has more files
  than the base ROM is refused even with `--force`; so are new overlays when
  the ROM already has more overlays, and new directories that exist already.
- **Release:** the game code must match (an EU package only onto a European
  ROM, a US package only onto an American ROM).

## Deutsch

Eine mit Silver Dusk gebaute Mod wird normalerweise als `.xdelta`-Patch gegen
die unveränderte ROM weitergegeben. Ein anderes Programm, das selbst eine
frische ROM patcht (etwa ein Randomizer, der für jeden Seed eine neue ROM
macht), kann so einen Patch nicht unter seine eigenen Änderungen legen. Dafür
exportiert Silver Dusk eine Mod als **Dateipaket**: die Liste der Dateien der
ROM, die die Mod ersetzt oder hinzufügt, mit ihrem neuen Inhalt, damit das
andere Programm sie auf eine frische ROM legen kann, bevor es selbst ändert.

> **Das Paket enthält Spieldaten.** Die geänderten Dateien sind die Dateien
> des Spiels, von der Mod geändert, gemacht aus *deiner* ROM. Ein Paket ist
> dein Ergebnis: gib es nur so weiter, wie man Mods weitergibt, selbst und auf
> eigene Verantwortung, und nie als ROM. Es gehört nie zu Silver Dusk, in
> dieses Repository oder in seine Dokumentation.

### Paket erstellen

- **Baukasten:** die Mod erstellen (🎮 Mod erstellen), dann
  **🧩 Als Dateipaket exportieren (für andere Patcher)**. Im Browser wird das
  Paket als `SilverDusk_EU.sdexport` (oder `_US`, `_Emulator`) gespeichert,
  die App legt es neben die gebaute ROM.
- **Kommandozeile:** `silverdusk export <ausgang.nds> <gebaut.nds> <aus.sdexport>`
  (ein Pfad mit `/` am Ende schreibt statt einer Zip-Datei einen Ordner).

Für Emulatoren und andere Programme mit dem Zielsystem **Für Emulatoren /
Handy** bauen: das Ziel Silver Dawn kann Platzhalter-Texturen nutzen, deren
Bilder in einem Ordner `.textures` neben der ROM liegen, und der gehört nicht
zum Paket.

Die europäische (BO5P) und die amerikanische Fassung (BO5E) bekommen je ein
eigenes Paket aus der ROM ihrer Fassung; beide enthalten dieselbe Mod.

### Paket anwenden

    silverdusk apply-export [--force] [--with-mark] <rom.nds> <paket> [<aus.nds>]

`<paket>` ist die `.sdexport`-Datei oder der Ordner. Das Ergebnis geht nach
`<aus.nds>` (ohne Angabe `<rom>_mod.nds`); die ROM selbst bleibt, wie sie ist.
In Go (im Paket `silverdusk`): `ReadExport(pfad)` / `ReadExportZip(bytes)`,
dann `ApplyExport(rom, export, ApplyOptions{Force, WithMark})`; heraus kommen
die neue ROM und ein Bericht. `MakeExport(ausgang, gebaut)` macht ein Paket.

Das Anwenden geht so vor wie der Baukasten beim Schreiben seiner eigenen ROMs
(auf der unveränderten ROM ist das Ergebnis Byte für Byte seine ROM):

1. Spielcode (BO5P oder BO5E) und SHA-1 der Ausgangs-ROM prüfen. Eine andere
   SHA-1 ist erlaubt; dann wird jede Datei einzeln geprüft (Schritt 2).
2. Dateien ersetzen: jede muss noch die SHA-1 aus der Ausgangs-ROM haben
   (`originalSha1`). Sonst hat sie jemand anderes geändert, und ohne `--force`
   wird abgebrochen. Hat eine Datei schon den Inhalt aus dem Paket, bleibt sie.
3. Neue Dateien mit genau ihren Dateinummern schreiben (ab
   `fileSystem.firstAddedFid`), denn Code und Tabellen der Mod nennen sie bei
   der Nummer. Eine ROM mit mehr Dateien als die Ausgangs-ROM wird abgelehnt
   (erst das Paket anwenden, dann Änderungen, die Dateien hinzufügen).
4. arm9 (unkomprimiert) und die geänderten und neuen Zeilen der
   Overlay-Tabelle schreiben.
5. Dateinamentabelle (FNT) und Dateitabelle (FAT) mit den neuen und
   geänderten Ordnern neu bauen und wie der Baukasten hinter den belegten Teil
   der ROM schreiben; Kopffelder und Prüfsumme des Kopfs setzen.
6. Nur mit `--with-mark`: Silver Dusks Block ans Ende der ROM (SHA-1 der
   Ausgangs-ROM und das Projekt). Ohne ihn unterscheidet sich das Ergebnis nur
   in diesem Block von der ROM des Baukastens. Weglassen, wenn danach ein
   anderes Programm die ROM ändert: Silver Dusk und Silver Dawn halten eine
   ROM mit dem Block für ihren eigenen Bau und bauen sie unter Umständen aus
   der Ausgangs-ROM neu, dann wären die Änderungen des anderen Programms weg.

Danach werden die Konflikt-Hinweise aufgelistet.

### Das Format

Eine `.sdexport`-Datei ist eine Zip-Datei (oder dasselbe als Ordner) mit
`manifest.json`, `conflicts.json` und den Inhalten unter `files/`
(`files/fs/<Pfad in der ROM>`, `files/overlay/overlay_NNNN.bin` für die
namenlosen Overlays der Ausgangs-ROM, `files/arm9.bin`,
`files/silverdusk_mark.bin`). Die Felder von `manifest.json` stehen oben im
englischen Teil: Ausgangs-ROM (`base`), Silver Dusks eigener Bau (`result`),
je Datei Pfad, Dateinummer, Aktion (`replace`/`add`), Größe und SHA-1 neu und
alt, bei Overlays die Nummer und ob der Code geändert ist, bei NARC-Archiven
die geänderten Einträge (das Archiv wird immer als Ganzes ersetzt), die arm9,
die Zeilen der Overlay-Tabelle, die neuen und geänderten Ordner der
Dateinamentabelle mit allen Einträgen und die geänderten Kopffelder.

`conflicts.json` sagt für jede ersetzte Datei des Spiels (und für arm9 und
Overlay-Tabelle) kurz, was Silver Dusk darin geändert hat: zum Beispiel Code
und Ereignisskript eines Gebiets (Overlay), eine Textbank, die Karte eines
ungenutzten Testgebiets, das ein gebauter Ort ersetzt, das Weltkarten-Archiv
mit seinen geänderten Einträgen, Zeilen der Gebietstabelle in der arm9.

### Konfliktregeln

- **Dieselbe Datei in beiden Programmen:** ändert das andere Programm eine
  Datei aus `conflicts.json` auch, ist das ein Konflikt. Erst das Paket
  anwenden, dann das andere Programm, wenn es die Datei so ändern kann, wie
  sie nach der Mod ist; sonst geht eine der beiden Änderungen verloren.
- **Schon geändert:** eine ersetzte Datei, deren Inhalt nicht mehr der der
  Ausgangs-ROM ist, eine geänderte Zeile der Overlay-Tabelle oder ein
  geänderter Ordner, der nicht mehr so ist wie in der Ausgangs-ROM: Abbruch.
  `--force` wendet trotzdem an, der Inhalt des Pakets gewinnt (in einem
  geänderten Ordner bleiben Unterordner des anderen Programms erhalten, seine
  Dateien dort nicht, weil die Dateinummern aus der Reihenfolge folgen).
- **Neue Dateien** brauchen genau ihre Nummern: eine ROM mit mehr Dateien als
  die Ausgangs-ROM wird auch mit `--force` abgelehnt, ebenso neue Overlays,
  wenn die ROM schon mehr Overlays hat, und neue Ordner, die es schon gibt.
- **Fassung:** der Spielcode muss passen (EU-Paket nur auf die europäische,
  US-Paket nur auf die amerikanische ROM).
