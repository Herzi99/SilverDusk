package main

import (
	"os"
	"strings"
	"testing"
)

// TestFigurenROM: with a ROM (env ROM), the editor's lists hold the party,
// the story's people and the bosses with their names, and building gives
// a placed party member and the Masked Man character numbers of their own
// with their models.
func TestFigurenROM(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("no ROM:", err)
	}
	inst, rows, err := worldInfo(r)
	if err != nil {
		t.Fatal(err)
	}
	gs, err := townPeopleData(r, inst, rows, &paletteSet{idx: map[string]int{}})
	if err != nil {
		t.Fatal(err)
	}
	if len(gs) < 3 || gs[0].Code != grpParty || gs[1].Code != grpStory || gs[2].Code != grpBoss {
		t.Fatalf("the first groups are not party, story and bosses")
	}
	byModel := map[string]personInfo{}
	for _, g := range gs {
		for _, p := range g.Leute {
			byModel[p.Model] = p
		}
	}
	for m, want := range map[string]string{"mut00": "Matthew", "terry00": "Tyrell", "himi00": "Himi", "sclater": "Kraden",
		"noble": "Nowell", "spade": "Blados", "heart": "Chalis", "bortechino": "Volechek", "maskman": "Masked Man", "sd_dulahn": "Dullahan"} {
		p, ok := byModel[m]
		if !ok {
			t.Errorf("%s not in the lists", m)
			continue
		}
		if p.Name["en"] != want {
			t.Errorf("%s: %q, want %q", m, p.Name["en"], want)
		}
	}
	if p := byModel["mut00"]; p.Char != 153 {
		t.Errorf("Matthew is character %d, want the game's twin 153", p.Char)
	}
	if p := byModel["maskman"]; p.Char != extraCharBase {
		t.Errorf("Masked Man is character %d", p.Char)
	}
	if _, ok := byModel["toreto"]; ok {
		t.Error("the marker of Tret is in the lists")
	}
	n := 0
	for _, g := range gs {
		for _, p := range g.Leute {
			n++
			if p.Char < 8 && !isFigureSlot(p.Char) {
				t.Errorf("%s: character %d of the party", p.Model, p.Char)
			}
		}
	}
	t.Logf("%d groups, %d people; party %d, story %d, bosses %d", len(gs), n, len(gs[0].Leute), len(gs[1].Leute), len(gs[2].Leute))

	// building: Tyrell (2) in a town and a scene, the Masked Man as a boss
	pr := Projekt{}
	pr.Staedte = []Plan{{Figuren: []PlanFigur{{Char: 2}, {Char: 100}}}}
	pr.Bosse = []Boss{{Char: extraCharBase}}
	pr.Story = []StorySzene{{Figuren: []StoryFigur{{Char: 2}, {Char: 3, Wer: "c3"}}}}
	if err := r.figureSlots(&pr, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	tab, _ := charTable(r)
	ty, mm := pr.Staedte[0].Figuren[0].Char, pr.Bosse[0].Char
	if ty < 100 || pr.Story[0].Figuren[0].Char != ty || pr.Staedte[0].Figuren[1].Char != 100 || pr.Story[0].Figuren[1].Char != 3 {
		t.Fatalf("numbers after building: %+v %+v", pr.Staedte[0].Figuren, pr.Story[0].Figuren)
	}
	if !strings.HasSuffix(r.Names[tab[ty]], "f_terry00.narc") || !strings.HasSuffix(r.Names[tab[mm]], "f_maskman.narc") {
		t.Errorf("models: %s, %s", r.Names[tab[ty]], r.Names[tab[mm]])
	}
	free, _ := freeCharSlots(r)
	for _, c := range free {
		if c == ty || c == mm {
			t.Errorf("character %d still free", c)
		}
	}
}
