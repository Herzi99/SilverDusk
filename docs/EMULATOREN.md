# Mods for emulators and phones / Mods für Emulatoren und Handys

A mod built with Silver Dusk runs on two kinds of systems:

- **Silver Dawn**, the PC program (the default target). It gives the game
  more than a DS has, and a mod built for it may use that.
- **DS emulators** (melonDS, DeSmuME, DraStic, NooDS and others, on PC and on
  phones) and a real DS with a flash card. They have exactly what a DS has.

The builder's target choice (Projekt tab → **Zielsystem / Target**) builds a
mod for one of them or for both:

| Choice | Files | What is different |
|---|---|---|
| Silver Dawn (default) | `SilverDusk_EU.nds` / `.xdelta` (US: `SilverDusk_US…`) | as before, unchanged |
| Für Emulatoren / Handy | `SilverDusk_EU_Emulator.nds` / `.xdelta` (US: `SilverDusk_US_Emulator…`) | see below |
| Beide / Both | all four files | one build for each target |

In the project the choice is `"ziel": "emulator"` or `"beide"` (Silver Dawn
when not set). The build itself reads `"buildTarget": "emulator"`, which the
builder page sets for the emulator build and which stays in the copy of the
project kept in the ROM, so a built ROM opened or built again keeps its
target (`src/emulator.go`).

## What depended on Silver Dawn (audit)

Every feature the builder can put into a ROM, and whether it runs on an
accurate emulator (melonDS, DeSmuME, a real DS) and on DraStic.

| Feature | Silver Dawn | DS / melonDS / DeSmuME / NooDS | DraStic | What the emulator target does |
|---|---|---|---|---|
| Placeholder textures with a `.textures` pack beside the ROM | full pictures from the pack | only the small, blurry placeholders | same | built without placeholders: every texture at full size in the ROM |
| Fourth texture slot (128 KB more texture memory) | yes | no: what does not fit is not drawn | no | each built place measured (map + people's textures, budget 190 KB); too much → the largest 256-colour textures packed as 16-colour ones (same size and coordinates), else a warning naming the place |
| 6 MB more heap | yes | no: 1.8 MB, a full heap hangs battles, menus or saving | no | each place's map files and people's models measured (budget 730 KB, which leaves ≥ 300 KB free); over → warning |
| More polygons a frame | configurable | 2048 polygons / 6144 vertices | about the same | map triangles checked against the game's largest map (10232); over → warning |
| Practice battles: window to choose enemies, strength, party | Silver Dawn's window fills enemy group 502 | without it the keeper would start group 502 as the ROM has it (an Ogre Titan) | same | the keeper offers practice battles the game runs itself: four strengths, four of the game's random-battle groups each, the party's order fights; no Silver Dawn flags are set |
| `editor_entries.json`, recompiled code | Silver Dawn runs added code with its interpreter | not needed: the code is plain ARM | same | nothing to do |
| Rebuild of old built ROMs (`--rebuild-if-old`) | Silver Dawn's launcher | not used | not used | a rebuilt emulator ROM stays an emulator ROM, without a pack |
| Added code (towns, doors, missions, bosses, chests, switches, vines, random battles, after the end, wider world map) | runs | runs | runs (see below) | unchanged: lies in area overlays, overlay 0, overlay 3 and the ARM9 tables, loaded by the game's own overlay loader |
| Code in ITCM/DTCM or the extra autoload block | not used by the builder | – | – | nothing to do |
| Self-modifying code, code copied at run time | none | – | – | nothing to do |
| Own figures' textures | LZ without copies from one byte back (unpacked into video memory 16 bits at a time) | correct | correct | unchanged |
| Area code size (0x9720 bytes up to the shop overlays) | the same limit | the same limit | the same limit | towns checked too; over → warning |
| ROM size (cartridge 256 MB) | any size | larger ROMs fail on flash cards and some emulators | same | checked; over → warning |
| Music, sound effects | the game's own sound driver | same | same | unchanged |
| Saving | the game's own saves | same (2 Mbit flash) | same | unchanged |
| Timing | – | no added code waits on timing | – | nothing to do |

### Caches and DraStic

DraStic is a dynamic recompiler: it needs the game to invalidate the
instruction cache after code is written. Every piece of added code is part
of an overlay file (or of overlay 0 or the ARM9 program, loaded at start)
and comes into memory through the game's own overlay loader, which flushes
the data cache and invalidates the instruction cache over the overlay's
size and BSS. The build enters the new size of every overlay it makes
longer in the overlay table (`fixOvl`; for an area overlay with BSS the BSS
is written out as zeros and the code put behind it), so the range the game
invalidates covers the added code. No added code writes or copies code at
run time, none lies in ITCM or DTCM, and the instructions used (ARMv5:
`blx`, `ldr pc` with interworking, `ldm`/`stm`) are the ones the game's own
code uses. melonDS was tested with its JIT, which depends on the same
invalidation.

## What cannot work on emulators

- **Choosing the enemies freely, their strength and who fights** in practice
  battles: that window is part of Silver Dawn. On emulators the keeper offers
  fixed groups of the game in four strengths instead; a practice battle gives
  what a random battle against that group gives (Silver Dawn gives a part of
  the experience and a reward at double strength).
- **A place bigger than the DS's memory.** The builder packs textures
  tighter where that is enough; a map that needs more heap, more polygons or
  more different figures than a DS has can only be made smaller by the
  modder. The check names the place and the reason.

## Checking a mod before sharing it

Projekt tab → Zielsystem → **Für Emulatoren prüfen**: builds the mod as a
trial (about a minute, nothing is saved) and lists, per place, what the
build changed so that it fits (🔧), what still does not fit (⚠, with the
reason) and how the target differs (ℹ). The same list is in the build's log.

## Tested

The test project (`tools/emu/testprojekt.py`: an own town with houses whose
doors lead into Dark Dawn's rooms, people who talk, a shop, two chests,
random battles, a mission with a boss, an own figure, its world map place,
and "open after the end"), built for emulators from the European (BO5P)
and the American (BO5E) ROM, run in three emulators, one at a time
(`tools/emu/harness/`: small programs that drive each emulator's core with
the same step lists):

- **melonDS** (built from source, its JIT on, software renderer, FreeBIOS,
  direct boot): the accurate one, and the core of its Android port.
- **DeSmuME** (py-desmume, software renderer).
- **NooDS** (built from source, HLE BIOS, direct boot): lighter and less
  accurate, also on Android.

Results (✓ works; – not reached by the scripted run):

| Checked | melonDS EU | melonDS US | DeSmuME EU | DeSmuME US | NooDS EU | NooDS US |
|---|---|---|---|---|---|---|
| Town drawn with all textures; free texture memory 59 KB | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Free heap in the town (KB, melonDS, town entered through a door) | 828 | 828 | – | – | – | – |
| Music (sound channels busy) | ✓ | ✓ | not measured | not measured | ✓ | ✓ |
| People talk (the town's own text) | ✓ | ✓ | ✓ | ✓ (mission person) | ✓ | ✓ (mission person) |
| Mission person (boss) talks | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Shop opens | ✓ | ✓ (shop scene) | – | – | ✓ (shopkeeper's line) | ✓ (shopkeeper's line) |
| Random battle in the town, drawn | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Practice battle: menu, battle starts | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Practice battle won, party back at the keeper | ✓ | ✓ | ✓ | ✓ | – (still fighting) | – (still fighting) |
| Saving in the town, the save loads into the town | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |

Not reached by these runs: the chests, the boss battle itself.

After the end ("open after the end", a save after the credits, EU and US,
melonDS and DeSmuME): the way back from Yamata to the Lookout Cabin
(Konpa Ruins → Konpa Cave → Konpa Ruins on the Goma side → world map, Goma
cliffs → Lookout Cabin), the eclipse flags cleared when the world map
loads and staying clear after battles, Champa, Apollo Ascent and the
Iceberg Outpost without the purple veil, the Alchemy Forge in Passaj in
the same state as before.

### Compatibility (emulator build, both releases)

Versions: melonDS 068ef39 (git, 10 Dec 2026), DeSmuME through py-desmume
0.0.9, NooDS 4cb1439 (git, 9 Aug 2026). The NooDS runs are
`tools/emu/harness/matrix.py OUT noods` (the test project of
`../testprojekt.py`, built for emulators from BO5P and BO5E with Silver Dusk
0.2.13, "open after the end" on); the after-the-end steps start from a save
after the credits (in the epilogue Belinsk, area 424), also loaded on the US
ROM.

| Checked | melonDS EU | melonDS US | DeSmuME EU | DeSmuME US | NooDS EU | NooDS US |
|---|---|---|---|---|---|---|
| Boot, a save loads | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Town (own town, textures, music, people talk) | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Random battle | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| Saving in the town, loading it again | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| After the end: Belinsk's south gate → world map, no purple veil (0x33 clear, 0x711 set) | ✓ ¹ | ✓ ¹ | ✓ ¹ | ✓ ¹ | ✓ | ✓ |
| After the end: Konpa Cave (67) north through the old cave-in → Konpa Ruins, Goma side (45) | ✓ ¹ | ✓ ¹ | ✓ ¹ | ✓ ¹ | ✓ | ✓ |
| After the end: drift ice gone, the ship sails across drift_ice_d (100, −92) | ✓ ² | not run | not run | not run | ✓ | ✓ |
| Before the end (0x711 cleared): the floe is drawn and stops the ship | not run | not run | not run | not run | ✓ | ✓ |

¹ From the after-the-end tests of the Grave Eclipse work (a build of that
branch, with the same save): the way back from Yamata, Konpa Ruins 48 →
cave 67 → Konpa Ruins 45 → world map, and places without the veil.
² EU, by hand with the same steps: a random battle comes at sea first; after
it the ship sails on into the floe's place.

Nothing failed. In NooDS the ship coming from the north at x ≤ 100.6 stops
at z −101.3 on open sea, before the end as well as after it (the game's own
world map tiles, not the build's copies); a little further east it sails on.
melonDS does not stop there. Players on NooDS can steer around it.

NooDS is automated here like melonDS: `noods_run` (`tools/emu/harness/`)
drives its core without a window. The steps added for these checks:
`clrflag:HEX` (clear a story flag), `shipmode:N` (the party's ship mode,
4 = on the ship; the world map is then entered at a ship arrival such as 18),
`rd:ADDR:BYTES` (print memory).

### After the end: code and data

DraStic does not run every change to the game's code exactly as a DS does,
so the emulator build keeps code changes for "open after the end" as few
as possible. What it uses:

| Part | How | Emulator build |
|---|---|---|
| Grave Eclipse over (every place, battles, music) | one routine at the start of the world map clears flags 0x33, 0xb0a, 0x704; the game does the rest | code (one routine in overlay 3) |
| Konpa Cave: way north | exit row with flag 0x4711 | data |
| Konpa Cave: room as before the cave-in | flag reads wrapped | left out (the way works without it; the room looks the same) |
| Kaocho palace: barrier at the stairs | the 2nd read of 0x939 wrapped | code (the barrier is made by code) |
| Kaocho throne room door, guards, Lady Chalis | rows with flag 0x4711, people rows | data |
| Drift ice: the ship gets through | tiles without the floes, chosen by the tile loaders of overlay 0 | code (the collision is in the tiles at all times) |
| Belinsk after the final battle | rows and cells of the epilogue town; world row 0x4711 | data |
| Endless Wall in daylight | twin areas with daylight copies of the backdrop; exit and world rows 0x4711; ovl 0 tables (top map, encounter zone) | data |
| What people say | talk rows with flag 0x4711 | data |

Flags and places: [FLAGS_ECLIPSE_POSTGAME.md](FLAGS_ECLIPSE_POSTGAME.md).

How the runs get into the town: a save made in Patcher's Place is loaded
with the area number changed to the town's. The game then keeps the people
of Patcher's Place in the town (drawn wrongly, and differently in EU and
US), so every check of the town's own people first walks through a house
door and back out, which loads the town as the game does. After that the
town's people stand where the project puts them, with their own looks, the
same in EU and US (melonDS and NooDS checked).

## How to test on DraStic (checklist for testers)

DraStic cannot be run on a PC. On an Android phone with DraStic:

1. Apply `SilverDusk_EU_Emulator.xdelta` (or the US one) to your own
   unchanged ROM of the same version (Rom Patcher JS works on the phone).
2. In DraStic's options keep the defaults; if something looks wrong, note
   whether "High-resolution 3D" was on and try once with it off.
3. Start from a save (or a new game) and walk into the mod's town from the
   world map. Check: buildings, ground and people have their textures (no
   white or missing surfaces), nothing flickers, the music plays.
4. Talk to people; open the shop; open a chest; start the mission battle;
   walk around until a random battle comes.
5. At the training ground (after the basic training): the keeper's "Custom
   battle!" → a strength → a group → the battle starts, and after it the
   party stands in front of the keeper again.
6. Save in the town (menu → Travel Log → a slot → Yes), quit DraStic
   completely, start again, load: the party is in the town.
7. With a save after the end of the game: no purple veil on the world map,
   normal music and enemies, Belinsk can be left.
8. Report: phone model, Android version, DraStic version, EU or US, what you
   did and a screenshot of anything wrong.

---

## Deutsch (kurz)

Im Reiter **Projekt** unter **Zielsystem**: „Silver Dawn“ (Standard),
„Für Emulatoren / Handy“ oder „Beide“. Die Emulator-Fassung heißt
`SilverDusk_EU_Emulator.nds` / `.xdelta` (US genauso) und bleibt in den
Grenzen eines echten DS: keine Platzhalter-Texturen, jeder gebaute Ort wird
gegen Texturspeicher, Arbeitsspeicher, Figuren, Dreiecke und Codeplatz
gemessen, zu große Texturen werden dichter gepackt, und was trotzdem nicht
passt, nennt „Für Emulatoren prüfen“ mit dem Grund. Übungskämpfe beim Wärter:
Stärke und Gegnergruppe aus festen Gruppen des Spiels wählen; frei
zusammenstellen geht nur in Silver Dawn. Alles andere (Städte, Türen,
Gespräche, Läden, Truhen, Missionen, Bosse, Zufallskämpfe, eigene Figuren,
Weltkarte, „Nach dem Ende“) läuft auf Emulatoren genauso.

Getestet mit melonDS, DeSmuME und NooDS, EU und US (Tabelle „Compatibility“
oben): Start, Stadt, Kampf, Speichern und Laden, und nach dem Ende das
Südtor von Belinsk zur Weltkarte, der Weg durch die Konpa-Höhle und das
Treibeis. Nichts ist fehlgeschlagen.
