package main

import (
	"os"
	"strings"
	"testing"
)

// The routine's sum: each word added to the sum turned left by one.
func TestDsiMemSum(t *testing.T) {
	b := make([]byte, 12)
	le.PutUint32(b[0:], 0x80000001)
	le.PutUint32(b[4:], 2)
	le.PutUint32(b[8:], 3)
	// 0x80000001; then 2 + 0x00000003 = 5; then 3 + 10 = 13
	if s := dsiMemSum(b); s != 13 {
		t.Fatalf("sum %#x", s)
	}
}

// The routine assembles, ends with the pop, and its branches to the end all
// land on the restore of the protection region.
func TestDsiMemCode(t *testing.T) {
	const at = 0x01FFAD60
	code, err := dsiMemCode(at, 0x02047000, 0x0204B000, 0x12345678, 0x02049000)
	if err != nil {
		t.Fatal(err)
	}
	if le.Uint32(code[0:]) != 0xE5871038 {
		t.Fatalf("first instruction %#x", le.Uint32(code[0:]))
	}
	pop, restore := -1, -1
	for o := 0; o+4 <= len(code); o += 4 {
		switch le.Uint32(code[o:]) {
		case 0xE8BD9FFF:
			pop = o
		case 0xEE067F11:
			restore = o
		}
	}
	if pop < 0 || restore != pop-4 {
		t.Fatalf("end not found (restore %d, pop %d)", restore, pop)
	}
	for o := 0; o < pop; o += 4 {
		w := le.Uint32(code[o:])
		if w>>24&0x0F != 0x0A || w>>28 == 0xE || w>>28 == 0xF {
			continue // only the conditional forward branches
		}
		off := int32(w<<8) >> 6
		if off > 0 && o+8+int(off) != restore {
			t.Errorf("branch at %#x goes to %#x, not to the end %#x", o, o+8+int(off), restore)
		}
	}
}

// ROM=... (and ROM_US=...) go test -run DsiMemROM: the patch in both releases.
func TestDsiMemROM(t *testing.T) {
	roms := []string{os.Getenv("ROM"), os.Getenv("ROM_US")}
	n := 0
	for _, p := range roms {
		r, err := LoadROM(p)
		if err != nil {
			continue
		}
		n++
		a9, pp, err := r.arm9Dec()
		if err != nil {
			t.Fatal(err)
		}
		before := len(a9)
		listFrom := le.Uint32(a9[pp:])
		var log []string
		if err := r.addDsiMemory(func(f string, a ...any) { log = append(log, f) }); err != nil {
			t.Fatalf("%s: %v", r.Code, err)
		}
		out := r.newArm9
		grown := uint32(len(out) - before)
		if grown == 0 || grown%32 != 0 || le.Uint32(out[pp:]) != listFrom+grown {
			t.Fatalf("%s: list not moved by %d", r.Code, grown)
		}
		ramBase := le.Uint32(r.Data[0x28:])
		e := out[le.Uint32(out[pp:])-ramBase:]
		if le.Uint32(e[0:]) != dsiMemITCM || le.Uint32(e[8:]) != 0 || le.Uint32(e[16:]) != 0xA0 {
			t.Fatalf("%s: ITCM entry %x", r.Code, e[:24])
		}
		hook, err := dsiMemHook(a9) // the clean program still has the store
		if err != nil {
			t.Fatal(err)
		}
		w := le.Uint32(out[hook:])
		to := ramBase + uint32(hook) + 8 + uint32(int32(w<<8)>>6)
		if w>>24 != 0xEB || to != 0x01FFAD60 {
			t.Fatalf("%s: call %#x goes to %#x", r.Code, w, to)
		}
		if len(log) != 1 || !strings.Contains(log[0], "Routine") {
			t.Fatalf("%s: log %v", r.Code, log)
		}
	}
	if n == 0 {
		t.Skip("set ROM (and ROM_US) to Dark Dawn ROMs to run")
	}
}
