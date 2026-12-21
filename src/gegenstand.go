package main

// Items of the story (Gegenstände): the game's items for the story
// builder's library, and new items the project makes from one of them.
//
// The game's item table lies in arm9 (278 rows of 28 bytes, arm9.go): u16
// id, u16 price, u16 icon, u8 kind, u8 flags (8: a key item, not sold or
// thrown away), …, u16 the ability used when the item is used (+0x0e). The
// icon is a file of data/icon/item_icon, counted 366 files before its file
// number (itemIconBase: King Uwon's letter, icon 1659, is
// letter_from_uou.bin, file 2025 of the EU ROM): 24 × 24 pixels, one
// byte each into the shared palette data/stdpalet.bin (0 is see-through),
// LZ compressed. A recoloured icon goes into the free row's own icon file. Names are kernel messages 181 + id, the plural 459 + id,
// the description 737 + id (msg_kernel.dat<lang>).
//
// Rows 269–272 are unused (only Japanese test names: a glossary, a Djinn
// book and two coins; no place of the game gives them); they are the slots
// for new items. A new item is a copy of its model's row with the slot as its
// id, its own names, and a recoloured copy of the model's icon.
//
// Letters: using an item in the field runs overlay 324 (EU 0x21fa340): after
// "… used …" it looks up the item's ability (bl 0x2005404, then ldrh
// [r0, #0xe]) and switches on it; King Uwon's letter (ability 463) shows
// field message 177 (0x10000b1, the message of msg_field.dat<lang>) with
// the paper sound (0x21facf4). The build puts a small routine behind the
// overlay in place of that lookup: for the project's letters it shows their
// own field message the same way, for every other item it does what the
// game did. The overlay's slot (EU 0x21fa340–0x21ff160, US 0x21fa1a0–
// 0x21fefc0, where the menu's overlays 315–318 start) has room for it.
//
// Scenes give items with the game's script command 0x56 (szene.go): the
// one the game's own scenes use ("Matthew erhält …" with the item held
// up).

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
)

const (
	kernelItemName   = 181
	kernelItemPlural = 459
	kernelItemDesc   = 737
	fieldMsgBase     = 0x1000000 // message ids of msg_field
)

// storyItemSlots: item rows the game does not use.
var storyItemSlots = []int{269, 270, 271, 272}

// Gegenstand is a new item of the project.
type Gegenstand struct {
	ID string `json:"id"`
	// Slot: the item's number in the game (one of storyItemSlots; 0: the
	// build gives the next free one)
	Slot int `json:"slot,omitempty"`
	// Basis: the item it is made from (its row and icon)
	Basis        int    `json:"basis"`
	Name         string `json:"name"`
	Beschreibung string `json:"beschreibung,omitempty"`
	// Farbe: how the icon is recoloured (hue in degrees, saturation and
	// lightness -100..100)
	Farbe *GegenstandFarbe `json:"farbe,omitempty"`
	// Art: "schluessel" (a key item: not sold, not thrown away), "brief"
	// (a key item that shows Brief when used) or "" (as the model)
	Art string `json:"art,omitempty"`
	// Brief: the letter's text; Stil its window ("brief" or "pergament")
	Brief string `json:"brief,omitempty"`
	Stil  string `json:"stil,omitempty"`
	Tr    trMap  `json:"tr,omitempty"`
}

type GegenstandFarbe struct {
	Ton   float64 `json:"ton"`
	Saett float64 `json:"saett"`
	Hell  float64 `json:"hell"`
	Wie   int     `json:"wie,omitempty"` // 0: shift; 1: colour all to the hue (tint)
}

// storyItemSlotsOf: the slots of the project's items (new ones get the
// next free slot).
func storyItemSlotsOf(items []Gegenstand) ([]int, error) {
	used := map[int]bool{}
	out := make([]int, len(items))
	for i, g := range items {
		if g.Slot != 0 {
			ok := false
			for _, s := range storyItemSlots {
				ok = ok || s == g.Slot
			}
			if !ok || used[g.Slot] {
				return nil, fmt.Errorf("Gegenstand %q: Platz %d ist nicht frei", g.Name, g.Slot)
			}
			used[g.Slot] = true
			out[i] = g.Slot
		}
	}
	for i := range items {
		if out[i] != 0 {
			continue
		}
		for _, s := range storyItemSlots {
			if !used[s] {
				out[i], used[s] = s, true
				break
			}
		}
		if out[i] == 0 {
			return nil, fmt.Errorf("zu viele neue Gegenstände: das Spiel hat nur %d freie Plätze", len(storyItemSlots))
		}
	}
	return out, nil
}

// itemPalette: the shared palette of the item icons.
func (r *ROM) itemPalette() ([]color.NRGBA, error) {
	fid, ok := r.ByName["data/stdpalet.bin"]
	if !ok {
		return nil, errors.New("Palette der Gegenstände nicht gefunden")
	}
	b := r.File(fid)
	if len(b) > 0 && b[0] == 0x40 {
		var err error
		if b, err = lz40Decode(b); err != nil {
			return nil, err
		}
	}
	pal := make([]color.NRGBA, 256)
	for i := 0; i < 256 && 2*i+1 < len(b); i++ {
		c := le.Uint16(b[2*i:])
		pal[i] = color.NRGBA{uint8(c&31) << 3, uint8(c>>5&31) << 3, uint8(c>>10&31) << 3, 255}
	}
	return pal, nil
}

// itemIconBase: the file number of icon 0 (found by Uwon's letter).
func (r *ROM) itemIconBase(a9 []byte, tab int) int {
	if fid, ok := r.ByName["data/icon/item_icon/letter_from_uou.bin"]; ok {
		return fid - int(le.Uint16(a9[tab+248*itemSize+4:]))
	}
	return 366
}

// itemIconPixels: an icon's pixels (palette indices) and its size.
func (r *ROM) itemIconPixels(fid int) ([]byte, int, error) {
	if fid <= 0 || fid >= r.NumFiles+len(r.added) {
		return nil, 0, errors.New("kein Bild")
	}
	b, err := lz40Decode(r.File(fid))
	if err != nil {
		return nil, 0, err
	}
	n := int(math.Sqrt(float64(len(b))))
	if n*n != len(b) || n == 0 {
		return nil, 0, errors.New("unbekanntes Bild")
	}
	return b, n, nil
}

// iconPNG: an icon as a PNG picture.
func iconPNG(pix []byte, n int, pal []color.NRGBA) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for i, v := range pix {
		if v != 0 {
			img.SetNRGBA(i%n, i/n, pal[v])
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func itemHSL(c color.NRGBA) (float64, float64, float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l := (mx + mn) / 2
	if mx == mn {
		return 0, 0, l
	}
	d := mx - mn
	s := d / (2 - mx - mn)
	if l <= 0.5 {
		s = d / (mx + mn)
	}
	var h float64
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6, s, l
}

func itemRGB(h, s, l float64) color.NRGBA {
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return color.NRGBA{v, v, v, 255}
	}
	q := l + s - l*s
	if l < 0.5 {
		q = l * (1 + s)
	}
	p := 2*l - q
	f := func(t float64) float64 {
		t -= math.Floor(t)
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	return color.NRGBA{uint8(math.Round(f(h+1.0/3) * 255)), uint8(math.Round(f(h) * 255)), uint8(math.Round(f(h-1.0/3) * 255)), 255}
}

// recolourIcon: the icon with its colours shifted, each mapped to the
// nearest colour of the shared palette (that is all an icon can show).
func recolourIcon(pix []byte, pal []color.NRGBA, f GegenstandFarbe) []byte {
	out := make([]byte, len(pix))
	memo := map[byte]byte{}
	for i, v := range pix {
		if v == 0 {
			continue
		}
		if m, ok := memo[v]; ok {
			out[i] = m
			continue
		}
		h, s, l := itemHSL(pal[v])
		if f.Wie == 1 {
			h = f.Ton / 360
			s = math.Max(s, 0.35)
		} else {
			h += f.Ton / 360
		}
		s = math.Max(0, math.Min(1, s*(1+f.Saett/100)))
		if f.Hell >= 0 {
			l += (1 - l) * f.Hell / 100
		} else {
			l += l * f.Hell / 100
		}
		c := itemRGB(h, s, math.Max(0, math.Min(1, l)))
		best, bd := v, math.Inf(1)
		for k := 1; k < len(pal); k++ {
			dr, dg, db := float64(c.R)-float64(pal[k].R), float64(c.G)-float64(pal[k].G), float64(c.B)-float64(pal[k].B)
			if d := dr*dr*0.3 + dg*dg*0.59 + db*db*0.11; d < bd {
				best, bd = byte(k), d
			}
		}
		memo[v] = best
		out[i] = best
	}
	return out
}

// GameItem is an item of the game for the builder's library.
type GameItem struct {
	ID    int               `json:"id"`
	Kind  int               `json:"kind"` // 0 an item, 1 weapon, 2–5 armour, …
	Key   bool              `json:"key"`  // a key item (flags 8)
	Price int               `json:"price"`
	Icon  string            `json:"icon"` // PNG
	Name  map[string]string `json:"name"` // by language code
	Desc  map[string]string `json:"desc"`
	Brief bool              `json:"brief,omitempty"` // a letter the game shows when used
	Frei  bool              `json:"frei,omitempty"`  // an unused row (a slot for new items)
}

// gameItemsData: all items of the game with their pictures and texts.
func gameItemsData(r *ROM) ([]GameItem, error) {
	a9, _, err := r.arm9Dec()
	if err != nil {
		return nil, err
	}
	var notes []string
	tab, _ := detectItems(a9, &notes)
	if tab < 0 {
		return nil, errors.New("Gegenstände nicht gefunden")
	}
	pal, err := r.itemPalette()
	if err != nil {
		return nil, err
	}
	texts := map[string][]string{}
	for _, l := range r.romLangs() {
		if !trLangOK(l.Code) {
			continue
		}
		if fid, ok := r.ByName[msgPath("kernel", l.ID)]; ok {
			if ss, err := msgStrings(r.File(fid)); err == nil {
				texts[l.Code] = ss
			}
		}
	}
	iconBase := r.itemIconBase(a9, tab)
	free := map[int]bool{}
	for _, s := range storyItemSlots {
		free[s] = true
	}
	var out []GameItem
	for i := 1; i < itemCount; i++ {
		b := a9[tab+i*itemSize:]
		it := GameItem{ID: i, Kind: int(b[6]), Key: b[7]&8 != 0, Price: int(le.Uint16(b[2:])), Name: map[string]string{}, Desc: map[string]string{}, Frei: free[i]}
		abil := le.Uint16(b[14:])
		it.Brief = abil == 463 || abil == 464
		if pix, n, err := r.itemIconPixels(iconBase + int(le.Uint16(b[4:]))); err == nil {
			it.Icon = "data:image/png;base64," + base64.StdEncoding.EncodeToString(iconPNG(pix, n, pal))
		}
		for code, ss := range texts {
			it.Name[code] = at(ss, kernelItemName+i)
			it.Desc[code] = strings.ReplaceAll(at(ss, kernelItemDesc+i), "\n", " ")
		}
		out = append(out, it)
	}
	return out, nil
}

// letterHook: where overlay 324 asks for the item's ability, and what the
// routine behind it needs (found by the game's own code, EU and US alike).
type letterHook struct {
	call  int    // file offset of "bl <item row>" after "mov r0, r7"
	row   uint32 // the item row routine
	show  uint32 // shows a letter message (r0 the menu, r1 the message)
	after uint32 // "cmp r4, #0" behind the switch
}

func findLetterHook(ov []byte, base uint32) (letterHook, error) {
	var h letterHook
	bl := func(o int) (uint32, bool) {
		w := le.Uint32(ov[o:])
		if w&0xff000000 != 0xeb000000 {
			return 0, false
		}
		return uint32(int32(base) + int32(o) + 8 + int32(w<<8)>>6), true
	}
	for o := 0; o+12 <= len(ov); o += 4 {
		if le.Uint32(ov[o:]) == 0xe1a00007 && le.Uint32(ov[o+8:]) == 0xe1d000be { // mov r0, r7; bl; ldrh r0, [r0, #0xe]
			if t, ok := bl(o + 4); ok && h.call == 0 {
				h.call, h.row = o+4, t
				for q := o + 12; q+4 <= len(ov) && q < o+0x200; q += 4 {
					if le.Uint32(ov[q:]) == 0xe3540000 { // cmp r4, #0
						h.after = base + uint32(q)
						break
					}
				}
			}
		}
	}
	// ldr r1, =0x10000b1 (Uwon's letter); mov r0, r8; bl show
	for o := 0; o+12 <= len(ov); o += 4 {
		w := le.Uint32(ov[o:])
		if w&0xfffff000 != 0xe59f1000 {
			continue
		}
		lit := o + 8 + int(w&0xfff)
		if lit+4 > len(ov) || le.Uint32(ov[lit:]) != fieldMsgBase|177 || le.Uint32(ov[o+4:]) != 0xe1a00008 {
			continue
		}
		if t, ok := bl(o + 8); ok {
			h.show = t
		}
	}
	if h.call == 0 || h.show == 0 || h.after == 0 {
		return h, errors.New("Briefe: die Stelle im Spiel wurde nicht gefunden")
	}
	return h, nil
}

// letterOverlay: overlay 324 with the routine for the project's letters
// (item id -> field message id).
func letterOverlay(ov []byte, base, end uint32, letters [][2]uint32) ([]byte, error) {
	h, err := findLetterHook(ov, base)
	if err != nil {
		return nil, err
	}
	out := append([]byte(nil), ov...)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	tab := base + uint32(len(out))
	for _, l := range letters {
		var w [8]byte
		le.PutUint32(w[0:], l[0])
		le.PutUint32(w[4:], l[1])
		out = append(out, w[:]...)
	}
	out = append(out, make([]byte, 8)...)
	a := &armAsm{base: base + uint32(len(out))}
	a.ldr(1, tab)
	loop := len(a.code)
	a.w(0xE4912008) // ldr r2, [r1], #8
	a.w(0xE3520000) // cmp r2, #0
	orig := a.branch(condEQ)
	a.w(0xE1520000) // cmp r2, r0
	a.branchBack(condNE, loop)
	a.w(0xE5111004) // ldr r1, [r1, #-4]
	a.w(0xE1A00008) // mov r0, r8
	a.bl(h.show)
	a.w(0xE3A04000) // mov r4, #0 (the letter was shown)
	a.ldr(12, h.after)
	a.w(0xE12FFF1C) // bx r12
	a.here(orig)
	a.ldr(12, h.row)
	a.w(0xE12FFF1C) // bx r12: the game's lookup, back to the call's lr
	code, err := a.bytes()
	if err != nil {
		return nil, err
	}
	stub := a.base
	out = append(out, code...)
	if base+uint32(len(out)) > end {
		return nil, errors.New("Briefe: zu viele für den Platz im Spiel")
	}
	off := int32(stub) - int32(base+uint32(h.call)) - 8
	le.PutUint32(out[h.call:], 0xEB000000|uint32(off>>2)&0xffffff)
	return out, nil
}

// letterOverlayEnd: where the next overlays behind overlay 324 begin (the
// menu's 315–318: EU 0x21ff160, US 0x21fefc0), the end of the room the
// letters' routine has.
func (r *ROM) letterOverlayEnd() uint32 {
	base := r.ovlRAM(letterOverlayID)
	end := uint32(0)
	n := int(le.Uint32(r.Data[0x54:]) / 32)
	for id := 0; id < n; id++ {
		if a := r.ovlRAM(id); a > base && (end == 0 || a < end) {
			end = a
		}
	}
	return end
}

// letterOverlayID: the overlay that uses items in the field.
const letterOverlayID = 324

// buildStoryItems writes the project's new items: rows, icons, names and
// the letters' texts and routine.
func (r *ROM) buildStoryItems(items []Gegenstand, logf func(string, ...any)) error {
	if len(items) == 0 {
		return nil
	}
	slots, err := storyItemSlotsOf(items)
	if err != nil {
		return err
	}
	a9, _, err := r.arm9Dec()
	if err != nil {
		return err
	}
	var notes []string
	tab, _ := detectItems(a9, &notes)
	if tab < 0 {
		return errors.New("Gegenstände nicht gefunden")
	}
	pal, err := r.itemPalette()
	if err != nil {
		return err
	}
	iconBase := r.itemIconBase(a9, tab)
	for i, g := range items {
		if g.Basis <= 0 || g.Basis >= itemCount {
			return fmt.Errorf("Gegenstand %q: kein Vorbild", g.Name)
		}
		src := a9[tab+g.Basis*itemSize : tab+(g.Basis+1)*itemSize]
		row := a9[tab+slots[i]*itemSize : tab+(slots[i]+1)*itemSize]
		ownIcon := int(le.Uint16(row[4:])) // the unused row's own icon
		copy(row, src)
		le.PutUint16(row[0:], uint16(slots[i]))
		if g.Art == "brief" || g.Art == "schluessel" {
			row[7] |= 8
			le.PutUint16(row[2:], 0)
		}
		if g.Art == "brief" {
			le.PutUint16(row[14:], 463) // as Uwon's letter (the routine shows the own text)
		}
		if g.Farbe != nil && (g.Farbe.Ton != 0 || g.Farbe.Saett != 0 || g.Farbe.Hell != 0 || g.Farbe.Wie != 0) {
			pix, _, err := r.itemIconPixels(iconBase + int(le.Uint16(src[4:])))
			if err != nil {
				return fmt.Errorf("Gegenstand %q: %v", g.Name, err)
			}
			data := lz40Encode(recolourIcon(pix, pal, *g.Farbe))
			if iconShared(a9[tab:], ownIcon, slots[i]) {
				return fmt.Errorf("Gegenstand %q: das Bild des freien Platzes %d wird noch gebraucht", g.Name, slots[i])
			}
			// the unused row's own icon file takes the picture: the game
			// shows icons only from the files of data/icon/item_icon (a
			// file added elsewhere draws garbage)
			r.SetFile(iconBase+ownIcon, data)
			le.PutUint16(row[4:], uint16(ownIcon))
		}
	}
	// names and descriptions in every language
	for lang := 0; lang < 8; lang++ {
		fid, ok := r.ByName[textFileName("data/msg/msg_kernel.dat", lang)]
		if !ok {
			continue
		}
		t, err := parseMsg(r.File(fid))
		if err != nil {
			return err
		}
		strs := t.texts()
		code := r.fileLangCode(lang)
		set := func(i int, s string) {
			if i < len(strs) {
				v := s
				strs[i] = &v
			}
		}
		for i, g := range items {
			name := r.lt(g.Name, g.Tr["name"]).in(code)
			desc := r.lt(g.Beschreibung, g.Tr["beschreibung"]).in(code)
			set(kernelItemName+slots[i], name)
			set(kernelItemPlural+slots[i], name)
			set(kernelItemDesc+slots[i], wrapItemDesc(desc))
		}
		d, err := msgRebuild(r.File(fid), strs)
		if err != nil {
			return err
		}
		r.SetFile(fid, d)
	}
	// letters: field messages and the routine that shows them
	var letters [][2]uint32
	const field = "data/msg/msg_field.dat"
	for i, g := range items {
		if g.Art != "brief" {
			continue
		}
		if strings.TrimSpace(g.Brief) == "" {
			return fmt.Errorf("Brief %q ohne Text", g.Name)
		}
		base, err := r.textBase(field)
		if err != nil {
			return err
		}
		if r.areaTexts == nil {
			r.areaTexts = map[string][]langText{}
		}
		n := base + len(r.areaTexts[field])
		style := "="
		if g.Stil == "pergament" {
			style = "9"
		}
		lt := langText{}
		for k, v := range r.lt(g.Brief, g.Tr["brief"]).wrapped() {
			lt[k] = "{F015}" + style + strings.TrimSuffix(v, "{F002}") + "{F002}"
		}
		r.areaTexts[field] = append(r.areaTexts[field], lt)
		letters = append(letters, [2]uint32{uint32(slots[i]), fieldMsgBase | uint32(n)})
	}
	if len(letters) > 0 {
		ov, err := r.overlay(letterOverlayID)
		if err != nil {
			return err
		}
		base := r.ovlRAM(letterOverlayID)
		nov, err := letterOverlay(ov, base, r.letterOverlayEnd(), letters)
		if err != nil {
			return err
		}
		r.SetFile(r.OvlFid[letterOverlayID], lz40Encode(nov))
		r.fixOvl(letterOverlayID, uint32(len(nov)), 0, -1)
	}
	logf("Gegenstände: %d neue (%d Briefe)", len(items), len(letters))
	return nil
}

// wrapItemDesc: an item's description in the item menu (one line in the
// game's own; longer ones go on a second line).
func wrapItemDesc(s string) string { return strings.TrimSpace(s) }

// ovlRAM: an overlay's load address.
func (r *ROM) ovlRAM(id int) uint32 {
	ovtOff := le.Uint32(r.Data[0x50:])
	return le.Uint32(r.Data[ovtOff+uint32(32*id)+4:])
}

// resolveItems gives every scene step with one of the project's own items
// that item's number in the game.
func (pr *Projekt) resolveItems() error {
	slots, err := storyItemSlotsOf(pr.Gegenstaende)
	if err != nil {
		return err
	}
	byID := map[string]int{}
	for i, g := range pr.Gegenstaende {
		byID[g.ID] = slots[i]
	}
	fix := func(steps []SzeneSchritt) error {
		for k := range steps {
			if id := steps[k].GegenstandNeu; id != "" {
				n, ok := byID[id]
				if !ok {
					return fmt.Errorf("Szene: den Gegenstand %q gibt es nicht mehr", id)
				}
				steps[k].Gegenstand = n
			}
		}
		return nil
	}
	var all [][]SzeneSchritt
	for i := range pr.Story {
		all = append(all, pr.Story[i].Szene)
	}
	for i := range pr.Staedte {
		for k := range pr.Staedte[i].Figuren {
			all = append(all, pr.Staedte[i].Figuren[k].Szene)
		}
		for k := range pr.Staedte[i].Ausloeser {
			all = append(all, pr.Staedte[i].Ausloeser[k].Szene)
		}
	}
	for i := range pr.DDOrte {
		o := &pr.DDOrte[i]
		all = append(all, o.Szene)
		for k := range o.Figuren {
			all = append(all, o.Figuren[k].Szene)
		}
		for k := range o.Ausloeser {
			all = append(all, o.Ausloeser[k].Szene)
		}
	}
	for _, st := range all {
		if err := fix(st); err != nil {
			return err
		}
	}
	return nil
}

// iconShared: whether another item row than slot uses the icon file fid.
func iconShared(tab []byte, fid, slot int) bool {
	for i := 1; i < itemCount; i++ {
		if i != slot && int(le.Uint16(tab[i*itemSize+4:])) == fid {
			for _, s := range storyItemSlots {
				if s == i {
					goto next
				}
			}
			return true
		}
	next:
	}
	return false
}
