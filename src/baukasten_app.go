package main

// The Baukasten (town builder) inside the Silver Dusk app: / serves the
// editor, /api/bk/data gives it the parts from the opened ROM and
// /api/bk/build builds the game next to the opened ROM file.

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed web/baukasten.html
var bkFS embed.FS

var bkCache struct {
	sync.Mutex
	path string
	data []byte
}

// cleanROMFile reads the opened ROM from disk again (the app may hold
// unsaved changes in memory) and checks that it is an unchanged dump.
// rememberBase notes a ROM the builder may build from (clean, or changed by
// another tool), so a ROM built from it later can find it again.
func (a *App) rememberBase(path string, d []byte) {
	if _, _, err := romBase(d); err != nil {
		return
	}
	if a.cfg.BaseROMs == nil {
		a.cfg.BaseROMs = map[string]string{}
	}
	if p, err := filepath.Abs(path); err == nil {
		path = p
	}
	a.cfg.BaseROMs[sha1Hex(d)] = path
}

// cleanROMFile gives the ROM to build from: the opened one, or for a ROM
// built by the Baukasten the ROM it was built from.
func (a *App) cleanROMFile() (string, []byte, error) {
	a.mu.Lock()
	path := ""
	if a.rom != nil {
		path = a.rom.Path
	}
	a.mu.Unlock()
	if path == "" {
		return "", nil, errors.New("Öffne zuerst die ROM von Golden Sun: Dark Dawn")
	}
	d, err := os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	if base, _, ok := sdMarkRead(d); ok {
		a.mu.Lock()
		bp := a.cfg.BaseROMs[base]
		a.mu.Unlock()
		if bp != "" {
			if bd, err := os.ReadFile(bp); err == nil && sha1Hex(bd) == base {
				return bp, bd, nil
			}
		}
		return "", nil, errors.New("Diese ROM wurde mit dem Baukasten gebaut. Öffne einmal die ROM, aus der sie entstanden ist (meist die unveränderte Sicherung). Silver Dusk merkt sie sich, danach kannst du wieder die gebaute ROM öffnen")
	}
	if _, _, err := romBase(d); err != nil {
		return "", nil, err
	}
	return path, d, nil
}

func (a *App) routesBaukasten(mux *http.ServeMux) {
	mux.HandleFunc("/baukasten", func(w http.ResponseWriter, r *http.Request) {
		b, _ := bkFS.ReadFile("web/baukasten.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
	mux.HandleFunc("/api/bk/data", func(w http.ResponseWriter, r *http.Request) {
		path, clean, err := a.cleanROMFile()
		if err != nil {
			fail(w, err)
			return
		}
		bkCache.Lock()
		defer bkCache.Unlock()
		if bkCache.path != path {
			rom, err := LoadROMBytes(clean)
			if err != nil {
				fail(w, err)
				return
			}
			d, err := BaukastenData(rom)
			if err != nil {
				fail(w, err)
				return
			}
			bkCache.path, bkCache.data = path, d
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(bkCache.data)
	})
	// the project inside the opened ROM, if it was built by the Baukasten
	mux.HandleFunc("/api/bk/romproject", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		var d []byte
		if a.rom != nil {
			d = a.rom.Data
		}
		a.mu.Unlock()
		base, proj, ok := sdMarkRead(d)
		writeJSON(w, map[string]any{"built": ok, "base": base, "project": string(proj)})
	})
	// the Übersetzungen page: list, export, import (uebersetzung.go)
	mux.HandleFunc("/api/bk/texte", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Op   string          `json:"op"`
			Proj json.RawMessage `json:"proj"`
			Arg  string          `json:"arg"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		out, err := texteAPI(req.Op, req.Proj, []byte(req.Arg))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]string{"data": string(out)})
	})
	mux.HandleFunc("/api/bk/build", func(w http.ResponseWriter, r *http.Request) {
		proj, _ := io.ReadAll(r.Body)
		path, clean, err := a.cleanROMFile()
		if err != nil {
			fail(w, err)
			return
		}
		var lines []string
		logf := func(f string, x ...any) { lines = append(lines, fmt.Sprintf(f, x...)) }
		// the target (emulator.go): the project's buildTarget, or ?ziel=
		target := buildTargetOf(proj)
		if z := r.URL.Query().Get("ziel"); z != "" {
			target = targetSilverDawn
			if z == targetEmulator {
				target = targetEmulator
			}
			proj = withBuildTarget(proj, target)
		}
		var pack *texPack
		if usesPlaceholders(proj) && target != targetEmulator {
			pack = newTexPack()
		}
		rom, notes, err := buildAllSafeNotes(clean, proj, logf, pack)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error(), "log": lines, "ziel": target})
			return
		}
		region, _, _ := romBase(clean)
		base := filepath.Join(filepath.Dir(path), targetFileBase(region, target))
		if r.URL.Query().Get("pruefen") == "1" { // the check alone: nothing written
			writeJSON(w, map[string]any{"log": lines, "hinweise": notes, "ziel": target, "region": region})
			return
		}
		// The full pictures of the placeholders, beside the ROM, where
		// Silver Dawn looks for them (<ROM name>.textures).
		_ = os.RemoveAll(base + ".textures")
		if pack != nil && len(pack.Files) > 0 {
			if err := pack.write(base + ".textures"); err != nil {
				fail(w, err)
				return
			}
			lines = append(lines, fmt.Sprintf("Texturen für Silver Dawn: %d Platzhalter, %d KB Texturspeicher gespart, die Bilder in %s",
				pack.Made, pack.SavedKB, filepath.Base(base)+".textures"))
		}
		patch := vcdiffEncode(clean, rom)
		if err := os.WriteFile(base+".nds", rom, 0644); err != nil {
			fail(w, err)
			return
		}
		if err := os.WriteFile(base+".xdelta", patch, 0644); err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]any{"log": lines, "rom": base + ".nds", "patch": base + ".xdelta",
			"region": region, "ziel": target, "hinweise": notes, "patchKB": len(patch) >> 10, "name": strings.TrimSuffix(filepath.Base(path), ".nds")})
	})
	// the last build of a target as a file package for other patchers
	// (export.go): next to the built ROM, as <name>.sdexport
	mux.HandleFunc("/api/bk/export", func(w http.ResponseWriter, r *http.Request) {
		path, clean, err := a.cleanROMFile()
		if err != nil {
			fail(w, err)
			return
		}
		target := targetSilverDawn
		if r.URL.Query().Get("ziel") == targetEmulator {
			target = targetEmulator
		}
		region, _, _ := romBase(clean)
		base := filepath.Join(filepath.Dir(path), targetFileBase(region, target))
		rom, err := os.ReadFile(base + ".nds")
		if err != nil {
			fail(w, fmt.Errorf("erst die Mod bauen (%s fehlt)", filepath.Base(base)+".nds"))
			return
		}
		x, err := MakeExport(clean, rom)
		if err != nil {
			fail(w, err)
			return
		}
		z, err := x.ZipBytes()
		if err == nil {
			err = writeFileAtomic(base+exportExt, z)
		}
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]any{"path": base + exportExt, "files": len(x.Manifest.Files), "kb": len(z) >> 10})
	})
}

// buildAllSafe runs BuildAll and turns a panic into an error, so a bug in the
// build shows the user a clear message instead of breaking the connection.
// The browser build (wasm_main.go) catches panics the same way.
func buildAllSafe(clean, proj []byte, logf func(string, ...any)) (rom []byte, err error) {
	return buildAllSafePack(clean, proj, logf, nil)
}

func buildAllSafePack(clean, proj []byte, logf func(string, ...any), pack *texPack) (rom []byte, err error) {
	rom, _, err = buildAllSafeNotes(clean, proj, logf, pack)
	return rom, err
}

// buildAllSafeNotes is buildAllSafePack with the notes of the emulator check.
func buildAllSafeNotes(clean, proj []byte, logf func(string, ...any), pack *texPack) (rom []byte, notes []emuNote, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("Interner Fehler beim Bauen: %v", e)
		}
	}()
	return BuildAllNotes(clean, proj, logf, pack)
}

// usesPlaceholders: whether the project wants placeholder textures (for
// Silver Dawn; on unless "placeholderTextures": false).
func usesPlaceholders(proj []byte) bool {
	var p struct {
		Placeholder *bool `json:"placeholderTextures"`
	}
	_ = json.Unmarshal(proj, &p)
	return p.Placeholder == nil || *p.Placeholder
}
