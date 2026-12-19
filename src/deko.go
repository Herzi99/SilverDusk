package main

// Decoration pieces of all of Dark Dawn's towns for the catalogue:
// moddata/deko.json (made by a generator from the loose things the set
// houses leave out: lamps, fences, barrels, firewood, signs, posts …,
// propclean.go). Each is a box of a town map with the textures of its
// thing; it joins the catalogue when the program starts.

import (
	"encoding/json"
	"fmt"
)

type dekoEntry struct {
	ID   string   `json:"id"`
	Src  string   `json:"src"`
	Art  string   `json:"art"` // what it is (German)
	X0   float64  `json:"x0"`
	Z0   float64  `json:"z0"`
	X1   float64  `json:"x1"`
	Z1   float64  `json:"z1"`
	GY   float64  `json:"gy"`
	Texs []string `json:"texs"`
	From string   `json:"from"` // the catalogue house it stood at
}

var dekoEntries []dekoEntry

func init() {
	raw, err := modData.ReadFile("moddata/deko.json")
	if err != nil {
		return
	}
	if err := json.Unmarshal(raw, &dekoEntries); err != nil {
		panic("moddata/deko.json: " + err.Error())
	}
	nr := map[string]int{}
	for _, d := range dekoEntries {
		ort := placeOfMap(d.Src)
		nr[ort+d.Art]++
		kB[d.ID] = kBuild{
			name: fmt.Sprintf("%s: %s %d", ort, d.Art, nr[ort+d.Art]),
			src:  d.Src, x0: d.X0, z0: d.Z0, x1: d.X1, z1: d.Z1, gy: d.GY, block: 0.5,
			texs: d.Texs, turn: true,
		}
	}
}

// isDeko: a decoration piece (keeps all of itself: it is the small thing)
func isDeko(id string) bool { return len(id) > 2 && id[:2] == "d_" }
