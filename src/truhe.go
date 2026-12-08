package main

// Chests in built areas. The game's own chests are a system of their own
// (model takarabako, class at ovl0 0x214cf00ff. EU); a built chest is a
// person instead: a free entry of the character table gets the chest
// model, and talking to it gives the contents once (a story flag), then
// says the chest is empty (figures' variants, figuren.go).

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// chestChar finds (once per build) a character without a model of its own
// near the end of the table and gives it the chest model.
func (r *ROM) chestChar() (int, error) {
	if r.chestCharNr > 0 {
		return r.chestCharNr, nil
	}
	fid, ok := r.ByName["flmodel/takarabako.narc"]
	if !ok {
		return 0, errors.New("Truhe: Modell takarabako fehlt")
	}
	ov0, err := r.overlay(0)
	if err != nil {
		return 0, err
	}
	ov0 = append([]byte(nil), ov0...)
	num := func(n string) (uint16, bool) {
		f, ok := r.ByName["flmodel/"+n+".narc"]
		return uint16(f - mapFileFidBase), ok
	}
	m, ok1 := num("f_mut00")
	c, ok2 := num("f_caris00")
	t, ok3 := num("f_terry00")
	if !ok1 || !ok2 || !ok3 {
		return 0, errors.New("Truhe: Figurentabelle nicht gefunden")
	}
	pat := make([]byte, 8)
	le.PutUint16(pat[2:], m)
	le.PutUint16(pat[4:], c)
	le.PutUint16(pat[6:], t)
	p := bytes.Index(ov0, pat)
	if p < 0 || p%2 != 0 {
		return 0, errors.New("Truhe: Figurentabelle nicht gefunden")
	}
	n := 0
	for q := p + 2; q+2 <= len(ov0) && n < 891; q += 2 {
		v := int(le.Uint16(ov0[q:]))
		if v != 0 && !strings.HasPrefix(r.Names[v+mapFileFidBase], "flmodel/") {
			break
		}
		n++
	}
	for ch := n - 1; ch >= 8; ch-- {
		q := p + 2 + 2*ch
		if le.Uint16(ov0[q:]) == 0 {
			le.PutUint16(ov0[q:], uint16(fid-mapFileFidBase))
			if err := r.setOverlay(0, ov0); err != nil {
				return 0, err
			}
			r.chestCharNr = ch
			return ch, nil
		}
	}
	return 0, errors.New("Truhe: keine freie Figur für das Truhenmodell")
}

// chestModel: the object type of the chest seen in the map
const chestModel = "takarabako"

// chestOpen: the open chest, a second object of the same model fixed in the
// last pose of its opening (chestOpenAnim). It waits under the ground and
// takes the place of the closed one once the chest's flag is set; the
// figure models' joint animations do not play on map objects, only their
// first pose is used.
const chestOpen = "takarabako_o"

// chestFigures turns the plan's chests (r:truhe) into people.
func (r *ROM) chestFigures(p *Plan) error {
	var keep []PlanObj
	for _, o := range p.Objekte {
		if o.Typ != "r:truhe" {
			keep = append(keep, o)
			continue
		}
		if o.Merker <= 0 || !missionFlagOK(o.Merker) {
			return errors.New("Truhe ohne Merker (im Baukasten neu setzen)")
		}
		ch, err := r.chestChar()
		if err != nil {
			return err
		}
		item := ""
		var give []mOp
		if o.Inhalt > 0 {
			its := r.missionItems()
			if o.Inhalt < len(its) {
				item = its[o.Inhalt].Name
			}
			give = append(give, mOp{Kind: "item", A: o.Inhalt})
		}
		if o.Muenzen > 0 {
			give = append(give, mOp{Kind: "coins", A: o.Muenzen})
		}
		give = append(give, mOp{Kind: "flag", A: o.Merker})
		found := rewardText(o.Muenzen, item)
		empty := "The chest is empty."
		if ML.Code == "BO5P" {
			empty = "Die Truhe ist leer."
		}
		if found == "" {
			found = empty
		}
		// what is seen: the chest model as a still object of the map
		p.Raetsel = append(p.Raetsel, PlanRaetsel{Typ: chestModel, X: o.X, Z: o.Z, Rot: o.Rot, gone: o.Merker},
			PlanRaetsel{Typ: chestOpen, X: o.X, Z: o.Z, Rot: o.Rot, show: o.Merker})
		p.Figuren = append(p.Figuren, PlanFigur{Char: ch, X: o.X, Z: o.Z, Dir: o.Rot,
			Varianten: []FigVariante{
				{Flag: o.Merker, Gesetzt: true, Text: empty},
				{Flag: o.Merker, Gesetzt: false, Text: found, Danach: give},
			}})
	}
	p.Objekte = keep
	return nil
}

// importNarcModel copies the model of a figure archive (flmodel/<x>.narc:
// mdl.nsbmdbin, mdl.nsbtxbin) into the map as object model name, so it can
// stand in the map's object list (no animations: it stays as modelled).
func (a *App) importNarcModel(folder, narcPath, name string) (float64, error) {
	raw, ok := a.rom.ByName[narcPath]
	if !ok {
		return 0, fmt.Errorf("%s fehlt", narcPath)
	}
	d := a.rom.File(raw)
	if len(d) > 0 && d[0] == 0x40 {
		var err error
		if d, err = lz40Decode(d); err != nil {
			return 0, err
		}
	}
	names, files := narcNames(d), narcFiles(d)
	get := func(n string) []byte {
		for i, nm := range names {
			if nm == n && i < len(files) {
				f := files[i]
				if len(f) > 0 && f[0] == 0x40 {
					if u, err := lz40Decode(f); err == nil {
						return u
					}
				}
				return f
			}
		}
		return nil
	}
	mdl, tx := get("mdl.nsbmdbin"), get("mdl.nsbtxbin")
	if mdl == nil || tx == nil {
		return 0, fmt.Errorf("%s: Modell oder Texturen fehlen", narcPath)
	}
	sf, err := parseNFile(mdl)
	if err != nil || len(sf.Blocks) == 0 {
		return 0, fmt.Errorf("%s: Modell nicht lesbar", narcPath)
	}
	smdl, err := parseNBlock(sf.Blocks[0], 0)
	if err != nil || len(smdl.Dict.Names) == 0 {
		return 0, fmt.Errorf("%s: Modell nicht lesbar", narcPath)
	}
	at := bytes.Index(tx, []byte("TEX0"))
	if at < 0 {
		return 0, fmt.Errorf("%s: keine Texturen", narcPath)
	}
	st, err := parseTEX0(tx[at:])
	if err != nil {
		return 0, err
	}
	dfid, dd, dcomp, ok := a.rom.loadPlain(a.rom.mapModelPath(folder))
	if !ok {
		return 0, errors.New("das Gebiet hat kein Modell")
	}
	df, err := parseNFile(dd)
	if err != nil {
		return 0, err
	}
	dmdl, err := parseNBlock(df.Blocks[0], 0)
	if err != nil {
		return 0, err
	}
	if dmdl.item(name) == nil {
		blob := append([]byte(nil), smdl.item(smdl.Dict.Names[0])...)
		if len(blob) < 0x40 {
			return 0, errors.New("Modell zu kurz")
		}
		blob = blob[:min(len(blob), int(le.Uint32(blob)))]
		if name == chestOpen { // the lid open, in the model itself
			ok := false
			if ca := get("OPEN.nsbca"); ca != nil {
				if cf, err := parseNFile(ca); err == nil && len(cf.Blocks) > 0 {
					if cb, err := parseNBlock(cf.Blocks[0], 0); err == nil && len(cb.Dict.Names) > 0 {
						blob, ok = poseLast(blob, cb.itemToEnd(cb.Dict.Names[0]))
					}
				}
			}
			if !ok {
				return 0, errors.New("offene Truhe: Pose nicht gefunden")
			}
		}
		dm, err := a.rom.LoadMapModel(folder)
		if err != nil {
			return 0, err
		}
		tfid, tfile, tcomp, tat, dt, err := dm.texFile()
		if err != nil {
			return 0, err
		}
		matB := int(le.Uint32(blob[8:]))
		shpB := int(le.Uint32(blob[12:]))
		mb, err := parseMatBlock(blob, matB)
		if err != nil {
			return 0, err
		}
		texOf, palOf := map[int]string{}, map[int]string{}
		for _, b := range mb.TexBinds {
			for _, id := range b.IDs {
				texOf[int(id)] = b.Name
			}
		}
		for _, b := range mb.PalBinds {
			for _, id := range b.IDs {
				palOf[int(id)] = b.Name
			}
		}
		renameT, renameP := map[string]string{}, map[string]string{}
		for id := range mb.Records {
			tn, pn := texOf[id], palOf[id]
			if tn == "" {
				continue
			}
			if _, done := renameT[tn]; done {
				continue
			}
			nt, np, err := dt.importTexture(st, tn, pn)
			if err != nil {
				return 0, fmt.Errorf("Textur %s: %w", tn, err)
			}
			renameT[tn] = nt
			if pn != "" {
				renameP[pn] = np
			}
		}
		for i := range mb.TexBinds {
			if n, ok := renameT[mb.TexBinds[i].Name]; ok {
				mb.TexBinds[i].Name = n
			}
		}
		for i := range mb.PalBinds {
			if n, ok := renameP[mb.PalBinds[i].Name]; ok {
				mb.PalBinds[i].Name = n
			}
		}
		nm := mb.build()
		if len(nm) != shpB-matB {
			return 0, errors.New("unerwartete Materialgröße")
		}
		copy(blob[matB:], nm)
		dmdl.add(name, blob)
		df.Blocks[0] = dmdl.build()
		a.rom.storePlain(dfid, df.build(), dcomp)
		nt := dt.build()
		nf := append(append([]byte(nil), tfile[:tat]...), nt...)
		le.PutUint32(nf[8:], uint32(len(nf)))
		a.rom.storePlain(tfid, nf, tcomp)
	}
	// its standing pose: figure models are jointed and only take shape
	// with an animation; the map's .nsbca gets it under the object's name
	if ca := get("STAND.nsbca"); ca != nil {
		cf, err := parseNFile(ca)
		if err == nil && len(cf.Blocks) > 0 {
			cb, err := parseNBlock(cf.Blocks[0], 0)
			if err == nil && len(cb.Dict.Names) > 0 {
				fid, md, comp, ok := a.rom.loadPlain("mapdata/flmap/" + folder + "/" + folder + ".nsbca")
				if ok && len(md) >= 16 && md[0] >= 'A' {
					mf, err := parseNFile(md)
					if err == nil && len(mf.Blocks) > 0 {
						mb, err := parseNBlock(mf.Blocks[0], 0)
						if err == nil && mb.Magic == cb.Magic && mb.item(name) == nil {
							mb.add(name, cb.itemToEnd(cb.Dict.Names[0]))
							mf.Blocks[0] = mb.build()
							a.rom.storePlain(fid, mf.build(), comp)
						}
					}
				}
			}
		}
	}
	delete(a.mapViews, folder)
	return a.objectMinY(folder, name), nil
}

// poseLast writes the last rotation of each node that a joint animation
// (J.AC) turns into the model's own node data (pivot form), so the model
// shows that pose without animation (map objects do not play the joint
// animations of figure models). Node data: flags u16, m00 fx16, then
// translation (3 fx32) unless bit 0, rotation unless bit 1 (pivot: A, B
// fx16 with bit 3, pivot and signs in bits 4–10; else 8 fx16), scale (3+3
// fx32) unless bit 2. The node data must still fit before the render
// commands; translations of at most 1/256 are dropped to make room.
func poseLast(blob, jac []byte) ([]byte, bool) {
	if len(blob) < 0x48 || len(jac) < 0x14 || string(jac[:4]) != "J\x00AC" {
		return blob, false
	}
	pivots := int(le.Uint32(jac[0xC:]))
	rots := map[int][2]uint16{} // node -> info, the last rotation (pivot entry)
	nn := int(le.Uint16(jac[6:]))
	for i := 0; i < nn; i++ {
		p := int(le.Uint16(jac[0x14+2*i:]))
		if p+4 > len(jac) {
			continue
		}
		fl := le.Uint16(jac[p:])
		node := int(jac[p+3])
		p += 4
		if fl&1 == 0 {
			for c := 0; c < 3; c++ {
				if fl&(8<<c) != 0 {
					p += 4
				} else {
					p += 8
				}
			}
		}
		if fl&0x40 != 0 || fl&0x100 != 0 || p+8 > len(jac) {
			continue // no turning (or a fixed one)
		}
		info, off := le.Uint32(jac[p:]), int(le.Uint32(jac[p+4:]))
		end := int(info>>16) & 0x0FFF
		step := 1 << ((info >> 30) & 3)
		n := (end - int(info&0xFFFF) + step - 1) / step
		if n < 1 || off+2*n > len(jac) {
			continue
		}
		v := int(le.Uint16(jac[off+2*(n-1):]))
		if v&0x8000 == 0 {
			continue // a full matrix: not handled
		}
		e := pivots + 6*(v&0x7FFF)
		if e+6 > len(jac) || le.Uint16(jac[e+2:]) == 0x1000 && le.Uint16(jac[e+4:]) == 0 {
			continue // none or no turn
		}
		rots[node] = [2]uint16{le.Uint16(jac[e:]), uint16(e)}
	}
	if len(rots) == 0 {
		return blob, false
	}
	out := append([]byte(nil), blob...)
	const dictAt = 0x40
	d, _, err := ParseNDict(out, dictAt)
	if err != nil || d.Unit != 4 {
		return blob, false
	}
	info := dictAt + int(le.Uint16(out[dictAt+6:]))
	type node struct {
		fl   uint16
		m00  []byte
		t    []byte
		r    []byte
		rest []byte
	}
	var ns []node
	first := len(out)
	for i := range d.Names {
		o := dictAt + int(le.Uint32(d.Data[i]))
		if o < first {
			first = o
		}
		if o+4 > len(out) {
			return blob, false
		}
		fl := le.Uint16(out[o:])
		x := node{fl: fl, m00: append([]byte(nil), out[o+2:o+4]...)}
		p := o + 4
		if fl&1 == 0 {
			x.t = append([]byte(nil), out[p:p+12]...)
			p += 12
		}
		if fl&2 == 0 {
			l := 16
			if fl&8 != 0 {
				l = 4
			}
			x.r = append([]byte(nil), out[p:p+l]...)
			p += l
		}
		if fl&4 == 0 {
			x.rest = append([]byte(nil), out[p:p+24]...)
		}
		ns = append(ns, x)
	}
	for i := range ns {
		rv, ok := rots[i]
		if !ok {
			continue
		}
		e := int(rv[1])
		ns[i].fl = ns[i].fl&^(0x7FA) | 0x8 | uint16(le.Uint16(jac[e:])&0x7F)<<4
		ns[i].r = append([]byte(nil), jac[e+2:e+6]...)
	}
	size := func() int {
		n := 0
		for _, x := range ns {
			n += 4 + len(x.t) + len(x.r) + len(x.rest)
		}
		return n
	}
	sbc := int(le.Uint32(out[4:]))
	if first+size() > sbc {
		for i := range ns {
			if ns[i].t == nil {
				continue
			}
			small := true
			for c := 0; c < 3; c++ {
				if v := int32(le.Uint32(ns[i].t[4*c:])); v > 16 || v < -16 {
					small = false
				}
			}
			if small {
				ns[i].t = nil
				ns[i].fl |= 1
			}
		}
	}
	if first+size() > sbc {
		return blob, false
	}
	p := first
	for i, x := range ns {
		le.PutUint32(out[info+4+4*i:], uint32(p-dictAt))
		le.PutUint16(out[p:], x.fl)
		copy(out[p+2:], x.m00)
		p += 4
		for _, part := range [][]byte{x.t, x.r, x.rest} {
			copy(out[p:], part)
			p += len(part)
		}
	}
	return out, true
}
