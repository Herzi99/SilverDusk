package main

// Puzzle objects in built areas: rocks to push (Move) or lift (Lift),
// pillars to pound (Pound), vines to grow (Growth). They are object types
// of the game: model, textures and animations are copied from a map that
// has them (objimport.go), behaviour and collision come with the type's
// global .mdlr; the area lists them in its .inst file.

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
)

// PlanRaetsel: a puzzle object of a built area.
type PlanRaetsel struct {
	Typ string  `json:"typ"`
	X   float64 `json:"x"`
	Z   float64 `json:"z"`
	Rot float64 `json:"rot,omitempty"`
	// idx: its index in the map's object list (set by placePuzzles); the
	// game addresses it as 40+idx in Psynergy events
	idx int32
	// gone: a barrier, moved away once this flag is set (schalter.go)
	gone int
}

// raetselTypes: the object types offered, with their names in the builder.
var raetselTypes = []struct {
	ID, DE, EN string
}{
	{"rock_move", "Fels zum Schieben (Move)", "Rock to push (Move)"},
	{"rock_lift", "Fels zum Heben (Lift)", "Rock to lift (Lift)"},
	{"crash_pillar", "Säule zum Einschlagen (Pound)", "Pillar to pound (Pound)"},
	{"tuta_grow_4up", "Ranke zum Wachsen (Growth)", "Vine to grow (Growth)"},
}

// raetselSources: maps whose object of that type works the way it is used
// here (the quarry took its pillars from goma_gake_3)
var raetselSources = map[string]string{"rock_move": "goma_gake_3", "tuta_grow_4up": "tink",
	"hr_ruin_swith": "hrpr_ruin_2", "hr_ruin_door": "hrpr_ruin_2"}

func raetselOK(id string) bool {
	if id == "hr_ruin_swith" || id == "hr_ruin_door" {
		return true
	}
	for _, t := range raetselTypes {
		if t.ID == id {
			return true
		}
	}
	return false
}

// placePuzzles copies the plan's puzzle object types into the area's map
// and writes them into its object list. ground gives the floor height.
func (a *App) placePuzzles(folder string, pl *Plan, ground func(x, z float64) float64) error {
	if len(pl.Raetsel) == 0 {
		return nil
	}
	if a.mapViews == nil {
		a.mapViews = map[string]mapView{}
	}
	minY := map[string]float64{}
	a.objectSource("")
	for n, m := range raetselSources {
		a.objSrc[n] = m
	}
	for _, r := range pl.Raetsel {
		if r.Typ == chestModel {
			if _, done := minY[r.Typ]; !done {
				if _, err := a.importNarcModel(folder, "flmodel/"+chestModel+".narc", chestModel); err != nil {
					return fmt.Errorf("Truhe: %w", err)
				}
				minY[r.Typ] = 0 // its origin is its bottom
			}
			continue
		}
		if !raetselOK(r.Typ) {
			return fmt.Errorf("Rätsel: unbekanntes Objekt %q", r.Typ)
		}
		if _, done := minY[r.Typ]; done {
			continue
		}
		res, err := a.importObject(folder, r.Typ)
		if err != nil {
			return fmt.Errorf("Rätsel %s: %w", r.Typ, err)
		}
		minY[r.Typ] = res.MinY
	}
	path := "mapdata/flmap/" + folder + "/" + folder + ".inst"
	fid, d, comp, ok := a.rom.loadPlain(path)
	if !ok {
		return errors.New("Rätsel: das Gebiet hat keine Objektliste")
	}
	f, err := ParseInst(d)
	if err != nil {
		return err
	}
	if len(f.Kinds) == 0 {
		return errors.New("Rätsel: die Objektliste des Gebiets ist leer")
	}
	kindOf := map[string]int{}
	for i, k := range f.Kinds {
		kindOf[k.Name] = i
	}
	for name := range minY {
		g, err := a.kindGap(folder, name)
		if err != nil {
			return err
		}
		if i, ok := kindOf[name]; ok {
			f.Kinds[i].Gap = g
			continue
		}
		f.Kinds = append(f.Kinds, InstKind{Type: 0, Name: name, Gap: g})
		kindOf[name] = len(f.Kinds) - 1
	}
	raw := make([]byte, 0x4c)
	for i := 0x44; i < 0x4c; i++ {
		raw[i] = 0xFF
	}
	idx := int32(0)
	for _, r := range f.Recs {
		if r.Index >= idx {
			idx = r.Index + 1
		}
	}
	for i := range pl.Raetsel {
		r := pl.Raetsel[i]
		pl.Raetsel[i].idx = idx
		// the record holds rotations about x, y, z at 0x20, 0x24, 0x28
		// (65536 = 360°); the turn on the ground is the one about y
		rr := append([]byte(nil), raw...)
		le.PutUint32(rr[0x24:], uint32(int32(math.Round(r.Rot*65536/360)))&0xFFFF)
		f.Recs = append(f.Recs, InstRec{Kind: kindOf[r.Typ], Index: idx, Flag: 1,
			X: r.X, Y: ground(r.X, r.Z) - minY[r.Typ], Z: r.Z, SX: 1, SY: 1, SZ: 1, Raw: rr})
		idx++
	}
	a.rom.storePlain(fid, f.Build(), comp)
	return nil
}

// raetselIcon: a plain round marker for the builder (the objects' models
// are not part of a map's ground, so the catalogue cannot draw them).
func raetselIcon(c color.RGBA) []byte {
	const n = 48
	im := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := math.Hypot(float64(x)-n/2+0.5, float64(y)-n/2+0.5)
			switch {
			case d < n/2-5:
				im.Set(x, y, c)
			case d < n/2-1:
				im.Set(x, y, color.RGBA{30, 20, 10, 255})
			}
		}
	}
	var b bytes.Buffer
	png.Encode(&b, im)
	return b.Bytes()
}

// raetselKat: catalogue entries "r:<type>" for the builder.
func raetselKat() []katItem {
	cols := map[string]color.RGBA{
		"rock_move": {230, 150, 40, 255}, "rock_lift": {215, 205, 185, 255},
		"crash_pillar": {120, 90, 50, 255}, "tuta_grow_4up": {70, 160, 60, 255},
		"truhe": {200, 60, 40, 255}, "schalter": {60, 120, 220, 255},
		"sperre_tor": {110, 110, 120, 255}, "sperre_fels": {150, 140, 120, 255},
	}
	var out []katItem
	extra := []struct{ ID, DE, EN string }{{"truhe", "Truhe", "Chest"}, {"schalter", "Schalter", "Switch"},
		{"sperre_tor", "Sperre: Tor", "Barrier: gate"}, {"sperre_fels", "Sperre: Felsbrocken", "Barrier: boulder"}}
	for _, t := range append(append([]struct{ ID, DE, EN string }{}, raetselTypes...), extra...) {
		png := raetselIcon(cols[t.ID])
		out = append(out, katItem{ID: "r:" + t.ID, Name: t.DE, W: 1.6, D: 1.6,
			Icon: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
			Box:  [4]float64{-0.8, -0.8, 0.8, 0.8}, Art: "raetsel"})
	}
	return out
}

// splitRaetsel moves the plan's "r:<type>" objects into its puzzle list.
func (p *Plan) splitRaetsel() {
	var keep []PlanObj
	for _, o := range p.Objekte {
		if strings.HasPrefix(o.Typ, "r:") {
			r := PlanRaetsel{Typ: o.Typ[2:], X: o.X, Z: o.Z, Rot: o.Rot}
			if r.Typ == "rock_move" { // on a cell centre, as the Move cells are
				r.X, r.Z = math.Floor(r.X)+0.5, math.Floor(r.Z)+0.5
			}
			p.Raetsel = append(p.Raetsel, r)
			continue
		}
		keep = append(keep, o)
	}
	p.Objekte = keep
}

// moveReach: how far (cells) around a Move rock it may be pushed
const moveReach = 5

// puzzleEvents: what makes the objects answer Psynergy: for a Move rock a
// Psynergy row (Move = 1) and a row of type 5 on its object number, as the
// quarry has them.
func (pl *Plan) puzzleEvents() []areaEvent {
	var ev []areaEvent
	for _, r := range pl.Raetsel {
		if r.Typ == "rock_move" {
			id := uint16(40 + r.idx)
			ev = append(ev, psyRow(1, id, 0, 0), areaEvent{Type: 5, ID: id, Facing: -1, Action: 2})
		}
	}
	return ev
}

// moveCells: the cells Move rocks may stand on (attr 0x201, id
// 0x1e000014): every walkable cell at the rock's height within moveReach.
// A rock's own cell must be one of them, or it cannot be grabbed.
func (pl *Plan) moveCells(t *planTerr) []areaCell {
	seen := map[[2]float64]bool{}
	var cs []areaCell
	for _, r := range pl.Raetsel {
		if r.Typ != "rock_move" {
			continue
		}
		h := t.hcell(r.X, r.Z)
		for dz := -moveReach; dz <= moveReach; dz++ {
			for dx := -moveReach; dx <= moveReach; dx++ {
				x, z := r.X+float64(dx), r.Z+float64(dz)
				k := [2]float64{x, z}
				if seen[k] {
					continue
				}
				switch t.ground(x, z) {
				case gMauer, gMeer, gKanal, 0:
					continue
				}
				if (dx != 0 || dz != 0) && (t.blocked(x, z) || math.Abs(t.hcell(x, z)-h) > 0.1) {
					continue
				}
				seen[k] = true
				cs = append(cs, areaCell{x, h, z, 0x201, 0x1e000014})
			}
		}
	}
	return cs
}
