package main

import (
	"math"
	"testing"
)

func scriptOps(b []byte) []uint32 {
	var o []uint32
	for i := 0; i+32 <= len(b); i += 32 {
		o = append(o, le.Uint32(b[i:]))
	}
	return o
}

func TestTrigCells(t *testing.T) {
	flat := func(x, z float64) float64 { return 2 }
	// a circle of 1.5 around a cell middle: the cell and its 8 neighbours
	cs := trigCells(4.5, -2.5, 1.5, 0x7a00, flat)
	if len(cs) != 9 {
		t.Fatalf("%d cells, want 9", len(cs))
	}
	for _, c := range cs {
		if math.Mod(math.Abs(c.X), 1) != 0.5 || math.Mod(math.Abs(c.Z), 1) != 0.5 {
			t.Errorf("cell %v not on halves", c)
		}
		if math.Hypot(c.X-4.5, c.Z+2.5) > 1.5 || c.Y != 2 || c.Attr != 0x201 || c.ID != 0x7a00 {
			t.Errorf("cell %+v", c)
		}
	}
	// a tiny radius still gives the cell under the point
	if cs := trigCells(3.2, 7.9, 0.1, 1, flat); len(cs) != 1 || cs[0].X != 3.5 || cs[0].Z != 7.5 {
		t.Errorf("small trigger %+v", cs)
	}
}

func TestTrigRowAndScript(t *testing.T) {
	once := Ausloeser{Merker: 0x1005, Bedingung: 0x1001, Setzt: 0x1006}
	b := once.trigRow(0x7a01).bytes()
	// type 2, its flag, any facing, action 3: the script with the row's number
	if le.Uint32(b) != 2 || le.Uint16(b[4:]) != 0x7a01 || le.Uint16(b[6:]) != 0x1005 || le.Uint16(b[8:]) != 0xffff || le.Uint16(b[10:]) != 3 || le.Uint32(b[12:]) != 0x7a01 {
		t.Errorf("row % x", b)
	}
	// the condition is the cells' flag: they count only while 0x1001 is set
	if k := once.cellKind(); k != 0x201|(0x1001|flagSet)<<16 {
		t.Errorf("cell kind %x", k)
	}
	if k := (&Ausloeser{Bedingung: 0x1001, BedingungAus: true}).cellKind(); k != 0x201|0x1001<<16 {
		t.Errorf("cell kind (clear) %x", k)
	}
	scene := make([]byte, 64) // a step and the end
	le.PutUint32(scene, 0x17)
	sc, err := once.trigScript(scene)
	if err != nil {
		t.Fatal(err)
	}
	// its flag first, the scene, the next story flag, the end
	if got := scriptOps(sc); len(got) != 4 || got[0] != 0x5f || got[1] != 0x17 || got[2] != 0x5f || got[3] != 0 {
		t.Fatalf("ops %x", got)
	}
	if le.Uint32(sc[8:]) != 0x1005 || le.Uint32(sc[2*32+8:]) != 0x1006 {
		t.Errorf("flags %x %x", le.Uint32(sc[8:]), le.Uint32(sc[2*32+8:]))
	}
	every := Ausloeser{Modus: "immer", Merker: 0x1007}
	if b := every.rearmRow(0x7b00).bytes(); le.Uint16(b[6:]) != 0x1007|flagSet || le.Uint16(b[10:]) != 3 {
		t.Errorf("ring row % x", b)
	}
	if _, err := (&Ausloeser{}).trigScript(scene); err == nil {
		t.Error("a trigger without a flag was accepted")
	}
}

func TestBuildTriggers(t *testing.T) {
	r := &ROM{}
	people := []PlanFigur{{ID: "a", Char: 300, X: 2, Z: 3}}
	who := func(id string) (int, error) {
		if id == "a" {
			return 300, nil
		}
		return 0, errString("no " + id)
	}
	msg := func(langText) int { return 7 }
	flat := func(x, z float64) float64 { return 0 }
	ts := []Ausloeser{
		{Figur: "a", Radius: 1, Merker: 0x1010, Szene: []SzeneSchritt{{Art: "sagen", Text: "Halt!"}}},
		{X: -4, Z: 0, Modus: "immer", Merker: 0x1011}, // no scene: left out
		{X: -4, Z: 0, Modus: "immer", Merker: 0x1012, Szene: []SzeneSchritt{{Art: "blase", Wer: "matthew", Blase: 2}}},
	}
	out, n, err := r.buildTriggers(ts, trigFirstID+3, people, who, msg, flat)
	if err != nil {
		t.Fatal(err)
	}
	// two triggers; the every-time one has its ring as well
	if n != 2 || len(out.rows) != 3 || len(out.scripts) != 3 {
		t.Fatalf("%d triggers, %d rows", n, len(out.rows))
	}
	if out.rows[0].ID != trigFirstID+3 || out.rows[1].ID != trigFirstID+4 || out.rows[2].ID != trigFirstID+4+trigRearmID {
		t.Errorf("ids %x %x %x", out.rows[0].ID, out.rows[1].ID, out.rows[2].ID)
	}
	// the ring's script clears the flag
	if got := scriptOps(out.scripts[2]); out.rows[2].Flag != 0x1012|flagSet || len(got) != 2 || got[0] != 0x60 || le.Uint32(out.scripts[2][8:]) != 0x1012 {
		t.Errorf("ring %+v %x", out.rows[2], got)
	}
	// the start routine clears the every-time flag and lets the other cases run
	if len(out.start) != 1 || !out.start[0].Cont || out.start[0].Ops[0].A != 0x1012 {
		t.Errorf("start %+v", out.start)
	}
	in, ring := 0, 0
	for _, c := range out.cells {
		switch c.ID {
		case trigFirstID + 3: // on the person: around where it stands
			if math.Hypot(c.X-2, c.Z-3) > 1 {
				t.Errorf("cell %+v away from the person", c)
			}
		case trigFirstID + 4:
			in++
		case trigFirstID + 4 + trigRearmID:
			ring++
			if d := math.Hypot(c.X+4, c.Z); d <= 1.5 || d > 3 {
				t.Errorf("ring cell %+v", c)
			}
		}
	}
	if in == 0 || ring == 0 {
		t.Errorf("%d cells, %d ring cells", in, ring)
	}
	// "" in the scene of a trigger on a person is the person (after the flag)
	sc := out.scripts[0]
	if le.Uint32(sc[32:]) != 0x17 || le.Uint32(sc[32+8:]) != 300 || le.Uint32(sc[32+12:]) != 0x2000007 {
		t.Errorf("speech % x", sc[32:48])
	}
	if _, _, err := r.buildTriggers([]Ausloeser{{Figur: "b", Merker: 1, Szene: ts[0].Szene}}, trigFirstID, people, who, msg, flat); err == nil {
		t.Error("a trigger on a missing person was accepted")
	}
}

func TestAppendTrigScripts(t *testing.T) {
	ov := make([]byte, 0x100)
	le.PutUint32(ov[0x40:], ML.FieldBase+0x80) // the old script function
	rows := []areaEvent{{ID: 0x7a00, Param: 0x7a00}, {ID: 0x7a01, Param: 0x7a01}}
	scripts := [][]byte{make([]byte, 32), make([]byte, 64)}
	out, err := appendTrigScripts(ov, 0x40, rows, scripts)
	if err != nil {
		t.Fatal(err)
	}
	fn := le.Uint32(out[0x40:])
	if fn != ML.FieldBase+0x100+96 {
		t.Errorf("new function at %x", fn)
	}
	// the end: a tail call of the old function
	if le.Uint32(out[len(out)-4:]) != ML.FieldBase+0x80 {
		t.Errorf("old function %x", le.Uint32(out[len(out)-4:]))
	}
	if _, err := appendTrigScripts(make([]byte, 0x100), 0x40, rows, scripts); err == nil {
		t.Error("no script function accepted")
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func TestSceneScriptNewSteps(t *testing.T) {
	r := &ROM{}
	who := func(id string) (int, error) { return 117, nil }
	msg := func(langText) int { return 5 }
	b, err := r.sceneScript([]SzeneSchritt{
		{Art: "musik", Musik: 0x3c, Dauer: 30},
		{Art: "gehen", Wer: "x", X: 1.5, Z: -2, Zugleich: true},
		{Art: "gehen", Wer: "gruppe2", X: 2, Z: -2},
		{Art: "richtung", Wer: "matthew", Wert: 90},
		{Art: "sagen", Wer: "gruppe1", Text: "Hm."},
		{Art: "merker", Merker: 0x1100},
		{Art: "merker", Merker: 0x1101, Loeschen: true},
		{Art: "musikaus", Dauer: 20},
		{Art: "ortsmusik"},
	}, 117, who, msg, func(x, z float64) float64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	want := []uint32{0x61, 0x19, 0x19, 0x1d, 0x17, 0x5f, 0x60, 0x66, 0x61, 0}
	got := scriptOps(b)
	if len(got) != len(want) {
		t.Fatalf("ops %x, want %x", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ops %x, want %x", got, want)
		}
	}
	w := func(cmd, word int) uint32 { return le.Uint32(b[32*cmd+4*word:]) }
	// music: (0, piece, volume 0x7f, 0, fade frames); -1 the place's own
	if w(0, 1) != 0 || w(0, 2) != 0x3c || w(0, 3) != 0x7f || w(0, 5) != 30 || w(8, 2) != 0xffffffff {
		t.Errorf("music % x / % x", b[:32], b[8*32:9*32])
	}
	// walking: the first goes on at once, the point on the floor
	if w(1, 1) != 0 || w(1, 2) != 117 || w(1, 3) != 1.5*4096 || w(1, 4) != 4096 || int32(w(1, 5)) != -2*4096 || w(1, 7) != 0 {
		t.Errorf("walk % x", b[32:64])
	}
	if w(2, 1) != 0xffffffff || w(2, 2) != 2 {
		t.Errorf("party walk % x", b[64:96])
	}
	if w(3, 2) != 0 || w(3, 3) != planGameDir(90) {
		t.Errorf("turn % x", b[96:128])
	}
	if w(4, 2) != 1 || w(5, 2) != 0x1100 || w(6, 2) != 0x1101 || w(7, 2) != 20 {
		t.Errorf("speech/flags/fade %x %x %x %x", w(4, 2), w(5, 2), w(6, 2), w(7, 2))
	}
	if _, err := r.sceneScript([]SzeneSchritt{{Art: "merker"}}, 117, who, msg, nil); err == nil {
		t.Error("a flag step without a flag was accepted")
	}
}

func TestSceneTextsTranslated(t *testing.T) {
	pr := &Projekt{}
	pr.Staedte = []Plan{{Name: "A", Ausloeser: []Ausloeser{{Merker: 0x1000, Szene: []SzeneSchritt{{Art: "warten"}, {Art: "sagen", Text: "Halt!"}}}}}}
	pr.DDOrte = []DDOrt{{Ort: "dd:23", Szene: []SzeneSchritt{{Art: "sagen", Text: "Willkommen"}}}}
	found := map[string]bool{}
	for _, r := range pr.textRefs() {
		found[r.ID+"="+r.Src] = true
	}
	for _, k := range []string{"staedte/0/ausloeser/0/szene/1/text=Halt!", "ddOrte/0/szene/0/text=Willkommen"} {
		if !found[k] {
			t.Errorf("%s not in the list of texts", k)
		}
	}
}
