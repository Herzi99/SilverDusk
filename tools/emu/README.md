# Emulator test loop

Scripted DeSmuME (`pip install py-desmume`) to check ROM changes in the real game.
Linux needs a virtual display: `xvfb-run -a`.

    dawnlab --quickstart original.nds quick.nds     # test copy with fast text
    FAST=1 SDL_AUDIODRIVER=dummy xvfb-run -a python3 run.py quick.nds "w:600,start:120,a:1800,s" out/ - state.dst

Plan steps (comma separated): `a:N` mash A for N frames, `w:N` wait, `hleft:N` hold a
direction, `start:N`, `b:N`, `s` screenshot. Optional 4th/5th arguments load/save a
savestate. A savestate taken before a map is entered can be loaded with a modified
ROM: the map is then read from the modified ROM, so map edits can be checked in-game.
`sheet.py out/` puts all screenshots of a run on one sheet.
