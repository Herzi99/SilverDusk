package main

// A mod as a file package (docs/EXPORT.md): instead of an xdelta against the
// clean ROM, the list of the ROM's files the mod replaces or adds, with their
// new contents, the arm9, the overlay table rows and the directories of the
// file name table it changes. Another patcher (a randomiser that patches a
// fresh ROM for every seed, for example) can drop these onto a fresh ROM
// before it makes its own changes, which an xdelta cannot be stacked under.
//
// The package is made by comparing the ROM the mod was built from with the
// built ROM, file by file, so it holds exactly what the build changed, of
// whatever kind. applyExport puts it onto a ROM the same way the builder
// writes its own (ROM.Build): onto the clean ROM it gives the very same
// bytes as the builder.
//
// A package holds game data (the changed files are the game's files, changed
// by the mod), made from the user's own ROM: it is the user's output and is
// passed on only as mods are, never in this repository.

import (
	"archive/zip"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// silverDuskVersion: the version the program was built as (build.sh sets it).
var silverDuskVersion = "dev"

const (
	exportFormat        = "silverdusk-export"
	exportFormatVersion = 1
	exportExt           = ".sdexport"
)

// Export is a file package: the manifest, the conflict notes and the
// contents (by their path inside the package).
type Export struct {
	Manifest  ExportManifest
	Conflicts []ExportConflict
	Content   map[string][]byte
}

type ExportManifest struct {
	Format        string `json:"format"`
	FormatVersion int    `json:"formatVersion"`
	SilverDusk    struct {
		Version       string `json:"version"`
		BuildRevision int    `json:"buildRevision"`
	} `json:"silverDusk"`
	Base       ExportBase         `json:"base"`
	Result     ExportResult       `json:"result"`
	Files      []ExportFile       `json:"files"`
	Arm9       *ExportArm9        `json:"arm9,omitempty"`
	Overlays   []ExportOvlEntry   `json:"overlayTable,omitempty"`
	FileSystem ExportFS           `json:"fileSystem"`
	Header     []ExportHeaderNote `json:"header"`
	Marker     *ExportMarker      `json:"marker,omitempty"`
}

// ExportBase: the ROM the mod was built from.
type ExportBase struct {
	GameCode string `json:"gameCode"` // BO5P (Europe) or BO5E (USA, Australia)
	Region   string `json:"region"`
	SHA1     string `json:"sha1"`
	Clean    bool   `json:"clean"` // the unchanged release (else changed by another tool)
	Size     int    `json:"size"`
	Files    int    `json:"files"`       // entries of its file allocation table
	Dirs     int    `json:"directories"` // directories of its file name table
	Overlays int    `json:"overlays"`    // rows of its arm9 overlay table
}

// ExportResult: Silver Dusk's own build of the mod, which applying the
// package with the marker onto the base ROM gives byte for byte.
type ExportResult struct {
	SHA1 string `json:"sha1"`
	Size int    `json:"size"`
}

type ExportFile struct {
	Path     string `json:"path"` // in the ROM's file system ("" for an overlay without a name)
	Fid      int    `json:"fid"`
	Action   string `json:"action"` // "replace" or "add"
	Size     int    `json:"size"`
	SHA1     string `json:"sha1"`
	OrigSize int    `json:"originalSize,omitempty"`
	OrigSHA1 string `json:"originalSha1,omitempty"`
	Content  string `json:"content"` // the new contents, inside the package
	Overlay  *struct {
		ID          int  `json:"id"`
		CodeChanged bool `json:"codeChanged"`
	} `json:"overlay,omitempty"`
	Narc *ExportNarc `json:"narc,omitempty"`
}

// ExportNarc: a replaced NARC archive. It is replaced as a whole; Members
// lists what changed inside it.
type ExportNarc struct {
	Compressed bool                `json:"compressed"` // LZ (0x40) compressed as a whole
	Count      int                 `json:"members"`
	OrigCount  int                 `json:"originalMembers"`
	Members    []ExportNarcChanged `json:"changedMembers"`
}

type ExportNarcChanged struct {
	Index  int    `json:"index"`
	Name   string `json:"name,omitempty"`
	Change string `json:"change"` // changed, added, removed
}

type ExportArm9 struct {
	Size      int    `json:"size"`
	SHA1      string `json:"sha1"`
	OrigSize  int    `json:"originalSize"`
	OrigSHA1  string `json:"originalSha1"`
	Content   string `json:"content"`
	Relocated bool   `json:"relocated"` // written behind the used part of the ROM (else in place)
	Note      string `json:"note,omitempty"`
}

// ExportOvlEntry: a row of the arm9 overlay table (32 bytes, hex), added or
// changed.
type ExportOvlEntry struct {
	ID          int    `json:"id"`
	Action      string `json:"action"` // "add" or "change"
	Entry       string `json:"entry"`
	OrigEntry   string `json:"originalEntry,omitempty"`
	Fid         int    `json:"fid"`
	CodeChanged bool   `json:"codeChanged"`
}

// ExportFS: the file system changes needed for the added files. New files
// take the file ids after the base ROM's last one (FirstAddedFid on), in
// order; the listed directories get the entries and first file id given.
type ExportFS struct {
	FirstAddedFid int         `json:"firstAddedFid"`
	AddedFiles    int         `json:"addedFiles"`
	Directories   []ExportDir `json:"directories"`
}

type ExportDir struct {
	Path        string           `json:"path"` // "" is the root
	New         bool             `json:"new"`
	FirstFid    int              `json:"firstFid"`
	Entries     []ExportDirEntry `json:"entries"`
	OrigFirst   int              `json:"originalFirstFid,omitempty"`
	OrigEntries []ExportDirEntry `json:"originalEntries,omitempty"`
}

type ExportDirEntry struct {
	Name string `json:"name"`
	Dir  bool   `json:"dir,omitempty"`
}

// ExportHeaderNote: a field of the ROM header the build changes. They follow
// from where things are written (applyExport sets them), listed for others.
type ExportHeaderNote struct {
	Offset string `json:"offset"`
	Field  string `json:"field"`
}

// ExportMarker: Silver Dusk's block at the end of the ROM (sdmark.go): the
// SHA-1 of the base ROM and, unless the project said no, the project.
type ExportMarker struct {
	Content string `json:"content"`
	Note    string `json:"note"`
}

// ExportConflict: what Silver Dusk changed in one of the game's files.
type ExportConflict struct {
	Path string `json:"path"`
	Fid  int    `json:"fid"` // -1: no file (arm9, overlay table)
	Kind string `json:"kind"`
	Note string `json:"note"`
}

// the header fields a build may change, and nothing else
var exportHeaderFields = []struct {
	off  int
	name string
}{
	{0x20, "arm9 ROM offset"}, {0x2C, "arm9 size"},
	{0x40, "file name table offset"}, {0x44, "file name table size"},
	{0x48, "file allocation table offset"}, {0x4C, "file allocation table size"},
	{0x50, "arm9 overlay table offset"}, {0x54, "arm9 overlay table size"},
	{0x80, "used ROM size"}, {0x15E, "header CRC"},
}

func exportHeaderField(off int) (int, string, bool) {
	for _, f := range exportHeaderFields {
		n := 4
		if f.off == 0x15E {
			n = 2
		}
		if off >= f.off && off < f.off+n {
			return f.off, f.name, true
		}
	}
	return 0, "", false
}

// romSection returns n bytes at a header-given offset (nil when outside).
func romSection(d []byte, offField, sizeField int) []byte {
	o, n := int(le.Uint32(d[offField:])), int(le.Uint32(d[sizeField:]))
	if o < 0 || n < 0 || o+n > len(d) {
		return nil
	}
	return d[o : o+n]
}

// dirPaths gives every directory of a parsed file name table its path.
func dirPaths(dirs []fntDir) []string {
	p := make([]string, len(dirs))
	var walk func(i int)
	seen := make([]bool, len(dirs))
	walk = func(i int) {
		seen[i] = true
		for _, e := range dirs[i].entries {
			if !e.isDir {
				continue
			}
			c := e.dir & 0xFFF
			if c >= len(dirs) || seen[c] {
				continue
			}
			if p[i] == "" {
				p[c] = e.name
			} else {
				p[c] = p[i] + "/" + e.name
			}
			walk(c)
		}
	}
	if len(dirs) > 0 {
		walk(0)
	}
	return p
}

func exportEntries(dirs []fntDir, i int) []ExportDirEntry {
	var out []ExportDirEntry
	for _, e := range dirs[i].entries {
		out = append(out, ExportDirEntry{Name: e.name, Dir: e.isDir})
	}
	return out
}

func sameEntries(a, b []ExportDirEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ovlTable returns the rows of the arm9 overlay table by id.
func ovlTable(d []byte) map[int][]byte {
	tab := romSection(d, 0x50, 0x54)
	out := map[int][]byte{}
	for i := 0; i+32 <= len(tab); i += 32 {
		out[int(le.Uint32(tab[i:]))] = tab[i : i+32]
	}
	return out
}

func overlayContent(id int) string { return fmt.Sprintf("files/overlay/overlay_%04d.bin", id) }

// MakeExport makes the file package of a build: base is the ROM it was built
// from, built the ROM the builder made from it.
func MakeExport(base, built []byte) (*Export, error) {
	if len(base) < 0x200 || len(built) < 0x200 {
		return nil, errors.New("keine ROM")
	}
	if string(base[0xC:0x10]) != string(built[0xC:0x10]) {
		return nil, fmt.Errorf("die gebaute ROM (%s) ist nicht aus dieser ROM (%s) gebaut", built[0xC:0x10], base[0xC:0x10])
	}
	region, clean, err := romBase(base)
	if err != nil {
		return nil, err
	}
	if sha, _, ok := sdMarkRead(built); ok && sha != sha1Hex(base) {
		return nil, errors.New("die gebaute ROM ist aus einer anderen ROM gebaut (ihre SHA-1 passt nicht)")
	}
	rb, err := loadROMData(base, "")
	if err != nil {
		return nil, err
	}
	rn, err := loadROMData(built, "")
	if err != nil {
		return nil, err
	}
	// what a build never changes: the header besides the fields above, arm7,
	// its overlay table and the banner
	for i := 0; i < 0x200; i++ {
		if base[i] != built[i] {
			if _, _, ok := exportHeaderField(i); !ok {
				return nil, fmt.Errorf("ROM-Kopf ab %#x geändert: das kann das Dateipaket nicht weitergeben", i)
			}
		}
	}
	for _, s := range [][2]int{{0x30, 0x3C}, {0x58, 0x5C}} {
		if !bytes.Equal(romSection(base, s[0], s[1]), romSection(built, s[0], s[1])) {
			return nil, errors.New("arm7 geändert: das kann das Dateipaket nicht weitergeben")
		}
	}
	if bo := int(le.Uint32(base[0x68:])); bo != 0 && bo+0x840 <= len(base) && !bytes.Equal(base[bo:bo+0x840], built[bo:bo+0x840]) {
		return nil, errors.New("Banner geändert: das kann das Dateipaket nicht weitergeben")
	}
	if rn.NumFiles < rb.NumFiles {
		return nil, errors.New("die gebaute ROM hat weniger Dateien als die Ausgangs-ROM")
	}

	x := &Export{Content: map[string][]byte{}}
	m := &x.Manifest
	m.Format, m.FormatVersion = exportFormat, exportFormatVersion
	m.SilverDusk.Version, m.SilverDusk.BuildRevision = silverDuskVersion, buildRevision
	m.Base = ExportBase{GameCode: rb.Code, Region: region, SHA1: sha1Hex(base), Clean: clean, Size: len(base),
		Files: rb.NumFiles, Dirs: len(rb.parseFNT()), Overlays: len(ovlTable(base))}
	m.Result = ExportResult{SHA1: sha1Hex(built), Size: len(built)}
	for i := 0; i < 0x200; i++ {
		if base[i] != built[i] {
			o, n, _ := exportHeaderField(i)
			if len(m.Header) == 0 || m.Header[len(m.Header)-1].Field != n {
				m.Header = append(m.Header, ExportHeaderNote{fmt.Sprintf("%#x", o), n})
			}
		}
	}
	ovlOf := map[int]int{} // file id -> overlay id
	for id, fid := range rb.OvlFid {
		ovlOf[fid] = id
	}
	for id, fid := range rn.OvlFid {
		if _, ok := ovlOf[fid]; !ok {
			ovlOf[fid] = id
		}
	}
	notes := newExportNotes(rb, rn)
	for fid := 0; fid < rn.NumFiles; fid++ {
		nd := rn.File(fid)
		f := ExportFile{Fid: fid, Size: len(nd), SHA1: sha1Hex(nd)}
		if fid < rb.NumFiles {
			od := rb.File(fid)
			if bytes.Equal(od, nd) {
				continue
			}
			if rb.Names[fid] != rn.Names[fid] && rn.Names[fid] != "" {
				return nil, fmt.Errorf("Datei %d hat einen anderen Namen bekommen", fid)
			}
			f.Action, f.Path = "replace", rb.Names[fid]
			f.OrigSize, f.OrigSHA1 = len(od), sha1Hex(od)
			f.Narc = narcChanges(od, nd)
		} else {
			f.Action, f.Path = "add", rn.Names[fid]
			if f.Path == "" {
				return nil, fmt.Errorf("neue Datei %d ohne Namen", fid)
			}
		}
		if id, ok := ovlOf[fid]; ok {
			f.Overlay = &struct {
				ID          int  `json:"id"`
				CodeChanged bool `json:"codeChanged"`
			}{id, true}
		}
		switch {
		case f.Path != "":
			f.Content = "files/fs/" + f.Path
		case f.Overlay != nil:
			f.Content = overlayContent(f.Overlay.ID)
		default:
			f.Content = fmt.Sprintf("files/fid/%05d.bin", fid)
		}
		x.Content[f.Content] = nd
		m.Files = append(m.Files, f)
		if f.Action == "replace" {
			x.Conflicts = append(x.Conflicts, notes.file(f))
		}
	}
	// arm9
	oa, na := romSection(base, 0x20, 0x2C), romSection(built, 0x20, 0x2C)
	if !bytes.Equal(oa, na) {
		a := &ExportArm9{Size: len(na), SHA1: sha1Hex(na), OrigSize: len(oa), OrigSHA1: sha1Hex(oa),
			Content: "files/arm9.bin", Relocated: le.Uint32(base[0x20:]) != le.Uint32(built[0x20:])}
		if a.Relocated && len(oa) != len(na) {
			a.Note = "stored uncompressed (the module parameters say so); the 12-byte footer after the arm9 stays the base ROM's"
		}
		x.Content[a.Content] = na
		m.Arm9 = a
		x.Conflicts = append(x.Conflicts, notes.arm9())
	}
	// overlay table
	ot, nt := ovlTable(base), ovlTable(built)
	ids := make([]int, 0, len(nt))
	for id := range nt {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	added := 0
	for _, id := range ids {
		e := ExportOvlEntry{ID: id, Entry: hex.EncodeToString(nt[id]), Fid: int(le.Uint32(nt[id][24:]))}
		if o, ok := ot[id]; ok {
			if bytes.Equal(o, nt[id]) {
				continue
			}
			e.Action, e.OrigEntry = "change", hex.EncodeToString(o)
			e.CodeChanged = e.Fid != int(le.Uint32(o[24:])) || !bytes.Equal(rb.File(int(le.Uint32(o[24:]))), rn.File(e.Fid))
			x.Conflicts = append(x.Conflicts, notes.ovlEntry(id, o, nt[id]))
		} else {
			if id != len(ot)+added { // new rows follow the last one without a gap
				return nil, fmt.Errorf("neues Overlay %d nicht direkt hinter dem letzten", id)
			}
			added++
			e.Action, e.CodeChanged = "add", true
		}
		m.Overlays = append(m.Overlays, e)
	}
	for id := range ot {
		if _, ok := nt[id]; !ok {
			return nil, fmt.Errorf("Overlay %d fehlt in der gebauten ROM", id)
		}
	}
	// file name table
	m.FileSystem.FirstAddedFid, m.FileSystem.AddedFiles = rb.NumFiles, rn.NumFiles-rb.NumFiles
	od, ndirs := rb.parseFNT(), rn.parseFNT()
	op, np := dirPaths(od), dirPaths(ndirs)
	for i := range ndirs {
		d := ExportDir{Path: np[i], FirstFid: ndirs[i].first, Entries: exportEntries(ndirs, i)}
		if i < len(od) {
			if op[i] != np[i] {
				return nil, fmt.Errorf("Ordner %q ist umbenannt", op[i])
			}
			oe := exportEntries(od, i)
			if od[i].first == ndirs[i].first && sameEntries(oe, d.Entries) {
				continue
			}
			d.OrigFirst, d.OrigEntries = od[i].first, oe
		} else {
			d.New = true
		}
		m.FileSystem.Directories = append(m.FileSystem.Directories, d)
	}
	if blk := sdMarkBlock(built); blk != nil {
		m.Marker = &ExportMarker{Content: "files/silverdusk_mark.bin",
			Note: "Silver Dusk's block at the end of the ROM (base ROM SHA-1 and the project). Written only on request (--with-mark): with it Silver Dusk and Silver Dawn treat the ROM as their own build and may build it again from the base ROM"}
		x.Content[m.Marker.Content] = blk
	}
	return x, nil
}

// narcChanges lists the members of a replaced NARC that changed (nil when
// the file is no NARC).
func narcChanges(od, nd []byte) *ExportNarc {
	comp := false
	if len(od) > 0 && od[0] == 0x40 && len(nd) > 0 && nd[0] == 0x40 {
		a, err1 := lz40Decode(od)
		b, err2 := lz40Decode(nd)
		if err1 != nil || err2 != nil {
			return nil
		}
		od, nd, comp = a, b, true
	}
	if len(od) < 16 || len(nd) < 16 || string(od[:4]) != "NARC" || string(nd[:4]) != "NARC" {
		return nil
	}
	of, nf := narcFiles(od), narcFiles(nd)
	names := narcNamesSafe(nd)
	oldNames := narcNamesSafe(od)
	n := &ExportNarc{Compressed: comp, Count: len(nf), OrigCount: len(of), Members: []ExportNarcChanged{}}
	name := func(ns []string, i int) string {
		if i < len(ns) {
			return ns[i]
		}
		return ""
	}
	for i := 0; i < len(nf) || i < len(of); i++ {
		switch {
		case i >= len(of):
			n.Members = append(n.Members, ExportNarcChanged{i, name(names, i), "added"})
		case i >= len(nf):
			n.Members = append(n.Members, ExportNarcChanged{i, name(oldNames, i), "removed"})
		case !bytes.Equal(of[i], nf[i]) || name(names, i) != name(oldNames, i):
			n.Members = append(n.Members, ExportNarcChanged{i, name(names, i), "changed"})
		}
	}
	return n
}

// narcNamesSafe: the member names of a NARC with names (nil without).
func narcNamesSafe(b []byte) (names []string) {
	defer func() {
		if recover() != nil {
			names = nil
		}
	}()
	if len(b) < 0x18 {
		return nil
	}
	btnf := 0x10 + int(le.Uint32(b[0x14:]))
	if btnf+16 > len(b) || string(b[btnf:btnf+4]) != "BTNF" || le.Uint32(b[btnf+4:]) <= 16 {
		return nil
	}
	return narcNames(b)
}

// ---------------------------------------------------------------------
// Writing and reading packages

func (x *Export) manifestJSON() ([]byte, []byte) {
	mj, _ := json.MarshalIndent(x.Manifest, "", " ")
	cj, _ := json.MarshalIndent(x.Conflicts, "", " ")
	if x.Conflicts == nil {
		cj = []byte("[]")
	}
	return append(mj, '\n'), append(cj, '\n')
}

func (x *Export) contentNames() []string {
	var ns []string
	for n := range x.Content {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// WriteZip writes the package as a zip (.sdexport).
func (x *Export) WriteZip(w io.Writer) error {
	z := zip.NewWriter(w)
	mj, cj := x.manifestJSON()
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) // the same package for the same build
	put := func(name string, b []byte) error {
		f, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: t})
		if err != nil {
			return err
		}
		_, err = f.Write(b)
		return err
	}
	if err := put("manifest.json", mj); err != nil {
		return err
	}
	if err := put("conflicts.json", cj); err != nil {
		return err
	}
	for _, n := range x.contentNames() {
		if err := put(n, x.Content[n]); err != nil {
			return err
		}
	}
	return z.Close()
}

// ZipBytes returns the package as zip bytes.
func (x *Export) ZipBytes() ([]byte, error) {
	var b bytes.Buffer
	err := x.WriteZip(&b)
	return b.Bytes(), err
}

// WriteDir writes the package as a plain folder.
func (x *Export) WriteDir(dir string) error {
	mj, cj := x.manifestJSON()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), mj, 0644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "conflicts.json"), cj, 0644); err != nil {
		return err
	}
	for _, n := range x.contentNames() {
		p := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(p, x.Content[n], 0644); err != nil {
			return err
		}
	}
	return nil
}

// safeContentName: a path inside a package, never outside it.
func safeContentName(n string) bool {
	c := path.Clean(n)
	return c == n && !strings.HasPrefix(c, "/") && !strings.HasPrefix(c, "../") && c != ".." && !strings.Contains(c, "\\")
}

// ReadExport reads a package from a zip file or a folder.
func ReadExport(p string) (*Export, error) {
	st, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		return ReadExportZip(b)
	}
	files := map[string][]byte{}
	err = filepath.Walk(p, func(fp string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		rel, err := filepath.Rel(p, fp)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(fp)
		files[filepath.ToSlash(rel)] = b
		return err
	})
	if err != nil {
		return nil, err
	}
	return exportFromFiles(files)
}

// ReadExportZip reads a package from zip bytes.
func ReadExportZip(b []byte) (*Export, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, fmt.Errorf("not a file package (zip): %v", err)
	}
	files := map[string][]byte{}
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		d, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		files[f.Name] = d
	}
	return exportFromFiles(files)
}

func exportFromFiles(files map[string][]byte) (*Export, error) {
	x := &Export{Content: map[string][]byte{}}
	mj, ok := files["manifest.json"]
	if !ok {
		return nil, errors.New("manifest.json missing in the package")
	}
	if err := json.Unmarshal(mj, &x.Manifest); err != nil {
		return nil, fmt.Errorf("manifest.json: %v", err)
	}
	if x.Manifest.Format != exportFormat {
		return nil, errors.New("not a Silver Dusk file package")
	}
	if x.Manifest.FormatVersion > exportFormatVersion {
		return nil, fmt.Errorf("package format %d: this version knows formats up to %d", x.Manifest.FormatVersion, exportFormatVersion)
	}
	if cj, ok := files["conflicts.json"]; ok {
		if err := json.Unmarshal(cj, &x.Conflicts); err != nil {
			return nil, fmt.Errorf("conflicts.json: %v", err)
		}
	}
	for n, b := range files {
		if strings.HasPrefix(n, "files/") && safeContentName(n) {
			x.Content[n] = b
		}
	}
	return x, nil
}

// ---------------------------------------------------------------------
// Applying a package

// ApplyOptions: Force applies over files someone else already changed;
// WithMark writes Silver Dusk's block at the end of the ROM too (off by
// default: a ROM with it counts as Silver Dusk's own build, which Silver
// Dawn may build again from the base ROM, losing what another tool added).
type ApplyOptions struct {
	Force    bool
	WithMark bool
}

// ApplyReport: what applying found.
type ApplyReport struct {
	BaseMatches bool             // the ROM is the package's base ROM
	Identical   bool             // the result is Silver Dusk's own build byte for byte
	Notes       []string         // things done or skipped
	Mismatches  []string         // files someone else changed (refused without Force)
	Conflicts   []ExportConflict // what Silver Dusk changes in the game's files
}

func (x *Export) content(n string, size int, sha string) ([]byte, error) {
	b, ok := x.Content[n]
	if !ok {
		return nil, fmt.Errorf("%s missing in the package", n)
	}
	if len(b) != size || sha1Hex(b) != sha {
		return nil, fmt.Errorf("%s: contents do not match the manifest (damaged?)", n)
	}
	return b, nil
}

// ApplyExport puts a package onto a ROM and returns the new ROM. Files the
// package replaces must still be as in its base ROM (else the ROM was
// changed there by someone else): it refuses then, unless opt.Force.
func ApplyExport(rom []byte, x *Export, opt ApplyOptions) ([]byte, *ApplyReport, error) {
	m := &x.Manifest
	rep := &ApplyReport{Conflicts: x.Conflicts}
	if len(rom) < 0x200 {
		return nil, rep, errors.New("not a ROM")
	}
	if code := string(rom[0xC:0x10]); code != m.Base.GameCode {
		return nil, rep, fmt.Errorf("the package is for %s, the ROM is %s", m.Base.GameCode, code)
	}
	if _, _, ok := sdMarkRead(rom); ok {
		return nil, rep, errors.New("this ROM was built with Silver Dusk already: the package goes onto the unchanged ROM")
	}
	rep.BaseMatches = sha1Hex(rom) == m.Base.SHA1
	if !rep.BaseMatches {
		rep.Notes = append(rep.Notes, "the ROM is not the package's base ROM (other SHA-1): every file is checked on its own")
	}
	r, err := loadROMData(rom, "")
	if err != nil {
		return nil, rep, err
	}
	mismatch := func(f string, a ...any) { rep.Mismatches = append(rep.Mismatches, fmt.Sprintf(f, a...)) }
	// replaced and added files
	var adds []ExportFile
	for _, f := range m.Files {
		data, err := x.content(f.Content, f.Size, f.SHA1)
		if err != nil {
			return nil, rep, err
		}
		switch f.Action {
		case "replace":
			if f.Fid >= r.NumFiles || (f.Path != "" && r.Names[f.Fid] != f.Path) {
				return nil, rep, fmt.Errorf("%s: the ROM does not have this file as file %d", f.Path, f.Fid)
			}
			if f.Overlay != nil && f.Path == "" && r.OvlFid[f.Overlay.ID] != f.Fid {
				return nil, rep, fmt.Errorf("overlay %d: another file id in this ROM", f.Overlay.ID)
			}
			cur := r.File(f.Fid)
			switch sha1Hex(cur) {
			case f.OrigSHA1:
			case f.SHA1:
				rep.Notes = append(rep.Notes, fmt.Sprintf("%s: already as in the package", exportName(f)))
				continue
			default:
				mismatch("%s (file %d): already changed by someone else", exportName(f), f.Fid)
			}
			r.SetFile(f.Fid, data)
		case "add":
			adds = append(adds, f)
			_ = data
		default:
			return nil, rep, fmt.Errorf("%s: unknown action %q", f.Path, f.Action)
		}
	}
	sort.Slice(adds, func(i, j int) bool { return adds[i].Fid < adds[j].Fid })
	if len(adds) != m.FileSystem.AddedFiles {
		return nil, rep, errors.New("manifest: the number of new files does not match")
	}
	if len(adds) > 0 {
		// new files are found by their file ids (the mod's code and tables
		// name them), so they need exactly the ids they were built with
		if r.NumFiles != m.FileSystem.FirstAddedFid {
			return nil, rep, fmt.Errorf("the ROM has %d files, the package's new files start at file id %d: apply the package before other changes that add files", r.NumFiles, m.FileSystem.FirstAddedFid)
		}
		for i, f := range adds {
			if f.Fid != r.NumFiles+i {
				return nil, rep, errors.New("manifest: the new file ids have a gap")
			}
			r.added = append(r.added, addFile{Name: path.Base(f.Path), Data: x.Content[f.Content]})
			r.Names[f.Fid], r.ByName[f.Path] = f.Path, f.Fid
		}
	}
	// arm9
	if a := m.Arm9; a != nil {
		data, err := x.content(a.Content, a.Size, a.SHA1)
		if err != nil {
			return nil, rep, err
		}
		cur := romSection(rom, 0x20, 0x2C)
		switch sha1Hex(cur) {
		case a.OrigSHA1:
		case a.SHA1:
			rep.Notes = append(rep.Notes, "arm9: already as in the package")
			data = nil
		default:
			mismatch("arm9: already changed by someone else")
		}
		switch {
		case data == nil:
		case !a.Relocated && len(data) == len(cur):
			r.SetRaw(int(le.Uint32(rom[0x20:])), data)
		default:
			r.newArm9 = data
		}
	}
	// overlay table
	if len(m.Overlays) > 0 {
		tab := append([]byte(nil), romSection(rom, 0x50, 0x54)...)
		for _, e := range m.Overlays {
			nb, err := hex.DecodeString(e.Entry)
			if err != nil || len(nb) != 32 {
				return nil, rep, fmt.Errorf("overlay %d: broken table row", e.ID)
			}
			switch e.Action {
			case "add":
				if e.ID != len(tab)/32 {
					return nil, rep, fmt.Errorf("overlay %d: the ROM has %d overlays already (another change first?)", e.ID, len(tab)/32)
				}
				tab = append(tab, nb...)
			case "change":
				if e.ID*32+32 > len(tab) {
					return nil, rep, fmt.Errorf("overlay %d missing in the ROM", e.ID)
				}
				cur := tab[e.ID*32 : e.ID*32+32]
				if hex.EncodeToString(cur) != e.OrigEntry && !bytes.Equal(cur, nb) {
					mismatch("overlay %d: table row already changed by someone else", e.ID)
				}
				copy(cur, nb)
			default:
				return nil, rep, fmt.Errorf("overlay %d: unknown action %q", e.ID, e.Action)
			}
		}
		r.ovtTable = tab
	}
	// directories
	if len(m.FileSystem.Directories) > 0 {
		dirs, err := applyExportDirs(r.parseFNT(), m.FileSystem.Directories, mismatch)
		if err != nil {
			return nil, rep, err
		}
		r.fntDirs = dirs
	}
	if len(rep.Mismatches) > 0 && !opt.Force {
		return nil, rep, fmt.Errorf("%d place(s) of the ROM already changed by someone else (--force applies anyway): %s",
			len(rep.Mismatches), strings.Join(rep.Mismatches, "; "))
	}
	out := r.Build()
	if opt.WithMark && m.Marker != nil {
		blk, ok := x.Content[m.Marker.Content]
		if !ok {
			return nil, rep, errors.New("Silver Dusk block missing in the package")
		}
		if err := sdMarkWriteBlock(out, blk); err != nil {
			return nil, rep, err
		}
	}
	rep.Identical = sha1Hex(out) == m.Result.SHA1
	return out, rep, nil
}

func exportName(f ExportFile) string {
	if f.Path != "" {
		return f.Path
	}
	if f.Overlay != nil {
		return fmt.Sprintf("overlay %d", f.Overlay.ID)
	}
	return fmt.Sprintf("file %d", f.Fid)
}

// applyExportDirs changes the directories of a parsed file name table as
// the package gives them: new ones are added after the last, changed ones
// get their entries and first file id. A changed directory that is no
// longer as in the base ROM was changed by someone else: then its
// subdirectories of their own are kept (their files cannot be: file ids
// follow from the order of the entries).
func applyExportDirs(dirs []fntDir, want []ExportDir, mismatch func(string, ...any)) ([]fntDir, error) {
	paths := dirPaths(dirs)
	idx := map[string]int{}
	for i, p := range paths {
		idx[p] = i
	}
	for _, d := range want {
		if !d.New {
			continue
		}
		if _, ok := idx[d.Path]; ok {
			return nil, fmt.Errorf("directory %q exists in the ROM already", d.Path)
		}
		idx[d.Path] = len(dirs)
		dirs = append(dirs, fntDir{name: path.Base(d.Path)})
	}
	child := func(parent, name string) string {
		if parent == "" {
			return name
		}
		return parent + "/" + name
	}
	for _, d := range want {
		i, ok := idx[d.Path]
		if !ok {
			return nil, fmt.Errorf("directory %q missing in the ROM", d.Path)
		}
		var keep []fntEnt
		if !d.New {
			cur := exportEntries(dirs, i)
			if dirs[i].first != d.OrigFirst || !sameEntries(cur, d.OrigEntries) {
				if dirs[i].first == d.FirstFid && sameEntries(cur, d.Entries) {
					continue
				}
				mismatch("directory %q: already changed by someone else", d.Path)
				known := map[ExportDirEntry]bool{}
				for _, e := range append(append([]ExportDirEntry(nil), d.OrigEntries...), d.Entries...) {
					known[e] = true
				}
				for _, e := range dirs[i].entries {
					if e.isDir && !known[ExportDirEntry{e.name, true}] {
						keep = append(keep, e)
					}
				}
			}
		}
		var ents []fntEnt
		for _, e := range d.Entries {
			if !e.Dir {
				ents = append(ents, fntEnt{name: e.Name})
				continue
			}
			c, ok := idx[child(d.Path, e.Name)]
			if !ok {
				return nil, fmt.Errorf("directory %q missing in the ROM", child(d.Path, e.Name))
			}
			ents = append(ents, fntEnt{name: e.Name, isDir: true, dir: c})
			if c > 0 {
				dirs[c].parent = i
			}
		}
		dirs[i].first = d.FirstFid
		dirs[i].entries = append(ents, keep...)
	}
	return dirs, nil
}
