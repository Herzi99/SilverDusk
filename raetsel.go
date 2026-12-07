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

func raetselOK(id string) bool {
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
	for _, r := range pl.Raetsel {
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
		"truhe": {200, 60, 40, 255},
	}
	var out []katItem
	for _, t := range append(raetselTypes, struct{ ID, DE, EN string }{"truhe", "Truhe", "Chest"}) {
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
			p.Raetsel = append(p.Raetsel, PlanRaetsel{Typ: o.Typ[2:], X: o.X, Z: o.Z, Rot: o.Rot})
			continue
		}
		keep = append(keep, o)
	}
	p.Objekte = keep
}
