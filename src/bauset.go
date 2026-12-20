package main

// Houses of all of Dark Dawn's towns for the building set: moddata/bauset.json
// (made by bauset_gen_test.go from the door survey of tools/doorsurvey.py).
// Each house is a rectangle of a town map with its door; it joins the
// catalogue (kB) and the doors (kDoors) when the program starts.

import (
	"encoding/json"
	"fmt"
)

type bausetDoor struct {
	EX      float64 `json:"ex"`
	EZ      float64 `json:"ez"`
	Dir     uint32  `json:"dir"`
	PX      float64 `json:"px"`
	PZ      float64 `json:"pz"`
	In      int     `json:"in"`
	InEnt   int     `json:"inEnt"`
	Back    []int   `json:"back"`
	BackEnt int     `json:"backEnt"`
}

type bausetHouse struct {
	ID     string     `json:"id"`
	Src    string     `json:"src"`
	Town   string     `json:"town"`
	Nr     int        `json:"nr"`
	X0     float64    `json:"x0"`
	Z0     float64    `json:"z0"`
	X1     float64    `json:"x1"`
	Z1     float64    `json:"z1"`
	GY     float64    `json:"gy"`
	Door   bausetDoor `json:"door"`
	Ground []string   `json:"ground,omitempty"` // floor textures of the source left out
	Off    bool       `json:"off,omitempty"`    // checked and not usable
}

// town families -> names in the catalogue: the game's own German place
// names (msg_field: the names its towns' people use for their town)
var bausetTowns = map[string]string{
	"ayty_": "Ayuthay", "brfn_town_": "Belinsk", "brdr_town": "Grenzstadt", "ccho_": "Kaocho",
	"cmpa_": "Champa", "crid_town_": "Passaj", "crma_vlg_": "Kolima", "harn_vlg": "Harin",
	"saha_town": "Saha", "tnfn_town_": "Tonfan", "ymti_vlg_": "Yamata", "trya_vlg": "Te Rya",
	"urgo_town": "Hafen von Rago", "wdmn_vlg": "Platz der Holzfäller", "tink": "Tüftlers Laden", "hrpr_town_": "Harapa",
}

// mapPlaces: where maps are in the game (map folder prefix -> place), as
// the game's own texts name them (the place names its people use in each
// map family's dialogue); families not sure of are left out and shown by
// their folder. The longest prefix wins.
var mapPlaces = map[string]string{
	"hrpr_ruin_": "Ruinen von Harapa", "goma_": "Goma-Gebirge", "oha_": "Oka-Ruinen",
	"tnfn_ph_": "Tonfan", "wdmn_vlg_ph_": "Platz der Holzfäller", "tink_": "Tüftlers Laden",
	"crma_vlg_": "Kolima", "ymti_vlg_": "Yamata", "cmpa_": "Champa", "trya_": "Te Rya",
	"kym_cave_": "Höhle bei Tüftlers Laden", "hksi_srin_": "Schneewehen-Schrein",
	"ayty": "Ayuthay", "brfn": "Belinsk", "brdr": "Grenzstadt", "ccho": "Kaocho", "cmpa": "Champa",
	"crid": "Passaj", "crma": "Kolima", "harn": "Harin", "saha": "Saha", "tnfn": "Tonfan",
	"ymti": "Yamata", "trya": "Te Rya", "urgo": "Hafen von Rago", "wdmn": "Platz der Holzfäller",
	"tink": "Tüftlers Laden", "hrpr": "Harapa", "goma": "Goma-Gebirge", "oha": "Oka-Ruinen",
	"alcm": "Alchemieschmiede", "apl": "Apollo", "barai": "Tempel von Barai", "tepe": "Ruinen von Tepe",
	"urbrs": "Ouroboros", "yume": "Baum der Träume",
}

// placeOfMap: the place in the game a map belongs to, for the catalogue's
// origin and sorting.
func placeOfMap(folder string) string {
	best, name := "", ""
	for _, m := range []map[string]string{bausetTowns, mapPlaces} {
		for k, v := range m {
			if len(k) > len(best) && len(folder) >= len(k) && folder[:len(k)] == k {
				best, name = k, v
			}
		}
	}
	if name == "" {
		return folder
	}
	return name
}

func bausetTownName(fam string) string {
	best := ""
	for k := range bausetTowns {
		if len(k) > len(best) && len(fam) >= len(k) && fam[:len(k)] == k {
			best = k
		}
	}
	if best == "" {
		return fam
	}
	return bausetTowns[best]
}

var bausetHouses []bausetHouse

// bausetLoose: textures of the loose things around the set houses in their
// towns (barrels, jugs, small wares, flower beds, the brook's edge, bushes):
// they stood in the house's box and came along with it (Saha, Harun).
var bausetLoose = []string{"taru", "tubo", "komono", "komono1", "kadan", "flowar", "ha01", "bg1", "brook_edge",
	// firewood, fences, bushes, posts, flowers, sacks, rubble (Kaocho,
	// Yamata, Ayuthay, Kolima, Belinsk)
	"ccho_t_maki", "ccho_saku01", "leaf01", "leaf02", "leaf03", "hasira_02", "obj_flower", "hukuro", "brhn_opr05"}

func init() {
	raw, err := modData.ReadFile("moddata/bauset.json")
	if err != nil {
		return
	}
	if err := json.Unmarshal(raw, &bausetHouses); err != nil {
		panic("moddata/bauset.json: " + err.Error())
	}
	nr := map[string]int{}
	for _, h := range bausetHouses {
		if h.Off {
			continue
		}
		id := "b_" + h.ID
		town := bausetTownName(h.Town)
		nr[town]++
		kB[id] = kBuild{
			name: fmt.Sprintf("%s: Haus %d", town, nr[town]),
			src:  h.Src, x0: h.X0, z0: h.Z0, x1: h.X1, z1: h.Z1, gy: h.GY, block: 0.8,
			ground: append(append([]string(nil), h.Ground...), bausetLoose...), flatGround: true,
		}
		d := h.Door
		kDoors[id] = []kDoor{{d.EX, d.EZ, d.Dir, d.PX, d.PZ, d.In, d.InEnt, d.Back, d.BackEnt}}
	}
}

// placeTable: every map folder prefix with its place, for the builder.
func placeTable() map[string]string {
	t := map[string]string{}
	for _, m := range []map[string]string{mapPlaces, bausetTowns} {
		for k, v := range m {
			t[k] = v
		}
	}
	return t
}
