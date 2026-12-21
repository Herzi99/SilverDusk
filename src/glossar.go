package main

// The game's own names in every text language of the ROM, for the glossary of
// the automatic translation (builder/uebersetzen.js): items, Psynergy and
// other moves, enemies and the names of places. Read from the player's ROM
// when the page asks; never written into a project or a package.

import (
	"errors"
	"net/http"
	"strings"
)

// GlossEntry: one name of the game in each language ({"de": …, "en": …}).
type GlossEntry struct {
	Art   string            `json:"art"` // item, psy, feind, ort
	Namen map[string]string `json:"namen"`
}

func (r *ROM) gameGlossary(enemyIDs []int) []GlossEntry {
	type key struct {
		art string
		i   int
	}
	var order []key
	ents := map[key]map[string]string{}
	add := func(k key, lang, name string) {
		name = strings.TrimSpace(name)
		if name == "" || strings.ContainsAny(name, "{}\n") || len([]rune(name)) < 2 {
			return
		}
		if ents[k] == nil {
			ents[k] = map[string]string{}
			order = append(order, k)
		}
		ents[k][lang] = name
	}
	for _, l := range r.romLangs() {
		if l.Code == "" {
			continue
		}
		kernel, err := msgStrings(r.File(r.ByName[msgPath("kernel", l.ID)]))
		if err != nil {
			continue
		}
		for i := 1; i < 278; i++ {
			add(key{"item", i}, l.Code, at(kernel, 181+i))
		}
		for i := 1; i <= 617; i++ {
			add(key{"psy", i}, l.Code, at(kernel, 1015+i))
		}
		if battle, err := msgStrings(r.File(r.ByName[msgPath("battle", l.ID)])); err == nil {
			for _, id := range enemyIDs {
				if id > enemyFirst {
					add(key{"feind", id}, l.Code, at(battle, 366+id-enemyFirst))
				}
			}
		}
		if fid, ok := r.ByName[msgPath("scenename", l.ID)]; ok {
			if names, err := msgStrings(r.File(fid)); err == nil {
				for i, n := range names {
					add(key{"ort", i}, l.Code, n)
				}
			}
		}
	}
	var out []GlossEntry
	seen := map[string]bool{}
	for _, k := range order {
		m := ents[k]
		if len(m) < 2 { // a name in one language only does not help
			continue
		}
		var sb strings.Builder
		for _, l := range []string{"de", "en", "fr", "it", "es"} {
			sb.WriteString(m[l] + "|")
		}
		if seen[sb.String()] {
			continue
		}
		seen[sb.String()] = true
		out = append(out, GlossEntry{Art: k.art, Namen: m})
	}
	return out
}

func (a *App) routesGlossary(mux *http.ServeMux) {
	mux.HandleFunc("/api/sp/glossar", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.game == nil || a.rom == nil {
			fail(w, errors.New("no ROM loaded"))
			return
		}
		var ids []int
		for _, e := range a.game.Enemies {
			ids = append(ids, e.ID)
		}
		writeJSON(w, map[string]any{"eintraege": a.rom.gameGlossary(ids)})
	})
}
