package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// fakeROM makes a tiny NDS image with Dark Dawn's game code: two overlays,
// a directory "a" with two files and a file in the root (no game data).
func fakeROM(t *testing.T) []byte {
	d := bytes.Repeat([]byte{0xFF}, 0x10000)
	copy(d[0xC:], "BO5P")
	put := func(off int, b []byte) { copy(d[off:], b) }
	arm9 := bytes.Repeat([]byte{0x11}, 0x100)
	put(0x4000, arm9)
	le.PutUint32(d[0x20:], 0x4000)
	le.PutUint32(d[0x2C:], 0x100)
	put(0x4200, bytes.Repeat([]byte{0x22}, 0x100))
	le.PutUint32(d[0x30:], 0x4200)
	le.PutUint32(d[0x3C:], 0x100)
	le.PutUint32(d[0x68:], 0)
	ovt := make([]byte, 64)
	for i := 0; i < 2; i++ {
		le.PutUint32(ovt[i*32:], uint32(i))
		le.PutUint32(ovt[i*32+4:], 0x2100000)
		le.PutUint32(ovt[i*32+8:], 0x40)
		le.PutUint32(ovt[i*32+24:], uint32(i))
	}
	put(0x4400, ovt)
	le.PutUint32(d[0x50:], 0x4400)
	le.PutUint32(d[0x54:], 64)
	fnt := buildFNT([]fntDir{
		{first: 4, entries: []fntEnt{{name: "r.bin"}, {name: "a", isDir: true, dir: 1}}},
		{parent: 0, first: 2, entries: []fntEnt{{name: "x.bin"}, {name: "y.bin"}}},
	})
	put(0x4600, fnt)
	le.PutUint32(d[0x40:], 0x4600)
	le.PutUint32(d[0x44:], uint32(len(fnt)))
	fat := make([]byte, 5*8)
	off := 0x5000
	for i := 0; i < 5; i++ {
		b := bytes.Repeat([]byte{byte(0x30 + i)}, 0x40+i*0x10)
		put(off, b)
		le.PutUint32(fat[i*8:], uint32(off))
		le.PutUint32(fat[i*8+4:], uint32(off+len(b)))
		off += 0x200
	}
	put(0x4800, fat)
	le.PutUint32(d[0x48:], 0x4800)
	le.PutUint32(d[0x4C:], uint32(len(fat)))
	le.PutUint32(d[0x80:], uint32(off))
	le.PutUint16(d[0x15E:], crc16(d[:0x15E]))
	return d
}

// fakeBuild changes the fake ROM the ways builds do: files replaced (in
// place and moved), new files in a new directory, a relocated directory
// with a new file, the arm9 moved, an overlay added and a row changed.
func fakeBuild(t *testing.T, base []byte) []byte {
	r, err := loadROMData(base, "")
	if err != nil {
		t.Fatal(err)
	}
	r.SetFile(2, bytes.Repeat([]byte{0x99}, 0x400))
	r.SetFile(4, []byte("short"))
	r.SetFile(0, bytes.Repeat([]byte{0x77}, 0x20))
	r.AddDir("sd_new", []addFile{{Name: "n1.bin", Data: []byte("new one")}, {Name: "n2.bin", Data: []byte("new two")}})
	r.RelocateDir("a", []addFile{{Name: "z.bin", Data: []byte("joins a")}})
	r.newArm9 = bytes.Repeat([]byte{0x12}, 0x180)
	r.addOverlay([]byte("overlay two"), 1)
	r.fixOvl(1, 0x80, 0x10, -1)
	return r.Build()
}

func TestExportFake(t *testing.T) {
	base := fakeROM(t)
	built := fakeBuild(t, base)
	x, err := MakeExport(base, built)
	if err != nil {
		t.Fatal(err)
	}
	m := x.Manifest
	if m.Arm9 == nil || !m.Arm9.Relocated || len(m.Overlays) != 2 || m.FileSystem.AddedFiles == 0 {
		t.Fatalf("manifest misses changes: arm9 %+v, overlays %d, added %d", m.Arm9, len(m.Overlays), m.FileSystem.AddedFiles)
	}
	if len(x.Conflicts) == 0 {
		t.Fatal("no conflict notes")
	}
	// through the zip and back
	z, err := x.ZipBytes()
	if err != nil {
		t.Fatal(err)
	}
	if z2, _ := x.ZipBytes(); !bytes.Equal(z, z2) {
		t.Fatal("the same export gives another zip")
	}
	y, err := ReadExportZip(z)
	if err != nil {
		t.Fatal(err)
	}
	out, rep, err := ApplyExport(base, y, ApplyOptions{WithMark: true})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, built) || !rep.Identical || !rep.BaseMatches {
		t.Fatalf("applied package differs from the build (identical %v)", rep.Identical)
	}
	// as a folder
	dir := t.TempDir()
	if err := x.WriteDir(dir); err != nil {
		t.Fatal(err)
	}
	y, err = ReadExport(dir)
	if err != nil {
		t.Fatal(err)
	}
	if out, _, err = ApplyExport(base, y, ApplyOptions{WithMark: true}); err != nil || !bytes.Equal(out, built) {
		t.Fatalf("from a folder: %v", err)
	}
	// a replaced file someone else changed: refused, unless forced
	mod := append([]byte(nil), base...)
	rb, _ := loadROMData(mod, "")
	s := le.Uint32(mod[rb.FatOff+4*8:])
	mod[s] ^= 0xFF
	le.PutUint16(mod[0x15E:], crc16(mod[:0x15E]))
	if _, rep, err = ApplyExport(mod, x, ApplyOptions{}); err == nil || len(rep.Mismatches) != 1 || !strings.Contains(rep.Mismatches[0], "r.bin") {
		t.Fatalf("a changed base file was not refused: %v %v", err, rep.Mismatches)
	}
	if out, rep, err = ApplyExport(mod, x, ApplyOptions{Force: true}); err != nil || rep.BaseMatches {
		t.Fatalf("--force: %v", err)
	}
	if !exportSameFiles(t, out, built) {
		t.Fatal("forced result differs from the build in its files")
	}
	// a damaged content file is found
	x.Content[m.Files[0].Content] = []byte("broken")
	if _, _, err = ApplyExport(base, x, ApplyOptions{}); err == nil {
		t.Fatal("a damaged package was applied")
	}
}

// exportSameFiles: both ROMs have the same files, arm9 and overlay table.
func exportSameFiles(t *testing.T, a, b []byte) bool {
	ra, err1 := loadROMData(a, "")
	rb, err2 := loadROMData(b, "")
	if err1 != nil || err2 != nil || ra.NumFiles != rb.NumFiles {
		return false
	}
	for fid := 0; fid < ra.NumFiles; fid++ {
		if !bytes.Equal(ra.File(fid), rb.File(fid)) || ra.Names[fid] != rb.Names[fid] {
			t.Logf("file %d (%s) differs", fid, ra.Names[fid])
			return false
		}
	}
	return bytes.Equal(romSection(a, 0x20, 0x2C), romSection(b, 0x20, 0x2C)) &&
		bytes.Equal(romSection(a, 0x50, 0x54), romSection(b, 0x50, 0x54))
}

// ROM=<EU or US ROM> go test -run ExportROM: the test project (a town of its
// own, a ruin and "open after the end") built, exported, applied onto the
// clean ROM: the result is the build byte for byte (with the marker; without
// it only the marker is missing). A base file changed by someone else is
// refused. EXPORT_OUT=<file> keeps the applied ROM (no marker) for a run in
// an emulator. ROM_US runs the same with the US ROM.
func TestExportROM(t *testing.T) {
	for _, env := range []string{"ROM", "ROM_US"} {
		p := os.Getenv(env)
		if p == "" {
			continue
		}
		t.Run(env, func(t *testing.T) { exportROMCase(t, p, os.Getenv("EXPORT_OUT"+strings.TrimPrefix(env, "ROM"))) })
	}
	if os.Getenv("ROM") == "" && os.Getenv("ROM_US") == "" {
		t.Skip("set ROM (and ROM_US) to clean Dark Dawn ROMs to run")
	}
}

func exportROMCase(t *testing.T, romPath, keep string) {
	clean, err := os.ReadFile(romPath)
	if err != nil {
		t.Fatal(err)
	}
	proj, err := os.ReadFile("testdata/export_projekt.json")
	if err != nil {
		t.Fatal(err)
	}
	built, err := BuildAll(clean, proj, func(string, ...any) {})
	if err != nil {
		t.Fatal(err)
	}
	x, err := MakeExport(clean, built)
	if err != nil {
		t.Fatal(err)
	}
	z, err := x.ZipBytes()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: %d files, %d KB package", x.Manifest.Base.GameCode, len(x.Manifest.Files), len(z)>>10)
	if x, err = ReadExportZip(z); err != nil {
		t.Fatal(err)
	}
	out, rep, err := ApplyExport(clean, x, ApplyOptions{WithMark: true})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, built) || !rep.Identical {
		t.Fatal("applied with the marker: not the build byte for byte")
	}
	out, _, err = ApplyExport(clean, x, ApplyOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, ok := sdMarkRead(out); ok {
		t.Fatal("marker written without being asked for")
	}
	ft := built[len(built)-sdFootLen:]
	mo, mn := int(le.Uint32(ft[8:])), int(le.Uint32(ft[12:]))
	for i := range out {
		if out[i] != built[i] && (i < mo || i >= mo+mn) && i < len(built)-sdFootLen {
			t.Fatalf("applied without the marker differs at %#x", i)
		}
	}
	if keep != "" {
		if err := os.WriteFile(keep, out, 0644); err != nil {
			t.Fatal(err)
		}
	}
	// someone else changed a text bank the package replaces
	var f ExportFile
	for _, g := range x.Manifest.Files {
		if g.Action == "replace" && strings.HasPrefix(g.Path, "data/msg/") {
			f = g
			break
		}
	}
	mod := append([]byte(nil), clean...)
	r, _ := loadROMData(mod, "")
	mod[le.Uint32(mod[r.FatOff+uint32(f.Fid)*8:])+4] ^= 0x5A
	if _, rep, err = ApplyExport(mod, x, ApplyOptions{}); err == nil || len(rep.Mismatches) != 1 {
		t.Fatalf("changed %s not refused: %v %v", f.Path, err, rep.Mismatches)
	}
	if out, _, err = ApplyExport(mod, x, ApplyOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	if !exportSameFiles(t, out, built) {
		t.Fatal("forced: files differ from the build")
	}
}
