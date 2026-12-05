package main

// Clearing a map: empties the model (every shape draws nothing), the
// collision and the object list, so that a new level can be assembled from
// pieces of other maps. Textures and materials stay; pasted pieces bring
// their own.

import (
	"errors"
	"math"
)

func (a *App) clearMap(folder string) error {
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	b := m.file[m.bmdOff:]
	mdl := int(le.Uint32(b[0x10:]))
	models := readDict(b, mdl+8)
	if len(models) == 0 {
		return errors.New("no model")
	}
	M := mdl + int(le.Uint32(models[0].data))
	shpB := M + int(le.Uint32(b[M+12:]))
	shps := readDict(b, shpB)
	big, bigLen := 0, -1
	for i, s := range shps {
		so := shpB + int(le.Uint32(s.data))
		if n := int(le.Uint32(b[so+12:])); n > bigLen {
			big, bigLen = i, n
		}
	}
	for i, s := range shps {
		so := shpB + int(le.Uint32(s.data))
		dl := so + int(le.Uint32(b[so+8:]))
		if i != big {
			le.PutUint32(b[dl:], 0)
			le.PutUint32(b[so+12:], 4)
			continue
		}
		// the biggest shape (the main ground) keeps one tiny triangle deep below the level: pasted
		// pieces need existing geometry to take their node from
		w := []uint32{0x23232340, 0,
			0xC000_0000 | 0, 0, // y = -4 (fx16 0xC000)
			0xC000_0000 | 0x0010, 0,
			0xC000_0000 | 0, 0x0010,
			0x00000041}
		for k, v := range w {
			le.PutUint32(b[dl+4*k:], v)
		}
		le.PutUint32(b[so+12:], uint32(4*len(w)))
	}
	if err := m.Save(); err != nil {
		return err
	}
	c, err := a.rom.LoadCol(folder)
	if err != nil {
		return err
	}
	c.Tris, c.Edges = nil, nil
	c.Extra = make([]byte, 8) // no special zones, no points
	a.rom.SaveCol(folder, c)
	if fid, ok := a.rom.ByName["mapdata/flmap/"+folder+"/"+folder+".inst"]; ok {
		d := a.rom.File(fid)
		comp := len(d) > 0 && d[0] == 0x40
		if comp {
			d, _ = lz40Decode(d)
		}
		f, err := ParseInst(d)
		if err == nil {
			// the engine needs the object list to exist: keep the object types,
			// drop every placed object
			f.Recs = nil
			out := f.Build()
			if comp {
				out = lz40Encode(out)
			}
			a.rom.SetFile(fid, out)
		}
	}
	return nil
}

// setPosScale changes the model's position scale (vertex range ±8×scale).
// Only sensible on a cleared map: existing vertices grow with it.
func (a *App) setPosScale(folder string, s float64) error {
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	b := m.bmd()
	mdl := int(le.Uint32(b[0x10:]))
	M := mdl + int(le.Uint32(readDict(b, mdl+8)[0].data))
	le.PutUint32(b[M+0x1C:], uint32(int32(s*4096)))
	le.PutUint32(b[M+0x20:], uint32(int32(4096/s)))
	if err := m.decode(); err != nil {
		return err
	}
	return m.Save()
}

// fitModelBox sets the model's bounding box (used by the game to cull the
// whole model) to the extent of its geometry.
func (a *App) fitModelBox(folder string) error {
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return err
	}
	lo := Vec{math.Inf(1), math.Inf(1), math.Inf(1)}
	hi := Vec{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, t := range m.Tris {
		for _, v := range triWorld(t) {
			lo = Vec{math.Min(lo.X, v.X), math.Min(lo.Y, v.Y), math.Min(lo.Z, v.Z)}
			hi = Vec{math.Max(hi.X, v.X), math.Max(hi.Y, v.Y), math.Max(hi.Z, v.Z)}
		}
	}
	if len(m.Tris) == 0 {
		return nil
	}
	ext := math.Max(math.Max(math.Abs(lo.X), math.Abs(hi.X)), math.Max(math.Abs(lo.Z), math.Abs(hi.Z)))
	ext = math.Max(ext, math.Max(hi.X-lo.X, math.Max(hi.Y-lo.Y, hi.Z-lo.Z)))
	bs := 1.0
	for ext/bs > 7.9 {
		bs *= 2
	}
	b := m.bmd()
	mdl := int(le.Uint32(b[0x10:]))
	M := mdl + int(le.Uint32(readDict(b, mdl+8)[0].data))
	put := func(i int, v float64) { le.PutUint16(b[M+0x2C+2*i:], uint16(int16(math.Round(v/bs*4096)))) }
	put(0, lo.X-1)
	put(1, lo.Y-1)
	put(2, lo.Z-1)
	put(3, hi.X-lo.X+2)
	put(4, hi.Y-lo.Y+2)
	put(5, hi.Z-lo.Z+2)
	le.PutUint32(b[M+0x38:], uint32(int32(bs*4096)))
	le.PutUint32(b[M+0x3C:], uint32(int32(4096/bs)))
	if err := m.decode(); err != nil {
		return err
	}
	return m.Save()
}
