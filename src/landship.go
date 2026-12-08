package main

// The ship at landing places (sealinks.go). On the sea the ship is the
// party's own figure; once the party goes ashore at a landing place nothing
// draws it, since Dark Dawn docks only in towns. Each landing place gets a
// world place with the ship's model (flmodel/f_ship00, still) where the ship
// docks, and the world map's frame function keeps it under the sea unless
// the party is on foot and the saved ship lies at that landing place.
//
// Runtime: a static pointer (EU 0x2081c70, US 0x2081bb0) leads to the world
// places' manager (+0x18). Manager +0xd4 = number of place objects, +0xd8 =
// their array (block header of 8 bytes, then 0x64 bytes each; +0 = the
// manager, +0x40 = the place's entry: worldInst record copy, +0 index,
// +0x48 = the drawn object, position fx32 x, y, z at +0x5c). Save: ship
// mode party+0x54 (4 on the ship), ship x party+0x3e, z party+0x46.

import (
	"errors"
)

const (
	landShipName = "sd_schiff"
	landShipTol  = 12.0 // how far the saved ship may lie from the landing's dock
	landShipLow  = -30.0
	landShipSize = 0.1 // the figure model in world map units (looked at in the game)
	condGT       = 0xC
	condLE       = 0xD
)

type landShip struct {
	pl   *WorldPlace
	x, z float64
}

// landShipModel: a world object archive with the ship's model and textures.
// landShipAnims: the place's animation bytes (nsbca and the others, index
// in the archive; 0xff none), as the game's places have them after their
// model id (Apolo: 01 ff ff ff ff for its .nsbca, file 1).
var landShipAnims = []byte{1, 0xff, 0xff, 0xff, 0xff}

func landShipModel(r *ROM) ([]byte, error) {
	fid, ok := r.ByName["flmodel/f_ship00.narc"]
	if !ok {
		return nil, errors.New("Schiffsmodell fehlt")
	}
	d := r.File(fid)
	if len(d) > 0 && d[0] == 0x40 {
		var err error
		if d, err = lz40Decode(d); err != nil {
			return nil, err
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
	mdl, tex := get("mdl.nsbmdbin"), get("mdl.nsbtxbin")
	if mdl == nil || tex == nil {
		return nil, errors.New("Schiffsmodell unvollständig")
	}
	// a world object: model, its standing animation (figure models take
	// their shape only with an animation; the place's anim byte points to
	// it), a behaviour file with nothing but the name (no collision), the
	// textures
	ca := get("STAND.nsbca")
	if ca == nil {
		return nil, errors.New("Schiffsanimation fehlt")
	}
	nm := []byte("MDLR\x00")
	nm = le.AppendUint32(nm, uint32(len(landShipName)))
	nm = append(append(nm, landShipName...), 0)
	nm = append(nm, "REND\x00"...)
	return narcBuildNamed([]string{landShipName + ".nsbmd", landShipName + ".nsbca", landShipName + ".mdlr", landShipName + ".nsbtx"}, [][]byte{mdl, ca, nm, tex}), nil
}

// landShipHook adds the routine to the world map overlay and hooks it into
// its frame function (slot 3 of its function table).
func landShipHook(ov []byte, ships []landShip) ([]byte, error) {
	if len(ships) == 0 {
		return ov, nil
	}
	vt := findFuncTable(ov)
	if vt < 0 {
		return nil, errors.New("Weltkarte: Funktionstabelle nicht gefunden")
	}
	fa, err := (*ROM)(nil).followAddrs()
	if err != nil {
		return nil, err
	}
	root := uint32(0x2081c70)
	if ML.Code == "BO5E" {
		root = 0x2081bb0
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	fn := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: fn}
	a.w(0xE92D43F0) // push {r4-r9, lr}
	a.ldr(0, root)
	a.w(0xE5904000) // ldr r4, [r0]
	a.w(0xE3540000) // cmp r4, #0
	var outs []int
	outs = append(outs, a.branch(condEQ))
	a.w(0xE2844018) // add r4, r4, #0x18 (the manager)
	a.w(0xE59450D4) // ldr r5, [r4, #0xd4]
	a.w(0xE59460D8) // ldr r6, [r4, #0xd8]
	a.w(0xE3560000) // cmp r6, #0
	outs = append(outs, a.branch(condEQ))
	a.w(0xE2866008) // add r6, r6, #8
	a.ldr(0, fa.Party+0x54)
	a.w(0xE1D070B0) // ldrh r7, [r0]
	a.ldr(0, fa.Party+0x3e)
	a.w(0xE5D08000) // ldrb r8, [r0] (the fields are not word aligned: bytes)
	a.w(0xE5D01001) // ldrb r1, [r0, #1]
	a.w(0xE1888401) // orr r8, r8, r1, lsl #8
	a.w(0xE5D01002) // ldrb r1, [r0, #2]
	a.w(0xE1888801) // orr r8, r8, r1, lsl #16
	a.w(0xE5D01003) // ldrb r1, [r0, #3]
	a.w(0xE1888C01) // orr r8, r8, r1, lsl #24
	a.w(0xE5D09008) // ldrb r9, [r0, #8]
	a.w(0xE5D01009) // ldrb r1, [r0, #9]
	a.w(0xE1899401) // orr r9, r9, r1, lsl #8
	a.w(0xE5D0100A) // ldrb r1, [r0, #10]
	a.w(0xE1899801) // orr r9, r9, r1, lsl #16
	a.w(0xE5D0100B) // ldrb r1, [r0, #11]
	a.w(0xE1899C01) // orr r9, r9, r1, lsl #24
	loop := len(a.code)
	a.w(0xE3550000) // cmp r5, #0
	outs = append(outs, a.branch(condLE))
	a.w(0xE5960000) // ldr r0, [r6]
	a.w(0xE1500004) // cmp r0, r4
	var nexts []int
	nexts = append(nexts, a.branch(condNE))
	a.w(0xE5961040) // ldr r1, [r6, #0x40]
	a.w(0xE3510000) // cmp r1, #0
	nexts = append(nexts, a.branch(condEQ))
	a.w(0xE5912000) // ldr r2, [r1]
	tol := uint32(int32(landShipTol * 4096))
	for _, s := range ships {
		a.ldr(3, uint32(s.pl.idx))
		a.w(0xE1520003) // cmp r2, r3
		other := a.branch(condNE)
		a.w(0xE5910048) // ldr r0, [r1, #0x48]
		a.w(0xE3500000) // cmp r0, #0
		nexts = append(nexts, a.branch(condEQ))
		var lows []int
		a.w(0xE3570000) // cmp r7, #0 (on foot)
		lows = append(lows, a.branch(condNE))
		for _, c := range []struct {
			reg uint32
			v   float64
		}{{8, s.x}, {9, s.z}} {
			a.ldr(12, uint32(int32(c.v*4096)))
			a.w(0xE040C00C | c.reg<<16) // sub r12, rN, r12
			a.ldr(3, tol)
			a.w(0xE15C0003) // cmp r12, r3
			lows = append(lows, a.branch(condGE))
			a.w(0xE17C0003) // cmn r12, r3
			lows = append(lows, a.branch(condLE))
		}
		a.ldr(3, 0)
		set := a.branch(condAL)
		for _, l := range lows {
			a.here(l)
		}
		low := int32(landShipLow * 4096)
		a.ldr(3, uint32(low))
		a.here(set)
		a.ldr(12, uint32(int32(s.x*4096)))
		a.w(0xE580C05C) // str r12, [r0, #0x5c]
		a.w(0xE5803060) // str r3, [r0, #0x60]
		a.ldr(12, uint32(int32(s.z*4096)))
		a.w(0xE580C064) // str r12, [r0, #0x64]
		nexts = append(nexts, a.branch(condAL))
		a.here(other)
	}
	for _, n := range nexts {
		a.here(n)
	}
	a.w(0xE2866064) // add r6, r6, #0x64
	a.w(0xE2455001) // sub r5, r5, #1
	a.branchBack(condAL, loop)
	for _, o := range outs {
		a.here(o)
	}
	a.w(0xE8BD83F0) // pop {r4-r9, pc}
	b, err := a.bytes()
	if err != nil {
		return nil, err
	}
	ov = append(ov, b...)
	// the frame function also runs it
	orig := le.Uint32(ov[vt+4*3:])
	at := ML.FieldBase + uint32(len(ov))
	h := &armAsm{base: at}
	h.w(0xE92D401F) // push {r0-r4, lr}
	h.bl(orig)
	h.w(0xE1A04000) // mov r4, r0
	h.bl(fn)
	h.w(0xE1A00004) // mov r0, r4
	h.w(0xE28DD010) // add sp, sp, #16
	h.w(0xE8BD8010) // pop {r4, pc}
	hb, err := h.bytes()
	if err != nil {
		return nil, err
	}
	ov = append(ov, hb...)
	le.PutUint32(ov[vt+4*3:], at)
	return ov, nil
}
