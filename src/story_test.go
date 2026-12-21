package main

import (
	"strings"
	"testing"
)

func sceneOps(b []byte) []uint32 {
	var o []uint32
	for i := 0; i+32 <= len(b); i += 32 {
		op := le.Uint32(b[i:])
		o = append(o, op)
		if op == 0 {
			break
		}
	}
	return o
}

func TestSceneAnimAndActors(t *testing.T) {
	r := &ROM{}
	who := func(id string) (int, error) { return 117, nil }
	msg := func(langText) int { return 5 }
	b, err := r.sceneScript([]SzeneSchritt{
		{Art: "erscheinen", Figuren: []SzeneFigur{{ID: "bote", Char: 354, X: 1, Z: 2, Dir: 90}}},
		{Art: "anim", Wer: "matthew", Anim: "yes"},
		{Art: "anim", Wer: "bote", Anim: "BYEBYE", Modus: "halten", Zugleich: true},
		{Art: "platz", Wer: "bote", X: 3, Z: 4},
		{Art: "blitz", Dauer: 30},
	}, 117, who, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := sceneOps(b)
	want := []uint32{0x3b, 0x14, 0x14, 0x1c, 0x2a, 0x27, 0x3b, 0}
	if len(got) != len(want) {
		t.Fatalf("ops %x, want %x", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ops %x, want %x", got, want)
		}
	}
	// YES is the game's animation 2; BYEBYE is given by its name, behind the end
	if v := le.Uint32(b[32+12:]); v != 2 {
		t.Errorf("YES = %x", v)
	}
	if v := le.Uint32(b[64+8:]); v != 354 {
		t.Errorf("the scene's person is %d", v)
	}
	if v := le.Uint32(b[64+16:]); v != 2 {
		t.Errorf("halten = %x", v)
	}
	at := uint32(0x2200000)
	rb := sceneReloc(b, at)
	end := scriptEndAt(rb) + 32
	name := le.Uint32(rb[64+12:])
	if name < at+uint32(end) || name >= at+uint32(len(rb)) {
		t.Fatalf("name at %x, scene %x..%x", name, at, at+uint32(len(rb)))
	}
	if s := string(rb[name-at : name-at+6]); s != "BYEBYE" {
		t.Errorf("name %q", s)
	}
	list := le.Uint32(rb[8:])
	if c := le.Uint32(rb[list-at:]); c != 354 {
		t.Errorf("actor list starts with %d", c)
	}
	if len(rb)%4 != 0 {
		t.Error("scene not word aligned")
	}
}

func TestSceneSpeechStyle(t *testing.T) {
	r := &ROM{}
	var got langText
	msg := func(l langText) int { got = l; return 1 }
	b, err := r.sceneScript([]SzeneSchritt{{Art: "sagen", Wer: "erzaehler", Stil: "schreien", Lage: "oben", Text: "Halt!"}}, 0, nil, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s := got[""] + got["de"]; !strings.HasPrefix(s, "{F015}1") {
		t.Errorf("text %q", s)
	}
	if w := le.Uint32(b[8:]); w != 0xffffffff {
		t.Errorf("narrator %x", w)
	}
	if w := le.Uint32(b[16:]); w != 2 {
		t.Errorf("place %x", w)
	}
	if _, err := r.sceneScript([]SzeneSchritt{{Art: "sagen", Stil: "quer", Text: "x"}}, 0, nil, msg, nil); err == nil {
		t.Error("unknown style accepted")
	}
}

func TestStorySteps(t *testing.T) {
	s := StorySzene{ID: "s1", Merker: 0x1100, KameraStart: StoryKamera{Abblenden: true}, KameraEnde: StoryKamera{Abblenden: true},
		Figuren: []StoryFigur{{ID: "m", Wer: "matthew", X: 1, Z: 1}, {ID: "g", Char: 200, X: 2, Z: 2}},
		Szene:   []SzeneSchritt{{Art: "sagen", Wer: "g", Text: "Hallo"}, {Art: "blick", Wer: "m", Wen: "g"}}}
	st, err := s.steps()
	if err != nil {
		t.Fatal(err)
	}
	var arts []string
	for _, x := range st {
		arts = append(arts, x.Art)
	}
	want := "abblenden erscheinen platz aufblenden sagen blick abblenden verschwinden zurueck aufblenden merker"
	if strings.Join(arts, " ") != want {
		t.Fatalf("steps %v", arts)
	}
	if st[2].Wer != "matthew" || st[5].Wer != "matthew" || st[5].Wen != "g" || st[4].Wer != "g" {
		t.Errorf("people %+v %+v", st[2], st[5])
	}
	// a story scene in a Dark Dawn place becomes a trigger there
	pr := Projekt{Story: []StorySzene{s}}
	pr.Story[0].Ort = "dd:23"
	pr.Story[0].Start = StoryStart{Art: "zone", X: 4, Z: 5, Radius: 2}
	pr.Story = append(pr.Story, StorySzene{ID: "s2", Ort: "dd:23", Merker: 0x1101, AusMerker: 0x1102, Start: StoryStart{Art: "betreten", Nach: "s1"}, Szene: []SzeneSchritt{{Art: "warten"}}})
	if err := pr.applyStory("", func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if len(pr.DDOrte) != 2 || len(pr.DDOrte[0].Ausloeser) != 1 || pr.DDOrte[0].Ausloeser[0].Merker != 0x1100 {
		t.Fatalf("places %+v", pr.DDOrte)
	}
	if o := pr.DDOrte[1]; len(o.Szene) == 0 || o.SzeneMerker != 0x1102 || o.SzeneNach != 0x1100 {
		t.Errorf("on entering %+v", o)
	}
	// the test of a scene: an every-time trigger at Matthew's spot
	pr2 := Projekt{Story: []StorySzene{s}}
	pr2.Story[0].Ort = "dd:23"
	pr2.Story[0].Start = StoryStart{Art: "betreten"}
	if err := pr2.applyStory("s1", func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if a := pr2.DDOrte[0].Ausloeser; len(a) != 1 || a[0].Modus != "immer" || a[0].X != 1 || a[0].Z != 1 {
		t.Errorf("test trigger %+v", pr2.DDOrte[0])
	}
}

func TestSaveWarp(t *testing.T) {
	s := make([]byte, 4*saveBlockSize)
	for o := 0; o < len(s); o += saveBlockSize {
		copy(s[o:], "TLMCDDSG")
		le.PutUint32(s[o+0x14:], uint32(o/saveBlockSize/2+1))
		saveFixCRC(s, o)
	}
	w, err := saveWarp(s, 69, 2, 1.5, 0.25, -3)
	if err != nil {
		t.Fatal(err)
	}
	for o := 0; o < len(w); o += saveBlockSize {
		if !saveBlockOK(w, o) {
			t.Fatalf("block %x broken", o)
		}
		newest := o >= 2*saveBlockSize
		if a := le.Uint16(w[o+saveAreaOff:]); (a == 69) != newest {
			t.Errorf("block %x area %d", o, a)
		}
	}
	if x := int16(le.Uint16(w[2*saveBlockSize+savePosOff:])); x != 768 {
		t.Errorf("x %d", x)
	}
	if z := int16(le.Uint16(w[2*saveBlockSize+savePosOff+4:])); z != -1536 {
		t.Errorf("z %d", z)
	}
	if _, err := saveWarp(make([]byte, saveBlockSize), 69, 2, 0, 0, 0); err == nil {
		t.Error("an empty save accepted")
	}
}
