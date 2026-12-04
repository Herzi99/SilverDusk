package main

import (
	"fmt"
	"os"
	"testing"
)

func TestZZMatBlock(t *testing.T) {
	r, err := LoadROM(os.Getenv("ROM"))
	if err != nil {
		t.Skip()
	}
	m, _ := r.LoadMapModel("goma_room_ent")
	b := m.bmd()
	mdl := int(le.Uint32(b[0x10:]))
	M := mdl + int(le.Uint32(readDict(b, mdl+8)[0].data))
	matB := M + int(le.Uint32(b[M+8:]))
	shpB := M + int(le.Uint32(b[M+12:]))
	tb, pb := int(le.Uint16(b[matB:])), int(le.Uint16(b[matB+2:]))
	_, ms, _ := ParseNDict(b, matB+4)
	_, ts, _ := ParseNDict(b, matB+tb)
	_, ps, _ := ParseNDict(b, matB+pb)
	fmt.Printf("matB rel: matDict 4 (size %#x) texbind %#x (size %#x) palbind %#x (size %#x), block end %#x\n", ms, tb, ts, pb, ps, shpB-matB)
	for i, e := range readDict(b, matB+tb) {
		if i < 4 {
			fmt.Printf("  texbind %-16s % x\n", e.name, e.data)
		}
	}
	for i, e := range readDict(b, matB+pb) {
		if i < 2 {
			fmt.Printf("  palbind %-16s % x\n", e.name, e.data)
		}
	}
	for i, e := range readDict(b, matB+4) {
		o := int(le.Uint32(e.data))
		if i < 4 || i > 21 {
			fmt.Printf("  mat %2d %-16s rec at %#x size %#x\n", i, e.name, o, le.Uint16(b[matB+o+2:]))
		}
	}
	fmt.Printf("  bytes after palbind dict: % x\n", b[matB+pb+ps:matB+pb+ps+64])
}
