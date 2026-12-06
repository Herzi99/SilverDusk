package main

// The party walks behind Matthew in field areas (tools/follow/follow.c).
// Every area overlay gets the compiled code, a context with the game's
// addresses and a wrapper around its frame function (vtable slot 3). On the
// first frame the code puts the front party (without Matthew) into the area
// through the game's own people routine, then moves them along Matthew's
// trail every frame.

import (
	"errors"
	"sort"
)

const followCtxSize = 972 // sizeof(struct ctx) in tools/follow/follow.c

type followAddrs struct {
	Player, Lookup, Spawn, FieldPtr, Party, SetAnim uint32
	FlagGet, Flag                                   uint32 // Flag: only while set (0: always)
}

func (r *ROM) followAddrs() (followAddrs, error) {
	switch ML.Code {
	case "BO5P":
		return followAddrs{0x21462c8, 0x2146468, 0x214c5c9, 0x20792fc, 0x207ddf2, 0x210f600, 0x200793c, 0}, nil
	case "BO5E":
		return followAddrs{0x21461fc, 0x214639c, 0x214c4fd, 0x207923c, 0x207dd32, 0x210f540, 0x2007900, 0}, nil
	}
	return followAddrs{}, errors.New("unknown game version")
}

func followCtx(fa followAddrs) []byte {
	c := make([]byte, followCtxSize)
	for i, v := range []uint32{fa.Player, fa.Lookup, fa.Spawn, fa.FieldPtr, fa.Party, 0x5c, 0x40, 0x112, fa.SetAnim, fa.FlagGet, fa.Flag} {
		le.PutUint32(c[4*i:], v)
	}
	copy(c[44:], "WALK")
	copy(c[52:], "STAND")
	return c
}

// addFollowers appends the follower code to one overlay whose function table
// starts at file offset vt; ram: where appended data may start.
func addFollowers(ov []byte, ram, vt int, fa followAddrs) ([]byte, error) {
	for len(ov) < ram {
		ov = append(ov, 0)
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	ctx := ML.FieldBase + uint32(len(ov))
	ov = append(ov, followCtx(fa)...)
	code := ML.FieldBase + uint32(len(ov))
	ov = append(ov, followCode...)
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	orig := le.Uint32(ov[vt+4*3:])
	at := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D401F) // push {r0-r4, lr}
	a.bl(orig)
	a.w(0xE1A04000) // mov r4, r0
	a.ldr(0, ctx)
	a.bl(code + followEntry)
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE28DD010) // add sp, sp, #16
	a.w(0xE8BD8010) // pop {r4, pc}
	b, err := a.bytes()
	if err != nil {
		return nil, err
	}
	ov = append(ov, b...)
	le.PutUint32(ov[vt+4*3:], at)
	return ov, nil
}

// allAreas: every area with a row in the area table.
func (r *ROM) allAreas() []int {
	var out []int
	for a := 0; a < 1024; a++ {
		if _, _, err := r.ddAreaRow(a); err == nil {
			out = append(out, a)
		}
	}
	return out
}

// applyFollowers: the area overlays of the given areas (all of them: Dark
// Dawn's own and the built towns). mode "nachEnde": only after the end.
func (r *ROM) applyFollowers(areas []int, mode string, logf func(string, ...any)) error {
	fa, err := r.followAddrs()
	if err != nil {
		return err
	}
	if mode == "nachEnde" {
		fa.Flag = flagAfterDD
	}
	seen := map[int]bool{}
	var ovls []int
	for _, a := range areas {
		ovl, _, err := r.ddAreaRow(a)
		if err != nil || seen[ovl] || ovl < 8 {
			continue
		}
		seen[ovl] = true
		ovls = append(ovls, ovl)
	}
	sort.Ints(ovls)
	n := 0
	for _, ovl := range ovls {
		d, err := r.loadDDOverlay(ovl)
		if err != nil || d.vt <= 0 {
			continue
		}
		ov, err := addFollowers(append([]byte(nil), d.ov...), d.ram, d.vt, fa)
		if err != nil {
			return err
		}
		if err := r.setOverlay(ovl, ov); err != nil {
			return err
		}
		n++
	}
	logf("  Gruppe läuft mit: %d Gebiets-Overlays", n)
	return nil
}
