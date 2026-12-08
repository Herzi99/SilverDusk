package main

// Map building on both releases (USA BO5E, Europe BO5P). The field data is
// the same; the program is not: field overlays load at another address, the
// area table and ovl0's map file tables sit elsewhere and the file numbers
// of mapdata differ. Every position is found by its structure and checked,
// so a ROM that does not match is refused instead of being broken.

import (
	"errors"
	"fmt"
	"strings"
)

type mapLayout struct {
	Code      string
	FieldBase uint32         // RAM address of field overlays (overlay 20)
	AreaTab   int            // area table in the decompressed arm9 (464 rows of 12 bytes)
	MapTabs   map[string]int // ovl0 tables: map number -> file id - fidBase
	Ov0Base   uint32         // RAM address of overlay 0
}

const (
	areaRows        = 464
	mapCount        = 445
	ov3Space        = 0x9720 // overlay 3 and its tables must end before FieldBase + this
	tmplCamAOff     = 0x3c4  // camera zone records inside template overlay 20
	tmplCamBOff     = 0x3a0
	mapFileFidBase  = 366 // = number of overlays: file ids before are overlays
	mapTabOrderSize = mapCount * 4
)

var mapTabOrder = []string{".col", ".nbb", ".inst", ".nsbtx", ".nsbca", ".nsbma", ".nsbmd", ".nsbta", ".nsbtp", ".nsbva"}

// ML is the layout of the ROM being built (set by useMapLayout).
var ML = mapLayout{
	Code: "BO5P", FieldBase: 0x21ee1a0, AreaTab: 433656, Ov0Base: 0x210a280,
	MapTabs: map[string]int{".col": 842636, ".nbb": 844416, ".inst": 846196, ".nsbtx": 847976,
		".nsbca": 849756, ".nsbma": 851536, ".nsbmd": 853316, ".nsbta": 855096,
		".nsbtp": 856876, ".nsbva": 858656},
}

func useMapLayout(r *ROM) error {
	l, err := detectMapLayout(r)
	if err != nil {
		return err
	}
	ML = l
	return nil
}

func ovlEntry(r *ROM, id int) []byte {
	o, n := le.Uint32(r.Data[0x50:]), le.Uint32(r.Data[0x54:])
	if uint32(id*32+32) > n {
		return nil
	}
	return r.Data[o+uint32(id*32) : o+uint32(id*32+32)]
}

func detectMapLayout(r *ROM) (mapLayout, error) {
	l := mapLayout{Code: r.Code, MapTabs: map[string]int{}}
	if !strings.HasPrefix(r.Code, "BO5") || r.Code == "BO5J" {
		return l, fmt.Errorf("ROM %q wird nicht unterstützt (nur Golden Sun: Dark Dawn USA oder Europa)", r.Code)
	}
	e20, e0 := ovlEntry(r, tmplOvl), ovlEntry(r, 0)
	if e20 == nil || e0 == nil {
		return l, errors.New("Overlay-Tabelle unvollständig")
	}
	l.FieldBase = le.Uint32(e20[4:])
	l.Ov0Base = le.Uint32(e0[4:])
	if e3 := ovlEntry(r, 3); e3 == nil || le.Uint32(e3[4:]) != l.FieldBase {
		return l, errors.New("Weltkarten-Overlay lädt nicht an der Feldadresse")
	}
	// area table: 464 rows (u32 overlay, u16 msg, u16 map, u16 group, u16 mode);
	// row 3 is the world map (overlay 3, map 0)
	a9, _, err := r.arm9Dec()
	if err != nil {
		return l, err
	}
	nOvl := int(le.Uint32(r.Data[0x54:]) / 32)
	rowOK := func(p int) bool {
		ov := le.Uint32(a9[p:])
		m := int(le.Uint16(a9[p+6:]))
		return ov < uint32(nOvl) && (m < mapCount || m == 9999) && le.Uint16(a9[p+8:]) < 200 && le.Uint16(a9[p+10:]) <= 8
	}
	var hits []int
	for p := 0; p+areaRows*12 <= len(a9); p += 4 {
		if le.Uint32(a9[p+36:]) != 3 || le.Uint16(a9[p+42:]) != 0 {
			continue
		}
		ok := true
		for i := 0; i < areaRows && ok; i++ {
			ok = rowOK(p + 12*i)
		}
		if ok {
			hits = append(hits, p)
		}
	}
	if len(hits) != 1 {
		return l, fmt.Errorf("Gebietstabelle nicht eindeutig gefunden (%d Treffer)", len(hits))
	}
	l.AreaTab = hits[0]
	// ovl0 map file tables: ten tables of 445 words back to back, each entry
	// is 0 or the id (minus 366) of a file with the table's extension
	ov0, err := r.overlay(0)
	if err != nil {
		return l, err
	}
	tabOK := func(p int, ext string, need int) bool {
		n := 0
		for i := 0; i < mapCount; i++ {
			v := int(int32(le.Uint32(ov0[p+4*i:])))
			if v == 0 {
				continue
			}
			name := r.Names[v+mapFileFidBase]
			if !strings.HasPrefix(name, "mapdata/flmap/") || !strings.HasSuffix(name, ext) {
				return false
			}
			n++
		}
		return n >= need
	}
	var th []int
	for p := 0; p+len(mapTabOrder)*mapTabOrderSize <= len(ov0); p += 4 {
		if !tabOK(p, ".col", 400) {
			continue
		}
		ok := true
		for k, ext := range mapTabOrder[1:] {
			if !tabOK(p+(k+1)*mapTabOrderSize, ext, 0) {
				ok = false
				break
			}
		}
		// anchor: the map numbers in the area rows of the test areas 459
		// (sudo_test) and 463 (sato_test) must name those folders
		for _, a := range [][2]any{{459, "sudo_test"}, {463, "sato_test"}} {
			m := int(le.Uint16(a9[l.AreaTab+12*a[0].(int)+6:]))
			v := int(int32(le.Uint32(ov0[p+4*m:])))
			f := a[1].(string)
			if r.Names[v+mapFileFidBase] != "mapdata/flmap/"+f+"/"+f+".col" {
				ok = false
			}
		}
		if ok {
			th = append(th, p)
		}
	}
	if len(th) != 1 {
		return l, fmt.Errorf("Karten-Dateitabellen nicht eindeutig gefunden (%d Treffer)", len(th))
	}
	for k, ext := range mapTabOrder {
		l.MapTabs[ext] = th[0] + k*mapTabOrderSize
	}
	return l, nil
}
