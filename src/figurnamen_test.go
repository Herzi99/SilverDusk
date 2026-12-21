package main

import "testing"

// TestFigDefs: every named model belongs to one of the three groups, the
// models without a character number are named, and only party members
// 2–7 and those models get a character number of their own when built.
func TestFigDefs(t *testing.T) {
	for m, d := range figDefs {
		if d.grp != grpParty && d.grp != grpStory && d.grp != grpBoss {
			t.Errorf("%s: group %q", m, d.grp)
		}
		if d.name.list == "" && d.look == "" {
			t.Errorf("%s: neither a name nor a word for it", m)
		}
		if figSkip[m] {
			t.Errorf("%s: named and skipped", m)
		}
	}
	for _, m := range extraModels {
		if _, ok := figDefs[m]; !ok {
			t.Errorf("extra model %s without a name", m)
		}
	}
	for c, want := range map[int]bool{0: false, 1: false, 2: true, 7: true, 8: false, 100: false, 153: true, 103: true,
		extraCharBase - 1: false, extraCharBase: true, extraCharBase + len(extraModels): false} {
		if isFigureSlot(c) != want {
			t.Errorf("isFigureSlot(%d) = %v", c, !want)
		}
	}
	for p, tw := range partyFieldChar {
		if isFigureSlot(p) || !isFigureSlot(tw) || faceSource(tw) != p {
			t.Errorf("party member %d: placed as %d", p, tw)
		}
	}
}

// TestFigName: names come from the list in every language that has one;
// codes, line breaks and sentences are no names.
func TestFigName(t *testing.T) {
	lists := map[string]map[string][]string{"kernel": {
		"de": {"", "Matthew", "Kiara"},
		"en": {"", "Matthew", "Karis"},
		"fr": {"", "{F01C}5", "Kiara"},
		"es": {"", "Matt"},
	}}
	n := figName(lists, kName(2))
	if n["de"] != "Kiara" || n["en"] != "Karis" || n["fr"] != "Kiara" || len(n) != 3 {
		t.Errorf("Karis: %v", n)
	}
	if n := figName(lists, kName(1)); n["fr"] != "" || n["es"] != "Matt" {
		t.Errorf("Matthew: %v", n)
	}
	if figName(lists, figSource{}) != nil || figName(lists, kName(9)) != nil {
		t.Error("a name where the list has none")
	}
}

func TestTestFigure(t *testing.T) {
	for n, want := range map[string]bool{"flmodel/male01.narc": true, "flmodel/female04.narc": true,
		"flmodel/akiko_test00.narc": true, "flmodel/chibitest_02.narc": true, "flmodel/f_hrpr_old_m1.narc": false,
		"flmodel/male.narc": false, "flmodel/male012.narc": false, "flmodel/chibitest_03.narc": false} {
		if testFigure(n) != want {
			t.Errorf("testFigure(%s) = %v", n, !want)
		}
	}
}
