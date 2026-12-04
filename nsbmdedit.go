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
