package main

// Map model editing: add geometry to a field map's NSBMD so that it looks like
// the surrounding level. New triangles are appended to an existing shape whose
// texture they continue, using that shape's material and node matrix:
//
//   - texture coordinates are extrapolated from a "seed" floor triangle, so the
//     texture tiles on seamlessly,
//   - vertex colours (the baked lighting) are taken from the seed,
//   - positions are converted into the shape's local space.
//
// The shape's display list is copied to the end of model 0 together with the
// new commands; nothing else in the model moves, so all other offsets stay
// valid. Only the sizes and the offsets of the models after model 0 change.

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"math"
	"os"
)

type MapModel struct {
	rom      *ROM
	Folder   string
	fid      int
	comp     bool
	file     []byte // decompressed file
	bmdOff   int    // offset of BMD0 in file
	Tris     []tri
	draws    []shapeDraw
	posScale float64
	pending  map[int][]byte // shape -> extra display-list bytes
	grow     map[int][]Vec  // node -> points its culling box must contain
	// tileTex: a world map tile (wmtiles.go): textures come from these
	// shared files, the model lives only in memory (file)
	tileTex [][]byte
}

func (r *ROM) mapModelPath(folder string) string {
	return "mapdata/flmap/" + folder + "/" + folder + ".nsbmd"
}

func (r *ROM) LoadMapModel(folder string) (*MapModel, error) {
	fid, ok := r.ByName[r.mapModelPath(folder)]
	if !ok {
		return nil, errors.New("this map has no model")
	}
	d := r.File(fid)
	m := &MapModel{rom: r, Folder: folder, fid: fid, pending: map[int][]byte{}, grow: map[int][]Vec{}}
	if len(d) > 0 && d[0] == 0x40 {
		x, err := lz40Decode(d)
		if err != nil {
			return nil, err
		}
		d, m.comp = x, true
	} else {
		d = append([]byte(nil), d...)
	}
	m.file = d
	m.bmdOff = bytes.Index(d, []byte("BMD0"))
	if m.bmdOff < 0 {
		return nil, errors.New("no BMD0 in map model")
	}
	return m, m.decode()
}

func (m *MapModel) bmd() []byte { return m.file[m.bmdOff:] }

func (m *MapModel) decode() error {
	if m.tileTex != nil {
		tris, draws, err := buildModelDraws(m.bmd(), m.tileTex...)
		if err != nil {
			return err
		}
		m.Tris, m.draws = tris, draws
		b := m.bmd()
		mdl := int(le.Uint32(b[0x10:]))
		M := mdl + int(le.Uint32(readDict(b, mdl+8)[0].data))
		m.posScale = fx32(b, M+0x1C)
		return nil
	}
	var ext []byte
	if fid, ok := m.rom.ByName["mapdata/flmap/"+m.Folder+"/"+m.Folder+".nsbtx"]; ok {
		ext = m.rom.File(fid)
		if len(ext) > 0 && ext[0] == 0x40 {
			ext, _ = lz40Decode(ext)
		}
	}
	tris, draws, err := buildModelDraws(m.bmd(), ext)
	if err != nil {
		return err
	}
	m.Tris, m.draws = tris, draws
	b := m.bmd()
	mdl := int(le.Uint32(b[0x10:]))
	M := mdl + int(le.Uint32(readDict(b, mdl+8)[0].data))
	m.posScale = fx32(b, M+0x1C)
	return nil
}

func triWorld(t tri) [3]Vec {
	return [3]Vec{{t.v[0].x, t.v[0].y, t.v[0].z}, {t.v[1].x, t.v[1].y, t.v[1].z}, {t.v[2].x, t.v[2].y, t.v[2].z}}
}

// FloorTriAt returns the index of the upward-facing model triangle under
// (x, z) whose height is closest to y, or -1.
func (m *MapModel) FloorTriAt(x, y, z float64) int {
	best, bestD := -1, math.Inf(1)
	for i, t := range m.Tris {
		w := triWorld(t)
		n := triNormal(w)
		if math.Abs(n.Y) < 0.7 {
			continue
		}
		h, ok := heightOn(w, x, z)
		if !ok {
			continue
		}
		if d := math.Abs(h - y); d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// heightOn interpolates the triangle's height at (x, z).
func heightOn(v [3]Vec, x, z float64) (float64, bool) {
	a, b, c := v[0], v[1], v[2]
	d := (b.Z-c.Z)*(a.X-c.X) + (c.X-b.X)*(a.Z-c.Z)
	if math.Abs(d) < 1e-9 {
		return 0, false
	}
	l1 := ((b.Z-c.Z)*(x-c.X) + (c.X-b.X)*(z-c.Z)) / d
	l2 := ((c.Z-a.Z)*(x-c.X) + (a.X-c.X)*(z-c.Z)) / d
	l3 := 1 - l1 - l2
	const e = -1e-6
	if l1 < e || l2 < e || l3 < e {
		return 0, false
	}
	return l1*a.Y + l2*b.Y + l3*c.Y, true
}

// affineXZ fits f(x,z) = a*x + b*z + c through three samples.
func affineXZ(p [3]Vec, f [3]float64) (a, b, c float64, ok bool) {
	d := (p[1].X-p[0].X)*(p[2].Z-p[0].Z) - (p[2].X-p[0].X)*(p[1].Z-p[0].Z)
	if math.Abs(d) < 1e-9 {
		return 0, 0, 0, false
	}
	a = ((f[1]-f[0])*(p[2].Z-p[0].Z) - (f[2]-f[0])*(p[1].Z-p[0].Z)) / d
	b = ((p[1].X-p[0].X)*(f[2]-f[0]) - (p[2].X-p[0].X)*(f[1]-f[0])) / d
	c = f[0] - a*p[0].X - b*p[0].Z
	return a, b, c, true
}

func invAffine(m mat4) (mat4, bool) {
	a, b, c := m[0], m[1], m[2]
	d, e, f := m[3], m[4], m[5]
	g, h, i := m[6], m[7], m[8]
	det := a*(e*i-f*h) - b*(d*i-f*g) + c*(d*h-e*g)
	if math.Abs(det) < 1e-12 {
		return mat4{}, false
	}
	var r mat4
	r[0] = (e*i - f*h) / det
	r[1] = (c*h - b*i) / det
	r[2] = (b*f - c*e) / det
	r[3] = (f*g - d*i) / det
	r[4] = (a*i - c*g) / det
	r[5] = (c*d - a*f) / det
	r[6] = (d*h - e*g) / det
	r[7] = (b*g - a*h) / det
	r[8] = (a*e - b*d) / det
	// translation: -T * R^-1 (row-vector convention)
	tx, ty, tz := m[9], m[10], m[11]
	r[9] = -(tx*r[0] + ty*r[3] + tz*r[6])
	r[10] = -(tx*r[1] + ty*r[4] + tz*r[7])
	r[11] = -(tx*r[2] + ty*r[5] + tz*r[8])
	return r, true
}

func to555(c color.NRGBA) uint32 {
	return uint32(c.R>>3) | uint32(c.G>>3)<<5 | uint32(c.B>>3)<<10
}

// AddSurface appends triangles (world coordinates, any winding) to the shape
// of model triangle seed, textured and lit like the seed.
func (m *MapModel) AddSurface(seed int, tris [][3]Vec) error {
	if seed < 0 || seed >= len(m.Tris) {
		return errors.New("no seed triangle")
	}
	st := m.Tris[seed]
	var draw *shapeDraw
	for i := range m.draws {
		if m.draws[i].Shape == st.shape {
			draw = &m.draws[i]
			break
		}
	}
	if draw == nil {
		return errors.New("seed shape is never drawn")
	}
	inv, ok := invAffine(draw.VM)
	if !ok {
		return errors.New("seed shape matrix cannot be inverted")
	}
	w := triWorld(st)
	sa, sb, sc, ok1 := affineXZ(w, [3]float64{st.v[0].s, st.v[1].s, st.v[2].s})
	ta, tb, tc, ok2 := affineXZ(w, [3]float64{st.v[0].t, st.v[1].t, st.v[2].t})
	if !ok1 || !ok2 {
		return errors.New("seed triangle is not a floor")
	}
	var r, g, b int
	for _, v := range st.v {
		r, g, b = r+int(v.c.R), g+int(v.c.G), b+int(v.c.B)
	}
	col := to555(color.NRGBA{uint8(r / 3), uint8(g / 3), uint8(b / 3), 255})

	var dl []byte
	word := func(v uint32) { dl = le.AppendUint32(dl, v) }
	word(0x00000040) // BEGIN_VTXS
	word(0)          // triangles
	for _, t := range tris {
		// the DS draws front faces counter-clockwise seen from the camera;
		// make every triangle face up
		if triNormal(t).Y < 0 {
			t[1], t[2] = t[2], t[1]
		}
		for _, p := range t {
			lx, ly, lz := inv.apply(p.X, p.Y, p.Z)
			lx, ly, lz = lx/m.posScale, ly/m.posScale, lz/m.posScale
			if math.Abs(lx) >= 8 || math.Abs(ly) >= 8 || math.Abs(lz) >= 8 {
				return fmt.Errorf("point (%.1f %.1f %.1f) is outside this model's range", p.X, p.Y, p.Z)
			}
			s := sa*p.X + sb*p.Z + sc
			tt := ta*p.X + tb*p.Z + tc
			word(0x00232220) // COLOR, TEXCOORD, VTX_16
			word(col)
			word(uint32(uint16(int16(clampf(s*16, -32768, 32767)))) | uint32(uint16(int16(clampf(tt*16, -32768, 32767))))<<16)
			word(uint32(uint16(int16(math.Round(lx*4096)))) | uint32(uint16(int16(math.Round(ly*4096))))<<16)
			word(uint32(uint16(int16(math.Round(lz * 4096)))))
		}
	}
	word(0x00000041) // END_VTXS
	m.pending[st.shape] = append(m.pending[st.shape], dl...)
	node := shapeNodes(m.bmd())[st.shape]
	for _, t := range tris {
		m.grow[node] = append(m.grow[node], t[:]...)
	}
	return nil
}

func clampf(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, math.Round(v))) }

// Build returns the decompressed file with all pending additions.
func (m *MapModel) Build() ([]byte, error) {
	out := append([]byte(nil), m.file...)
	for shape, extra := range m.pending {
		var err error
		if out, err = appendShapeDL(out, m.bmdOff, shape, extra); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// appendShapeDL moves a shape's display list (plus extra commands) to the end
// of model 0 and fixes every size and offset that this changes.
func appendShapeDL(file []byte, bo, shape int, extra []byte) ([]byte, error) {
	b := file[bo:]
	if int(le.Uint16(b[14:])) < 1 {
		return nil, errors.New("no blocks")
	}
	mdl := int(le.Uint32(b[0x10:]))
	models := readDict(b, mdl+8)
	if len(models) == 0 {
		return nil, errors.New("no model")
	}
	M := mdl + int(le.Uint32(models[0].data))
	size := int(le.Uint32(b[M:]))
	shpB := M + int(le.Uint32(b[M+12:]))
	shps := readDict(b, shpB)
	if shape >= len(shps) {
		return nil, errors.New("bad shape")
	}
	so := shpB + int(le.Uint32(shps[shape].data))
	dl := so + int(le.Uint32(b[so+8:]))
	dlLen := int(le.Uint32(b[so+12:]))
	nd := append(append([]byte(nil), b[dl:dl+dlLen]...), extra...)
	for len(nd)%4 != 0 {
		nd = append(nd, 0)
	}
	at := M + size // insertion point (model 0 end, 4-aligned)
	delta := len(nd)
	nb := make([]byte, 0, len(b)+delta)
	nb = append(nb, b[:at]...)
	nb = append(nb, nd...)
	nb = append(nb, b[at:]...)
	le.PutUint32(nb[so+8:], uint32(at-so))
	le.PutUint32(nb[so+12:], uint32(len(nd)))
	if int(le.Uint32(nb[M+16:])) == size { // empty envelope block at the end
		le.PutUint32(nb[M+16:], uint32(size+delta))
	}
	le.PutUint32(nb[M:], uint32(size+delta))
	// models stored after model 0
	info := mdl + 8 + int(le.Uint16(nb[mdl+8+6:]))
	unit := int(le.Uint16(nb[info:]))
	for i := range models {
		p := info + 4 + i*unit
		if off := int(le.Uint32(nb[p:])); mdl+off >= at && i > 0 {
			le.PutUint32(nb[p:], uint32(off+delta))
		}
	}
	le.PutUint32(nb[mdl+4:], le.Uint32(nb[mdl+4:])+uint32(delta)) // MDL0 size
	le.PutUint32(nb[8:], le.Uint32(nb[8:])+uint32(delta))         // file size
	for i := 0; i < int(le.Uint16(nb[14:])); i++ {                // later blocks (TEX0)
		p := 16 + i*4
		if off := int(le.Uint32(nb[p:])); off > mdl {
			le.PutUint32(nb[p:], uint32(off+delta))
		}
	}
	return append(append([]byte(nil), file[:bo]...), nb...), nil
}

// Save writes the model into the ROM (in memory; saved with the ROM).
func (m *MapModel) Save() error {
	d, err := m.Build()
	if err != nil {
		return err
	}
	if m.tileTex != nil {
		m.file, m.pending, m.grow = d, map[int][]byte{}, map[int][]Vec{}
		return m.decode()
	}
	if m.comp {
		m.rom.SetFile(m.fid, lz40Encode(d))
	} else {
		m.rom.SetFile(m.fid, d)
	}
	if err := m.saveNBB(); err != nil {
		return err
	}
	m.file, m.pending, m.grow = d, map[int][]byte{}, map[int][]Vec{}
	return m.decode()
}

// shapeNodes maps shape -> node from the render commands: "02 nn vis"
// (node visibility) selects the node whose shapes follow.
func shapeNodes(b []byte) map[int]int {
	mdl := int(le.Uint32(b[0x10:]))
	M := mdl + int(le.Uint32(readDict(b, mdl+8)[0].data))
	sbc := M + int(le.Uint32(b[M+4:]))
	out := map[int]int{}
	node := -1
	p := sbc
	for steps := 0; p < len(b) && steps < 20000; steps++ {
		op := b[p]
		switch op & 0x1F {
		case 0x00, 0x0B:
			p++
		case 0x01:
			return out
		case 0x02:
			node = int(b[p+1])
			p += 3
		case 0x03, 0x04:
			p += 2
		case 0x05:
			out[int(b[p+1])] = node
			p += 2
		case 0x06:
			q := p + 4
			if op&0x20 != 0 {
				q++
			}
			if op&0x40 != 0 {
				q++
			}
			p = q
		case 0x07, 0x08:
			q := p + 2
			if op&0x20 != 0 {
				q++
			}
			if op&0x40 != 0 {
				q++
			}
			p = q
		case 0x09:
			p += 3 + int(b[p+2])*3
		case 0x0A:
			p += 9
		case 0x0C, 0x0D:
			p += 3
		default:
			return out
		}
	}
	return out
}

// The .nbb file next to a map model holds one culling box per model node:
//
//	u32 version (5), u32 node count
//	node [count] 28 bytes: s16 min offset x,y,z and s16 size x,y,z
//	(1/128 units, relative to the centre), fx32 centre x,y,z, u32 (unknown,
//	kept). A node whose box is off screen is not drawn, so geometry added to
//	a node must lie inside its box.
func (m *MapModel) saveNBB() error {
	if len(m.grow) == 0 {
		return nil
	}
	fid, ok := m.rom.ByName["mapdata/flmap/"+m.Folder+"/"+m.Folder+".nbb"]
	if !ok {
		return nil
	}
	d := m.rom.File(fid)
	comp := len(d) > 0 && d[0] == 0x40
	if comp {
		var err error
		if d, err = lz40Decode(d); err != nil {
			return err
		}
	} else {
		d = append([]byte(nil), d...)
	}
	n := int(le.Uint32(d[4:]))
	for node, pts := range m.grow {
		if node < 0 || node >= n || 8+node*28+28 > len(d) {
			continue
		}
		growBox(d[8+node*28:], pts)
	}
	if comp {
		m.rom.SetFile(fid, lz40Encode(d))
	} else {
		m.rom.SetFile(fid, d)
	}
	return nil
}

func growBox(rec []byte, pts []Vec) {
	s16 := func(o int) float64 { return float64(int16(le.Uint16(rec[o:]))) / 128 }
	c := Vec{fx(rec[12:]), fx(rec[16:]), fx(rec[20:])}
	mn := Vec{c.X + s16(0), c.Y + s16(2), c.Z + s16(4)}
	mx := Vec{mn.X + s16(6), mn.Y + s16(8), mn.Z + s16(10)}
	if s16(6) == 0 && s16(8) == 0 && s16(10) == 0 && c == (Vec{}) {
		return // the root node has no box and is never culled
	}
	for _, p := range pts {
		mn = Vec{math.Min(mn.X, p.X), math.Min(mn.Y, p.Y), math.Min(mn.Z, p.Z)}
		mx = Vec{math.Max(mx.X, p.X), math.Max(mx.Y, p.Y), math.Max(mx.Z, p.Z)}
	}
	put := func(o int, v float64) { le.PutUint16(rec[o:], uint16(int16(clampf(v*128, -32768, 32767)))) }
	put(0, math.Floor((mn.X-c.X)*128)/128)
	put(2, math.Floor((mn.Y-c.Y)*128)/128)
	put(4, math.Floor((mn.Z-c.Z)*128)/128)
	put(6, math.Ceil((mx.X-mn.X)*128+1)/128)
	put(8, math.Ceil((mx.Y-mn.Y)*128+1)/128)
	put(10, math.Ceil((mx.Z-mn.Z)*128+1)/128)
}

// texFile loads the map's .nsbtx (decompressed) and its TEX0 block.
func (m *MapModel) texFile() (fid int, file []byte, comp bool, at int, t *tex0, err error) {
	fid, ok := m.rom.ByName["mapdata/flmap/"+m.Folder+"/"+m.Folder+".nsbtx"]
	if !ok {
		return 0, nil, false, 0, nil, errors.New("this map has no texture file")
	}
	file = m.rom.File(fid)
	if len(file) > 0 && file[0] == 0x40 {
		if file, err = lz40Decode(file); err != nil {
			return
		}
		comp = true
	} else {
		file = append([]byte(nil), file...)
	}
	at = bytes.Index(file, []byte("TEX0"))
	if at < 0 {
		return 0, nil, false, 0, nil, errors.New("no TEX0 in the map's texture file")
	}
	t, err = parseTEX0(file[at:])
	return
}

// nearestTri is the model triangle (upward-facing if possible) closest to p.
func (m *MapModel) nearestTri(p Vec) int {
	best, bd := -1, math.Inf(1)
	for i, t := range m.Tris {
		w := triWorld(t)
		c := Vec{(w[0].X + w[1].X + w[2].X) / 3, (w[0].Y + w[1].Y + w[2].Y) / 3, (w[0].Z + w[1].Z + w[2].Z) / 3}
		d := c.Sub(p).Len()
		if math.Abs(triNormal(w).Y) < 0.7 {
			d += 4
		}
		if d < bd {
			best, bd = i, d
		}
	}
	return best
}

// AddForeignSurface adds triangles textured like triangle srcTri of another
// map's model. The texture and palette are copied into this map, the
// material is copied from the source model, the lighting comes from this
// map's geometry next to the new surface.
// planeUV gives a point's 2D coordinates in the plane of a surface with
// normal n: x/z for floors, (distance along the wall, height) for walls.
func planeUV(p, n Vec) (float64, float64) {
	if math.Abs(n.Y) >= 0.7 {
		return p.X, p.Z
	}
	h := Vec{0, 1, 0}.Cross(n)
	h.Y = 0
	h = h.Norm()
	return h.X*p.X + h.Z*p.Z, p.Y
}

// fitUV fits f = a*u + b*v + c through three samples.
func fitUV(uv [3][2]float64, f [3]float64) (a, b float64, ok bool) {
	p := [3]Vec{{uv[0][0], 0, uv[0][1]}, {uv[1][0], 0, uv[1][1]}, {uv[2][0], 0, uv[2][1]}}
	a, b, _, ok = affineXZ(p, f)
	return
}

// AddForeignSurface adds triangles textured like triangle srcTri of another
// map's model (see addForeign). Walls are made double sided.
func (m *MapModel) AddForeignSurface(src *MapModel, srcTri int, tris [][3]Vec) error {
	return m.addForeign(src, srcTri, tris, false)
}

func (m *MapModel) addForeign(src *MapModel, srcTri int, tris [][3]Vec, doubleSided bool) error {
	if srcTri < 0 || srcTri >= len(src.Tris) || len(tris) == 0 {
		return errors.New("no source triangle")
	}
	st := src.Tris[srcTri]
	if st.mat == nil || st.mat.texName == "" {
		return errors.New("the source surface has no texture")
	}
	// texture density from the source triangle, in its own plane
	// (offset 0, so pieces built next to each other line up)
	sw := triWorld(st)
	sn := triNormal(sw)
	var suv [3][2]float64
	for k := range sw {
		suv[k][0], suv[k][1] = planeUV(sw[k], sn)
	}
	sa, sb, ok1 := fitUV(suv, [3]float64{st.v[0].s, st.v[1].s, st.v[2].s})
	ta, tb, ok2 := fitUV(suv, [3]float64{st.v[0].t, st.v[1].t, st.v[2].t})
	if !ok1 || !ok2 {
		return errors.New("pick a floor surface as texture source")
	}
	// lighting from this map's geometry next to the new surface
	var c Vec
	for _, t := range tris {
		for _, v := range t {
			c = c.Add(v)
		}
	}
	n := float64(len(tris) * 3)
	c = Vec{c.X / n, c.Y / n, c.Z / n}
	col := uint32(0x7FFF)
	if at := m.nearestTri(c); at >= 0 {
		var r, g, b int
		for _, v := range m.Tris[at].v {
			r, g, b = r+int(v.c.R), g+int(v.c.G), b+int(v.c.B)
		}
		col = to555(color.NRGBA{uint8(r / 3), uint8(g / 3), uint8(b / 3), 255})
	}
	part := meshPart{MatID: st.matID, Tex: st.mat.texName, Pal: st.mat.palName}
	add := func(t [3]Vec) {
		nn := triNormal(t)
		var mt [3]meshVert
		for k, q := range t {
			u, v := planeUV(q, nn)
			mt[k] = meshVert{P: q, S: sa*u + sb*v, T: ta*u + tb*v, C: col}
		}
		part.Tris = append(part.Tris, mt)
	}
	for _, t := range tris {
		nn := triNormal(t)
		if math.Abs(nn.Y) >= 0.7 && nn.Y < 0 {
			t[1], t[2] = t[2], t[1]
		}
		add(t)
		if doubleSided {
			add([3]Vec{t[0], t[2], t[1]})
		}
	}
	return m.addParts(src, []meshPart{part})
}

type meshVert struct {
	P    Vec
	S, T float64 // texture coordinates in texels
	C    uint32  // vertex colour, 15-bit
}

// meshPart is geometry drawn with one material of the source model.
type meshPart struct {
	MatID    int
	Tex, Pal string
	Alpha    int // polygon alpha override (0: keep the source material's)
	Tris     [][3]meshVert
}

// addParts adds geometry whose materials and textures come from model src
// (which may be this map itself): textures and palettes are copied into
// this map, each source material once, and every part becomes a new shape
// drawn right after the nearest existing shape, so it shares that shape's
// node (culling box, matrix).
func (m *MapModel) addParts(src *MapModel, parts []meshPart) error {
	if len(parts) == 0 {
		return errors.New("nothing to add")
	}
	if len(m.pending) > 0 {
		if err := m.Save(); err != nil {
			return err
		}
	}
	sp, err := modelPartsOf(src.file)
	if err != nil {
		return err
	}
	smb, err := parseMatBlock(src.file[sp.bo:], sp.matB)
	if err != nil {
		return err
	}
	var tfid, tat int
	var tfile []byte
	var tcomp bool
	var dt, srcT *tex0
	if m.tileTex == nil { // world tiles share their textures: nothing to copy
		if tfid, tfile, tcomp, tat, dt, err = m.texFile(); err != nil {
			return err
		}
		if _, _, _, _, srcT, err = src.texFile(); err != nil {
			return err
		}
	}
	p, err := modelPartsOf(m.file)
	if err != nil {
		return err
	}
	b := m.file[p.bo:]
	mb, err := parseMatBlock(b, p.matB)
	if err != nil {
		return err
	}
	shapes, err := parseShapes(b, p.shpB, p.evp)
	if err != nil {
		return err
	}
	nodes := shapeNodes(m.bmd())
	type ins struct{ mat, shape int }
	inserts := map[int][]ins{} // anchor shape -> new draws
	newMats := map[int]int{}   // source material -> material here
	texDone := map[string][2]string{}
	partK := map[int]int{} // Source material -> how much smaller its texture is here (placeholders).
	hasMat := func(s string) bool {
		for _, x := range mb.Names {
			if x == s {
				return true
			}
		}
		return false
	}
	hasShape := func(s string) bool {
		for _, x := range shapes {
			if x.Name == s {
				return true
			}
		}
		return false
	}
	for _, part := range parts {
		if len(part.Tris) == 0 {
			continue
		}
		if part.MatID < 0 || part.MatID >= len(smb.Records) {
			return errors.New("source material not found")
		}
		mat, ok := newMats[part.MatID]
		if !ok {
			names, ok := texDone[part.Tex+"/"+part.Pal]
			if !ok && part.Tex != "" && dt == nil {
				names = [2]string{part.Tex, part.Pal}
				texDone[part.Tex+"/"+part.Pal] = names
				ok = true
			}
			if !ok && part.Tex != "" && dt != nil && m.rom != nil && m.rom.TexPack != nil {
				tn, k, err := dt.importPlaceholder(srcT, part.Tex, part.Pal, m.rom.TexPack)
				if err != nil {
					return err
				}
				if k > 1 {
					m.rom.TexPack.Where[m.Folder]++
					names = [2]string{tn, ""}
					texDone[part.Tex+"/"+part.Pal] = names
					ok = true
				}
			}
			if !ok && part.Tex != "" {
				tn, pn, err := dt.importTexture(srcT, part.Tex, part.Pal)
				if err != nil {
					return err
				}
				names = [2]string{tn, pn}
				texDone[part.Tex+"/"+part.Pal] = names
			}
			if dt != nil {
				if k := dt.scaled[names[0]]; k > 1 {
					partK[part.MatID] = k
				}
			}
			// an identical material already here (same record, texture and
			// palette): share it. Every material costs; with too many the
			// change to the world map hangs.
			if ex := findSameMat(mb, smb.Records[part.MatID], names); ex >= 0 && part.Alpha == 0 {
				newMats[part.MatID] = ex
				mat = ex
				goto haveMat
			}
			if len(mb.Records) >= 255 {
				return errors.New("this map has too many materials or shapes")
			}
			mat = len(mb.Records)
			mb.Names = append(mb.Names, uniqueName("dl_"+smb.Names[part.MatID], hasMat))
			mb.Records = append(mb.Records, append([]byte(nil), smb.Records[part.MatID]...))
			if part.Alpha > 0 && len(mb.Records[mat]) >= 16 {
				rec := mb.Records[mat]
				pa := le.Uint32(rec[12:])
				le.PutUint32(rec[12:], pa&^(31<<16)|uint32(part.Alpha&31)<<16)
			}
			if k := partK[part.MatID]; k > 1 && len(mb.Records[mat]) >= 0x2C {
				// The material's own size of its texture: the placeholder's,
				// so that nothing scales it again (the coordinates are).
				rec := mb.Records[mat]
				le.PutUint16(rec[0x20:], le.Uint16(rec[0x20:])/uint16(k))
				le.PutUint16(rec[0x22:], le.Uint16(rec[0x22:])/uint16(k))
				le.PutUint32(rec[0x24:], 0x1000)
				le.PutUint32(rec[0x28:], 0x1000)
			}
			if names[0] != "" {
				mb.bind(&mb.TexBinds, names[0], mat)
			}
			if names[1] != "" {
				mb.bind(&mb.PalBinds, names[1], mat)
			}
			newMats[part.MatID] = mat
		}
	haveMat:
		// anchor shape near the part's centre
		var c Vec
		for _, t := range part.Tris {
			for _, v := range t {
				c = c.Add(v.P)
			}
		}
		nv := float64(len(part.Tris) * 3)
		c = Vec{c.X / nv, c.Y / nv, c.Z / nv}
		anchor := m.nearestTri(c)
		if anchor < 0 {
			return errors.New("this map has no geometry to attach to")
		}
		ash := m.Tris[anchor].shape
		var draw *shapeDraw
		for i := range m.draws {
			if m.draws[i].Shape == ash {
				draw = &m.draws[i]
				break
			}
		}
		if draw == nil {
			return errors.New("anchor shape is never drawn")
		}
		inv, ok := invAffine(draw.VM)
		if !ok {
			return errors.New("anchor matrix cannot be inverted")
		}
		var dl []byte
		word := func(v uint32) { dl = le.AppendUint32(dl, v) }
		// compact display list: triangles joined into strips where they share
		// an edge (same position, texture coordinates and colour), colour only
		// when it changes, VTX_10 where the vertex sits on its 1/64 grid,
		// commands packed four a word
		var ids []byte
		var params [][]uint32
		cmd := func(id byte, ps ...uint32) { ids = append(ids, id); params = append(params, ps) }
		prevC := uint32(0xffffffff)
		var vErr error
		emitV := func(q meshVert) {
			lx, ly, lz := inv.apply(q.P.X, q.P.Y, q.P.Z)
			lx, ly, lz = lx/m.posScale, ly/m.posScale, lz/m.posScale
			if math.Abs(lx) >= 8 || math.Abs(ly) >= 8 || math.Abs(lz) >= 8 {
				vErr = fmt.Errorf("point (%.1f %.1f %.1f) is outside this model's range", q.P.X, q.P.Y, q.P.Z)
				return
			}
			if q.C != prevC {
				cmd(0x20, q.C)
				prevC = q.C
			}
			s, t := q.S, q.T
			if k := partK[part.MatID]; k > 1 { // A placeholder: k times smaller.
				s, t = s/float64(k), t/float64(k)
			}
			cmd(0x22, uint32(uint16(int16(clampf(s*16, -32768, 32767))))|uint32(uint16(int16(clampf(t*16, -32768, 32767))))<<16)
			vx, vy, vz := int(math.Round(lx*4096)), int(math.Round(ly*4096)), int(math.Round(lz*4096))
			if os.Getenv("DLNO10") == "" && vx%64 == 0 && vy%64 == 0 && vz%64 == 0 && abs(vx/64) < 512 && abs(vy/64) < 512 && abs(vz/64) < 512 {
				cmd(0x24, uint32(vx/64)&0x3ff|(uint32(vy/64)&0x3ff)<<10|(uint32(vz/64)&0x3ff)<<20)
			} else {
				cmd(0x23, uint32(uint16(int16(vx)))|uint32(uint16(int16(vy)))<<16, uint32(uint16(int16(vz))))
			}
		}
		strips, singles := stripify(part.Tris)
		if len(singles) > 0 {
			cmd(0x40, 0) // triangles
			for _, t := range singles {
				for _, q := range t {
					emitV(q)
				}
			}
		}
		for _, st := range strips {
			cmd(0x40, 2) // triangle strip
			for _, q := range st {
				emitV(q)
			}
		}
		if vErr != nil {
			return vErr
		}
		for _, t := range part.Tris {
			m.grow[nodes[ash]] = append(m.grow[nodes[ash]], t[0].P, t[1].P, t[2].P)
		}
		for k := 0; k < len(ids); k += 4 {
			var w uint32
			for j := 0; j < 4 && k+j < len(ids); j++ {
				w |= uint32(ids[k+j]) << (8 * j)
			}
			word(w)
			for j := 0; j < 4 && k+j < len(ids); j++ {
				for _, p := range params[k+j] {
					word(p)
				}
			}
		}
		word(0x00000041)
		if len(shapes) >= 255 {
			return errors.New("this map has too many materials or shapes")
		}
		ns := len(shapes)
		shapes = append(shapes, shapeRec{uniqueName(fmt.Sprintf("polygon%d", ns), hasShape), append([]byte(nil), shapes[ash].Head...), dl})
		inserts[ash] = append(inserts[ash], ins{mat, ns})
	}
	// render commands: after each anchor's first draw, draw the new shapes,
	// then restore the material that was active there
	sbc := b[p.sbc:p.matB]
	var out []byte
	done := map[int]bool{}
	mat := -1
	q := 0
	for q < len(sbc) {
		op := sbc[q]
		n := sbcLen(sbc, q)
		if n <= 0 {
			out = append(out, sbc[q:]...)
			break
		}
		out = append(out, sbc[q:q+n]...)
		switch op & 0x1F {
		case 0x04:
			mat = int(sbc[q+1])
		case 0x05:
			sh := int(sbc[q+1])
			if list, ok := inserts[sh]; ok && !done[sh] {
				done[sh] = true
				for _, x := range list {
					out = append(out, 0x04, byte(x.mat), 0x05, byte(x.shape))
				}
				if mat >= 0 {
					out = append(out, 0x04, byte(mat))
				}
			}
		}
		q += n
		if op&0x1F == 0x01 {
			break
		}
	}
	if len(done) != len(inserts) {
		return errors.New("anchor shape not found in the render commands")
	}
	m.file = p.replace(out, mb.build(), buildShapes(shapes))
	if dt == nil {
		return m.decode()
	}
	nt := dt.build()
	nf := append(append([]byte(nil), tfile[:tat]...), nt...)
	le.PutUint32(nf[8:], uint32(len(nf))) // BTX0 file size
	if tcomp {
		m.rom.SetFile(tfid, lz40Encode(nf))
	} else {
		m.rom.SetFile(tfid, nf)
	}
	return m.decode()
}

// sbcLen is the length of the render command at q (0 if unknown).
func sbcLen(s []byte, q int) int {
	op := s[q]
	switch op & 0x1F {
	case 0x00, 0x01, 0x0B:
		return 1
	case 0x02:
		return 3
	case 0x03, 0x04, 0x05:
		return 2
	case 0x06:
		n := 4
		if op&0x20 != 0 {
			n++
		}
		if op&0x40 != 0 {
			n++
		}
		return n
	case 0x07, 0x08:
		n := 2
		if op&0x20 != 0 {
			n++
		}
		if op&0x40 != 0 {
			n++
		}
		return n
	case 0x09:
		if q+2 < len(s) {
			return 3 + int(s[q+2])*3
		}
	case 0x0A:
		return 9
	case 0x0C, 0x0D:
		return 3
	}
	return 0
}

// trimSBC cuts the render commands after their end command (0x01); the
// model rebuild pads to 4 again.
func trimSBC(s []byte) []byte {
	p := 0
	for p < len(s) {
		op := s[p]
		switch op & 0x1F {
		case 0x00, 0x0B:
			p++
		case 0x01:
			return s[:p+1]
		case 0x02:
			p += 3
		case 0x03, 0x04, 0x05:
			p += 2
		case 0x06:
			q := p + 4
			if op&0x20 != 0 {
				q++
			}
			if op&0x40 != 0 {
				q++
			}
			p = q
		case 0x07, 0x08:
			q := p + 2
			if op&0x20 != 0 {
				q++
			}
			if op&0x40 != 0 {
				q++
			}
			p = q
		case 0x09:
			p += 3 + int(s[p+2])*3
		case 0x0A:
			p += 9
		case 0x0C, 0x0D:
			p += 3
		default:
			return s
		}
	}
	return s
}

// stripify joins triangles that share an edge into triangle strips (DS rule:
// triangle k of a strip is v[k] v[k+1] v[k+2], with the first two swapped for
// odd k, so every triangle keeps its winding). Triangles left alone come back
// as singles.
func stripify(tris [][3]meshVert) (strips [][]meshVert, singles [][3]meshVert) {
	type vk struct {
		x, y, z, s, t int64
		c             uint32
	}
	key := func(v meshVert) vk {
		r := func(f float64) int64 { return int64(math.Round(f * 4096)) }
		return vk{r(v.P.X), r(v.P.Y), r(v.P.Z), r(v.S * 16), r(v.T * 16), v.C}
	}
	n := len(tris)
	keys := make([][3]vk, n)
	type ek struct{ a, b vk }
	byEdge := map[ek][]int{} // directed edge a->b in a triangle's winding
	for i, t := range tris {
		for k := 0; k < 3; k++ {
			keys[i][k] = key(t[k])
		}
		for k := 0; k < 3; k++ {
			e := ek{keys[i][k], keys[i][(k+1)%3]}
			byEdge[e] = append(byEdge[e], i)
		}
	}
	used := make([]bool, n)
	find := func(a, b vk) int { // unused triangle with directed edge a->b
		for _, i := range byEdge[ek{a, b}] {
			if !used[i] {
				return i
			}
		}
		return -1
	}
	third := func(i int, a, b vk) int {
		for k := 0; k < 3; k++ {
			if keys[i][k] != a && keys[i][k] != b {
				return k
			}
		}
		return -1
	}
	for i := 0; i < n; i++ {
		if used[i] {
			continue
		}
		used[i] = true
		// pick the rotation whose last edge continues best
		best, bestRot := []int{}, 0
		for rot := 0; rot < 3; rot++ {
			a, b, c := (rot)%3, (rot+1)%3, (rot+2)%3
			// next (k=1, odd) needs a triangle with directed edge c->b
			if j := find(keys[i][c], keys[i][b]); j >= 0 {
				best, bestRot = []int{a, b, c}, rot
				break
			}
		}
		_ = bestRot
		if len(best) == 0 {
			singles = append(singles, tris[i])
			continue
		}
		st := []meshVert{tris[i][best[0]], tris[i][best[1]], tris[i][best[2]]}
		sk := []vk{keys[i][best[0]], keys[i][best[1]], keys[i][best[2]]}
		for {
			k := len(st) - 2 // index of the next triangle in the strip
			p, q := sk[len(sk)-2], sk[len(sk)-1]
			var j int
			if k%2 == 0 {
				j = find(p, q)
			} else {
				j = find(q, p)
			}
			if j < 0 {
				break
			}
			o := third(j, p, q)
			if o < 0 {
				break
			}
			used[j] = true
			st = append(st, tris[j][o])
			sk = append(sk, keys[j][o])
		}
		strips = append(strips, st)
	}
	return strips, singles
}

func findSameMat(mb *matBlock, rec []byte, names [2]string) int {
	bound := func(list []matBind, name string, id int) bool {
		for _, b := range list {
			if b.Name != name {
				continue
			}
			for _, x := range b.IDs {
				if int(x) == id {
					return true
				}
			}
		}
		return false
	}
	for i, r := range mb.Records {
		if !bytes.Equal(r, rec) {
			continue
		}
		if names[0] != "" && !bound(mb.TexBinds, names[0], i) {
			continue
		}
		if names[1] != "" && !bound(mb.PalBinds, names[1], i) {
			continue
		}
		return i
	}
	return -1
}
