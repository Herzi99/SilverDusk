package main

import (
	"encoding/json"
	"image/color"
	"os"
	"testing"
)

func TestBuildTarget(t *testing.T) {
	if got := buildTargetOf([]byte(`{"staedte":[]}`)); got != targetSilverDawn {
		t.Errorf("no target: %q", got)
	}
	p := withBuildTarget([]byte(`{"staedte":[],"modName":"x"}`), targetEmulator)
	if got := buildTargetOf(p); got != targetEmulator {
		t.Errorf("emulator target lost: %s", p)
	}
	var m map[string]any
	if json.Unmarshal(withBuildTarget(p, targetSilverDawn), &m) != nil || m["buildTarget"] != nil || m["modName"] != "x" {
		t.Errorf("Silver Dawn target should take the field out and keep the rest: %v", m)
	}
	if targetFileBase("EU", targetSilverDawn) != "SilverDusk_EU" || targetFileBase("US", targetEmulator) != "SilverDusk_US_Emulator" {
		t.Error("file names")
	}
	// the copy kept in the ROM keeps the target (rebuilds stay emulator ROMs)
	if buildTargetOf(withRevision(p)) != targetEmulator {
		t.Error("revision dropped the target")
	}
}

func TestQuantize16(t *testing.T) {
	var pix []color.NRGBA
	for i := 0; i < 64; i++ {
		pix = append(pix, color.NRGBA{uint8(i * 4), 0, 0, 255}, color.NRGBA{0, 0, 0, 0})
	}
	pal, idx := quantize16(pix, true)
	if len(pal) != 16 || len(idx) != len(pix) {
		t.Fatal("sizes")
	}
	for i, p := range pix {
		if p.A < 128 && idx[i] != 0 {
			t.Fatalf("transparent pixel %d got colour %d", i, idx[i])
		}
		if p.A >= 128 {
			if idx[i] == 0 || idx[i] > 15 {
				t.Fatalf("opaque pixel %d got colour %d", i, idx[i])
			}
			r := int(pal[idx[i]]&31) << 3
			if d := r - int(p.R); d > 24 || d < -24 {
				t.Errorf("pixel %d: red %d became %d", i, p.R, r)
			}
		}
	}
}

// ROM=eu.nds ROM_US=us.nds go test -run PracticeGroups: the emulator's
// practice battles are the same groups in both releases.
func TestPracticeGroups(t *testing.T) {
	var ids [2][]int
	for k, env := range []string{"ROM", "ROM_US"} {
		r, err := LoadROM(os.Getenv(env))
		if err != nil {
			t.Skip("set ROM and ROM_US to the European and the American ROM to run")
		}
		if err := useMapLayout(r); err != nil {
			t.Fatal(err)
		}
		gs, err := r.practiceGroups()
		if err != nil {
			t.Fatal(err)
		}
		for rank, g := range gs {
			if len(g) != 4 {
				t.Errorf("%s rank %d: %d groups", r.Code, rank, len(g))
			}
			for _, x := range g {
				ids[k] = append(ids[k], x.ID)
				for code, line := range x.Line {
					if line == "" || len([]rune(line)) > 30 {
						t.Errorf("%s group %d (%s): line %q", r.Code, x.ID, code, line)
					}
				}
			}
		}
	}
	if len(ids[0]) != len(ids[1]) {
		t.Fatalf("EU %v, US %v", ids[0], ids[1])
	}
	for i := range ids[0] {
		if ids[0][i] != ids[1][i] {
			t.Fatalf("EU %v, US %v", ids[0], ids[1])
		}
	}
}

// ROM=... go test -run PackMapTextures: packing a map's textures tighter
// saves texture memory and leaves a map that loads and draws the same
// texture names.
func TestPackMapTextures(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	a := &App{rom: r, buildUndo: map[string][]buildSnapshot{}}
	const folder = "hrpr_town_1c"
	before := r.cost(builtPlace{Folder: folder, Ovl: -1})
	saved, err := a.packMapTextures(folder, 40*1024)
	if err != nil {
		t.Fatal(err)
	}
	after := r.cost(builtPlace{Folder: folder, Ovl: -1})
	t.Logf("%s: %d KB -> %d KB (saved %d KB)", folder, before.MapTex>>10, after.MapTex>>10, saved>>10)
	if saved < 40*1024 || after.MapTex > before.MapTex-saved+1024 {
		t.Errorf("saved %d, texture memory %d -> %d", saved, before.MapTex, after.MapTex)
	}
	m, err := r.LoadMapModel(folder)
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, _, tx, err := m.texFile()
	if err != nil {
		t.Fatal(err)
	}
	decs, pals := decodeTEX0(tx.build())
	for _, tr := range m.Tris {
		if tr.mat == nil {
			continue
		}
		dec, ok := decs[tr.mat.texName]
		if !ok {
			t.Fatalf("texture %q gone", tr.mat.texName)
		}
		if img := dec(pals[tr.mat.palName]); img == nil {
			t.Fatalf("texture %q does not decode", tr.mat.texName)
		}
	}
}

// A gate that builds for emulators leave out (only the room's look) must
// have its way as an exit row, which is data.
func TestLookGatesHaveExits(t *testing.T) {
	for _, g := range pnrGates {
		if !g.Look {
			continue
		}
		ok := false
		for _, x := range pnrExits {
			ok = ok || x.Folder == g.Folder
		}
		if !ok {
			t.Errorf("%s: no exit row in %s", g.Name, g.Folder)
		}
	}
}
