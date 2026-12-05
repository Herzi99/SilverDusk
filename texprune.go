package main

// pruneTextures drops textures and palettes from a map's .nsbtx that no
// triangle of the model uses any more (after clearMap the old map's textures
// stay behind and eat the small texture memory).
func (a *App) pruneTextures(folder string) (before, after int, err error) {
	m, err := a.rom.LoadMapModel(folder)
	if err != nil {
		return 0, 0, err
	}
	usedT, usedP := map[string]bool{}, map[string]bool{}
	for _, t := range m.Tris {
		if t.mat != nil {
			usedT[t.mat.texName] = true
			usedP[t.mat.palName] = true
		}
	}
	fid, file, comp, at, t, err := m.texFile()
	if err != nil {
		return 0, 0, err
	}
	tb, pb := t.usage()
	before = tb + pb
	nt := &tex0{hdr: t.hdr, Tex: &NDict{Unit: t.Tex.Unit}, Pal: &NDict{Unit: t.Pal.Unit}}
	for i, n := range t.Tex.Names {
		if !usedT[n] {
			continue
		}
		param := le.Uint32(t.Tex.Data[i])
		_, _, fmtc, size := texSize(param)
		e := append([]byte(nil), t.Tex.Data[i]...)
		converted := false
		if fmtc == 5 {
			// a 4x4-compressed texture forces a VRAM layout that leaves too
			// little room (the change to the world map then hangs): only the
			// hidden anchor triangle of the base map uses one, so it becomes
			// a plain 8x8 16-colour texture
			nt.texData = pad8(nt.texData)
			no := len(nt.texData)
			nt.texData = append(nt.texData, make([]byte, 32)...)
			param = param&0xC00F0000 | 3<<26 | uint32(no>>3)
			le.PutUint32(e, param)
			converted = true
		}
		if !converted {
			off := int(param&0xFFFF) << 3
			nt.texData = pad8(nt.texData)
			no := len(nt.texData)
			nt.texData = append(nt.texData, t.texData[off:off+size]...)
			le.PutUint32(e, param&^0xFFFF|uint32(no>>3))
		}
		nt.Tex.Names = append(nt.Tex.Names, n)
		nt.Tex.Data = append(nt.Tex.Data, e)
	}
	nt.texData = pad8(nt.texData)
	for i, n := range t.Pal.Names {
		if !usedP[n] {
			continue
		}
		pb := t.palSlice(i, 4) // up to 256 colours or the next palette
		nt.palData = pad8(nt.palData)
		po := len(nt.palData)
		nt.palData = append(nt.palData, pb...)
		e := append([]byte(nil), t.Pal.Data[i]...)
		le.PutUint16(e, uint16(po>>3))
		nt.Pal.Names = append(nt.Pal.Names, n)
		nt.Pal.Data = append(nt.Pal.Data, e)
	}
	nt.palData = pad8(nt.palData)
	tb, pb = nt.usage()
	after = tb + pb
	nf := append(append([]byte(nil), file[:at]...), nt.build()...)
	le.PutUint32(nf[8:], uint32(len(nf)))
	if comp {
		a.rom.SetFile(fid, lz40Encode(nf))
	} else {
		a.rom.SetFile(fid, nf)
	}
	return before, after, nil
}
