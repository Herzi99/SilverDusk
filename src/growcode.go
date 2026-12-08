package main

// Growth vines need an overlay-side callback that plays the vine's growing
// animation ("GROW_UP_4GRID") when Growth hits it. Our template overlay has
// no such routine, so we copy Tink's (overlay 22, 0x21ee1b4) into the new
// overlay and relocate its branches and string pointers.

const (
	tinkGrowFn   = 0x14  // file offset of the routine in overlay 22
	tinkGrowLen  = 0x184 // code bytes (literal pool follows)
	tinkGrowPool = 0x20  // literal pool bytes; the last word is the vine's flag
	tinkGrowStr  = 0xbe8 // "GROW_UP_4GRID\0..ENG_LOOP1\0.."
	tinkGrowStrN = 28
)

// growCb is the placeholder callback for a Growth row of the vine with this flag;
// appendGrowCallback replaces it with the address of the vine routine.
func growCb(flag uint16) uint32 { return 0xC0DE0000 | uint32(flag) }

// appendGrowCallback adds a copy of the vine routine for one vine flag (the
// routine sets that flag when the vine has grown, which arms its climbing
// cells) and points the rows using growCb(flag) at it.
func appendGrowCallback(ov, ovl22 []byte, flag uint16, anim string) []byte {
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	src := ovl22[tinkGrowFn : tinkGrowFn+tinkGrowLen+tinkGrowPool]
	orig := ML.FieldBase + tinkGrowFn
	at := ML.FieldBase + uint32(len(ov))
	code := append([]byte(nil), src...)
	for i := 0; i < tinkGrowLen; i += 4 {
		w := le.Uint32(code[i:])
		if w&0x0E000000 != 0x0A000000 { // B / BL
			continue
		}
		off := int32(w<<8) >> 6
		tgt := uint32(int32(orig) + int32(i) + 8 + off)
		if tgt >= orig && tgt < orig+uint32(len(src)) {
			continue // branch inside the routine moves with it
		}
		noff := (int32(tgt) - int32(at+uint32(i)+8)) >> 2
		le.PutUint32(code[i:], w&0xFF000000|uint32(noff)&0xFFFFFF)
	}
	le.PutUint32(code[len(code)-4:], uint32(flag))
	ov = append(ov, code...)
	str := ML.FieldBase + uint32(len(ov))
	strs := append([]byte(nil), ovl22[tinkGrowStr:tinkGrowStr+tinkGrowStrN]...)
	if anim != "" && len(anim) < 16 { // e.g. GROW_DOWN_4GRID for a hanging vine
		copy(strs[:16], make([]byte, 16))
		copy(strs, anim)
	}
	ov = append(ov, strs...)
	strOrig := ML.FieldBase + tinkGrowStr
	for i := tinkGrowLen; i < len(code); i += 4 {
		p := int(at-ML.FieldBase) + i
		v := le.Uint32(ov[p:])
		if v >= strOrig && v < strOrig+tinkGrowStrN {
			le.PutUint32(ov[p:], str+(v-strOrig))
		}
	}
	for p := 0; p+4 <= int(at-ML.FieldBase); p += 4 {
		if le.Uint32(ov[p:]) == growCb(flag) {
			le.PutUint32(ov[p:], at)
		}
	}
	return ov
}

// vineCells returns the climbing cells for an up-vine whose wall faces south:
// bottom endpoint at (x, yb, zw+gap), ladder at zw, top endpoint at (x, yt, zw-gap).
// Original maps have vertical walls and gaps 0.5; generated terrain needs its
// wall made vertical (terrSpec.Warp), then the same gaps work. The climber must
// hang in free air all the way down and step off onto walkable squares. Endpoints only work once the vine's flag is set (attr 0x4000|flag).
func vineCells(x, yb, yt, zw, gapTop, gapBot float64, flag uint32) []areaCell {
	ep := (0x4000|flag)<<16 | 0x0201
	if flag == 0 {
		ep = 0x0201 // always climbable
	}
	cs := []areaCell{{x, yt, zw - gapTop, ep, 0x400000}}
	for y := yt - 0.5; y > yb; y-- {
		cs = append(cs, areaCell{x, y, zw, 0x202, 0})
	}
	return append(cs, areaCell{x, yb, zw + gapBot, ep, 0x400000})
}
