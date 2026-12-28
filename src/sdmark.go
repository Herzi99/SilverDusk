package main

// A ROM built by the Silver Dusk builder carries a small block in the free
// space at its end: the SHA-1 of the ROM it was built from and, unless the
// project says otherwise, the project itself (gzip). With it the builder
// recognises its own ROMs, reopens their project and finds the right base
// ROM to build from again. Only project data goes in, nothing from the game.

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"strings"
)

const (
	sdBlockMagic = "SILVERDUSK-BLOCK"
	sdFootMagic  = "SDFOOT01"
	sdFootLen    = 32
)

// sdMarkWrite puts the block into rom (in place). It fails when the free
// space after the used part of the ROM is too small.
func sdMarkWrite(rom []byte, baseSHA string, proj []byte) error {
	var gz bytes.Buffer
	if len(proj) > 0 {
		w, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
		w.Write(proj)
		w.Close()
	}
	blk := []byte(sdBlockMagic)
	sha := make([]byte, 40)
	copy(sha, baseSHA)
	blk = append(blk, sha...)
	n := make([]byte, 4)
	le.PutUint32(n, uint32(gz.Len()))
	blk = append(blk, n...)
	blk = append(blk, gz.Bytes()...)
	return sdMarkWriteBlock(rom, blk)
}

// sdMarkWriteBlock puts a finished block (as sdMarkBlock reads it) into rom.
func sdMarkWriteBlock(rom []byte, blk []byte) error {
	end := len(rom) - sdFootLen
	off := (end - len(blk)) &^ 15
	used := int(le.Uint32(rom[0x80:]))
	if off < used || off < 0 {
		return errors.New("kein Platz am Ende der ROM")
	}
	for _, b := range rom[off:] { // only padding may be overwritten
		if b != 0xff && b != 0 {
			return errors.New("das Ende der ROM ist belegt")
		}
	}
	copy(rom[off:], blk)
	ft := rom[end:]
	copy(ft, sdFootMagic)
	le.PutUint32(ft[8:], uint32(off))
	le.PutUint32(ft[12:], uint32(len(blk)))
	return nil
}

// sdMarkRead reads the block of a Silver Dusk ROM.
func sdMarkRead(rom []byte) (baseSHA string, proj []byte, ok bool) {
	if len(rom) < 0x200+sdFootLen {
		return "", nil, false
	}
	ft := rom[len(rom)-sdFootLen:]
	if string(ft[:8]) != sdFootMagic {
		return "", nil, false
	}
	off, n := int(le.Uint32(ft[8:])), int(le.Uint32(ft[12:]))
	if off < 0 || n < 60 || off+n > len(rom)-sdFootLen {
		return "", nil, false
	}
	b := rom[off : off+n]
	if string(b[:16]) != sdBlockMagic {
		return "", nil, false
	}
	baseSHA = strings.TrimRight(string(b[16:56]), "\x00")
	gl := int(le.Uint32(b[56:]))
	if gl > 0 && 60+gl <= n {
		if r, err := gzip.NewReader(bytes.NewReader(b[60 : 60+gl])); err == nil {
			proj, _ = io.ReadAll(r)
		}
	}
	return baseSHA, proj, true
}

// romBase checks that b can be built on: Golden Sun Dark Dawn (EU or US),
// clean or changed by another tool, but not a ROM built by this builder.
func romBase(b []byte) (region string, clean bool, err error) {
	switch sha1Hex(b) {
	case cleanEUSHA1:
		return "EU", true, nil
	case cleanUSSHA1:
		return "US", true, nil
	}
	if len(b) < 0x200 {
		return "", false, errors.New("Das ist keine ROM von Golden Sun: Dark Dawn")
	}
	switch string(b[0x0c:0x10]) {
	case "BO5P":
		region = "EU"
	case "BO5E":
		region = "US"
	default:
		return "", false, errors.New("Das ist keine ROM von Golden Sun: Dark Dawn (Europa oder USA/Australien)")
	}
	if _, _, ok := sdMarkRead(b); ok {
		return region, false, errors.New("Diese ROM wurde schon mit dem Baukasten gebaut. Zum Bauen brauchst du die ROM, aus der sie entstanden ist (meist die unveränderte Sicherung)")
	}
	// built by a version of the builder before the mark existed: Kalay's
	// world map model is in it. Building on it again doubles every base
	// change (the world map's place table no longer fits and new places
	// cannot be entered).
	if bytes.Contains(b, []byte("kalay")) {
		return region, false, errors.New("Diese ROM wurde schon mit einer älteren Version des Baukastens gebaut. Darauf noch einmal zu bauen macht das Spiel kaputt (zum Beispiel kommt man nicht mehr in neue Städte). Nimm die unveränderte Sicherung deiner Spielkarte")
	}
	return region, false, nil
}

// sdMarkBlock returns the block of a Silver Dusk ROM as it lies in the ROM
// (nil when there is none), for a file package (export.go).
func sdMarkBlock(rom []byte) []byte {
	if _, _, ok := sdMarkRead(rom); !ok {
		return nil
	}
	ft := rom[len(rom)-sdFootLen:]
	off, n := int(le.Uint32(ft[8:])), int(le.Uint32(ft[12:]))
	return append([]byte(nil), rom[off:off+n]...)
}
