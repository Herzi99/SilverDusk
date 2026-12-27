# python3 run.py ROM SAV PLAN OUTDIR [STATEIN] [STATEOUT]
# PLAN: comma list: a:N (mash A), w:N, s (screenshot), m (memory report),
#       hX:N (hold button X), X:N (mash X), warp:AREA:ENT (write the area to
#       go to when the save loads), ld:N (mash A until the field, at most N)
import sys, time, os, struct
from desmume.emulator import DeSmuME
from desmume.controls import Keys, keymask
rom, sav, plan, outdir = sys.argv[1:5]
statein = sys.argv[5] if len(sys.argv) > 5 and sys.argv[5] != "-" else None
stateout = sys.argv[6] if len(sys.argv) > 6 else None
os.makedirs(outdir, exist_ok=True)
code = open(rom, "rb").read(0x10)[0xC:0x10].decode()
EU = code == "BO5P"
CHARS = 0x021ED664 if EU else 0x021ED4C4
STATE = 0x0207B204 if EU else 0x0207B144
A = dict(regions=0x02078B94 if EU else 0x02078AD4, heap=0x02079278 if EU else 0x020791B8,
         cur=0x207de04 if EU else 0x207dd44, scene=0x020792FC if EU else 0x0207923C)
emu = DeSmuME()
emu.open(rom)
if sav != "-":
    emu.backup.import_file(sav)
    emu.reset()
emu.volume_set(0)
if statein:
    emu.savestate.load_file(statein)
K = {"a": Keys.KEY_A, "b": Keys.KEY_B, "start": Keys.KEY_START, "up": Keys.KEY_UP, "select": Keys.KEY_SELECT,
     "down": Keys.KEY_DOWN, "left": Keys.KEY_LEFT, "right": Keys.KEY_RIGHT, "x": Keys.KEY_X, "y": Keys.KEY_Y,
     "l": Keys.KEY_L, "r": Keys.KEY_R}
FAST = os.environ.get("FAST") == "1"
mem = emu.memory.unsigned
def r32(a): return struct.unpack("<I", bytes(mem[a:a + 4]))[0]
def r16(a): return struct.unpack("<H", bytes(mem[a:a + 2]))[0]
t0 = time.time(); n = 0; shot = 0
warp = None
hold_flags = []
def setflag(f):
    a = STATE + 0xB08 + (f // 16) * 2
    emu.memory.write_short(a, r16(a) | (1 << (f % 16)))
def step(frames, key=None, mash=False):
    global n, warp
    for i in range(frames):
        if key is not None:
            down = (i % 8 < 4) if mash else True
            if down: emu.input.keypad_add_key(keymask(key))
            else: emu.input.keypad_rm_key(keymask(key))
        if FAST and i % 4 != 3:
            emu.skip_next_frame()
        emu.cycle(with_joystick=False)
        n += 1
        if warp:
            if n <= warp[2]:
                emu.memory.write_short(A["cur"], warp[0]); emu.memory.write_short(A["cur"] + 2, warp[1])
                for f in hold_flags: setflag(f)
            else:
                print("warp held until", warp[2], "now", r16(A["cur"]), r16(A["cur"] + 2), flush=True)
                warp = None
    if key is not None:
        emu.input.keypad_rm_key(keymask(key))
def report(tag=""):
    regs = []
    for k in range(5):
        b = A["regions"] + 0x18 * k
        lo, hi, op = r32(b), r32(b + 4), r32(b + 8)
        regs.append((k, op, (hi - lo) if hi >= lo else -1))
    hp = r32(A["heap"])
    free = big = nfree = 0
    if 0x02000000 <= hp < 0x02400000:
        blk = r32(hp + 0x24); guard = 0
        while 0x02000000 <= blk < 0x02400000 and guard < 10000:
            sz = r32(blk + 4); free += sz; big = max(big, sz); nfree += 1
            blk = r32(blk + 0xC); guard += 1
    ar, en = r16(A["cur"]), r16(A["cur"] + 2)
    rc = emu.memory.unsigned.read_long(0x04000604)
    polys, verts = rc & 0xFFF, (rc >> 16) & 0x1FFF
    print(f"MEM {tag} frame {n} area {ar} ent {en} polys {polys} verts {verts} heapfree {free} largest {big} blocks {nfree} tex " +
          " ".join(f"r{k}:{'open' if op else 'shut'}:{fr}" for k, op, fr in regs), flush=True)
for s in plan.split(","):
    if not s:
        continue
    if s == "s" or s.startswith("s="):
        shot += 1
        name = s[2:] if s.startswith("s=") else f"{shot:03d}"
        emu.screenshot().save(f"{outdir}/{name}.png")
        continue
    if s == "m" or s.startswith("m="):
        report(s[2:])
        continue
    if s.startswith("warp:"):
        _, ar, en, frm = s.split(":")
        warp = (int(ar), int(en), int(frm))
        continue
    if s.startswith("setpos:"):
        _, x, z = s.split(":"); p = r32(CHARS)
        fx, fz = int(float(x) * 4096) & 0xFFFFFFFF, int(float(z) * 4096) & 0xFFFFFFFF
        for o in (0x5c, 0x68, 0xd4, 0x104): emu.memory.write_long(p + o, fx)
        for o in (0x64, 0x70, 0xdc, 0x10c): emu.memory.write_long(p + o, fz)
        continue
    if s == "pos":
        p = r32(CHARS); v = [struct.unpack("<i", struct.pack("<I", r32(p + o)))[0] / 4096 for o in (0x5c, 0x60, 0x64)]
        print("POS %.2f %.2f %.2f" % tuple(v), flush=True); continue
    if s.startswith("flag:"):
        setflag(int(s[5:], 16)); print("FLAG", s[5:], "set", flush=True); continue
    if s.startswith("wflag:"):
        hold_flags.append(int(s[6:], 16)); continue
    if s.startswith("getflag:"):
        f = int(s[8:], 16); a = STATE + 0xB08 + (f // 16) * 2
        print("GETFLAG %x %d" % (f, (r16(a) >> (f % 16)) & 1), flush=True); continue
    if s.startswith("poke:"):
        _, ad, v = s.split(":")
        emu.memory.write_short(int(ad, 16), int(v, 0))
        continue
    k, f = s.split(":")
    f = int(f)
    if k == "w": step(f)
    elif k.startswith("h"): step(f, K[k[1:]])
    else: step(f, K[k], mash=True)
if stateout:
    emu.savestate.save_file(stateout)
step(120)
emu.backup.export_file(outdir + "/save.sav")
print(f"frames {n} in {time.time()-t0:.1f}s, {shot} shots", flush=True)
