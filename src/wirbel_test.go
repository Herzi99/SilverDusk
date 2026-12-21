package main

import (
	"bytes"
	"os"
	"testing"
)

func TestVortexStep(t *testing.T) {
	r := &ROM{}
	who := func(string) (int, error) { return 117, nil }
	msg := func(langText) int { return 5 }
	b, err := r.sceneScript([]SzeneSchritt{
		{Art: "wirbel", Wirbel: "w1", Merker: 0x1005},
		{Art: "wirbel", Wirbel: "w1", Merker: 0x1005, Loeschen: true, Dauer: 20},
		{Art: "wirbel", Wirbel: "w1", Merker: 0x1005, Zugleich: true},
	}, 117, who, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	type c struct{ op, a, b uint32 }
	want := []c{{0x5f, 0, 0x1005}, {0x01, 60, 0}, {0x60, 0, 0x1005}, {0x01, 20, 0}, {0x5f, 0, 0x1005}, {0, 0, 0}}
	if len(b) != 32*len(want) {
		t.Fatalf("%d commands, want %d", len(b)/32, len(want))
	}
	for i, w := range want {
		g := c{le.Uint32(b[32*i:]), le.Uint32(b[32*i+4:]), le.Uint32(b[32*i+8:])}
		if g != w {
			t.Errorf("command %d: %x, want %x", i, g, w)
		}
	}
	if _, err := r.sceneScript([]SzeneSchritt{{Art: "wirbel", Wirbel: "w1"}}, 117, who, msg, nil); err == nil {
		t.Error("a vortex step without a flag was accepted")
	}
}

func TestVortexPlan(t *testing.T) {
	p := &Plan{Objekte: []PlanObj{
		{Typ: "haus", X: 1, Z: 1},
		{Typ: vortexKatID, X: 4.5, Z: -2, Wirbel: &PlanWirbel{ID: "w1", Groesse: 2.5, Merker: 0x1010, Aus: true, Sog: true, Hoehe: 1}},
		{Typ: vortexKatID, X: 0, Z: 0, Wirbel: &PlanWirbel{Groesse: 99, Merker: 0x3000}},
		{Typ: vortexKatID, X: 1, Z: 0}, // placed by hand without settings
	}}
	p.splitRaetsel()
	if len(p.Objekte) != 1 || len(p.Raetsel) != 3 {
		t.Fatalf("objects %d, puzzles %d", len(p.Objekte), len(p.Raetsel))
	}
	v := p.Raetsel[0]
	if v.Typ != vortexModel || v.scale != 2.5 || v.lift != 1 || v.vortex == nil || !v.vortex.Aus || v.vortex.Merker != 0x1010 {
		t.Errorf("vortex %+v", v)
	}
	if w := p.Raetsel[1]; w.scale != vortexMaxSize || w.vortex.Merker != 0 {
		t.Errorf("size or flag not limited: %+v %+v", w, w.vortex)
	}
	if w := p.Raetsel[2]; w.scale != 1 || w.vortex == nil {
		t.Errorf("default vortex %+v", w)
	}
	if !raetselOK(vortexModel) || raetselSources[vortexModel] != vortexSource {
		t.Error("the vortex type is not a puzzle object")
	}
	if r := (&PlanWirbel{Groesse: 2}).reach(); r != 2*vortexDefReach {
		t.Errorf("reach %v", r)
	}
	if k := vortexKat(); len(k) != 1 || k[0].ID != vortexKatID || len(k[0].Icon) < 100 {
		t.Error("catalogue entry")
	}
}

// the frame routine: data, the new pointer and the calls it makes
func TestVortexFrame(t *testing.T) {
	old := ML
	defer func() { ML = old }()
	ML.Code, ML.FieldBase = "BO5P", 0x21ee1a0
	e, _ := (&ROM{}).engine()
	ov := make([]byte, 0x400)
	const slot = 0x100
	le.PutUint32(ov[slot:], 0x21ee301) // a Thumb frame routine
	pl := &Plan{}
	if out, err := appendVortexes(ov, slot, nil, e, pl, func(x, z float64) float64 { return 0 }); err != nil || len(out) != len(ov) {
		t.Fatal("a plan without vortexes changed the overlay")
	}
	pl.Raetsel = []PlanRaetsel{
		{Typ: vortexModel, X: 2, Z: 3, scale: 1, idx: 5, vortex: &PlanWirbel{}},
		{Typ: vortexModel, X: -4, Z: 1, scale: 2, idx: 6, vortex: &PlanWirbel{Merker: 0x1020, Aus: true, Sog: true}},
		{Typ: "rock_move", X: 0, Z: 0, idx: 7},
	}
	out, err := appendVortexes(append([]byte(nil), ov...), slot, &barrierGuard{Cur: 0x207b2fc, Area: 23}, e, pl, func(x, z float64) float64 { return 1.5 })
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out[0x400:0x40c], []byte("CORONA_A\x00\x00\x00\x00")) {
		t.Errorf("animation name % x", out[0x400:0x40c])
	}
	for k := 0; k < 2; k++ { // two vortexes: scale unknown, no corona
		if s, c := le.Uint32(out[0x40c+8*k:]), le.Uint32(out[0x410+8*k:]); s != 0xffffffff || c != 0 {
			t.Errorf("state %d: %x %x", k, s, c)
		}
	}
	at := le.Uint32(out[slot:])
	if at != ML.FieldBase+0x41c {
		t.Fatalf("frame routine at %x", at)
	}
	code := out[at-ML.FieldBase:]
	if le.Uint32(code) != 0xE92D41F0 {
		t.Errorf("first instruction %x", le.Uint32(code))
	}
	// calls: the old routine first (blx, it is Thumb), then the vortexes'
	f := vortexAddrs()
	lookup, setPos := barrierAddrs()
	calls := map[uint32]int{}
	for o := 0; o+4 <= len(code); o += 4 {
		w := le.Uint32(code[o:])
		pc := at + uint32(o) + 8
		switch {
		case w>>24 == 0xEB:
			calls[pc+uint32(int32(w<<8)>>6)]++
		case w>>25 == 0x7D:
			calls[(pc+uint32(int32(w<<8)>>6)+(w>>24&1)*2)|1]++
		}
	}
	for _, c := range []struct {
		fn   uint32
		n    int
		what string
	}{{0x21ee301, 1, "old frame routine"}, {lookup, 2, "object lookup"}, {setPos, 2, "position"}, {f.ScaleSet, 2, "scale"},
		{f.CoronaLoad, 2, "corona"}, {f.Sound, 2, "sound"}, {e.FlagGet, 1, "flag"}, {e.Player, 1, "player"}, {e.Save, 1, "game state"}} {
		if calls[c.fn] != c.n {
			t.Errorf("%s (%x): %d calls, want %d", c.what, c.fn, calls[c.fn], c.n)
		}
	}
}

// the routines and the vortex model in the ROMs (ROM, ROM_US)
func TestVortexROM(t *testing.T) {
	for _, path := range []string{os.Getenv("ROM"), os.Getenv("ROM_US")} {
		if path == "" {
			continue
		}
		r, err := LoadROM(path)
		if err != nil {
			t.Fatal(err)
		}
		old := ML
		if err := useMapLayout(r); err != nil {
			t.Fatal(err)
		}
		ov0, err := r.overlay(0)
		if err != nil {
			t.Fatal(err)
		}
		f := vortexAddrs()
		w := func(a uint32) uint32 { return le.Uint32(ov0[a-ML.Ov0Base:]) }
		// the corona loader: ldr r1, =file; ldr r12, =loader; bx r12
		if w(f.CoronaLoad) != 0xE59F1004 || w(f.CoronaLoad+12) != uint32(r.ByName["flmodel/energy_hall_corona.narc"]-mapFileFidBase) {
			t.Errorf("%s: corona loader at %x not found", r.Code, f.CoronaLoad)
		}
		// the corona's function table: its deleting destructor, then the task routines of arm9
		if vt := w(f.CoronaVT + 8); vt>>24 != 2 || w(f.CoronaVT+4)>>24 != 2 {
			t.Errorf("%s: corona function table at %x", r.Code, f.CoronaVT)
		}
		if w(f.ScaleSet) != 0xE58010D4 || w(f.ScaleSet+4) != 0xE58010D8 {
			t.Errorf("%s: scale setter at %x", r.Code, f.ScaleSet)
		}
		if _, ok := r.ByName["mapdata/mdlr/release/"+vortexModel+".mdlr"]; !ok {
			t.Errorf("%s: no mdlr for %s", r.Code, vortexModel)
		}
		ML = old
	}
}
