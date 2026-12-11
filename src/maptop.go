package main

import (
	"bytes"
	"fmt"
)

// addBuiltTownMaps gives every built town's map slot a top-screen minimap
// (tizu) by appending the file and a matching filenames.bin entry at the end
// of the ROM, so no existing file id shifts.
//
// The game builds the path "data/mapbook/tizu_<folder>.bin" byte-wise at run
// time and resolves it through filenames.bin (fid 366), a flat list of
// null-terminated paths in file-id order: verified that fid = entry index +
// 366 for every file. So a path appended at the end of filenames.bin resolves
// to the file appended at the matching id. Field maps (flmap) are instead
// loaded by id through the .col table, so the other files the build already
// appended (flmap extras, overlays, figures) need no filenames.bin entry; the
// list is only padded past them so our tizu entries land on the right ids.
//
// TEST stage: clones one existing tizu onto every slot folder, to confirm the
// resolver before generating a real minimap per town.
func (r *ROM) addBuiltTownMaps(pr *Projekt, src string, logf func(string, ...any)) error {
	sf, ok := r.ByName[src]
	if !ok {
		return fmt.Errorf("Quell-tizu %q nicht gefunden", src)
	}
	tizu := append([]byte(nil), r.File(sf)...)

	// Unique slot folders of the towns that are actually built, stable order.
	var folders []string
	seen := map[string]bool{}
	for _, s := range pr.slotOf() {
		if s < 0 {
			continue
		}
		if f := townSlots[s].Folder; !seen[f] {
			seen[f] = true
			folders = append(folders, f)
		}
	}
	if len(folders) == 0 {
		return nil
	}

	// The first tizu will get id startFid; its filenames.bin entry must sit at
	// index startFid-366. Pad the list up to there (empty entries stand in for
	// the already-appended flmap/overlay/figure files, which are never looked
	// up by path), then append our real paths.
	startFid := r.NumFiles + len(r.added)
	fn := append([]byte(nil), r.File(366)...)
	for n := bytes.Count(fn, []byte{0}); n < startFid-366; n++ {
		fn = append(fn, 0)
	}
	files := make([]addFile, 0, len(folders))
	for _, f := range folders {
		fn = append(fn, []byte("data/mapbook/tizu_"+f+".bin")...)
		fn = append(fn, 0)
		files = append(files, addFile{Name: "tizu_" + f + ".bin", Data: tizu})
	}
	r.SetFile(366, fn)
	ids := r.AddDir("sdmaptop", files)
	logf("Oberkarte (Test): %d tizu angehängt für %v → fids %v (aus %s)", len(folders), folders, ids, src)
	return nil
}

// testBelinskExit (TEST) points the exits and cutscene triggers of the
// epilogue Belinsk (area 424, brfn_town_1_ep) straight into a built town, so an
// end-save there reaches a built area to check the top-screen map. Redirects
// the walk-out triggers (type 9 exits, type 2 scripts/callbacks, type 4 script
// rows) but leaves the type-5 building doors intact so the area can still be
// re-entered to reload the patched overlay. Only for the tizu test build.
func (r *ROM) testBelinskExit(area, toArea, toEnt int, logf func(string, ...any)) error {
	ovl, _, err := r.ddAreaRow(area)
	if err != nil {
		return err
	}
	d, err := r.loadDDOverlay(ovl)
	if err != nil {
		return err
	}
	ov := append([]byte(nil), d.ov...)
	param := uint32(toArea) | uint32(toEnt)<<16
	done := 0
	for _, t := range d.events {
		for _, o := range d.eventRows(t) {
			v := le.Uint32(d.ov[o:])
			typ := v & 0xff
			act := le.Uint16(d.ov[o+10:])
			red := typ == 9 || typ == 2 || (typ == 4 && act == 3)
			if !red {
				continue
			}
			le.PutUint16(ov[o+10:], 9)     // act = area transition
			le.PutUint32(ov[o+12:], param) // → built town
			done++
		}
	}
	if done == 0 {
		return fmt.Errorf("keine umleitbaren Events in Area %d", area)
	}
	logf("Test: Area %d Ausgänge/Trigger → Area %d Eingang %d (%d Zeilen)", area, toArea, toEnt, done)
	return r.setOverlay(ovl, ov)
}
