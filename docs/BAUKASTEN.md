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

## Szenen (`szene`) und Auslöser (`ausloeser`)
A scene is a list of steps (`art`): `sagen` (`wer` says `text`; several in a row are a
conversation), `kamera` (looks at `x, z`), `folgen` (follows `wer`), `abstand`, `drehen`, `hoehe`,
`zurueck` (camera), `gehen` (`wer` walks to `x, z`; with `weg: [[x, z], …]` first through
those points in order, one walk command each, waiting at each point), `richtung` (`wer` turns to `wert` degrees,
0 north), `blick` (`wer` turns to `wen`), `blase` (bubble `blase` over `wer`), `musik` (piece
`musik` of the sound archive, faded in over `dauer` frames), `ortsmusik` (the place's own music
again), `musikaus` (fades the music out), `merker` (sets the story flag `merker`, with
`loeschen` clears it) and `warten`. `dauer` is in frames (60 a second); camera, walking and
turning steps with `zugleich` run together with the next step (a walk with a `weg`: the next
step starts with its last part, from the last point to `x, z`). `wer`: a person's `id`,
`matthew`, `gruppe1`–`gruppe3` (the party behind Matthew) or empty (the person the scene
belongs to). People have a scene when talked to, Dark Dawn places one on entering, and
towns, rooms and Dark Dawn places have triggers:

`"ausloeser": [{"x": 4, "z": 2, "radius": 1.5, "modus": "einmal", "merker": 4200, "szene": [ … ]}]`

- the circle `x, z, radius` (or around the person `figur`, then it moves with them);
- `modus`: `einmal` (once, also after saving) or `immer` (every time the party walks in again);
- `merker`: the trigger's own story flag (the builder gives one), `bedingung`: only while this
  flag is set (`bedingungAus`: clear), `setzt`: a flag set when the scene has played. A story
  chains scenes by giving the next trigger the `setzt` of the one before as its `bedingung`.

The build uses the game's own step-on cells (event type 2) and runs the scene as a script of the
area, as the game's own triggers do (ausloeser.go). In the builder: tool „⚡ Auslöser“ (towns,
rooms and Dark Dawn places), or „Auslöser an dieser Figur“ in a person's panel.

More steps of a scene: `anim` (`wer` plays the animation `anim` of their model: the game's own
numbers for STAND, YES, NO, KI, DO, AI, RAKU, BIKU, EVMOT_SPC1–8, any other name of the model by
its name; `modus` `""` back to standing, `halten`, `wiederholen`), `platz` (`wer` stands at `x, z`
at once, `dir` facing), `abblenden`/`aufblenden` (the screen fades out or in over `dauer`),
`erscheinen` (the people of `figuren`, `[{id, char, x, z, dir}]`, come into the place for the scene;
`verschwinden` and the scene's end take them away). `sagen` has `stil`, the speech window
(`schreien` jagged, `leise`, `dunkel`, `geist`, `stimme` without a window, `band`, `kasten`,
`gold`, `brief`, `pergament`, `schild`, `stein`, `gross`; the game's code `{F015}` in front of the
text), `lage` (`oben`, `links`, `rechts`) and `wer: "erzaehler"` (no one speaks).

## Story-Baukasten (`story`)
The tab „Story“ builds the story's scenes. A scene:

`{"id", "name", "ort": "dd:206" | "stadt:<name>", "start": {…}, "merker", "ausMerker",
"kameraStart": {"abblenden", "kamera", "x", "z", "dauer"}, "kameraEnde": {"abblenden", "dauer"},
"figuren": [{"id", "name", "wer", "char", "design", "x", "z", "dir", "fest"}], "szene": [ … ], "aus"}`

- `start.art`: `betreten` (a Dark Dawn place: its scene on entering; a town: a trigger on every
  arrival mark), `zone` (`x, z, radius`, a trigger), `figur` (talking to the own person `figur`);
  `modus` `einmal`/`immer`; `nach`: another scene's id (plays only once that one has set its
  `merker`); `bedingung`/`bedingungAus` as for triggers.
- `figuren`: who takes part. `wer` is `matthew`, `gruppe1`–`gruppe3`, a person of the place (`c518`,
  or an own person's id) or empty for someone who comes only for the scene (`char` or `design`).
  At the start everyone is put on their spot (`fest`: stays where the place has them). Steps name
  them by their `id`.
- The build (story.go) adds the start (fade out, the scene's people, the spots, fade in), the
  steps, the end (camera back or fade, the scene's people leave) and sets `merker`.

▶ Vorschau plays a scene on the map. ▶ Im Spiel (szenentest.go) builds a test ROM in which the
scene plays as soon as a saved game is loaded in its place, and a copy of a save (the newest of
Silver Dawn, or one chosen) whose newest slot stands in that place at Matthew's spot; the app puts
it into Silver Dawn's `saves` folder under the test ROM's own save name (`BO5P-<code>.sav`, the
CRC-32 of its program code) and starts `silver-dawn` next to Silver Dusk (or the one set in the
dialog) with the test ROM. Load the newest save: the scene begins. In the browser both files are
downloaded. After a scene that began while the party stood still the game shows its „Vorwärts!“
prompt until the party moves.

Scenes in Dark Dawn's places (on entering, triggers, people talked to) lie in files of their own
(`sd_szene<N>/szene.bin`, szenendatei.go) unless they are tiny: the overlay keeps only the event
row and a call of a small loader, which reads the file with the game's own file routines into the
main heap, runs it and frees it again. So a scene can be as long as needed. Dark Dawn's places have little memory for what is added (the overlay must end before the shop
overlays); the scene's place shows a bar, and the build names how many bytes are missing.

## Gegenstände der Story (`gegenstaende`)
`[{"id", "basis": 248, "name", "beschreibung", "farbe": {"ton", "saett", "hell", "wie"}, "art": "" | "schluessel" | "brief", "brief", "stil": "" | "pergament", "tr": {…}}]`

New items are copies of a game item (`basis`) in the four rows the game does not use (269–272):
own name and description in every language (`tr` like other texts), the model's icon recoloured
(hue shift in degrees or, with `wie: 1`, all in one hue; saturation and lightness −100…100; the
result takes only colours of the items' palette and goes into the free row's own icon file),
`schluessel` makes a key item, `brief` a letter that shows `brief` in the letter (or parchment)
window when used (overlay 324, gegenstand.go). Scene steps: `gegenstand` (`gegenstand`: the game's
item number, or `gegenstandNeu`: an own item's id; `merker`: given only once) and `muenzen`
(`wert` coins), both with the game's own "Matthew erhält …" (command 0x56). The Story tab lists
all items of the game with their icons and texts (📦 Alle Gegenstände).

## Zusammenfassung (`zusammenfassung`)
Main mission steps and story scenes can carry `"zusammenfassung": {"titel", "text", "tr"}`: the
recap („Reisetagebuch“) the game shows on the upper screen when a saved game is chosen and in the
save menu, once the step's (or scene's) story flag is set. Side missions have none. Later entries
win: story scenes in their order, then the main missions' steps; all come after the game's own
recaps. Texts written in German only show German in every language until translated.

The game picks a recap by the story flags (arm9 0x2002498/0x200224c EU); the build writes a new
check routine in place of the game's (with the game's 60 checks and up to 60 of the project's) and
moves all titles and texts behind the end of `msg_buputil` (zusammenfassung.go, EU and US).

## Bewegung der Leute in Dark Dawn (`ddBewegungen`)
`[{"ort":"dd:69","char":354,"bewegung":"umher"}]` – `bewegung`: `steht` or `umher`. Every person
with that character in the place's overlay moves that way.

## Sharing a mod (both releases)
"🎮 Build mod" (its settings are in the Projekt tab) builds the project against every clean ROM
Silver Dusk knows: the opened one and, when the opened one is a clean dump, the clean ROM of the
other release (Projekt tab → card „Fassungen“: choose it once; it is kept by its SHA-1 in
`baseRoms`). In the browser the second ROM is chosen in the build dialog. A project is the same
for both releases; each build uses its release's own addresses. Beside the opened ROM it writes:

| File | What |
|---|---|
| `SilverDusk_EU.nds` (or `_US`) | the ROM to play, of the opened release only |
| `<Mod>_EU.xdelta` | patch for the European ROM (BO5P, SHA-1 `0b605432…`) |
| `<Mod>_US.xdelta` | patch for the American ROM (BO5E, SHA-1 `298541e8…`) |
| `<Mod>.sdmod.json` | the manifest |
| `<Mod>.sdmod` | a zip of the three (`mod.json` and the patches), to drop on Silver Dawn |

`<Mod>` is the mod's name as a file name (`SilverDusk` without a name). With only one clean ROM
the build makes that release's patch and says which one is missing. The US ROM has English and
Spanish only: German, French and Italian texts are not written into it (the build log says so,
and names texts that have no English and so show in the written language there). The training
ground's own battles (Silver Dawn's window) are built into the European release only.

Project fields for the package (Projekt tab, card „Mod-Paket“): `modName`, `modVersion`
(semver `1.2.0`, `1.3.0-beta.1`; default `1.0.0`), `modAutor`, `modBeschreibung`
(`{"de": "…", "en": "…"}`) and `modUpdate`, the update source: a GitHub repository
(`https://github.com/<owner>/<repo>` or `github:<owner>/<repo>`) or the https address of a
`.sdmod.json`. Only https.

The manifest (`format` `silverdusk-mod`, `formatVersion` 1):

```json
{"format": "silverdusk-mod", "formatVersion": 1, "id": "probe-mod", "name": "Probe Mod",
 "author": "…", "version": "1.0.0", "description": {"de": "…", "en": "…"},
 "update": "https://github.com/<owner>/<repo>",
 "patches": [{"release": "EU", "game": "BO5P", "file": "Probe_Mod_EU.xdelta", "size": 2392525,
              "sha1": "<the patch file>", "source": "<clean ROM>", "target": "<patched ROM>"},
             {"release": "US", "game": "BO5E", "file": "Probe_Mod_US.xdelta", …}],
 "built": "2026-12-21"}
```

Silver Dawn picks the patch whose `source` is the player's clean ROM, checks the download by
`sha1` and the patched ROM by `target`. A patch may carry an absolute https `url`; otherwise it is
looked for beside the manifest (same folder or URL) or, for a GitHub source, as an asset of the
same release.

Players without Silver Dawn apply the patch of their release to their own unchanged dump with Rom
Patcher JS, Delta Patcher or xdelta.

### Story patches (`modArt: "story"`)
„📦 Patch fertigstellen“ in the Story tab (or „Story-Patch“ in the Projekt tab) builds the
finished story patch: the same build for both releases, with `"kind": "story"` in the manifest.
Silver Dawn offers players to continue it from their save of the unchanged game (a copy; never
from a save of another mod, whose own towns, missions and flags would collide). So a story patch
may set only flags Dark Dawn never uses (0x1000–0x13ff, 0x1c00–0x1dff, as the builder gives them
out): the build stops and names every scene, trigger or step that sets another one. A scene may
still wait for one of the game's own flags (`bedingung`), which only reads it.

### Publishing a mod release (GitHub)
CI has no ROMs, so a mod's patches are always built on the owner's computer, with both clean ROMs:

1. Raise `modVersion` in the Projekt tab (every release a new version, for both releases at once).
2. "🎮 Build mod" with both ROMs known (card „Fassungen“ shows ✓ twice), or without a window:
   `SilverDusk --build-mod projekt.json out/ EU.nds US.nds`.
3. Check: `SilverDusk --check-mod out/<Mod>.sdmod EU.nds US.nds` – both patches present, SHA-1s
   and sizes as in the manifest, built from the clean ROMs, and (with the ROMs) applied and
   checked against their `target`. It fails, and nothing should be published, when a release is
   missing. Without ROMs it checks names and SHA-1s only.
4. Make a GitHub release (tag `v<version>`) and attach the four files `<Mod>_EU.xdelta`,
   `<Mod>_US.xdelta`, `<Mod>.sdmod.json`, `<Mod>.sdmod` as assets. Silver Dawn asks the releases
   API for the newest release of the repository named in `update`, reads its `.sdmod.json` and
   downloads the patch for the player's release from the same release.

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

## Nach dem Ende (`nachEndeOffen`)
`"nachEndeOffen": true` im Projekt: Nach dem Abspann (Merker 0x711) ist der eingestürzte Gang in der
Konpa-Höhle offen. Von Harapa aus führt er zu den Konpa-Ruinen auf der Goma-Seite. Vor dem Ende
bleibt alles wie im Original. Im Baukasten: Häkchen im Reiter „Projekt“ (Beta).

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

## Names in the lists
Dark Dawn's places are listed by the names the game itself uses (its list of place names and its
floor words, read from the ROM in the builder's language), grouped by place in story order, with
the part of the place behind it („Schloss Belinsk – 1. Etg., Raum 2“). The map folder and area
number are in the tooltip and can be searched. Music is listed in words and in groups (towns,
dungeons, battles, moods and events, world map, short tunes); the sound archive's name is the tooltip.
Long lists have a search box. The words for parts and pieces are in `src/namen.go`.

## Story mit Helfern bauen (`.sdszene`)
The owner of a story can hand single scenes to helpers, who build them in the Story tab and send
them back (builder/teilen.js). Story tab → „Mit Helfern bauen“:

- **📦 Paket exportieren**: the chosen scenes go into one file `<scene>.sdszene` (JSON, nothing from
  the ROM). With „Für Helfer“ (the default) only what the package needs goes along: no other scenes,
  no names of other flags, the people of a town without their texts, no triggers or puzzles of the
  town. Flags can be given names in the dialog (kept in `merkerNamen`).
- **📥 Paket importieren** shows what is added or replaced, then applies it. Ids that are taken in
  the project (scene, the scene's own people, a design that differs) get new ones; the scene goes
  back with its first ids. Story flags: a flag made in this project keeps its number; another is
  found again by its key or its name, else it gets a new number. „Szene mit gleicher Kennung
  ersetzen“ puts a scene that comes back over the scene it was made from (owner → helper → owner).
  A scene from someone else keeps who built it (`autor`) and adds them to the credits.
- **📋 Auftrag für Helfer** (per scene, spoiler-free): who is in it, mood, what it must achieve,
  place and time, what may change, what is fixed, notes, and the character profiles that go along.
  A helper sees it framed at the top of the scene.
- **👥 Helfer, Steckbriefe, Credits**: your name (for packages you send), style rules, character
  profiles (how someone speaks, typical words, what they would never say) and the credits list
  (collected from the scenes, editable, exported as text).

Package:
`{"format": "silverdusk-szene", "version": 1, "erstellt", "projekt", "autor", "fuerHelfer",
"textSprache", "szenen": [scene + "ursprung": {"projekt", "id"} + "brief"], "orte": [{"ort", "plan"} |
{"ort", "figuren"}], "designs": [...], "merker": [{"nr", "key", "name", "benannt", "extern"}],
"musik": [{"nr"}], "steckbriefe": [...], "stilregeln", "gegenstaende": [...]}`. `key` is `<projekt>:<nr>` of the project
that made the flag; `extern` marks a flag the package only checks (no name).
A scene keeps its recap (`zusammenfassung`). `gegenstaende` are the project's own items the scenes
give (step „🎁 Gegenstand erhalten“); on import an item of the same id stays the project's, another
gets a new id (kept as `paketId`, so it goes back with its first id), and one beyond the game's four
free rows is left out with a warning. A Dark Dawn place takes its Psynergy Vortexes along
(`orte[].objekte`, only `r:wirbel`); one of the same name at that place is the same vortex and stays
the project's. The flags of vortex, item and coin steps count as set by the scene. Recaps and items
are in the scene's „Übersetzen …“ and their texts go into the right language slot on import.
Bosses (`bosse`) a scene fights (step „⚔ Kampf beginnen“) or follows („Nach Szene“ → `boss:<id>`)
go along with their place; one of the same id stays the project's, another gets a new id (`paketId`)
and the steps are renamed with it. Their flags (`merker`, `zoneMerker`) count as their own, their
texts are in the scene's „Übersetzen …“. A story patch checks the bosses' flags as well. Enemy 219
is the Psynergy vortex's place in battle: no enemy list of the builder offers it.

In the project: `projektId`, `autorName`, `merkerNamen`, `merkerHerkunft` (flags that came with a
package: key, name), `steckbriefe`, `stilregeln`, `fremdeStilregeln`, `credits` [{`name`,
`beitrag`}]; in a scene: `brief`, `autor`, `ursprung`, `paketIds`, `paketNach` (a scene to wait for
that is not in this project, kept for the way back). The build ignores all of these.
Test: `node builder/teilen_test.js` (also run by `go test`).

### Kulissen, Vorschläge, Sprachen
- **Kulisse (stage set):** a helper package takes an own town along with its rooms, the town whose
  door leads into it and their world map places (`welt`), without the people's texts, triggers or
  puzzles, marked `"kulisse": {"von": <project>}`. The helper builds and tests scenes there but cannot
  change the town (the builder puts it back). In the build an exit or a door of a stage set into a
  place the project lacks leads back to the town's first entrance, with a note
  (`HINWEIS Kulisse …`, stadtplan.go `kulisseExit`). Back in the owner's project the owner's town
  stays as it is.
- **Vorschläge (proposals):** when a helper changed the owner's people of a Dark Dawn place (spot,
  facing, text, looks, walking), the import shows owner's and helper's values side by side; each
  person is kept or taken. People a helper adds are marked `paketVon`.
- **Sprachen:** a package names its written language (`textSprache`). Imported into a project
  written in another language, a text whose translation into the project's language is there gets it
  as its written text; otherwise it keeps the package's text (the game shows it) and waits as
  `trOffen: {field: lang}` („braucht eine Übersetzung“).
- **Automatische Übersetzung** (`uebersetzen.js`, `sptranslate.go`, settings in the app's
  `config.json` under `uebersetzer`): Bergamot offline (engine npm `@browsermt/bergamot-translator`
  0.4.9 and Firefox Translations models from Mozilla's Remote Settings, downloaded on request into
  `<settings folder>/bergamot/`, pairs via English), Ollama or LM Studio on this computer (loopback
  only; the prompt carries the glossary terms, the speaker's profile and the style rules) or DeepL
  with the user's key. A dialog lists every text and language before anything is translated (DeepL:
  a second confirmation). Control codes (`{F015}5`, `{F01C}¯`, …) and glossary terms become
  placeholders; a result that lost one is not taken; soft line breaks are wrapped again to 34.
  Results are marked `trAuto: {field: [langs]}` („automatisch übersetzt – bitte prüfen“) until edited.
  Buttons: after an import, in the scene („Übersetzen …“) and in Projekt → Übersetzungen (per text
  🌐 and „Fehlende automatisch übersetzen“).
- **Glossar:** `glossar: [{id, de, en, fr, it, es}]` in the project (helper dialog); the game's own names
  (items, Psynergy and moves, enemies, place names) are read from the ROM at run time
  (`/api/sp/glossar`, glossar.go) and never stored. Packages carry the project's entries their texts use.
- **Oberfläche:** Silver Dawn Story Patch has Deutsch, English, Français, Italiano, Español
  (`i18n_sp.js`: the Story tab, the helpers' dialogs, the start page and the top bar; other texts fall
  back to English).

## Silver Dawn Story Patch
The same program as Silver Dusk under its own name, for story makers and helpers: `./build.sh`
also writes `build/SilverDawnStoryPatch.exe` (Windows), `build/silverdawn-storypatch` (Linux)
and `build/SilverDawnStoryPatch.html` (browser), the same code with
`-ldflags "-X main.appVariant=storypatch"` (storypatch.go). It has every tab of Silver Dusk, opens
on the Story tab and shows its own name in the window title, the header and the start page.
It has its own icon (tools/icon/storypatch_icon.py → `src/winres/storypatch.syso`, linked only into
its exe). It keeps its settings and the open project in its own folder, never in Silver Dusk's:
`%AppData%\SilverDawnStoryPatch\config.json` and `projekt.json` (Linux `~/.config/SilverDawnStoryPatch/`);
the browser version keeps its project under its own key. Projects and packages move between the two
programs as files (the project file and `.sdszene` packages).

## Psynergie-Wirbel (`r:wirbel`)
A Psynergy Vortex of Dark Dawn for towns, rooms and Dark Dawn's own places: an object of the
catalogue („Rätsel“) with `"wirbel": {id, groesse, merker, aus, sog, reichweite, hoehe}`.

- The model is the game's vortex of the cave where Tyrell lies (`kym_eh` of `kym_cave_3`), copied
  from the ROM into the place's map with its swirling (joints, texture and material animations)
  and its sphere collision; `groesse` scales it (1 as in the cave, the game's own go up to 8),
  `hoehe` lets it float.
- `merker`: shown only while that story flag is set (`aus`: while it is clear); 0 or none: always.
  When the flag changes the vortex grows or shrinks away (about ¾ s) with the game's corona
  (`energy_hall_corona`, animation CORONA_A) and the sound the game plays with it; on entering
  the place it is at once as the flag says.
- `sog`: while Matthew is within `reichweite` (default 3 × size), everyone in the party loses
  one PP a frame, so Psynergy fails near it. The game itself has no such rule on the field (its
  vortexes drain only in scenes); this is the builder's.
- Story step `wirbel` (`wirbel`: the vortex's id, `modus`: `erscheint`/`verschwindet`): sets or
  clears the vortex's flag (`merker`, `loeschen`, filled in by the builder) and waits `dauer`
  frames (60) while it comes or goes. The builder gives a vortex without a flag one when a step
  uses it (hidden until „erscheint“, shown until „verschwindet“).

The build (wirbel.go) wraps the area's per-frame routine once more, like the barriers
(schalter.go); a Dark Dawn map that lacks animation files for the swirling gets empty ones,
as built towns have.

## Bosse (`bosse`)
Bosses placed in the world: a figure on the map of a place and a battle against it.

`{"id", "name", "ort": "dd:206" | "stadt:<name>", "x", "z", "dir", "char" | "design", "start", "radius", "text",
"textVorher", "bedingung", "bedingungAus", "gruppe" | "gegner": [ … ], "musik", "hintergrund", "flucht", "nochmal",
"beute": [{"gegenstand", "anzahl", "chance"}], "muenzen", "merker", "zoneMerker", "aus"}`

- `start`: `reden` (talking to the boss: it says `text`, then the battle), `zone` (walking into the circle
  `radius` around it), `szene` (a scene's step `{"art": "kampf", "boss": "<id>"}` „Kampf beginnen“; talked
  to, the boss only says `text`). With `bedingung` the fight starts only while that story flag is set
  (`bedingungAus`: clear); before, the boss says `textVorher`.
- The battle: one of the game's enemy groups (`gruppe`, copied, the game's own fights stay as they are) or
  own enemies, `gegner: [{"gegner": <enemy id>, "anzahl": 1–3, "hp", "pp", "angriff", "abwehr", "tempo",
  "stufe", "erfahrung", "muenzen", "gegenstand", "chance"}]` (at most five in a battle; a value left out is the
  game's; the changes hold only in this battle; `gegenstand`/`chance` is what the enemy drops, rounded to the
  game's halves 100, 50, 25 … %).
- A Psynergy vortex is an own enemy with `"wirbel": "versiegeln"` (one kind per battle): it takes no turns
  and only floats; as long as one of it has HP, the Psynergy of the party's first four is sealed (the
  game's seal status, set again before and after every action); when the last one falls the seal is broken
  at once with the game's message „Psynergy-Siegel von … ist gebrochen!“. In battle it is named
  „Psynergie-Vortex“ (a text added to the battle texts of every language: Psynergy Vortex, Vortex
  de psynergie, Vortice psinergico, Vórtice psinérgico: the game's own words; its German glossary writes
  „Psynergy-Vortex“) and looks like the vortex in the field (model
  kym_eh of kym_cave_3 with its swirl); the enemy chosen for it gives only its values. It stands in the
  group as enemy 198 (unused by the game; its battle model rock_boss_r is loaded by no other enemy), whose
  battle model is replaced by the field vortex when a project has a vortex, 7 times larger and floating above
  the ground; enemy 198 itself cannot be chosen for a boss battle.
- `musik`: a piece of the sound archive (else the game's battle music), `hintergrund`: the background of a
  battle zone of the game (zone number mod 100; 0: the place's).
- `flucht`: the party can flee; a lost battle sends it to the last sanctum (game over), or with `nochmal`
  back in front of the boss with 1 HP, as after the game's own boss battles (then it cannot flee).
- `beute`: items the party gets at the end of the battle with the battle's own message („… gefunden!“), each
  with its chance in percent; at most six in all with the enemies' drops (the battle's list). `muenzen`: coins
  on top. With a full bag the game does what it always does.
- A win sets `merker`: the boss is gone (its people row carries the flag), also after saving. After the
  battle the party stands in front of the boss. A story scene with `"start": {"nach": "boss:<id>"}` plays
  after the win (in the boss's place right where the party comes back).

In the builder: tool „👹 Boss“ in the town tab (towns, rooms and Dark Dawn's places), the step „⚔ Kampf
beginnen“ in scenes, and „Sieg über …“ under „Nach Szene“ in the Story tab. How the build does it:
boss.go, boss_kampf.go (EU and US: the battle code's places are found by their instructions).
A saved game restores the people of the area it was saved in: a boss added later appears once the party
comes into the place again.
