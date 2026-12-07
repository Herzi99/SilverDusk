# Door survey: for each (area, entrance) warp in, walk away from the facing
# direction (into the door behind) and record where the game takes Matthew,
# then walk back out of the interior and record the way back.
# python3 doorsurvey.py ROM STATE "69:3,69:5,..."  -> JSON lines
import sys, struct, json, os
from desmume.emulator import DeSmuME
from desmume.controls import Keys, keymask

rom, state, todo = sys.argv[1], sys.argv[2], sys.argv[3]
emu = DeSmuME(); emu.open(rom); emu.volume_set(0)
M = emu.memory.unsigned
CUR = int(os.environ.get("CURADDR", "0x207de04"), 16)
POS = int(os.environ.get("POSADDR", "0x21e68cc"), 16)
FIELDPTR = int(os.environ.get("FIELDPTR", "0x20792fc"), 16)
K = {"up": Keys.KEY_UP, "down": Keys.KEY_DOWN, "left": Keys.KEY_LEFT, "right": Keys.KEY_RIGHT}

def u16(a): return M[a] | M[a+1] << 8
def u32(a): return u16(a) | u16(a+2) << 16
def s32(a):
    v = u32(a); return v - (1 << 32) if v & 0x80000000 else v
def pos(): return tuple(round(s32(POS + 4*i)/4096, 2) for i in range(3))
def cur(): return u16(CUR), u16(CUR+2)
def frames(n, keys=()):
    for _ in range(n):
        for k in keys: emu.input.keypad_add_key(keymask(K[k]))
        emu.cycle(with_joystick=False)
    for k in keys: emu.input.keypad_rm_key(keymask(K[k]))

def keys_away(d):
    # facing d (0 south +z, 0x4000 east, 0x8000 north, 0xc000 west): walk the other way
    d = d & 0xffff
    out = []
    import math
    a = d / 65536 * 2 * math.pi
    fx, fz = math.sin(a), math.cos(a)   # facing vector (0 -> +z)
    if fz > 0.38: out.append("up")
    if fz < -0.38: out.append("down")
    if fx > 0.38: out.append("left")
    if fx < -0.38: out.append("right")
    return out

def walk_out(maxf=120):
    start = cur()
    last = pos()
    for f in range(maxf):
        frames(1, ks)
        if cur() != start:
            return last, f
        last = pos()
    return last, -1

SLOT0 = int(os.environ.get("SLOT0", "0x21ed664"), 16)
def face():
    a = u32(SLOT0)
    return u16(a + 0x112) if a else 0
def ppos():
    a = u32(SLOT0)
    return tuple(round(s32(a + 0x5c + 4*i)/4096, 2) for i in range(3)) if a else (0, 0, 0)
pos = ppos
for item in todo.split(","):
    area, ent = [int(v) for v in item.split(":")]
    emu.savestate.load_file(state)
    fp = u32(FIELDPTR)
    for k, b in enumerate(struct.pack("<HH", area, ent)): M[fp + 0x12dc + k] = b
    frames(400)
    rec = {"area": area, "ent": ent, "at": pos(), "cur": cur()}
    rec["face"] = face()
    ks = keys_away(rec["face"])
    door, f = walk_out()
    rec["door"] = door; rec["steps"] = f
    if f < 0:
        print(json.dumps(rec), flush=True); continue
    frames(700)
    rec["inside"] = cur(); rec["inside_at"] = pos()
    rec["inside_face"] = face()
    ks = keys_away(rec["inside_face"])
    out, f2 = walk_out(150)
    if f2 >= 0:
        frames(700)
        rec["back"] = cur(); rec["back_at"] = pos(); rec["out_cell"] = out
    print(json.dumps(rec), flush=True)
