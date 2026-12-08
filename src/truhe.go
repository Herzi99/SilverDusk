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
		p.Raetsel = append(p.Raetsel, PlanRaetsel{Typ: chestModel, X: o.X, Z: o.Z, Rot: o.Rot})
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
