package main

import (
	"os"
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
