package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// ROM=... go test -run RealMat : every material block, and model 0 rebuilt
// from unchanged parts, must come out byte for byte.
func TestRealMatRoundTrip(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	total, same, modelSame, models := 0, 0, 0, 0
	shown := 0
	for name, fid := range r.ByName {
		if !strings.HasPrefix(name, "mapdata/flmap/") || !strings.HasSuffix(name, ".nsbmd") {
			continue
		}
		d := r.File(fid)
		if len(d) > 0 && d[0] == 0x40 {
			d, _ = lz40Decode(d)
		}
		b := findBMD(d)
		if b == nil {
			continue
		}
		mdl := int(le.Uint32(b[0x10:]))
		for _, m := range readDict(b, mdl+8) {
			M := mdl + int(le.Uint32(m.data))
			matB := M + int(le.Uint32(b[M+8:]))
			shpB := M + int(le.Uint32(b[M+12:]))
			mb, err := parseMatBlock(b, matB)
			total++
			if err != nil {
				if shown < 5 {
					shown++
					fmt.Println(name, m.name, err)
				}
				continue
			}
			if bytes.Equal(mb.build(), b[matB:shpB]) {
				same++
			} else if shown < 5 {
				shown++
				got := mb.build()
				fmt.Printf("%s %s: material block differs (len %d vs %d)\n", name, m.name, len(got), shpB-matB)
			}
		}
		p, err := modelPartsOf(d)
		if err != nil {
			continue
		}
		models++
		bb := d[p.bo:]
		out := p.replace(bb[p.sbc:p.matB], bb[p.matB:p.shpB], bb[p.shpB:p.evp])
		if bytes.Equal(out, d) {
			modelSame++
		} else if shown < 8 {
			shown++
			fmt.Printf("%s: model rebuild differs (len %d vs %d)\n", name, len(out), len(d))
		}
	}
	fmt.Printf("material blocks %d/%d identical, model 0 rebuild %d/%d identical\n", same, total, modelSame, models)
	if same != total || modelSame != models {
		t.Fail()
	}
}

func TestRealTex0RoundTrip(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	total, same, shown := 0, 0, 0
	for name, fid := range r.ByName {
		if !strings.HasPrefix(name, "mapdata/flmap/") || !strings.HasSuffix(name, ".nsbtx") {
			continue
		}
		d := r.File(fid)
		if len(d) > 0 && d[0] == 0x40 {
			d, _ = lz40Decode(d)
		}
		i := bytes.Index(d, []byte("TEX0"))
		if i < 0 {
			continue
		}
		total++
		tx, err := parseTEX0(d[i:])
		if err != nil {
			if shown < 5 {
				shown++
				fmt.Println(name, err)
			}
			continue
		}
		size := int(le.Uint32(d[i+4:]))
		if bytes.Equal(tx.build(), d[i:i+size]) {
			same++
		} else if shown < 5 {
			shown++
			fmt.Printf("%s: TEX0 differs (len %d vs %d)\n", name, len(tx.build()), size)
		}
	}
	fmt.Printf("TEX0 blocks %d/%d identical\n", same, total)
	if same != total {
		t.Fail()
	}
}

func TestRealShapesRoundTrip(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	total, same, shown := 0, 0, 0
	for name, fid := range r.ByName {
		if !strings.HasPrefix(name, "mapdata/flmap/") || !strings.HasSuffix(name, ".nsbmd") {
			continue
		}
		d := r.File(fid)
		if len(d) > 0 && d[0] == 0x40 {
			d, _ = lz40Decode(d)
		}
		p, err := modelPartsOf(d)
		if err != nil {
			continue
		}
		b := d[p.bo:]
		total++
		sh, err := parseShapes(b, p.shpB, p.evp)
		if err != nil {
			fmt.Println(name, err)
			continue
		}
		if bytes.Equal(buildShapes(sh), b[p.shpB:p.evp]) {
			same++
		} else if shown < 4 {
			shown++
			fmt.Printf("%s: shape block differs (len %d vs %d)\n", name, len(buildShapes(sh)), p.evp-p.shpB)
		}
	}
	fmt.Printf("shape blocks %d/%d identical\n", same, total)
	if same != total {
		t.Fail()
	}
}
