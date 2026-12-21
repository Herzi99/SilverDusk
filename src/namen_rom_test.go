package main

import (
	"os"
	"testing"
)

// TestNamenROM: with a ROM (env ROM), every place of the editor's lists has
// a name from the game or the table, and every piece of music a name.
func TestNamenROM(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("no ROM:", err)
	}
	names := map[int]areaName{}
	for _, n := range areaNameList(r) {
		names[n.Area] = n
	}
	dd, err := ddPlacesData(r)
	if err != nil {
		t.Fatal(err)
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
