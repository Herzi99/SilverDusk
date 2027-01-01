package main

// One build from an unmodified Dark Dawn (EU) ROM to the Silver Dusk ROM:
// base changes (Tüftlers Laden west exit, world-map places, bridge, quarry)
// and then the towns of a Baukasten project. Used by the browser build
// (wasm) and by the tests; needs nothing but the clean ROM and the project.

import (
	"bytes"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

//go:embed moddata/*
var modData embed.FS

// afterEndEnabled: the "Nach dem Ende wieder alles erreichbar" feature
// (nachEndeOffen) is on: the project's option in the builder decides whether
// its build steps run (after the end, the Grave Eclipse is over, Belinsk can be
// left and the Konpa passage is open; see CHANGELOG 0.2.8). Set it to false
// to leave those steps out whatever the projects say.
const afterEndEnabled = true

// LoadROMBytes reads a ROM image from memory.
func LoadROMBytes(d []byte) (*ROM, error) {
	return loadROMData(d, "")
}

// noteOvl3Table remembers where the game's entrance table of overlay 3 lies
// (rows: its rows without the end row) when it is about to be moved: that
// space is free afterwards.
func (r *ROM) noteOvl3Table(ov []byte, rows int) {
	if r.ovl3DeadOff != 0 {
		return
	}
	r.ovl3DeadOff = int(le.Uint32(ov[0x38e4:])) - int(ML.FieldBase)
	r.ovl3DeadLen = (rows + 1) * 20
}

// arm9Dec returns the decompressed arm9 the build works on (kept in newArm9).
func (r *ROM) arm9Dec() ([]byte, int, error) {
	raw, pp, err := r.arm9Params()
	if err != nil {
		return nil, 0, err
	}
	if r.newArm9 != nil {
		return r.newArm9, pp, nil
	}
	ramBase := le.Uint32(r.Data[0x28:])
	cend := le.Uint32(raw[pp+0x14:])
	a9 := append([]byte(nil), raw...)
	if cend != 0 {
		if a9, err = blzDecode(raw[:cend-ramBase]); err != nil {
			return nil, 0, err
		}
	}
	le.PutUint32(a9[pp+0x14:], 0)
	r.newArm9 = a9
	return a9, pp, nil
}

// setAreaRow writes a row of the area table.
func (r *ROM) setAreaRow(area, ovl, msg, mapNr, grp, x int) error {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return err
	}
	ro := ML.AreaTab + 12*area
	le.PutUint32(a9[ro:], uint32(ovl))
	le.PutUint16(a9[ro+4:], uint16(msg))
	le.PutUint16(a9[ro+6:], uint16(mapNr))
	le.PutUint16(a9[ro+8:], uint16(grp))
	le.PutUint16(a9[ro+10:], uint16(x))
	return nil
}

// overlay table changes applied after Build: size (ram, bss) and an entry
// to take load address etc. from
type ovlFix struct {
	ram, bss uint32
	from     int // -1: keep
}

func (r *ROM) fixOvl(id int, ram, bss uint32, from int) {
	if r.ovlFixes == nil {
		r.ovlFixes = map[int]ovlFix{}
	}
	r.ovlFixes[id] = ovlFix{ram, bss, from}
}

// newOvl is an overlay added to the game (new id after the last one).
type newOvl struct {
	id, fid int
	from    int // entry to copy load address etc. from
}

// addOverlay adds an overlay file and returns its id. Ids continue after
// the last overlay of the ROM; the table grows at build time.
func (r *ROM) addOverlay(data []byte, from int) int {
	n := int(le.Uint32(r.Data[0x54:])) / 32
	id := n + len(r.newOvls)
	fids := r.AddDir(fmt.Sprintf("sd_ovl%d", id), []addFile{{Name: fmt.Sprintf("overlay_%04d.bin", id), Data: data}})
	r.newOvls = append(r.newOvls, newOvl{id: id, fid: fids[0], from: from})
	r.OvlFid[id] = fids[0]
	return id
}

// finishOvlTable applies size fixes and appends new overlays (the table
// moves behind the used area when it grows).
func (r *ROM) finishOvlTable(out []byte, used uint32) ([]byte, uint32) {
	ovt, n := le.Uint32(out[0x50:]), le.Uint32(out[0x54:])
	tab := append([]byte(nil), out[ovt:ovt+n]...)
	if r.ovtTable != nil { // the table as an export gives it (export.go)
		tab = append([]byte(nil), r.ovtTable...)
	}
	ent := func(id int) []byte {
		if id*32+32 > len(tab) {
			return nil
		}
		return tab[id*32 : id*32+32]
	}
	for _, no := range r.newOvls {
		e := make([]byte, 32)
		if src := ent(no.from); src != nil {
			copy(e, src)
		}
		le.PutUint32(e[0:], uint32(no.id))
		le.PutUint32(e[24:], uint32(no.fid))
		tab = append(tab, e...)
	}
	for id, f := range r.ovlFixes {
		e := ent(id)
		if e == nil {
			continue
		}
		if f.from >= 0 {
			if src := ent(f.from); src != nil {
				s := append([]byte(nil), src...)
				copy(e[4:24], s[4:24])
				copy(e[28:32], s[28:32])
			}
		}
		le.PutUint32(e[8:], f.ram)
		le.PutUint32(e[12:], f.bss)
	}
	if len(tab) == int(n) { // no new overlays: the table stays where it is
		copy(out[ovt:], tab)
		return out, used
	}
	ns := (used + 0x1FF) &^ 0x1FF
	ne := ns + uint32(len(tab))
	if int(ne) > len(out) {
		g := make([]byte, int(ne)-len(out))
		for i := range g {
			g[i] = 0xFF
		}
		out = append(out, g...)
	}
	copy(out[ns:], tab)
	le.PutUint32(out[0x50:], ns)
	le.PutUint32(out[0x54:], uint32(len(tab)))
	return out, ne
}

func applyOvlFixes(rom []byte, fx map[int]ovlFix) {
	ovt, n := le.Uint32(rom[0x50:]), le.Uint32(rom[0x54:])
	ent := map[int][]byte{}
	for i := uint32(0); i < n; i += 32 {
		e := rom[ovt+i : ovt+i+32]
		ent[int(le.Uint32(e))] = e
	}
	for id, f := range fx {
		e := ent[id]
		if e == nil {
			continue
		}
		if f.from >= 0 {
			src := append([]byte(nil), ent[f.from]...)
			copy(e[4:24], src[4:24])
			copy(e[28:32], src[28:32])
		}
		le.PutUint32(e[8:], f.ram)
		le.PutUint32(e[12:], f.bss)
	}
}

// ---------------------------------------------------------------------
// Tüftlers Laden: west exit (event 111, cells at x -14.5/-13.5) to the
// quarry/pass (area 459, entrance 1) and arrival point 11 there.

func baseTinkWest(r *ROM) error {
	const passArea = 459
	tk, err := lz40Decode(r.File(r.OvlFid[22]))
	if err != nil {
		return err
	}
	const evLit, cellLit, evOff, cellOff, tkBss = 912, 892, 1996, 2348, 32
	var ev, cells []byte
	for p := evOff; int32(le.Uint32(tk[p:])) >= 0; p += 16 {
		ev = append(ev, tk[p:p+16]...)
	}
	row := make([]byte, 16)
	le.PutUint32(row[0:], 9)
	le.PutUint32(row[4:], 111)
	le.PutUint16(row[8:], 0xffff)
	le.PutUint16(row[10:], 9)
	le.PutUint16(row[12:], passArea)
	le.PutUint16(row[14:], 1)
	ev = append(ev, row...)
	ev = append(ev, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	for p := cellOff; ; p += 20 {
		if le.Uint32(tk[p+12:]) == 0 && le.Uint32(tk[p:]) == 0 && le.Uint32(tk[p+16:]) == 0 {
			break
		}
		cells = append(cells, tk[p:p+20]...)
	}
	for k := 0; k < 8; k++ {
		c := make([]byte, 20)
		fxw(c[0:], []float64{-14.5, -13.5}[k/4])
		fxw(c[8:], []float64{4.5, 5.5, 6.5, 7.5}[k%4])
		le.PutUint32(c[12:], 0x901)
		le.PutUint32(c[16:], 111)
		cells = append(cells, c...)
	}
	cells = append(cells, make([]byte, 20)...)
	nt, evAddr := ovlAppend(tk, tkBss, ev)
	cellAddr := ML.FieldBase + uint32(len(nt))
	nt = append(nt, cells...)
	le.PutUint32(nt[evLit:], evAddr)
	le.PutUint32(nt[cellLit:], cellAddr)
	const entLit, entOff = 936, 1644
	var ents []byte
	p := entOff
	for ; le.Uint32(tk[p:]) != 0xffff; p += 32 {
		ents = append(ents, tk[p:p+32]...)
	}
	e11 := append([]byte(nil), tk[entOff+32*6:entOff+32*7]...)
	le.PutUint32(e11[0:], 11)
	fxw(e11[4:], -12.5)
	le.PutUint32(e11[8:], 0)
	fxw(e11[12:], 5.5)
	le.PutUint32(e11[16:], 0x4000)
	ents = append(ents, e11...)
	ents = append(ents, tk[p:p+32]...)
	entAddr := ML.FieldBase + uint32(len(nt))
	nt = append(nt, ents...)
	le.PutUint32(nt[entLit:], entAddr)
	r.SetFile(r.OvlFid[22], lz40Encode(nt))
	r.fixOvl(22, uint32(len(nt)), 0, -1)
	return nil
}

func ovlAppend(ov []byte, bss int, data []byte) ([]byte, uint32) {
	n := append(append([]byte(nil), ov...), make([]byte, bss)...)
	addr := ML.FieldBase + uint32(len(n))
	return append(n, data...), addr
}

// ---------------------------------------------------------------------
// World map places.

// WorldPlace is a new place on the world map: a model (an existing one by
// name, or a new model file), its entry in worldInst, the rows of the
// entrance table (where walking onto it leads) and where the player appears
// when coming out of it.
type WorldPlace struct {
	Name     string  // entry name = model file name without .bin
	NewModel []byte  // model narc to add as Name.bin (nil: existing model)
	Inst     []byte  // 64-byte instance record (index is filled in); nil: from X,Y,Z,Rot
	X, Y, Z  float64 // used when Inst is nil
	RotY     float64
	ScaleX   float64 // stretch along the model's x (0: 1)
	Box      float64 // half size of the trigger box along x (0: 3)
	BoxZ     float64 // the same along z (0: as Box)
	Area     int     // where it leads (3 with Ent = own zone: locked)
	Ent      int
	ArrDX    float64 // arrival offset from the model
	ArrDZ    float64
	Decor    bool // no entrance (a bridge): no table rows
	Share    bool // reuse the model id of the first entry with this name
	idx      int
}

// addWorldPlaces appends places (instances from 80 on, zone = 40 + index)
// and rebuilds the entrance and arrival tables behind overlay 3.
func addWorldPlaces(r *ROM, places []*WorldPlace) error {
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	names, files := narcNames(raw), narcFiles(raw)
	wi, woi := -1, -1
	for i, n := range names {
		switch n {
		case "worldInst.bin":
			wi = i
		case "worldobject.narc":
			woi = i
		}
	}
	if wi < 0 || woi < 0 {
		return errors.New("world map files not found")
	}
	inst, err := lz40Decode(files[wi])
	if err != nil {
		return err
	}
	nEnt := int(le.Uint32(inst[5:]))
	maxIdx := 0
	modelOf := map[string]uint32{}
	p := 9
	for e := 0; e < nEnt; e++ {
		cnt := int(le.Uint32(inst[p+4:]))
		nl := int(le.Uint32(inst[p+8:]))
		ename := string(inst[p+12 : p+12+nl])
		p += 12 + nl
		if _, ok := modelOf[ename]; !ok {
			modelOf[ename] = le.Uint32(inst[p+64*cnt:])
		}
		for k := 0; k < cnt; k++ {
			if ix := int(int32(le.Uint32(inst[p:]))); ix > maxIdx && ix < 1000 {
				maxIdx = ix
			}
			p += 64
		}
		p += 4 + 5
	}
	var buf bytes.Buffer
	buf.Write(inst)
	w := func(v uint32) { binary.Write(&buf, binary.LittleEndian, v) }
	var newModels []*WorldPlace
	for _, pl := range places {
		maxIdx++
		pl.idx = maxIdx
		rec := make([]byte, 64)
		if pl.Inst != nil {
			copy(rec, pl.Inst)
		} else {
			le.PutUint32(rec[4:], 1)
			fxw(rec[8:], pl.X)
			fxw(rec[12:], pl.Y)
			fxw(rec[16:], pl.Z)
			sx := pl.ScaleX
			if sx == 0 {
				sx = 1
			}
			fxw(rec[20:], sx)
			fxw(rec[24:], 1)
			fxw(rec[28:], 1)
			le.PutUint32(rec[36:], uint32(int(math.Round(pl.RotY/360*65536)))&0xffff)
		}
		le.PutUint32(rec[0:], uint32(maxIdx))
		w(0)
		w(1)
		w(uint32(len(pl.Name)))
		buf.WriteString(pl.Name)
		buf.Write(rec)
		if m, ok := modelOf[pl.Name]; ok && pl.Share {
			w(m)
		} else {
			w(uint32(nEnt))
		}
		buf.Write([]byte{0xff, 0xff, 0xff, 0xff, 0xff})
		nEnt++
		if pl.NewModel != nil {
			newModels = append(newModels, pl)
		}
	}
	out := buf.Bytes()
	le.PutUint32(out[5:], uint32(nEnt))
	files[wi] = lz40Encode(out)
	if len(newModels) > 0 {
		wo := files[woi]
		comp := len(wo) > 0 && wo[0] == 0x40
		if comp {
			if wo, err = lz40Decode(wo); err != nil {
				return err
			}
		}
		on, of := narcNames(wo), narcFiles(wo)
		for _, pl := range newModels {
			on = append(on, pl.Name+".bin")
			of = append(of, lz40Encode(pl.NewModel))
		}
		wo = narcBuildNamed(on, of)
		if comp {
			wo = lz40Encode(wo)
		}
		files[woi] = wo
	}
	r.SetFile(wfid, narcBuild(raw, files))
	// overlay 3: entrance table (20-byte rows, end zone -1) and arrival
	// table (12-byte rows, end id -1), both rebuilt behind the overlay
	ofid := r.OvlFid[3]
	ov, err := lz40Decode(r.File(ofid))
	if err != nil {
		return err
	}
	base := len(ov)
	if r.ovl3Base > 0 { // tables already moved once: drop the old copies
		base = r.ovl3Base
	}
	readRows := func(addr, size int, end func([]byte) bool) []byte {
		var t []byte
		for q := addr - int(ML.FieldBase); q+size <= len(ov); q += size {
			if end(ov[q : q+size]) {
				break
			}
			t = append(t, ov[q:q+size]...)
		}
		return t
	}
	tb := readRows(int(le.Uint32(ov[0x38e4:])), 20, func(e []byte) bool { return int16(le.Uint16(e)) == -1 })
	r.noteOvl3Table(ov, len(tb))
	if r.belinskEpAfterEnd { // after the end: Belinsk (zone 95) to the epilogue town (424), the Endless Wall to its daylight twins
		var tmpl []byte
		has := false
		for i := 0; i+20 <= len(tb); i += 20 {
			if le.Uint16(tb[i:]) == 95 && le.Uint16(tb[i+16:]) == 424 {
				has = true
			}
			if le.Uint16(tb[i:]) == 95 && le.Uint16(tb[i+16:]) == 206 {
				tmpl = append([]byte(nil), tb[i:i+20]...)
			}
		}
		if !has && tmpl != nil {
			le.PutUint16(tmpl[16:], 424)                        // area → epilogue Belinsk
			le.PutUint16(tmpl[18:], 19)                         // entrance 19: town centre, away from the edge exits
			le.PutUint16(tmpl[2:], uint16(flagAfterDD)|flagSet) // only while 0x711 is set (after the end)
			tb = append(tmpl, tb...)                            // before the normal Belinsk row
		}
		// the Endless Wall: after the end its world map rows lead to the
		// daylight twins of its areas (afterend_wall.go), same entrance
		var front []byte
		for i := 0; i+20 <= len(tb); i += 20 {
			tw, ok := wallTwinOf(int(le.Uint16(tb[i+16:])))
			if !ok || le.Uint16(tb[i+2:]) == uint16(flagAfterDD)|flagSet {
				continue
			}
			dup := false
			for j := 0; j+20 <= len(tb); j += 20 {
				dup = dup || le.Uint16(tb[j:]) == le.Uint16(tb[i:]) && int(le.Uint16(tb[j+16:])) == tw
			}
			if !dup {
				row := append([]byte(nil), tb[i:i+20]...)
				le.PutUint16(row[16:], uint16(tw))
				le.PutUint16(row[2:], uint16(flagAfterDD)|flagSet)
				front = append(front, row...)
			}
		}
		tb = append(front, tb...)
	}
	at := readRows(int(le.Uint32(ov[0x29a4:])), 12, func(e []byte) bool { return int16(le.Uint16(e)) == -1 })
	for _, pl := range places {
		if pl.Decor {
			continue
		}
		zone := pl.idx + 40
		box, boxZ := pl.Box, pl.BoxZ
		if box == 0 {
			box = 3
		}
		if boxZ == 0 {
			boxZ = box
		}
		e := make([]byte, 20)
		le.PutUint16(e[0:], uint16(zone))
		le.PutUint16(e[4:], 0xffff)
		fxw(e[8:], box)
		fxw(e[12:], boxZ)
		area, ent := pl.Area, pl.Ent
		if area == 0 {
			area, ent = 3, zone
		}
		le.PutUint16(e[16:], uint16(area))
		le.PutUint16(e[18:], uint16(ent))
		tb = append(tb, e...)
		a := make([]byte, 12)
		le.PutUint16(a[0:], uint16(zone))
		le.PutUint16(a[2:], uint16(zone))
		fxw(a[4:], pl.ArrDX)
		fxw(a[8:], pl.ArrDZ)
		at = append(at, a...)
	}
	term := make([]byte, 20)
	le.PutUint16(term, 0xffff)
	tb = append(tb, term...)
	at = append(at, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	const bss = 192
	nov := append(append([]byte(nil), ov[:base]...), make([]byte, bss)...)
	tabAddr := int(ML.FieldBase) + len(nov)
	nov = append(nov, tb...)
	arrAddr := int(ML.FieldBase) + len(nov)
	nov = append(nov, at...)
	le.PutUint32(nov[0x38e4:], uint32(tabAddr))
	for k, d := range []int{0, 4, 8, 2} {
		le.PutUint32(nov[0x29a4+4*k:], uint32(arrAddr+d))
	}
	if len(nov) > ov3Space {
		return errors.New("world map tables do not fit behind overlay 3")
	}
	r.ovl3Base = base
	r.SetFile(ofid, lz40Encode(nov))
	r.fixOvl(3, uint32(len(nov)), 0, -1)
	return nil
}

// moveWorldPlace moves an instance (keeps y when y is NaN).
func moveWorldPlace(r *ROM, idx int, x, y, z float64, rotY float64) error {
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	names, files := narcNames(raw), narcFiles(raw)
	for i, n := range names {
		if n != "worldInst.bin" {
			continue
		}
		inst, err := lz40Decode(files[i])
		if err != nil {
			return err
		}
		p := 9
		nEnt := int(le.Uint32(inst[5:]))
		for e := 0; e < nEnt; e++ {
			cnt := int(le.Uint32(inst[p+4:]))
			nl := int(le.Uint32(inst[p+8:]))
			p += 12 + nl
			for k := 0; k < cnt; k++ {
				if int(le.Uint32(inst[p:])) == idx {
					fxw(inst[p+8:], x)
					if !math.IsNaN(y) {
						fxw(inst[p+12:], y)
					}
					fxw(inst[p+16:], z)
					if !math.IsNaN(rotY) {
						le.PutUint32(inst[p+36:], uint32(int(math.Round(rotY/360*65536)))&0xffff)
					}
					files[i] = lz40Encode(inst)
					r.SetFile(wfid, narcBuild(raw, files))
					return nil
				}
				p += 64
			}
			p += 4 + 5
		}
	}
	return fmt.Errorf("world place %d not found", idx)
}

// worldModelFile returns a model of worldobject.narc (decompressed).
func worldModelFile(r *ROM, name string) ([]byte, error) {
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	names, files := narcNames(raw), narcFiles(raw)
	for i, n := range names {
		if n != "worldobject.narc" {
			continue
		}
		wo := files[i]
		if len(wo) > 0 && wo[0] == 0x40 {
			wo, _ = lz40Decode(wo)
		}
		on, of := narcNames(wo), narcFiles(wo)
		for k, m := range on {
			if m == name+".bin" {
				d := of[k]
				if len(d) > 0 && d[0] == 0x40 {
					return lz40Decode(d)
				}
				return d, nil
			}
		}
	}
	return nil, fmt.Errorf("world model %s not found", name)
}

// miniModel builds a world miniature from the harappa model with our own
// display list (moddata/<pre>_dl.bin) and a texture made from the ROM.
func miniModel(r *ROM, pre string) ([]byte, error) {
	donor, err := worldModelFile(r, "harappa")
	if err != nil {
		return nil, err
	}
	dl, err := modData.ReadFile("moddata/" + pre + "_dl.bin")
	if err != nil {
		return nil, errors.New("mini model data missing: " + pre)
	}
	// the texture is put together from the ROM's own town icons
	pix, pal, err := miniTexture(r)
	if err != nil {
		return nil, err
	}
	sub := narcFiles(donor)
	out := make([][]byte, len(sub))
	for i, s := range sub {
		d := s
		comp := len(s) > 0 && s[0] == 0x40
		if comp {
			d, _ = lz40Decode(s)
		}
		switch string(d[:4]) {
		case "BMD0":
			mp, err := modelPartsOf(d)
			if err != nil {
				return nil, err
			}
			b := mp.file[mp.bo:]
			sh, _ := parseShapes(b, mp.shpB, mp.evp)
			sh[0].DL = dl
			nb := mp.replace(append([]byte(nil), b[mp.sbc:mp.matB]...), append([]byte(nil), b[mp.matB:mp.shpB]...), buildShapes(sh[:1]))
			mp2, _ := modelPartsOf(nb)
			b2 := nb[mp2.bo:]
			for k, v := range []float64{-2.6, -0.7, -2.4, 5.2, 3.0, 4.8} {
				le.PutUint16(b2[mp2.M+0x2c+2*k:], uint16(int16(v*4096/2)))
			}
			le.PutUint32(b2[mp2.M+0x38:], 2*4096)
			le.PutUint32(b2[mp2.M+0x3c:], 4096/2)
			d = nb
		case "BTX0":
			tp := bytes.Index(d, []byte("TEX0"))
			tx, err := parseTEX0(d[tp:])
			if err != nil {
				return nil, err
			}
			off := int(le.Uint32(tx.Tex.Data[0])&0xFFFF) << 3
			copy(tx.texData[off:], pix)
			po := int(le.Uint16(tx.Pal.Data[0])) << 3
			copy(tx.palData[po:], pal)
			nd := append(append([]byte(nil), d[:tp]...), tx.build()...)
			le.PutUint32(nd[8:], uint32(len(nd)))
			d = nd
		}
		if comp {
			d = lz40Encode(d)
		}
		out[i] = d
	}
	return narcBuild(donor, out), nil
}

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// usesKalay: whether the project links the world map's Kalay places (80,
// 81). Projects made before Kalay left the new projects do; without them
// Kalay, its harbour and the bridge to it are left off the map.
// usesAfterEnd: the project has "open after the end" on.
func usesAfterEnd(projJSON []byte) bool {
	var p struct {
		NachEndeOffen bool `json:"nachEndeOffen"`
	}
	return json.Unmarshal(projJSON, &p) == nil && p.NachEndeOffen
}

func usesKalay(projJSON []byte) bool {
	if len(projJSON) == 0 {
		return true
	}
	var p struct {
		Welt struct {
			Orte map[string]*WeltOrt `json:"orte"`
		} `json:"welt"`
	}
	if json.Unmarshal(projJSON, &p) != nil {
		return true
	}
	for _, k := range []string{"80", "81"} {
		if o := p.Welt.Orte[k]; o != nil && o.Ziel != nil && (o.Ziel.Typ == "stadt" || o.Ziel.Typ == "gebiet") {
			return true
		}
	}
	return false
}

// baseWorld: Kalay (80, zone 120), Kalay harbour (81, 121), the cave at the
// west end of the pass (82, 122) and the bridge over the north river (83).
// Without Kalay its places keep their numbers as tiny decorations far below
// the map (saved games and later places count on the numbers).
func baseWorld(r *ROM, kalay bool) error {
	mk, err := miniModel(r, "mk")
	if err != nil {
		return err
	}
	mh, err := miniModel(r, "mh")
	if err != nil {
		return err
	}
	places := []*WorldPlace{
		{Name: "kalay", NewModel: mk, Inst: mustHex("500000000100000000a0f2ff662e000000e801000010000000100000001000000000000000000000000000000000000000000000000000000000000000000000"), ArrDX: 4, ArrDZ: -4.5},
		{Name: "kalay_hafen", NewModel: mh, Inst: mustHex("51000000010000000050f2ff660e0000994902000010000000100000001000000000000000400000000000000000000000000000000000000000000000000000"), ArrDX: 0, ArrDZ: 3.5},
		{Name: "cave", Inst: mustHex("52000000010000000000f3ff33d300000048fcff0010000000100000001000000000000000e00000000000000000000000000000000000000000000000000000"), Area: 459, Ent: 2, ArrDX: -4, ArrDZ: 4},
		{Name: "bridge", Inst: mustHex("530000000100000000c0f3ff66560000001001000010000000100000001000000040000000300000004000000000000000000000000000000000000000000000"), Decor: true, Share: true},
	}
	if !kalay {
		hidden := func() *WorldPlace {
			return &WorldPlace{Name: "bridge", Share: true, Decor: true, X: 0, Y: -200, Z: 0, ScaleX: 0.01}
		}
		places[0], places[1], places[3] = hidden(), hidden(), hidden()
	}
	if err := addWorldPlaces(r, places); err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------------
// Bridge to Kalay: collision on world tile wm03x_06z (see
// tools/wm_bridge_kalay.py for the reasoning).

func baseBridgeCol(r *ROM) error {
	wfid := r.ByName["mapdata/wldmap/worldmap.narc"]
	raw := r.File(wfid)
	names, files := narcNames(raw), narcFiles(raw)
	ti := -1
	for i, n := range names {
		if n == "wm03x_06z.bin" {
			ti = i
		}
	}
	if ti < 0 {
		return errors.New("tile wm03x_06z not found")
	}
	tile := files[ti]
	comp := len(tile) > 0 && tile[0] == 0x40
	if comp {
		tile, _ = lz40Decode(tile)
	}
	tn, tf := narcNames(tile), narcFiles(tile)
	col := tf[0]
	ccomp := len(col) > 0 && col[0] == 0x40
	if ccomp {
		col, _ = lz40Decode(col)
	}
	d := append([]byte(nil), col...)
	n := int(le.Uint32(d))
	const X0, X1, Z0, Z1 = -197.3, -194.9, 14.4, 19.8
	plane := func(z float64) float64 { z = math.Min(math.Max(z, 14.6), 19.6); return 6.5 - (z-14.6)*(2.3/5.0) }
	fx := func(b []byte) float64 { return float64(int32(le.Uint32(b))) / 4096 }
	for k := 0; k < n; k++ {
		o := 4 + 52*k
		typ := le.Uint16(d[o+48:])
		if typ != 6 && typ != 15 {
			continue
		}
		var P [3][3]float64
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				P[i][j] = fx(d[o+12*i+4*j:])
			}
		}
		minX, maxX := math.Min(P[0][0], math.Min(P[1][0], P[2][0])), math.Max(P[0][0], math.Max(P[1][0], P[2][0]))
		minZ, maxZ := math.Min(P[0][2], math.Min(P[1][2], P[2][2])), math.Max(P[0][2], math.Max(P[1][2], P[2][2]))
		if maxX < X0 || minX > X1 || maxZ < Z0 || minZ > Z1 {
			continue
		}
		var Q [3]Vec
		for i := 0; i < 3; i++ {
			x := math.Min(math.Max(P[i][0], X0), X1)
			z := math.Min(math.Max(P[i][2], Z0), Z1)
			Q[i] = Vec{x, plane(z), z}
		}
		u, v := Q[1].Sub(Q[0]), Q[2].Sub(Q[0])
		nv := u.Cross(v)
		L := nv.Len()
		if L < 1e-4 {
			continue
		}
		if nv.Y < 0 {
			Q[1], Q[2] = Q[2], Q[1]
			nv = Vec{-nv.X, -nv.Y, -nv.Z}
		}
		vals := []float64{Q[0].X, Q[0].Y, Q[0].Z, Q[1].X, Q[1].Y, Q[1].Z, Q[2].X, Q[2].Y, Q[2].Z, nv.X / L, nv.Y / L, nv.Z / L}
		for i, x := range vals {
			le.PutUint32(d[o+4*i:], uint32(int32(math.Round(x*4096))))
		}
		le.PutUint16(d[o+48:], 8)
		le.PutUint16(d[o+50:], 0)
	}
	e := 4 + 52*n + 24
	ne := int(le.Uint32(d[e:]))
	rec := func(k int) int { return e + 4 + 44*k }
	o := rec(28)
	f := 2.8 / 3.6
	for j := 0; j < 3; j++ {
		v := int32(le.Uint32(d[o+20+4*j:]))
		le.PutUint32(d[o+20+4*j:], uint32(int32(float64(v)*f)))
	}
	for _, k := range []int{29, 41} {
		for j := 0; j < 3; j++ {
			le.PutUint32(d[rec(k)+20+4*j:], 0)
		}
	}
	var recs [][]byte
	for k := 0; k < ne; k++ {
		recs = append(recs, append([]byte(nil), d[rec(k):rec(k)+44]...))
	}
	edge := func(t uint32, s, v, m [3]float64) []byte {
		b := make([]byte, 44)
		le.PutUint32(b, t)
		for i, x := range [9]float64{s[0], s[1], s[2], v[0], v[1], v[2], m[0], m[1], m[2]} {
			le.PutUint32(b[8+4*i:], uint32(int32(math.Round(x*4096))))
		}
		return b
	}
	W := func(t uint32) []byte {
		return edge(t, [3]float64{X0, 6.5, 14.3}, [3]float64{0, -2.4, 5.6}, [3]float64{1, 0, 0})
	}
	E := func(t uint32) []byte {
		return edge(t, [3]float64{X1, 6.5, 14.3}, [3]float64{0, -2.4, 5.6}, [3]float64{-1, 0, 0})
	}
	recs = append(recs, E(224), E(325), E(414), E(331), W(226), W(227), W(328), W(334), W(365))
	// stable sort by triangle
	for i := 1; i < len(recs); i++ {
		for j := i; j > 0 && le.Uint32(recs[j]) < le.Uint32(recs[j-1]); j-- {
			recs[j], recs[j-1] = recs[j-1], recs[j]
		}
	}
	nd := append([]byte(nil), d[:e]...)
	var cnt [4]byte
	le.PutUint32(cnt[:], uint32(len(recs)))
	nd = append(nd, cnt[:]...)
	for _, x := range recs {
		nd = append(nd, x...)
	}
	nd = append(nd, d[rec(ne):]...)
	if ccomp {
		nd = lz40Encode(nd)
	}
	tf[0] = nd
	tile = narcBuildNamed(tn, tf)
	if comp {
		tile = lz40Encode(tile)
	}
	files[ti] = tile
	r.SetFile(wfid, narcBuild(raw, files))
	return nil
}

// ---------------------------------------------------------------------
// Quarry (area 459, overlay 302, map sudo_test): the pass from Tüftlers
// Laden to Kalay's valley.

func baseQuarry(r, clean *ROM) error {
	a := &App{rom: r, buildUndo: map[string][]buildSnapshot{}}
	const F = "sudo_test"
	const passArea, passOvl = 459, 302
	if err := r.giveAnimFiles(F, "tink"); err != nil {
		return err
	}
	if err := a.clearMap(F); err != nil {
		return err
	}
	if err := a.setPosScale(F, 4); err != nil {
		return err
	}
	if _, err := a.buildTerrain(F, quarrySpec(r)); err != nil {
		return err
	}
	if err := a.pasteProps(F, quarryProps()); err != nil {
		return err
	}
	if err := a.setObjects(F, quarryObjects()); err != nil {
		return err
	}
	tmpl, err := lz40Decode(clean.File(clean.OvlFid[tmplOvl]))
	if err != nil {
		return err
	}
	ov := buildAreaOverlayEx(tmpl, []areaExit{
		{ID: 100, Area: 22, Ent: 11, Cells: [][3]float64{{27.5, 0, 4.5}, {27.5, 0, 5.5}, {27.5, 0, 6.5}}},
		{ID: 101, Area: 3, Ent: 122, Cells: [][3]float64{{-26.5, 0, 5.5}, {-26.5, 0, 6.5}, {-26.5, 0, 7.5}}},
	}, []areaEntrance{
		{1, 24, 0, 5.5, 0xc000},
		{2, -24, 0, 6.5, 0x4000},
		{3, 8.5, -4, 7.5, 0x8000}, // pit floor
		{4, 8.5, 0, 2.5, 0x0000},  // above the vine
	}, camBox{MinX: -22, MinY: -4, MinZ: -4, MaxX: 23, MaxY: 12, MaxZ: 8}, quarryEvents(), quarryCells()...)
	ov22, err := lz40Decode(clean.File(clean.OvlFid[22]))
	if err != nil {
		return err
	}
	ov = appendGrowCallback(ov, ov22, quarryVineFlag, "GROW_DOWN_4GRID")
	r.SetFile(r.OvlFid[passOvl], lz40Encode(ov))
	r.fixOvl(passOvl, uint32(len(ov)), 0, tmplOvl)
	return r.setAreaRow(passArea, passOvl, 0, 313, 11, 2)
}

// ---------------------------------------------------------------------
// Towns of a project.

// BuildAll makes the Silver Dusk ROM from a clean ROM and a project.
func BuildAll(cleanData, projJSON []byte, logf func(string, ...any)) ([]byte, error) {
	return BuildAllPack(cleanData, projJSON, logf, nil)
}

// BuildAllPack is BuildAll with placeholder textures: with `pack`, the
// textures built places take over become placeholders, their full pictures
// going into the pack for Silver Dawn (texpack.go).
func BuildAllPack(cleanData, projJSON []byte, logf func(string, ...any), pack *texPack) ([]byte, error) {
	out, _, err := BuildAllNotes(cleanData, projJSON, logf, pack)
	return out, err
}

// BuildAllNotes is BuildAllPack with the notes of the emulator check (only
// for a project built for emulators, emulator.go; there `pack` is not used).
func BuildAllNotes(cleanData, projJSON []byte, logf func(string, ...any), pack *texPack) ([]byte, []emuNote, error) {
	out, r, err := buildAll(cleanData, projJSON, logf, pack)
	if r == nil {
		return out, nil, err
	}
	return out, r.emuNotes, err
}

func buildAll(cleanData, projJSON []byte, logf func(string, ...any), pack *texPack) ([]byte, *ROM, error) {
	emulator := buildTargetOf(projJSON) == targetEmulator
	if emulator {
		pack = nil // no placeholders: emulators have no texture packs
	}
	if logf == nil {
		logf = func(string, ...any) {}
	}
	clean, err := LoadROMBytes(cleanData)
	if err != nil {
		return nil, nil, err
	}
	if err := useMapLayout(clean); err != nil {
		return nil, nil, err
	}
	logf("Fassung %s: Felder ab %#x, Gebietstabelle arm9+%#x", ML.Code, ML.FieldBase, ML.AreaTab)
	r, err := LoadROMBytes(cleanData) // Data is only read; changes go to r.patched
	if err != nil {
		return nil, nil, err
	}
	r.TexPack = pack
	r.emulator = emulator
	if emulator {
		logf("Ziel: Emulatoren und Handys (ohne Silver Dawns Erweiterungen)")
	}
	step := func(name string, f func() error) error {
		logf("%s …", name)
		if err := f(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	if err := step("Tüftlers Laden: Westausgang", func() error { return baseTinkWest(r) }); err != nil {
		return nil, nil, err
	}
	kalay := usesKalay(projJSON)
	// the world map's after-the-end rows (Belinsk, the Endless Wall) go in
	// with the world map's base tables, which are built before the project
	// is read in full, and again whenever the project adds world places
	r.belinskEpAfterEnd = afterEndEnabled && usesAfterEnd(projJSON)
	baseName := "Weltkarte: Kalay, Hafen, Pass, Brücke"
	if !kalay {
		baseName = "Weltkarte: Pass (ohne Kalay)"
	}
	if err := step(baseName, func() error { return baseWorld(r, kalay) }); err != nil {
		return nil, nil, err
	}
	if kalay {
		if err := step("Brücke: Kollision", func() error { return baseBridgeCol(r) }); err != nil {
			return nil, nil, err
		}
	}
	if err := step("Steinbruch", func() error { return baseQuarry(r, clean) }); err != nil {
		return nil, nil, err
	}
	var pr Projekt
	if len(projJSON) > 0 {
		if err := json.Unmarshal(projJSON, &pr); err != nil {
			return nil, nil, fmt.Errorf("Projektdatei: %w", err)
		}
		if err := pr.resolve(); err != nil {
			return nil, nil, err
		}
		r.belinskEpAfterEnd = afterEndEnabled && pr.NachEndeOffen
		r.textLang = pr.writtenLang()
		if pr.needWideGrid() {
			defer pr.sizeWMGrid()()
			setEncCell()
			defer setEncCell()
			logf("Weltkarte: Raster %d × %d Kacheln (%d Spalten im Westen, %d Reihen im Süden)", wmWidth, wmRows, wmWest, wmSouth)
			if err := step("Weltkarte: Raster nach Westen und Süden erweitern", r.widenWMArchive); err != nil {
				return nil, nil, err
			}
		}
		if len(pr.Welt.Kacheln) > 0 {
			if err := step("Weltkarte: neue Kacheln", func() error {
				for _, k := range pr.Welt.Kacheln {
					if !wmTileOK(k.X, k.Z) {
						logf("  Kachel %d,%d liegt außerhalb des Rasters: übersprungen", k.X, k.Z)
						continue
					}
					if err := r.buildWMTile(k); err != nil {
						return err
					}
					logf("  Kachel %d,%d gebaut", k.X, k.Z)
				}
				return nil
			}); err != nil {
				return nil, nil, err
			}
		}
		if err := step("Weltkarte: neue Orte", func() error { return pr.addNewPlaces(r, logf) }); err != nil {
			return nil, nil, err
		}
		if err := step("Weltkarte: Übergänge und Anlegestellen", func() error { return pr.addSeaLinks(r, logf) }); err != nil {
			return nil, nil, err
		}
		pr.harborExits(r) // before the towns are built: their way back onto the ship
		if err := step("Eigene Figuren", func() error { return r.buildDesigns(&pr, logf) }); err != nil {
			return nil, nil, err
		}
		r.missions = pr.Missionen
		r.ddOrte = pr.DDOrte
		slots := pr.slotOf()
		for i := range pr.Staedte {
			if slots[i] < 0 {
				logf("Stadt %q: noch kein Kartenplatz frei, übersprungen", pr.Staedte[i].Name)
				continue
			}
			c := &pr.Staedte[i]
			if err := step("Stadt "+c.Name, func() error { return buildTown(r, clean, c, townSlots[slots[i]]) }); err != nil {
				return nil, nil, err
			}
		}
		if afterEndEnabled && pr.NachEndeOffen {
			if err := step("Nach dem Ende: Wege wieder offen", func() error { return r.openAfterEnd(logf) }); err != nil {
				return nil, nil, err
			}
			if err := step("Nach dem Ende: die Endlose Mauer bei Tag", func() error { return r.wallAfterEnd(logf) }); err != nil {
				return nil, nil, err
			}
			if err := step("Nach dem Ende: was die Leute sagen", func() error {
				t, err := pr.afterEndTalksL()
				if err != nil {
					return err
				}
				return r.applyAfterEndTalks(t, logf)
			}); err != nil {
				return nil, nil, err
			}
		}
		if err := step("Häuser gebauter Orte: Türen", func() error { return r.applyDoorInteriors(logf) }); err != nil {
			return nil, nil, err
		}
		if err := step("Gebäude in Orten von Dark Dawn", func() error { return r.buildDDObjects(logf) }); err != nil {
			return nil, nil, err
		}
		if err := step("Missionen in Orten von Dark Dawn", func() error { return r.buildDDMissions(logf) }); err != nil {
			return nil, nil, err
		}
		if err := step("Truhen in Orten von Dark Dawn", func() error { return r.buildDDBarriers(logf) }); err != nil {
			return nil, nil, err
		}
		if len(pr.DDBewegungen) > 0 {
			if err := step("Bewegung der Leute in Orten von Dark Dawn", func() error { return r.applyDDMoves(pr.DDBewegungen, logf) }); err != nil {
				return nil, nil, err
			}
		}
		if len(pr.Welt.Bruecken) > 0 {
			if err := step("Weltkarte: Brücken", func() error { return addBridges(r, pr.Welt.Bruecken, logf) }); err != nil {
				return nil, nil, err
			}
		}
		if err := step("Weltkarte: Orte", func() error {
			l, err := pr.applyWelt(r)
			for _, s := range l {
				logf("  %s", s)
			}
			if err != nil {
				return err
			}
			return pr.applyHarbors(r, logf)
		}); err != nil {
			return nil, nil, err
		}
		if pr.needWideGrid() {
			if err := step("Weltkarte: größeres Raster im Spiel", r.widenWMCode); err != nil {
				return nil, nil, err
			}
			if err := step("Weltkarte: Kampfgebiete", func() error {
				if err := pr.widenEncMaps(r, logf); err != nil {
					return err
				}
				return r.widenEncCode()
			}); err != nil {
				return nil, nil, err
			}
		}
		if afterEndEnabled && pr.NachEndeOffen { // last: the world map overlay must not be rebuilt after it
			if err := step("Nach dem Ende: Grabfinsternis vorbei", func() error { return r.eclipseOverAfterEnd(logf) }); err != nil {
				return nil, nil, err
			}
		}
	}
	if emulator {
		logf("Für Emulatoren prüfen …")
		r.emulatorCheck(logf)
	}
	logf("ROM zusammensetzen …")
	if err := r.writeTownTexts(); err != nil {
		return nil, nil, err
	}
	// texts without a translation (from the project as written: the build
	// adds chests and switches to it)
	var prT Projekt
	if len(projJSON) > 0 && json.Unmarshal(projJSON, &prT) == nil {
		prT.logTranslations(r, logf)
	}
	// the speed-ups of the Projekt tab (skips.go); read here, as the project
	// type keeps the town plan's fields
	var sp struct {
		SchnellerText     bool `json:"schnellerText"`
		SchnellerVorspann bool `json:"schnellerVorspann"`
	}
	if len(projJSON) > 0 && json.Unmarshal(projJSON, &sp) == nil && (sp.SchnellerText || sp.SchnellerVorspann) {
		logf("Spielablauf …")
		r.applySpeedUps(sp.SchnellerText, sp.SchnellerVorspann, logf)
	}
	// more memory on a DSi or 3DS (dsimem.go): last, as it sums the card
	// code of the program as built
	var dm struct {
		MehrSpeicherDSi bool `json:"mehrSpeicherDSi"`
	}
	if len(projJSON) > 0 && json.Unmarshal(projJSON, &dm) == nil && dm.MehrSpeicherDSi {
		if err := step("Mehr Speicher auf DSi/3DS", func() error { return r.addDsiMemory(logf) }); err != nil {
			return nil, nil, err
		}
	}
	out := r.Build()
	if emulator {
		r.emulatorCheckROM(out)
	}
	var keep []byte
	if len(projJSON) > 0 && !pr.OhneProjektInRom {
		keep = withRevision(projJSON) // With the builder's revision (rebuild.go).
	}
	if err := sdMarkWrite(out, sha1Hex(cleanData), keep); err != nil {
		logf("Hinweis: Projekt nicht in der ROM gespeichert (%v)", err)
	}
	return out, r, nil
}

// buildTown builds one town of a project into a slot.
func buildTown(r, clean *ROM, pl *Plan, s townSlot) error {
	if err := r.chestFigures(pl); err != nil {
		return err
	}
	if err := r.switchObjects(pl); err != nil {
		return err
	}
	pl.splitRaetsel()
	a := &App{rom: r, buildUndo: map[string][]buildSnapshot{}}
	F := s.Folder
	// the clean sudo_test files as base (its model draws in any area)
	for _, ext := range []string{".nsbmd", ".nsbtx", ".nbb", ".col"} {
		src, ok1 := clean.ByName["mapdata/flmap/sudo_test/sudo_test"+ext]
		dst, ok2 := r.ByName["mapdata/flmap/"+F+"/"+F+ext]
		if ok1 && ok2 {
			r.SetFile(dst, clean.File(src))
		}
	}
	// the test map's own animations would look for parts that are gone
	for _, ext := range []string{".nsbca", ".nsbta", ".nsbma", ".nsbva"} {
		if fid, ok := r.ByName["mapdata/flmap/"+F+"/"+F+ext]; ok {
			if d, err := r.emptyAnimFile("tink", ext); err == nil {
				r.SetFile(fid, d)
			}
		}
	}
	if err := r.giveAnimFiles(F, "tink"); err != nil {
		return err
	}
	if err := a.clearMap(F); err != nil {
		return err
	}
	if err := a.setPosScale(F, 8); err != nil {
		return err
	}
	doors := planDoors(pl)
	pl.doorCells = doorFree(doors)
	spec, pt := planSpec(r, pl)
	if err := applyArt(r, pl, &spec); err != nil {
		return err
	}
	if err := addHouses(r, pl, &spec, pt.hcell); err != nil {
		return err
	}
	if _, err := a.buildTerrain(F, spec); err != nil {
		return err
	}
	if err := a.pasteProps(F, pt.planProps()); err != nil {
		return err
	}
	if err := a.fitModelBox(F); err != nil {
		return err
	}
	if _, _, err := a.pruneTextures(F); err != nil {
		return err
	}
	pl.snapVines(pt)
	if err := a.placePuzzles(F, pl, pt.hcell); err != nil {
		return err
	}
	if err := a.placeFountains(F, pl.Objekte, pt.hcell); err != nil {
		return err
	}
	tmpl, err := lz40Decode(clean.File(clean.OvlFid[tmplOvl]))
	if err != nil {
		return err
	}
	exits, ents := pt.exitsEntrances()
	cam := camBox{MinX: float64(pl.X0) + 9, MinY: -7, MinZ: float64(pl.Z0) + 9, MaxX: float64(pl.X0+pl.W) - 9, MaxY: 12, MaxZ: float64(pl.Z0+pl.H) - 5}
	// the camera looks from the south: with more room there Matthew stays
	// on screen (and can talk to people) down to the southern edge
	people, scripts, talk, cbs, mp, msgNr, err := r.townPeople(pt, s.Area)
	if err != nil {
		return err
	}
	ents = append(ents, mp.ents...)
	if pl.Kampf > 0 { // where random battles come back to (set to Matthew's place before each)
		ents = append(ents, areaEntrance{Nr: encReturnEnt, X: float64(pl.X0 + pl.W/2), Y: 0, Z: float64(pl.Z0 + pl.H/2)})
	}
	mus := seqVillage // the template plays a cave piece; towns default to the village one
	if pl.Musik != nil {
		mus = *pl.Musik
	}
	for k := range doors {
		d := &doors[k]
		if len(r.townDoors) >= 255 {
			break
		}
		d.ID = len(r.townDoors) + 1
		d.Town, d.TownEnt, d.Music = s.Area, townDoorEnt+k, mus
		for i := range d.Cells {
			d.Cells[i][1] = pt.hcell(d.Cells[i][0], d.Cells[i][2])
		}
		ents = append(ents, areaEntrance{d.TownEnt, d.EX, pt.hcell(d.EX, d.EZ), d.EZ, d.Dir})
		if d.Own { // into a room of the project: straight to its entrance
			exits = append(exits, areaExit{ID: townDoorExit + k, Area: d.In, Ent: d.InEnt, Cells: d.Cells})
			continue
		}
		exits = append(exits, areaExit{ID: townDoorExit + k, Area: d.In, Ent: doorEntBase + d.ID, Cells: d.Cells})
		r.townDoors = append(r.townDoors, *d)
	}
	pev, pcbs := pl.puzzleEvents(len(cbs))
	talk, cbs = append(talk, pev...), append(cbs, pcbs...)
	ov := buildAreaOverlayEx(tmpl, exits, ents, cam, talk, append(pl.moveCells(pt), pl.growCells(pt)...)...)
	if err := setTownMusic(ov, mus); err != nil {
		return err
	}
	if len(people) > 0 {
		ov = appendActors(ov, people, scripts)
	}
	if ov, err = appendShops(ov, mp.shops); err != nil {
		return err
	}
	if len(cbs) > 0 || len(mp.start) > 0 {
		e, err := r.engine()
		if err != nil {
			return err
		}
		if ov, err = appendCode(ov, e, cbs, mp.start); err != nil {
			return err
		}
	}
	if vf := pl.vineFlags(); len(vf) > 0 { // Tink's grow routine, one per vine
		ov22, err := lz40Decode(clean.File(clean.OvlFid[22]))
		if err != nil {
			return err
		}
		for _, f := range vf {
			ov = appendGrowCallback(ov, ov22, f, "")
		}
	}
	{
		e, err := r.engine()
		if err != nil {
			return err
		}
		if ov, err = appendBarriers(ov, e, pl, pt.hcell); err != nil {
			return err
		}
	}
	if pl.Kampf > 0 {
		e, err := r.engine()
		if err != nil {
			return err
		}
		if ov, err = appendEncounterZone(r, ov, e, pl.Kampf, s.Area); err != nil {
			return err
		}
	}
	if len(doors) > 0 {
		e, err := r.engine()
		if err != nil {
			return err
		}
		db, _, err := r.stateAddrs(e)
		if err != nil {
			return err
		}
		if ov, err = townDoorClear(ov, e, db); err != nil {
			return err
		}
	}
	ovl := s.Ovl
	if ovl < 0 { // the area's own overlay is shared: a new one
		ovl = r.addOverlay(lz40Encode(ov), tmplOvl)
	} else {
		r.SetFile(r.OvlFid[ovl], lz40Encode(ov))
	}
	r.fixOvl(ovl, uint32(len(ov)), 0, tmplOvl)
	chars := []int{}
	for o := 0; o+24 <= len(people); o += 24 {
		chars = append(chars, int(le.Uint32(people[o:])&0xffff))
	}
	r.addBuiltPlace(builtPlace{Name: pl.Name, Area: s.Area, Folder: F, Ovl: ovl, Chars: chars})
	return r.setAreaRow(s.Area, ovl, msgNr, s.Map, 11, 3)
}
