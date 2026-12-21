package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Silver Dawn Story Patch keeps its project in its own folder and tells the
// page its name; Silver Dusk's page stays as it is.
func TestStoryPatchProjekt(t *testing.T) {
	old := appVariant
	defer func() { appVariant = old }()
	appVariant = ""
	if appName() != "Silver Dusk" || configFolder() != "silverdusk" || string(storyPatchPage([]byte("<head>x"))) != "<head>x" {
		t.Fatal("Silver Dusk changed")
	}
	appVariant = "storypatch"
	if appName() != "Silver Dawn Story Patch" || configFolder() != "SilverDawnStoryPatch" {
		t.Fatal("name or folder")
	}
	if !strings.Contains(string(storyPatchPage([]byte("<html><head><title>"))), `window.SD_VARIANT="storypatch"`) {
		t.Fatal("page not marked")
	}
	dir := t.TempDir()
	a := &App{cfgPath: filepath.Join(dir, "SilverDawnStoryPatch", "config.json")}
	mux := http.NewServeMux()
	a.routesStoryPatch(mux)
	get := func() map[string]json.RawMessage {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/sp/projekt", nil))
		var m map[string]json.RawMessage
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatal(err, w.Body.String())
		}
		return m
	}
	if _, ok := get()["projekt"]; ok {
		t.Fatal("no project yet")
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/sp/projekt", strings.NewReader(`{"staedte":[],"story":[{"id":"s1"}]}`)))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if string(get()["projekt"]) != `{"staedte":[],"story":[{"id":"s1"}]}` {
		t.Fatal("project not read back")
	}
	if _, err := os.Stat(filepath.Join(dir, "SilverDawnStoryPatch", "projekt.json")); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/api/sp/projekt", strings.NewReader(`{broken`)))
	if w.Code == 200 {
		t.Fatal("broken JSON written")
	}
}
