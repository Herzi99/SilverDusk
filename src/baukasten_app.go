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
	"strconv"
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
		return "", nil, errors.New("Diese ROM wurde mit dem Baukasten gebaut. Öffne einmal die ROM, aus der sie entstanden ist (meist die unveränderte Sicherung). " + appName() + " merkt sie sich, danach kannst du wieder die gebaute ROM öffnen")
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
	// /api/bk/ddmap?area=N: the top view and people of one of Dark Dawn's
	// own places for "Aus Orten bauen" (the browser version makes the same
	// with the ROM it holds; ddplaces.go)
	mux.HandleFunc("/api/bk/ddmap", func(w http.ResponseWriter, r *http.Request) {
		area, err := strconv.Atoi(r.URL.Query().Get("area"))
		if err != nil {
			fail(w, errors.New("no area"))
			return
		}
		path, clean, err := a.cleanROMFile()
		if err != nil {
			fail(w, err)
			return
		}
		bkMapROM.Lock()
		defer bkMapROM.Unlock()
		if bkMapROM.path != path || bkMapROM.rom == nil {
			rom, err := LoadROMBytes(clean)
			if err != nil {
				fail(w, err)
				return
			}
			if err := useMapLayout(rom); err != nil {
				fail(w, err)
				return
			}
			bkMapROM.path, bkMapROM.rom = path, rom
		}
		m, err := ddMapData(bkMapROM.rom, area)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, m)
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
	// the story builder's play button (szenentest.go): saved games to start
	// from, and a test ROM that Silver Dawn starts right away
	mux.HandleFunc("/api/bk/spielstaende", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		cfg := a.cfg
		a.mu.Unlock()
		writeJSON(w, map[string]any{"saves": silverDawnSaves(cfg), "silverDawn": silverDawnProgram(cfg), "set": cfg.SilverDawn})
	})
	mux.HandleFunc("/api/bk/silverdawn", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		a.cfg.SilverDawn = strings.TrimSpace(req.Path)
		a.saveConfig()
		cfg := a.cfg
		a.mu.Unlock()
		writeJSON(w, map[string]any{"silverDawn": silverDawnProgram(cfg)})
	})
	mux.HandleFunc("/api/bk/szenetest", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Proj json.RawMessage `json:"proj"`
			ID   string          `json:"id"`
			Save string          `json:"save"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		path, clean, err := a.cleanROMFile()
		if err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		cfg := a.cfg
		a.mu.Unlock()
		res, err := a.playScene(cfg, path, clean, req.Proj, req.ID, req.Save)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error(), "log": res["log"]})
			return
		}
		writeJSON(w, res)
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
		var pack *texPack
		if usesPlaceholders(proj) {
			pack = newTexPack()
		}
		rom, err := buildAllSafePack(clean, proj, logf, pack)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error(), "log": lines})
			return
		}
		region, _, _ := romBase(clean)
		base := filepath.Join(filepath.Dir(path), "SilverDusk_"+region)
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
			"region": region, "patchKB": len(patch) >> 10, "name": strings.TrimSuffix(filepath.Base(path), ".nds")})
	})
}

// buildAllSafe runs BuildAll and turns a panic into an error, so a bug in the
// build shows the user a clear message instead of breaking the connection.
// The browser build (wasm_main.go) catches panics the same way.
func buildAllSafe(clean, proj []byte, logf func(string, ...any)) (rom []byte, err error) {
	return buildAllSafePack(clean, proj, logf, nil)
}

func buildAllSafePack(clean, proj []byte, logf func(string, ...any), pack *texPack) (rom []byte, err error) {
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("Interner Fehler beim Bauen: %v", e)
		}
	}()
	return BuildAllPack(clean, proj, logf, pack)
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

// the ROM the app keeps loaded for /api/bk/ddmap
var bkMapROM struct {
	sync.Mutex
	path string
	rom  *ROM
}
