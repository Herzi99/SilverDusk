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
