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
	api.Set("build", js.FuncOf(func(this js.Value, args []js.Value) any {
		romJS, proj, logFn := args[0], args[1].String(), args[2]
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
				target := buildTargetOf([]byte(proj))
				if target == targetEmulator {
					log("Ziel: Emulatoren und Handys")
				}
				rom, notes, err := BuildAllNotes(clean, []byte(proj), log, nil)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				log("Patch erstellen …")
				patch := vcdiffEncode(clean, rom)
				res := js.Global().Get("Object").New()
				ra := js.Global().Get("Uint8Array").New(len(rom))
				js.CopyBytesToJS(ra, rom)
				pa2 := js.Global().Get("Uint8Array").New(len(patch))
				js.CopyBytesToJS(pa2, patch)
				res.Set("region", region)
				res.Set("ziel", target)
				nj, _ := json.Marshal(notes)
				res.Set("hinweise", string(nj))
				res.Set("rom", ra)
				res.Set("patch", pa2)
				log("Fertig: ROM %d MB, Patch %d KB", len(rom)>>20, len(patch)>>10)
				resolve.Invoke(res)
			}()
			return nil
		})
		return js.Global().Get("Promise").New(handler)
	}))
	// silverDusk.exportPkg(clean, rom): the built mod as a file package for
	// other patchers (export.go), a zip (.sdexport).
	api.Set("exportPkg", js.FuncOf(func(this js.Value, args []js.Value) any {
		cleanJS, romJS := args[0], args[1]
		handler := js.FuncOf(func(this js.Value, pa []js.Value) any {
			resolve, reject := pa[0], pa[1]
			go func() {
				defer func() {
					if e := recover(); e != nil {
						reject.Invoke(fmt.Sprint("Interner Fehler: ", e))
					}
				}()
				clean := make([]byte, cleanJS.Get("length").Int())
				js.CopyBytesToGo(clean, cleanJS)
				rom := make([]byte, romJS.Get("length").Int())
				js.CopyBytesToGo(rom, romJS)
				x, err := MakeExport(clean, rom)
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				z, err := x.ZipBytes()
				if err != nil {
					reject.Invoke(err.Error())
					return
				}
				za := js.Global().Get("Uint8Array").New(len(z))
				js.CopyBytesToJS(za, z)
				resolve.Invoke(za)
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
	api.Set("version", "2")
	js.Global().Set("silverDusk", api)
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("silverdusk-ready"))
	select {}
}
