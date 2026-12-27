# Baukasten (town builder)

Draw towns for Golden Sun: Dark Dawn and build them into the game.

- **In DawnLab:** open the ROM, click "Baukasten". "ROM bauen" writes `SilverDusk_EU.nds` or
  `SilverDusk_US.nds` and the matching `.xdelta` next to the ROM. The ROM file must be an
  unchanged dump (Europe BO5P or USA/Australia BO5E).
- **In the browser:** open `docs/baukasten/` (GitHub Pages) and pick the ROM. Everything runs on
  your own computer, the ROM is not uploaded. Building takes about a minute and 1.5 GB of memory.

Pictures of the buildings and the world map are made from your ROM when the page starts;
the repository contains no data from the game. Share only the `.xdelta` patch, never the ROM.

## Project file (JSON)
`{staedte: [Plan], welt: {orte: {idx: {label, x, z, ziel, hafen}}, neu: [], bruecken: [{ax, az, bx, bz}]}, missionen: []}`

Bridges go from bank A to bank B (world map coordinates, 2–16 long). Both ends must be on
walkable land; the build lays a deck over the water, slope or gorge between them and stops with a
message naming the bridge when that is not possible.

A Plan is a cell grid (`x0, z0, w, h`):
- `boden`: one character per cell, `.` sand, `g` grass, `p` paving, `e` earth, `h` wood,
  `m` stone, `k` canal, `s` sea.
- `hoehe`: `0`–`8` (4 = ground level, step 1.25) or `r` for a ramp.
- `objekte`: buildings from the catalogue (`id, x, z, rot, farbe`), `brunnen` with radius.
- `marken`: `eingang` (arrival), `ausgang` (exit with `ziel`: welt, stadt or gebiet), `schiff`.
- `linien`: `weg`, `mauer` and `platz`, drawn as smooth curves through the points.
- `figuren`: people (`id`, `char` = the game's character number, `x, z, dir`, `text` = what they
  say, `laeuft`/`weg` = walking, `design` = an own character, `varianten` = other texts while a
  story flag is set or clear).

`missionen`: main (`haupt`) and side missions, each a list of `schritte`:
- `art`: `reden` (the person says `text`, the step is done), `kampf` (the person says `text`, then a
  battle against enemy group `gruppe`; a win finishes the step, after a loss Matthew stands in
  front of the person again and can retry) or `raten` (the person asks `text`; talking to `ziel`
  says `zielText` and finishes the step, the people in `falsche` say `falschText`).
- `stadt`, `figurId`: who (an own town and the person's id, or a Dark Dawn area `dd:69` and a
  character `c354`); `danach`: what the person says once the step is done.
- `muenzen`, `gegenstand`: reward (coins, an item id into Matthew's bag; stackable items stack).
- `ab` on the mission: `""` right away, `"dd"` after Dark Dawn is finished, `"m:<id>"` after
  another mission. Every step keeps its own story flag (`merker`, and `merkerB` for a battle reward) from 0x1000–0x13ff or 0x1c00–0x1dff; about 1500 steps in all.

## Building the web version
```
./build.sh
# docs/baukasten/index.html: the locked page (needs builder/zugang.json)
```

## Bewegung der Leute in Dark Dawn (`ddBewegungen`)
`[{"ort":"dd:69","char":354,"bewegung":"umher"}]` – `bewegung`: `steht` or `umher`. Every person
with that character in the place's overlay moves that way.

## Sharing a mod
"🎮 Build mod" gives a ROM to play and an `.xdelta` patch (its settings are in the Projekt tab). Only the patch is shared. Players
apply it to their own unchanged dump of the same version (EU patch → European ROM, US patch →
USA/Australia ROM) with Rom Patcher JS, Delta Patcher or xdelta; they need neither DawnLab nor
the builder. Build once per version to offer both.

Features marked **Beta** in the builder (bridges, town slots 7–12, missions and movement in
Dark Dawn's own places) work in emulator tests but are not yet checked in every place and version.

## New people in Dark Dawn's own places (`ddOrte`)
`[{"ort":"dd:69","figuren":[ …PlanFigur… ],"objekte":[ …PlanObj… ]}]` – the same fields as people in own towns (text,
variants, walking, path, own designs). The build adds them to the people tables that lie on the
area's map; their talk rows use the character number, so a character that already stands there
would share their lines. In the builder: town tab → place list → "Places from Dark Dawn".
Objects (`objekte`, the town catalogue) are pasted into the place's map with collision, standing
on the floor found in the map's collision. Places that share one map can't both get objects.

## Opening changed and built ROMs
- A ROM changed with another tool (for example DawnLab's enemy editor) can be built on; the
  patch then fits only that exact ROM.
- A built ROM carries a block in the free space at its end (`sdmark.go`): the SHA-1 of the ROM it
  was built from and, unless `ohneProjektInRom` is set, the project (gzip). Opening it loads the
  project; building uses the ROM it came from. The browser keeps those base ROMs in IndexedDB
  (at most three), DawnLab remembers their paths (`baseRoms` in its config). The project then is
  part of the patch as well.

## Saved games stay valid between builds
A saved game remembers area numbers, world map places by number and story flags. So:
- every town keeps its map slot (`platz`, 1–12) once it has one; a deleted town frees it,
- a deleted new world map place stays in the list as `{"geloescht":true}` and is built as an
  invisible stand-in, so the places after it keep their numbers,
- mission flags are handed out once and never reused (`merkerNext`).
Emulators keep saves by file name: build to the same name (`SilverDusk_EU.nds`) again.

## Trainingsgelände (training ground)
Every build adds to the training ground (Tüftlers Laden, area 28) a choice at the keeper: once the
basic training is passed, he offers the ground again or a battle of your own, which Silver Dawn
lets you put together (enemies, strength, party). Built into both releases, the European (BO5P)
and the American (BO5E) ROM (training.go). In a build for emulators the keeper offers practice
battles the game runs itself instead: a strength (four ranks), then one of four of the game's
random-battle groups (the same in both releases).

## Zielsystem: Silver Dawn or emulators (`ziel`, `buildTarget`)
`"ziel": "emulator"` or `"beide"` in the project (Silver Dawn when not set) chooses what "Mod
erstellen" builds; the build reads `"buildTarget": "emulator"`. The emulator build
(`SilverDusk_EU_Emulator.nds` / `.xdelta`) stays within a real DS's limits: no placeholder
textures, every built place measured, textures packed tighter where needed, the rest named with
the reason. Everything about it, the audit of what depends on Silver Dawn and a test checklist for
DraStic: [EMULATOREN.md](EMULATOREN.md).

## Nach dem Ende (`nachEndeOffen`)
`"nachEndeOffen": true` im Projekt: Nach dem Abspann (Merker 0x711) ist der eingestürzte Gang in der
Konpa-Höhle offen. Von Harapa aus führt er zu den Konpa-Ruinen auf der Goma-Seite. Die
Grabfinsternis ist vorbei (Harapa, Passaj, Kaocho, Ayuthay), der Thronsaal in Kaocho ist offen,
das Treibeis auf dem Meer ist weg (das Schiff kommt wieder zum Hafen von Rago, an die Küste von
Kolima und in die Bucht von Belinsk), Belinsk lässt sich nach dem Endkampf wieder verlassen.
Vor dem Ende bleibt alles wie im Original. Im Baukasten: Häkchen im Reiter „Projekt“ (Beta).
Liste aller Stellen: docs/RESEARCH.md, „Points of no return: survey“.

Die Bewohner reagieren nach dem Ende mit eigenen Sätzen (`src/moddata/nachende_texte.json`:
Karte → Figur → Text, deutsch; die anderen Sprachen in `src/moddata/nachende_tr.json`). In jeder
Stadt, jedem Haus und jedem Schloss, das man nach dem Ende betreten kann, hat jeder Bewohner mit
eigenem Gespräch einen neuen Satz. Ausnahmen: Händler, Wirte und Figuren mit eigenem Skript (der
neue Satz würde ihren Laden oder ihre Szene verdecken) und das Epilog-Belinsk, dessen Bewohner im
Original schon auf das Ende reagieren. Gibt es eine Karte mehrmals (`tink`: das Dorf früh und
später im Spiel), nennt `karte@gebiet` das eine Gebiet, etwa `tink@438`. Im Projekt ändert
`nachEndeTexte` einzelne Sätze (leer: die Figur sagt wieder ihren eigenen Text).

## Name der Mod (`modName`)
`"modName": "…"` im Projekt: der Name, den der Baukasten im Reiter „Projekt“ einträgt. Der Bau
braucht ihn nicht; Silver Dawn kann ihn später anzeigen. Ohne das Feld hat die Mod keinen Namen.

## App command line
`SilverDusk --lang de|en` starts the app in that interface language (until a language is chosen
in the builder). `SilverDusk --editor [--lang de|en] <rom.nds>` opens the builder on its Editoren tab
(the editors' pages as sub-tabs). Silver Dawn's launcher uses this from its Mods page.

## Spielablauf (`schnellerText`, `schnellerVorspann`)
`"schnellerText": true`: Start gedrückt halten bestätigt jedes Textfenster sofort.
`"schnellerVorspann": true`: der Erzähltext am Anfang läuft mit Start etwa doppelt so schnell.
Beim Erstellen setzt der Baukasten dieselben Patches wie früher die Editoren (skips.go). Sie
schalten nur ein: Hat die Ausgangs-ROM sie schon, bleiben sie; ohne die Felder bleibt alles, wie
es in der Ausgangs-ROM ist.

## Übersetzungen (`textSprache`, `tr`, `nachEndeTr`)
Every text a project puts into the game exists in every language of the game (EU ROM: German,
English, French, Italian, Spanish; one text file per language, `.dat2` German, `.dat3` French,
`.dat4` Italian, `.dat6` English, `.dat7` Spanish). A text field keeps the text in the language it
was written in, `"textSprache"` (`"de"` when not set, so old projects read as before); the others
sit in the same object under `tr`, with the hash of the written text each was made from (a text
changed later shows its translations as outdated):

`{"text": "Hallo!", "tr": {"text": {"en": "Hello!", "@en": "1a2b3c4d", "fr": "Salut !", "@fr": "1a2b3c4d"}}}`

Mission steps use the field names (`text`, `danach`, `zielText`, `falschText`); after-the-end texts
keep theirs in `"nachEndeTr": {folder: {person: {lang: text}}}`. When building, each language
gets its text; a missing one falls back to English, else to the written text. Silver Dusk's own lines (training ground keeper, chests, switches,
reward texts with the item names of each language) come in all five languages.

In the builder: every text field has language tabs (the written one ✎, missing ones dashed). The
Projekt tab's card „Übersetzungen“ lists all texts × languages (filter „nur fehlende“), edits
them in place, exports the missing (or all) texts as CSV (semicolons, UTF-8) or JSON — columns
`id`, `wo`, `sprache`, `quelle`, `de`, `en`, `fr`, `it`, `es` — and imports the filled file again
(by `id`; a text that moved is found by its `quelle`; empty cells change nothing). It also warns
when a line does not fit the text window (34 characters, a name code such as `{F01C}¯` counting
as 8), when control codes differ from the written text, when a choice (`{F016}`) has another
number of answers or an answer is longer than 40 characters, and when a character is not in the
game's font.

`"modSprachen"` says who the mod is for: `"eigene"` (only the written language; new projects) or
`"alle"` (every game language, for mods shared with others). Only with `"alle"` do the builder's
checks, the language tabs (dashed) and the build log (one line: „N Texte noch nicht übersetzt –
Projekt → Übersetzungen“) name missing translations; the checks of texts that are written (line
length, codes, font) and the fallback in the ROM are the same either way. Not set: `"alle"` when
the project already has translations of its own texts, else `"eigene"`.
