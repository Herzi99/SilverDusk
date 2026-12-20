package main

// Structured editing of NSBMD models and NSBTX textures: adding materials,
// shapes and textures. Everything is rebuilt from parsed parts, and the
// round-trip tests check that unchanged files come out byte for byte.

import (
	"bytes"
	"errors"
	"fmt"
)

// ---------------------------------------------------------------------------
// Material block of a model:
//
//	u16 texture-bind dict offset, u16 palette-bind dict offset
//	material dict (entry: u32 record offset), texture binds, palette binds
//	(entry: u16 list offset, u8 count, u8 flag), material-id lists,
//	padding to 4, material records (u16 at +2 is the record size)

type matBind struct {
	Name string
	IDs  []byte
	Flag byte
}

type matBlock struct {
	Names    []string
	Records  [][]byte
	TexBinds []matBind
	PalBinds []matBind
	unitMat  int
}

func parseMatBlock(b []byte, matB int) (*matBlock, error) {
	if matB+4 > len(b) {
		return nil, errors.New("material block out of range")
	}
	mb := &matBlock{}
	md, _, err := ParseNDict(b, matB+4)
	if err != nil {
		return nil, err
	}
	mb.unitMat = md.Unit
	for i, n := range md.Names {
		o := matB + int(le.Uint32(md.Data[i]))
		if o+4 > len(b) {
			return nil, errors.New("material record out of range")
		}
		size := int(le.Uint16(b[o+2:]))
		if size < 4 || o+size > len(b) {
			return nil, fmt.Errorf("bad material record size %d", size)
		}
		mb.Names = append(mb.Names, n)
		mb.Records = append(mb.Records, append([]byte(nil), b[o:o+size]...))
	}
	binds := func(off int) ([]matBind, error) {
		d, _, err := ParseNDict(b, matB+off)
		if err != nil {
			return nil, err
		}
		var out []matBind
		for i, n := range d.Names {
			lo := matB + int(le.Uint16(d.Data[i]))
			cnt := int(d.Data[i][2])
			if lo+cnt > len(b) {
				return nil, errors.New("bind list out of range")
			}
			out = append(out, matBind{n, append([]byte(nil), b[lo:lo+cnt]...), d.Data[i][3]})
		}
		return out, nil
	}
	if mb.TexBinds, err = binds(int(le.Uint16(b[matB:]))); err != nil {
		return nil, err
	}
	if mb.PalBinds, err = binds(int(le.Uint16(b[matB+2:]))); err != nil {
		return nil, err
	}
	return mb, nil
}

func (mb *matBlock) build() []byte {
	// sizes of the three dictionaries do not depend on offsets, so lay out first
	bindDict := func(bs []matBind) *NDict {
		d := &NDict{Unit: 4}
		for _, x := range bs {
			d.Names = append(d.Names, x.Name)
			d.Data = append(d.Data, make([]byte, 4))
		}
		return d
	}
	md := &NDict{Unit: 4}
	for _, n := range mb.Names {
		md.Names = append(md.Names, n)
		md.Data = append(md.Data, make([]byte, 4))
	}
	td, pd := bindDict(mb.TexBinds), bindDict(mb.PalBinds)
	mdLen, tdLen, pdLen := len(md.Build()), len(td.Build()), len(pd.Build())
	texOff := 4 + mdLen
	palOff := texOff + tdLen
	listPos := palOff + pdLen
	for i, x := range mb.TexBinds {
		le.PutUint16(td.Data[i], uint16(listPos))
		td.Data[i][2], td.Data[i][3] = byte(len(x.IDs)), x.Flag
		listPos += len(x.IDs)
	}
	for i, x := range mb.PalBinds {
		le.PutUint16(pd.Data[i], uint16(listPos))
		pd.Data[i][2], pd.Data[i][3] = byte(len(x.IDs)), x.Flag
		listPos += len(x.IDs)
	}
	recPos := (listPos + 3) &^ 3
	for i, r := range mb.Records {
		le.PutUint32(md.Data[i], uint32(recPos))
		recPos += len(r)
	}
	out := make([]byte, 4, recPos)
	le.PutUint16(out[0:], uint16(texOff))
	le.PutUint16(out[2:], uint16(palOff))
	out = append(out, md.Build()...)
	out = append(out, td.Build()...)
	out = append(out, pd.Build()...)
	for _, x := range mb.TexBinds {
		out = append(out, x.IDs...)
	}
	for _, x := range mb.PalBinds {
		out = append(out, x.IDs...)
	}
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	for _, r := range mb.Records {
		out = append(out, r...)
	}
	return out
}

func (mb *matBlock) bind(list *[]matBind, name string, id int) {
	for i := range *list {
		if (*list)[i].Name == name {
			(*list)[i].IDs = append((*list)[i].IDs, byte(id))
			return
		}
	}
	*list = append(*list, matBind{Name: name, IDs: []byte{byte(id)}})
}

// ---------------------------------------------------------------------------
// Rebuilding model 0 with a new material block and/or new shapes.

type modelParts struct {
	file   []byte // decompressed file
	bo     int    // BMD0 offset
	mdl, M int    // MDL0 block, model 0 (absolute in bmd)
	size   int
	sbc    int
	matB   int
	shpB   int
	evp    int
}

func modelPartsOf(file []byte) (*modelParts, error) {
	bo := bytes.Index(file, []byte("BMD0"))
	if bo < 0 {
		return nil, errors.New("no BMD0")
	}
	b := file[bo:]
	mdl := int(le.Uint32(b[0x10:]))
	ms := readDict(b, mdl+8)
	if len(ms) == 0 {
		return nil, errors.New("no model")
	}
	M := mdl + int(le.Uint32(ms[0].data))
	p := &modelParts{file: file, bo: bo, mdl: mdl, M: M, size: int(le.Uint32(b[M:]))}
	p.sbc = M + int(le.Uint32(b[M+4:]))
	p.matB = M + int(le.Uint32(b[M+8:]))
	p.shpB = M + int(le.Uint32(b[M+12:]))
	p.evp = M + int(le.Uint32(b[M+16:]))
	if !(p.sbc < p.matB && p.matB < p.shpB && p.shpB <= p.evp && p.evp <= M+p.size) {
		return nil, errors.New("unexpected model layout")
	}
	return p, nil
}

// replaceModel0 swaps model 0's SBC, material and shape blocks and fixes
// every size and offset behind them.
func (p *modelParts) replace(sbc, mat, shp []byte) []byte {
	b := p.file[p.bo:]
	head := b[p.M:p.sbc]
	tail := b[p.evp : p.M+p.size] // envelopes and anything appended after them
	nm := make([]byte, 0, len(head)+len(sbc)+len(mat)+len(shp)+len(tail))
	nm = append(nm, head...)
	nm = append(nm, sbc...)
	for len(nm)%4 != 0 {
		nm = append(nm, 0)
	}
	matOff := len(nm)
	nm = append(nm, mat...)
	shpOff := len(nm)
	nm = append(nm, shp...)
	evpOff := len(nm)
	nm = append(nm, tail...)
	le.PutUint32(nm[0:], uint32(len(nm)))
	le.PutUint32(nm[4:], uint32(p.sbc-p.M))
	le.PutUint32(nm[8:], uint32(matOff))
	le.PutUint32(nm[12:], uint32(shpOff))
	le.PutUint32(nm[16:], uint32(evpOff))
	delta := len(nm) - p.size
	out := make([]byte, 0, len(b)+delta)
	out = append(out, b[:p.M]...)
	out = append(out, nm...)
	out = append(out, b[p.M+p.size:]...)
	// models after model 0
	info := p.mdl + 8 + int(le.Uint16(out[p.mdl+8+6:]))
	unit := int(le.Uint16(out[info:]))
	n := int(out[p.mdl+8+1])
	for i := 1; i < n; i++ {
		q := info + 4 + i*unit
		if off := int(le.Uint32(out[q:])); p.mdl+off > p.M {
			le.PutUint32(out[q:], uint32(off+delta))
		}
	}
	le.PutUint32(out[p.mdl+4:], le.Uint32(out[p.mdl+4:])+uint32(delta))
	le.PutUint32(out[8:], le.Uint32(out[8:])+uint32(delta))
	for i := 0; i < int(le.Uint16(out[14:])); i++ {
		q := 16 + i*4
		if off := int(le.Uint32(out[q:])); off > p.mdl {
			le.PutUint32(out[q:], uint32(off+delta))
		}
	}
	return append(append([]byte(nil), p.file[:p.bo]...), out...)
}

// ---------------------------------------------------------------------------
// TEX0 (textures and palettes):
//
//	0x0C u16 texture data size >> 3, 0x0E u16 texture dict offset
//	0x14 u32 texture data offset
//	0x1C u16 4x4 data size >> 3, 0x1E u16 (texture dict offset again)
//	0x24 u32 4x4 data offset, 0x28 u32 4x4 index data offset
//	0x30 u32 palette size >> 3 (bit 31 kept as is), 0x34 palette dict, 0x38 palette data
//
// Layout: header, texture dict, palette dict, texture data, 4x4 data,
// 4x4 index data, palette data.

type tex0 struct {
	hdr      []byte
	Tex      *NDict // entry: u32 params, u32 extra
	Pal      *NDict // entry: u16 offset >> 3, u16 flags
	texData  []byte
	comp     []byte
	compInfo []byte
	palData  []byte
	scaled   map[string]int // Placeholders (texpack.go): how much smaller.
}

func parseTEX0(tb []byte) (*tex0, error) {
	if len(tb) < 0x3C || string(tb[:4]) != "TEX0" {
		return nil, errors.New("no TEX0")
	}
	t := &tex0{hdr: append([]byte(nil), tb[:0x3C]...)}
	var err error
	if t.Tex, _, err = ParseNDict(tb, int(le.Uint16(tb[0x0E:]))); err != nil {
		return nil, err
	}
	if t.Pal, _, err = ParseNDict(tb, int(le.Uint32(tb[0x34:]))); err != nil {
		return nil, err
	}
	td, tl := int(le.Uint32(tb[0x14:])), int(le.Uint16(tb[0x0C:]))<<3
	cd, cl := int(le.Uint32(tb[0x24:])), int(le.Uint16(tb[0x1C:]))<<3
	ci := int(le.Uint32(tb[0x28:]))
	pd, pl := int(le.Uint32(tb[0x38:])), int(le.Uint32(tb[0x30:])&0x7FFFFFFF)<<3
	if td+tl > len(tb) || cd+cl > len(tb) || ci+cl/2 > len(tb) || pd+pl > len(tb) {
		return nil, errors.New("TEX0 data out of range")
	}
	t.texData = append([]byte(nil), tb[td:td+tl]...)
	t.comp = append([]byte(nil), tb[cd:cd+cl]...)
	t.compInfo = append([]byte(nil), tb[ci:ci+cl/2]...)
	t.palData = append([]byte(nil), tb[pd:pd+pl]...)
	return t, nil
}

func (t *tex0) build() []byte {
	h := append([]byte(nil), t.hdr...)
	tdict, pdict := t.Tex.Build(), t.Pal.Build()
	pos := 0x3C
	le.PutUint16(h[0x0E:], uint16(pos))
	le.PutUint16(h[0x1E:], uint16(pos))
	pos += len(tdict)
	le.PutUint32(h[0x34:], uint32(pos))
	pos += len(pdict)
	le.PutUint32(h[0x14:], uint32(pos))
	le.PutUint16(h[0x0C:], uint16(len(t.texData)>>3))
	pos += len(t.texData)
	le.PutUint32(h[0x24:], uint32(pos))
	le.PutUint16(h[0x1C:], uint16(len(t.comp)>>3))
	pos += len(t.comp)
	le.PutUint32(h[0x28:], uint32(pos))
	pos += len(t.compInfo)
	le.PutUint32(h[0x38:], uint32(pos))
	le.PutUint32(h[0x30:], le.Uint32(h[0x30:])&0x80000000|uint32(len(t.palData)>>3))
	pos += len(t.palData)
	out := make([]byte, 0, pos)
	out = append(out, h...)
	out = append(out, tdict...)
	out = append(out, pdict...)
	out = append(out, t.texData...)
	out = append(out, t.comp...)
	out = append(out, t.compInfo...)
	out = append(out, t.palData...)
	le.PutUint32(out[4:], uint32(len(out)))
	return out
}

func texSize(param uint32) (w, h, fmtc, bytes int) {
	w = 8 << (param >> 20 & 7)
	h = 8 << (param >> 23 & 7)
	fmtc = int(param >> 26 & 7)
	bpp := map[int]int{1: 8, 2: 2, 3: 4, 4: 8, 5: 2, 6: 8, 7: 16}[fmtc]
	return w, h, fmtc, w * h * bpp / 8
}

var palColors = map[int]int{1: 32, 2: 4, 3: 16, 4: 256, 6: 8}

// palSlice returns the palette's bytes: as many colours as the format needs,
// cut at the next palette.
func (t *tex0) palSlice(i int, fmtc int) []byte {
	off := int(le.Uint16(t.Pal.Data[i])) << 3
	end := len(t.palData)
	for j := range t.Pal.Names {
		if o := int(le.Uint16(t.Pal.Data[j])) << 3; o > off && o < end {
			end = o
		}
	}
	if n, ok := palColors[fmtc]; ok && off+n*2 < end {
		end = off + n*2
	}
	return t.palData[off:end]
}

func pad8(b []byte) []byte {
	for len(b)%8 != 0 {
		b = append(b, 0)
	}
	return b
}

func uniqueName(base string, taken func(string) bool) string {
	if len(base) > 16 {
		base = base[:16]
	}
	if !taken(base) {
		return base
	}
	for i := 2; i < 100; i++ {
		s := fmt.Sprintf("_%d", i)
		n := base
		if len(n)+len(s) > 16 {
			n = n[:16-len(s)]
		}
		if !taken(n + s) {
			return n + s
		}
	}
	return base
}

// importTexture copies texture tex (with palette pal, may be "") from src
// into t. It returns the names used in t. A texture already present with
// the same pixels is reused.
func (t *tex0) importTexture(src *tex0, tex, pal string) (string, string, error) {
	ti := -1
	for i, n := range src.Tex.Names {
		if n == tex {
			ti = i
		}
	}
	if ti < 0 {
		return "", "", fmt.Errorf("texture %q not found", tex)
	}
	param := le.Uint32(src.Tex.Data[ti])
	_, _, fmtc, size := texSize(param)
	if fmtc == 5 {
		return "", "", errors.New("compressed (4x4) textures cannot be copied yet")
	}
	off := int(param&0xFFFF) << 3
	if off+size > len(src.texData) {
		return "", "", errors.New("texture data out of range")
	}
	pix := src.texData[off : off+size]
	var palBytes []byte
	pi := -1
	if pal != "" && fmtc != 7 {
		for i, n := range src.Pal.Names {
			if n == pal {
				pi = i
			}
		}
		if pi < 0 {
			return "", "", fmt.Errorf("palette %q not found", pal)
		}
		palBytes = src.palSlice(pi, fmtc)
	}
	has := func(d *NDict) func(string) bool {
		return func(s string) bool {
			for _, n := range d.Names {
				if n == s {
					return true
				}
			}
			return false
		}
	}
	// reuse identical pixels and palette already in this map, whatever their name
	findPal := func() string {
		for j, pn := range t.Pal.Names {
			po := int(le.Uint16(t.Pal.Data[j])) << 3
			if po+len(palBytes) <= len(t.palData) && bytes.Equal(t.palData[po:po+len(palBytes)], palBytes) {
				return pn
			}
		}
		return ""
	}
	for i, n := range t.Tex.Names {
		p := le.Uint32(t.Tex.Data[i])
		_, _, f2, s2 := texSize(p)
		o := int(p&0xFFFF) << 3
		// the same settings too (above all colour 0 transparent: shared
		// with an opaque copy, a cut-out turns black where it is clear)
		if f2 != fmtc || s2 != size || p&^0xFFFF != param&^0xFFFF || o+size > len(t.texData) || !bytes.Equal(t.texData[o:o+size], pix) {
			continue
		}
		if pi < 0 {
			return n, "", nil
		}
		if pn := findPal(); pn != "" {
			return n, pn, nil
		}
		// same pixels, new palette
		pn := uniqueName(pal, has(t.Pal))
		t.palData = pad8(t.palData)
		po := len(t.palData)
		t.palData = append(t.palData, palBytes...)
		t.palData = pad8(t.palData)
		pe := append([]byte(nil), src.Pal.Data[pi]...)
		le.PutUint16(pe, uint16(po>>3))
		t.Pal.Names = append(t.Pal.Names, pn)
		t.Pal.Data = append(t.Pal.Data, pe)
		return n, pn, nil
	}
	tn := uniqueName(tex, has(t.Tex))
	t.texData = pad8(t.texData)
	no := len(t.texData)
	if no>>3 > 0xFFFF {
		return "", "", errors.New("texture memory of this map is full")
	}
	t.texData = append(t.texData, pix...)
	t.texData = pad8(t.texData)
	ne := append([]byte(nil), src.Tex.Data[ti]...)
	le.PutUint32(ne, param&^0xFFFF|uint32(no>>3))
	t.Tex.Names = append(t.Tex.Names, tn)
	t.Tex.Data = append(t.Tex.Data, ne)
	pn := ""
	if pi >= 0 {
		pn = uniqueName(pal, has(t.Pal))
		t.palData = pad8(t.palData)
		po := len(t.palData)
		t.palData = append(t.palData, palBytes...)
		t.palData = pad8(t.palData)
		pe := append([]byte(nil), src.Pal.Data[pi]...)
		le.PutUint16(pe, uint16(po>>3))
		t.Pal.Names = append(t.Pal.Names, pn)
		t.Pal.Data = append(t.Pal.Data, pe)
	}
	if len(t.Tex.Names) > 255 || len(t.Pal.Names) > 255 {
		return "", "", errors.New("too many textures in this map")
	}
	return tn, pn, nil
}

// TEX0 memory used by a map, in bytes (texel data and palettes).
func (t *tex0) usage() (texels, palettes int) {
	return len(t.texData) + len(t.comp) + len(t.compInfo), len(t.palData)
}

// ---------------------------------------------------------------------------
// Shape block: dict (entry: u32 record offset), records (u16 0, u16 size,
// u32 flags, u32 display-list offset from the record, u32 display-list size),
// display lists.

type shapeRec struct {
	Name string
	Head []byte // record without the two offset/size words
	DL   []byte
}

func parseShapes(b []byte, shpB, end int) ([]shapeRec, error) {
	d, _, err := ParseNDict(b, shpB)
	if err != nil {
		return nil, err
	}
	var out []shapeRec
	for i, n := range d.Names {
		so := shpB + int(le.Uint32(d.Data[i]))
		if so+16 > len(b) {
			return nil, errors.New("shape record out of range")
		}
		size := int(le.Uint16(b[so+2:]))
		if size < 16 {
			size = 16
		}
		dl := so + int(le.Uint32(b[so+8:]))
		dn := int(le.Uint32(b[so+12:]))
		if dl < 0 || dl+dn > len(b) {
			return nil, errors.New("display list out of range")
		}
		out = append(out, shapeRec{n, append([]byte(nil), b[so:so+size]...), append([]byte(nil), b[dl:dl+dn]...)})
	}
	return out, nil
}

func buildShapes(shapes []shapeRec) []byte {
	d := &NDict{Unit: 4}
	for _, s := range shapes {
		d.Names = append(d.Names, s.Name)
		d.Data = append(d.Data, make([]byte, 4))
	}
	dl := len(d.Build())
	recPos := dl
	recs := make([]int, len(shapes))
	for i, s := range shapes {
		recs[i] = recPos
		recPos += len(s.Head)
	}
	dlPos := recPos
	out := make([]byte, recPos)
	for i, s := range shapes {
		le.PutUint32(d.Data[i], uint32(recs[i]))
		h := append([]byte(nil), s.Head...)
		for dlPos%4 != 0 {
			dlPos++
		}
		le.PutUint32(h[8:], uint32(dlPos-recs[i]))
		le.PutUint32(h[12:], uint32(len(s.DL)))
		copy(out[recs[i]:], h)
		dlPos += len(s.DL)
	}
	copy(out, d.Build())
	for _, s := range shapes {
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		out = append(out, s.DL...)
	}
	return out
}

// sbcAfterShape returns the position right after the first "draw shape"
// command for shape in the render commands, and the material active there.
func sbcAfterShape(b []byte, sbc, end, shape int) (int, int) {
	p, mat := sbc, -1
	for steps := 0; p < end && steps < 20000; steps++ {
		op := b[p]
		switch op & 0x1F {
		case 0x00, 0x0B:
			p++
		case 0x01:
			return -1, -1
		case 0x02:
			p += 3
		case 0x03:
			p += 2
		case 0x04:
			mat = int(b[p+1])
			p += 2
		case 0x05:
			if int(b[p+1]) == shape {
				return p + 2, mat
			}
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
			return -1, -1
		}
	}
	return -1, -1
}
