package main

import (
	"strings"
	"testing"
)

// fakeNames: a language as the ROM would give it, with a few scene names.
func fakeNames(de bool) *gameNames {
	g := &gameNames{scene: make([]string, 84)}
	if de {
		g.scene[39], g.scene[9], g.scene[38] = "Schloss Belinsk", "Tüftlers Laden", "Ruinen von Tepe"
		g.floor[1], g.floor[2], g.floor[11], g.floor[13] = "EG", "1. Etg.", "U1", "U3"
	} else {
		g.scene[39], g.scene[9] = "Belinsk Castle", "Patcher's Place"
		g.floor[1], g.floor[2] = "1F", "2F"
	}
	return g
}

func label(n areaName, l string) string {
	if n.Teil[l] == "" {
		return n.Ort[l]
	}
	return n.Ort[l] + " – " + n.Teil[l]
}

func TestAreaNames(t *testing.T) {
	folders := map[int]string{
		212: "brfn_cas_1f1", 213: "brfn_cas_2f1", 214: "brfn_cas_2f2",
		22: "tink", 23: "tink_shop", 26: "tink_ph", 218: "brfn_ph_2",
		70: "hrpr_town_1b", 199: "tepe_ruin_3b", 193: "tepe_ruin_1b1", 101: "ton_road_1_1",
		162: "ton_ruin_aqu1", 459: "sudo_test",
		211: "brfn_town_3_a", 252: "brdr_town_ym", 423: "goma_ep", 135: "ayty_ivnt_1",
	}
	got := map[int]areaName{}
	for _, n := range areaNames(folders, map[string]*gameNames{"de": fakeNames(true), "en": fakeNames(false)}, nil) {
		got[n.Area] = n
	}
	want := map[int][2]string{
		212: {"Schloss Belinsk – EG", "Belinsk Castle – 1F"},
		213: {"Schloss Belinsk – 1. Etg., Raum 1", "Belinsk Castle – 2F, room 1"},
		22:  {"Tüftlers Laden", "Patcher's Place"},
		23:  {"Tüftlers Laden – Laden", "Patcher's Place – Shop"},
		26:  {"Tüftlers Laden – Haus", "Patcher's Place – House"},
		218: {"Belinsk – Haus 2", "Belinsk – House 2"},
		70:  {"Harapa – Abschnitt 1 (begrünt)", "Harapa – Part 1 (green)"},
		211: {"Belinsk – Abschnitt 3", "Belinsk – Part 3"}, // its letter is no version
		252: {"Grenzstadt – Traum", "Border Town – Dream"},
		423: {"Heimat der Krieger von Vale – Epilog", "Lookout Cabin – Epilogue"},
		135: {"Ayuthay – Abschnitt 1 (Szene)", "Ayuthay – Part 1 (scene)"},
		199: {"Ruinen von Tepe – Untergrund, U3", "Teppe Ruins – Underground, B3"},
		101: {"Wolkenpfad – Abschnitt 1-1", "Clouds of Passaj – Part 1-1"},
		162: {"Ruinen am Schroffgipfel – Wassermann 1", "Craggy Peak Ruins – Aquarius 1"},
		459: {"sudo_test", "sudo_test"},
	}
	for a, w := range want {
		if d, e := label(got[a], "de"), label(got[a], "en"); d != w[0] || e != w[1] {
			t.Errorf("area %d (%s): got %q / %q, want %q / %q", a, folders[a], d, e, w[0], w[1])
		}
	}
	if got[213].Key != got[212].Key || got[213].Key == got[218].Key {
		t.Errorf("place keys: castle %q %q, town %q", got[212].Key, got[213].Key, got[218].Key)
	}
	if !(got[22].Ord < got[212].Ord && got[212].Ord < got[218].Ord) {
		t.Errorf("story order: %d %d %d", got[22].Ord, got[212].Ord, got[218].Ord)
	}
}

func TestAreaNamesWithoutROMText(t *testing.T) {
	// a ROM without German: the table's names and the game's way of writing floors
	ns := areaNames(map[int]string{8: "goma_room_1f1", 9: "goma_room_2f1", 7: "goma_room_1b1"}, map[string]*gameNames{}, nil)
	w := map[int]string{8: "Heimat der Krieger von Vale – EG", 9: "Heimat der Krieger von Vale – 1. Etg.", 7: "Heimat der Krieger von Vale – U1"}
	for _, n := range ns {
		if label(n, "de") != w[n.Area] {
			t.Errorf("area %d: %q, want %q", n.Area, label(n, "de"), w[n.Area])
		}
		if !strings.HasPrefix(label(n, "en"), "Lookout Cabin – ") {
			t.Errorf("area %d en: %q", n.Area, label(n, "en"))
		}
	}
}

func TestSceneText(t *testing.T) {
	field := make([]string, sceneGlossBase+200)
	field[sceneGlossBase+64] = "Belinsk"
	field[sceneGlossBase+65] = "Ein langer Satz,\nder kein Name ist"
	if s := sceneText("Schloss {F01C}@", field); s != "Schloss Belinsk" {
		t.Errorf("got %q", s)
	}
	if s := sceneText("{F01C}A", field); s != "" {
		t.Errorf("a sentence as name: %q", s)
	}
	if s := sceneText("{F01C}\u00ff", field); s != "" {
		t.Errorf("an empty word as name: %q", s)
	}
}

func TestOrtDefs(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range ortDefs {
		if seen[d.prefix] {
			t.Errorf("prefix %q twice", d.prefix)
		}
		seen[d.prefix] = true
		if d.scene > 83 || d.de == "" || d.en == "" || (d.scene < 0 && d.ord == 0) {
			t.Errorf("row %+v", d)
		}
	}
	if d := findOrt("brfn_ruin_7b3"); d == nil || d.scene != 41 {
		t.Errorf("brfn_ruin_7b3: %+v", d)
	}
	if d := findOrt("gnp_cave_sec"); d == nil || d.scene != 22 {
		t.Errorf("gnp_cave_sec: %+v", d)
	}
}

func TestMusikNamen(t *testing.T) {
	if m := musikNameOf(22, "SEQ_MURA1"); m.de != "Dorf" || m.en != "Village" || m.gruppe != "stadt" {
		t.Errorf("SEQ_MURA1: %+v", m)
	}
	if m := musikNameOf(90, "SEQ_90"); m.de != "Stück 90" || m.en != "Piece 90" || m.gruppe != "andere" {
		t.Errorf("unknown: %+v", m)
	}
	groups := map[string]bool{"stadt": true, "dungeon": true, "kampf": true, "story": true, "welt": true, "jingle": true}
	for k, m := range musikNamen {
		if !strings.HasPrefix(k, "SEQ_") || m.de == "" || m.en == "" || !groups[m.gruppe] {
			t.Errorf("%s: %+v", k, m)
		}
	}
}

func TestAreaScenes(t *testing.T) {
	// the game's table names an area after another place than its prefix:
	// the name and the place key follow the game, the prefix's own part goes
	folders := map[int]string{35: "goma_road_3", 33: "goma_road_1", 349: "tepe_ruin_4b3", 29: "et_1", 5: "goma_pict_pm", 436: "goma_pict_pm", 444: "et_1"}
	scenes := map[int]int{35: 16, 33: 17, 349: 69, 29: 12, 5: 5, 436: 83, 444: 12}
	got := map[int]areaName{}
	for _, n := range areaNames(folders, map[string]*gameNames{}, scenes) {
		got[n.Area] = n
	}
	want := map[int][2]string{
		35:  {"Platz der Holzfäller – Abschnitt 3", "Carver's Lumberyard – Part 3"},
		33:  {"Goma-Hochland – Abschnitt 1", "Goma Highlands Road – Part 1"},
		349: {"Verlassene Insel (Ruinen) – U4, Raum 3", "Lonely Island Ruins – B4, room 3"},
		29:  {"Merkur-Areal", "Mercury Area"},
		5:   {"Bilderbuch (Vorgeschichte)", "Picture book (prologue)"}, // the game's entry is a working title
		436: {"Bilderbuch (Vorgeschichte) – Abspann", "Picture book (prologue) – Credits"},
		444: {"Merkur-Areal – E3-Demo", "Mercury Area – E3 demo"},
	}
	for a, w := range want {
		if d, e := label(got[a], "de"), label(got[a], "en"); d != w[0] || e != w[1] {
			t.Errorf("area %d (%s): got %q / %q, want %q / %q", a, folders[a], d, e, w[0], w[1])
		}
	}
	if got[35].Key == got[33].Key || got[35].Ord != 16 {
		t.Errorf("lumberyard grouped with the road: %+v %+v", got[35], got[33])
	}
	if got[5].Key != got[436].Key {
		t.Errorf("picture book keys: %q %q", got[5].Key, got[436].Key)
	}
	for a, st := range areaStates {
		if st.de == "" || st.en == "" || a < 3 || a >= areaRows {
			t.Errorf("state of area %d: %+v", a, st)
		}
	}
}
