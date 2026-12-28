# Flags of the Grave Eclipse and after the end / Merker der Grabfinsternis und nach dem Ende

What the Grave Eclipse and the time after the end of Golden Sun: Dark Dawn
depend on, read from the European (BO5P) and the American (BO5E) ROM, and
how Silver Dusk's option "open after the end" (`nachEndeOffen`) handles it.
Ids, addresses and short descriptions only; no game text or data.
Machine-readable: [`flags_eclipse_postgame.json`](flags_eclipse_postgame.json)
(also lists every code read with its EU and US address, and every row).

How it was found: every call of the game's flag getter, setter and clearer
with a constant flag, in the ARM9 program and in all 366 overlays (ARM and
Thumb); every event row (exits, doors, talk, Psynergy, scripts), people row
and world map entrance row with a flag; the literal pools and tables that
hold the flag numbers. `TestEclipseInventory` (src/afterend_rom_test.go)
does the scan on a ROM and checks the restore; `tools/flags_inventory.py`
writes the JSON from the scans of both ROMs. EU and US give the same list
(the same overlays, areas and rows; only the RAM addresses of the program
and of overlays 0 and 3 differ).

Flag rules: flags are bits of the save's flag array. In a row the low 14
bits are the flag; with 0x4000 the row is used only while the flag is set,
without it only while the flag is clear (0xffff: always). Flag functions:
get / set / clear EU 0x200793c / 0x2007964 / 0x200797c, US 0x2007900 /
0x2007928 / 0x2007940.

## The eclipse after the end

The eclipse is three flags: **0x33** (the Ei-Jei towns' eclipse variants),
**0xb0a** (the eclipse has begun: veil, light, fog, music, shadow monsters,
drift ice) and **0x704** (eclipse music after a lost battle, set only while
0xb0a is set). In the original they stay set after the end.

With the option on, the world map's start routine clears all three when the
world map loads after the end (flag 0x711 set). From then on every place,
the battles and the music are as before the eclipse, because the game
itself reads the flags: no flag read is changed in code. The only other
eclipse change is the drift ice's collision, which is in the world map tiles
at all times: the tiles get copies without it, loaded after the end.
Belinsk's epilogue rows (0xce1) are checked before the eclipse rows, so the
epilogue town and castle stay as the ending leaves them.

Checked in melonDS (JIT) and DeSmuME, EU and US, with a save after the end:
Champa, Apollo Ascent and the Iceberg Outpost lose the purple veil (before:
purple), Konpa Ruins, Harapa, Passaj, Kaocho and Ayuthay stay as before
the eclipse, the three flags read 0 after the world map and stay 0 after
battles and area changes. With the option off the ROM is byte for byte the
same as before.

### The Endless Wall after the end

The Endless Wall (areas 366-368, bnri_wall_1-3) is only seen during the
eclipse, so its maps carry the eclipse in their own data: the panorama of
bnri_wall_3 (textures bg1a-bg2b, purple sky, purple lightning `bolt`) and
the cloud backdrop behind the tower windows of bnri_wall_2 (model
bnri_wall2_bg, purple vertex colours). bnri_wall_1's purple dome
(bnri_1_bg_a) is never in view. The light of all three follows 0xb0a
(area group 55 in ovl 0).

With the option, bnri_wall_2 and bnri_wall_3 get daylight twins after the
end (src/afterend_wall.go), all data:
- twin areas 457 (bnri_wall_2) and 460 (bnri_wall_3): spare test rows of
  the game, rows copied from 367/368 (same overlay, texts, area group) on
  spare map numbers 250 and 425, whose file tables point at the wall's
  files except a daylight copy of the model or textures (new files in
  `sd_nachende/`). Area 458 is not spare: the game loads it for every
  battle.
- every way in leads to the twin only after the end: a 0x4711 row before
  each exit of the three wall overlays into 367/368, and before the world
  map row of zone 117 into 368.
- the daylight: the sky is the game's own daylight sky of Belinsk
  (brfn_town_2_b `sky01`; its eclipse version `sky02` maps the vertex
  colours), the panorama's land earth and its sea blue, the lightning
  transparent. The ice is the eclipse's: after the end the sea is free of
  it. The floes (pale grey-blue patches on the sea in the eclipse picture,
  with their rims and shaded sides) take the open sea beside them, as a
  stamp of the same rows, so the waves and the shading by distance go on;
  pale patches held by the land (the rims of the coasts, the headland's
  shore) and the hills' shade become earth; a single sparkle of the sea
  stays. A floe is found by its pale colour of the sea's hue, also where it
  is common among the texels around (the big floes, whose shaded parts have
  the land's colours). The four pictures are worked on side by side, so
  nothing changes at their edges; their palettes are refined (k-means).
  The wall maps have no ice besides (no ice models or tiles in 457/460);
  the world map's drift ice is gone after the end (see 0xb0a).
- the top screen's map (an area-keyed table in ovl 0) and the encounter
  zone list (ovl 0) get the twins in places that change nothing else; the
  music comes from the area group (55: SEQ_KINPAKU3), which the twins keep.

Random battles: the wall is encounter zone 85, where none happen, during the
eclipse or after; the twins are in zone 85 too. The wall's code and rows
start no battle (ovl 248's request at 0x21ee1b4 is the updraft ride).
Checked in melonDS and DeSmuME, EU and US, normal and emulator build: the
route 366 → 457 → 460 → 457 → 366 through the exits, minutes of walking
in each twin without a battle, music 0x22 throughout. `TestWallAfterEnd`
checks the rows, files, exits, map table and zones on a ROM.

Not restored:
- ovl 0 holds eight tables of (flag, entry) pairs that include 0xb0a, 0x33
  and many story flags. They look like the Encyclopedia's text versions;
  with the flags clear an entry may show its earlier text.

### Flags

| Flag | Group | Set by | Checked by | What it changes | Before the eclipse | After the end with the option |
|---|---|---|---|---|---|---|
| `0x33` | eclipse | story (script), from the eclipse on; stays set after the end in the original | area code of Harapa, Passaj, Kaocho, Ayuthay, Barai Temple; ovl 0; world map rows (Harapa zone 58: 0x4033 -> area 71 hrpr_town_1c); event and people rows (Passaj, Ayuthay) | eclipse variants of the Ei-Jei towns, wounded instead of residents, eclipse lines, world map top screen shadow | clear | cleared when the world map loads after the end (world map start routine) |
| `0xb0a` | eclipse | story, from the start of the Grave Eclipse (no code or script sets it with a constant; the setter was not found) | 64 pieces of code (see code[]): area code of Konpa Ruins, Harapa, Passaj, Alchemy Forge, Kaocho, Ayuthay, Champa, Iceberg Outpost (ryu_isl), Harun Channel cave (irie_cave_ent), Endless Wall, Apollo Ascent, Belinsk; ovl 0 (shadow monsters, field music); world map ovl 3 (veil x3, drift ice objects); arm9 defeat routine; ovl 337 (music); event rows in Belinsk and Passaj | purple veil, light and fog; eclipse music; shadow monsters; damaged Kaocho gate; drift ice; exits that exist only during the eclipse (Belinsk) | clear | cleared when the world map loads after the end |
| `0x704` | eclipse | arm9 defeat routine (after a lost battle, only while 0xb0a is set and the area group is in the eclipse region) and the Harun Channel cave (ovl 200, only while 0xb0a is set); cleared by the defeat routine | ovl 337 (loaded at the address of ovl 0): picks music sequence 5 (eclipse) while set | eclipse music after a defeat | clear | cleared when the world map loads after the end |
| `0x711` | postgame | the end of the game (save after the credits) | world map rows (0x4711: Gaia Falls cave zone 52); Silver Dusk's after-the-end rows and code (0x4711 rows, ovl 3 start routine, ice tiles) | post-game places; marks 'after the end' | clear | set by the game |
| `0x712` | postgame | the end of the game | world map rows (0x4712: Burning Island zone 112) | post-game place | clear | set by the game |
| `0x713` | postgame | the end of the game | world map rows (0x4713: hksi_srin_1, zone 56) | post-game place | clear | set by the game |
| `0x710-0x713` | postgame | the end of the game | world map objects: bridge (place 45, zone 85), post-game caves (places 12, 16), Burning Island (place 72) | the post-game bridge and caves appear | hidden | set by the game |
| `0xce1` | postgame | the ending (Belinsk epilogue) | Belinsk rows (0x4ce1 first in brfn_ruin_1b1 exits -> area 424; castle ovl 133 table pick) | epilogue Belinsk (424/425) instead of the normal town | clear | kept: Belinsk stays as the ending leaves it |
| `0x4503` | postgame | - | epilogue Belinsk 424, type 2 row on cell 51 (farewell scene that ends the game) | leaving Belinsk ends the game | - | row replaced by the south gate exit to the world map (area 3, ent 95) |
| `0x9f3, 0xb08, 0xb09` | story | story | Belinsk world row (0x9f3 -> area 208 event town), castle exits and table pick | Belinsk story variants | - | unchanged; after the end the world row 0x4711 -> area 424 comes first |
| `0x9ff` | story | story | Belinsk opera (brfn_opr_2, type 2 script row) | opera closed | - | unchanged (closed, as in the epilogue) |
| `0x8a4, 0x8a5` | point of no return | story (cave-in in Konpa Cave) | area code of gnp_cave_b1f7 (ovl 56) | rock drops, way north cut; the cave north of it is one-way | clear | read as clear after the end (code wrap); north exit cell 100 -> area 45 ent 1 (row 0x4711 in front) |
| `0x939` | point of no return | story | Kaocho palace start routine (ovl 79, 2nd read): barrier at the stairs | throne room cut off | clear | read as clear after the end (code wrap) |
| `0x233` | point of no return | story | Kaocho palace door row (ccho_cas_1f1 cell 40) | throne room door shut | clear | door row with 0x4711 in front |
| `0x82f` | story | story (start of the game) | Goma cliffs (goma_gake_1 cell 100) and cabin (goma_room_1f1 cell 103): early cabin area 4 or later area 6 | which Lookout Cabin variant | - | unchanged; both variants are reachable |
| `0x8c0` | story | story | world map tile swap (7 tiles, green land and river south of Harapa/Ayuthay); Harapa world row 0x48c0 -> area 70 | the dry land turns green | - | unchanged (not an eclipse state) |
| `0x8f0` | story | story | Ayuthay world rows (0x08f0 -> area 119, 0x48f0 -> area 120) | Ayuthay entrance variant | - | unchanged |
| `0x8c2, 0x8c8` | side quest | Alchemy Forge in Passaj (story/side quest) | Passaj town exit cell 101 (crid_town_1/1a/1b): 0x48c2 -> area 98, 0x48c8 -> area 97, else 96 | the forge's state | - | unchanged (not touched by the restore) |
| `0x4b72, 0x4b77` | story | story | Oka Ruins world rows (zone 100) | ruins variants | - | unchanged |
| `0x706` | unknown | ovl 0, ovl 3; cleared by the defeat routine | ovl 337 music pick (sequence 2) | not an eclipse flag as far as seen | - | unchanged |
| `0x9` | engine | scripts | random encounters off while set | - | - | unchanged |

### Code that reads the eclipse flags

64 places, 207 calls ("get" = read; arm9 = the program;
areas: area number and map folder).

| Code | Areas | Calls |
|---|---|---|
| arm9 | – | clear 0x704, get 0xb0a |
| ovl 0 | – | get 0xb0a ×5, get 0x33 |
| ovl 3 | – | get 0xb0a ×4 |
| ovl 48 | 45 gnp_ruin_1, 46 gnp_ruin_2, 47 gnp_ruin_3, 48 gnp_ruin_4 | get 0xb0a |
| ovl 58 | 69 hrpr_town_1a, 72 hrpr_town_2a | get 0xb0a, get 0x33 |
| ovl 59 | 70 hrpr_town_1b, 73 hrpr_town_2b | get 0xb0a, get 0x33 |
| ovl 60 | 71 hrpr_town_1c, 74 hrpr_town_2c | get 0x33 ×6, get 0xb0a ×6 |
| ovl 61 | 75 hrpr_ph_1, 76 hrpr_ph_2, 77 hrpr_ph_3, 78 hrpr_ph_4 | get 0x33 ×10, get 0xb0a |
| ovl 62 | 79 crid_road_1, 80 crid_road_1f1, 81 crid_road_1f2, 82 crid_road_2f1, 83 crid_road_2f2, 84 crid_road_3f1, 85 crid_road_3, 86 crid_road_4_a | get 0xb0a ×4 |
| ovl 63 | 87 crid_road_4_b | get 0xb0a ×2 |
| ovl 64 | 88 crid_town_1, 89 crid_town_1a, 90 crid_town_1b | get 0x33 ×2, get 0xb0a ×2 |
| ovl 65 | 94 crid_town_2 | get 0xb0a ×2 |
| ovl 66 | 95 crid_town_2a | get 0xb0a ×3 |
| ovl 67 | 91 crid_room_1 | get 0x33 ×3, get 0xb0a ×2 |
| ovl 68 | 92 crid_room_2 | get 0x33 ×3, get 0xb0a ×2 |
| ovl 69 | 93 crid_room_3 | get 0x33 ×2, get 0xb0a ×2 |
| ovl 70 | 96 alcm_pod_a | get 0xb0a ×2 |
| ovl 73 | 97 alcm_pod_a | get 0x33 ×2, get 0xb0a ×2 |
| ovl 74 | 98 alcm_pod_a | get 0xb0a ×2 |
| ovl 75 | 99 world_iv | get 0xb0a |
| ovl 77 | 109 ccho_1, 110 ccho_2 | get 0x33 ×7, get 0xb0a ×4 |
| ovl 78 | 111 ccho_arm_tool, 112 ccho_eat_camp, 113 ccho_ph_l, 114 ccho_ph_r | get 0x33 ×10, get 0xb0a |
| ovl 79 | 115 ccho_cas_1f1, 116 ccho_cas_1f2, 117 ccho_cas_2f1 | get 0xb0a |
| ovl 80 | 118 ccho_3 | get 0xb0a |
| ovl 81 | 119 ayty_ent_a, 120 ayty_ent_b | get 0x33 ×8, get 0xb0a ×2 |
| ovl 82 | 121 ayty_1, 122 ayty_2 | get 0xb0a ×8, get 0x33 |
| ovl 83 | 123 ayty_2f1_a, 124 ayty_2f1_b | get 0xb0a |
| ovl 84 | 125 ayty_2f2_a, 126 ayty_2f2_b | get 0xb0a |
| ovl 85 | 129 ayty_4f2 | get 0xb0a ×7 |
| ovl 86 | 130 ayty_center_a, 132 ayty_center_b | get 0x33 ×2, get 0xb0a |
| ovl 87 | 127 ayty_3f1, 128 ayty_4f1, 131 ayty_1f1_a, 133 ayty_1f1_b | get 0x33 ×8, get 0xb0a |
| ovl 88 | 134 ayty_1b1 | get 0x33 ×2, get 0xb0a |
| ovl 89 | 135 ayty_ivnt_1 | get 0xb0a |
| ovl 90 | 136 ayty_ivnt_2 | get 0xb0a |
| ovl 91 | 137 alcm_wel_fla, 138 alcm_wel_1f2 | get 0x33 ×2, get 0xb0a |
| ovl 92 | 139 ayty_secret | get 0xb0a |
| ovl 93 | 140 barai_1f1, 141 barai_1b1, 142 barai_1b2, 143 barai_1b3, 144 barai_1b4, 145 barai_1f2 | get 0x33 ×2 |
| ovl 127 | 206 brfn_town_1_a | get 0xb0a ×3 |
| ovl 128 | 207 brfn_town_1_b | get 0xb0a ×4 |
| ovl 129 | 208 brfn_town_1_iv | get 0xb0a |
| ovl 130 | 209 brfn_town_2_a | get 0xb0a ×2 |
| ovl 131 | 210 brfn_town_2_b | get 0xb0a ×6 |
| ovl 132 | 211 brfn_town_3_a | get 0xb0a ×6 |
| ovl 133 | 212 brfn_cas_1f1 | get 0xb0a ×2 |
| ovl 134 | 213 brfn_cas_2f1 | get 0xb0a ×2 |
| ovl 135 | 214 brfn_cas_2f2 | get 0xb0a |
| ovl 136 | 215 brfn_opr_1 | get 0xb0a |
| ovl 137 | 216 brfn_opr_2 | get 0xb0a |
| ovl 138 | 217 brfn_opr_3 | get 0xb0a |
| ovl 139 | 218 brfn_ph_1 | get 0xb0a ×2 |
| ovl 140 | 219 brfn_ph_2 | get 0xb0a |
| ovl 141 | 220 brfn_ph_3 | get 0xb0a ×2 |
| ovl 176 | 271 brfn_ruin_1b1 | get 0xb0a |
| ovl 200 | 301 irie_cave_ent | get 0xb0a, set 0x704 |
| ovl 226 | 337 ryu_isl | get 0xb0a |
| ovl 231 | 343 cmpa_1 | get 0xb0a ×3 |
| ovl 232 | 344 cmpa_room_1f1 | get 0xb0a |
| ovl 233 | 345 cmpa_room_2f1 | get 0xb0a |
| ovl 234 | 346 cmpa_room_3f1 | get 0xb0a |
| ovl 235 | 347 cmpa_room_4f1 | get 0xb0a |
| ovl 236 | 348 cmpa_cave_sec | get 0xb0a |
| ovl 248 | 368 bnri_wall_3 | get 0xb0a |
| ovl 249 | 369 apl_s_01, 370 apl_s_02, 371 apl_s_03, 372 apl_s_04 | get 0xb0a ×4 |
| ovl 337 | – | get 0xb0a, get 0x704 |

### Rows with eclipse flags

127 rows (events, people, world map entrances); full list in the JSON. In short:
- World map: Harapa (zone 58) `0x4033` → area 71 (eclipse town), Belinsk
  (zone 95) `0xb0a` / `0x4b0a` → areas 206 / 207 (after the end a `0x4711`
  row to the epilogue town 424 comes first).
- Passaj (crid_road_1, crid_room_2/3) and Ayuthay (ayty_1, ayty_2f2_a):
  people shown only outside the eclipse (`0x33`, `0xb0a`) or only during it
  (`0x4033`).
- Ayuthay and the Alchemy Well: Mind Read and talk rows only during the
  eclipse (`0x4033`).
- Belinsk (brfn_town_2_b, brfn_ph_1-3, brfn_opr_1, brfn_ruin_1b1): exits,
  search and Psynergy rows only during the eclipse (`0x4b0a`); every such
  exit has another row for the same cell (checked by the test), so nobody
  is shut in.
- Ayuthay entrance (ayty_ent_a) and Belinsk town 1a: scripts that run only
  outside the eclipse; neither area is reached after the end (the world
  rows pick ayty_ent_b and the epilogue town).

## Nebenaufgaben / side quests

The restore clears only 0x33, 0xb0a and 0x704; no side-quest flag is
touched. A side quest can only change where its rows or code depend on the
eclipse flags.

| Side quest | Flags | Areas | Eclipse | After the end |
|---|---|---|---|---|
| Alchemy Forge (Passaj) | 0x8c2, 0x8c8 | 88-90 crid_town_1*; 96-98 alcm_pod_a | the forge areas (ovl 70, 73, 74) read 0x33/0xb0a for light and people; the state itself is in 0x8c2/0x8c8 | state kept; the town's door leads to the same forge variant (area 97 with the test save) on main and with the restore, EU and US (melonDS) |
| Elegant Bag (Te Rya) | – | 188 trya_vlg; 189-190 trya_ph_1/2 (ovl 117, 118) | none: Te Rya's code and rows read no eclipse flag; the overlays are unchanged by the build | unaffected by construction; not played through (no save at that step) |
| Interactions only during the eclipse | 0x4033, 0x4b0a rows | Ayuthay (ayty_2f1_a talk 474/475, Mind Read rows in ayty_center_a, ayty_3f1, ayty_1b1, alcm_wel_fla); Belinsk (brfn_town_2_b search/Psynergy rows, brfn_ph_1-3) | these rows are only active while the flag is set | they go away with the eclipse (the 0x4033 ones already in main, where 0x33 was cleared); the Belinsk areas are not reached after the end (the world row leads to the epilogue town); no exit exists only during the eclipse (checked by TestEclipseInventory) |
| Interactions only outside the eclipse | 0x33, 0xb0a rows | Passaj road and rooms, Ayuthay people; Ayuthay entrance scripts (ayty_ent_a 119, not reached after the end: the world row picks area 120); Belinsk town 1a script (area 206, not reached after the end) | inactive during the eclipse | active again: the people and lines from before the eclipse |

Not checked one by one: side quests whose areas read no eclipse flag (they
cannot change), and the Djinn side quest in Passaj after the eclipse (no
save at that step).

## Points of no return and the route back

After the end the only cut in the original is the Konpa Cave (0x8a4/0x8a5;
north of gnp_cave_b1f7 the cave is one way). With the option the north exit
of gnp_cave_b1f7 leads to Konpa Ruins on the Goma side (area 45). From there
the way back to the start (world map → Carver's Camp → Goma Highlands Road
→ Goma cliffs → Lookout Cabin) is the game's own and has no flag. Tested in
melonDS and DeSmuME, EU and US: Konpa Ruins (48) → cave (67) → Konpa Ruins
Goma side (45) → world map, and Goma cliffs (10) → Lookout Cabin (6).
