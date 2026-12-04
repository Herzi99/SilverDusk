package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// ROM=... go test -run RealCol  : every map collision file must rebuild byte for byte
func TestRealColRoundTrip(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip("set ROM to a Dark Dawn ROM to run")
	}
	n, same := 0, 0
	for name, fid := range r.ByName {
		if !strings.HasPrefix(name, "mapdata/flmap/") || !strings.HasSuffix(name, ".col") || strings.Contains(name, "_hit_") {
			continue
		}
		d := r.File(fid)
		if d[0] == 0x40 {
			d, _ = lz40Decode(d)
		}
		c, err := ParseCol(d)
		n++
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if bytes.Equal(c.Build(), d) {
			same++
		} else {
			t.Errorf("%s: rebuild differs", name)
		}
	}
	fmt.Printf("%d/%d collision files rebuild identically\n", same, n)
}
