package main

// Mod packages: one project built for both releases of the game, and what a
// player's launcher (Silver Dawn) needs to install and update it.
//
// "Mod erstellen" builds the project against every clean ROM it has (the
// European BO5P and the American BO5E): the same project, each build with
// the addresses of its own release (maplayout.go, mission.go engine()). It
// writes one patch for each release and a manifest that names them:
//
//	<Mod>_EU.xdelta      patch for the European ROM (BO5P)
//	<Mod>_US.xdelta      patch for the American ROM (BO5E)
//	<Mod>.sdmod.json     the manifest (below)
//	<Mod>.sdmod          a zip with the three, for dropping on Silver Dawn
//
// The manifest (format "silverdusk-mod", formatVersion 1):
//
//	{"format": "silverdusk-mod", "formatVersion": 1,
//	 "id": "probe-mod", "name": "Probe Mod", "author": "…", "version": "1.2.0",
//	 "description": {"de": "…", "en": "…"},
//	 "update": "https://github.com/<owner>/<repo>" | "https://…/<Mod>.sdmod.json",
//	 "patches": [{"release": "EU", "game": "BO5P", "file": "Probe_Mod_EU.xdelta",
//	              "size": 123, "sha1": "<patch file>", "source": "<clean ROM>",
//	              "target": "<patched ROM>"}, …]}
//
// "kind": "story" marks a story patch ("Patch fertigstellen" in the Story
// tab): scenes, people and items for Dark Dawn's own places, played on from
// a save of the original game. Silver Dawn then offers to continue from the
// player's save of the unchanged game (and only from that one: a save of a
// mod with own towns and missions has places and flags of its own). So a
// story patch may set only story flags the game itself never uses
// (0x1000–0x13ff, 0x1c00–0x1dff, missionFlagOK), which the build checks
// (storyPatchFlags).
//
// The SHA-1s let the launcher check a download (sha1), choose the patch for
// the player's ROM (source) and check the patched ROM (target). For an
// update source on GitHub the four files are the assets of one release: the
// launcher asks the releases API for the newest release, reads its
// .sdmod.json asset and downloads the patch named in it from the same
// release. A direct manifest URL may give each patch an absolute "url";
// otherwise the patch is looked for beside the manifest.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	modFormat        = "silverdusk-mod"
	modFormatVersion = 1
	modManifestExt   = ".sdmod.json"
	modPackageExt    = ".sdmod"
)

// ModPatch: one release's patch in a manifest.
type ModPatch struct {
	Release string `json:"release"` // "EU" or "US"
	Game    string `json:"game"`    // "BO5P" or "BO5E"
	File    string `json:"file"`
	Size    int    `json:"size"`
	SHA1    string `json:"sha1"`
	Source  string `json:"source"`
	Target  string `json:"target"`
	URL     string `json:"url,omitempty"`
}

// ModManifest: the manifest of a mod package.
type ModManifest struct {
	Format        string            `json:"format"`
	FormatVersion int               `json:"formatVersion"`
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Author        string            `json:"author,omitempty"`
	Version       string            `json:"version"`
	Description   map[string]string `json:"description,omitempty"`
	Update        string            `json:"update,omitempty"`
	Kind          string            `json:"kind,omitempty"` // "story": a story patch (below)
	Patches       []ModPatch        `json:"patches"`
	Built         string            `json:"built,omitempty"` // date of the build (UTC)
}

// modInfo: the Projekt tab's fields for the package.
type modInfo struct {
	Name        string            `json:"modName"`
	Author      string            `json:"modAutor"`
	Version     string            `json:"modVersion"`
	Update      string            `json:"modUpdate"`
	Description map[string]string `json:"modBeschreibung"`
	Kind        string            `json:"modArt"` // "story" for a story patch
}

var semverRE = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$`)

// modVersionOK: a version as semver writes it ("1.2.0", "1.3.0-beta.2").
func modVersionOK(v string) bool { return semverRE.MatchString(v) }

// modUpdateOK checks an update source: empty, a GitHub repository
// ("https://github.com/<owner>/<repo>", its releases page, or
// "github:<owner>/<repo>") or an https URL of a manifest. Only https.
func modUpdateOK(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "github:") {
		if p := strings.Split(strings.TrimPrefix(s, "github:"), "/"); len(p) == 2 && p[0] != "" && p[1] != "" {
			return nil
		}
		return errors.New("Update-Quelle: github:<Besitzer>/<Repository>")
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return errors.New("Update-Quelle: nur https-Adressen (ein GitHub-Repository oder die Adresse einer .sdmod.json)")
	}
	if u.Host == "github.com" {
		if p := strings.Split(strings.Trim(u.Path, "/"), "/"); len(p) < 2 {
			return errors.New("Update-Quelle: https://github.com/<Besitzer>/<Repository>")
		}
		return nil
	}
	if !strings.HasSuffix(strings.ToLower(u.Path), ".json") {
		return errors.New("Update-Quelle: die Adresse muss auf eine .sdmod.json zeigen (oder ein GitHub-Repository sein)")
	}
	return nil
}

// modFileBase: the mod's name as a file name ("Probe Mod" -> "Probe_Mod");
// "SilverDusk" for a project without a name.
func modFileBase(name string) string {
	var b strings.Builder
	us := false
	for _, c := range strings.TrimSpace(name) {
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || strings.ContainsRune("äöüÄÖÜß", c)
		if ok {
			b.WriteRune(c)
			us = false
		} else if !us && b.Len() > 0 {
			b.WriteByte('_')
			us = true
		}
	}
	s := strings.Trim(b.String(), "_")
	if s == "" {
		return "SilverDusk"
	}
	return s
}

// modID: the mod's id, lower case ASCII ("Probe Mod" -> "probe-mod").
func modID(name string) string {
	r := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "Ä", "ae", "Ö", "oe", "Ü", "ue", "ß", "ss")
	s := strings.ToLower(r.Replace(strings.TrimSpace(name)))
	var b strings.Builder
	dash := false
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			b.WriteRune(c)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	id := strings.Trim(b.String(), "-")
	if id == "" {
		return "silverdusk-mod"
	}
	return id
}

// regionGame: the game code of a release.
func regionGame(region string) string {
	if region == "US" {
		return "BO5E"
	}
	return "BO5P"
}

// cleanSHA1Of: the SHA-1 of the clean dump of a release.
func cleanSHA1Of(region string) string {
	if region == "US" {
		return cleanUSSHA1
	}
	return cleanEUSHA1
}

// ModBuild: one release's build of a mod.
type ModBuild struct {
	Region string
	Clean  []byte // the ROM it was built from
	ROM    []byte
	Patch  []byte
}

// ModResult: a mod built for its releases.
type ModResult struct {
	Builds   []ModBuild
	Manifest ModManifest
	Missing  []string // releases not built (no clean ROM given)
	Base     string   // the files' name: <Base>_EU.xdelta, <Base>.sdmod.json
}

// modReadInfo reads and checks the package fields of a project.
func modReadInfo(proj []byte) (modInfo, error) {
	var mi modInfo
	if len(proj) > 0 {
		if err := json.Unmarshal(proj, &mi); err != nil {
			return mi, fmt.Errorf("Projektdatei: %w", err)
		}
	}
	mi.Name = strings.TrimSpace(mi.Name)
	mi.Version = strings.TrimSpace(mi.Version)
	if mi.Version == "" {
		mi.Version = "1.0.0"
	}
	if !modVersionOK(mi.Version) {
		return mi, fmt.Errorf("Version %q: bitte als Major.Minor.Patch schreiben, zum Beispiel 1.0.0 oder 1.2.0-beta.1", mi.Version)
	}
	if err := modUpdateOK(mi.Update); err != nil {
		return mi, err
	}
	return mi, nil
}

// BuildMod builds the project against each ROM of cleans (at most one per
// release; a ROM changed with another tool is built on as before, but then
// alone) and makes the manifest. pack, when not nil, gets the placeholder
// textures of the first build (the one played on this computer).
func BuildMod(cleans [][]byte, proj []byte, logf func(string, ...any), pack *texPack) (*ModResult, error) {
	if logf == nil {
		logf = func(string, ...any) {}
	}
	mi, err := modReadInfo(proj)
	if err != nil {
		return nil, err
	}
	if mi.Kind != "" && mi.Kind != "story" {
		return nil, fmt.Errorf("Art der Mod %q unbekannt", mi.Kind)
	}
	if mi.Kind == "story" {
		if probs := storyPatchFlags(proj, nil); len(probs) > 0 {
			// again with the places' names from the ROM (Ort dd:65 → Höhle …)
			if len(cleans) > 0 {
				if r, err := LoadROMBytes(cleans[0]); err == nil && useMapLayout(r) == nil { // its release's tables (EU or US)
					probs = storyPatchFlags(proj, areaLabels(r, "de"))
				}
			}
			return nil, fmt.Errorf("Story-Patch: %s – ein Story-Patch setzt nur Merker, die Dark Dawn nicht benutzt (0x1000–0x13ff, 0x1c00–0x1dff), sonst passt er nicht zu Spielständen des Originals", strings.Join(probs, "; "))
		}
		var own struct {
			Staedte   []json.RawMessage `json:"staedte"`
			Missionen []json.RawMessage `json:"missionen"`
		}
		_ = json.Unmarshal(proj, &own)
		if len(own.Staedte) > 0 || len(own.Missionen) > 0 {
			logf("⚠ Story-Patch mit eigenen Städten oder Missionen: Silver Dawn lässt ihn trotzdem nur mit Spielständen des Originals weiterspielen")
		}
	}
	res := &ModResult{}
	seen := map[string]bool{}
	for i, clean := range cleans {
		region, isClean, err := romBase(clean)
		if err != nil {
			return nil, err
		}
		if seen[region] {
			continue
		}
		if !isClean && i > 0 {
			logf("Fassung %s: die ROM ist verändert, nur die erste wird gebaut", region)
			continue
		}
		seen[region] = true
		if len(cleans) > 1 {
			logf("━━ Fassung %s (%s) ━━", region, regionGame(region))
		}
		var p *texPack
		if i == 0 {
			p = pack
		}
		rom, err := buildAllSafePack(clean, proj, logf, p)
		if err != nil {
			return nil, fmt.Errorf("Fassung %s: %w", region, err)
		}
		logf("Patch erstellen (%s) …", region)
		patch := vcdiffEncode(clean, rom)
		if chk, err := vcdiffDecode(clean, patch); err != nil || !bytes.Equal(chk, rom) {
			return nil, fmt.Errorf("Fassung %s: der Patch ergibt nicht die gebaute ROM", region)
		}
		res.Builds = append(res.Builds, ModBuild{Region: region, Clean: clean, ROM: rom, Patch: patch})
		if !isClean {
			logf("Hinweis: Die ROM ist schon verändert; der Patch passt nur zu genau dieser ROM, die andere Fassung wird nicht gebaut.")
			break
		}
	}
	if len(res.Builds) == 0 {
		return nil, errors.New("keine ROM zum Bauen")
	}
	if len(res.Builds) == 1 && sha1Hex(res.Builds[0].Clean) == cleanSHA1Of(res.Builds[0].Region) {
		for _, r := range []string{"EU", "US"} {
			if !seen[r] {
				res.Missing = append(res.Missing, r)
			}
		}
	}
	base := modFileBase(mi.Name)
	res.Base = base
	m := ModManifest{Format: modFormat, FormatVersion: modFormatVersion, ID: modID(mi.Name), Name: mi.Name,
		Author: strings.TrimSpace(mi.Author), Version: mi.Version, Update: strings.TrimSpace(mi.Update), Kind: mi.Kind,
		Built: time.Now().UTC().Format("2006-01-02")}
	if m.Name == "" {
		m.Name = "Silver Dusk"
	}
	for k, v := range mi.Description {
		if v = strings.TrimSpace(v); v != "" && trLangOK(k) {
			if m.Description == nil {
				m.Description = map[string]string{}
			}
			m.Description[k] = v
		}
	}
	for _, b := range res.Builds {
		m.Patches = append(m.Patches, ModPatch{Release: b.Region, Game: regionGame(b.Region), File: base + "_" + b.Region + ".xdelta",
			Size: len(b.Patch), SHA1: sha1Hex(b.Patch), Source: sha1Hex(b.Clean), Target: sha1Hex(b.ROM)})
	}
	sort.Slice(m.Patches, func(i, j int) bool { return m.Patches[i].Release < m.Patches[j].Release })
	res.Manifest = m
	for _, r := range res.Missing {
		logf("⚠ Fassung %s nicht gebaut: es fehlt die unveränderte ROM %s (%s). Wähle sie im Reiter „Projekt“ → „Fassungen“, dann baut „Mod erstellen“ beide.", r, regionName2(r), regionGame(r))
	}
	return res, nil
}

// regionName2: a release for people.
func regionName2(region string) string {
	if region == "US" {
		return "USA/Australien"
	}
	return "Europa"
}

// ManifestJSON: the manifest as written (indented, with a newline).
func (res *ModResult) ManifestJSON() []byte {
	b, _ := json.MarshalIndent(res.Manifest, "", "  ")
	return append(b, '\n')
}

// patchOf: the patch of a release.
func (res *ModResult) patchOf(region string) []byte {
	for _, b := range res.Builds {
		if b.Region == region {
			return b.Patch
		}
	}
	return nil
}

// Package: the .sdmod zip (mod.json and the patches; stored, as the
// patches hardly shrink).
func (res *ModResult) Package() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	put := func(name string, data []byte, deflate bool) error {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		if deflate {
			h.Method = zip.Deflate
		}
		h.Modified = time.Now().UTC()
		w, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	if err := put("mod.json", res.ManifestJSON(), true); err != nil {
		return nil, err
	}
	for _, p := range res.Manifest.Patches {
		if err := put(p.File, res.patchOf(p.Release), false); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteFiles writes the patches, the manifest and the package into dir;
// the paths written.
func (res *ModResult) WriteFiles(dir string) ([]string, error) {
	var out []string
	write := func(name string, data []byte) error {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
		out = append(out, p)
		return nil
	}
	for _, p := range res.Manifest.Patches {
		if err := write(p.File, res.patchOf(p.Release)); err != nil {
			return out, err
		}
	}
	base := res.Base
	if err := write(base+modManifestExt, res.ManifestJSON()); err != nil {
		return out, err
	}
	pk, err := res.Package()
	if err != nil {
		return out, err
	}
	return out, write(base+modPackageExt, pk)
}

// ---------------------------------------------------------------------
// Checking a mod release before it is published (silverdusk --check-mod).

// readModRelease reads a manifest and its patches: from a .sdmod, a
// .sdmod.json (patches beside it) or a folder with one .sdmod.json.
func readModRelease(path string) (ModManifest, map[string][]byte, error) {
	var m ModManifest
	files := map[string][]byte{}
	st, err := os.Stat(path)
	if err != nil {
		return m, nil, err
	}
	var mj []byte
	switch {
	case st.IsDir():
		ms, _ := filepath.Glob(filepath.Join(path, "*"+modManifestExt))
		if len(ms) != 1 {
			return m, nil, fmt.Errorf("%s: %d .sdmod.json gefunden, erwartet genau eine", path, len(ms))
		}
		path = ms[0]
		fallthrough
	case strings.HasSuffix(strings.ToLower(path), ".json"):
		if mj, err = os.ReadFile(path); err != nil {
			return m, nil, err
		}
		if err := json.Unmarshal(mj, &m); err != nil {
			return m, nil, fmt.Errorf("%s: %w", path, err)
		}
		for _, p := range m.Patches {
			if d, err := os.ReadFile(filepath.Join(filepath.Dir(path), filepath.Base(p.File))); err == nil {
				files[p.File] = d
			}
		}
	default:
		zr, err := zip.OpenReader(path)
		if err != nil {
			return m, nil, err
		}
		defer zr.Close()
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				return m, nil, err
			}
			var b bytes.Buffer
			_, err = b.ReadFrom(rc)
			rc.Close()
			if err != nil {
				return m, nil, err
			}
			if f.Name == "mod.json" {
				mj = b.Bytes()
			} else {
				files[f.Name] = b.Bytes()
			}
		}
		if mj == nil {
			return m, nil, errors.New("im Paket fehlt mod.json")
		}
		if err := json.Unmarshal(mj, &m); err != nil {
			return m, nil, fmt.Errorf("mod.json: %w", err)
		}
	}
	return m, files, nil
}

// checkModRelease: what is wrong with a mod release, nothing when it is
// ready to publish. roms (optional) are clean ROMs: each patch for one of
// them is applied and the result checked against its target SHA-1.
func checkModRelease(m ModManifest, files map[string][]byte, roms [][]byte) []string {
	var probs []string
	bad := func(f string, a ...any) { probs = append(probs, fmt.Sprintf(f, a...)) }
	if m.Format != modFormat || m.FormatVersion != modFormatVersion {
		bad("format/formatVersion: %q/%d, erwartet %q/%d", m.Format, m.FormatVersion, modFormat, modFormatVersion)
	}
	if strings.TrimSpace(m.Name) == "" || m.ID == "" {
		bad("Name oder id fehlt")
	}
	if !modVersionOK(m.Version) {
		bad("Version %q ist keine Major.Minor.Patch-Version", m.Version)
	}
	if err := modUpdateOK(m.Update); err != nil {
		bad("%v", err)
	}
	have := map[string]ModPatch{}
	for _, p := range m.Patches {
		if p.Release != "EU" && p.Release != "US" || p.Game != regionGame(p.Release) {
			bad("Patch %s: Fassung %q / Spiel %q passen nicht", p.File, p.Release, p.Game)
			continue
		}
		if _, dup := have[p.Release]; dup {
			bad("Fassung %s doppelt", p.Release)
		}
		have[p.Release] = p
		if p.File == "" || filepath.Base(p.File) != p.File {
			bad("Patch %q: nur ein Dateiname, ohne Ordner", p.File)
			continue
		}
		if p.URL != "" {
			if u, err := url.Parse(p.URL); err != nil || u.Scheme != "https" {
				bad("Patch %s: url muss https sein", p.File)
			}
		}
		d, ok := files[p.File]
		if !ok {
			bad("Patch %s fehlt", p.File)
			continue
		}
		if sha1Hex(d) != p.SHA1 || len(d) != p.Size {
			bad("Patch %s: SHA-1 oder Größe stimmt nicht mit dem Manifest überein", p.File)
		}
		if p.Source != cleanSHA1Of(p.Release) {
			bad("Patch %s: nicht aus der unveränderten ROM %s gebaut (Quelle %s)", p.File, p.Game, p.Source)
		}
		for _, rom := range roms {
			if sha1Hex(rom) != p.Source {
				continue
			}
			out, err := vcdiffDecode(rom, d)
			if err != nil {
				bad("Patch %s lässt sich nicht anwenden: %v", p.File, err)
			} else if sha1Hex(out) != p.Target {
				bad("Patch %s ergibt nicht die ROM des Manifests (SHA-1 %s statt %s)", p.File, sha1Hex(out), p.Target)
			}
		}
	}
	for _, r := range []string{"EU", "US"} {
		if _, ok := have[r]; !ok {
			bad("Patch für die Fassung %s (%s) fehlt: ein Release braucht beide", r, regionGame(r))
		}
	}
	return probs
}

// checkModCmd: silverdusk --check-mod <package|manifest|folder> [clean ROMs…]
func checkModCmd(args []string) int {
	if len(args) < 1 {
		fmt.Println("silverdusk --check-mod <Mod.sdmod | Mod.sdmod.json | Ordner> [EU-ROM] [US-ROM]")
		return 2
	}
	m, files, err := readModRelease(args[0])
	if err != nil {
		fmt.Println("✕", err)
		return 1
	}
	var roms [][]byte
	for _, p := range args[1:] {
		d, err := os.ReadFile(p)
		if err != nil {
			fmt.Println("✕", err)
			return 1
		}
		roms = append(roms, d)
	}
	fmt.Printf("%s %s (%s)\n", m.Name, m.Version, m.ID)
	probs := checkModRelease(m, files, roms)
	for _, p := range probs {
		fmt.Println("✕", p)
	}
	if len(probs) > 0 {
		return 1
	}
	for _, p := range m.Patches {
		fmt.Printf("✓ %s: %s (%d KB)\n", p.Release, p.File, p.Size>>10)
	}
	if len(roms) == 0 {
		fmt.Println("(ohne ROMs: die Patches wurden nicht angewendet)")
	}
	fmt.Println("✓ bereit zum Veröffentlichen")
	return 0
}

// buildModCmd: silverdusk --build-mod <project.json> <outdir> <clean ROM> [clean ROM]
func buildModCmd(args []string) int {
	if len(args) < 3 {
		fmt.Println("silverdusk --build-mod <Projekt.json> <Ausgabeordner> <ROM> [zweite ROM]")
		return 2
	}
	proj, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Println(err)
		return 1
	}
	var cleans [][]byte
	for _, p := range args[2:] {
		d, err := os.ReadFile(p)
		if err != nil {
			fmt.Println(err)
			return 1
		}
		cleans = append(cleans, d)
	}
	res, err := BuildMod(cleans, proj, func(f string, a ...any) { fmt.Printf(f+"\n", a...) }, nil)
	if err != nil {
		fmt.Println("✕", err)
		return 1
	}
	if err := os.MkdirAll(args[1], 0o755); err != nil {
		fmt.Println(err)
		return 1
	}
	paths, err := res.WriteFiles(args[1])
	for _, p := range paths {
		fmt.Println("→", p)
	}
	if err != nil {
		fmt.Println("✕", err)
		return 1
	}
	return 0
}

// storyPatchFlags: the flags a story patch sets that the game itself uses
// (scenes' and triggers' own flags, flag steps, given items, vortexes that
// come or go, placed bosses), as "Szene „…“: 0x711". Flags it only reads (a scene's
// condition) may be the game's own: they say how far the player is.
//
// place names a Dark Dawn place (an area number) in words; nil: "Ort dd:N".
func storyPatchFlags(proj []byte, place func(area int) string) []string {
	var pr struct {
		Story []struct {
			Name      string         `json:"name"`
			ID        string         `json:"id"`
			Merker    int            `json:"merker"`
			AusMerker int            `json:"ausMerker"`
			Szene     []SzeneSchritt `json:"szene"`
		} `json:"story"`
		DDOrte []struct {
			Ort         string         `json:"ort"`
			SzeneMerker int            `json:"szeneMerker"`
			Szene       []SzeneSchritt `json:"szene"`
			Ausloeser   []struct {
				Merker int            `json:"merker"`
				Setzt  int            `json:"setzt"`
				Szene  []SzeneSchritt `json:"szene"`
			} `json:"ausloeser"`
			Figuren []struct {
				ID    string         `json:"id"`
				Szene []SzeneSchritt `json:"szene"`
			} `json:"figuren"`
		} `json:"ddOrte"`
		Bosse []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			Merker     int    `json:"merker"`
			ZoneMerker int    `json:"zoneMerker"`
			Aus        bool   `json:"aus"`
		} `json:"bosse"`
	}
	_ = json.Unmarshal(proj, &pr)
	var out []string
	seen := map[string]bool{}
	bad := func(where string, f int) {
		if f > 0 && !missionFlagOK(f) {
			s := fmt.Sprintf("%s: %#x", where, f)
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	steps := func(where string, st []SzeneSchritt) {
		for _, x := range st {
			if x.Art == "merker" || x.Art == "gegenstand" || x.Art == "muenzen" || x.Art == "wirbel" {
				bad(where, x.Merker)
			}
		}
	}
	for _, s := range pr.Story {
		w := "Szene „" + s.Name + "“"
		if s.Name == "" {
			w = "Szene " + s.ID
		}
		bad(w, s.Merker)
		bad(w, s.AusMerker)
		steps(w, s.Szene)
	}
	for _, o := range pr.DDOrte {
		w := "Ort " + o.Ort
		if a, err := strconv.Atoi(strings.TrimPrefix(o.Ort, "dd:")); err == nil && place != nil {
			if n := place(a); n != "" {
				w = "Ort „" + n + "“"
			}
		}
		bad(w, o.SzeneMerker)
		steps(w, o.Szene)
		for _, a := range o.Ausloeser {
			bad(w, a.Merker)
			bad(w, a.Setzt)
			steps(w, a.Szene)
		}
		for _, f := range o.Figuren {
			steps(w+" "+f.ID, f.Szene)
		}
	}
	// a placed boss sets its flag when it is won, and its circle's flag
	for _, b := range pr.Bosse {
		if b.Aus {
			continue
		}
		w := "Boss „" + b.Name + "“"
		if b.Name == "" {
			w = "Boss " + b.ID
		}
		bad(w, b.Merker)
		bad(w, b.ZoneMerker)
	}
	return out
}
