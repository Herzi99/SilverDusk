package main

// Shops in built towns: a person with a shop (PlanFigur.Laden) gets a talk row
// with action 3 (overlay script number), and the town overlay a script getter
// (function table slot 11) that returns a small script for each such person:
//
//	0x52 (0, shop, character, 0, 1)  open shop number shop (0..35) with that merchant
//	0xffffffff                  end
//
// Script commands are 32 bytes (u32 opcode, seven u32 arguments), as in
// Harapa's shops (overlay 58); the shop brings its own greeting (Harapa's
// scripts start with 0x49 (0, 0, 0xb), which is not a message). The
// template's own getter stays behind ours.

import (
	"errors"
)

// shopScriptFirst: the first script number used for shops (an ARM immediate)
const shopScriptFirst = 0xa0

// shopCount: the game's shops (ids 0..35; the stock lists are in overlay 332)
const shopCount = 36

type townShop struct{ Shop, Char int }

// tmplSlot11: file offset of the script getter in the template overlay's
// function table (table at 0x3f0)
const tmplSlot11 = 0x3f0 + 11*4

func shopScript(s townShop) []byte {
	var b []byte
	cmd := func(op uint32, args ...uint32) {
		c := make([]byte, 32)
		le.PutUint32(c, op)
		for i, a := range args {
			le.PutUint32(c[4+4*i:], a)
		}
		b = append(b, c...)
	}
	cmd(0x52, 0, uint32(s.Shop), uint32(s.Char), 0, 1)
	cmd(0xffffffff)
	return b
}

// appendShops adds the scripts and a new script getter behind the overlay.
func appendShops(ov []byte, shops []townShop) ([]byte, error) {
	if len(shops) == 0 {
		return ov, nil
	}
	if len(shops) > 0xff-shopScriptFirst {
		return nil, errors.New("too many shops in one town")
	}
	for len(ov)%4 != 0 {
		ov = append(ov, 0)
	}
	orig := le.Uint32(ov[tmplSlot11:])
	if orig < ML.FieldBase || orig >= ML.FieldBase+0x1000 {
		return nil, errors.New("area template: script getter not found")
	}
	addrs := make([]uint32, len(shops))
	for i, s := range shops {
		if s.Shop < 0 || s.Shop >= shopCount {
			return nil, errors.New("unknown shop")
		}
		addrs[i] = ML.FieldBase + uint32(len(ov))
		ov = append(ov, shopScript(s)...)
	}
	a := &armAsm{base: ML.FieldBase + uint32(len(ov))}
	for i := range shops {
		a.w(0xE3510000 | uint32(shopScriptFirst+i)) // cmp r1, #n
		j := a.branch(condNE)
		a.ldr(0, addrs[i])
		a.w(0xE12FFF1E) // bx lr
		a.here(j)
	}
	a.ldr(12, orig)
	a.w(0xE12FFF1C) // bx r12
	c, err := a.bytes()
	if err != nil {
		return nil, err
	}
	le.PutUint32(ov[tmplSlot11:], a.base)
	return append(ov, c...), nil
}
