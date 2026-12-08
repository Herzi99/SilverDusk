package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// ROM=... go test -run RealNBlock : model and animation files rebuild byte for byte.
func TestRealNBlockRoundTrip(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	total, same, shown := 0, 0, 0
	for name, fid := range r.ByName {
		if !strings.HasPrefix(name, "mapdata/flmap/") {
			continue
		}
		ok := false
		for _, e := range []string{".nsbmd", ".nsbca", ".nsbta", ".nsbma", ".nsbva", ".nsbtp"} {
			ok = ok || strings.HasSuffix(name, e)
		}
		if !ok {
			continue
		}
		d := r.File(fid)
		if len(d) > 0 && d[0] == 0x40 {
			if d, err = lz40Decode(d); err != nil {
				continue
			}
		}
		if len(d) < 16 || d[0] < 'A' {
			continue // some animation files are stored differently
		}
		total++
		f, err := parseNFile(d)
		if err != nil {
			if shown < 5 {
				shown++
				fmt.Println(name, err)
			}
			continue
		}
		good := true
		for i, bl := range f.Blocks {
			if string(bl[:4]) == "TEX0" {
				continue
			}
			nb, err := parseNBlock(bl, 0)
			if err != nil {
				good = false
				if shown < 5 {
					shown++
					fmt.Println(name, string(bl[:4]), err)
				}
				break
			}
			f.Blocks[i] = nb.build()
		}
		if good && bytes.Equal(f.build(), d) {
			same++
		} else if good && shown < 5 {
			shown++
			fmt.Printf("%s differs (%d vs %d)\n", name, len(f.build()), len(d))
		}
	}
	fmt.Printf("model/animation files %d/%d rebuild identically\n", same, total)
	if same != total {
		t.Fail()
	}
}
