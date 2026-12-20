package main

// Flowing water for the fountain (Ayuthay's basin, stadtplan.go objProps):
// Ayuthay sets its spouting water as an object of its own (ayty_fountain,
// a model with joint and texture animations, 0.63 of its size, 0.2 over
// the basin's ground in its middle), and lets the basin's water surface
// (material lambert162, texture water_ref) move with a texture animation
// of the map itself. In a built town the map's own texture animation does
// not play (its entry, as Ayuthay's in every byte but the names, stays
// still in game, wherever its file lies), the objects' do: so the water
// surface comes along as a part of the spouting water's model, moved by
// that model's texture animation.

import (
	"errors"
	"image/color"
	"math"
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
	if err := a.fountainWater(folder); err != nil {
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

// fountainSprayAlpha: the jet (material lambert9 of ayty_fountain: a
// column white to light blue by its vertex colours, ayty_plane) and its
// crown (lambert8, et_fountain_c) are drawn see-through, as water; the
// drops falling round it (lambert5) a little (the jet's flat top and the
// crown are not drawn: fountainWater).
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
			alpha = 14
		case "lambert8":
			alpha = 8
		case "lambert5":
			alpha = 20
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

// The basin's water: Ayuthay's water_ref (a white texture of streaks, its
// alpha, over the blue basin floor ayty_hunsui01), as a part of the spouting
// water's model, drawn at the model's root (still; the joint animation moves
// the jets only). Its triangles are Ayuthay's, in the object's own space
// (the object stands there at fountainObjUp over the basin's ground, at
// fountainObjScale of its size). Less of it than in Ayuthay: drawn solid it
// covered the basin like a pale floor; at 17 of 31 the deep blue shows, with
// the streaks moving over it.
const (
	fountainWaterMat   = "sd_water"
	fountainWaterAlpha = 17 // of 31
	// the water's texture animation: as long as the spray's (121 frames, so
	// both loop together), the streaks moving across (two textures a loop,
	// about Ayuthay's speed) and swaying a little along
	fountainWaterSway = 0.06 // textures
)

func (a *App) fountainWater(folder string) error {
	fid, d, comp, ok := a.rom.loadPlain(a.rom.mapModelPath(folder))
	if !ok {
		return errors.New("Brunnen: das Gebiet hat kein Modell")
	}
	f, err := parseNFile(d)
	if err != nil || len(f.Blocks) == 0 {
		return errors.New("Brunnen: Modelldatei nicht lesbar")
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil {
		return err
	}
	blob := append([]byte(nil), b.item(fountainObj)...)
	if len(blob) < 0x40 {
		return errors.New("Brunnen: Wasserspiel nicht im Modell")
	}
	blob = blob[:min(len(blob), int(le.Uint32(blob)))]
	sbcO, matB, shpB, evp := int(le.Uint32(blob[4:])), int(le.Uint32(blob[8:])), int(le.Uint32(blob[12:])), int(le.Uint32(blob[16:]))
	mb, err := parseMatBlock(blob, matB)
	if err != nil {
		return err
	}
	for _, n := range mb.Names {
		if n == fountainWaterMat {
			return a.fountainWaterAnim(folder)
		}
	}
	shapes, err := parseShapes(blob, shpB, evp)
	if err != nil || len(shapes) == 0 {
		return errors.New("Brunnen: Formen des Wasserspiels nicht lesbar")
	}
	// Ayuthay's water: its triangles, material and texture
	src, err := a.rom.LoadMapModel("ayty_center_a")
	if err != nil {
		return err
	}
	sp, err := modelPartsOf(src.file)
	if err != nil {
		return err
	}
	smb, err := parseMatBlock(src.file[sp.bo:], sp.matB)
	if err != nil {
		return err
	}
	sel := pieceSel{-1.4, 2.6, 2.4, 6.2} // the basin, as objProps cuts it
	sel.norm()
	org := Vec{fountainX, fountainY + fountainObjUp, fountainZ}
	pos := fx32(blob, 0x1C) // the model's position scale
	var tris [][3]meshVert
	srcMat := -1
	for _, t := range src.Tris {
		if t.mat == nil || t.mat.texName != "water_ref" {
			continue
		}
		w := triWorld(t)
		if c := centroid(w); !sel.has(c.X, c.Z) {
			continue
		}
		srcMat = t.matID
		var mt [3]meshVert
		for k, v := range t.v {
			p := w[k].Sub(org)
			mt[k] = meshVert{P: Vec{p.X / fountainObjScale / pos, p.Y / fountainObjScale / pos, p.Z / fountainObjScale / pos},
				S: v.s, T: v.t, C: to555(color.NRGBA{v.c.R, v.c.G, v.c.B, 255})}
		}
		tris = append(tris, mt)
	}
	if srcMat < 0 || srcMat >= len(smb.Records) {
		return errors.New("Brunnen: Ayuthays Wasser nicht gefunden")
	}
	// the texture into this map
	dm, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	tfid, tfile, tcomp, tat, dt, err := dm.texFile()
	if err != nil {
		return err
	}
	_, _, _, _, st, err := src.texFile()
	if err != nil {
		return err
	}
	var tn, pn string
	for _, t := range src.Tris {
		if t.matID == srcMat {
			if tn, pn, err = dt.importTexture(st, t.mat.texName, t.mat.palName); err != nil {
				return err
			}
			break
		}
	}
	// material
	rec := append([]byte(nil), smb.Records[srcMat]...)
	if len(rec) >= 16 {
		pa := le.Uint32(rec[12:])
		le.PutUint32(rec[12:], pa&^(31<<16)|uint32(fountainWaterAlpha)<<16)
	}
	mat := len(mb.Records)
	mb.Names = append(mb.Names, fountainWaterMat)
	mb.Records = append(mb.Records, rec)
	mb.bind(&mb.TexBinds, tn, mat)
	if pn != "" {
		mb.bind(&mb.PalBinds, pn, mat)
	}
	// shape: colour, texture coordinates, point (four commands a word)
	var ids []byte
	var params [][]uint32
	cmd := func(id byte, ps ...uint32) { ids = append(ids, id); params = append(params, ps) }
	fx16 := func(v float64) uint32 {
		return uint32(uint16(int16(math.Round(math.Max(-32768, math.Min(32767, v*4096))))))
	}
	lo, hi := Vec{1e9, 1e9, 1e9}, Vec{-1e9, -1e9, -1e9}
	cmd(0x40, 0) // triangles
	for _, t := range tris {
		for _, q := range t {
			if math.Abs(q.P.X) >= 8 || math.Abs(q.P.Y) >= 8 || math.Abs(q.P.Z) >= 8 {
				return errors.New("Brunnen: Wasser außerhalb des Modells")
			}
			lo = Vec{math.Min(lo.X, q.P.X), math.Min(lo.Y, q.P.Y), math.Min(lo.Z, q.P.Z)}
			hi = Vec{math.Max(hi.X, q.P.X), math.Max(hi.Y, q.P.Y), math.Max(hi.Z, q.P.Z)}
			cmd(0x20, q.C)
			cmd(0x22, uint32(uint16(int16(math.Round(q.S*16))))|uint32(uint16(int16(math.Round(q.T*16))))<<16)
			cmd(0x23, fx16(q.P.X)|fx16(q.P.Y)<<16, fx16(q.P.Z))
		}
	}
	cmd(0x41)
	var dl []byte
	for k := 0; k < len(ids); k += 4 {
		var w uint32
		for j := 0; j < 4 && k+j < len(ids); j++ {
			w |= uint32(ids[k+j]) << (8 * j)
		}
		dl = le.AppendUint32(dl, w)
		for j := 0; j < 4 && k+j < len(ids); j++ {
			for _, p := range params[k+j] {
				dl = le.AppendUint32(dl, p)
			}
		}
	}
	shp := len(shapes)
	shapes = append(shapes, shapeRec{"sd_water", append([]byte(nil), shapes[0].Head...), dl})
	// render commands: last (over the jets' foot), with the root's matrix.
	// The jet's flat top (polygon2, a white hexagon of lambert9 closing the
	// column at its widest) and the crown sloping down from it (lambert8)
	// are left out: seen from a town's camera, high over the basin, the one
	// is a pale plate and the other a dark glassy fan, not water. The column
	// and the drops falling round it stay.
	capShp := -1
	for i, s := range shapes {
		if s.Name == "polygon2" {
			capShp = i
		}
	}
	jetMat, crownMat := -1, -1
	for i, n := range mb.Names {
		switch n {
		case "lambert9":
			jetMat = i
		case "lambert8":
			crownMat = i
		}
	}
	sbc := blob[sbcO:matB]
	var ns []byte
	end := false
	cur := -1
	for q := 0; q < len(sbc); {
		n := sbcLen(sbc, q)
		if n <= 0 {
			break
		}
		switch op := sbc[q] & 0x1F; {
		case op == 0x01:
			ns = append(ns, 0x03, 0x00, 0x04, byte(mat), 0x05, byte(shp))
			ns = append(ns, sbc[q:]...)
			end = true
		case op == 0x04:
			cur = int(sbc[q+1])
		case op == 0x05 && (int(sbc[q+1]) == capShp && cur == jetMat && jetMat >= 0 || cur == crownMat && crownMat >= 0):
			q += n
			continue
		}
		if end {
			break
		}
		ns = append(ns, sbc[q:q+n]...)
		q += n
	}
	if !end || mat > 255 || shp > 255 {
		return errors.New("Brunnen: Zeichenbefehle des Wasserspiels nicht lesbar")
	}
	// the model anew: its head, render commands, materials, shapes, the rest
	nm := append([]byte(nil), blob[:sbcO]...)
	nm = append(nm, ns...)
	for len(nm)%4 != 0 {
		nm = append(nm, 0)
	}
	mo := len(nm)
	nm = append(nm, mb.build()...)
	so := len(nm)
	nm = append(nm, buildShapes(shapes)...)
	for len(nm)%4 != 0 {
		nm = append(nm, 0)
	}
	eo := len(nm)
	nm = append(nm, blob[evp:]...)
	le.PutUint32(nm[0:], uint32(len(nm)))
	le.PutUint32(nm[8:], uint32(mo))
	le.PutUint32(nm[12:], uint32(so))
	le.PutUint32(nm[16:], uint32(eo))
	nm[0x18], nm[0x19] = byte(mat+1), byte(shp+1)
	le.PutUint16(nm[0x24:], le.Uint16(nm[0x24:])+uint16(3*len(tris)))
	le.PutUint16(nm[0x26:], le.Uint16(nm[0x26:])+uint16(len(tris)))
	le.PutUint16(nm[0x28:], le.Uint16(nm[0x28:])+uint16(len(tris)))
	// the box the game culls the object by takes in the water
	bs := fx32(nm, 0x38)
	bx, by, bz := fx16At(nm, 0x2C)*bs, fx16At(nm, 0x2E)*bs, fx16At(nm, 0x30)*bs
	bw, bh, bd := fx16At(nm, 0x32)*bs, fx16At(nm, 0x34)*bs, fx16At(nm, 0x36)*bs
	x0, y0, z0 := math.Min(bx, lo.X*pos), math.Min(by, lo.Y*pos), math.Min(bz, lo.Z*pos)
	x1, y1, z1 := math.Max(bx+bw, hi.X*pos), math.Max(by+bh, hi.Y*pos), math.Max(bz+bd, hi.Z*pos)
	for i, v := range []float64{x0, y0, z0, x1 - x0, y1 - y0, z1 - z0} {
		le.PutUint16(nm[0x2C+2*i:], uint16(fx16(v/bs)))
	}
	b.replaceItem(fountainObj, nm)
	f.Blocks[0] = b.build()
	a.rom.storePlain(fid, f.build(), comp)
	nt := dt.build()
	nf := append(append([]byte(nil), tfile[:tat]...), nt...)
	le.PutUint32(nf[8:], uint32(len(nf)))
	a.rom.storePlain(tfid, nf, tcomp)
	return a.fountainWaterAnim(folder)
}

func fx16At(b []byte, o int) float64 { return float64(int16(le.Uint16(b[o:]))) / 4096 }

// fountainWaterAnim gives the spouting water's texture animation (in the
// map's .nsbta) a track for the water: scale 1, no turn, the translation
// along both axes frame by frame. Offsets to the data in the item count
// from its start, behind the dictionary, so they move with its size.
func (a *App) fountainWaterAnim(folder string) error {
	fid, d, comp, ok := a.rom.loadPlain("mapdata/flmap/" + folder + "/" + folder + ".nsbta")
	if !ok {
		return errors.New("Brunnen: das Gebiet hat keine Texturanimation")
	}
	f, err := parseNFile(d)
	if err != nil || len(f.Blocks) == 0 {
		return errors.New("Brunnen: Texturanimation nicht lesbar")
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil {
		return err
	}
	item := b.item(fountainObj)
	if len(item) < 8 {
		return errors.New("Brunnen: Texturanimation des Wasserspiels fehlt")
	}
	dict, size, err := ParseNDict(item, 8)
	if err != nil || dict.Unit != 40 {
		return errors.New("Brunnen: Texturanimation des Wasserspiels nicht lesbar")
	}
	for _, n := range dict.Names {
		if n == fountainWaterMat {
			return nil
		}
	}
	frames := int(le.Uint16(item[4:]))
	rest := item[8+size:]
	dict.Names = append(dict.Names, fountainWaterMat)
	dict.Data = append(dict.Data, make([]byte, 40))
	delta := len(dict.Build()) - size
	for _, e := range dict.Data[:len(dict.Data)-1] {
		for k := 0; k < 40; k += 8 {
			if info := le.Uint32(e[k:]); info&0x20000000 == 0 {
				le.PutUint32(e[k+4:], le.Uint32(e[k+4:])+uint32(delta))
			}
		}
	}
	ni := append([]byte(nil), item[:8]...)
	ni = append(ni, make([]byte, size+delta)...)
	ni = append(ni, rest...)
	track := func(v func(i int) float64) uint32 {
		for len(ni)%4 != 0 {
			ni = append(ni, 0)
		}
		at := len(ni)
		for i := 0; i < frames; i++ {
			ni = le.AppendUint16(ni, uint16(int16(math.Round(v(i)*4096))))
		}
		return uint32(at)
	}
	ts := track(func(i int) float64 { return fountainWaterSway * math.Sin(2*math.Pi*float64(i)/float64(frames)) })
	tt := track(func(i int) float64 { return 2 * float64(i) / float64(frames) })
	e := dict.Data[len(dict.Data)-1]
	n := uint32(frames)
	for k, c := range [][2]uint32{{0x30000000 | n, 0x1000}, {0x30000000 | n, 0x1000}, {0x20000000 | n, 0x10000000}, {0x10000000 | n, ts}, {0x10000000 | n, tt}} {
		le.PutUint32(e[8*k:], c[0])
		le.PutUint32(e[8*k+4:], c[1])
	}
	copy(ni[8:], dict.Build())
	b.replaceItem(fountainObj, ni)
	f.Blocks[0] = b.build()
	a.rom.storePlain(fid, f.build(), comp)
	return nil
}
