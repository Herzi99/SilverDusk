package main

// Silver Dawn Story Patch: the same program as Silver Dusk with its own name,
// built by build.sh with -ldflags "-X main.appVariant=storypatch" into
// SilverDawnStoryPatch.exe. It has all of Silver Dusk's tabs but opens on the
// Story tab, keeps its settings in a folder of its own (so its last ROM and
// project never mix with Silver Dusk's) and saves the open project there as
// well: the page lives on a new port at every start, so the browser's own
// storage would forget it.
//
//   Windows: %AppData%\SilverDawnStoryPatch\config.json, projekt.json
//   Linux:   ~/.config/SilverDawnStoryPatch/…

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// appVariant: "" for Silver Dusk, "storypatch" for Silver Dawn Story Patch
var appVariant string

func isStoryPatch() bool { return appVariant == "storypatch" }

// appName is the program's name in windows and messages.
func appName() string {
	if isStoryPatch() {
		return "Silver Dawn Story Patch"
	}
	return "Silver Dusk"
}

// configFolder is the folder name under the user's settings folder.
func configFolder() string {
	if isStoryPatch() {
		return "SilverDawnStoryPatch"
	}
	return "silverdusk"
}

// storyPatchPage tells the builder page which program it is in.
func storyPatchPage(page []byte) []byte {
	if !isStoryPatch() {
		return page
	}
	return bytes.Replace(page, []byte("<head>"), []byte(`<head><script>window.SD_VARIANT="storypatch"</script>`), 1)
}

// routesStoryPatch: /api/sp/projekt reads (GET) and writes (POST) the open
// project of Silver Dawn Story Patch.
func (a *App) routesStoryPatch(mux *http.ServeMux) {
	mux.HandleFunc("/api/sp/projekt", func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(filepath.Dir(a.cfgPath), "projekt.json")
		if r.Method == http.MethodPost {
			b, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
			if err != nil || !json.Valid(b) {
				fail(w, errBadProject)
				return
			}
			os.MkdirAll(filepath.Dir(path), 0755)
			tmp := path + ".tmp"
			if err := os.WriteFile(tmp, b, 0644); err != nil {
				fail(w, err)
				return
			}
			if err := os.Rename(tmp, path); err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, map[string]interface{}{"ok": true, "path": path})
			return
		}
		b, err := os.ReadFile(path)
		if err != nil || !json.Valid(b) {
			writeJSON(w, map[string]interface{}{"path": path})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"path":`))
		p, _ := json.Marshal(path)
		w.Write(p)
		w.Write([]byte(`,"projekt":`))
		w.Write(b)
		w.Write([]byte(`}`))
	})
}

type spError string

func (e spError) Error() string { return string(e) }

const errBadProject = spError("Das Projekt ist kein gültiges JSON")
