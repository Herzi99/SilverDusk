# Writes the test project for the emulator target (docs/EMULATOREN.md):
# one town of its own with houses (doors into Dark Dawn's rooms), people
# who talk, a shop, two chests, random battles, a mission with a boss, an
# own character, the way there on the world map, and "open after the end".
#   python3 testprojekt.py > testprojekt.json
import json

W = H = 40
boden = []
for z in range(H):
    row = ""
    for x in range(W):
        row += "p" if abs(x - 20) < 3 or abs(z - 20) < 3 else "g"
    boden.append(row)
hoehe = ["4" * W for _ in range(H)]
x0 = z0 = -20

def wall(a, b):
    return {"typ": "mauer", "breite": 1.2, "hoehe": 2.5, "punkte": [a, b]}

town = {
    "name": "Testdorf", "platz": 1, "x0": x0, "z0": z0, "w": W, "h": H,
    "boden": boden, "hoehe": hoehe, "kampf": 2,
    "objekte": [
        {"typ": "b_saha_town_14", "x": -10.5, "z": -8.5, "rot": 0},
        {"typ": "b_saha_town_12", "x": 11, "z": -8.5, "rot": 0},
        {"typ": "b_harn_vlg_3", "x": -11, "z": 9.5, "rot": 0},
        {"typ": "stand", "x": 7, "z": 6, "rot": 0},
        {"typ": "brunnen", "x": -12, "z": 1.5, "r": 2.5},
        {"typ": "laubbaum", "x": 14, "z": 12, "rot": 0},
        {"typ": "laubbaum", "x": 15, "z": -2, "rot": 90},
        {"typ": "truhe", "x": 4, "z": -12, "rot": 180, "inhalt": 180},
        {"typ": "truhe", "x": -4, "z": -12, "rot": 180, "muenzen": 123},
    ],
    "marken": [
        {"typ": "eingang", "id": 1, "x": 0, "z": 16, "dir": 0},
        {"typ": "ausgang", "id": 100, "x": 0, "z": 18.5, "w": 4, "d": 1, "ziel": {"typ": "welt"}},
    ],
    "linien": [wall([-3, 18.5], [-18, 18.5]), wall([3, 18.5], [18, 18.5]),
               wall([-18, 18.5], [-18, -17]), wall([18, 18.5], [18, -17]), wall([-18, -17], [18, -17])],
    "figuren": [
        {"id": "gruss", "char": 494, "x": 3, "z": 13, "dir": 180, "text": "Willkommen im Testdorf!",
         "tr": {"text": {"en": "Welcome to the test village!"}}},
        {"id": "laden", "char": 492, "x": 7, "z": 4.5, "dir": 180, "laden": 0, "text": "Was darf es sein?",
         "tr": {"text": {"en": "What can I get you?"}}},
        {"id": "laeufer", "char": 489, "x": -5, "z": 4, "dir": 90, "text": "Schönes Wetter heute.",
         "tr": {"text": {"en": "Nice weather today."}}, "weg": [[-5, 4], [-5, 9], [-2, 9]]},
        {"id": "boss", "char": 497, "x": 0, "z": -10, "dir": 180, "text": "Hm?",
         "tr": {"text": {"en": "Hm?"}}},
        {"id": "eigen", "char": 0, "design": "testfigur", "x": -7, "z": -2, "dir": 135,
         "text": "Ich bin eine eigene Figur.", "tr": {"text": {"en": "I am a figure of my own."}}},
    ],
}

proj = {
    "version": 1,
    "modName": "Emulator-Test",
    "nachEndeOffen": True,
    "figurDesigns": [{"id": "testfigur", "name": "Testfigur", "base": 359,
                      "farben": {"0": "#3e2358", "1": "#6a3d9a"}}],
    "staedte": [town],
    "welt": {"orte": {}, "neu": [{"label": "Testdorf", "modell": "tinker", "x": -178.8, "z": 28.8, "rot": 0,
                                  "ziel": {"typ": "stadt", "stadt": "Testdorf", "eingang": 1}}],
             "kacheln": [], "uebergaenge": [], "landestellen": [], "bruecken": []},
    "missionen": [{"id": "m1", "name": "Probe", "schritte": [
        {"art": "kampf", "stadt": "Testdorf", "figurId": "boss", "text": "Zeig, was du kannst!",
         "danach": "Gut gekämpft.", "gruppe": 79, "muenzen": 50, "merker": 0x1000, "merkerB": 0x1001,
         "tr": {"text": {"en": "Show me what you can do!"}, "danach": {"en": "Well fought."}}}]}],
    "merkerNext": 0x1002,
}
print(json.dumps(proj, ensure_ascii=False, indent=1))
