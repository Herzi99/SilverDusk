package main

// Translations: every text a project adds exists in every language of the
// game (EU: German, English, French, Italian, Spanish; USA: English).
//
// A text field keeps the text in the language it was written in
// (Projekt.TextSprache, "de" when not set), exactly as before, so old
// projects read as they are. The other languages sit next to it in the
// same object, under "tr": field name -> language -> text, and "@<lang>"
// -> trHash of the written text the translation was made from (a changed
// text shows its translations as outdated):
//
//	{"text": "Hallo!", "tr": {"text": {"en": "Hello!", "@en": "1c2d3e4f"}}}
//
// After-the-end texts (a map, no object to hang "tr" on) keep theirs in
// Projekt.NachEndeTr (folder -> person -> language -> text); Silver Dusk's
// own after-the-end lines come in every language (moddata/nachende_tr.json),
// and a project's translation of one of them wins.
//
// When building, each game language gets its text; a missing translation
// falls back to English, else to the written text, and the log names the
// missing ones (a warning, not an error). The builder's Übersetzungen page
// lists all texts, exports the missing ones as CSV or JSON and imports the
// filled file (texteAPI).

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// trLangs: the languages of the game, in the order of the columns.
var trLangs = []string{"de", "en", "fr", "it", "es"}

var trLangNames = map[string]string{"de": "Deutsch", "en": "English", "fr": "Français", "it": "Italiano", "es": "Español"}

func trLangOK(l string) bool {
	for _, x := range trLangs {
		if x == l {
			return true
		}
	}
	return false
}

// trField: one text's translations (language -> text, "@lang" -> trHash of
// the written text it was made from).
type trField map[string]string

// trMap: an object's translations by field name ("text", "danach" …).
type trMap map[string]trField

// trNorm: the text as compared and hashed (no CR, no outer spaces).
func trNorm(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r", "")) }

// trHash: FNV-1a (32 bit, hex) of the normalised text; the builder
// computes the same in JavaScript (trHash in template.html).
func trHash(s string) string {
	h := fnv.New32a()
	h.Write([]byte(trNorm(s)))
	return fmt.Sprintf("%08x", h.Sum32())
}

// writtenLang: the language the project's texts are written in.
func (pr *Projekt) writtenLang() string {
	if trLangOK(pr.TextSprache) {
		return pr.TextSprache
	}
	return "de"
}

// allLangs: the mod is made for every language of the game (missing
// translations are named); else only for the written language (they are
// not, and the build falls back as always). See Projekt.ModSprachen.
func (pr *Projekt) allLangs() bool {
	switch pr.ModSprachen {
	case "alle":
		return true
	case "eigene":
		return false
	}
	return pr.hasOwnTranslations()
}

// hasOwnTranslations: some text of the project has a translation written
// for it (Silver Dusk's own translations do not count).
func (pr *Projekt) hasOwnTranslations() bool {
	some := func(f trField) bool {
		for k, v := range f {
			if k != "" && k[0] != '@' && strings.TrimSpace(v) != "" {
				return true
			}
		}
		return false
	}
	for _, m := range pr.NachEndeTr {
		for _, f := range m {
			if some(f) {
				return true
			}
		}
	}
	for _, t := range pr.textRefs() {
		if t.tr != nil && t.Kind != "nachEnde" && some(t.tr(false)) {
			return true
		}
	}
	return false
}

// mkLangText: a written text (language w) with its translations as a
// message per language. langText.in falls back to English, then to the
// written text.
func mkLangText(w, src string, tr trField) langText {
	t := langText{"": src}
	if w != "" {
		t[w] = src
	}
	for k, v := range tr {
		if k != "" && k[0] != '@' && strings.TrimSpace(v) != "" {
			t[k] = v
		}
	}
	return t
}

// lt: a project text (written in the project's language) for the build.
func (r *ROM) lt(src string, tr trField) langText {
	w := r.textLang
	if w == "" {
		w = "de"
	}
	return mkLangText(w, src, tr)
}

// fixedTr: a text of Silver Dusk itself in every language, as the
// translations of a field (the written text is the English one).
func fixedTr(t langText) trMap {
	f := trField{}
	for k, v := range t {
		if k != "" {
			f[k] = v
		}
	}
	return trMap{"text": f}
}

// ---------------------------------------------------------------------
// The project's texts

// textRef: one text of the project (or of Silver Dusk), where it is used and
// how to reach its translations.
type textRef struct {
	ID      string // path in the project: staedte/0/figuren/3/text …
	Kind    string // figur, variante, schritt, nachEnde, silverdusk
	Where   string // German
	WhereEN string
	Lang    string // the language Src is written in
	Src     string
	tr      func(create bool) trField // nil: fixed
	fixed   langText
}

func (t textRef) trans() trField {
	if t.tr == nil {
		return trField(t.fixed)
	}
	return t.tr(false)
}

func objTr(m *trMap, field string) func(bool) trField {
	return func(create bool) trField {
		if *m == nil {
			if !create {
				return nil
			}
			*m = trMap{}
		}
		f := (*m)[field]
		if f == nil && create {
			f = trField{}
			(*m)[field] = f
		}
		return f
	}
}

// builtinTexts: what Silver Dusk itself adds in every language; listed so
// the Übersetzungen page shows them too.
func builtinTexts() []textRef {
	add := func(id, de, en string, t langText) textRef {
		return textRef{ID: "silverdusk/" + id, Kind: "silverdusk", Where: de, WhereEN: en, Lang: "en", Src: t["en"], fixed: t}
	}
	return []textRef{
		add("training/frage", "Trainingsgelände · Wärter: Frage", "Training grounds · keeper: question", trainingQuestion),
		add("training/wahl", "Trainingsgelände · Wärter: Auswahl", "Training grounds · keeper: choice", trainingChoice),
		add("training/aufbau", "Trainingsgelände · Wärter: eigener Kampf", "Training grounds · keeper: own battle", trainingSetup),
		add("training/bereit", "Trainingsgelände · Wärter: bereit?", "Training grounds · keeper: ready?", trainingReady),
		add("training/spaeter", "Trainingsgelände · Wärter: bis später", "Training grounds · keeper: later", trainingLater),
		add("truhe/leer", "Truhe: leer", "Chest: empty", chestEmptyText),
		add("schalter/umgelegt", "Schalter: schon umgelegt", "Switch: already thrown", switchDoneText),
		add("schalter/klick", "Schalter: Klick", "Switch: click", switchClickText),
	}
}

// textRefs: every text of the project that goes into the game, in the
// order of the tabs, then Silver Dusk's own.
func (pr *Projekt) textRefs() []textRef {
	w := pr.writtenLang()
	var out []textRef
	people := func(id, where, whereEN string, figs []PlanFigur) {
		for k := range figs {
			f := &figs[k]
			if f.Laden != nil { // a merchant says the shop's own words
				continue
			}
			fw := fmt.Sprintf("%s · Figur %d", where, k+1)
			fe := fmt.Sprintf("%s · person %d", whereEN, k+1)
			fid := fmt.Sprintf("%s/figuren/%d", id, k)
			if strings.TrimSpace(f.Text) != "" {
				out = append(out, textRef{ID: fid + "/text", Kind: "figur", Where: fw, WhereEN: fe, Lang: w, Src: f.Text, tr: objTr(&f.Tr, "text")})
			}
			for j := range f.Varianten {
				v := &f.Varianten[j]
				if strings.TrimSpace(v.Text) == "" {
					continue
				}
				out = append(out, textRef{ID: fmt.Sprintf("%s/varianten/%d/text", fid, j), Kind: "variante",
					Where: fmt.Sprintf("%s · Variante %d", fw, j+1), WhereEN: fmt.Sprintf("%s · variant %d", fe, j+1),
					Lang: w, Src: v.Text, tr: objTr(&v.Tr, "text")})
			}
		}
	}
	// the speech of scenes (szene.go): of people, on entering, of triggers
	scene := func(id, where, whereEN string, steps []SzeneSchritt) {
		for j := range steps {
			st := &steps[j]
			if st.Art != "sagen" || strings.TrimSpace(st.Text) == "" {
				continue
			}
			out = append(out, textRef{ID: fmt.Sprintf("%s/szene/%d/text", id, j), Kind: "szene",
				Where: fmt.Sprintf("%s · Szene %d", where, j+1), WhereEN: fmt.Sprintf("%s · scene %d", whereEN, j+1),
				Lang: w, Src: st.Text, tr: objTr(&st.Tr, "text")})
		}
	}
	scenes := func(id, where, whereEN string, figs []PlanFigur, ts []Ausloeser) {
		for k := range figs {
			scene(fmt.Sprintf("%s/figuren/%d", id, k), fmt.Sprintf("%s · Figur %d", where, k+1), fmt.Sprintf("%s · person %d", whereEN, k+1), figs[k].Szene)
		}
		for k := range ts {
			scene(fmt.Sprintf("%s/ausloeser/%d", id, k), fmt.Sprintf("%s · Auslöser %d", where, k+1), fmt.Sprintf("%s · trigger %d", whereEN, k+1), ts[k].Szene)
		}
	}
	for i := range pr.Staedte {
		c := &pr.Staedte[i]
		people(fmt.Sprintf("staedte/%d", i), "Stadt „"+c.Name+"“", "Town “"+c.Name+"”", c.Figuren)
		scenes(fmt.Sprintf("staedte/%d", i), "Stadt „"+c.Name+"“", "Town “"+c.Name+"”", c.Figuren, c.Ausloeser)
	}
	for i := range pr.DDOrte {
		o := &pr.DDOrte[i]
		people(fmt.Sprintf("ddOrte/%d", i), "Ort "+o.Ort, "Place "+o.Ort, o.Figuren)
		scenes(fmt.Sprintf("ddOrte/%d", i), "Ort "+o.Ort, "Place "+o.Ort, o.Figuren, o.Ausloeser)
		scene(fmt.Sprintf("ddOrte/%d", i), "Ort "+o.Ort+" · beim Betreten", "Place "+o.Ort+" · on entering", o.Szene)
	}
	for i := range pr.Gegenstaende {
		g := &pr.Gegenstaende[i]
		for _, f := range []struct{ key, de, en, src string }{{"name", "Name", "name", g.Name}, {"beschreibung", "Beschreibung", "description", g.Beschreibung}, {"brief", "Brief", "letter", g.Brief}} {
			if strings.TrimSpace(f.src) == "" {
				continue
			}
			out = append(out, textRef{ID: fmt.Sprintf("gegenstaende/%d/%s", i, f.key), Kind: "gegenstand",
				Where: fmt.Sprintf("Gegenstand „%s“ · %s", g.Name, f.de), WhereEN: fmt.Sprintf("Item “%s” · %s", g.Name, f.en),
				Lang: w, Src: f.src, tr: objTr(&g.Tr, f.key)})
		}
	}
	recap := func(id, where, whereEN string, z *Zusammenfassung) {
		if z == nil {
			return
		}
		for _, f := range []struct{ key, de, en, src string }{{"titel", "Titel", "title", z.Titel}, {"text", "Text", "text", z.Text}} {
			if strings.TrimSpace(f.src) == "" {
				continue
			}
			out = append(out, textRef{ID: id + "/zusammenfassung/" + f.key, Kind: "zusammenfassung",
				Where: where + " · Zusammenfassung · " + f.de, WhereEN: whereEN + " · recap · " + f.en,
				Lang: w, Src: f.src, tr: objTr(&z.Tr, f.key)})
		}
	}
	for i := range pr.Story {
		recap(fmt.Sprintf("story/%d", i), "Story „"+pr.Story[i].label()+"“", "Story “"+pr.Story[i].label()+"”", pr.Story[i].Zusammenfassung)
	}
	for i := range pr.Missionen {
		m := &pr.Missionen[i]
		if !m.Haupt {
			continue
		}
		for k := range m.Schritte {
			recap(fmt.Sprintf("missionen/%d/schritte/%d", i, k), fmt.Sprintf("Mission „%s“ · Schritt %d", m.Name, k+1), fmt.Sprintf("Mission “%s” · step %d", m.Name, k+1), m.Schritte[k].Zusammenfassung)
		}
	}
	for i := range pr.Story {
		st := &pr.Story[i]
		scene(fmt.Sprintf("story/%d", i), "Story „"+st.label()+"“", "Story “"+st.label()+"”", st.Szene)
	}
	out = append(out, pr.bossTextRefs(w)...) // placed bosses (boss.go)
	fields := []struct{ key, de, en string }{
		{"text", "Text", "text"}, {"danach", "danach", "afterwards"},
		{"zielText", "richtige Person", "right person"}, {"falschText", "falsche Personen", "wrong people"},
	}
	for i := range pr.Missionen {
		m := &pr.Missionen[i]
		for j := range m.Schritte {
			s := &m.Schritte[j]
			for _, fl := range fields {
				var src string
				switch fl.key {
				case "text":
					src = s.Text
				case "danach":
					src = s.Danach
				case "zielText", "falschText":
					if s.Art != "raten" {
						continue
					}
					if fl.key == "zielText" {
						src = s.ZielText
					} else {
						src = s.FalschText
					}
				}
				if strings.TrimSpace(src) == "" {
					continue
				}
				out = append(out, textRef{ID: fmt.Sprintf("missionen/%d/schritte/%d/%s", i, j, fl.key), Kind: "schritt",
					Where:   fmt.Sprintf("Mission „%s“ · Schritt %d · %s", m.Name, j+1, fl.de),
					WhereEN: fmt.Sprintf("Mission “%s” · step %d · %s", m.Name, j+1, fl.en),
					Lang:    w, Src: src, tr: objTr(&s.Tr, fl.key)})
			}
		}
	}
	if afterEndEnabled && pr.NachEndeOffen {
		base, _ := afterEndTalks(nil)
		builtin, _ := afterEndTr()
		folders := map[string]bool{}
		for f := range base {
			folders[f] = true
		}
		for f := range pr.NachEndeTexte {
			folders[f] = true
		}
		var fl []string
		for f := range folders {
			fl = append(fl, f)
		}
		sort.Strings(fl)
		for _, f := range fl {
			chars := map[string]bool{}
			for c := range base[f] {
				chars[c] = true
			}
			for c := range pr.NachEndeTexte[f] {
				chars[c] = true
			}
			var cl []string
			for c := range chars {
				cl = append(cl, c)
			}
			sort.Slice(cl, func(a, b int) bool {
				return charKeyNum(cl[a]) < charKeyNum(cl[b]) || charKeyNum(cl[a]) == charKeyNum(cl[b]) && cl[a] < cl[b]
			})
			for _, c := range cl {
				src, lang := base[f][c], "de" // Silver Dusk's own after-the-end texts are German
				own := builtin[f][c]          // … with their translations
				if s, ok := pr.NachEndeTexte[f][c]; ok {
					if strings.TrimSpace(s) == "" {
						continue // the game's own words
					}
					src, lang, own = s, w, nil
				}
				f, c := f, c
				out = append(out, textRef{ID: "nachEndeTexte/" + f + "/" + c, Kind: "nachEnde",
					Where: "Nach dem Ende · " + f + " · Figur " + strings.TrimLeft(c, "!+"), WhereEN: "After the end · " + f + " · person " + strings.TrimLeft(c, "!+"),
					Lang: lang, Src: src, tr: func(create bool) trField {
						if !create && own != nil {
							return mergeTr(own, pr.NachEndeTr[f][c])
						}
						if pr.NachEndeTr == nil {
							if !create {
								return nil
							}
							pr.NachEndeTr = map[string]map[string]trField{}
						}
						if pr.NachEndeTr[f] == nil {
							if !create {
								return nil
							}
							pr.NachEndeTr[f] = map[string]trField{}
						}
						t := pr.NachEndeTr[f][c]
						if t == nil && create {
							t = trField{}
							pr.NachEndeTr[f][c] = t
						}
						return t
					}})
			}
		}
	}
	return append(out, builtinTexts()...)
}

// mergeTr: Silver Dusk's own translations of a text with the project's
// (which win where they are not empty).
func mergeTr(own, proj trField) trField {
	out := trField{}
	for k, v := range own {
		out[k] = v
	}
	for k, v := range proj {
		if k != "" && k[0] == '@' || strings.TrimSpace(v) != "" {
			out[k] = v
		}
	}
	return out
}

func charKeyNum(c string) int {
	n, _ := strconv.Atoi(strings.TrimLeft(c, "!+"))
	return n
}

// ---------------------------------------------------------------------
// The list for the builder

// TextEntry: a row of the Übersetzungen page.
type TextEntry struct {
	ID      string            `json:"id"`
	Kind    string            `json:"kind"`
	Where   string            `json:"where"`
	WhereEN string            `json:"whereEn"`
	Lang    string            `json:"lang"`
	Src     string            `json:"src"`
	Tr      map[string]string `json:"tr"`
	Missing []string          `json:"missing,omitempty"`
	Old     []string          `json:"old,omitempty"` // made from an earlier version of the text
	Warn    []TextWarn        `json:"warn,omitempty"`
	Fixed   bool              `json:"fixed,omitempty"` // Silver Dusk's own text
}

// TextWarn: something about one language's text (German message; the
// builder translates it like its log lines).
type TextWarn struct {
	Lang string `json:"lang"`
	Msg  string `json:"msg"`
}

func entryOf(t textRef, langs []string, chars map[rune]bool) TextEntry {
	e := TextEntry{ID: t.ID, Kind: t.Kind, Where: t.Where, WhereEN: t.WhereEN, Lang: t.Lang, Src: t.Src, Tr: map[string]string{}, Fixed: t.tr == nil}
	tr := t.trans()
	h := trHash(t.Src)
	for _, l := range langs {
		var s string
		if l == t.Lang {
			s = t.Src
		} else {
			s = tr[l]
			if strings.TrimSpace(s) == "" {
				e.Missing = append(e.Missing, l)
			} else {
				e.Tr[l] = s
				if q, ok := tr["@"+l]; ok && q != h && !e.Fixed {
					e.Old = append(e.Old, l)
				}
			}
		}
		if strings.TrimSpace(s) == "" {
			continue
		}
		for _, m := range checkMsg(t.Src, s, l != t.Lang, chars) {
			e.Warn = append(e.Warn, TextWarn{l, m})
		}
	}
	return e
}

// textEntries: the page's list for these game languages (nil: all five).
func (pr *Projekt) textEntries(langs []string, chars map[rune]bool) []TextEntry {
	if len(langs) == 0 {
		langs = trLangs
	}
	var out []TextEntry
	for _, t := range pr.textRefs() {
		out = append(out, entryOf(t, langs, chars))
	}
	return out
}

// ---------------------------------------------------------------------
// Message codes and the text window

const (
	msgWidth    = 34 // characters per line (wrapMsg breaks there)
	msgLines    = 3  // lines per text box
	choiceWidth = 40 // characters per answer of a choice
	choiceMax   = 5  // answers in a choice
)

// msgCodeArgs: control codes followed by parameter characters (a name,
// a picture, an item …), which belong to the code.
var msgCodeArgs = map[string]int{"F008": 1, "F009": 1, "F00C": 1, "F00E": 1, "F015": 1, "F01C": 1, "F022": 1, "F023": 2, "F024": 1}

// msgCodeWidth: how wide a code shows in the window (names and numbers
// as about their longest; grammar codes as one letter; others nothing).
func msgCodeWidth(code string) int {
	switch code {
	case "F01C", "F00A", "F00D", "F00F", "F011", "F012", "F013":
		return 8
	case "F023":
		return 10
	}
	if strings.HasPrefix(code, "F1") {
		return 1
	}
	return 0
}

// msgTok: a piece of a message: a control code with its parameters, or
// one character.
type msgTok struct {
	s    string // as written
	code string // "F01C" … ("" for a character)
}

func msgTokens(s string) []msgTok {
	rs := []rune(s)
	var out []msgTok
	for i := 0; i < len(rs); i++ {
		if rs[i] == '{' && i+5 < len(rs) && rs[i+5] == '}' {
			code := strings.ToUpper(string(rs[i+1 : i+5]))
			if _, err := strconv.ParseUint(code, 16, 16); err == nil {
				end := i + 6 + msgCodeArgs[code]
				if end > len(rs) {
					end = len(rs)
				}
				out = append(out, msgTok{string(rs[i:end]), code})
				i = end - 1
				continue
			}
		}
		out = append(out, msgTok{string(rs[i]), ""})
	}
	return out
}

// msgWidthOf: the width of a line in the window, in characters.
func msgWidthOf(s string) int {
	n := 0
	for _, t := range msgTokens(s) {
		if t.code != "" {
			n += msgCodeWidth(t.code)
		} else {
			n++
		}
	}
	return n
}

// msgCodes: the control codes of a text (no box breaks), counted.
func msgCodes(s string) map[string]int {
	out := map[string]int{}
	for _, t := range msgTokens(s) {
		if t.code != "" && t.code != "F001" {
			out[t.s]++
		}
	}
	return out
}

func isChoice(s string) bool { return strings.Contains(s, "{F016}") }

// choiceAnswers: the answers of a choice (the lines of its last box
// before {F016}).
func choiceAnswers(s string) []string {
	s = strings.ReplaceAll(s, "\r", "")
	if i := strings.Index(s, "{F016}"); i >= 0 {
		s = s[:i]
	}
	if j := strings.LastIndex(s, "{F001}"); j >= 0 {
		s = s[j+6:]
	}
	return strings.Split(strings.Trim(s, "\n"), "\n")
}

// checkMsg: what does not fit into the game's text window or does not match
// the written text (codes, answers of a choice). Messages in German.
func checkMsg(src, t string, translated bool, chars map[rune]bool) []string {
	var out []string
	if translated {
		a, b := msgCodes(src), msgCodes(t)
		var miss, extra []string
		for c, n := range a {
			if b[c] < n {
				miss = append(miss, c)
			}
		}
		for c, n := range b {
			if a[c] < n {
				extra = append(extra, c)
			}
		}
		sort.Strings(miss)
		sort.Strings(extra)
		if len(miss) > 0 {
			out = append(out, "Steuercodes fehlen: "+strings.Join(miss, " "))
		}
		if len(extra) > 0 {
			out = append(out, "Steuercodes zu viel: "+strings.Join(extra, " "))
		}
	}
	if isChoice(src) || isChoice(t) {
		if translated && isChoice(src) != isChoice(t) {
			out = append(out, "Auswahl: {F016} fehlt oder ist zu viel")
		}
		as := choiceAnswers(t)
		if translated && isChoice(src) && isChoice(t) && len(as) != len(choiceAnswers(src)) {
			out = append(out, fmt.Sprintf("Auswahl: %d statt %d Antworten", len(as), len(choiceAnswers(src))))
		}
		if len(as) > choiceMax {
			out = append(out, fmt.Sprintf("Auswahl: %d Antworten, höchstens %d", len(as), choiceMax))
		}
		for _, a := range as {
			if n := msgWidthOf(a); n > choiceWidth {
				out = append(out, fmt.Sprintf("Antwort zu lang (%d Zeichen, höchstens %d): %s", n, choiceWidth, a))
			}
		}
	} else {
		for _, box := range strings.Split(wrapMsg(t), "{F001}") {
			for _, ln := range strings.Split(box, "\n") {
				if n := msgWidthOf(ln); n > msgWidth {
					out = append(out, fmt.Sprintf("Zeile zu lang für das Textfenster (%d Zeichen, höchstens %d): %s", n, msgWidth, ln))
				}
			}
		}
	}
	if chars != nil {
		var bad []string
		seen := map[rune]bool{}
		for _, tk := range msgTokens(t) {
			if tk.code != "" {
				continue
			}
			c, _ := utf8.DecodeRuneInString(tk.s)
			if c == '\n' || c == '\r' || chars[c] || seen[c] {
				continue
			}
			seen[c] = true
			bad = append(bad, string(c))
		}
		if len(bad) > 0 {
			out = append(out, "Zeichen, die das Spiel nicht hat: "+strings.Join(bad, " "))
		}
	}
	return out
}

// gameChars: every character the game's texts show (no code parameters):
// what the font can draw.
func (r *ROM) gameChars() map[rune]bool {
	out := map[rune]bool{' ': true}
	for _, n := range r.FilesUnder("data/msg/") {
		s, err := msgRaw(r.File(r.ByName[n]))
		if err != nil {
			continue
		}
		for _, x := range s {
			for _, t := range msgTokens(x) {
				if t.code == "" {
					c, _ := utf8.DecodeRuneInString(t.s)
					if c >= 0x20 && c < 0x3000 {
						out[c] = true
					}
				}
			}
		}
	}
	return out
}

func charSet(s string) map[rune]bool {
	if s == "" {
		return nil
	}
	out := map[rune]bool{' ': true}
	for _, c := range s {
		out[c] = true
	}
	return out
}

// ---------------------------------------------------------------------
// The build: which languages miss what

// logTranslations warns about texts that do not fit (line length, control
// codes, characters the font lacks) in every language they are written in,
// and, when the mod is for every game language (allLangs), counts the texts
// still missing a translation in one line (they show English or the
// written text). Only warnings.
func (pr *Projekt) logTranslations(r *ROM, logf func(string, ...any)) {
	var langs []string
	for _, c := range trLangs {
		if r.hasLangCode(c) {
			langs = append(langs, c)
		}
	}
	if len(langs) < 2 {
		return // one language: nothing to translate
	}
	pr.logTranslationsL(langs, r.gameChars(), logf)
}

// logReleaseLangs: the languages of the project a release does not have
// (the American ROM has English and Spanish only). Their texts are not
// written into it; a text without English then shows as written there.
func (pr *Projekt) logReleaseLangs(r *ROM, logf func(string, ...any)) {
	var not []string
	for _, c := range trLangs {
		if !r.hasLangCode(c) {
			not = append(not, strings.ToUpper(c))
		}
	}
	if len(not) == 0 || len(pr.textRefs()) == 0 {
		return
	}
	logf("Hinweis: Die Fassung %s hat keine Texte auf %s: diese Übersetzungen kommen in ihr nicht vor", r.Code, strings.Join(not, ", "))
	if w := pr.writtenLang(); !r.hasLangCode(w) {
		n := 0
		for _, e := range pr.textEntries([]string{"en"}, nil) {
			if !e.Fixed && len(e.Missing) > 0 {
				n++
			}
		}
		if n > 0 {
			logf("⚠ %d Texte ohne englische Übersetzung: in der Fassung %s stehen sie auf %s (Projekt → Übersetzungen)", n, r.Code, strings.ToUpper(w))
		}
	}
}

func (pr *Projekt) logTranslationsL(langs []string, chars map[rune]bool, logf func(string, ...any)) {
	all := pr.allLangs()
	missing := 0
	warn := 0
	var warnLines []string
	for _, e := range pr.textEntries(langs, chars) {
		if e.Fixed {
			continue
		}
		if len(e.Missing) > 0 {
			missing++
		}
		for _, x := range e.Warn {
			warn++
			if len(warnLines) < 12 {
				warnLines = append(warnLines, fmt.Sprintf("  ⚠ %s (%s): %s", e.Where, strings.ToUpper(x.Lang), x.Msg))
			}
		}
	}
	if all && missing > 0 {
		logf("⚠ %d Texte noch nicht übersetzt – Projekt → Übersetzungen", missing)
	}
	for _, s := range warnLines {
		logf("%s", s)
	}
	if warn > len(warnLines) {
		logf("  ⚠ … und %d weitere Hinweise (Projekt → Übersetzungen)", warn-len(warnLines))
	}
}

// ---------------------------------------------------------------------
// Export and import

// TrChange: one translation to put into the project (the builder applies
// it to the field's "tr" by the path ID).
type TrChange struct {
	ID   string `json:"id"`
	Lang string `json:"lang"`
	Text string `json:"text"`
	Hash string `json:"hash"`
}

// TrReport: what an import did.
type TrReport struct {
	Changes []TrChange `json:"changes"`
	Same    int        `json:"same"`    // already so
	Moved   int        `json:"moved"`   // found by its text at another place
	Skipped []string   `json:"skipped"` // German reasons
}

const trFileFormat = "silverdusk-texte"

// exportTexts writes the texts (onlyMissing: those with a missing or
// outdated translation) as CSV (semicolons, UTF-8 with BOM, for
// spreadsheets) or JSON. Silver Dusk's own texts are left out.
func (pr *Projekt) exportTexts(format string, onlyMissing bool, langs []string, en bool) ([]byte, error) {
	if len(langs) == 0 {
		langs = trLangs
	}
	var rows []TextEntry
	for _, e := range pr.textEntries(langs, nil) {
		if e.Fixed || onlyMissing && len(e.Missing) == 0 && len(e.Old) == 0 {
			continue
		}
		rows = append(rows, e)
	}
	where := func(e TextEntry) string {
		if en {
			return e.WhereEN
		}
		return e.Where
	}
	cell := func(e TextEntry, l string) string {
		if l == e.Lang {
			return e.Src
		}
		for _, o := range e.Old {
			if o == l && onlyMissing {
				return "" // to be translated again; the old one is in the project
			}
		}
		return e.Tr[l]
	}
	switch format {
	case "json":
		type row map[string]string
		out := struct {
			Format  string   `json:"format"`
			Hinweis string   `json:"hinweis"`
			Langs   []string `json:"sprachen"`
			Texte   []row    `json:"texte"`
		}{Format: trFileFormat, Langs: langs,
			Hinweis: "Fill in the empty language fields (de, en, fr, it, es). Keep id and quelle as they are, and keep codes like {F01C}¯ or {F001} as they are. Then load the file in Silver Dusk: Projekt → Übersetzungen → Importieren."}
		out.Texte = []row{}
		for _, e := range rows {
			r := row{"id": e.ID, "wo": where(e), "sprache": e.Lang, "quelle": e.Src}
			for _, l := range langs {
				r[l] = cell(e, l)
			}
			out.Texte = append(out.Texte, r)
		}
		return json.MarshalIndent(out, "", " ")
	case "csv", "":
		var b bytes.Buffer
		b.WriteString("\ufeff")
		w := csv.NewWriter(&b)
		w.Comma = ';'
		w.UseCRLF = true
		head := append([]string{"id", "wo", "sprache", "quelle"}, langs...)
		w.Write(head)
		for _, e := range rows {
			rec := []string{e.ID, where(e), e.Lang, e.Src}
			for _, l := range langs {
				rec = append(rec, cell(e, l))
			}
			w.Write(rec)
		}
		w.Flush()
		return b.Bytes(), w.Error()
	}
	return nil, fmt.Errorf("unknown format %q", format)
}

// trRows reads an exported file (CSV with ; , or tab, or JSON) back into
// rows of column -> text.
func trRows(file []byte) ([]map[string]string, error) {
	file = bytes.TrimPrefix(file, []byte("\ufeff"))
	if t := bytes.TrimSpace(file); len(t) > 0 && (t[0] == '{' || t[0] == '[') {
		var doc struct {
			Texte []map[string]any `json:"texte"`
		}
		if t[0] == '[' {
			if err := json.Unmarshal(t, &doc.Texte); err != nil {
				return nil, err
			}
		} else if err := json.Unmarshal(t, &doc); err != nil {
			return nil, err
		}
		var out []map[string]string
		for _, r := range doc.Texte {
			m := map[string]string{}
			for k, v := range r {
				if s, ok := v.(string); ok {
					m[strings.ToLower(strings.TrimSpace(k))] = s
				}
			}
			out = append(out, m)
		}
		return out, nil
	}
	first := string(file)
	if i := strings.IndexAny(first, "\r\n"); i >= 0 {
		first = first[:i]
	}
	comma := ';'
	if strings.Count(first, "\t") > strings.Count(first, ";") {
		comma = '\t'
	}
	if strings.Count(first, ",") > strings.Count(first, string(comma)) {
		comma = ','
	}
	rd := csv.NewReader(bytes.NewReader(file))
	rd.Comma = comma
	rd.FieldsPerRecord = -1
	rd.LazyQuotes = true
	recs, err := rd.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) < 1 {
		return nil, errors.New("empty file")
	}
	head := recs[0]
	for i := range head {
		head[i] = strings.ToLower(strings.TrimSpace(head[i]))
	}
	var out []map[string]string
	for _, rec := range recs[1:] {
		m := map[string]string{}
		for i, v := range rec {
			if i < len(head) {
				m[head[i]] = v
			}
		}
		out = append(out, m)
	}
	return out, nil
}

// importTexts matches the rows of a filled file to the project's texts (by
// id; a text that moved is found by its written text) and gives the
// translations that are new. Empty cells change nothing; the written
// language's column and Silver Dusk's own texts are not read.
func (pr *Projekt) importTexts(file []byte) (*TrReport, error) {
	rows, err := trRows(file)
	if err != nil {
		return nil, fmt.Errorf("Datei nicht lesbar: %v", err)
	}
	refs := pr.textRefs()
	byID := map[string]textRef{}
	bySrc := map[string][]textRef{}
	for _, t := range refs {
		if t.tr == nil {
			continue
		}
		byID[t.ID] = t
		bySrc[trNorm(t.Src)] = append(bySrc[trNorm(t.Src)], t)
	}
	rep := &TrReport{Changes: []TrChange{}, Skipped: []string{}}
	known := 0
	for _, row := range rows {
		id := strings.TrimSpace(row["id"])
		src, hasSrc := row["quelle"]
		if !hasSrc {
			src, hasSrc = row["source"]
		}
		t, ok := byID[id]
		switch {
		case ok && (!hasSrc || trNorm(src) == trNorm(t.Src)):
		case hasSrc && len(bySrc[trNorm(src)]) == 1:
			t, ok = bySrc[trNorm(src)][0], true
			rep.Moved++
		case ok:
			rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s: der Text wurde seit dem Export geändert", t.Where))
			continue
		case strings.HasPrefix(id, "silverdusk/"):
			continue
		default:
			if id != "" || strings.TrimSpace(src) != "" {
				rep.Skipped = append(rep.Skipped, fmt.Sprintf("%s: nicht (mehr) im Projekt", firstNonEmpty(id, src)))
			}
			continue
		}
		known++
		cur := t.tr(false)
		h := trHash(t.Src)
		for _, l := range trLangs {
			v, has := row[l]
			if !has || l == t.Lang || strings.TrimSpace(v) == "" {
				continue
			}
			v = strings.ReplaceAll(v, "\r\n", "\n")
			if cur != nil && cur[l] == v && cur["@"+l] == h {
				rep.Same++
				continue
			}
			rep.Changes = append(rep.Changes, TrChange{ID: t.ID, Lang: l, Text: v, Hash: h})
		}
	}
	if known == 0 && len(rows) > 0 {
		return nil, errors.New("Keine Zeile passt zu diesem Projekt (Spalten id und quelle?)")
	}
	return rep, nil
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// applyTrChanges puts translations into the project (as the builder does
// with the import's changes).
func (pr *Projekt) applyTrChanges(ch []TrChange) int {
	byID := map[string]textRef{}
	for _, t := range pr.textRefs() {
		if t.tr != nil {
			byID[t.ID] = t
		}
	}
	n := 0
	for _, c := range ch {
		t, ok := byID[c.ID]
		if !ok || !trLangOK(c.Lang) {
			continue
		}
		f := t.tr(true)
		f[c.Lang] = c.Text
		f["@"+c.Lang] = c.Hash
		n++
	}
	return n
}

// ---------------------------------------------------------------------
// The builder's calls (WebAssembly in the browser, /api/bk/texte in the app)

// texteAPI: op "list" (arg: {"langs": [...], "chars": "..."}) gives the
// page's rows; "export" (arg: {"format": "csv"|"json", "missing": bool,
// "langs": [...], "en": bool}) the file; "import" (arg: the file) the
// changes and a report.
func texteAPI(op string, proj, arg []byte) ([]byte, error) {
	var pr Projekt
	if err := json.Unmarshal(proj, &pr); err != nil {
		return nil, fmt.Errorf("Projektdatei: %w", err)
	}
	var a struct {
		Langs   []string `json:"langs"`
		Chars   string   `json:"chars"`
		Format  string   `json:"format"`
		Missing bool     `json:"missing"`
		EN      bool     `json:"en"`
	}
	if op != "import" && len(arg) > 0 {
		json.Unmarshal(arg, &a)
	}
	var langs []string
	for _, l := range a.Langs {
		if trLangOK(l) {
			langs = append(langs, l)
		}
	}
	switch op {
	case "list":
		es := pr.textEntries(langs, charSet(a.Chars))
		if es == nil {
			es = []TextEntry{}
		}
		return json.Marshal(map[string]any{"lang": pr.writtenLang(), "entries": es})
	case "export":
		return pr.exportTexts(a.Format, a.Missing, langs, a.EN)
	case "import":
		rep, err := pr.importTexts(arg)
		if err != nil {
			return nil, err
		}
		return json.Marshal(rep)
	}
	return nil, fmt.Errorf("unknown call %q", op)
}

// Silver Dusk's own lines for chests and switches.
var (
	chestEmptyText = langText{
		"de": "Die Truhe ist leer.",
		"en": "This chest is empty.",
		"fr": "Le coffre est vide.",
		"it": "Il forziere è vuoto.",
		"es": "El cofre está vacío.",
	}
	switchDoneText = langText{
		"de": "Der Schalter ist schon umgelegt.",
		"en": "The switch has already been thrown.",
		"fr": "L'interrupteur a déjà été actionné.",
		"it": "L'interruttore è già stato azionato.",
		"es": "El interruptor ya está accionado.",
	}
	switchClickText = langText{
		"de": "Klick! Irgendwo hat sich etwas bewegt.",
		"en": "Click! Something moved somewhere.",
		"fr": "Clic! Quelque chose a bougé quelque part.",
		"it": "Clic! Qualcosa si è mosso da qualche parte.",
		"es": "¡Clic! Algo se ha movido en alguna parte.",
	}
)

// afterEndTalksL: what people say after the end, in every language (Silver
// Dusk's own texts are German, with their translations in nachende_tr.json;
// a project's own in its written language).
func (pr *Projekt) afterEndTalksL() (map[string]map[string]langText, error) {
	t, err := afterEndTalks(pr.NachEndeTexte)
	if err != nil {
		return nil, err
	}
	builtin, err := afterEndTr()
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]langText{}
	for f, m := range t {
		out[f] = map[string]langText{}
		for c, s := range m {
			lang, tr := "de", mergeTr(builtin[f][c], pr.NachEndeTr[f][c])
			if o := pr.NachEndeTexte[f][c]; strings.TrimSpace(o) != "" {
				lang, tr = pr.writtenLang(), pr.NachEndeTr[f][c]
			}
			out[f][c] = mkLangText(lang, s, tr)
		}
	}
	return out, nil
}

func (r *ROM) hasLangCode(code string) bool {
	for _, l := range r.romLangs() {
		if l.Code == code {
			return true
		}
	}
	return false
}
