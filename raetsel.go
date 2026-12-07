package main

// Puzzle objects in built areas: rocks to push (Move) or lift (Lift),
// pillars to pound (Pound), vines to grow (Growth). They are object types
// of the game: model, textures and animations are copied from a map that
// has them (objimport.go), behaviour and collision come with the type's
// global .mdlr; the area lists them in its .inst file.

import (
	"errors"
	"fmt"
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
		f.Recs = append(f.Recs, InstRec{Kind: kindOf[r.Typ], Index: idx, Flag: 1,
			X: r.X, Y: ground(r.X, r.Z) - minY[r.Typ], Z: r.Z, SX: 1, SY: 1, SZ: 1, RotY: r.Rot, Raw: raw})
		idx++
	}
	a.rom.storePlain(fid, f.Build(), comp)
	return nil
}
