# More memory on DSi/3DS / Mehr Speicher auf DSi/3DS

Research branch `dsi-speicher`. A feasibility spike, not a released feature.

## English

### What it is

Dark Dawn takes nearly all its memory from one heap of about 1.8 MiB in the
DS's 4 MiB of main memory. When that runs out (many figures in one place,
boss shuffling, large menus), pictures are missing, battles hang or the game
crashes. A DSi and a 3DS in DSi mode have 16 MiB; a DS debugger has 8 MiB.

With the project key `"mehrSpeicherDSi": true` the build adds a small ARM
routine (`src/dsimem.go`, 344 bytes in the instruction memory ITCM) that runs
right after the game makes its heap. Where memory above 4 MiB is really
there and free, it adds one free block to the heap, as Silver Dawn does on
the PC: 6 MiB at 0x02800000 with 16 MiB, 3 MiB at 0x02400000 with 8 MiB. It
widens the protection region of main memory so the game may use it. Where
the memory is missing it changes nothing and the game runs as before.

It checks, in this order, and does nothing if one check fails:
1. the heap is the game's heap;
2. the game's card code is as built (a sum over 16 KiB around the card read
   routine): a loader that reads the game from an SD card patches it;
3. no nds-bootstrap card engine at 0x027FC000;
4. the memory above 4 MiB is not a mirror of the first 4 MiB;
5. two words written there read back after the data cache is written out.

### Tested (EU BO5P and US BO5E, identical results)

| System | Block added | Game |
|---|---|---|
| melonDS, DS mode (4 MiB) | no | title, field, battle, soft reset as without the option |
| NooDS, DS mode | no | field reached, heap as without the option |
| DeSmuME, DS debugger memory (8 MiB, set through its memory mask) | 3 MiB at 0x02400000 | field and battle, the game already uses the block |
| melonDS with 16 MiB main memory without mirrors (harness change, see below) | 6 MiB at 0x02800000 | field, battle, soft reset; the game uses the block |
| the same, with a fake nds-bootstrap mark or changed card code | no | runs as without the option |
| Stress: heap filled to 19 KB free before a battle | – | 4 MiB: the battle's top screen is not drawn and the CPU hits data aborts; 16 MiB: everything drawn, no aborts |

Not tested: melonDS in real DSi mode, NooDS in DSi mode, real hardware. Both
emulators need DSi BIOS files and a DSi NAND image; none are on the test
machine and none may be downloaded. The 16 MiB runs therefore use the
emulator's DS mode with the main memory mask set to 16 MiB after the
direct boot (and the boot data copied to the top of each 4 MiB), which is
what a DSi in DSi mode offers to the ARM9.

### Where it cannot work today

- **Real DSi and 3DS with TWiLight Menu++ / nds-bootstrap** (the usual way
  to play DS ROMs from an SD card): nds-bootstrap starts DS games with the
  16 MiB switched on (`SCFG_EXT9 = 0x8300C000`) but uses the memory above
  4 MiB itself: its ROM cache lies at 0x0C400000 (a mirror of 0x02400000),
  0xBD0000 bytes, its card engine at 0x027FC000. So the memory is there but
  not free. The routine sees the patched card code and does nothing. Giving
  the game memory there would need nds-bootstrap to leave a range free for
  this ROM (a change or option in nds-bootstrap).
- **Flash cards** (R4 and others) on a DSi or 3DS run DS games in DS mode:
  4 MiB, SCFG locked. Nothing changes.
- **DSi cartridge mode (unit code 0x02)**: a DSi-enhanced header would make a
  DSi start the game in DSi mode, but the system menu checks the header's RSA
  signature, which cannot be made without Nintendo's key. The NITRO-mode
  ARM7 of the game also does not set up the DSi's devices (touch screen in
  DSi mode, SD). Not pursued.
- **DraStic**: 4 MiB, no DSi mode. Nothing changes.
- **melonDS / NooDS in DSi mode** start a DS ROM in DS mode (4 MiB) unless
  its header says DSi. Nothing changes.

### Risks

- The loader checks know nds-bootstrap; another loader that uses the memory
  above 4 MiB and leaves the card code alone would get its memory
  overwritten. Default off for that reason.
- Emulators that give more than 4 MiB without mirrors but keep their own
  data there are not known; the write check cannot tell.
- The heap takes allocations "from the top" first from the new block (it is
  the last free block), so with the block the game's memory layout differs
  from a DS's. Silver Dawn has run that way for months.
- Mods must still fit a DS: the builder's emulator target keeps its 4 MiB
  budgets.

### Verdict and what a real test needs

Partly feasible: the routine is correct and safe on DS-mode systems, and it
gives the game the memory where the memory is free. On real DSi and 3DS no
current way of starting the game leaves it free. A real test needs a DSi or
3DS with TWiLight Menu++ and nds-bootstrap, and either a nds-bootstrap
build that leaves 0x02800000-0x02E00000 alone for this game (the routine's
loader checks would then need to accept that build), or a DSi-mode start
of the ROM with its own 16 MiB. A builder option would be a checkbox on the
Projekt tab, "Mehr Speicher auf DSi/3DS", off by default, setting
`mehrSpeicherDSi`; it is only worth showing once such a loader exists.

## Deutsch

### Was es ist

Dark Dawn nimmt fast seinen ganzen Speicher aus einem Heap von etwa 1,8 MiB
in den 4 MiB Hauptspeicher des DS. Wird er voll, fehlen Bilder, Kämpfe
hängen oder das Spiel stürzt ab. Ein DSi und ein 3DS im DSi-Modus haben
16 MiB, ein DS-Debugger 8 MiB.

Mit `"mehrSpeicherDSi": true` im Projekt baut der Builder eine kleine
ARM-Routine ein (`src/dsimem.go`, 344 Bytes im Befehlsspeicher ITCM). Sie
läuft, sobald das Spiel seinen Heap angelegt hat. Ist Speicher über 4 MiB
wirklich da und frei, bekommt der Heap einen freien Block dazu, wie in Silver
Dawn: 6 MiB ab 0x02800000 bei 16 MiB, 3 MiB ab 0x02400000 bei 8 MiB. Fehlt
der Speicher, ändert sie nichts.

Sie prüft nacheinander: der Heap ist der des Spiels; der Kartencode ist
unverändert (ein Lader von der SD-Karte ändert ihn); keine Kartenmaschine von
nds-bootstrap bei 0x027FC000; der Speicher über 4 MiB ist kein Spiegel; zwei
geschriebene Wörter lesen sich zurück.

### Getestet (EU und US, gleiche Ergebnisse)

- melonDS und NooDS im DS-Modus: kein Block, das Spiel läuft wie ohne.
- DeSmuME mit 8 MiB (Debugger-Speicher): 3 MiB dazu, Feld und Kampf laufen.
- melonDS mit 16 MiB ohne Spiegel (Testumbau): 6 MiB dazu, Feld, Kampf und
  Neustart laufen. Mit gefälschter nds-bootstrap-Marke oder geändertem
  Kartencode: kein Block.
- Belastung (vor einem Kampf nur noch 19 KB frei): mit 4 MiB fehlt das obere
  Bild des Kampfs und die CPU läuft in Datenfehler; mit 16 MiB ist alles da.

Nicht getestet: echter DSi-Modus in melonDS oder NooDS (dafür fehlen
DSi-BIOS und NAND; die werden nicht heruntergeladen) und echte Geräte.

### Wo es heute nicht geht

- **Echter DSi/3DS mit TWiLight Menu++ / nds-bootstrap**: nds-bootstrap
  schaltet zwar 16 MiB ein, belegt den Speicher über 4 MiB aber selbst mit
  seinem ROM-Zwischenspeicher. Die Routine erkennt das und tut nichts. Dafür
  müsste nds-bootstrap einen Bereich für dieses Spiel frei lassen.
- **Flashkarten**, **DraStic**, **melonDS/NooDS im DSi-Modus** mit einer
  DS-ROM: nur 4 MiB, es ändert sich nichts.
- **DSi-Modul-Kopf (Unit-Code 0x02)**: bräuchte Nintendos Signatur; nicht
  weiter verfolgt.

### Ergebnis

Teilweise machbar: die Routine ist auf DS-Systemen sicher und gibt dem
Spiel den Speicher, wo er frei ist. Auf echten DSi/3DS lässt ihn heute kein
üblicher Startweg frei. Für einen echten Test braucht es einen DSi oder 3DS
mit TWiLight Menu++ und eine nds-bootstrap-Fassung, die
0x02800000-0x02E00000 für dieses Spiel frei lässt. Als Builder-Option wäre
es ein Kästchen im Projekt-Tab „Mehr Speicher auf DSi/3DS“, aus
voreingestellt; zeigen lohnt sich erst, wenn es so einen Lader gibt.
