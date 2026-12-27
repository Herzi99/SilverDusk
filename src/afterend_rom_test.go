package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// ROM=... go test -run IceFree: after the end the tiles under the drift ice
// have no ice left in their collision, the originals keep it.
func TestIceFreeTiles(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	e, err := r.engine()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.iceFreeTiles(e, t.Logf); err != nil {
		t.Fatal(err)
	}
	raw := r.File(r.ByName["mapdata/wldmap/worldmap.narc"])
	names, files := narcNames(raw), narcFiles(raw)
	if n := len(files); names[n-3] != "worldInst.bin" || names[n-1] != "worldtex.narc" {
		t.Fatalf("the last three files moved: %v", names[n-3:])
	}
	ice := func(i int) int {
		tl := files[i]
		if tl[0] == 0x40 {
			tl, _ = lz40Decode(tl)
		}
		c := narcFiles(tl)[0]
		if c[0] == 0x40 {
			c, _ = lz40Decode(c)
		}
		col := &wmCol{names[i], i, c}
		k := 0
		for j := 0; j < int(le.Uint32(c)); j++ {
			P, typ := col.tri(j)
			if typ == 13 && P[0].Y > 1.4 && P[1].Y > 1.4 && P[2].Y > 1.4 {
				k++
			}
		}
		return k
	}
	alt := 0
	for i, n := range names {
		if !strings.HasSuffix(n, "_ne.bin") {
			continue
		}
		alt++
		orig := -1
		for j, m := range names {
			if m == strings.TrimSuffix(n, "_ne.bin")+".bin" {
				orig = j
			}
		}
		if orig < 0 || ice(orig) == 0 {
			t.Errorf("%s: original tile without ice", n)
		}
		if k := ice(i); k > 0 && ice(orig)-k < 10 {
			t.Errorf("%s: %d ice triangles left", n, k)
		}
	}
	if alt != 8 {
		t.Errorf("%d tiles without ice, want 8", alt)
	}
}

// flagCall: a call of the flag getter, setter or clearer with a constant flag.
type flagCall struct {
	Op   string `json:"op"`
	Flag uint32 `json:"-"`
	Off  int    `json:"-"` // file offset of the call
}

// flagCalls: the story flags an overlay's code passes to the flag getter,
// setter and clearer as constants (ARM bl and Thumb blx).
func flagCalls(ov []byte, base uint32, e engineFns) []flagCall {
	var out []flagCall
	op := map[uint32]string{e.FlagGet: "get", e.FlagSet: "set", e.FlagClear: "clear"}
	for o := 0; o+4 <= len(ov); o += 4 {
		w := le.Uint32(ov[o:])
		if w>>28 == 0xF || w&0x0F000000 != 0x0B000000 {
			continue
		}
		n, ok := op[uint32(int32(base)+int32(o)+8+int32(w<<8)>>6)]
		if !ok {
			continue
		}
		if v, ok := armArgOf(ov, o); ok {
			out = append(out, flagCall{n, v, o})
		}
	}
	for o := 0; o+4 <= len(ov); o += 2 {
		h1, h2 := le.Uint16(ov[o:]), le.Uint16(ov[o+2:])
		if h1>>11 != 0x1E || h2>>11 != 0x1D {
			continue
		}
		off := int32(uint32(h1&0x7FF)<<21)>>9 | int32(h2&0x7FF)<<1
		n, ok := op[uint32(int32(base)+int32(o)+4+off)&^3]
		if !ok {
			continue
		}
		if v, ok := thumbArgOf(ov, o, base); ok {
			out = append(out, flagCall{n, v, o})
		}
	}
	return out
}

// ROM=... go test -run EclipseInventory -v: every place the Grave Eclipse
// flags reach, read from the ROM (code that reads them, rows that carry
// them), and the checks that clearing eclipseFlags after the end brings all
// of it back to the state before the eclipse:
//   - no code sets an eclipse flag again (the clear holds);
//   - 0x704 (eclipse music in ovl 337) is only set while 0xb0a is set;
//   - no exit exists only during the eclipse (nobody is shut in when 0xb0a
//     is cleared): every exit row with "0xb0a set" has a row for the same
//     cell that is used without it;
//   - the build clears both flags in the world map's start routine and
//     wraps no eclipse read anywhere.
func TestEclipseInventory(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	if err := useMapLayout(r); err != nil {
		t.Fatal(err)
	}
	e, err := r.engine()
	if err != nil {
		t.Fatal(err)
	}
	const musicFlag = 0x704
	eclipse := map[uint32]bool{}
	for _, f := range eclipseFlags {
		eclipse[f] = true
	}
	areas := map[int][]string{} // overlay -> its areas
	for a := 0; a < areaRows; a++ {
		if f, err := r.ddAreaFolder(a); err == nil {
			o, _, _ := r.ddAreaRow(a)
			areas[o] = append(areas[o], fmt.Sprintf("%d %s", a, f))
		}
	}
	ovt := le.Uint32(r.Data[0x50:])
	nOvl := int(le.Uint32(r.Data[0x54:]) / 32)
	type src struct {
		name string
		code []byte
		base uint32
	}
	a9, _, err := r.arm9Dec()
	if err != nil {
		t.Fatal(err)
	}
	srcs := []src{{"arm9", a9, 0x2000000}}
	for i := 0; i < nOvl; i++ {
		if ov, err := r.overlay(i); err == nil {
			srcs = append(srcs, src{fmt.Sprintf("ovl %d", i), ov, le.Uint32(r.Data[ovt+uint32(32*i)+4:])})
		}
	}
	readers := 0
	type codeUse struct {
		Where string   `json:"where"`
		Areas []string `json:"areas,omitempty"`
		Op    string   `json:"op"`
		Flag  string   `json:"flag"`
		Addr  string   `json:"addr"` // RAM address of the call
	}
	var inv struct {
		Release string    `json:"release"`
		Code    []codeUse `json:"code"`
		Rows    []string  `json:"rows"`
	}
	inv.Release = ML.Code
	for i, s := range srcs {
		var got []string
		for _, c := range flagCalls(s.code, s.base, e) {
			if !eclipse[c.Flag] {
				continue
			}
			got = append(got, fmt.Sprintf("%s %#x", c.Op, c.Flag))
			u := codeUse{Where: s.name, Op: c.Op, Flag: fmt.Sprintf("%#x", c.Flag), Addr: fmt.Sprintf("%#x", s.base+uint32(c.Off))}
			if i > 0 {
				u.Areas = areas[i-1]
			}
			inv.Code = append(inv.Code, u)
			switch {
			case c.Op != "set":
			case c.Flag == musicFlag && (s.name == "arm9" || s.name == "ovl 200"):
				// set only inside "if get(0xb0a)": the defeat routine (arm9) and the Harun Channel cave
			default:
				t.Errorf("%s sets eclipse flag %#x: the clear after the end would not hold", s.name, c.Flag)
			}
		}
		if len(got) == 0 {
			continue
		}
		readers++
		where := ""
		if i > 0 {
			where = strings.Join(areas[i-1], ", ")
		}
		t.Logf("code  %-8s %-40s %s", s.name, where, strings.Join(got, ", "))
	}
	if readers < 60 {
		t.Errorf("only %d pieces of code read the eclipse flags; the scan is broken", readers)
	}
	// the defeat routine sets 0x704 only while 0xb0a is set: its literal pool holds both, side by side
	if !strings.Contains(string(a9), string([]byte{0x04, 0x07, 0, 0, 0x0a, 0x0b, 0, 0})) {
		t.Error("arm9: the defeat routine's 0x704/0xb0a pair is not where it was")
	}
	// rows with eclipse flags; exits that exist only during the eclipse
	rows := 0
	var ovls []int
	for o := range areas {
		ovls = append(ovls, o)
	}
	sort.Ints(ovls)
	for _, o := range ovls {
		names := areas[o]
		d, err := r.loadDDOverlay(o)
		if err != nil {
			continue
		}
		for _, tb := range d.events {
			cells := map[uint16][]uint16{}
			var order []uint16
			for _, x := range d.eventRows(tb) {
				typ := le.Uint32(d.ov[x:]) & 0xff
				cell, fl := le.Uint16(d.ov[x+4:]), le.Uint16(d.ov[x+6:])
				if eclipse[uint32(fl&0x3fff)] && fl != 0xffff {
					rows++
					line := fmt.Sprintf("row   ovl %-4d %-40s type %d id %d flag %#x action %d", o, names[0], typ, cell, fl, le.Uint16(d.ov[x+10:]))
					inv.Rows = append(inv.Rows, strings.Join(strings.Fields(line), " "))
					t.Log(line)
				}
				if typ == 9 || typ == 5 {
					if cells[cell] == nil {
						order = append(order, cell)
					}
					cells[cell] = append(cells[cell], fl)
				}
			}
			for _, cell := range order {
				fls := cells[cell]
				only, other := false, false
				for _, fl := range fls {
					if fl == 0x4b0a || fl == 0x4033 {
						only = true
					} else if fl != 0x0b0a && fl != 0x0033 {
						other = true
					}
				}
				if only && !other {
					t.Errorf("ovl %d (%s): exit cell %d exists only during the eclipse", o, names[0], cell)
				}
			}
		}
		for _, tb := range d.people {
			for _, p := range d.peopleRows(tb) {
				if fl := le.Uint32(d.ov[p.off:]) >> 16; eclipse[fl&0x3fff] {
					rows++
					line := fmt.Sprintf("person ovl %-4d %-40s character %d flag %#x", o, names[0], p.Char, fl)
					inv.Rows = append(inv.Rows, strings.Join(strings.Fields(line), " "))
					t.Log(line)
				}
			}
		}
	}
	ov3, err := r.overlay(3)
	if err != nil {
		t.Fatal(err)
	}
	tab := int(le.Uint32(ov3[0x38e4:])) - int(ML.FieldBase)
	for q := tab; q >= 0 && q+20 <= len(ov3) && int16(le.Uint16(ov3[q:])) != -1; q += 20 {
		if fl := uint32(le.Uint16(ov3[q+2:])); eclipse[fl&0x3fff] {
			rows++
			line := fmt.Sprintf("world zone %d flag %#x -> area %d", le.Uint16(ov3[q:]), fl, le.Uint16(ov3[q+16:]))
			inv.Rows = append(inv.Rows, line)
			t.Log(line)
		}
	}
	t.Logf("%d pieces of code and %d rows follow the eclipse flags", readers, rows)
	if out := os.Getenv("INVENTORY_OUT"); out != "" { // for docs/flags_eclipse_postgame.json
		b, _ := json.MarshalIndent(inv, "", " ")
		if err := os.WriteFile(out, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	// the build: one clear of both flags, no eclipse read wrapped
	before := map[int][]byte{}
	for i := 0; i < nOvl; i++ {
		before[i], _ = r.overlay(i)
	}
	if err := r.eclipseOverAfterEnd(t.Logf); err != nil {
		t.Fatal(err)
	}
	var changed []int
	for i := 0; i < nOvl; i++ {
		if ov, _ := r.overlay(i); string(ov) != string(before[i]) {
			changed = append(changed, i)
		}
	}
	sort.Ints(changed)
	// ovl 0 (tile loaders) and 3 (world map) for the drift ice and the clear
	if fmt.Sprint(changed) != "[0 3]" {
		t.Errorf("overlays changed: %v, want only [0 3]", changed)
	}
	ov3, _ = r.overlay(3)
	tail := ov3[len(before[3]):]
	for _, f := range append([]uint32{flagAfterDD}, eclipseFlags...) {
		lit := []byte{byte(f), byte(f >> 8), byte(f >> 16), byte(f >> 24)}
		if !strings.Contains(string(tail), string(lit)) {
			t.Errorf("world map start routine: flag %#x not in the added code", f)
		}
	}
}
