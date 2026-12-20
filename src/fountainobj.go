package main

// Flowing water for the fountain (Ayuthay's basin, stadtplan.go objProps):
// Ayuthay sets its spouting water as an object of its own (ayty_fountain,
// a model with joint and texture animations, 0.63 of its size, 0.2 over
// the basin's ground in its middle), and lets the basin's water surface
// (material lambert162, texture water_ref) move with a texture animation
// of the map itself. Both come along here.

import (
	"bytes"
	"errors"
)

const (
	fountainObj      = "ayty_fountain"
	fountainObjScale = 0.63
	fountainObjUp    = 0.2
)

// placeFountains puts the spouting water into every fountain of the plan
// and lets the basins' water move. ground gives the floor height.
func (a *App) placeFountains(folder string, objs []PlanObj, ground func(x, z float64) float64) error {
	var fs []PlanObj
	for _, o := range objs {
		if o.Typ == "brunnen" {
			if o.R < 1.5 {
				o.R = 3.4
			}
			fs = append(fs, o)
		}
	}
	if len(fs) == 0 {
		return nil
	}
	a.objectSource("")
	a.objSrc[fountainObj] = "ayty_center_a"
	if _, err := a.importObject(folder, fountainObj); err != nil {
		return err
	}
	if err := a.fountainSprayAlpha(folder); err != nil {
		return err
	}
	own, err := a.fountainSurface(folder)
	if err != nil {
		return err
	}
	if err := a.fountainWaterLook(folder); err != nil {
		return err
	}
	path := "mapdata/flmap/" + folder + "/" + folder + ".inst"
	fid, d, comp, ok := a.rom.loadPlain(path)
	if !ok {
		return errors.New("Brunnen: das Gebiet hat keine Objektliste")
	}
	f, err := ParseInst(d)
	if err != nil {
		return err
	}
	g, err := a.kindGap(folder, fountainObj)
	if err != nil {
		return err
	}
	kind := -1
	for i, k := range f.Kinds {
		if k.Name == fountainObj {
			kind = i
			f.Kinds[i].Gap = g
		}
	}
	if kind < 0 {
		f.Kinds = append(f.Kinds, InstKind{Type: 1, Name: fountainObj, Gap: g})
		kind = len(f.Kinds) - 1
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
	for _, o := range fs {
		sc := o.R / fountainR
		k := fountainObjScale * sc
		f.Recs = append(f.Recs, InstRec{Kind: kind, Index: idx, Flag: 1,
			X: o.X, Y: ground(o.X, o.Z) + fountainObjUp*sc, Z: o.Z, SX: k, SY: k, SZ: k,
			Raw: append([]byte(nil), raw...)})
		idx++
	}
	// the header says which animation files hold entries (0) and which
	// also one for the map itself (2); 0xFF: none
	for i, ext := range []string{".nsbca", ".nsbma", ".nsbta", ".nsbtp", ".nsbva"} {
		if ext == ".nsbta" && own {
			f.Header[i] = 2
			continue
		}
		if f.Header[i] != 0xFF {
			continue
		}
		if names := animNames(a.rom, folder, ext); len(names) > 0 {
			f.Header[i] = 0
		}
	}
	a.rom.storePlain(fid, f.Build(), comp)
	return nil
}

func animNames(r *ROM, folder, ext string) []string {
	_, d, _, ok := r.loadPlain("mapdata/flmap/" + folder + "/" + folder + ext)
	if !ok || len(d) < 16 || d[0] < 'A' {
		return nil
	}
	nf, err := parseNFile(d)
	if err != nil || len(nf.Blocks) == 0 {
		return nil
	}
	b, err := parseNBlock(nf.Blocks[0], 0)
	if err != nil {
		return nil
	}
	return b.Dict.Names
}

// fountainSurface gives the map a texture animation of its own (named as
// its model 0) that moves the basins' water like Ayuthay's: Ayuthay's
// entry, its materials named as the pasted ones. Reports whether the map
// has one now. Model 0 is named as the map's folder first, as in the
// game's maps (a built town's keeps the name of the map it was made from).
func (a *App) fountainSurface(folder string) (bool, error) {
	if mid, md, comp, ok := a.rom.loadPlain(a.rom.mapModelPath(folder)); ok && len(folder) <= 16 {
		if mf, err := parseNFile(md); err == nil && len(mf.Blocks) > 0 {
			if mdl, err := parseNBlock(mf.Blocks[0], 0); err == nil && len(mdl.Dict.Names) > 0 && mdl.Dict.Names[0] != folder && mdl.item(folder) == nil {
				mdl.Dict.Names[0] = folder
				mf.Blocks[0] = mdl.build()
				a.rom.storePlain(mid, mf.build(), comp)
			}
		}
	}
	_, md, _, ok := a.rom.loadPlain(a.rom.mapModelPath(folder))
	if !ok {
		return false, nil
	}
	mf, err := parseNFile(md)
	if err != nil || len(mf.Blocks) == 0 {
		return false, nil
	}
	mdl, err := parseNBlock(mf.Blocks[0], 0)
	if err != nil || len(mdl.Dict.Names) == 0 {
		return false, nil
	}
	model0 := mdl.Dict.Names[0]
	// the pasted basin's water: material dl_lambert162… on water_ref
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return false, err
	}
	sp, err := modelPartsOf(m.file)
	if err != nil {
		return false, err
	}
	mb, err := parseMatBlock(m.file[sp.bo:], sp.matB)
	if err != nil {
		return false, err
	}
	water := ""
	for _, b := range mb.TexBinds {
		if b.Name != "water_ref" {
			continue
		}
		for _, id := range b.IDs {
			if n := mb.Names[id]; water == "" && len(n) >= 13 && n[:13] == "dl_lambert162" {
				water = n
			}
		}
	}
	if water == "" {
		return false, nil
	}
	_, sd, _, ok := a.rom.loadPlain("mapdata/flmap/ayty_center_a/ayty_center_a.nsbta")
	if !ok {
		return false, nil
	}
	sf, err := parseNFile(sd)
	if err != nil {
		return false, err
	}
	sb, err := parseNBlock(sf.Blocks[0], 0)
	if err != nil {
		return false, err
	}
	item := append([]byte(nil), sb.item("ayty_center_a")...)
	if len(item) < 0x10 {
		return false, nil
	}
	// the item's own dictionary of materials (at 8): keep its size, swap
	// the names (the other one, river_flash2, is not pasted)
	d, size, err := ParseNDict(item, 8)
	if err != nil {
		return false, err
	}
	for i, n := range d.Names {
		switch n {
		case "lambert162":
			d.Names[i] = water
		default:
			d.Names[i] = "dl_unused_" + string(rune('a'+i))
		}
	}
	nd := d.Build()
	if len(nd) != size {
		return false, errors.New("Brunnen: Wasseranimation hat eine andere Größe")
	}
	copy(item[8:], nd)
	fid, dd, comp, ok := a.rom.loadPlain("mapdata/flmap/" + folder + "/" + folder + ".nsbta")
	if !ok {
		return false, nil
	}
	f, err := parseNFile(dd)
	if err != nil || len(f.Blocks) == 0 {
		return false, nil
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil || !bytes.Equal([]byte(b.Magic), []byte(sb.Magic)) {
		return false, nil
	}
	if b.item(model0) == nil {
		// the map's own entry comes first (the object list's header says
		// only that there is one), the objects' after it (found by their
		// kind's index, set after this)
		b.add(model0, item)
		n := len(b.Dict.Names) - 1
		b.Dict.Names = append([]string{b.Dict.Names[n]}, b.Dict.Names[:n]...)
		b.Dict.Data = append([][]byte{b.Dict.Data[n]}, b.Dict.Data[:n]...)
		b.Of = append([]int{b.Of[n]}, b.Of[:n]...)
		f.Blocks[0] = b.build()
		a.rom.storePlain(fid, f.build(), comp)
	}
	return true, nil
}

// fountainSprayAlpha: the jet (material lambert9 of ayty_fountain: a
// column white to light blue by its vertex colours, ayty_plane) and its
// crown (lambert8, et_fountain_c) are drawn see-through, as water; the
// drops falling round it (lambert5) a little. The crown only faintly: drawn
// more solid it shows as a dark glassy ring over the jet in a built town.
func (a *App) fountainSprayAlpha(folder string) error {
	fid, d, comp, ok := a.rom.loadPlain(a.rom.mapModelPath(folder))
	if !ok {
		return nil
	}
	f, err := parseNFile(d)
	if err != nil {
		return err
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil {
		return err
	}
	blob := b.item(fountainObj)
	if blob == nil {
		return nil
	}
	matB := int(le.Uint32(blob[8:]))
	shpB := int(le.Uint32(blob[12:]))
	mb, err := parseMatBlock(blob, matB)
	if err != nil {
		return err
	}
	for i, n := range mb.Names {
		alpha := -1
		switch n {
		case "lambert9":
			alpha = 18
		case "lambert8":
			alpha = 6
		case "lambert5":
			alpha = 24
		}
		if alpha < 0 || len(mb.Records[i]) < 16 {
			continue
		}
		rec := mb.Records[i]
		pa := le.Uint32(rec[12:])
		le.PutUint32(rec[12:], pa&^(31<<16)|uint32(alpha)<<16)
	}
	nm := mb.build()
	if len(nm) != shpB-matB {
		return errors.New("Brunnen: Materialblock hat eine andere Größe")
	}
	nb := append([]byte(nil), blob...)
	copy(nb[matB:], nm)
	b.replaceItem(fountainObj, nb)
	f.Blocks[0] = b.build()
	a.rom.storePlain(fid, f.build(), comp)
	return nil
}

// Water in the basin: Ayuthay's water_ref is a white texture of streaks
// (alpha), laid over the blue basin floor (ayty_hunsui01, blue by its
// vertex colours); drawn solid it covered the basin like a pale floor. Less
// of it lets the deep blue show, with the streaks moving over it.
const fountainWaterAlpha = 17 // of 31

func (a *App) fountainWaterLook(folder string) error {
	fid, d, comp, ok := a.rom.loadPlain(a.rom.mapModelPath(folder))
	if !ok {
		return nil
	}
	f, err := parseNFile(d)
	if err != nil || len(f.Blocks) == 0 {
		return err
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil || len(b.Dict.Names) == 0 {
		return err
	}
	model0 := b.Dict.Names[0]
	blob := b.item(model0)
	if blob == nil {
		return nil
	}
	matB := int(le.Uint32(blob[8:]))
	shpB := int(le.Uint32(blob[12:]))
	mb, err := parseMatBlock(blob, matB)
	if err != nil {
		return err
	}
	found := false
	for i, n := range mb.Names {
		if len(n) < 13 || n[:13] != "dl_lambert162" || len(mb.Records[i]) < 16 {
			continue
		}
		found = true
		rec := mb.Records[i]
		pa := le.Uint32(rec[12:])
		le.PutUint32(rec[12:], pa&^(31<<16)|uint32(fountainWaterAlpha)<<16)
	}
	if !found {
		return nil
	}
	nm := mb.build()
	if len(nm) != shpB-matB {
		return errors.New("Brunnen: Materialblock hat eine andere Größe")
	}
	nb := append([]byte(nil), blob...)
	copy(nb[matB:], nm)
	b.replaceItem(model0, nb)
	f.Blocks[0] = b.build()
	a.rom.storePlain(fid, f.build(), comp)
	return nil
}
