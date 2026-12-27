# Writes docs/flags_eclipse_postgame.json: the story flags of the Grave
# Eclipse and of the time after the end of Dark Dawn, for EU (BO5P) and US
# (BO5E). The curated part is below; the list of every code read and every
# row of the eclipse flags comes from the ROMs:
#   cd src
#   ROM=eu.nds INVENTORY_OUT=/tmp/inv_eu.json go test -run EclipseInventory .
#   ROM=us.nds INVENTORY_OUT=/tmp/inv_us.json go test -run EclipseInventory .
#   python3 ../tools/flags_inventory.py /tmp/inv_eu.json /tmp/inv_us.json > ../docs/flags_eclipse_postgame.json
# Only ids, addresses and short descriptions: no game text or data.
import json, sys

FLAGS = [
 # flag, group, set by, checked by, what it changes, state before, after the end with "open after the end"
 ("0x33", "eclipse", "story (script), from the eclipse on; stays set after the end in the original",
  "area code of Harapa, Passaj, Kaocho, Ayuthay, Barai Temple; ovl 0; world map rows (Harapa zone 58: 0x4033 -> area 71 hrpr_town_1c); event and people rows (Passaj, Ayuthay)",
  "eclipse variants of the Ei-Jei towns, wounded instead of residents, eclipse lines, world map top screen shadow",
  "clear", "cleared when the world map loads after the end (world map start routine)"),
 ("0xb0a", "eclipse", "story, from the start of the Grave Eclipse (no code or script sets it with a constant; the setter was not found)",
  "64 pieces of code (see code[]): area code of Konpa Ruins, Harapa, Passaj, Alchemy Forge, Kaocho, Ayuthay, Champa, Iceberg Outpost (ryu_isl), Harun Channel cave (irie_cave_ent), Endless Wall, Apollo Ascent, Belinsk; ovl 0 (shadow monsters, field music); world map ovl 3 (veil x3, drift ice objects); arm9 defeat routine; ovl 337 (music); event rows in Belinsk and Passaj",
  "purple veil, light and fog; eclipse music; shadow monsters; damaged Kaocho gate; drift ice; exits that exist only during the eclipse (Belinsk)",
  "clear", "cleared when the world map loads after the end"),
 ("0x704", "eclipse", "arm9 defeat routine (after a lost battle, only while 0xb0a is set and the area group is in the eclipse region) and the Harun Channel cave (ovl 200, only while 0xb0a is set); cleared by the defeat routine",
  "ovl 337 (loaded at the address of ovl 0): picks music sequence 5 (eclipse) while set",
  "eclipse music after a defeat", "clear", "cleared when the world map loads after the end"),
 ("0x711", "postgame", "the end of the game (save after the credits)",
  "world map rows (0x4711: Gaia Falls cave zone 52); Silver Dusk's after-the-end rows and code (0x4711 rows, ovl 3 start routine, ice tiles)",
  "post-game places; marks 'after the end'", "clear", "set by the game"),
 ("0x712", "postgame", "the end of the game", "world map rows (0x4712: Burning Island zone 112)", "post-game place", "clear", "set by the game"),
 ("0x713", "postgame", "the end of the game", "world map rows (0x4713: hksi_srin_1, zone 56)", "post-game place", "clear", "set by the game"),
 ("0x710-0x713", "postgame", "the end of the game", "world map objects: bridge (place 45, zone 85), post-game caves (places 12, 16), Burning Island (place 72)", "the post-game bridge and caves appear", "hidden", "set by the game"),
 ("0xce1", "postgame", "the ending (Belinsk epilogue)", "Belinsk rows (0x4ce1 first in brfn_ruin_1b1 exits -> area 424; castle ovl 133 table pick)", "epilogue Belinsk (424/425) instead of the normal town", "clear", "kept: Belinsk stays as the ending leaves it"),
 ("0x4503", "postgame", "-", "epilogue Belinsk 424, type 2 row on cell 51 (farewell scene that ends the game)", "leaving Belinsk ends the game", "-", "row replaced by the south gate exit to the world map (area 3, ent 95)"),
 ("0x9f3, 0xb08, 0xb09", "story", "story", "Belinsk world row (0x9f3 -> area 208 event town), castle exits and table pick", "Belinsk story variants", "-", "unchanged; after the end the world row 0x4711 -> area 424 comes first"),
 ("0x9ff", "story", "story", "Belinsk opera (brfn_opr_2, type 2 script row)", "opera closed", "-", "unchanged (closed, as in the epilogue)"),
 ("0x8a4, 0x8a5", "point of no return", "story (cave-in in Konpa Cave)", "area code of gnp_cave_b1f7 (ovl 56)", "rock drops, way north cut; the cave north of it is one-way", "clear", "read as clear after the end (code wrap); north exit cell 100 -> area 45 ent 1 (row 0x4711 in front)"),
 ("0x939", "point of no return", "story", "Kaocho palace start routine (ovl 79, 2nd read): barrier at the stairs", "throne room cut off", "clear", "read as clear after the end (code wrap)"),
 ("0x233", "point of no return", "story", "Kaocho palace door row (ccho_cas_1f1 cell 40)", "throne room door shut", "clear", "door row with 0x4711 in front"),
 ("0x82f", "story", "story (start of the game)", "Goma cliffs (goma_gake_1 cell 100) and cabin (goma_room_1f1 cell 103): early cabin area 4 or later area 6", "which Lookout Cabin variant", "-", "unchanged; both variants are reachable"),
 ("0x8c0", "story", "story", "world map tile swap (7 tiles, green land and river south of Harapa/Ayuthay); Harapa world row 0x48c0 -> area 70", "the dry land turns green", "-", "unchanged (not an eclipse state)"),
 ("0x8f0", "story", "story", "Ayuthay world rows (0x08f0 -> area 119, 0x48f0 -> area 120)", "Ayuthay entrance variant", "-", "unchanged"),
 ("0x8c2, 0x8c8", "side quest", "Alchemy Forge in Passaj (story/side quest)", "Passaj town exit cell 101 (crid_town_1/1a/1b): 0x48c2 -> area 98, 0x48c8 -> area 97, else 96", "the forge's state", "-", "unchanged (not touched by the restore)"),
 ("0x4b72, 0x4b77", "story", "story", "Oka Ruins world rows (zone 100)", "ruins variants", "-", "unchanged"),
 ("0x706", "unknown", "ovl 0, ovl 3; cleared by the defeat routine", "ovl 337 music pick (sequence 2)", "not an eclipse flag as far as seen", "-", "unchanged"),
 ("0x9", "engine", "scripts", "random encounters off while set", "-", "-", "unchanged"),
]

SIDE = [
 {"name": "Alchemy Forge (Passaj)", "flags": ["0x8c2", "0x8c8"], "areas": ["88-90 crid_town_1*", "96-98 alcm_pod_a"],
  "eclipse": "the forge areas (ovl 70, 73, 74) read 0x33/0xb0a for light and people; the state itself is in 0x8c2/0x8c8",
  "after the end": "state kept; the town's door leads to the same forge variant (area 97 with the test save) on main and with the restore, EU and US (melonDS)"},
 {"name": "Elegant Bag (Te Rya)", "flags": [], "areas": ["188 trya_vlg", "189-190 trya_ph_1/2 (ovl 117, 118)"],
  "eclipse": "none: Te Rya's code and rows read no eclipse flag; the overlays are unchanged by the build",
  "after the end": "unaffected by construction; not played through (no save at that step)"},
 {"name": "Interactions only during the eclipse", "flags": ["0x4033", "0x4b0a rows"], "areas": ["Ayuthay (ayty_2f1_a talk 474/475, Mind Read rows in ayty_center_a, ayty_3f1, ayty_1b1, alcm_wel_fla)", "Belinsk (brfn_town_2_b search/Psynergy rows, brfn_ph_1-3)"],
  "eclipse": "these rows are only active while the flag is set",
  "after the end": "they go away with the eclipse (the 0x4033 ones already in main, where 0x33 was cleared); the Belinsk areas are not reached after the end (the world row leads to the epilogue town); no exit exists only during the eclipse (checked by TestEclipseInventory)"},
 {"name": "Interactions only outside the eclipse", "flags": ["0x33", "0xb0a rows"], "areas": ["Passaj road and rooms, Ayuthay people", "Ayuthay entrance scripts (ayty_ent_a 119, not reached after the end: the world row picks area 120)", "Belinsk town 1a script (area 206, not reached after the end)"],
  "eclipse": "inactive during the eclipse",
  "after the end": "active again: the people and lines from before the eclipse"},
]

def main():
    eu, us = (json.load(open(p)) for p in sys.argv[1:3])
    assert eu["rows"] == us["rows"], "rows differ between EU and US"
    code = []
    for a, b in zip(eu["code"], us["code"]):
        assert (a["where"], a["op"], a["flag"]) == (b["where"], b["op"], b["flag"])
        e = {"where": a["where"], "op": a["op"], "flag": a["flag"], "addr_eu": a["addr"], "addr_us": b["addr"]}
        if a.get("areas"):
            e["areas"] = a["areas"]
        code.append(e)
    out = {
        "about": "Story flags of the Grave Eclipse and of the time after the end of Golden Sun: Dark Dawn, EU (BO5P) and US (BO5E). Flags are bit numbers of the game's flag array (getter/setter/clearer EU 0x200793c/0x2007964/0x200797c, US 0x2007900/0x2007928/0x2007940). Row flags: low 14 bits = flag; 0x4000 = row active only while the flag is set, else only while it is clear. Overlay and area numbers are the same in both releases.",
        "flags": [dict(zip(["flag", "group", "set_by", "checked_by", "changes", "before_eclipse", "after_end_with_option"], f)) for f in FLAGS],
        "side_quests": SIDE,
        "code": code,
        "rows": eu["rows"],
    }
    json.dump(out, sys.stdout, indent=1, ensure_ascii=False)
    print()

main()
