# Emulator test programs

Small programs that run the game in an emulator's core without its window and
follow a list of steps, for testing mods built for emulators
(docs/EMULATOREN.md). The same step list works in all three:

- `melon_run ROM SAV PLAN OUTDIR` – melonDS (JIT, software renderer, FreeBIOS, direct boot);
  the save is written to `OUTDIR/save.sav`.
- `noods_run ROM PLAN OUTDIR` – NooDS (HLE BIOS, direct boot); the save is `ROM` with `.sav`.
- `../run_desmume.py ROM SAV PLAN OUTDIR` – DeSmuME (`pip install py-desmume`, `xvfb-run -a`).

`./build.sh` builds the first two from the emulators' own sources (`MELONDS=… NOODS=…`).

Steps (comma separated): `w:N` wait N frames, `a:N` / `b:N` / `x:N` / `up:N` … press the
button again and again, `hup:N` … hold it, `s` or `s=name` screenshot, `m` or `m=tag` a line
with the area, the busy sound channels, the game's free heap and free texture memory,
`warp:AREA:ENTRANCE:FRAME` load a save into another area, `setpos:X:Z` put Matthew there,
`pos`, `flag:HEX` / `wflag:HEX` / `getflag:HEX` / `clrflag:HEX` story flags, `shipmode:N` the
party's ship mode (4 on the ship), `rd:ADDR:BYTES` print memory.

`matrix.py OUT [melonds noods desmume]` runs the whole test of the test project
(`../testprojekt.py`, built for emulators as `/tmp/emu/tp_eu_emu.nds` and `tp_us_emu.nds`,
another folder with `EMUDIR`). With `AFTER` (a save after the credits, in the epilogue
Belinsk) it also checks the world map, the Konpa Cave and the drift ice after the end;
the practice battle needs `KEEPER`.
