package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModFields(t *testing.T) {
	for v, ok := range map[string]bool{"1.0.0": true, "0.2.10": true, "1.3.0-beta.2": true, "1.0": false, "01.0.0": false, "v1.0.0": false, "": false} {
		if modVersionOK(v) != ok {
			t.Errorf("version %q: %v", v, !ok)
		}
	}
	for u, ok := range map[string]bool{"": true, "https://github.com/Herzi99/MeineMod": true, "https://github.com/a/b/releases": true,
		"github:a/b": true, "https://example.org/mods/x.sdmod.json": true, "http://example.org/x.sdmod.json": false,
		"https://github.com/a": false, "https://example.org/x.zip": false, "github:a": false, "file:///x.json": false} {
		if (modUpdateOK(u) == nil) != ok {
			t.Errorf("update source %q: %v", u, !ok)
		}
	}
	if modFileBase("Dennis' Stadt") != "Dennis_Stadt" || modFileBase("") != "SilverDusk" || modFileBase("Größe 2") != "Größe_2" {
		t.Error(modFileBase("Dennis' Stadt"), modFileBase(""), modFileBase("Größe 2"))
	}
	if modID("Dennis' Städte!") != "dennis-staedte" || modID("") != "silverdusk-mod" {
		t.Error(modID("Dennis' Städte!"))
	}
	if _, err := modReadInfo([]byte(`{"modVersion":"2"}`)); err == nil {
		t.Error("version 2 accepted")
	}
	if mi, err := modReadInfo([]byte(`{}`)); err != nil || mi.Version != "1.0.0" {
		t.Error("default version", mi.Version, err)
	}
}

// fakeRelease: a manifest and patches made from two small "ROMs" (the
// check does not look into them, only at names and SHA-1s).
func fakeRelease() *ModResult {
	res := &ModResult{Base: "Probe"}
	for _, r := range []string{"EU", "US"} {
		clean := []byte("clean " + r)
		rom := []byte("built " + r + " with more bytes")
		res.Builds = append(res.Builds, ModBuild{Region: r, Clean: clean, ROM: rom, Patch: vcdiffEncode(clean, rom)})
	}
	res.Manifest = ModManifest{Format: modFormat, FormatVersion: modFormatVersion, ID: "probe", Name: "Probe", Version: "1.0.0",
		Update: "https://github.com/a/b"}
	for _, b := range res.Builds {
		res.Manifest.Patches = append(res.Manifest.Patches, ModPatch{Release: b.Region, Game: regionGame(b.Region), File: "Probe_" + b.Region + ".xdelta",
			Size: len(b.Patch), SHA1: sha1Hex(b.Patch), Source: cleanSHA1Of(b.Region), Target: sha1Hex(b.ROM)})
	}
	return res
}

func TestModReleaseCheck(t *testing.T) {
	res := fakeRelease()
	dir := t.TempDir()
	paths, err := res.WriteFiles(dir)
	if err != nil || len(paths) != 4 {
		t.Fatal(paths, err)
	}
	for _, p := range []string{filepath.Join(dir, "Probe.sdmod"), filepath.Join(dir, "Probe.sdmod.json"), dir} {
		m, files, err := readModRelease(p)
		if err != nil {
			t.Fatal(p, err)
		}
		if probs := checkModRelease(m, files, nil); len(probs) != 0 {
			t.Errorf("%s: %v", p, probs)
		}
	}
	// one patch missing: refused
	os.Remove(filepath.Join(dir, "Probe_US.xdelta"))
	m, files, _ := readModRelease(filepath.Join(dir, "Probe.sdmod.json"))
	probs := checkModRelease(m, files, nil)
	if len(probs) != 1 || !strings.Contains(probs[0], "Probe_US.xdelta fehlt") {
		t.Error(probs)
	}
	// a manifest with only one release: refused
	m.Patches = m.Patches[:1]
	if probs := checkModRelease(m, files, nil); len(probs) != 1 || !strings.Contains(probs[0], "Fassung US") {
		t.Error(probs)
	}
	// a changed patch: its SHA-1 does not fit
	files["Probe_EU.xdelta"] = append([]byte(nil), files["Probe_EU.xdelta"]...)
	files["Probe_EU.xdelta"][len(files["Probe_EU.xdelta"])-1] ^= 1
	if probs := checkModRelease(m, files, nil); len(probs) < 1 {
		t.Error("changed patch accepted")
	}
}

func TestStoryPatchFlags(t *testing.T) {
	ok := []byte(`{"modArt":"story","story":[{"id":"s1","name":"A","merker":4200,"ausMerker":4201,"szene":[{"art":"merker","merker":7200},{"art":"gegenstand","merker":4300}]}],
		"ddOrte":[{"ort":"dd:23","ausloeser":[{"merker":4400,"setzt":4401,"bedingung":1809}]}]}`)
	if p := storyPatchFlags(ok, nil); len(p) != 0 {
		t.Error(p)
	}
	bad := []byte(`{"story":[{"id":"s1","name":"A","merker":1809,"szene":[{"art":"merker","merker":100}]}],
		"ddOrte":[{"ort":"dd:23","ausloeser":[{"merker":4400,"setzt":5200}]}]}`)
	if p := storyPatchFlags(bad, nil); len(p) != 3 {
		t.Error(p)
	}
	// a placed boss's flags (won, its circle)
	if p := storyPatchFlags([]byte(`{"bosse":[{"id":"b1","name":"W","merker":4300,"zoneMerker":100}]}`), nil); len(p) != 1 || !strings.Contains(p[0], "Boss „W“") {
		t.Error(p)
	}
	// a vortex's step sets its flag too; the place in words when the names are known
	vortex := []byte(`{"ddOrte":[{"ort":"dd:65","szene":[{"art":"wirbel","wirbel":"w1","merker":2100}]}]}`)
	if p := storyPatchFlags(vortex, func(a int) string { return map[int]string{65: "Höhle"}[a] }); len(p) != 1 || !strings.Contains(p[0], "Ort „Höhle“") {
		t.Error(p)
	}
	if _, err := BuildMod(nil, []byte(`{"modArt":"story","story":[{"id":"s","merker":100}]}`), nil, nil); err == nil || !strings.Contains(err.Error(), "Story-Patch") {
		t.Error(err)
	}
	if _, err := BuildMod(nil, []byte(`{"modArt":"stadt"}`), nil, nil); err == nil {
		t.Error("unknown kind accepted")
	}
}
