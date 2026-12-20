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
	"fmt"
)

// shopScriptFirst: the first script number used for shops (an ARM immediate)
const shopScriptFirst = 0xa0

// shopCount: the game's shops (ids 0..35; the stock lists are in overlay 332)
const shopCount = 36

// townShop: a person's script: a shop (0x52), an inn (0x53, as the game's
// inns: 0x53 (0, inn, keeper)) or a healer (0x54 (0, healer)), found in the
// game's own scripts (Kaocho, Hafen von Rago and the inns of Ayuthay,
// Belinsk, Kolima, Harin and Tonfan)
type townShop struct {
	Kind       byte // 0 shop, 1 inn, 2 healer
	Shop, Char int
}

// gameInns: the inn numbers the game's inns use (0x53's first argument)
var gameInns = map[int]bool{4: true, 5: true, 7: true, 9: true, 0xb: true, 0xc: true, 0xe: true}

// ownShop: the shop number the game leaves unused (no goods, no town);
// a mod's own goods go there
const ownShop = 21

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
	switch s.Kind {
	case 1:
		cmd(0x53, 0, uint32(s.Shop), uint32(s.Char))
	case 2:
		cmd(0x54, 0, uint32(s.Char))
	default:
		cmd(0x52, 0, uint32(s.Shop), uint32(s.Char), 0, 1)
	}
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
		if s.Kind == 0 && (s.Shop < 0 || s.Shop >= shopCount) {
			return nil, errors.New("unknown shop")
		}
		if s.Kind == 1 && !gameInns[s.Shop] {
			return nil, errors.New("unknown inn")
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

// stockOvl: the overlay with the shops' goods: one 66-byte record per shop,
// 24 goods, 8 rare goods (after selling), u16 kind (1 items, 2 weapons,
// 3 armour, 4 weapons and armour); found by shop 0's goods
const stockOvl = 332

func stockTable(ov []byte) (int, error) {
	first := []byte{1, 0, 0x13, 0, 0x2d, 0, 0x37, 0, 0x45, 0}
	for o := 0; o+66*shopCount <= len(ov); o += 2 {
		if string(ov[o:o+len(first)]) != string(first) {
			continue
		}
		own := ov[o+66*ownShop:]
		empty := true
		for k := 0; k < 64; k++ {
			if own[k] != 0 {
				empty = false
			}
		}
		if empty {
			return o, nil
		}
	}
	return 0, errors.New("the shops' goods were not found")
}

// ownShops: how many shops with a mod's own goods there can be: the
// unused shop 21, then shops 36.. in a longer copy of the table at the end of
// the stock overlay (its three references moved there)
const ownShops = 20

// ownShopID: the k-th own shop
func ownShopID(k int) int {
	if k == 0 {
		return ownShop
	}
	return shopCount + k - 1
}

// setOwnGoods writes the mod's own goods lists (each up to 24 items): the
// first into the unused shop, the others into new shops behind the table.
func (r *ROM) setOwnGoods(lists [][]int) error {
	if len(lists) == 0 {
		return nil
	}
	if len(lists) > ownShops {
		return fmt.Errorf("at most %d shops with own goods", ownShops)
	}
	ov, err := r.overlay(stockOvl)
	if err != nil {
		return err
	}
	base, err := stockTable(ov)
	if err != nil {
		return err
	}
	ovt := le.Uint32(r.Data[0x50:])
	ram := le.Uint32(r.Data[ovt+32*stockOvl+4:])
	old := ram + uint32(base)
	if len(lists) > 1 { // a longer copy of the table at the end
		for len(ov)%4 != 0 {
			ov = append(ov, 0)
		}
		nb := len(ov)
		ov = append(ov, ov[base:base+66*shopCount]...)
		ov = append(ov, make([]byte, 66*(len(lists)-1))...)
		for len(ov)%32 != 0 {
			ov = append(ov, 0)
		}
		moved := 0
		for o := 0; o+4 <= nb; o += 4 {
			v := le.Uint32(ov[o:])
			if v >= old && v < old+66 { // the table, or a field of its first record
				le.PutUint32(ov[o:], v-old+ram+uint32(nb))
				moved++
			}
		}
		if moved == 0 {
			return errors.New("the shops' goods: references not found")
		}
		base = nb
	}
	for k, goods := range lists {
		if len(goods) == 0 || len(goods) > 24 {
			return errors.New("a shop holds 1 to 24 goods")
		}
		rec := ov[base+66*ownShopID(k) : base+66*ownShopID(k)+66]
		for i := range rec {
			rec[i] = 0
		}
		kinds := map[int]bool{}
		for i, g := range goods {
			if g <= 0 || g > 0x1ff {
				return errors.New("unknown item in the own goods")
			}
			le.PutUint16(rec[2*i:], uint16(g))
			kinds[goodKind(g)] = true
		}
		kind := 1
		switch {
		case kinds[2] && kinds[3]:
			kind = 4
		case kinds[2] && !kinds[1]:
			kind = 2
		case kinds[3] && !kinds[1]:
			kind = 3
		}
		le.PutUint16(rec[64:], uint16(kind))
	}
	return r.setOverlay(stockOvl, ov)
}

// goodKind: 2 weapon, 3 armour, 1 item, by the item number as the game's
// shops list them (weapons up to 0x65, armour up to 0xcd)
func goodKind(id int) int {
	switch {
	case id < 0x66:
		return 2
	case id < 0xce:
		return 3
	}
	return 1
}
