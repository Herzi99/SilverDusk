package main

import (
	"os"
	"strings"
	"testing"
)

// TestNamenROM: with a ROM (env ROM), every place of the editor's lists has
// a name from the game or the table, and every piece of music a name.
func TestNamenROM(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("no ROM:", err)
	}
	if err := useMapLayout(r); err != nil {
		t.Fatal(err)
	}
	// the game's own table of place names per area, the same on EU and US
	scenes := r.readAreaScenes()
	if scenes == nil {
		t.Fatal("the scene table was not found")
	}
	for a, w := range map[int]int{3: 3, 4: 4, 5: 5, 22: 9, 29: 12, 35: 16, 42: 18, 62: 20, 72: 24, 99: 27, 206: 42,
		227: 45, 263: 52, 286: 55, 297: 56, 298: 57, 316: 59, 337: 66, 349: 69, 423: 4, 429: 83, 438: 95, 444: 12} {
		if scenes[a] != w {
			t.Errorf("area %d: scene %d, want %d", a, scenes[a], w)
		}
	}
	names := map[int]areaName{}
	for _, n := range areaNameList(r) {
		names[n.Area] = n
	}
	dd, err := ddPlacesData(r)
	if err != nil {
		t.Fatal(err)
	}
	// every area of a place's row is named after the game's place, or the
	// row's place where the game has only a working title; the folder words
	// for versions of a place (iv, ivnt, ep, ym) always come with a state
	labels := map[string]int{}
	for a, n := range names {
		d := findOrt(n.Map)
		if d == nil {
			continue
		}
		s := scenes[a]
		if c, ok := sceneCopies[s]; ok {
			s = c
		}
		if sceneIsName(s) {
			// the table's names (for ROMs without the language) are the game's
			de, en := sceneFallback(s, d)
			for _, l := range r.romLangs() {
				if w := map[string]string{"de": de, "en": en}[l.Code]; w != "" && n.Ort[l.Code] != w {
					t.Errorf("area %d (%s): the game says %q, the table %q", a, n.Map, n.Ort[l.Code], w)
				}
			}
		}
		for _, w := range strings.Split(strings.TrimPrefix(n.Map, d.prefix), "_") {
			if w == "iv" || w == "ivnt" || w == "ep" || w == "ym" {
				if _, ok := areaStates[a]; !ok {
					t.Errorf("area %d (%s): a version without a state", a, n.Map)
				}
			}
		}
		for _, l := range nameLangs {
			k := l + "|" + n.Ort[l] + "|" + n.Teil[l]
			if b, ok := labels[k]; ok {
				t.Errorf("areas %d and %d: the same name %q", b, a, k)
			}
			labels[k] = a
		}
	}
	for _, p := range dd {
		if p.Area >= areaRows {
			continue // behind the area table: not a place of the game
		}
		n, ok := names[p.Area]
		if !ok || n.Ort["de"] == "" || n.Ort["en"] == "" || n.Ort["de"] == p.Map {
			t.Errorf("area %d (%s) without a name: %+v", p.Area, p.Map, n)
		}
	}
	ms, err := musicList(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		if m.Name != "" && m.Gruppe == "andere" {
			t.Errorf("piece %d %s without a name", m.Nr, m.Name)
		}
	}
	t.Logf("%d places, %d pieces", len(dd), len(ms))
}
