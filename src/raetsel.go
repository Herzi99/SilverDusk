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
	// show: kept under the ground until this flag is set (an opened chest;
	// schalter.go)
	show int
	// Flag: the story flag a vine (Growth) or pillar (Crush) sets when the
	// Psynergy has worked on it; given by the builder
	Flag int `json:"merker,omitempty"`
	// scale: the object's size (0: as the game has it); lift: how far
	// above the floor it stands; vortex: a Psynergy Vortex (wirbel.go)
	scale, lift float64
	vortex      *PlanWirbel
}

// raetselTypes: the object types offered, with their names in the builder.
var raetselTypes = []struct {
	ID, DE, EN string
}{
	{"rock_move", "Fels zum Schieben (Move)", "Rock to push (Move)"},
	{"rock_lift", "Felsbrocken (ohne Psynergy)", "Boulder (no Psynergy)"},
	{"crash_pillar", "Säule zum Einschlagen (Crush)", "Pillar to smash (Crush)"},
	{"tuta_grow_4up", "Ranke zum Wachsen (Growth)", "Vine to grow (Growth)"},
}

// raetselSources: maps whose object of that type works the way it is used
// here (the quarry took its pillars from goma_gake_3)
var raetselSources = map[string]string{"rock_move": "goma_gake_3", "tuta_grow_4up": "tink",
	"hr_ruin_swith": "hrpr_ruin_2", "hr_ruin_door": "hrpr_ruin_2"}

func raetselOK(id string) bool {
	if id == "hr_ruin_swith" || id == "hr_ruin_door" || id == vortexModel {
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
		if r.Typ == chestModel || r.Typ == chestOpen {
			if _, done := minY[r.Typ]; !done {
				if _, err := a.importNarcModel(folder, "flmodel/"+chestModel+".narc", r.Typ); err != nil {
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
		sc := r.scale
		if sc <= 0 {
			sc = 1
		}
		y := ground(r.X, r.Z) - minY[r.Typ]*sc + r.lift
		f.Recs = append(f.Recs, InstRec{Kind: kindOf[r.Typ], Index: idx, Flag: 1,
			X: r.X, Y: y, Z: r.Z, SX: sc, SY: sc, SZ: sc, Raw: rr})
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
		if o.Typ == vortexKatID {
			p.Raetsel = append(p.Raetsel, vortexRaetsel(o))
			continue
		}
		if strings.HasPrefix(o.Typ, "r:") {
			r := PlanRaetsel{Typ: o.Typ[2:], X: o.X, Z: o.Z, Rot: o.Rot, Flag: o.Merker}
			if r.Typ == "rock_move" { // on a cell centre, as the Move cells are
				r.X, r.Z = math.Floor(r.X)+0.5, math.Floor(r.Z)+0.5
			}
			if r.Typ == "crash_pillar" && r.Flag > 0 { // smashed: gone, as a barrier
				r.gone = r.Flag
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

// Psynergy numbers in event rows (bits 8–15 of type 6), as the game's own
// areas use them: Move on rocks, Growth on vines, Crush on crash objects.
const (
	psyMove   = 1
	psyGrowth = 3
	psyCrush  = 14
)

// puzzleEvents: what makes the objects answer Psynergy. A Move rock gets a
// Psynergy row and a row of type 5 on its object number, as the quarry has
// them; a vine a Growth row whose routine (growcode.go) plays its growing
// and sets its flag; a pillar a Crush row whose callback sets its flag (the
// area's frame routine then moves it into the ground, as barriers).
// cbBase is the number of mission callbacks before these.
func (pl *Plan) puzzleEvents(cbBase int) ([]areaEvent, [][]mCase) {
	var ev []areaEvent
	var cbs [][]mCase
	for _, r := range pl.Raetsel {
		id := uint16(40 + r.idx)
		switch {
		case r.Typ == "rock_move":
			ev = append(ev, psyRow(psyMove, id, 0, 0), areaEvent{Type: 5, ID: id, Facing: -1, Action: 2})
		case r.Typ == "tuta_grow_4up" && r.Flag > 0:
			ev = append(ev, psyRow(psyGrowth, id, uint16(r.Flag), growCb(uint16(r.Flag))))
		case r.Typ == "crash_pillar" && r.Flag > 0:
			ev = append(ev, psyRow(psyCrush, id, uint16(r.Flag), codeMark|uint32(cbBase+len(cbs))))
			cbs = append(cbs, []mCase{{Ops: []mOp{{Kind: "flag", A: r.Flag}}}})
		}
	}
	return ev, cbs
}

// vineFace: the way a vine faces (away from its wall), from its turn:
// 0° faces +z (south), 90° faces +x.
func vineFace(rot float64) (dx, dz float64) {
	a := rot * math.Pi / 180
	return math.Round(math.Sin(a)), math.Round(math.Cos(a))
}

// vineSpot: where a vine placed in this cell stands: at the foot of the
// wall behind it (the cell edge toward the higher ground), and the heights
// of its foot and of the ground it leads up to.
func vineSpot(r PlanRaetsel, t *planTerr) (x, z, wx, wz, yb, yt float64) {
	dx, dz := vineFace(r.Rot)
	cx, cz := math.Floor(r.X)+0.5, math.Floor(r.Z)+0.5
	wx, wz = cx-dx*0.5, cz-dz*0.5 // the wall line
	yb = t.hcell(cx, cz)
	yt = t.hcell(cx-dx, cz-dz)
	return wx + dx*0.1, wz + dz*0.1, wx, wz, yb, yt
}

// growCells: the climbing cells of every vine: a top cell on the higher
// ground, cells up the wall, and a foot cell; armed by the vine's flag.
func (pl *Plan) growCells(t *planTerr) []areaCell {
	var cs []areaCell
	for _, r := range pl.Raetsel {
		if r.Typ != "tuta_grow_4up" || r.Flag <= 0 {
			continue
		}
		dx, dz := vineFace(r.Rot)
		_, _, wx, wz, yb, yt := vineSpot(r, t)
		if yt-yb < 1 {
			continue
		}
		ep := (0x4000|uint32(r.Flag))<<16 | 0x0201
		cs = append(cs, areaCell{wx - dx*0.5, yt, wz - dz*0.5, ep, 0x400000})
		for y := yt - 0.5; y > yb; y-- {
			cs = append(cs, areaCell{wx, y, wz, 0x202, 0})
		}
		cs = append(cs, areaCell{wx + dx*0.5, yb, wz + dz*0.5, ep, 0x400000})
	}
	return cs
}

// snapVines puts every vine at the foot of the wall behind it.
func (pl *Plan) snapVines(t *planTerr) {
	for i, r := range pl.Raetsel {
		if r.Typ == "tuta_grow_4up" {
			pl.Raetsel[i].X, pl.Raetsel[i].Z, _, _, _, _ = vineSpot(r, t)
		}
	}
}

// vineFlags: the flags of the vines (one grow routine each)
func (pl *Plan) vineFlags() []uint16 {
	var fs []uint16
	for _, r := range pl.Raetsel {
		if r.Typ == "tuta_grow_4up" && r.Flag > 0 {
			fs = append(fs, uint16(r.Flag))
		}
	}
	return fs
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
