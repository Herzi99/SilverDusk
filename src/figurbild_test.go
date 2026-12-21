package main

import "testing"

// TestFaceCode: the branches of the two routines land where they should,
// they jump back behind the game's first two instructions, and the list
// ends with -1.
func TestFaceCode(t *testing.T) {
	rel := faceRels["EU"]
	code := faceCode(0x1ffb000, rel, [][3]uint32{{252, 0x2c2, 2}, {335, 0x2b6, 5}})
	word := func(i int) uint32 { return le.Uint32(code[4*i:]) }
	target := func(i int) int { return i + 2 + int(int32(word(i)<<8)>>8) }
	for _, c := range [][2]int{{3, 8}, {5, 1}, {15, 20}, {17, 13}} {
		if got := target(c[0]); got != c[1] {
			t.Errorf("branch at word %d goes to %d, want %d", c[0], got, c[1])
		}
	}
	if word(11) != rel.faceFn+8 || word(23) != rel.speakFn+8 {
		t.Errorf("jumps back: %#x %#x", word(11), word(23))
	}
	// add r2, pc, #n: pc is 8 ahead; both point at word 24, the list
	if 0+2+int(word(0)&0xff)/4 != 24 || 12+2+int(word(12)&0xff)/4 != 24 {
		t.Error("the list is not where the routines look")
	}
	if word(24) != 252 || word(25) != 0x2c2 || word(26) != 2 || word(27) != 335 || word(30) != 0xffffffff || len(code) != 4*31 {
		t.Errorf("list: % x", code[4*24:])
	}
}

func TestFaceSource(t *testing.T) {
	if faceSource(extraCharBase) != 112 || faceSource(3) != 3 || faceSource(100) != 100 || faceSource(153) != 0 || faceSource(103) != 1 {
		t.Error("faceSource")
	}
}
