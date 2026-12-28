# Runs the emulator test of the test mod in melonDS, DeSmuME and NooDS, EU and US,
# one emulator process at a time. python3 matrix.py OUT [emu ...]
import os, re, shutil, subprocess, sys, json
H = os.path.dirname(os.path.abspath(__file__))
OUT = sys.argv[1]
EMUS = sys.argv[2:] or ["melonds", "desmume", "noods"]
EMU = os.environ.get("EMUDIR", "/tmp/emu")
ROMS = {"eu": EMU + "/tp_eu_emu.nds", "us": EMU + "/tp_us_emu.nds"}
# saves (never in the repository): SAVE in Patcher's Place, KEEPER in front of the
# training ground's keeper after the basic training; a European save loads on both releases
SAVE = os.environ.get("SAVE", "/home/claude/test/saves/BO5P.sav")
KEEPER = os.environ.get("KEEPER", "/tmp/modeu/keeper.sav")
# AFTER: a save after the credits, in the epilogue Belinsk (area 424)
AFTER = os.environ.get("AFTER", "/home/claude/test/saves/BO5P_old2.sav")
SAVE_SEQ = "x:8,w:80,left:8,w:40,a:8,w:80,a:8,w:80,left:8,w:30,a:8,w:300,s=saved"
# A save loaded into another area (warp) keeps the people of the area it was
# made in; going through a door and back loads the town as the game does.
PRE = "warp:463:1:700,w:300,a:600,hup:80,w:250,hdown:40,w:300"
PLANS = {
  "town": PRE + ",s=town,m=town,setpos:0:0,w:30," + SAVE_SEQ,
  "talk": PRE + ",setpos:3:14.6,hup:2,w:60,a:6,w:80,s=talk,m=talk,b:20,w:40,setpos:-7:-0.6,hup:2,w:60,a:6,w:80,s=own",
  "shop": PRE + ",setpos:7:6,hup:2,w:60,a:10,w:80,s=shop,m=shop",
  "battle": PRE + ",setpos:0:0" + "".join(",hup:60,hdown:60,hleft:40,hright:40,m=walk%d" % i for i in range(8)) + ",s=battle,m=battle",
  "practice": open(os.path.join(H, "plan_practice.txt")).read().strip() + ",a:650,w:250,s=back,m=back,pos",
}
# After the end. Konpa Cave (area 67, south entrance): north through the old
# cave-in to Konpa Ruins on the Goma side (area 45).
AFTER_PLANS = {
  "konpa": "warp:67:1:700,w:300,a:600,w:60,setpos:0:3,w:30,s=cave,m=cave,hup:150,w:250,s=konpa,m=konpa",
}
# Belinsk's south gate (cell 101 at z 22.5) to the world map; the world map is
# entered at a ship arrival (18, in the north-east sea) with the ship mode set,
# west to x 101 and south across drift_ice_d (100, -92). With 0x711 cleared
# (before the end) the floe is there and stops the ship at its north edge.
GATE = "w:300,a:600,w:100,setpos:0:20,w:10,hdown:46"
SHIP = ",shipmode:4,warp:3:18:1100,hdown:14,w:300,hleft:206,pos,hdown:600,w:30,m=ice,pos,s=ice"
AFTER_PLANS["worldmap"] = GATE + ",hdown:14,w:500,m=wm,getflag:33,getflag:711,s=wm"
AFTER_PLANS["ice"] = GATE + SHIP
AFTER_PLANS["ice_before"] = GATE + ",clrflag:711" + SHIP
def run(emu, rom, sav, plan, out):
    os.makedirs(out, exist_ok=True)
    env = dict(os.environ, FAST="1", SDL_AUDIODRIVER="dummy")
    if emu == "melonds":
        cmd = [H + "/build/melon_run", rom, sav, plan, out]
    elif emu == "desmume":
        cmd = ["xvfb-run", "-a", "python3", H + "/../run_desmume.py", rom, sav, plan, out]
    else:
        g = os.path.join(out, "game.nds")
        if os.path.lexists(g): os.remove(g)
        os.symlink(rom, g)
        if sav != "-": shutil.copy(sav, os.path.join(out, "game.sav")); os.chmod(os.path.join(out, "game.sav"), 0o644)
        cmd = [H + "/build/noods_run", g, plan, out]
    r = subprocess.run(cmd, env=env, capture_output=True, text=True, timeout=1800)
    if emu == "noods" and os.path.exists(os.path.join(out, "game.sav")):
        shutil.copy(os.path.join(out, "game.sav"), os.path.join(out, "save.sav"))
        os.remove(os.path.join(out, "game.nds"))
    subprocess.run(["python3", H + "/topng.py", out])
    mem = {}
    for l in r.stdout.splitlines():
        m = re.match(r"MEM (\S*) frame (\d+) area (\d+) ent (\d+)(?: polys \d+ verts \d+)?(?: sound (\d+))? heapfree (\d+) largest (\d+) blocks \d+ tex(.*)", l)
        if m:
            tex = sum(int(x) for x in re.findall(r"open:(-?\d+)", m.group(8)))
            mem[m.group(1)] = dict(area=int(m.group(3)), sound=None if m.group(5) is None else int(m.group(5)),
                                   heap=int(m.group(6)), texfree=tex)
        if l.startswith("POS"): mem["pos"] = l
        m = re.match(r"GETFLAG (\w+) (\d)", l)
        if m: mem["flag_" + m.group(1)] = int(m.group(2))
    return mem, r.stdout[-400:] if r.returncode else ""
res = {}
for emu in EMUS:
    for rel, rom in ROMS.items():
        k = f"{emu}-{rel}"
        base = os.path.join(OUT, k)
        out = {}
        out["town"] = run(emu, rom, SAVE, PLANS["town"], base + "/town")
        sv = base + "/town/save.sav"
        out["load"] = run(emu, rom, sv if os.path.exists(sv) else "-", "w:300,a:600,w:100,s=load,m=load", base + "/load")
        out["talk"] = run(emu, rom, SAVE, PLANS["talk"], base + "/talk")
        out["shop"] = run(emu, rom, SAVE, PLANS["shop"], base + "/shop")
        out["battle"] = run(emu, rom, SAVE, PLANS["battle"], base + "/battle")
        if os.path.exists(KEEPER):
            out["practice"] = run(emu, rom, KEEPER, PLANS["practice"], base + "/practice")
        if os.path.exists(AFTER):
            for name, plan in AFTER_PLANS.items():
                out[name] = run(emu, rom, AFTER, plan, base + "/" + name)
        res[k] = out
        print(k, json.dumps(out), flush=True)
json.dump(res, open(os.path.join(OUT, "result.json"), "w"), indent=1)
