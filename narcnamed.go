package main

import "bytes"

// narcBuildNamed writes a NARC with a flat name table (as worldobject.narc).
func narcBuildNamed(names []string, files [][]byte) []byte {
	var fat, fnt, img bytes.Buffer
	u16 := func(b *bytes.Buffer, v int) { b.Write([]byte{byte(v), byte(v >> 8)}) }
	u32 := func(b *bytes.Buffer, v int) { b.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)}) }
	// identical files share their data (the grown world map has many)
	seen := map[string][2]int{}
	for _, f := range files {
		if at, ok := seen[string(f)]; ok && len(f) > 0 {
			u32(&fat, at[0])
			u32(&fat, at[1])
			continue
		}
		for img.Len()%4 != 0 {
			img.WriteByte(0xFF)
		}
		st := img.Len()
		img.Write(f)
		seen[string(f)] = [2]int{st, img.Len()}
		u32(&fat, st)
		u32(&fat, img.Len())
	}
	for img.Len()%4 != 0 {
		img.WriteByte(0xFF)
	}
	u32(&fnt, 8)
	u16(&fnt, 0)
	u16(&fnt, 1)
	for _, n := range names {
		fnt.WriteByte(byte(len(n)))
		fnt.WriteString(n)
	}
	fnt.WriteByte(0)
	for fnt.Len()%4 != 0 {
		fnt.WriteByte(0xFF)
	}
	var out bytes.Buffer
	out.WriteString("NARC")
	out.Write([]byte{0xFE, 0xFF, 0x00, 0x01})
	u32(&out, 0) // size, set below
	u16(&out, 0x10)
	u16(&out, 3)
	out.WriteString("BTAF")
	u32(&out, 12+fat.Len())
	u16(&out, len(files))
	u16(&out, 0)
	out.Write(fat.Bytes())
	out.WriteString("BTNF")
	u32(&out, 8+fnt.Len())
	out.Write(fnt.Bytes())
	out.WriteString("GMIF")
	u32(&out, 8+img.Len())
	out.Write(img.Bytes())
	b := out.Bytes()
	le.PutUint32(b[8:], uint32(len(b)))
	return b
}
