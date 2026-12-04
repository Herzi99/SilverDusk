package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
)

func TestZZTex(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip()
	}
	for _, n := range []string{"goma_room_ent", "ccho_1", "tink_shop"} {
		d := r.File(r.ByName["mapdata/flmap/"+n+"/"+n+".nsbtx"])
		if d[0] == 0x40 {
			d, _ = lz40Decode(d)
		}
		i := bytes.Index(d, []byte("TEX0"))
		tb := d[i:]
		fmt.Printf("%s file %d TEX0 at %#x size %#x hdr: ", n, len(d), i, le.Uint32(tb[4:]))
		for o := 0x08; o < 0x3C; o += 4 {
			fmt.Printf("%02x:%x ", o, le.Uint32(tb[o:]))
		}
		fmt.Println()
		fmt.Printf("  texDict %#x(size %#x) palDict %#x(size %#x) texData %#x(len %#x) comp %#x(len %#x) compInfo %#x pal %#x(len %#x)\n",
			le.Uint16(tb[0x0E:]), le.Uint16(tb[int(le.Uint16(tb[0x0E:]))+2:]), le.Uint32(tb[0x34:]), le.Uint16(tb[int(le.Uint32(tb[0x34:]))+2:]),
			le.Uint32(tb[0x14:]), int(le.Uint16(tb[0x0C:]))<<3, le.Uint32(tb[0x24:]), int(le.Uint16(tb[0x1C:]))<<3, le.Uint32(tb[0x28:]), le.Uint32(tb[0x38:]), int(le.Uint32(tb[0x30:]))<<3)
		for k, e := range readDict(tb, int(le.Uint16(tb[0x0E:]))) {
			if k < 3 {
				fmt.Printf("  tex %-16s % x\n", e.name, e.data)
			}
		}
		for k, e := range readDict(tb, int(le.Uint32(tb[0x34:]))) {
			if k < 3 {
				fmt.Printf("  pal %-16s % x\n", e.name, e.data)
			}
		}
	}
}
