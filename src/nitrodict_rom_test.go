package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// ROM=... go test -run RealDict : every dictionary in the map models and
// textures must rebuild byte for byte.
func TestRealDictRoundTrip(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	total, same := 0, 0
	shown := 0
	check := func(where string, b []byte, base int) {
		if base <= 0 || base+8 > len(b) {
			return
		}
		d, size, err := ParseNDict(b, base)
		if err != nil || size <= 0 || base+size > len(b) {
			return
		}
		total++
		got := d.Build()
		if bytes.Equal(got, b[base:base+size]) {
			same++
		} else if shown < 4 {
			shown++
			fmt.Printf("%s: dict at %#x (%d entries) differs\n  orig % x\n  mine % x\n", where, base, len(d.Names), b[base:base+min(48, size)], got[:min(48, len(got))])
		}
	}
	for name, fid := range r.ByName {
		if !strings.HasPrefix(name, "mapdata/flmap/") {
			continue
		}
		d := r.File(fid)
		if len(d) > 0 && d[0] == 0x40 {
			d, _ = lz40Decode(d)
		}
		if strings.HasSuffix(name, ".nsbmd") {
			b := findBMD(d)
			if b == nil {
				continue
			}
			mdl := int(le.Uint32(b[0x10:]))
			check(name+" models", b, mdl+8)
			for _, m := range readDict(b, mdl+8) {
				M := mdl + int(le.Uint32(m.data))
				matB := M + int(le.Uint32(b[M+8:]))
				shpB := M + int(le.Uint32(b[M+12:]))
				check(name+" nodes", b, M+0x40)
				check(name+" mats", b, matB+4)
				check(name+" texbind", b, matB+int(le.Uint16(b[matB:])))
				check(name+" palbind", b, matB+int(le.Uint16(b[matB+2:])))
				check(name+" shapes", b, shpB)
			}
		}
		if i := bytes.Index(d, []byte("TEX0")); i >= 0 && (strings.HasSuffix(name, ".nsbtx") || strings.HasSuffix(name, ".nsbmd")) {
			tb := d[i:]
			check(name+" tex", tb, int(le.Uint16(tb[0x0E:])))
			check(name+" pal", tb, int(le.Uint32(tb[0x34:])))
		}
	}
	fmt.Printf("%d/%d dictionaries rebuild identically\n", same, total)
	if same != total {
		t.Fail()
	}
}
