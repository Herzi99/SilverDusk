package main

// Building a new area on top of a free (test) area slot.
//
// Area overlays share one RAM slot (0x21ee1a0). Overlay 20 (a small cave room)
// is a clean template: no object scripts, only tables that the engine reads
// through getter functions:
//
//	events     getter literal at 288: 16-byte rows (type, id, flag, action, area, entrance), end u32 -1
//	cells      getter literal at 256: 20-byte rows (fx32 x, y, z, u32 kind 0x901, u32 id), end zero row
//	entrances  getter literal at 312: 32-byte rows (u32 nr, fx32 x, y, z, u32 dir, u32 camera, 0, 0), end nr 0xffff
//
// New tables are appended behind the template's bss and the literals point
// there; the overlay table entry then needs ramSize = len, bss = 0.

const (
	tmplOvl     = 20
	tmplBss     = 32
	litCells    = 256
	litEvents   = 288
	litEntrance = 312
)

type areaExit struct {
	ID        int
	Area, Ent int
	Cells     [][3]float64
}

type areaEntrance struct {
	Nr      int
	X, Y, Z float64
	Dir     uint32 // 0 south(+z), 0x4000 east, 0x8000 north, 0xc000 west
}

func fxw(b []byte, v float64) { le.PutUint32(b, uint32(int32(v*4096))) }

// buildAreaOverlay returns the decompressed overlay for a new area.
// camera: the area camera follows the player inside a box; a camera record is
// three vectors (maxX, maxY, minZ), (minX, minY, maxZ), (0, 0, 0).
type camBox struct{ MinX, MinY, MinZ, MaxX, MaxY, MaxZ float64 }

// areaEvent is a raw event row: psynergy targets (type 6 | psy<<8 | 0x10<<16;
// psy 1 Move, 3 Growth, 0xe Crush), touch rows (type 5) and so on.
type areaEvent struct {
	Type uint32
	ID   uint16
	// Flag: the row is active only while this flag is clear, or with
	// flagSet (0x4000) only while it is set; 0xffff: always. Flag 0 is
	// never set in the game, so 0 also means always.
	Flag   uint16
	Facing int16 // direction Matthew must face (-1: any)
	Action uint16
	Param  uint32 // area|entrance<<16, or a callback address
}

func psyRow(psy int, id, flag uint16, cb uint32) areaEvent {
	return areaEvent{Type: 6 | uint32(psy)<<8 | 0x10<<16, ID: id, Flag: flag, Facing: -1, Action: 2, Param: cb}
}

func buildAreaOverlay(tmpl []byte, exits []areaExit, ents []areaEntrance, cam camBox) []byte {
	return buildAreaOverlayEx(tmpl, exits, ents, cam, nil)
}

// areaCell is a raw trigger-cell row (20 bytes). Attr 0x201 with ID 0x1e000014
// marks the standing cells from which the original goma_gake_3 lets Move grab a pillar.
type areaCell struct {
	X, Y, Z  float64
	Attr, ID uint32
}

func buildAreaOverlayEx(tmpl []byte, exits []areaExit, ents []areaEntrance, cam camBox, extra []areaEvent, xcells ...areaCell) []byte {
	ov := append(append([]byte(nil), tmpl...), make([]byte, tmplBss)...)
	camAddr := ML.FieldBase + uint32(len(ov))
	cr := make([]byte, 36)
	fxw(cr[0:], cam.MaxX)
	fxw(cr[4:], cam.MaxY)
	fxw(cr[8:], cam.MinZ)
	fxw(cr[12:], cam.MinX)
	fxw(cr[16:], cam.MinY)
	fxw(cr[20:], cam.MaxZ)
	ov = append(ov, cr...)
	var ev, cells, en []byte
	for _, x := range exits {
		row := make([]byte, 16)
		le.PutUint32(row[0:], 9)
		le.PutUint32(row[4:], uint32(x.ID))
		le.PutUint16(row[8:], 0xffff)
		le.PutUint16(row[10:], 9)
		le.PutUint16(row[12:], uint16(x.Area))
		le.PutUint16(row[14:], uint16(x.Ent))
		ev = append(ev, row...)
		for _, c := range x.Cells {
			r := make([]byte, 20)
			fxw(r[0:], c[0])
			fxw(r[4:], c[1])
			fxw(r[8:], c[2])
			le.PutUint32(r[12:], 0x901)
			le.PutUint32(r[16:], uint32(x.ID))
			cells = append(cells, r...)
		}
	}
	for _, e := range extra {
		row := make([]byte, 16)
		le.PutUint32(row[0:], e.Type)
		le.PutUint16(row[4:], e.ID)
		le.PutUint16(row[6:], e.Flag)
		le.PutUint16(row[8:], uint16(e.Facing))
		le.PutUint16(row[10:], e.Action)
		le.PutUint32(row[12:], e.Param)
		ev = append(ev, row...)
	}
	ev = append(ev, 0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0)
	for _, c := range xcells {
		r := make([]byte, 20)
		fxw(r[0:], c.X)
		fxw(r[4:], c.Y)
		fxw(r[8:], c.Z)
		le.PutUint32(r[12:], c.Attr)
		le.PutUint32(r[16:], c.ID)
		cells = append(cells, r...)
	}
	cells = append(cells, make([]byte, 20)...)
	for _, e := range ents {
		r := make([]byte, 32)
		le.PutUint32(r[0:], uint32(e.Nr))
		fxw(r[4:], e.X)
		fxw(r[8:], e.Y)
		fxw(r[12:], e.Z)
		le.PutUint32(r[16:], e.Dir)
		le.PutUint32(r[20:], camAddr)
		en = append(en, r...)
	}
	term := make([]byte, 32)
	le.PutUint32(term, 0xffff)
	en = append(en, term...)
	put := func(lit int, data []byte) {
		addr := ML.FieldBase + uint32(len(ov))
		ov = append(ov, data...)
		le.PutUint32(ov[lit:], addr)
	}
	put(litEvents, ev)
	put(litCells, cells)
	put(litEntrance, en)
	return ov
}
