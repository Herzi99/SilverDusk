//go:build js && wasm

package main

// Browser build: the Baukasten calls silverDusk.build(rom, project, log)
// and gets the finished ROM and an .xdelta patch back. Everything runs on
// the player's own computer; the ROM never leaves it.

import (
	"encoding/json"
	"fmt"
	"syscall/js"
)

func init() { wasmEntry = runWasm }

// wasmROM: the ROM kept loaded for map views (ddmap)
var wasmROM *ROM

func runWasm() {
	api := js.Global().Get("Object").New()
	// silverDusk.build(rom, project, log, rom2): the mod for the ROM's
	// release, and with rom2 (the clean ROM of the other release) for that
	// one too (modpaket.go). Gives {region, rom, patch, files: [{name,
	// data}], missing}.
	api.Set("build", js.FuncOf(func(this js.Value, args []js.Value) any {
		romJS, proj, logFn := args[0], args[1].String(), args[2]
		var rom2JS js.Value
		if len(args) > 3 && !args[3].IsUndefined() && !args[3].IsNull() {
			rom2JS = args[3]
		}
		handler := js.FuncOf(func(this js.Value, pa []js.Value) any {
			resolve, reject := pa[0], pa[1]
			go func() {
				defer func() {
					if e := recover(); e != nil {
						reject.Invoke(fmt.Sprint("Interner Fehler: ", e))
					}
				}()
				log := func(f string, a ...any) { logFn.Invoke(fmt.Sprintf(f, a...)) }
				clean := make([]byte, romJS.Get("length").Int())
				js.CopyBytesToGo(clean, romJS)
				region, isClean, err := romBase(clean)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				if region == "EU" {
					log("ROM erkannt: Golden Sun – Die dunkle Dämmerung (Europa)")
				} else {
					log("ROM erkannt: Golden Sun – Dark Dawn (USA, Australien)")
				}
				if !isClean {
					log("Hinweis: Die ROM ist schon verändert (z. B. mit DawnLab). Der Baukasten baut darauf auf; der Patch passt dann nur zu genau dieser ROM.")
				}
				cleans := [][]byte{clean}
				if rom2JS.Truthy() {
					c2 := make([]byte, rom2JS.Get("length").Int())
					js.CopyBytesToGo(c2, rom2JS)
					cleans = append(cleans, c2)
				}
				res, err := BuildMod(cleans, []byte(proj), log, nil)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				bytesJS := func(b []byte) js.Value {
					a := js.Global().Get("Uint8Array").New(len(b))
					js.CopyBytesToJS(a, b)
					return a
				}
				out := js.Global().Get("Object").New()
				out.Set("region", region)
				out.Set("rom", bytesJS(res.Builds[0].ROM))
				out.Set("patch", bytesJS(res.Builds[0].Patch))
				files := js.Global().Get("Array").New()
				add := func(name string, b []byte) {
					f := js.Global().Get("Object").New()
					f.Set("name", name)
					f.Set("data", bytesJS(b))
					files.Call("push", f)
				}
				for _, p := range res.Manifest.Patches {
					add(p.File, res.patchOf(p.Release))
				}
				add(res.Base+modManifestExt, res.ManifestJSON())
				if pk, err := res.Package(); err == nil {
					add(res.Base+modPackageExt, pk)
				}
				out.Set("files", files)
				missing := js.Global().Get("Array").New()
				for _, m := range res.Missing {
					missing.Call("push", m)
				}
				out.Set("missing", missing)
				log("Fertig: ROM %d MB, Patch %d KB", len(res.Builds[0].ROM)>>20, len(res.Builds[0].Patch)>>10)
				resolve.Invoke(out)
			}()
			return nil
		})
		return js.Global().Get("Promise").New(handler)
	}))
	// silverDusk.data(rom, log): catalogue pictures and world map for the
	// Baukasten, made from the player's ROM (JSON text).
	api.Set("data", js.FuncOf(func(this js.Value, args []js.Value) any {
		romJS, logFn := args[0], args[1]
		handler := js.FuncOf(func(this js.Value, pa []js.Value) any {
			resolve, reject := pa[0], pa[1]
			go func() {
				defer func() {
					if e := recover(); e != nil {
						reject.Invoke(fmt.Sprint("Interner Fehler: ", e))
					}
				}()
				clean := make([]byte, romJS.Get("length").Int())
				js.CopyBytesToGo(clean, romJS)
				region, _, err := romBase(clean)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				if region == "EU" {
					logFn.Invoke("ROM erkannt: Europa")
				} else {
					logFn.Invoke("ROM erkannt: USA/Australien")
				}
				// a changed ROM: the page says so itself (in the page's language)
				logFn.Invoke("Bauteile und Weltkarte lesen …")
				r, err := LoadROMBytes(clean)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				d, err := BaukastenData(r)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				resolve.Invoke(string(d))
			}()
			return nil
		})
		return js.Global().Get("Promise").New(handler)
	}))
	// silverDusk.ddmap(rom, area): top view and people of one of Dark
	// Dawn's own places (JSON text, picture as base64).
	api.Set("ddmap", js.FuncOf(func(this js.Value, args []js.Value) any {
		romJS, area := args[0], args[1].Int()
		handler := js.FuncOf(func(this js.Value, pa []js.Value) any {
			resolve, reject := pa[0], pa[1]
			go func() {
				defer func() {
					if e := recover(); e != nil {
						reject.Invoke(fmt.Sprint("Interner Fehler: ", e))
					}
				}()
				if wasmROM == nil {
					clean := make([]byte, romJS.Get("length").Int())
					js.CopyBytesToGo(clean, romJS)
					r, err := LoadROMBytes(clean)
					if err != nil {
						reject.Invoke(err.Error())
						return
					}
					useMapLayout(r)
					wasmROM = r
				}
				m, err := ddMapData(wasmROM, area)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				b, _ := json.Marshal(m)
				resolve.Invoke(string(b))
			}()
			return nil
		})
		return js.Global().Get("Promise").New(handler)
	}))
	// silverDusk.texte(op, project, arg): the Übersetzungen page (list,
	// export, import; uebersetzung.go). Needs no ROM; gives {data} or {error}.
	api.Set("texte", js.FuncOf(func(this js.Value, args []js.Value) any {
		res := js.Global().Get("Object").New()
		func() {
			defer func() {
				if e := recover(); e != nil {
					res.Set("error", fmt.Sprint("Interner Fehler: ", e))
				}
			}()
			out, err := texteAPI(args[0].String(), []byte(args[1].String()), []byte(args[2].String()))
			if err != nil {
				res.Set("error", err.Error())
				return
			}
			res.Set("data", string(out))
		}()
		return res
	}))
	// silverDusk.szenetest(rom, project, id, save, log): a test ROM and a
	// saved game that plays one story scene at once (szenentest.go)
	api.Set("szenetest", js.FuncOf(func(this js.Value, args []js.Value) any {
		romJS, proj, id, saveJS, logFn := args[0], args[1].String(), args[2].String(), args[3], args[4]
		handler := js.FuncOf(func(this js.Value, pa []js.Value) any {
			resolve, reject := pa[0], pa[1]
			go func() {
				defer func() {
					if e := recover(); e != nil {
						reject.Invoke(fmt.Sprint("Interner Fehler: ", e))
					}
				}()
				clean := make([]byte, romJS.Get("length").Int())
				js.CopyBytesToGo(clean, romJS)
				save := make([]byte, saveJS.Get("length").Int())
				js.CopyBytesToGo(save, saveJS)
				st, err := szenenTest(clean, []byte(proj), id, save)
				if st != nil {
					for _, l := range st.Log {
						logFn.Invoke(l)
					}
				}
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				res := js.Global().Get("Object").New()
				ra := js.Global().Get("Uint8Array").New(len(st.ROM))
				js.CopyBytesToJS(ra, st.ROM)
				sa := js.Global().Get("Uint8Array").New(len(st.Save))
				js.CopyBytesToJS(sa, st.Save)
				res.Set("rom", ra)
				res.Set("save", sa)
				res.Set("saveName", st.SaveName)
				resolve.Invoke(res)
			}()
			return nil
		})
		return js.Global().Get("Promise").New(handler)
	}))
	api.Set("version", "2")
	js.Global().Set("silverDusk", api)
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("silverdusk-ready"))
	select {}
}
