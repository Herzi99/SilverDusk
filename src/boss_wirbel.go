package main

// The Psynergy vortex's look in battle: the field vortex (model kym_eh of
// the place kym_cave_3, with its swirl) packed as a battle model, in the
// place of the model of an enemy the game does not use (wirbelEnemy). A
// vortex of a boss battle stands in the group as that enemy, with the row
// of the enemy chosen for it.
//
// A battle model (model/btlchr/en/<name>/<name>.cbarc) is a NARC: member 0
// a table (u32 count, then u32 offset | type << 24: 0 the model BMD0 with
// its textures, 2 BTA0, 4 BMA0, 8 the motions, 15 the animation files),
// members 1.. one BCA0 each (one JNT0 animation named "00", "01", …). All
// members are LZ-compressed. The motions: entries of u32 name length, u32
// name offset (from the entry), u16 first and last frame; a zero entry;
// the names. The animation files: entries of u32 2, u32 name offset, u16
// first and last frame of the file in the frames of the motions.

import (
	"errors"
	"fmt"
	"sort"
)

// wirbelEnemy: Thunder Ball (smballbl), an enemy no group of the game uses,
// whose model no other enemy shares.
const (
	wirbelEnemy = 219
	wirbelModel = "model/btlchr/en/smballbl/smballbl.cbarc"
	wirbelPlace = "kym_cave_3"
	wirbelObj   = "kym_eh"
)

// jntRange: where an animation's data lie, relative to the item.
type jntRef struct {
	at   int // the u32 offset in the item
	size int // bytes of data behind it
}

// jntRefs reads a JNT0 animation item (from its start, with everything
// stored behind it in its block): the offsets of its curves and how much
// data each has, the offsets of its two rotation tables and the indexes
// into them.
func jntRefs(it []byte) (refs []jntRef, rotAt [2]int, pivots, bases []int, end int, err error) {
	if len(it) < 20 || it[0] != 'J' || string(it[2:4]) != "AC" {
		return nil, rotAt, nil, nil, 0, errors.New("no joint animation")
	}
	nobj := int(le.Uint16(it[6:]))
	rotAt = [2]int{12, 16}
	u32 := func(o int) int {
		if o+4 > len(it) {
			err = errors.New("joint animation out of range")
			return 0
		}
		return int(le.Uint32(it[o:]))
	}
	samples := func(info int) int {
		start, stop := info&0xffff, info>>16&0xfff
		shift := info >> 30 & 3
		n := (stop - start) >> shift
		if shift > 0 {
			n++
		}
		return max(n, 1)
	}
	var rotIdx []jntRef // offsets of index arrays (u16 each)
	end = 20 + 2*nobj
	for i := 0; i < nobj; i++ {
		o := int(le.Uint16(it[20+2*i:]))
		if o+4 > len(it) {
			return nil, rotAt, nil, nil, 0, errors.New("joint out of range")
		}
		fl := int(le.Uint16(it[o:]))
		p := o + 4
		if fl&1 == 0 {
			if fl&6 == 0 {
				for k := 0; k < 3; k++ {
					if fl&(8<<k) != 0 {
						p += 4
						continue
					}
					info := u32(p)
					w := 4
					if info>>29&1 != 0 {
						w = 2
					}
					refs = append(refs, jntRef{p + 4, samples(info) * w})
					p += 8
				}
			}
			if fl&0xc0 == 0 {
				if fl&0x100 != 0 {
					rotIdx = append(rotIdx, jntRef{-p, 1})
					p += 4
				} else {
					info := u32(p)
					n := samples(info)
					refs = append(refs, jntRef{p + 4, n * 2})
					rotIdx = append(rotIdx, jntRef{p + 4, n})
					p += 8
				}
			}
			if fl&0x600 == 0 {
				for k := 0; k < 3; k++ {
					if fl&(0x800<<k) != 0 {
						p += 8
						continue
					}
					info := u32(p)
					w := 8
					if info>>29&1 != 0 {
						w = 4
					}
					refs = append(refs, jntRef{p + 4, samples(info) * w})
					p += 8
				}
			}
		}
		end = max(end, p)
		// the joints' records follow each other
		for k := 0; k < nobj; k++ {
			if n := int(le.Uint16(it[20+2*k:])); n > o && n < p {
				return nil, rotAt, nil, nil, 0, errors.New("joint records overlap")
			}
		}
	}
	if err != nil {
		return nil, rotAt, nil, nil, 0, err
	}
	for _, r := range rotIdx {
		var idx []int
		if r.at < 0 {
			idx = []int{int(le.Uint16(it[-r.at:]))}
		} else {
			d := u32(r.at)
			for k := 0; k < r.size; k++ {
				if d+2*k+2 > len(it) {
					return nil, rotAt, nil, nil, 0, fmt.Errorf("rotation out of range at %d (data %d, %d of %d)", r.at, d, k, r.size)
				}
				idx = append(idx, int(le.Uint16(it[d+2*k:])))
			}
		}
		for _, v := range idx {
			if v&0x8000 != 0 {
				pivots = append(pivots, v&0x7fff)
			} else {
				bases = append(bases, v)
			}
		}
	}
	return refs, rotAt, pivots, bases, end, err
}

// jntAlone: the animation item with only its own data behind it (an item
// of a place's animation file shares one data area with the others).
func jntAlone(it []byte) ([]byte, error) {
	refs, rotAt, pivots, bases, hend, err := jntRefs(it)
	if err != nil {
		return nil, err
	}
	type span struct{ lo, hi int }
	var spans []span
	for _, r := range refs {
		o := int(le.Uint32(it[r.at:]))
		spans = append(spans, span{o, o + r.size})
	}
	maxOf := func(v []int) int {
		m := -1
		for _, x := range v {
			m = max(m, x)
		}
		return m
	}
	// the rotation tables: pivots of 6 bytes, bases of 10
	piv, bas := int(le.Uint32(it[rotAt[0]:])), int(le.Uint32(it[rotAt[1]:]))
	if m := maxOf(pivots); m >= 0 {
		spans = append(spans, span{piv, piv + 6*(m+1)})
	}
	if m := maxOf(bases); m >= 0 {
		spans = append(spans, span{bas, bas + 10*(m+1)})
	}
	for _, s := range spans {
		if s.lo < hend || s.hi > len(it) {
			return nil, fmt.Errorf("joint data out of range (%d..%d of %d)", s.lo, s.hi, len(it))
		}
	}
	// the spans, merged, behind the header; each offset moves with its span
	sort.Slice(spans, func(a, b int) bool { return spans[a].lo < spans[b].lo })
	var merged []span
	for _, s := range spans {
		if n := len(merged); n > 0 && s.lo <= merged[n-1].hi+16 {
			merged[n-1].hi = max(merged[n-1].hi, s.hi)
			continue
		}
		merged = append(merged, s)
	}
	out := append([]byte(nil), it[:hend]...)
	type move struct{ lo, hi, to int }
	var moves []move
	for _, s := range merged {
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
		moves = append(moves, move{s.lo, s.hi, len(out)})
		out = append(out, it[s.lo:s.hi]...)
	}
	re := func(at int) {
		o := int(le.Uint32(it[at:]))
		for _, m := range moves {
			if o >= m.lo && o < m.hi {
				le.PutUint32(out[at:], uint32(o-m.lo+m.to))
				return
			}
		}
	}
	for _, r := range refs {
		re(r.at)
	}
	if len(pivots) > 0 {
		re(rotAt[0])
	}
	if len(bases) > 0 {
		re(rotAt[1])
	}
	return out, nil
}

// oneItemFile: a Nitro animation file (head from like) with one block of
// one item.
func oneItemFile(like []byte, magic, name string, item []byte) ([]byte, error) {
	f, err := parseNFile(like)
	if err != nil {
		return nil, err
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil {
		return nil, err
	}
	if b.Magic != magic {
		return nil, fmt.Errorf("%s erwartet, %s gefunden", magic, b.Magic)
	}
	b.Dict = &NDict{Unit: 4}
	b.Items, b.Of = nil, nil
	b.add(name, item)
	f.Head = f.Head[:20]
	le.PutUint16(f.Head[14:], 1)
	f.Blocks = [][]byte{b.build()}
	return f.build(), nil
}

// wirbelMotions: frames of the vortex's motions (n frames of its swirl):
// waiting plays the whole swirl, the others its start.
func wirbelMotions(names []string, n int) [][2]int {
	out := make([][2]int, len(names))
	for i, m := range names {
		switch m {
		case "T_POSE", "T-POSE":
			out[i] = [2]int{0, 0}
		case "ALL":
			out[i] = [2]int{0, n}
		case "WAIT_L", "WAIT":
			out[i] = [2]int{1, n}
		default:
			out[i] = [2]int{1, min(n, 30)}
		}
	}
	return out
}

// frameTable: entries of u32 name length (kind 0) or kind, u32 name offset
// (from that word), u16 first and last frame; u32 0; the names.
func frameTable(names []string, frames [][2]int, kind int) []byte {
	head := 12*len(names) + 4
	out := make([]byte, head)
	var str []byte
	for i, n := range names {
		k := kind
		if k == 0 {
			k = len(n)
		}
		le.PutUint32(out[12*i:], uint32(k))
		le.PutUint32(out[12*i+4:], uint32(head+len(str)-(12*i+4)))
		le.PutUint16(out[12*i+8:], uint16(frames[i][0]))
		le.PutUint16(out[12*i+10:], uint16(frames[i][1]))
		str = append(append(str, n...), 0)
	}
	out = append(out, str...)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	return out
}

// motionNames: the names of a battle model's motions table.
func motionNames(t []byte) []string {
	var out []string
	for p := 0; p+12 <= len(t); p += 12 {
		n := int(le.Uint32(t[p:]))
		if n == 0 {
			break
		}
		s := p + 4 + int(le.Uint32(t[p+4:]))
		if s+n > len(t) {
			break
		}
		out = append(out, string(t[s:s+n]))
	}
	return out
}

// narcOf: a NARC of files without names (head from like).
func narcOf(like []byte, files [][]byte) ([]byte, error) {
	if len(like) < 0x1c || string(like[:4]) != "NARC" || string(like[16:20]) != "BTAF" {
		return nil, errors.New("kein NARC")
	}
	btnf := 0x10 + int(le.Uint32(like[0x14:]))
	if btnf+8 > len(like) || string(like[btnf:btnf+4]) != "BTNF" {
		return nil, errors.New("kein NARC")
	}
	fnt := like[btnf : btnf+int(le.Uint32(like[btnf+4:]))]
	head := append([]byte(nil), like[:0x10]...)
	btaf := make([]byte, 12+8*len(files))
	copy(btaf, "BTAF")
	le.PutUint32(btaf[4:], uint32(len(btaf)))
	le.PutUint16(btaf[8:], uint16(len(files)))
	head = append(append(head, btaf...), fnt...)
	le.PutUint16(head[0x0c:], 0x10)
	le.PutUint16(head[0x0e:], 3)
	var gm []byte
	for i, f := range files {
		for len(gm)%4 != 0 {
			gm = append(gm, 0xff)
		}
		le.PutUint32(btaf[12+8*i:], uint32(len(gm)))
		gm = append(gm, f...)
		le.PutUint32(btaf[16+8*i:], uint32(len(gm)))
	}
	for len(gm)%4 != 0 {
		gm = append(gm, 0xff)
	}
	copy(head[0x10:], btaf)
	out := append(head, "GMIF"...)
	out = le.AppendUint32(out, uint32(8+len(gm)))
	out = append(out, gm...)
	le.PutUint32(out[8:], uint32(len(out)))
	return out, nil
}

// wirbelCbarc: the battle model of the Psynergy vortex, in the place of
// the model of wirbelEnemy (whose names and motions it keeps).
func (r *ROM) wirbelCbarc() ([]byte, error) {
	fid, ok := r.ByName[wirbelModel]
	if !ok {
		return nil, errors.New("Kampfmodell für den Psynergie-Wirbel fehlt")
	}
	orig := r.File(fid)
	mem := narcFiles(orig)
	if len(mem) < 2 {
		return nil, errors.New("Kampfmodell für den Psynergie-Wirbel unbekannt")
	}
	c0, err := lz40Decode(mem[0])
	if err != nil {
		return nil, err
	}
	var bmd, motions []byte
	for i := 0; i < int(le.Uint32(c0)) && 8+4*i <= len(c0); i++ {
		v := le.Uint32(c0[4+4*i:])
		o := int(v & 0xffffff)
		end := len(c0)
		if i+1 < int(le.Uint32(c0)) {
			end = int(le.Uint32(c0[8+4*i:]) & 0xffffff)
		}
		if o > end || end > len(c0) {
			return nil, errors.New("Kampfmodell für den Psynergie-Wirbel unbekannt")
		}
		switch v >> 24 {
		case 0:
			bmd = c0[o:end]
		case 8:
			motions = c0[o:end]
		}
	}
	names := motionNames(motions)
	if bmd == nil || len(names) == 0 {
		return nil, errors.New("Kampfmodell für den Psynergie-Wirbel unbekannt")
	}
	// the model and its textures
	bf, err := parseNFile(bmd)
	if err != nil || len(bf.Blocks) < 2 {
		return nil, errors.New("Kampfmodell für den Psynergie-Wirbel unbekannt")
	}
	mdl, err := parseNBlock(bf.Blocks[0], 0)
	if err != nil || len(mdl.Dict.Names) == 0 {
		return nil, errors.New("Kampfmodell für den Psynergie-Wirbel unbekannt")
	}
	mname := mdl.Dict.Names[0]
	place := "mapdata/flmap/" + wirbelPlace + "/" + wirbelPlace
	_, sd, _, ok := r.loadPlain(place + ".nsbmd")
	if !ok {
		return nil, errors.New("Feldmodell des Psynergie-Wirbels fehlt")
	}
	sf, err := parseNFile(sd)
	if err != nil {
		return nil, err
	}
	smdl, err := parseNBlock(sf.Blocks[0], 0)
	if err != nil {
		return nil, err
	}
	blob := append([]byte(nil), smdl.item(wirbelObj)...)
	if len(blob) < 0x40 {
		return nil, errors.New("Feldmodell des Psynergie-Wirbels fehlt")
	}
	blob = blob[:min(len(blob), int(le.Uint32(blob)))]
	sm, err := r.LoadMapModel(wirbelPlace)
	if err != nil {
		return nil, err
	}
	_, _, _, _, st, err := sm.texFile()
	if err != nil {
		return nil, err
	}
	dt, err := parseTEX0(bf.Blocks[1])
	if err != nil {
		return nil, err
	}
	dt.Tex = &NDict{Unit: dt.Tex.Unit}
	dt.Pal = &NDict{Unit: dt.Pal.Unit}
	dt.texData, dt.comp, dt.compInfo, dt.palData = nil, nil, nil, nil
	matB := int(le.Uint32(blob[8:]))
	shpB := int(le.Uint32(blob[12:]))
	mb, err := parseMatBlock(blob, matB)
	if err != nil {
		return nil, err
	}
	palOf := map[string]string{}
	for _, b := range mb.TexBinds {
		for _, id := range b.IDs {
			for _, p := range mb.PalBinds {
				for _, pid := range p.IDs {
					if pid == id {
						palOf[b.Name] = p.Name
					}
				}
			}
		}
	}
	for _, b := range mb.TexBinds {
		nt, np, err := dt.importTexture(st, b.Name, palOf[b.Name])
		if err != nil {
			return nil, fmt.Errorf("Textur %s: %w", b.Name, err)
		}
		if nt != b.Name || (np != "" && np != palOf[b.Name]) {
			return nil, fmt.Errorf("Textur %s doppelt", b.Name)
		}
	}
	if len(mb.build()) != shpB-matB {
		return nil, errors.New("Materialblock unerwartet")
	}
	mdl.Dict = &NDict{Unit: 4}
	mdl.Items, mdl.Of = nil, nil
	mdl.add(mname, blob)
	bf.Blocks[0] = mdl.build()
	bf.Blocks[1] = dt.build()
	newBMD := bf.build()
	// its animations: the swirl (joints), its texture and colour changes
	anim := func(ext, magic string) ([]byte, int, error) {
		_, d, _, ok := r.loadPlain(place + ext)
		if !ok {
			return nil, 0, errors.New("Animation des Psynergie-Wirbels fehlt")
		}
		f, err := parseNFile(d)
		if err != nil {
			return nil, 0, err
		}
		b, err := parseNBlock(f.Blocks[0], 0)
		if err != nil {
			return nil, 0, err
		}
		it := b.itemToEnd(wirbelObj)
		if it == nil {
			return nil, 0, errors.New("Animation des Psynergie-Wirbels fehlt")
		}
		if magic == "JNT0" {
			if it, err = jntAlone(it); err != nil {
				return nil, 0, err
			}
		}
		out, err := oneItemFile(d, magic, mname, it)
		return out, int(le.Uint16(it[4:])), err
	}
	bca, frames, err := anim(".nsbca", "JNT0")
	if err != nil {
		return nil, err
	}
	// the battle names its animation files "00", "01", …
	if bca, err = oneItemFileRename(bca, "00"); err != nil {
		return nil, err
	}
	bta, _, err := anim(".nsbta", "SRT0")
	if err != nil {
		return nil, err
	}
	bma, _, err := anim(".nsbma", "MAT0")
	if err != nil {
		return nil, err
	}
	parts := []struct {
		kind int
		data []byte
	}{
		{0, newBMD}, {2, bta}, {4, bma},
		{8, frameTable(names, wirbelMotions(names, frames), 0)},
		{15, frameTable([]string{"00"}, [][2]int{{1, frames}}, 2)},
	}
	head := 4 + 4*len(parts)
	tab := make([]byte, head)
	le.PutUint32(tab, uint32(len(parts)))
	for i, p := range parts {
		for len(tab)%4 != 0 {
			tab = append(tab, 0)
		}
		le.PutUint32(tab[4+4*i:], uint32(len(tab))|uint32(p.kind)<<24)
		tab = append(tab, p.data...)
	}
	return narcOf(orig, [][]byte{lz40EncodeVRAM(tab), lz40EncodeVRAM(bca)})
}

// oneItemFileRename: the file's one item under another name.
func oneItemFileRename(file []byte, name string) ([]byte, error) {
	f, err := parseNFile(file)
	if err != nil {
		return nil, err
	}
	b, err := parseNBlock(f.Blocks[0], 0)
	if err != nil {
		return nil, err
	}
	b.Dict.Names[0] = name
	f.Blocks[0] = b.build()
	return f.build(), nil
}
