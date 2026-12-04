# Drives the emulator: python3 run.py ROM PLAN OUTDIR [STATEIN] [STATEOUT]
# PLAN: comma list of steps  "a:600" mash A for 600 frames, "w:300" wait,
#       "s" screenshot, "start:60", "up:30","down:30","left:30","right:30","b:60"
import sys, time, os, struct
from desmume.emulator import DeSmuME
from desmume.controls import Keys, keymask
rom, plan, outdir = sys.argv[1], sys.argv[2], sys.argv[3]
statein = sys.argv[4] if len(sys.argv) > 4 and sys.argv[4] != "-" else None
stateout = sys.argv[5] if len(sys.argv) > 5 else None
os.makedirs(outdir, exist_ok=True)
emu = DeSmuME()
emu.open(rom)
emu.volume_set(0)
if statein:
    emu.savestate.load_file(statein)
K = {"a": Keys.KEY_A, "b": Keys.KEY_B, "start": Keys.KEY_START, "up": Keys.KEY_UP,
     "down": Keys.KEY_DOWN, "left": Keys.KEY_LEFT, "right": Keys.KEY_RIGHT, "x": Keys.KEY_X, "y": Keys.KEY_Y}
FAST = os.environ.get("FAST") == "1"
t0 = time.time(); n = 0; shot = 0
def step(frames, key=None, mash=False):
    global n
    for i in range(frames):
        if key is not None:
            down = (i % 8 < 4) if mash else True
            if down: emu.input.keypad_add_key(keymask(key))
            else: emu.input.keypad_rm_key(keymask(key))
        if FAST and i % 4 != 3:
            emu.skip_next_frame()
        emu.cycle(with_joystick=False)
        n += 1
    if key is not None:
        emu.input.keypad_rm_key(keymask(key))
POS = 0x021e68cc
for s in plan.split(","):
    if s == "p":
        v = struct.unpack("<3i", bytes(emu.memory.unsigned[POS:POS + 12]))
        print("pos", n, tuple(round(x / 4096, 2) for x in v), flush=True)
        continue
    if s == "s":
        shot += 1
        emu.screenshot().save(f"{outdir}/{shot:03d}.png")
        continue
    k, f = s.split(":")
    f = int(f)
    if k == "w": step(f)
    elif k == "a": step(f, K["a"], mash=True)
    elif k.startswith("h"): step(f, K[k[1:]])   # hold
    else: step(f, K[k], mash=True)
if stateout:
    emu.savestate.save_file(stateout)
print(f"frames {n} in {time.time()-t0:.1f}s, {shot} shots")
