package main

// Psynergy Vortexes (Psynergie-Vortex) in built areas and in Dark Dawn's own
// places.
//
// How the game makes them: a vortex is an object type of a map (the .inst
// file), not a person. Four maps have one, each with its own copy of the
// same model:
//
//	kym_cave_3    kym_eh       scale 1     the cave where Tyrell lies (area 19)
//	gnp_cave_b1f5 gnp_cave_eh  scale 1.85  (area 65)
//	wdmn_vlg      wdmn_eh      scale 1     the lumberjacks' camp (area 38)
//	goma_ep       goma_eh      scale 8     the epilogue (area 423)
//
// Its model swirls by three animations of the map (.nsbca joints, .nsbta
// the texture sliding, .nsbma the material); its global mdlr
// (mapdata/mdlr/release/kym_eh.mdlr) plays WAIT_S_1 and gives it a sphere
// collision (pSphere1.col), so the party walks around it. The game has no
// rule of its own for vortexes on the field: Psynergy works next to them
// (kym_cave_3 answers Blaze on its vortex, object 43, with a callback that
// does nothing), and the drain the people speak of is told in scenes.
//
// Where a vortex appears or goes in a scene (area 65, ovl 53), the area's own
// code (a script command 0x45 calls its function 20) makes the corona of
// flmodel/energy_hall_corona.narc at the vortex (ovl0 0x21617d0 EU loads it,
// animation CORONA_A, scale 8), plays sound 0x40078044 and waits until the
// corona's animation reaches frame 61; the screen flashes with it (script
// command 0x29).
//
// Here a vortex is the kym_eh object type, copied into the place's map with
// its animations (objimport.go) and listed in its .inst file like the puzzle
// objects (raetsel.go). The area's per-frame routine is wrapped once more
// (like the barriers, schalter.go): for every vortex it works out whether it
// should show (always, or while a story flag is set or clear) and grows or
// shrinks it to that (the position setter and the scale setter of the
// object's transform, ovl0 0x2111820 EU: +0xd4, +0xd8, +0xdc), deep under
// the ground while it is gone. When it starts to come or to go, it makes the
// game's corona at it and plays the vortex sound, as area 65 does. A vortex
// that drains takes one PP a frame from every member of the party while
// Matthew is within its reach (game state: party order at +0x2bee,
// character k at +0x28+k*0x15c, PP at +0x54), so Psynergy runs dry beside
// it, as Tyrell's did.
//
// A scene step „wirbel“ sets or clears the vortex's flag and waits while it
// grows or shrinks (szene.go).

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
)

const (
	vortexModel  = "kym_eh"     // the object type copied (scale 1 is the cave's)
	vortexSource = "kym_cave_3" // the map it comes from
	vortexKatID  = "r:wirbel"   // the builder's catalogue entry
	vortexSound  = 0x40078044   // the sound area 65 plays with the corona
	// vortexCoronaEnd: the corona's last frame (area 65 waits for it)
	vortexCoronaEnd = 61
	// vortexGrowFrames: frames a vortex takes to come or to go
	vortexGrowFrames = 45
	// vortexCoronaScale: the corona's scale for a vortex of scale 1 (area
	// 65 uses 8 for its vortex of 1.85 in a wide cave; in a room that fills
	// the screen, so here it is smaller)
	vortexCoronaScale = 2.5
	vortexDefReach    = 3.0 // how far a draining vortex reaches (map units)
	vortexMaxSize     = 8.0 // the epilogue's vortex
)

func init() { raetselSources[vortexModel] = vortexSource }

// PlanWirbel: what a vortex of the catalogue (PlanObj.Wirbel) does.
type PlanWirbel struct {
	// ID names the vortex in scene steps
	ID string `json:"id,omitempty"`
	// Groesse: its scale (1 as in the cave, up to 8)
	Groesse float64 `json:"groesse,omitempty"`
	// Merker: shown only while this story flag is set (0: always), with
	// Aus only while it is clear
	Merker int  `json:"merker,omitempty"`
	Aus    bool `json:"aus,omitempty"`
	// Sog: drains the party's PP within Reichweite (map units, default 3)
	Sog        bool    `json:"sog,omitempty"`
	Reichweite float64 `json:"reichweite,omitempty"`
	// Hoehe: how far above the floor it floats (map units)
	Hoehe float64 `json:"hoehe,omitempty"`
}

func (w *PlanWirbel) size() float64 {
	if w == nil || w.Groesse <= 0 {
		return 1
	}
	return math.Min(w.Groesse, vortexMaxSize)
}

func (w *PlanWirbel) reach() float64 {
	if w == nil || w.Reichweite <= 0 {
		return vortexDefReach * w.size()
	}
	return math.Min(w.Reichweite, 40)
}

// vortexRaetsel: the puzzle object a catalogue vortex becomes.
// A flag out of the game's range counts as none.
func vortexRaetsel(o PlanObj) PlanRaetsel {
	var c PlanWirbel
	if o.Wirbel != nil {
		c = *o.Wirbel
	}
	if c.Merker < 0 || c.Merker >= 0x2000 {
		c.Merker = 0
	}
	c.Hoehe = math.Max(0, math.Min(c.Hoehe, 10))
	return PlanRaetsel{Typ: vortexModel, X: o.X, Z: o.Z, Rot: o.Rot, scale: c.size(), lift: c.Hoehe, vortex: &c}
}

// vortexAnimFiles: a Dark Dawn map that is to have a vortex gets the
// animation files it lacks (empty, as built towns get them), so the
// vortex's swirling comes with it.
func (r *ROM) vortexAnimFiles(folder string, pl *Plan) error {
	for _, v := range pl.Raetsel {
		if v.vortex != nil {
			return r.giveAnimFiles(folder, "tink")
		}
	}
	return nil
}

// vortexFns: the game's routines the vortex code calls.
type vortexFns struct {
	Alloc       uint32 // operator new (size) -> memory
	CoronaInit  uint32 // the corona object's constructor
	CoronaVT    uint32 // the plain corona's function table (ovl0's own use)
	CoronaLoad  uint32 // loads energy_hall_corona into it
	TaskAdd     uint32 // (object, list): drawn and moved every frame
	TaskList    uint32
	AnimSet     uint32 // (corona, name, loop)
	CoronaScale uint32 // (corona, fx)
	CoronaPos   uint32 // (corona, &vec)
	CoronaFrame uint32 // (corona) -> frame of its animation (fx)
	Sound       uint32 // (id, volume, 0, 0, [sp] 0)
	ScaleSet    uint32 // (transform, fx): x, y and z alike
}

// vortexAddrs: the routines for the ROM being built (EU from the game's
// code; US found by the same instructions, 0xcc lower in this part of
// ovl0, 0x3c or 0xc0 in arm9).
func vortexAddrs() vortexFns {
	if ML.Code == "BO5E" {
		return vortexFns{Alloc: 0x200210c, CoronaInit: 0x21611c4, CoronaVT: 0x21deba0, CoronaLoad: 0x2161704,
			TaskAdd: 0x20093e8, TaskList: 0x207922c, AnimSet: 0x216141c, CoronaScale: 0x216140c,
			CoronaPos: 0x21613d0, CoronaFrame: 0x2161530, Sound: 0x202e550, ScaleSet: 0x2111760}
	}
	return vortexFns{Alloc: 0x2002148, CoronaInit: 0x2161290, CoronaVT: 0x21ded40, CoronaLoad: 0x21617d0,
		TaskAdd: 0x2009424, TaskList: 0x20792ec, AnimSet: 0x21614e8, CoronaScale: 0x21614d8,
		CoronaPos: 0x216149c, CoronaFrame: 0x21615fc, Sound: 0x202e610, ScaleSet: 0x2111820}
}

// fxw32: a map length as fx32.
func fxw32(v float64) uint32 { return uint32(int32(math.Round(v * 4096))) }

// appendVortexes wraps the frame routine pointer at file offset slot with
// the code for the plan's vortexes (see above). guard: only while that area
// is the current one (Dark Dawn's overlays serve several areas).
func appendVortexes(ov []byte, slot int, guard *barrierGuard, e engineFns, pl *Plan, ground func(x, z float64) float64) ([]byte, error) {
	var vs []PlanRaetsel
	for _, r := range pl.Raetsel {
		if r.vortex != nil {
			vs = append(vs, r)
		}
	}
	if len(vs) == 0 {
		return ov, nil
	}
	f := vortexAddrs()
	lookup, setPos := barrierAddrs()
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	nameAt := ML.FieldBase + uint32(len(ov))
	ov = append(ov, []byte("CORONA_A\x00\x00\x00\x00")...)
	// per vortex: its scale now (-1 until the first frame: it starts as it
	// should be, without growing) and its corona (0: none); the overlay is
	// loaded afresh with each entry, so these start so again
	stateAt := ML.FieldBase + uint32(len(ov))
	for range vs {
		ov = append(ov, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0)
	}
	orig := le.Uint32(ov[slot:])
	if orig < 0x2000000 || orig >= 0x2400000 {
		return nil, errors.New("Psynergie-Vortex: Bildroutine des Gebiets nicht gefunden")
	}
	at := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D41F0) // push {r4-r8, lr}
	a.bl(orig)
	a.w(0xE1A04000) // mov r4, r0
	var other int
	if guard != nil {
		a.ldr(1, guard.Cur)
		a.w(0xE1D100B0) // ldrh r0, [r1]
		a.ldr(1, uint32(guard.Area))
		a.w(0xE1500001) // cmp r0, r1
		other = a.branch(condNE)
	}
	for k, v := range vs {
		w := v.vortex
		full := fxw32(v.scale)
		step := max(full/vortexGrowFrames, 1)
		y := ground(v.X, v.Z) + v.lift
		a.w(0xE3A08000) // mov r8, #0 (no corona to make)
		// r5: the scale it should have
		if w.Merker > 0 {
			a.ldr(0, uint32(w.Merker))
			a.bl(e.FlagGet)
			a.w(0xE3500000) // cmp r0, #0
			a.w(0x13A00001) // movne r0, #1
			if w.Aus {
				a.w(0xE2200001) // eor r0, r0, #1
			}
		} else {
			a.w(0xE3A00001) // mov r0, #1
		}
		a.w(0xE3A05000) // mov r5, #0
		a.w(0xE3500000) // cmp r0, #0
		hidden := a.branch(condEQ)
		a.ldr(5, full)
		a.here(hidden)
		// r6: its state; r1: its scale now, one step nearer
		a.ldr(6, stateAt+8*uint32(k))
		a.w(0xE5961000) // ldr r1, [r6]
		a.w(0xE3710001) // cmn r1, #1
		seen := a.branch(condNE)
		a.w(0xE1A01005) // mov r1, r5 (the first frame: as it should be)
		first := a.branch(condAL)
		a.here(seen)
		a.w(0xE1510005) // cmp r1, r5
		same := a.branch(condEQ)
		// starting to come (from 0) or to go (from full): the corona
		a.w(0xE3510000) // cmp r1, #0
		a.w(0x03A08001) // moveq r8, #1
		a.ldr(2, full)
		a.w(0xE1510002) // cmp r1, r2
		a.w(0x03A08001) // moveq r8, #1
		a.ldr(3, uint32(step))
		a.w(0xE1510005) // cmp r1, r5
		up := a.branch(condLT)
		a.w(0xE0411003) // sub r1, r1, r3
		a.w(0xE1510005) // cmp r1, r5
		a.w(0xB1A01005) // movlt r1, r5
		down := a.branch(condAL)
		a.here(up)
		a.w(0xE0811003) // add r1, r1, r3
		a.w(0xE1510005) // cmp r1, r5
		a.w(0xC1A01005) // movgt r1, r5
		a.here(down)
		a.here(first)
		a.here(same)
		a.w(0xE5861000) // str r1, [r6]
		// the object: scale, and its place (under the ground at scale 0)
		if n := 40 + uint32(v.idx); n < 256 {
			a.w(0xE3A00000 + n) // mov r0, #n
		} else {
			a.ldr(0, n)
		}
		a.bl(lookup)
		a.w(0xE3500000) // cmp r0, #0
		noObj := a.branch(condEQ)
		a.w(0xE1A07000) // mov r7, r0
		a.w(0xE287005C) // add r0, r7, #0x5c
		a.w(0xE5961000) // ldr r1, [r6]
		a.bl(f.ScaleSet)
		a.w(0xE287005C) // add r0, r7, #0x5c
		a.ldr(1, fxw32(v.X))
		a.ldr(2, fxw32(y))
		a.w(0xE5963000) // ldr r3, [r6]
		a.w(0xE3530000) // cmp r3, #0
		shown := a.branch(condNE)
		a.ldr(2, fxw32(y-40))
		a.here(shown)
		a.ldr(3, fxw32(v.Z))
		a.bl(setPos)
		// the corona: a new one (an old one goes first), with the sound
		a.w(0xE3580000) // cmp r8, #0
		noCorona := a.branch(condEQ)
		a.w(0xE5960004) // ldr r0, [r6, #4]
		a.w(0xE3500000) // cmp r0, #0
		noOld := a.branch(condEQ)
		a.w(0xE5901000) // ldr r1, [r0]
		a.w(0xE5911004) // ldr r1, [r1, #4] (its deleting destructor)
		a.w(0xE12FFF31) // blx r1
		a.w(0xE3A00000) // mov r0, #0
		a.w(0xE5860004) // str r0, [r6, #4]
		a.here(noOld)
		a.ldr(0, 0x15c)
		a.bl(f.Alloc)
		a.w(0xE3500000) // cmp r0, #0
		noMem := a.branch(condEQ)
		a.w(0xE1A08000) // mov r8, r0
		a.bl(f.CoronaInit)
		a.ldr(0, f.CoronaVT)
		a.w(0xE5880000) // str r0, [r8]
		a.w(0xE1A00008) // mov r0, r8
		a.bl(f.CoronaLoad)
		a.w(0xE1A00008) // mov r0, r8
		a.ldr(1, f.TaskList)
		a.bl(f.TaskAdd)
		a.w(0xE1A00008) // mov r0, r8
		a.ldr(1, nameAt)
		a.w(0xE3A02001) // mov r2, #1
		a.bl(f.AnimSet)
		a.w(0xE1A00008) // mov r0, r8
		a.ldr(1, fxw32(vortexCoronaScale*v.scale))
		a.bl(f.CoronaScale)
		a.w(0xE1A00008) // mov r0, r8
		a.w(0xE287105C) // add r1, r7, #0x5c
		a.bl(f.CoronaPos)
		a.w(0xE5868004) // str r8, [r6, #4]
		a.w(0xE24DD008) // sub sp, sp, #8
		a.w(0xE3A02000) // mov r2, #0
		a.w(0xE58D2000) // str r2, [sp]
		a.ldr(0, vortexSound)
		a.w(0xE3A01080) // mov r1, #0x80
		a.w(0xE3A03000) // mov r3, #0
		a.bl(f.Sound)
		a.w(0xE28DD008) // add sp, sp, #8
		a.here(noMem)
		a.here(noCorona)
		// a corona whose animation has ended goes
		a.w(0xE5960004) // ldr r0, [r6, #4]
		a.w(0xE3500000) // cmp r0, #0
		noLive := a.branch(condEQ)
		a.bl(f.CoronaFrame)
		a.w(0xE1A00640)                   // mov r0, r0, asr #12
		a.w(0xE3500000 | vortexCoronaEnd) // cmp r0, #61
		running := a.branch(condLT)
		a.w(0xE5960004) // ldr r0, [r6, #4]
		a.w(0xE5901000) // ldr r1, [r0]
		a.w(0xE5911004) // ldr r1, [r1, #4]
		a.w(0xE12FFF31) // blx r1
		a.w(0xE3A00000) // mov r0, #0
		a.w(0xE5860004) // str r0, [r6, #4]
		a.here(running)
		a.here(noLive)
		// the drain: while it is fully there and Matthew within reach
		if w.Sog {
			r16 := w.reach() * 16
			a.w(0xE5961000) // ldr r1, [r6]
			a.ldr(2, full)
			a.w(0xE1510002) // cmp r1, r2
			off := a.branch(condNE)
			a.bl(e.Player)
			a.w(0xE3500000) // cmp r0, #0
			noPlayer := a.branch(condEQ)
			a.w(0xE590105C) // ldr r1, [r0, #0x5c] (x)
			a.ldr(2, fxw32(v.X))
			a.w(0xE0411002) // sub r1, r1, r2
			a.w(0xE1A01441) // mov r1, r1, asr #8 (sixteenths)
			a.w(0xE5902064) // ldr r2, [r0, #0x64] (z)
			a.ldr(3, fxw32(v.Z))
			a.w(0xE0422003) // sub r2, r2, r3
			a.w(0xE1A02442) // mov r2, r2, asr #8
			a.w(0xE0030191) // mul r3, r1, r1
			a.w(0xE0233292) // mla r3, r2, r2, r3
			a.ldr(1, uint32(r16*r16))
			a.w(0xE1530001) // cmp r3, r1
			far := a.branch(condGE)
			a.bl(e.Save)
			a.ldr(1, 0x2bee) // the party's order
			a.w(0xE0801001)  // add r1, r0, r1
			a.w(0xE3A02000)  // mov r2, #0
			loop := len(a.code)
			a.w(0xE19130D2) // ldrsb r3, [r1, r2]
			a.w(0xE3530000) // cmp r3, #0
			end1 := a.branch(condLT)
			a.w(0xE3530008) // cmp r3, #8
			end2 := a.branch(condGE)
			a.ldr(12, 0x15c)
			a.w(0xE00C0C93) // mul r12, r3, r12
			a.w(0xE08CC000) // add r12, r12, r0
			a.w(0xE28CC07C) // add r12, r12, #0x7c (0x28 + PP at 0x54)
			a.w(0xE1DC30F0) // ldrsh r3, [r12]
			a.w(0xE3530000) // cmp r3, #0
			a.w(0xC2433001) // subgt r3, r3, #1
			a.w(0xC1CC30B0) // strhgt r3, [r12]
			a.w(0xE2822001) // add r2, r2, #1
			a.w(0xE3520008) // cmp r2, #8
			a.branchBack(condLT, loop)
			a.here(end1)
			a.here(end2)
			a.here(far)
			a.here(noPlayer)
			a.here(off)
		}
		a.here(noObj)
	}
	if guard != nil {
		a.here(other)
	}
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE8BD81F0) // pop {r4-r8, pc}
	c, err := a.bytes()
	if err != nil {
		return nil, err
	}
	ov = append(ov, c...)
	le.PutUint32(ov[slot:], at)
	return ov, nil
}

// vortexStepCmds: the script commands of a scene step „wirbel“: the
// vortex's flag set (Loeschen: cleared), then a wait while it grows or
// shrinks and its corona plays (Dauer, 60 by default; none with Zugleich).
func vortexStepCmds(s SzeneSchritt) ([][]uint32, error) {
	if s.Merker <= 0 || s.Merker >= 0x2000 {
		return nil, errors.New("scene: a vortex without a story flag")
	}
	op := uint32(0x5f)
	if s.Loeschen {
		op = 0x60
	}
	out := [][]uint32{{op, 0, uint32(s.Merker)}}
	if !s.Zugleich {
		d := s.Dauer
		if d <= 0 {
			d = 60
		}
		out = append(out, []uint32{0x01, uint32(d)})
	}
	return out, nil
}

// vortexIcon: the vortex for the builder's map, a dark purple swirl.
func vortexIcon() []byte {
	const n = 64
	im := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			dx, dy := float64(x)-n/2+0.5, float64(y)-n/2+0.5
			r := math.Hypot(dx, dy) / (n / 2)
			if r >= 1 {
				continue
			}
			a := math.Atan2(dy, dx)
			// four arms winding inwards
			s := 0.5 + 0.5*math.Sin(4*a+9*r)
			l := (1 - r) * (0.35 + 0.65*s)
			c := color.RGBA{uint8(40 + 150*l), uint8(10 + 40*l*l), uint8(70 + 170*l), 255}
			if r > 0.9 { // a soft edge
				c.A = uint8(255 * (1 - r) / 0.1)
				c.R, c.G, c.B = uint8(int(c.R)*int(c.A)/255), uint8(int(c.G)*int(c.A)/255), uint8(int(c.B)*int(c.A)/255)
			}
			if r < 0.12 { // the dark eye
				c = color.RGBA{20, 0, 35, 255}
			}
			im.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	png.Encode(&b, im)
	return b.Bytes()
}

// vortexKat: the vortex's catalogue entry for the builder.
func vortexKat() []katItem {
	icon := "data:image/png;base64," + base64.StdEncoding.EncodeToString(vortexIcon())
	return []katItem{{ID: vortexKatID, Name: "Psynergie-Vortex", W: 2, D: 2, Icon: icon, Box: [4]float64{-1, -1, 1, 1}, Art: "raetsel", Fest: true}}
}
