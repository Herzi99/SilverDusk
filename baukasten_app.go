package main

// The Baukasten (town builder) inside the DawnLab app: /baukasten serves the
// editor, /api/bk/data gives it the parts from the opened ROM and
// /api/bk/build builds the game next to the opened ROM file.

import (
	"embed"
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
func (a *App) cleanROMFile() (string, []byte, error) {
	a.mu.Lock()
	path := ""
	if a.rom != nil {
		path = a.rom.Path
	}
	a.mu.Unlock()
	if path == "" {
		return "", nil, errors.New("Öffne in DawnLab zuerst die ROM von Golden Sun: Dark Dawn")
	}
	d, err := os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	if h := sha1Hex(d); h != cleanEUSHA1 && h != cleanUSSHA1 {
		return "", nil, errors.New("Die geöffnete ROM ist verändert. Der Baukasten braucht die unveränderte Sicherung (Europa oder USA/Australien)")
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
	mux.HandleFunc("/api/bk/build", func(w http.ResponseWriter, r *http.Request) {
		proj, _ := io.ReadAll(r.Body)
		path, clean, err := a.cleanROMFile()
		if err != nil {
			fail(w, err)
			return
		}
		var lines []string
		logf := func(f string, x ...any) { lines = append(lines, fmt.Sprintf(f, x...)) }
		rom, err := BuildAll(clean, proj, logf)
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error(), "log": lines})
			return
		}
		region := "EU"
		if sha1Hex(clean) == cleanUSSHA1 {
			region = "US"
		}
		base := filepath.Join(filepath.Dir(path), "SilverDusk_"+region)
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
