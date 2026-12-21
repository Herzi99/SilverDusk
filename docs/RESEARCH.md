# Dark Dawn format notes (EU ROM BO5P, checked in DeSmuME)

## Text
`data/msg/*.datN`: EU numbering 2=de 3=fr 4=it 6=en 7=es; .dat1/.dat5 are stubs.
Each map has its own text file `data/msg/msg_<map>.datN`.

## Field map folder `mapdata/flmap/<map>/`
| file | content |
|---|---|
| .nsbmd/.nsbtx | model 0 = terrain (split into nodes = culling chunks), further models = objects (door, ladder, house…) |
| .col | collision, see colfile.go (triangles 52 B, AABB, wall edges 44 B, two kept sections) |
| .nbb | culling box per model node: u32 5, u32 count, 28 B each: s16 min offset xyz + s16 size xyz (1/128), fx32 centre, u32 ? |
| .inst | object placements (inst.go) |
| _hit_N.col | collision of moving objects (other layout) |

Model and collision share world coordinates (scale 1). Terrain vertices: VTX16 × posScale (16).
Geometry added to a node must lie inside that node's .nbb box or the game culls it.

## File lookup
No path strings in code. Overlay 0 has a 4897-word block (0xcdb8c–0xd2810) of file ids
in hash order (all map file types mixed) – probably name-hash → file id.

## Map logic (events)
297 overlays (ids 1–310) share the load address 0x021ee1a0: one per map/area.
While goma_room_ent is shown, overlay 4 (= 309) is loaded.
Layout of overlay 4: ~5.5 KB ARM code, then ~32 KB data, a little code at the end.
Data holds event motion names (`EVMOT_SPC1`), records with fx32 positions, and
0x20-byte blocks of type 0x1a pointing at functions in the overlay's code part.
=> trigger zones/objects are data; what happens is native code calling engine
functions. New events need generated ARM snippets that call those engine functions.

## Emulator
tools/emu: py-desmume under xvfb. Player position not found in RAM yet; the camera in
the opening scene looks along −z. Matthew stands at about (6..8, 3, −6.5) in goma_room_ent.

## World map `mapdata/wldmap/worldmap.narc`
- 16 × 12 tiles `wmXXx_ZZz.bin` (x 0–15, z 0–11), 48 units each, plus 7 special tiles at x=50, z 50–56.
- Each tile is a NARC: [0] collision in the .col layout (e.g. 251 tris, −24..24), BMA0, BMD0 (terrain), BTA0.
- Shared: worldtex.narc (textures), worldobject.narc (town/landmark models), worldInst.bin (placements).
- Encounters: wldmap/encdata.bin, encdataSea.bin ("WENC").
- The tiles cover more land than is playable (west and south-west continents are built but unreachable).
- Grid size is not a file-name string in code; tiles are probably addressed by index (x*12+z) with
  the dimensions as constants in code – growing the grid needs those constants patched.

## Player position (EU ROM, DeSmuME)
fx32 x, y, z at 0x021e68cc while walking in goma_room_ent (found by walking along the ledge).
tools/emu/run.py step `p` prints it. Used to check that Matthew climbs built stairs:
ledge y=3 → stairs → platform end x=21.3, y=4.5.

## Objects
- `.inst`: per object type: u32 type, u32 count, u32 name length, name, records (0x4c bytes:
  s32 index, u32 flag, fx32 x y z, fx32 scale x y z, s32 rotation (65536 = 360°), …), then 9 bytes:
  u32 model index (position in the map's model file − 1) and one byte each for the item index in
  .nsbca, .nsbma, .nsbta, .nsbtp, .nsbva (0xFF none). Checked on 4 maps.
- `mapdata/mdlr/release/<name>.mdlr` ("MDLR", name, sections ANMC = animation states,
  COLL = own collision e.g. pCube1.col, REND) is global and found by name. Types without an
  .mdlr (e.g. goma_house) are plain models whose collision is part of the map.
- In towns like ccho_1 the houses are part of the terrain model; objects are doors, gates, tables …
- MDL0/JNT0/VIS0/SRT0/… blocks: dict of u32 item offsets, items self-contained (nitroblock.go;
  all 1570 map model/animation files rebuild identically).

## Building maps (what the game accepts)
- Field overlays load at 0x21ee1a0 (EU) / 0x21ee000 (US). Area table in arm9 at +0x69df8 (EU) /
  +0x69d38 (US); US map file numbers are 13 lower, arm9 RAM variables 0xC0 lower. Map data is the
  same in both. maplayout.go finds all of this by structure.
- A map with a 4×4-compressed texture (fmt 5) and more than ~80 KB of textures hangs on the way
  to the world map; texprune.go turns such textures into small 8×8 ones.
- The model box must fit the map (an inherited ±20 box shows black areas): mapclear.go fitModelBox.
- Collision walls only block at the border of a floor: wall triangles that stand on a floor are
  walked on, edges inside a floor are ignored. So the floor under walls and buildings is removed
  and walls get their own edges. Collision edges must be sorted by triangle.
- Merging floor cells into big rectangles in the model makes T-junction cracks; only cells whose
  8 neighbours are flat at the same height are merged. Collision may be merged freely.
- Original towns are about 430–450 KB in all; Kalay is about 240–280 KB model, 105 KB textures,
  30 KB collision.

## People in towns
- ovl0 holds the character table: u16 file numbers (file id − 366) indexed by character number;
  entry 1–3 are Matthew, Karis, Tyrell. Townsfolk models are `flmodel/f_<town>_….narc`.
- An area overlay's getter (template literal at 0x12c) returns the people list: 24-byte rows
  (u32 character, u32 movement (0 stand, 2 wander, or a path pointer), fx32 x, y, z,
  u32 facing | flags), end 0xffff. Flag 0x2000000 lets Matthew talk from farther away (shops);
  the normal reach is 2.0, about where he bumps into a person.
- Talking: event row type 4, id = character, action 1, parameter 0x2000000|n = message n of the
  area's text file (area row "msg" = file number of the first of 8 language files, .dat … .dat7).
  Mind Read is type 0x100b06 with action 14.
- A text file's offset table ends with 0xffffffff; the game counts messages only up to there.
  Messages behind it are not shown, and a file without the end marker crashes the game.

## Events and flags (for missions)
- Event rows (16 bytes): u32 type, u16 id, u16 flag, u16 facing, u16 action, u32 param.
  - flag: 0xffff none; the row is active only while the flag is clear; with bit 0x4000 only while
    it is set (so two rows can give one person a text before and after something happened).
  - facing: 0xffff any, else the direction Matthew must face (shop counters use 0x8000).
  - Types seen: 4 talk (id = character, or an actor slot below 100), 6 Psynergy on something
    (psy in bits 8–15, 0xb Mind Read, 6 Move, 2 Growth …), 9 exit cell, 3 search/touch, 2, 5, 13.
  - Actions: 1 message (0x2000000|n), 2 call overlay code (param = address), 3 overlay script
    number, 9 warp (area | entrance<<16), 14 Mind Read message.
- Getter functions of an overlay (vtable of 40 functions at its end, index 5 entrances, 6 people,
  7 events) may return different tables depending on story progress.
- Flags: 8192 bits. arm9 functions (EU / US): get 0x200793c / 0x2007900, set 0x2007964 / 0x2007928,
  clear 0x200797c / 0x2007940. Code and event rows of Dark Dawn use flags up to about 0xe01;
  0x1000 and above are never referenced directly.
- World map entrance rows have the same flag rule (0x4000 = needs the flag). The post-game places
  (caves, Burning Island) need flags 0x711–0x713, read by the world map overlay.

## Missions (event callbacks, battles, rewards)
Addresses EU / US.
- Event action 2 calls `param` with `blx` from the event thread (ovl0 0x2147900 / 0x2147834):
  r0 = the row's id, the field object stays in r6. The thread may wait inside the callback.
- Messages from code: ovl0 0x2161984 / 0x21618b8 (field, id, 0x2000000|n, 0, [sp] 0), the
  routine of action 1; it returns when the text is closed. Action 1 also sets flag 0x400+slot.
- Battles: ovl0 Thumb 0x2167494 / 0x21673c8 (field, group, mode, win area|entrance<<16,
  [sp] loss area|entrance<<16). It is a warp to the battle area 458 with the group as entrance
  and the two places to come back to (save +0x2c10 and +0x2c14). Mode 2 (as story bosses): a lost
  battle goes to the loss place with 1 HP instead of the last sanctum. Random encounters use the
  request routine 0x21673b8 / 0x21672ec (type 10, group) instead, which loses to the sanctum.
- Save block: arm9 0x2003fc4 / 0x2003f88 returns it (EU 0x207b204). +0x2c00 current area,
  +0x2c02 entrance, +0x2be8 coins (u32), +0xda Matthew's 15 item slots (u16: item | 0x200
  equipped | (count−1)<<11); the next character follows 0x15e bytes later. Items with flag 0x10
  in the item table stack up to 30.
- The area template's start routine (ovl20 vtable slot at file 0x3f8, 0x21ee2f0 / 0x21ee150) is
  called on every load with (this, field); a replacement can check the entrance (win return) and
  set flags.
- Flag 9 switches random encounters off. Save games set flags in 0x1400–0x1bff and from 0x1e00
  on (no direct constants in the code); 0x1000–0x13ff and 0x1c00–0x1dff stay clear even after the
  end, so missions use 0x1000–0x13ff. Flags 0x711–0x713 are set in a save after the end of the
  game and clear before it.

## World map bridges
- Dark Dawn's bridges are the world object `bridge` (5.66 long along x, deck 2.4 wide), placed with
  rot (0, ry, 0) and scale x 0.4–0.8; ry 0x4000 lays the model's x along world z. The deck is
  flat at the instance height; its collision is two type-8 triangles over the river (type 6).
- Collision triangle types (by shape): 1–4, 8, 9, 11, 19 walkable ground; 5 steep slope, 6 river
  bank, 7 sea, 13 sea floor, 15 cliff, 0 wall, 18 deep.
- New bridges (bridge.go): squeeze the non-walkable triangles under the deck into the deck
  rectangle as type 8, cut the walls inside it and add side walls for every deck triangle.
  Tested EU and US: walking across, side walls hold.

## More town slots
- Unused test areas with their own area overlay: 463 (ovl 308), 462 (307), 461 (305), 448 (306);
  area 449 (normally ovl 304 like the battle test areas) works with ovl 303. Areas 450–456 share
  ovl 304: they get a new overlay (ids after the last one, the overlay table moves to the end of
  the ROM); tested EU and US. Area 460 stays black.
- Unused test maps (no area row): sato_test 412, move_test 368, lift_test 394, chara_test 158,
  ray01_test 84 and more (chilled, catch, checker, spiral, burst, spin, press, horie001).
  release_test (425), burst_test, spin_test, goma_day_ent, goma_day_1f1, goma_day_2f1,
  alcm_wel_flb and ug_tower_t stay black when loaded as a town (reason unknown); the twelve slots
  use sato, move, lift, ray01, chara, chilled, catch, checker, spiral, press, goma_day_1, horie001.
- New world map places: Matthew must arrive outside every place's trigger box (half size 3),
  else he walks straight into it (or into a neighbour).

## Missions in Dark Dawn's own places (ddplaces.go)
- Area overlays have a table of 40 functions (found as 40 code pointers in a row); 2 start
  routine, 5 entrances, 6 people, 7 events. The getters return one of a few fixed tables (by map
  number, entrance or story progress); their literal pools name all of them.
- Original talk rows name a person by character number or by actor slot (8 + index).
- The build writes new event tables (own talk rows first), swaps the getter for a stub that maps
  old tables to new ones, and the callbacks run the person's first matching original row through
  the event routine (EU 0x2147900, US 0x2147834: (field, row)) when no mission step is open.
  Tested in Tinker's place (area 438) and Harapa (area 69, after the end of the game), EU and US.
- Matthew's actor: ovl0 EU 0x21462c8 / US 0x21461fc; position at +0x5c, facing at +0x112.
  Battle return entrances get this position when the battle starts.
- Area overlays (with bss) must end before 0x21f78c0 (EU; shop overlays load there).
- Movement of Dark Dawn's own people: the u32 at +4 of each people row (0 stands, 2 walks around,
  else a script pointer) can simply be rewritten; tested in Harapa (EU and US, after the end of
  the game; on the first visit a cutscene holds everyone still). US field object pointer: 0x207923c.
- New people in Dark Dawn's places: extended copies of the people tables whose rows stand on the
  area's map (floor found in its collision), the people getter (function 6) swapped for a stub.
  Characters from other places load fine. Tested in Harapa, EU and US.
- Test harness note: a save state keeps the overlay table of the ROM it was made with; an overlay
  that grew then gets overwritten by the heap. Boot the patched ROM with the save instead.

## World map collision: spatial index (wmindex.go)
After the edges of a world tile's collision: u32 0, u32 np, np points (3 x fx32), u32 size, then a
tree of size bytes. Node: u32 count, box (min xyz, max xyz, fx32), u32 a, u32 b; a=b=1: inner node,
its two children follow; a=b=0: leaf, count triangle numbers follow. Leaves are cells of the tile
(6 x 6 and so on); a triangle is listed in every cell it touches; an inner node's count is the
number of different triangles below it. More data follows the tree. Ten tiles have other data
before the tree (word 0 is 1 or 2, byte data of odd length, so the tree is unaligned); the tree is
found by its size word. All 199 tiles (EU and US) read and rewrite byte for byte. With the index,
bridges get their own deck triangles (type 8), so the deck has no gaps whatever lies under it;
cliff and slope triangles reaching up to within 1 of the deck still block, so they are laid onto
the deck. Tested on two rivers (one on an odd tile): Matthew walks from bank to bank, the side
walls hold.

## Points of no return after the end (afterend.go)
- Konpa Cave, room gnp_cave_b1f7 (area 67, ovl 56): the object `gnp_fall_rock` is dropped by the
  area code when flag 0x8a5 is set (0x8a4: the cave-in has started). Wrapping those flag checks
  as "get(f) && !get(0x711)" shows the room as before the cave-in after the end; the rock hangs
  and the north exit (cell 100) can be reached. Tested EU and US with a save after the end.
- North of it the cave can only be passed going south (pillar pit in b1f6 = area 66, vine ledges
  in b1f5), so after the end cell 100 leads to Konpa Ruins on the Goma side (area 45, entrance 1)
  through a row with flag 0x4711 in front of the original one (the first active row wins).
- Checked with a save after the end, no change needed: Te Rya (zone 0x62), Belinsk Castle and
  the Belinsk Opera House can be entered. The Goma Range (Patcher's Place, Carver's Camp, Konpa
  Gate) has no coast; Konpa Cave is its only way in from the rest of the world.
- World map entrance rows: 20 bytes (u16 zone, u16 flag, u16 facing, …, u16 area, u16 entrance),
  zone = worldInst index + 40.
- Grave Eclipse state of the Ei-Jei region: flag 0x33 (set from the eclipse on, also after the
  end). Area code of Harapa (ovl 58–61), Passaj, Kaocho (77–80), Ayuthay (81–93) and the world
  map's entrance rows (Harapa 1c = eclipse variant) check it. After the end the world map
  overlay's start routine (function 2) clears it when 0x711 is set: Harapa shows variant 1b
  (light, flowers), Ayuthay its residents instead of the wounded, the world map's top screen
  loses the eclipse shadow. The residents then say their lines from before the eclipse.
- Flag 0xb0a (the eclipse has begun) lays the purple veil (fog/light setting in the area code)
  over the Ei-Jei region, picks the damaged gate in Kaocho and keeps its people in the palace.
  After the end the area code of overlays 48 and 58–92 reads it as clear (flagwrap.go wraps every
  flag-getter call whose argument is 0xb0a, ARM and Thumb). Belinsk and the world map keep it
  (the risen tower stays). Tested EU and US: Kaocho light, repaired, people in the streets.
- People after the end (moddata/nachende_texte.json, map folder → character → text): a talk row
  with flag 0x4711 goes in front of each plain talk row (action 1) of that person; keys with "!"
  also go in front of scripted rows; keys with "+" add a talk row for a person who has none
  (Kaocho's throne room). The project field
  `nachEndeTexte` changes or removes single texts. Tested EU: Kaocho townsfolk and guards.
- Kaocho Palace after the end: with 0xb0a read as clear the palace door in ccho_2 is open and
  guarded (in the original after the end: veil, door "firmly shut"). Throne room after the end:
  the door row (cell 40 in ccho_cas_1f1) gets a 0x711 row before it; the two guards 434/435
  vanish (a people row carries a flag in its upper 16 bits; 0x711 there = shown only while
  0x711 is clear; the getter, vtable slot 6, returns copied tables after the end); the start
  routine's barrier at the stair foot (ovl 79: if get(0x939) → fn 0x21ee1a0(data 0x21ee87c, 1),
  a hit box at x −0.5, z −2.75) is skipped with the 2nd 0x939 check wrapped. Upstairs Lady Jass
  (Chalis, char 109) is gone; King Uwon (114), Minister Kan-Shuku (124) and the scribe (169) get
  talk rows. Tested EU (walked up, talked); US builds.
- Area overlays with Thumb code: their function table holds odd pointers; findFuncTable now also
  takes those and skips runs of data pointers (needs ≥30 of 40 entries pointing at code).

## Place names and story versions of areas (namen.go)
- The game names an area after an entry of msg_scenename through a table of 167 rows of 12
  bytes right in front of the area table (EU arm9 +0x69624, US +0x69564): s16 area or area
  group, s16 entrance (-1 any, 8000: the key is the area group, u16 +8 of the area row), a
  word, u32 entry − 1. arm9 0x200a9ac (EU) takes the first row that matches (also used for
  the save menu). Some names are working titles (5 "Haidhia landscape" = the picture book,
  57 "East Morugoru sea", 83 "Endroll" = areas 429–436 of the credits, 110–114 test areas).
  The game's names differ from the folder prefixes in places: goma_road_3–5 are Carver's
  Lumberyard, wdmn_valy Carver's Camp, et_1–4 the Mercury/Venus/Jupiter/Mars Areas,
  hrpr_town_2* Harapa Ruins, urgo_dock_1 Port Rago Canal, crma_frst_8/9 Kolima Junction,
  brfn_ruin_7b3 Alchemy Dynamo, brfn_ruin_1f*/top Luna Tower, oha_ruin_3b5–7 Harun Channel,
  ryu_* Iceberg Outpost, tepe_ruin_4b3/4b4 Lonely Island Ruins.
- An area row's text file number + 366 is the file id of its msg file; the names tell the
  developers' versions: msg_goma_start_1 (area 6), msg_*_e3 (areas 438–447: the E3 demo),
  msg_test (459–463), msg_alcm_pod_a/b/c (96–98).
- Story versions are picked by the world map's entrance rows, the area overlays' exit rows
  (flag with 0x4000: while set, without: while clear; first active row wins) and the
  scripts' warp command 0x5c (0, area, entrance); scripts set flags with 0x5f (0, flag).
  Found this way (EU and US alike): Belinsk 206/209 before the eclipse, 207/210 once 0xb0a
  (set by 210's scene) / 0xb08 (set by the Alchemy Dynamo's scene) are set, 208 the arrival
  while 0x9f3 is clear, 424–427 after 0xce1 (set by area 389 after the last battle); Harapa
  a/b/c by 0x8c0 (Passaj's first cloud flight) and 0x33/0x8d0; Passaj 88/89 and the climb's
  4_a/4_b by 0x8c0; Ayuthay's _a/_b by 0x8f0 (the Alchemy Well reversed); the Alchemy Forge
  96/97/98 by 0x8c8/0x8c2; the Lookout Cabin 4/6 by 0x82f (set at the Goma Plateau's cliff).
  Border Town's "ym" maps are a dream ("Wake up from this dream?"), not the eclipse. The
  table areaStates in namen.go names every version.

## Music
- The area code starts background music with arm9 "play music" (EU 0x2003598: r0 = sequence number
  in data/sound/test_data.sdat, r1 = 0x80, r2 = r3 = 0, [sp] = 0). The sequence names come from the
  archive's SYMB block (85 pieces, SEQ_MURA1 = 22 village, SEQ_KAOCHO = 21 …). Kaocho's palace plays
  21, or 26 (cursed town) while flag 0xb0a is set.
- The town template (ovl 20) plays 0x11 (flag 0x827 set) or 0x10 (SEQ_AYAKASHI1, the cave piece of
  Yamata's caves) unless flag 0x17 is set. Built towns replace both (file offsets 0x190, 0x1a4) with
  the plan's `musik`, default 22. Tested EU: the chosen piece starts when the town loads.

## Buildings cut out of towns
- Dark Dawn's towns are built for a fixed camera from the south: a house has its front, but back
  walls are left out and side walls are missing where a neighbour stood. Turned, the open sides
  face the camera (walls hanging in the air). Catalogue pieces cut from a town therefore keep
  facing south (kBuild.turn false; only palms and torches turn); the builder shows a hint instead
  of the turn slider and straightens old projects.
- houseclose.go (off; HOUSEWALLS=1 / Close) tried to close houses: footprint = convex hull of the
  main wall's ground points, wall pieces of that material outside it dropped, missing sides given
  a wall with the main wall's material. Results were uneven (diagonal parapets of Harapa's terraces
  stay, some roofs get cut), so it is not used.
- Fountains: the plan's `brunnen` is Ayuthay's octagonal basin from ayty_center_a (textures
  water_ref, ayty_hunsui01, ayty_wall05 around (0.5, 4.0, 4.4), radius 1.6), scaled to the
  fountain's radius, with a blocking square; the ground stays flat (the old raised disc:
  OLDFOUNTAIN=1). The spout object ayty_fountain imports without its look (a white block), so it
  is left out. Kolima's draw well (crma_vlg_1, textures well*, rope) is the catalogue piece
  `ziehbrunnen`.

## Doors of built towns (tueren.go)
- A Dark Dawn town's exit cells are not in its overlay (the cell getter, vtable slot 0, returns
  nothing) nor in the collision attributes; the engine writes the touched cell's id into the
  field object (+0x12dc, +0x12de = -1) and looks up the type 9 row (ovl0 0x2147e84 EU). A warp
  request is the same pair with +0x12de = entrance.
- Current area and entrance: u16 pair at EU 0x207de04 / US 0x207dd44 (= the struct returned at
  save()+0x20, +0xf8); after loading a save it holds the saved place.
- Door data of the catalogue houses were measured with tools/doorsurvey.py (warp to the
  entrance in front of a door, walk into it, record the interior; walk out, record the way
  back). Harapa (hrpr_town_1a): hausA 75/1, hausB 76/2, hausC 75/4, hausD 76/3, hausF 76/1,
  hausG 77/1; the interiors lead back to Harapa 69/70/71 (story state) at the same entrance.
- Built town: the door gets exit cells (template cells, kind 0x901) leading to interior
  entrance 0x100+id, and an entrance 200+k in front of it; the floor from the door to the
  entrance is kept (terrain cells are centred on whole numbers, exit cells on halves).
- Interior overlay: entrance getter (slot 5) returns tables with rows 0x100+id (copies of the
  door's entrance row); events getter (slot 7): entrance >= 0x100 stores id in the flag byte
  0x1df8–0x1dff, an original town entrance clears it; while it is set, copies of the event
  tables with the way out pointing at the built town are returned. The built town's start
  routine clears the byte. Tested EU (all seven doors of the Kalay test, a real Harapa house
  afterwards still leads to Harapa) and US (also during the eclipse: Harapa 71).

## Party following Matthew (followers.go, tools/follow/follow.c)
- Party order: bytes at EU 0x207ddf2 / US 0x207dd32 (current area/entrance − 0x12), 0xff ends;
  the first four are the front row (the leader may be someone other than Matthew).
- Actor lookup (EU 0x2146468 / US 0x214639c): 0..7 party slots (table at the function's
  literal +0x78), 8..31 townspeople slots (literal +0x7c). "The player" (EU 0x21462c8) is the
  leader's slot, falling back to Matthew, so a companion must not stay in a party slot: the
  follower code moves the new actors into free townspeople slots.
- People routine (Thumb, EU 0x214c5c9 / US 0x214c4fd): (field, rows, 0) puts the people of a
  24-byte row table into the area; a party character (0..7) lands in its party slot.
- Actor: +0x5c position (collision, shadow), +0x40 drawn position, +0x112 facing, +0x164
  animation player, +0x1e8 / +0x1f8 animation list and count (12-byte entries; the first
  word points at u16 length, +4 name). EU 0x210f600 / US 0x210f540 (anim player, index, 1, 1)
  plays one; the player's own update picks STAND / WALK / RUN by name the same way.
- Area overlay function 3 runs every (logic) frame; the follower code wraps it in every area
  overlay: first frame (and whenever an actor slot no longer holds a follower) the front row
  without Matthew is put in, then every frame they walk Matthew's trail (a point every 0.375,
  five points apart) with WALK while moving and STAND after stopping. Built with clang for
  ARMv5TE (no data outside its context). Tested EU and US: Harapa, Kaocho palace, Konpa cave,
  Ayuthay, a built town, opening the menu.
- World map (ovl 3, same function table): companions spawn but only their shadows are drawn
  (their actors lack what the world map gives the leader, e.g. +0x184/+0x18c stay empty;
  copying +0x110, +0x70, +0x1dc, +0x200.. from the leader does not help). Changing the leader
  there hands control to a companion (the game's player is the leader's slot), so the world
  map is left out; the new leader comes with the next area. The trail now starts behind the
  character (companions spawned on top of it held it in place on the world map).

## Main character by the party order (followers.go, mode bit 1)
- The field character is a saved value: save+0x2bec (u16, EU 0x207ddf0 / US 0x207dd30, right
  before the party order); "the player" is lookup(that) (EU 0x21462e8 reads it; flag 0x2f makes
  it 5 for a story part). With 1 Karis walks the field, with 2 Tyrell; the character is made
  when an area loads (also on the world map) and uses its own animations.
- The area routine compares it with the first of the party order every frame (after the end
  or always, by option). When they differ it sets the value, keeps the character's place in
  story flags 0x1d80-0x1df7 (struct here; word aligned, an unaligned word write on the ARM9
  scrambles it) and asks for a warp to the same area, entrance 0x1f0 (field+0x12dc/+0x12de).
  The entrance getter (slot 5) then returns a table with just that entrance at the kept place
  (camera of the table's first entrance). So the order in the game's menu picks the main
  character at once, with a short fade; the companions line up behind it. Companions stay in
  their party slots (the game's "player" is the leader's slot). Tested EU and US.

## World map veil after the end
- ovl 3 reads 0xb0a four times: the 1st, 2nd and 4th make the purple veil (light and fog over
  the eclipse region, e.g. the snow around Te Rya looks lavender), the 3rd hides world objects
  0x42-0x47 (drift_ice_a..f) while the flag is clear. After the end the veil checks read as
  clear (get && !0x711), the drift ice stays as it is. Tested EU: Te Rya region white again.

## Houses of all towns (bauset.go, moddata/bauset.json)
- tools/doorsurvey.py walked every entrance of 30 town maps (263; EU, save after the end):
  warp in, walk away from the facing into the door, record the interior; walk out again,
  record the way back. A house door: the way back leads to the same town (any story variant
  of its map) at the same entrance.
- The house around a door (bauset_gen_test.go): the town model's top height on a 0.5 grid;
  the house is the connected area behind the door where the model reaches 1.8 above the
  entrance's floor (the collision does not work: canals and terraces join everything).
  Towns built as one block (Ayuthay's palace complex, Belinsk's ring of houses) give few or
  no single houses; cut pieces would have open sides, so they are left out. Several doors of
  one building: the first is kept.
- Cutting: flat triangles at the ground height are left out (the town's floor).
- Checked by eye (TestBausetSheet), 7 pieces marked off; 33 houses from 13 towns. Tested in
  a built town: five houses (Belinsk, Yamata, Tonfon, Kolima, Harun), all doors lead into
  their interiors and back to the same door.

## Harbors of built towns (harbor.go)
- World map ship mode: an arrival is "on the ship" only for ids 18, 101, 116, 200, 201, 500
  and the range 501..502 (several copies of the check in ovl 3, as "mvn r0, #0x1f4; add r0,
  rX, r0; cmp r0, #1" or "sub r0, rY, #0x1f8; ..."); the range is widened to 501..510 (the copy
  that tells 501 from 502 apart, "cmp r1", stays). Ids 505..510 serve built harbors.
- Docking: zone rows are checked by box and facing (the facing is the heading, Tonfon 0xc000
  = sailing west); on the ship (save+0x2c42 = 4) only zones 0x65, 0x67 (Tonfon) and 0x74 may
  dock ("cmp r7, #0x65; cmpne r7, #0x67; beq; cmp r7, #0x74; bne"); the last test now jumps to
  added code that also accepts the harbor zones. Docking stores the ship's place in the save
  and warps to the row's area and entrance. A row facing "any" must come after the ship row.
- A harbor: a world place leading to a town entrance marked Schiff, or the town's own place
  when the town has a ship entrance and piers (catalogue "hafen"). The sea side is found in the
  world collision (types 7, 13, 18 without walkable ground over them, 16 directions). The
  zone gets a ship row (box 8, heading to the land) before its own rows, a ship arrival lies
  2*8+4 out on the sea side, and the town an exit one cell behind the ship entrance (not on
  the arrival cell, or it sails off at once). Tested EU: sail to Kalay's pier, into the town
  at the pier, back onto the pier, on the ship again, dock again.

## Shops in built towns (shops.go)
- A shopkeeper's talk row has action 3: param = script number, which the area overlay's
  function table slot 11 turns into a script address (Harapa: cmp r1,#n / ldreq r0,=script).
- Scripts are 32-byte commands (u32 opcode, seven u32 args), end 0xffffffff. 0x52 (0, shop,
  character, 0, 1) opens shop 0..35 with that merchant; the shop brings its own greeting.
  Harapa's scripts start with 0x49 (0, 0, 0xb), which is not a message.
- Stock: overlay 332, one 66-byte record per shop from 0x35e8 (EU): u16 kind, the goods, and
  further back the rare goods that appear after selling (artifacts).
- A built town's merchant gets script number 0xa0+k; the new getter answers those and calls the
  template's own one for everything else. Tested EU and US (Harapa's weapon shop in Kalay).

## The party on the world map (followers.go, tools/follow)
- Spawned people do exist on the world map, but only the leader is drawn: the actor's draw
  routine (vtable slot 5, EU 0x211722c) queues the body (slot 6) only while byte +0x220 is set,
  and the people's models come without textures (material texImageParam unbound).
- EU 0x210fca0 / US 0x210fbe0 (holder = actor + 0x164) loads a model's textures into VRAM and
  binds them (holder +0xbc = loaded; returns 0 when there is no room). On the world map the game
  calls it for the leader only; follow.c calls it for each companion and sets +0x220.
- On the ship (save+0x2c42 = party order + 0x54 == 4) the companions are not spawned, or are
  hidden under the ship (+0x220 = 0); there VRAM is too short for them anyway.
- Overlay 3 has room up to FieldBase+0x9720 (the shop overlay loads there). The follower
  context (1064 bytes) goes into the game's old entrance table (1500 bytes at 0x5f64 EU),
  free once the table moved behind the overlay; harbors rebuild moved tables in place.
  Tested EU and US: walking, turning, ship. Not tested: a battle on the world map.

## World map tiles (wmtiles.go)
- worldmap.narc: members 0..191 = tiles wmXXx_ZZz (index x*12+z, 16 x 12), 192..198 =
  alternative versions of seven middle tiles (wm50x_5Nz, states after events), then
  worldInst.bin, worldobject.narc, worldtex.narc. The game reads tiles by member index from
  the card as the camera moves (no names in the code).
- Tile x covers world X x*48-384 .. x*48-336, tile z world Z z*48-288 .. z*48-240. The model
  is in tile coordinates, the collision (inner file 0) in world coordinates.
- Free tiles: the ice in the north-east (x 12..15, z 0..2, 2 triangles of type 13 each) and the
  deep sea in the south-east. A copy of an open sea tile (11,6) moved to (14,1) is sailable in
  the game (EU), the ice around it stops the ship like a coast.

## Generated tiles and sea links (wmgen.go, sealinks.go)
- A tile narc holds: collision, (BMA0), BMD0, BTA0. The model has no textures of its own:
  materials bind by name to worldtex.narc (shared by all tiles). Generated tiles start from
  the open sea tile (11,6) (water, its animations) and get terrain from terrain.go in tile
  mode (MapModel.tileTex): materials copied from Dark Dawn's tiles (tuti01 sand,
  jimen_grass, jukan_tink forest, yama01 rock, clif, shoal01a shallows).
- Collision: u32 n, 52-byte triangles (verts world, normal, u16 type), bbox in TILE
  coordinates, list 1 of 44-byte edges (walls for walkers; Dark Dawn hangs them on the
  steep triangles, edges on the walkable ones work too), the index tree, and behind it
  list 2: walls for the ship on the sea triangles (type 7). Edges on the tile border are left
  out (the neighbour goes on). Types: 2 ground, 5 steep, 6 bank, 7 sea, 13 sea floor (ice
  plains), 15 cliff, 18 deep.
- Arrivals and the camera take the height of the zone's place: invisible places (a
  sliver of the bridge model) lie 1 under the surface, not deep.
- Transitions: places A and B on the sea with ship rows (heading away from the open sea)
  to area 3 and the other end's ship arrival (511..). Sailing into one fades and comes out
  at the other. Tested EU both ways.
- Landing places: a ship zone off the beach leads to an arrival on foot (600..); docking
  there must end the ship mode (save+0x2c42 = 0), which a town's arrival does for harbors;
  without it the world map docks again forever. A small zone at the water line leads back
  to a ship arrival. Tested EU: dock, ashore, back aboard, sail.

## Weltkarte: größeres Raster (West- und Südöffnung)

Das Originalraster hat 16×12 Kacheln (worldmap.narc Glieder 0..191 = x*12+z). Silver Dusk erweitert es auf 32×24: 16 neue Spalten im Westen (x −16..−1) und 12 neue Reihen im Süden (z 12..23). Die Karte ist damit doppelt so breit und doppelt so hoch; der Osten und Norden bleiben, wie sie sind. (`wmWest`, `wmEast`, `wmSouth` in wmgrid.go; das Raster darf auch unsymmetrisch wachsen.)

- **Archiv:** alle neuen Glieder (erst die neuen Spalten mit allen Reihen, dann die Südreihen unter den alten Spalten, `wmMember`) werden *vor* den letzten drei Dateien (worldInst, worldobject, worldtex) eingefügt, weil das Spiel diese vom Ende her zählt. Neue Glieder beginnen ab 199. Unbemalte Kacheln sind alle dieselbe Eiskachel (15,0); `narcBuildNamed` speichert gleiche Dateien nur einmal. Ihre Kollision liegt bei (15,0), also nicht unter ihnen: das Schiff kommt auf unbemalte Kacheln nicht hinauf (getestet), sie bilden den Rand der Welt.
- **ovl0:** Breite `mov r1,#0x10` → 32, Höhe `mov r2,#0xc` → 24, Kachelursprung `sub ip,r5,#0x168000` → (360+48·16)<<12, Spaltenprüfung für Kachel (6,8) `cmp r1,#6` → 22, in der Kachel-unter-Position-Rechnung `mov r0,#0xc` → 24 und `add r0,r0,#0x66` → (8+16)·24+6, Nachbargrenze `cmp sb,#0xc0` → 768. Werte, die nicht in einen Befehl passen (Ursprung, Index), springen mit `b` (nicht `bl`: lr ist in der Ursprungsfunktion belegt) in eine kleine Routine in ovl3 und mit `b` zurück. Die Nachbartabelle (0x21dcb0c) prüft nur z±1 und hängt nicht vom Raster ab.
- **Orte zu Kacheln:** Beim Laden ordnet ovl0 (0x30c58ff.) jedem Ort der Weltkarte (worldInst, Datensatz 0x54 Byte, Kachel bei +0x4c) seine Kachel zu: x/48·12 + z/48 + (w/2)·h + h/2. Die 12 wird zu H, die Mitte zu (8+W)·H+6 (zwei Befehle statt `mul`/`add`). Ohne das sind Orte und Brücken auf neuen Kacheln unsichtbar, und sobald das Raster nicht mehr gleichmäßig wächst, auch die alten Orte.
- **Kampfgebiete:** Zufallskämpfe hängen an `mapdata/wldmap/encdata.bin` (zu Fuß) und `encdataSea.bin` (Schiff): "WENC", Größe, Breite, Höhe, dann ein Byte (Gebiet) je 4×4-Feld, original 192×144 um den Ursprung. Das Spiel liest Breite und Höhe aus dem Kopf (Speicher nach Größe), sucht aber Spalte x/4+w/2 und Reihe z/4+h/2 (ovl0, `asr r4,r0,#1` / `asr r0,r1,#1` nach `add r0,r2,r2,lsr #31`). Silver Dusk baut beide Karten über das ganze Raster (384×288), kopiert die alten hinein und setzt die Mitte mit `mov r4,#288` / `mov r0,#72` auf die Zelle des alten Ursprungs. Jede gemalte Kachel bekommt ein Gebiet für Land und eins für See (`kampfLand`, `kampfMeer`, 0 = keine Kämpfe); unbemalte neue Kacheln haben keine. Getestet EU/US: Kampf (Harpyie, Gebiet 7) auf einer Westinsel; die alte Karte verhält sich am Start wie das Original.
- **Rand und Untiefen:** Unbemalte neue Kacheln teilen sich eine Kachel offenes Meer (gebaut wie eine bemalte, Kollision weit außerhalb der Welt), so dass das Schiff am Rand stoppt und man dort Meer statt Eis sieht. Untiefen nutzen das Material `shoal01a` aus Kachel 0: Polygon-ID 1, Alpha 29, Bit 14 (Tiefentest „gleich“) – ein Abziehbild, das nur dort zeichnet, wo schon eine Fläche in gleicher Tiefe liegt. Es muss daher genau auf der Meeresoberfläche (Höhe 0) liegen; schwebt es darüber, erscheint es grau und deckend. Silver Dusk setzt seine Alpha auf 10 (eigenes Material, `terrSpec.Alpha`).
- **Gelände der gemalten Kacheln:** Höhen liegen an den Feldecken und laufen dazwischen linear (keine Terrassen); Gras liegt bei 0,8+Stufe·0,9. Sonst sind die Stufen für die Gruppe zu hoch.
- **Lader:** Die zwei Ladestellen (`mov r0,#0xc` + `mla`) springen in Routinen in ovl3, die x auf die alte Zählung zurückrechnen (damit die Kachelwechsel bei Flag 0x8c0 weiter passen) und für neue Spalten und Südreihen die neuen Glieder liefern.
- **ovl3 Kamera:** Die Kamerabox (`mov r1,#0x168000` x max, `sub r0,r2,#0x190000` x min, `mov r0,#0x120000` z max) wird auf x −(360+48·16)..360 und z bis 288+48·12 geweitet.
- Das Kachel-Struct-Array (0xb4 je Kachel) wird dynamisch nach w*h angelegt (768 Kacheln laufen). Die 192×144-Gebietskarte (0x213cbdc) bleibt unverändert; neue Kacheln erscheinen nicht auf der Karte im oberen Bildschirm.
- Getestet EU und US: alte Karte unverändert; Anlegen und Laufen auf Inseln am äußersten Westrand (−14,6) und im tiefen Süden (5,21).

### Speicher und Freigabe der Kacheln (Einfrieren mit großem Raster)
- Die Weltkarte nutzt den Heap (NNS-ExpHeap „EXPH“, EU bei 0x2203000, Freiliste +0x24). Pro Rasterkachel legt das Spiel einen Eintrag von 0xb4 Bytes an (Liste bei Manager+0x2d34), dazu die zwei Kampfgebiets-Karten (1 Byte je 4×4-Feld, Breite×12 mal Höhe×12).
- Das Entladen der Nachbarkacheln (ovl0, EU 0x213a3cc: `cmp r1, r6; cmpne r1, #0xc0; bge`) überspringt Kacheln ab Nummer 192. Mit dem größeren Raster wurde darum nie entladen, der Heap lief voll, `alloc` lieferte 0 und der Baumleser (0x21347b0) schrieb nach 0x0, also in den ITCM-Spiegel. Danach sprang das Spiel in überschriebenen Code (0x1ff8000) und hing.
- Behoben: Stelle „unload“ in wmgrid.go auf Breite×Höhe gestellt. Das Raster wird pro Projekt so klein wie möglich gewählt, und die Kachelzahl muss in ein ARM-Immediate passen (sonst ein paar Reihen oder Spalten mehr). Bei mehr als 240 Kacheln haben die Kampfkarten 8×8-Felder (Teiler 0x4000 → 0x8000 in der Abfrage).

## Höhlen und Ruinen (gebaute Gebiete)

- **Gebietsart** (`Plan.Art`, artstyle.go): „hoehle“ nimmt Boden und Wände aus `goma_cave` (d_yuka01/02, d_kabe02, d_kabe01_a), „ruine“ aus `hrpr_ruin_1` (hr_floor_a, hr_jimen, hr_wall_g, hrp_rwall03b …). Die Dreiecke werden nach Texturname und Ausrichtung gesucht; Höhlen werden mit `terrSpec.Dim` (0,62) dunkler.
- **Zufallskämpfe** (`Plan.Kampf`, areaenc.go): Das Spiel legt die aktuelle Kampfzone in Spielstand +0x2c5c ab (aus der Gebietsliste vor den Kampftabellen in ovl0, Zone-Marker 0x80000000|Code, danach die Gebiete). In Gebieten aus der Stadtvorlage wird aber nie gewürfelt – weder Zone, Gebietsart (Zeile +10 = 2) noch Flag 9 ändern das, und die Anfrage-Routine für Zufallskämpfe (Typ 10) startet dort nichts. Deshalb würfelt die Bildroutine des Gebiets (Funktionstabelle Platz 3, Datei 0x3fc) selbst: sie summiert Matthews Wege (Sprünge über 4 Einheiten zählen nicht), nach einer zufälligen Strecke (Mittel 1200/Rate Einheiten) zieht sie eine Gruppe aus 32 nach den Gewichten der ersten Tabelle der Zone verteilten Plätzen, setzt Eingang 251 auf Matthews Stelle und ruft den Kampf wie die Missionen (Modus 0: verloren → Heiligtum). Das Feld kommt aus 0x20792fc (EU) / 0x207923c (US), nicht aus r1. Getestet EU/US: Kampf in einer Höhle, nach dem Sieg steht die Gruppe wieder dort.
- Mehrere Räume oder Etagen: über Ausgänge zwischen gebauten Gebieten (wie bei Städten).
- **Objekte für Höhlen und Ruinen** (kalay2.go `kB`, `art`): Tropfsteine (`syounyuuseki`) und Leuchtpilze (`kinoko_a`) aus `goma_cave`, Baumwurzeln (`kym_nekko01`) und Holztreppe (`wood_kaidan`) aus `kym_cave_1`, Säulen (`hr_pilr`, `hrp_pillar02`) aus `hrpr_ruin_1`. Die Trümmer (`hr_fall_rock`) wirken herausgelöst wie eine schwebende Platte und sind nicht dabei.
- **Karte im oberen Bildschirm:** `data/mapbook/tizu_<Kartenordner>.bin` (lz40, 256×192 Farbindizes, 0 = durchsichtig, Palette `tizupalet.bin`) über dem Pergament. Maßstab und Lage sind je Karte verschieden (Tabelle noch nicht gefunden). Die Stadt-Plätze nutzen Testordner ohne eigene Datei; das Spiel zeigt dann die zuletzt geladene Karte (im Test Tonfon). Neue Dateien im Ordner würden die Dateinummern danach verschieben, die das Spiel fest verwendet.
- **Untersuchung Oberkarte (Stand):** Die Oberkarte hängt am **Kartenordner** des Gebiets, nicht an der Gebietsnummer. Beweis: Stock-Area 462 (Ordner `goma_room_ent`, hat tizu) zeigt ihre Karte; die gebaute Area 462 (Ordner `move_test`, keine tizu, über `townSlots` in stadtplan.go) zeigt die Weltkarte. Das Feld `grp` (Gebietszeile u16@8, vom Bau auf 11 gesetzt, `setAreaRow` in build_all.go) steuert die Karte **nicht**: ein Testbau mit grp=49 (Champa) zeigte weiter die Weltkarte. Keiner der zwölf `townSlots`-Ordner (sato_test, move_test, lift_test, ray01_test, chara_test, chilled_test, catch_test, checker_test, spiral_test, press_test, goma_day_1, horie001) hat eine tizu – deshalb zeigen alle gebauten Gebiete die Weltkarte.
- **Dateisystem:** Die mapbook-Dateien liegen in `data/mapbook/` (fids 2546–3020). Die Feldkarten (`mapdata/flmap/…`) haben fids 6561–9946, also **hinter** mapbook. Eine tizu in den mapbook-Ordner einzufügen verschiebt daher die flmap-fids, die Silver Dusk über die `.col`-Tabelle (`v+mapFileFidBase`) referenziert – das bricht die Kartenzuordnung. `nds_add.go` fügt Dateien nur als neue Top-Level-Ordner ans Ende an (keine fid-Verschiebung), aber dann stimmt der Pfad `data/mapbook/tizu_…` nicht. Es gibt eine `filenames.bin` (fid 366): Index→Voll-Pfad aller Dateien; tizu-Indizes 2218–2646. „tizu"/„mapbook" kommen als String nur in FNT und filenames.bin vor, nirgends im (komprimierten) Code – der Dateiname wird zur Laufzeit byte-weise gebaut. **Offen:** ob das Spiel die tizu per FNT-Pfad oder per filenames.bin-Index lädt (entscheidet, ob ein ans Ende angehängter tizu-Eintrag über filenames.bin genügt), und die Maßstabs-/Lage-Quelle. Beides steckt im komprimierten Karten-Overlay und braucht Disassemblierung.
- **filenames.bin ist fid-parallel (2026-12-10, verifiziert):** `fid − filenames.bin-Index = 366` gilt **exakt und konsistent** für alle geprüften Dateien (filenames.bin selbst idx 0/fid 366; `tizu_alcm_pod_a.bin` idx 2218/fid 2584; `brfn_town_3_a.col` idx 7143/fid 7509). filenames.bin ist also eine flache, null-getrennte Pfadliste in genau der fid-Reihenfolge (Eintrag N ↔ fid N+366), 13238 Einträge, davon 428 tizu. Zusammen mit dem byte-weisen Pfadbau heißt das: das Spiel löst Pfade sehr wahrscheinlich per **String-Suche in filenames.bin → Index → fid (= Index+366)** auf (sonst bräuchte es weder den byte-weisen Pfad noch die flache String-Liste). Die FNT ist zwar vollständig vorhanden (nds.go parst 13237 Namen), aber eine Baum-Suche per Pfad ist unwahrscheinlicher als die flache Liste.
- **Folge – Lösungsweg ohne fid-Verschiebung:** tizu ans **Ende** der Datei-Fids hängen (neuer fid = alt_max+1) und den Pfad `data/mapbook/tizu_<Kartenordner>.bin` ans **Ende** von filenames.bin (neuer Index = fid−366). Weil beide am Ende und damit parallel bleiben, findet das Spiel den gebauten Pfad und lädt die angehängte tizu – ohne dass bestehende fids/flmap-Referenzen sich verschieben. Das umgeht das `nds_add.go`-Problem (Top-Level-Anhängen) komplett, weil der *physische* Pfad egal ist: entscheidend ist nur der String in filenames.bin + die fid-Parallelität.
- **Noch offen / als Nächstes (braucht Gerät zum Testen):**
  1. **Bestätigen**, dass das Spiel wirklich filenames.bin durchsucht (nicht die FNT). Sauberster Test: eine echte tizu + filenames.bin-Eintrag für einen `townSlots`-Ordner (z.B. `tizu_move_test.bin`) anhängen, bauen, Gebiet betreten – erscheint die Minimap/der Name? Alternativ die Open-by-Name-Routine im Karten-Overlay disassemblieren (strcmp-Schleife über den filenames.bin-Blob im RAM).
  2. **Maßstab/Lage** der tizu (Tabelle noch nicht gefunden) – steuert, wie die 256×192-Grafik auf die Karte gelegt wird.
  3. **Pro-Slot vs. pro-Stadt:** Die 12 `townSlots`-Ordner werden von mehreren Städten geteilt; eine tizu pro Slot behebt schon den falschen Namen, aber eine *passende* Minimap je Stadt bräuchte eigene Ordner/tizu je Stadt.

## Rätsel-Objekte (Stand der Untersuchung)

- Rätsel-Objekte sind Objekttypen der `.inst`-Liste (z. B. `rock_move`, `rock_lift`, `crash_pillar`, `tuta_grow_4up`, Schalter, Truhen). Modell, Texturen und Animationen liegen in der Karte, Verhalten und Kollision in der globalen `mapdata/mdlr/release/<name>.mdlr`.
- raetsel.go kopiert sie in gebaute Gebiete (objimport.go) und schreibt sie in die Objektliste. Getestet EU: Die Objekte stehen auf dem Boden und blockieren den Weg.
- Psynergy im Emulator: L/R sind Kurzbefehle (im Testspielstand L = Move, R = Grip). Das Ziel wählt der Stift (`emu.input.touch_set_pos`). Move auf den kopierten `rock_move` greift noch nicht: Das Gebiet muss das Objekt wohl selbst als Ziel anmelden (Ereigniszeilen oder Code im Gebiet). Die Testräume (`move_test` …) haben eigene Overlays mit Code statt der Vorlagentabellen.
- Truhen und Schalter tragen keinen Inhalt im Objekt; das läuft über Ereigniszeilen mit der Objektnummer.
- **Drehung in `.inst`:** Ein Datensatz hat die Drehungen um x, y, z bei 0x20, 0x24, 0x28 (65536 = 360°); die Drehung auf dem Boden ist die um y bei 0x24 (Tonfons Schiff: 0x8000). `InstRec.RotY` liest/schreibt 0x20 (eigentlich x) – raetsel.go schreibt 0x24.
- **Truhen** (truhe.go): Die Truhen des Spiels sind ein eigenes System (Modell `flmodel/takarabako.narc`, Klasse mit vtable 0x21dcfcc EU), nicht in `.inst` und nicht in der Figurentabelle. Eine gebaute Truhe ist zweiteilig: ein Kartenobjekt mit dem Truhenmodell (aus dem Figurenarchiv in die Karte kopiert, mit seiner STAND-Animation, sonst stehen die Teile falsch) und eine unsichtbare Figur (freier Eintrag der Figurentabelle mit dem Truhenmodell – als Figur zeichnet es nur den Schatten), die beim Ansprechen den Inhalt einmal gibt (Merker) und danach „Die Truhe ist leer.“ sagt. Getestet EU/US.
- **Truhen und Rätsel-Objekte in Orten von Dark Dawn:** buildDDObjects legt sie wie in gebauten Gebieten in die Originalkarte (Objektliste, Modell) und hängt die Truhen-Figuren an die Figuren des Ortes (buildDDMissions). Getestet EU/US in Ayuthays Wald (Gebiet 16).
- **Ansprechen von Kartenobjekten:** Ereignisse vom Typ 4 (ansprechen), 3 (untersuchen) und 5 auf Objektnummer 0x28+Index lösen nichts aus (getestet an Fels und Truhe). Psynergy-Ereignisse (Typ 6, `psyRow`) zielen dagegen auf diese Nummern (quarryspec.go). Truhen bleiben deshalb Figuren (höchstens 80 Figuren und Truhen pro gebautem Gebiet, 64 je Ort von Dark Dawn).
- **Move für gebaute Gebiete** (raetsel.go): wie im Steinbruch je Fels `psyRow(1, 40+Index)` und eine Zeile Typ 5, dazu Bahnfelder (attr 0x201, id 0x1e000014) auf allen begehbaren Feldern gleicher Höhe im Umkreis von 5 Feldern; Felsen sitzen auf Feldmitten, das Modell kommt aus `goma_gake_3`. Im Emulator lässt sich Move per Stift nicht zuverlässig nachstellen (die Berührung lässt Matthew laufen); Test auf dem Gerät steht aus.
- Schalter/Sperren (schalter.go): Schalter = Modell hr_ruin_swith + unsichtbare Figur (chestChar) mitten auf der Platte (die Platte verdeckt ihren Schatten); Ansprechen setzt den Merker. Sperren (hr_ruin_door, rock_lift) sind Kartenobjekte 40+idx; die Bildroutine des Gebiets (Slot 0x3fc) fragt je Sperre FlagGet ab und schiebt sie per Lookup + setPos(obj+0x5c) 40 unter den Boden. Geprüft EU+US: Text, Tor weg, bleibt nach Wiederbetreten weg. Am Südrand reagierten Figuren nicht auf A, weil die Kamera zu früh anhielt (MaxZ = Rand − 11) und Matthew aus dem Bild lief; mit MaxZ = Rand − 5 geht es.
- **Zugangscode in der App** (applock.go): Testfassungen tragen gesalzene PBKDF2-Prüfwerte der Codes (applock.json, von builder/build.py, nicht in git). Bis ein gültiger Code eingegeben ist, beantwortet die App jede Seite mit der Code-Seite und jeden API-Aufruf mit 403; der Code wird in config.json gespeichert. Kommandozeilen-Werkzeuge sind in Testfassungen aus.
- **Psynergy in gebauten Gebieten** (raetsel.go, schalter.go): Psynergy-Nummern in Ereigniszeilen Typ 6 (Bits 8–15), aus den Originalgebieten: 1 Move (z. B. ayks_frst_4 rock_move), 3 Growth (tuta_grow_*), 14 Crush (crash_rock, hrp_crash …), 11 Mind Read. Lift gibt es in Dark Dawn nicht (rock_lift nur in der ungenutzten lift_test-Karte).
  - Move: psyRow(1) + Typ 5; im Emulator per L (Kurzbefehl), Fels antippen, loslassen, dann Steuerkreuz – der Fels gleitet.
  - Growth: psyRow(3, id, Merker, growCb) mit Tinks Ranken-Routine (Overlay 22, 0x21ee1b4: obj->vt[0x34](„GROW_UP_4GRID“, „ENG_LOOP1“), Ton, FlagSet). Kletterzellen wie im Steinbruch, je nach Drehung der Ranke; die Ranke steht an der Feldkante zur höheren Seite. Beim Betreten zeigt Tinks Startroutine eine gewachsene Ranke mit obj->vt[0x20](obj, „ENG_LOOP1“, 1); das macht jetzt unsere Bildroutine einmal pro Betreten.
  - Crush (Eoleo): psyRow(14, id, Merker, Rückruf FlagSet); die Säule verschwindet wie eine Sperre. Im Emulator: Menü X → A → Eoleo → Crush → Säule antippen, loslassen, noch einmal antippen.
  - Story-Merker liegen ab 0x207bd0c (EU; FlagGet: Byte Merker>>3, Bit Merker&7).
  - Geprüft EU und US.
- **Innenräume gebauter Türen** (tueren.go): Das Innenraum-Overlay bekommt eine Routine `upd`, die das Tür-Byte (Merker 0x1df8–0x1dff) nach dem Eingang setzt oder löscht; Ereignis-, Personen- (vt 6) und Startroutine (vt 2) fragen sie zuerst. Solange es gesetzt ist: keine Leute der Originalstadt (leere Personentabelle) und nach der eigenen Musik die der gebauten Stadt (PlayMusic 0x2003598 EU: r0 Stück, r1 0x80, r2 r3 0, [sp] 0). Geprüft EU: Palast von Ayuthay 4F über eine gebaute Tür leer, Musik 0x3a dann 0x16; über den Originaleingang mit Leuten und 0x3a. Der Ortsname oben kommt aus der Karte des oberen Bildschirms (mapbook) und bleibt der alte.
- **Liegendes Schiff an Anlegestellen (verworfen):** Ein eigener Weltkarten-Ort mit dem Schiffsmodell (f_ship00, STAND, Größe 0,1) und eine Routine in der Bildfunktion von ovl3 ließen sich zeigen und verstecken (Weg zu den Ort-Objekten: statischer Zeiger EU 0x2081c70 / US 0x2081bb0 → Verwalter +0x18, +0xd4 Anzahl, +0xd8 Feld à 0x64, Eintrag +0x40, Objekt +0x48, Position +0x5c). Verworfen: nicht nötig, und es lenkte vom eigentlichen Fehler ab (nächster Punkt).
- **Schiff erst mit Merker 0xb10 sichtbar (harbor.go `worldShipShow`):** Beim Laden der Weltkarte legt ovl3 das Schiff der Gruppe an und fragt `mov r0,#0xb10; bl FlagGet; cmp r0,#0; mov r0,r4; beq verstecken` (EU 0x21f2aa8). Ohne den Merker (das Schiff gehört noch nicht der Gruppe, also am Anfang des Spiels) bleibt es versteckt, auch wenn die Gruppe darauf fährt: man sah nur Wasser. Häfen und Anlegestellen lassen schon früh an Bord. Silver Dusk leitet den Aufruf in eigenen Code um, der auch Ja sagt, wenn der Schiffsmodus 4 ist (Partei+0x54) oder die Ankunft (Partei+0x14) eine Schiffsankunft ist (0x12, 0xc8, 0x65, 0x74, 500..560). Merker 0xb10 selbst wird nicht gesetzt; stattdessen setzt der Code beim ersten Segeln den eigenen Merker 0x1d7f (`shipUsedFlag`, mit dem Spiel gespeichert) und sagt danach auch zu Fuß Ja: dann legt das Spiel das Schiff an die gespeicherte Stelle (Partei+0x3e/+0x46), wie nach 0xb10. So liegt es an Anlegestellen und vor Häfen sichtbar da. Gefunden durch Vergleich der Merker eines frühen und eines späten Spielstands (FlagGet-Aufrufe beim Laden mitgeschrieben, dann einzeln gesetzt). Geprüft EU und US: Kalay-Steg, Anlegestelle (an Land mit liegendem Schiff, zurück an Bord), jeweils früher Spielstand ohne den Merker.
- **Eigene Innenräume** (artstyle.go „innen“, tueren.go `Own`): Ein Raum ist ein gebautes Gebiet mit Texturen aus tnfn_ph_1 (Tonfon) und dem Teppich aus wdmn_vlg_ph_1; Möbel sind Ausschnitte aus tnfn_ph_1 mit Texturfilter (kalay2.go). Eine Haustür mit `Innen` führt direkt zum Raumeingang; der Ausgang `tuer` führt vor die erste Haustür, die in den Raum führt (Eingang 200+k der Stadt). Ausgänge brauchen IDs ab 100 (kleinere gehören der Vorlage). Geprüft EU: Kalay → Raum → zurück vor die Tür.

## Truhen: offen nach dem Öffnen (truhe.go, schalter.go)

- Gelenkanimationen (J.AC) der Figurenmodelle spielen auf Kartenobjekten nicht, auch nicht
  über eine .mdlr (getestet: Datei geladen, vt[0x34] aufgerufen, keine Wirkung). Neue
  .mdlr-Dateien findet das Spiel ohnehin nicht (Namensliste filenames.bin).
- Lösung: eine zweite Truhe `takarabako_o` mit demselben Modell, in dem die letzte Drehung
  der OPEN-Animation (Pivot-Form aus der Tabelle bei J.AC+0xC) in den Knoten des Deckels
  (`joint2`) geschrieben ist (poseLast; Knotendaten: Flags, m00, T, R, S; Pivot-Bits 4–7,
  Vorzeichen 8–10 = Info-Bits 0–6 der Animation). Damit es vor die Zeichenbefehle passt,
  fällt eine winzige Verschiebung (−9/4096) weg.
- Die Bildroutine des Gebiets hält die offene Truhe 40 unter dem Boden, bis der Merker
  gesetzt ist; die geschlossene verschwindet dann wie eine Sperre. Ein Kartenobjekt, das
  schon unter dem Boden angelegt ist, kommt per setPos nicht wieder zum Vorschein – es muss
  am Boden angelegt und erst von der Routine abgesenkt werden.
- Getestet EU und US: Truhe öffnen, Inhalt, offen auch nach Wiederkommen. In Orten aus
  Dark Dawn (keine eigene Bildroutine) bleibt die Truhe nach dem Öffnen geschlossen.
- Hinweis: render.go deutet die Vorzeichen-Bits der Pivot-Form anders als NNS
  (0x200 = SIGN_REVC); die Vorschau zeigt den Deckel deshalb falsch herum.

- **Orte aus Dark Dawn** (ddplaces.go `buildDDBarriers`): dieselbe Bildroutine, gehängt an Funktion 3 der Funktionstabelle des Gebiets-Overlays (wie Vorlage-Slot 0x3fc). Weil ein Overlay mehrere Gebiete bedient, läuft sie nur, solange das aktuelle Gebiet (u16 bei Spielstand+0xf8, EU 0x207de04, US 0x207dd44) das richtige ist. Objektnummern über 215 kommen per ldr. Geprüft EU und US (ayks_frst_4, Gebiet 16): ohne Merker setPos geschlossen auf Boden, offen 40 darunter; mit Merker umgekehrt.

## Kollision kleiner Katalog-Objekte

- Gebaute Orte: Gebäude sperren über Löcher im Boden (`planTerr.blocked`, Bodenzellen mit Mitte auf ganzen Zahlen). Ein Loch von einer Zelle hält Matthew nicht auf (getestet: er läuft über die Stelle hinweg); erst 3×3 Zellen um den Stamm (halbe Größe mindestens 1,01) stoppen ihn, etwa am Rand der Krone. Geprüft EU (Tanne mit Schnee in Kalay).
- Orte aus Dark Dawn: Wände prüft das Spiel nur als Kantensätze an den Kanten von Bodendreiecken; eine Wand mitten auf einem Dreieck (`AddEdgeWall`, `AddWall`) hält Matthew nicht auf. Lösung (`ColFile.CutHole`, `ddObjectHoles`): das Rechteck des Objekts (Größe wie `kB.block`, mindestens 1×1) aus den Bodendreiecken ausschneiden – jedes geschnittene Dreieck wird in konvexe Stücke außerhalb zerlegt (vom Mittelpunkt aus aufgefächert, Ecken des Lochs als eigene Ecken, Windung, Attribut und Normale bleiben), alte Wände gehen auf die Stücke über, der neue Rand bekommt Kantensätze. Geprüft EU und US: Bett in hrpr_ph_1, Tanne in ayks_frst_4 (Matthew bleibt davor stehen). Gebäude mit Türen sind dort ebenfalls fest: Türen gibt es nur in gebauten Orten (Ausgänge im Overlay der Stadt).

## Boss battles (boss.go, boss_kampf.go)
Addresses EU (the US ones are found by the same byte patterns).
- Script command 0x5d (ovl0 0x2167076): (w1 0, group, win area, win entrance, loss area, loss entrance)
  calls the battle routine with mode 2, as the game's story bosses are started (e.g. ovl 99, Ice Queen,
  group 220). Before it the game's scripts often play a sound (0x62) and set flags.
- Enemy overlay 340 (0x2170ba0): 503 groups of 24 bytes at +0x386c (u32 layout: 0 random counts, 2 the
  slots in order, 3 around the middle as for bosses; five u32 slots enemy | min<<16 | max<<24, 11 empty),
  then 221 enemies of 88 bytes at +0x67ac (id, level +4, HP +6, PP +8, attack +10, defence +12, agility +14,
  coins +0x4e, item +0x50, its chance +0x52, experience +0x54). Groups 1–59 are the test lineups of the
  enemy families (kind 2), in no encounter table and no script; 500–502 belong to the training ground.
- The battle overlay is ovl 337 (in place of ovl 0, from 0x210a280). Its start 0x210eef4 (r7 = the
  battle, group at +0x2a0): music routine 0x210eb88 (group) called at 0x210ef1c and 0x210f17c, a list of the
  game's boss groups and their pieces, else the battle theme by story flags (0x704 → 5, 0x706 → 2, 0x30
  clear → 0, 0x32 → 0, else 1); its end 0x210ee7c plays r5 unless [0x2077528] is it. The background
  battle+0x2ac is the encounter zone (save+0x2c5c) mod 100, changed for some boss groups. 0x210f35c calls
  ovl 340's 0x21715a4 (battle, sp+0xb8, group), which copies each enemy's row into its fighter (coins
  +0x18a, item +0x18c, chance +0x18e, experience +0x190).
- A fighter that falls with an item drops it when (0x20000 >> chance) > a random u16 (battle+0x19954,
  r = r*0x10dcd+1, the high half), into the list of six at battle+0x19cd0 (full: the cheapest gives way);
  coins and experience add up at +0x19cc4 / +0x19cc8 (all cleared by 0x21113ec when the battle is made).
- After a win 0x2147194 (called once, 0x21470c4) plays the fanfare (piece 7), gives the coins, then the
  list's items, the most valuable first, with battle text 82 („X gefunden!“, „You got X.“) through the
  bag routine 0x20046cc; with a full bag the item goes to save+0x2c58 (the game asks later).
- save+0x2c52 is the battle's mode: 0 flee possible, a lost battle goes to the sanctum, a chance of a
  surprise attack; 1 and 2 no fleeing (0x2113318, used at 0x2143fa8), 2 a lost battle goes to the loss
  place with 1 HP (ovl 338 0x217b36c). The battle code resets it to 0 afterwards.
- ITCM: arm9's first autoload block (dest 0x1ff8000, 0x2d40 bytes, bss 0x20); the rest of the 32 KB is the
  SDK's ITCM arena, whose start (0x1ffad60) is one literal of arm9 (OS_GetArenaLo, 0x2054a14). Growing the
  block (the arm9 module parameters' autoload list moves back with it) and moving that literal behind new
  code keeps the game working; without moving it the game uses the space at once (it stopped at
  0x1ffad8c during the start).
- Fighters: the enemies' at 0x2160f34 (EU), 0x194 bytes each (name +0, HP +0x52, enemy +0x134); the
  party's statuses are in their characters of the save (save+0x28 + n*0x15c). Status byte +0x14d: the
  low three bits are the turns a fighter's Psynergy stays sealed (Bind sets 7, ovl 337 0x213f780; message
  155); 0x213ecd8 breaks the seal with message 181 through the message queue 0x2140148
  (battle+0x18ef0, 5, 0x1000000|181) and the fighter's name (…, 1, its place). One action of the battle
  is carried out by 0x213cfdc (battle), called once (0x2120900). An enemy row's byte +0x11 is its turns
  per round (0: it does nothing). A fighter's name comes from battle text 0x1000000|366 + enemy − 11
  through arm9 0x201e8d8 (text) and 0x2005874 (name).
- Battle models: no path strings, no file number or folder index table for the enemies' models was found
  in arm9, the overlays or the data files; the game finds its files through a name hash list (ovl0), whose
  hashes for the battle models are not known yet. A card-read trace of a battle (an emulator build logging
  each NitroFS read) shows the battle reading the FAT entry of the enemy's model/btlchr/en/<name>/<name>.cbarc
  straight after overlays 337/340; the reads run on the file thread, so the caller is not on its stack. The
  enemy number decides the model (models.go), so a different look is given by replacing the model file of an
  enemy the game does not use (boss_wirbel.go: the Psynergy vortex as enemy 198, rock_boss_r). models.go is
  wrong from about enemy 199 on: a trace of a battle with 198, 201, 205, 209 and 220 read rock_boss_r,
  spade2, heart2 and smballr (219 shows smballp, 220 smballr). A field model is much smaller than the battle's
  (kym_eh about 4 units across, a will-o'-wisp 20 high): its position scale (model info +8, applied by
  the node command POSSCALE 0x0b put first) makes it larger.
- Battle model (.cbarc, NARC, members LZ-compressed): member 0 a table (u32 count, u32 offset|type<<24:
  0 BMD0 with TEX0, 2 BTA0, 3 BVA0, 4 BMA0, 6 ?, 8 motions, 15 animation files), members 1.. one BCA0
  each with one JNT0 animation "00", "01", …. Motions: entries (u32 name length, u32 name offset from that
  word, u16 first, u16 last frame), u32 0, names (T_POSE, WAIT_L, ATTACK, ATTACK_K, CAST, CAST_L, DAMAGE,
  LOSE, DAMAGE_K, ALL). Animation files: entries (u32 2, u32 name offset, u16 first, u16 last frame), the
  file's JNT0 having last−first+1 frames. Battle JNT0 items are marked "J\1AC" (field: "J\0AC"); a field
  animation ("J\0AC") plays in battle too. A field JNT0 item: u16 frames, u16 joints, u32, u32 pivot and
  u32 basis table offsets, u16 joint offsets; per joint u16 flags (1 none; 2|4 no translation, 8<<k constant;
  0x40|0x80 no rotation, 0x100 constant index; 0x200|0x400 no scale, 0x800<<k constant (8 bytes)), u16;
  curves u32 info (first frame bits 0–15, last 16–27, bit 29 half width, bits 30–31 step shift: samples
  (last−first)>>shift, +1 if shift) and u32 data offset; rotation samples are u16 indexes (bit 15: pivot
  table, 6 bytes each; else basis table, 10 bytes). Checked against every joint animation of the places.
