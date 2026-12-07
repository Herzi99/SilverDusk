package main

// Random battles in a built area. The game keeps the current encounter
// zone at save +0x2c5c (set on entering an area from a list in front of
// the encounter tables, ovl0 0x2145d90 EU), but the step check that rolls
// battles is not reached in areas made from the town template. So the
// area's per-frame routine (function table slot 3, file 0x3fc of the
// template overlay) is wrapped and rolls them itself: it adds up the way
// Matthew walks, and after a random stretch (shorter for zones with a
// higher rate) it asks for a battle the way the game's random battles do
// (request routine, type 10) with a group drawn by the zone's weights.

import (
	"errors"
	"fmt"
)

const tmplFrameSlot = tmplInitSlot + 4

// encReturnEnt: the entrance random battles come back to (missions use
// numbers up to 250)
const encReturnEnt = 251

// encGroups: 32 groups drawn by the weights of the zone's first table with
// a rate, and the mean distance between battles (in map units).
func encGroups(r *ROM, zone int) ([32]uint16, int, error) {
	var out [32]uint16
	g, err := LoadGame(r, r.defaultLang())
	if err != nil {
		return out, 0, err
	}
	for _, t := range g.Tables {
		if t.Area != zone || t.Rate == 0 {
			continue
		}
		sum := 0
		for _, w := range t.Weights {
			sum += w
		}
		if sum == 0 {
			continue
		}
		// largest remainder: 32 slots in the proportion of the weights
		n := 0
		var rem [8]float64
		for k, w := range t.Weights {
			c := w * 32 / sum
			for i := 0; i < c && n < 32; i++ {
				out[n] = uint16(t.Groups[k])
				n++
			}
			rem[k] = float64(w*32)/float64(sum) - float64(c)
		}
		for n < 32 {
			best := 0
			for k := range rem {
				if rem[k] > rem[best] {
					best = k
				}
			}
			out[n] = uint16(t.Groups[best])
			rem[best] = -1
			n++
		}
		d := 1200 / t.Rate
		if d < 16 {
			d = 16
		}
		if d > 96 {
			d = 96
		}
		return out, d, nil
	}
	return out, 0, fmt.Errorf("Kampfgebiet %d hat keine Gegnergruppen", zone)
}

func appendEncounterZone(r *ROM, ov []byte, e engineFns, zone, area int) ([]byte, error) {
	if zone <= 0 || zone > 255 {
		return ov, nil
	}
	if e.Battle == 0 {
		return nil, errors.New("Kampfgebiet: diese Fassung kennt den Kampfaufruf nicht")
	}
	row := uint32(0)
	if et := le.Uint32(ov[litEntrance:]); et >= ML.FieldBase {
		for o := int(et - ML.FieldBase); o+32 <= len(ov) && le.Uint32(ov[o:]) != 0xffff; o += 32 {
			if le.Uint32(ov[o:]) == encReturnEnt {
				row = ML.FieldBase + uint32(o)
			}
		}
	}
	if row == 0 {
		return nil, errors.New("Kampfgebiet: Rückkehr-Eingang fehlt")
	}
	groups, dist, err := encGroups(r, zone)
	if err != nil {
		return nil, err
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	orig := le.Uint32(ov[tmplFrameSlot:])
	if orig < 0x2000000 || orig >= 0x2400000 {
		return nil, errors.New("Kampfgebiet: Bildroutine des Gebiets nicht gefunden")
	}
	// data: lastX, lastZ, walked, needed, seed, then 32 groups (u16)
	data := ML.FieldBase + uint32(len(ov))
	ov = append(ov, make([]byte, 20+64)...)
	le.PutUint32(ov[data-ML.FieldBase+16:], 0x5EED1234)
	for i, gr := range groups {
		le.PutUint16(ov[data-ML.FieldBase+20+uint32(2*i):], gr)
	}
	// needed = (dist/2 + (seed>>24 & (half-1))) << 12, half a power of two <= dist
	half := uint32(1)
	for half*2 <= uint32(dist) {
		half *= 2
	}
	at := ML.FieldBase + uint32(len(ov))
	a := &armAsm{base: at}
	a.w(0xE92D401F) // push {r0-r4, lr}
	a.w(0xE24DD008) // sub sp, sp, #8
	a.bl(orig)
	a.w(0xE1A04000) // mov r4, r0
	a.bl(e.Save)
	a.w(0xE2800B0B)                // add r0, r0, #0x2c00
	a.w(0xE3A01000 | uint32(zone)) // mov r1, #zone
	a.w(0xE1C015BC)                // strh r1, [r0, #0x5c]
	a.bl(e.Player)
	a.w(0xE3500000) // cmp r0, #0
	done0 := a.branch(condEQ)
	a.w(0xE590105C) // ldr r1, [r0, #0x5c]  x
	a.w(0xE5902064) // ldr r2, [r0, #0x64]  z
	a.ldr(3, data)
	a.w(0xE593C000) // ldr ip, [r3]
	a.w(0xE5831000) // str r1, [r3]
	a.w(0xE051C00C) // subs ip, r1, ip
	a.w(0xB26CC000) // rsblt ip, ip, #0
	a.w(0xE5931004) // ldr r1, [r3, #4]
	a.w(0xE5832004) // str r2, [r3, #4]
	a.w(0xE0521001) // subs r1, r2, r1
	a.w(0xB2611000) // rsblt r1, r1, #0
	a.w(0xE08CC001) // add ip, ip, r1
	a.w(0xE35C0901) // cmp ip, #0x4000 (more than 4 units: a jump, not a step)
	done1 := a.branch(condHI)
	a.w(0xE5931008) // ldr r1, [r3, #8]
	a.w(0xE081100C) // add r1, r1, ip
	a.w(0xE5831008) // str r1, [r3, #8]
	a.w(0xE593200C) // ldr r2, [r3, #12]
	a.w(0xE3520000) // cmp r2, #0
	have := a.branch(condNE)
	// new stretch from the seed
	a.w(0xE5932010)                  // ldr r2, [r3, #16]
	a.ldr(12, 1103515245)            // ldr ip, =a
	a.w(0xE002029C)                  // mul r2, ip, r2
	a.ldr(12, 12345)                 // ldr ip, =c
	a.w(0xE082200C)                  // add r2, r2, ip
	a.w(0xE5832010)                  // str r2, [r3, #16]
	a.w(0xE1A02C22)                  // lsr r2, r2, #24
	a.w(0xE2022000 | (half - 1))     // and r2, r2, #half-1
	a.w(0xE2822000 | uint32(dist/2)) // add r2, r2, #dist/2
	a.w(0xE1A02602)                  // lsl r2, r2, #12
	a.w(0xE583200C)                  // str r2, [r3, #12]
	a.here(have)
	a.w(0xE1510002) // cmp r1, r2
	done2 := a.branch(condLO)
	// a battle: come back to where Matthew stands
	a.w(0xE3A01000) // mov r1, #0
	a.w(0xE5831008) // str r1, [r3, #8]
	a.w(0xE583100C) // str r1, [r3, #12]
	a.bl(e.Player)
	a.ldr(1, row)
	for k := 0; k < 3; k++ {
		a.w(0xE5902000 | uint32(0x5c+4*k)) // ldr r2, [r0, #0x5c+4k]
		a.w(0xE5812000 | uint32(4+4*k))    // str r2, [r1, #4+4k]
	}
	a.w(0xE2803C01) // add r3, r0, #0x100
	a.w(0xE1D321B2) // ldrh r2, [r3, #0x12]
	a.w(0xE5812010) // str r2, [r1, #16]
	a.ldr(3, data)
	a.w(0xE5932010) // ldr r2, [r3, #16]
	a.w(0xE1A02DA2) // lsr r2, r2, #27
	a.w(0xE0832082) // add r2, r3, r2, lsl #1
	a.w(0xE1D211B4) // ldrh r1, [r2, #20]  group
	a.ldr(3, uint32(area|encReturnEnt<<16))
	a.w(0xE58D3000) // str r3, [sp]  (lost: the same place)
	a.ldr(0, fieldPtrAddr())
	a.w(0xE5900000) // ldr r0, [r0]  the field
	a.w(0xE3A02000) // mov r2, #0  (mode: a normal battle)
	a.bl(e.Battle)
	a.here(done0)
	a.here(done1)
	a.here(done2)
	a.w(0xE1A00004) // mov r0, r4
	a.w(0xE28DD018) // add sp, sp, #24
	a.w(0xE8BD8010) // pop {r4, pc}
	c, err := a.bytes()
	if err != nil {
		return nil, err
	}
	ov = append(ov, c...)
	le.PutUint32(ov[tmplFrameSlot:], at)
	return ov, nil
}

// fieldPtrAddr: where the game keeps the current field (EU / US).
func fieldPtrAddr() uint32 {
	if ML.Code == "BO5E" {
		return 0x207923c
	}
	return 0x20792fc
}
