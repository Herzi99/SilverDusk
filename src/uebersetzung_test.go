package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// an old project: texts as plain strings, no translations
const oldProj = `{"version":3,"staedte":[{"name":"Kalay","figuren":[
 {"id":"a","char":20,"x":1,"z":2,"text":"Hallo, wie geht es euch?"},
 {"id":"b","char":21,"x":1,"z":3,"text":"Willkommen in Kalay!"},
 {"id":"c","char":22,"x":1,"z":4,"text":"Ich verkaufe nichts.","laden":3},
 {"id":"d","char":23,"x":1,"z":5}]}],
 "missionen":[{"id":"m1","name":"Der Brief","schritte":[
 {"art":"raten","stadt":"Kalay","figurId":"a","text":"Wer hat meinen Brief?","ziel":"b","zielText":"Hier ist er!","falschText":"Ich nicht."}]}],
 "welt":{"orte":{},"neu":[]}}`

func loadProj(t *testing.T, s string) *Projekt {
	t.Helper()
	var pr Projekt
	if err := json.Unmarshal([]byte(s), &pr); err != nil {
		t.Fatal(err)
	}
	return &pr
}

func userEntries(pr *Projekt) []TextEntry {
	var out []TextEntry
	for _, e := range pr.textEntries(nil, nil) {
		if !e.Fixed {
			out = append(out, e)
		}
	}
	return out
}

func TestTrOldProject(t *testing.T) {
	pr := loadProj(t, oldProj)
	if pr.writtenLang() != "de" {
		t.Fatalf("written language %q", pr.writtenLang())
	}
	es := userEntries(pr)
	ids := []string{}
	for _, e := range es {
		ids = append(ids, e.ID)
		if e.Lang != "de" || strings.Join(e.Missing, ",") != "en,fr,it,es" {
			t.Errorf("%s: lang %s missing %v", e.ID, e.Lang, e.Missing)
		}
	}
	want := "staedte/0/figuren/0/text staedte/0/figuren/1/text missionen/0/schritte/0/text missionen/0/schritte/0/zielText missionen/0/schritte/0/falschText"
	if strings.Join(ids, " ") != want {
		t.Fatalf("ids\n%s\nwant\n%s", strings.Join(ids, " "), want)
	}
	// Silver Dusk's own texts are complete
	for _, e := range pr.textEntries(nil, nil) {
		if e.Fixed && len(e.Missing) > 0 {
			t.Errorf("%s misses %v", e.ID, e.Missing)
		}
	}
	// stored translations survive a save; a project written in English
	pr.Staedte[0].Figuren[0].Tr = trMap{"text": {"en": "Hello!", "@en": trHash("Hallo, wie geht es euch?")}}
	b, _ := json.Marshal(pr)
	if !strings.Contains(string(b), `"tr":{"text":{"@en":"`) {
		t.Fatalf("tr not saved: %s", b)
	}
	pr2 := loadProj(t, strings.Replace(string(b), `"staedte"`, `"textSprache":"en","staedte"`, 1))
	e := userEntries(pr2)[0]
	if e.Lang != "en" || e.Src != "Hallo, wie geht es euch?" {
		t.Fatalf("written language: %+v", e)
	}
}

func TestTrFallback(t *testing.T) {
	src := "Hallo!"
	lt := mkLangText("de", src, trField{"fr": "Salut!", "@fr": "x", "it": "  "})
	for code, want := range map[string]string{"de": "Hallo!", "fr": "Salut!", "it": "Hallo!", "es": "Hallo!", "en": "Hallo!", "": "Hallo!"} {
		if got := lt.in(code); got != want {
			t.Errorf("%s: %q, want %q", code, got, want)
		}
	}
	lt = mkLangText("de", src, trField{"en": "Hello!", "fr": "Salut!"})
	for code, want := range map[string]string{"de": "Hallo!", "fr": "Salut!", "it": "Hello!", "es": "Hello!", "en": "Hello!"} {
		if got := lt.in(code); got != want {
			t.Errorf("%s: %q, want %q", code, got, want)
		}
	}
	// the build's own texts: chests in every language
	r := &ROM{textLang: "de"}
	v := FigVariante{Text: chestEmptyText["en"], Tr: fixedTr(chestEmptyText)}
	if got := r.lt(v.Text, v.Tr["text"]).in("de"); got != "Die Truhe ist leer." {
		t.Errorf("chest de: %q", got)
	}
	if got := rewardText("fr", 50, "{F1CA}limon"); got != "Vous recevez: {F1CA}Limon et 50 pièces." {
		t.Errorf("reward fr: %q", got)
	}
	// outdated translations are marked
	pr := loadProj(t, oldProj)
	pr.Staedte[0].Figuren[0].Tr = trMap{"text": {"en": "Hello!", "@en": trHash("Hallo!")}}
	if e := userEntries(pr)[0]; strings.Join(e.Old, ",") != "en" || strings.Join(e.Missing, ",") != "fr,it,es" {
		t.Errorf("old %v missing %v", e.Old, e.Missing)
	}
}

func TestTrExportImport(t *testing.T) {
	for _, format := range []string{"csv", "json"} {
		pr := loadProj(t, oldProj)
		file, err := pr.exportTexts(format, true, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := trRows(file)
		if err != nil || len(rows) != 5 {
			t.Fatalf("%s: %d rows, %v\n%s", format, len(rows), err, file)
		}
		// someone fills in the file (quotes, a line break, a semicolon)
		for _, r := range rows {
			r["en"] = "EN: " + r["quelle"]
			r["fr"] = "FR; \"" + r["quelle"] + "\"\nzwei"
		}
		rows[1]["it"] = "IT"
		var filled []byte
		if format == "json" {
			filled, _ = json.Marshal(map[string]any{"texte": rows})
		} else {
			pr2 := loadProj(t, oldProj)
			for i, r := range rows {
				e := pr2.textRefs()[i]
				f := e.tr(true)
				for _, l := range []string{"en", "fr", "it"} {
					if r[l] != "" {
						f[l] = r[l]
					}
				}
			}
			filled, _ = pr2.exportTexts("csv", false, nil, false)
		}
		// the project changed meanwhile: a person moved up, one text edited
		pr.Staedte[0].Figuren = append(pr.Staedte[0].Figuren[1:2], pr.Staedte[0].Figuren[0], pr.Staedte[0].Figuren[2], pr.Staedte[0].Figuren[3])
		pr.Missionen[0].Schritte[0].FalschText = "Ich war es nicht."
		rep, err := pr.importTexts(filled)
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Skipped) != 1 || !strings.Contains(rep.Skipped[0], "geändert") {
			t.Errorf("%s: skipped %v", format, rep.Skipped)
		}
		if n := pr.applyTrChanges(rep.Changes); n != 4*2+1 {
			t.Errorf("%s: %d changes applied", format, n)
		}
		es := userEntries(pr)
		if es[0].Src != "Willkommen in Kalay!" || es[0].Tr["en"] != "EN: Willkommen in Kalay!" || es[0].Tr["it"] != "IT" {
			t.Errorf("%s: moved text: %+v", format, es[0])
		}
		if want := "FR; \"Hallo, wie geht es euch?\"\nzwei"; es[1].Tr["fr"] != want {
			t.Errorf("%s: fr %q", format, es[1].Tr["fr"])
		}
		if len(es[1].Old) > 0 || strings.Join(es[1].Missing, ",") != "it,es" {
			t.Errorf("%s: after import: old %v missing %v", format, es[1].Old, es[1].Missing)
		}
		if len(es[4].Tr) != 0 {
			t.Errorf("%s: edited text got %v", format, es[4].Tr)
		}
		// the same file again changes nothing
		rep, _ = pr.importTexts(filled)
		if len(rep.Changes) != 0 || rep.Same != 9 {
			t.Errorf("%s: again: %d changes, %d same", format, len(rep.Changes), rep.Same)
		}
		// "only missing" now lists the texts still missing a language
		file, _ = pr.exportTexts(format, true, nil, false)
		rows, _ = trRows(file)
		if len(rows) != 5 {
			t.Errorf("%s: %d rows still to translate", format, len(rows))
		}
	}
	// a file of another project
	pr := loadProj(t, oldProj)
	if _, err := pr.importTexts([]byte("id;quelle;en\nx/y;Something;Etwas\n")); err == nil {
		t.Error("a foreign file was read")
	}
}

func TestTrLineCheck(t *testing.T) {
	has := func(ws []string, s string) bool {
		for _, w := range ws {
			if strings.Contains(w, s) {
				return true
			}
		}
		return false
	}
	ok := "Bonjour! Comment allez-vous aujourd'hui, mes amis? Il fait beau à Kalay."
	if ws := checkMsg("Hallo!", ok, true, nil); len(ws) != 0 {
		t.Errorf("fine text: %v", ws)
	}
	long := "Donaudampfschifffahrtsgesellschaftskapitän!"
	if ws := checkMsg(long, long, false, nil); !has(ws, "Zeile zu lang") {
		t.Errorf("long word: %v", ws)
	}
	// a name counts as about 8 letters: 28 + 8 > 34
	name := "Ein Brief für {F01C}¯ aus dem fernen Kalay"
	if w := msgWidthOf("Ein Brief für {F01C}¯ aus dem"); w != 14+8+8 {
		t.Errorf("width %d", w)
	}
	for _, ln := range strings.Split(wrapMsg(name), "\n") {
		if msgWidthOf(ln) > msgWidth {
			t.Errorf("wrapped line too wide: %q", ln)
		}
	}
	if !strings.Contains(wrapMsg("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa {F01C} x"), "{F01C} x") {
		t.Errorf("code split from its parameter: %q", wrapMsg("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa {F01C} x"))
	}
	// codes must stay
	if ws := checkMsg("Hallo, {F01C}¯!", "Hello!", true, nil); !has(ws, "Steuercodes fehlen: {F01C}¯") {
		t.Errorf("codes: %v", ws)
	}
	if ws := checkMsg("Hallo!{F001}Wie geht's?", "Hello!\n\nHow are you?", true, nil); len(ws) != 0 {
		t.Errorf("box break: %v", ws)
	}
	// choices: same number of answers, not too long, not wrapped
	ch := "Ja!\nNein.{F016}"
	if ws := checkMsg(ch, "Oui!\nNon.\nPeut-être.{F016}", true, nil); !has(ws, "3 statt 2 Antworten") {
		t.Errorf("choice: %v", ws)
	}
	if ws := checkMsg(ch, "Oui, absolument, je suis tout à fait prêt!\nNon.{F016}", true, nil); !has(ws, "Antwort zu lang") {
		t.Errorf("choice answer: %v", ws)
	}
	if wrapMsg(trainingChoice["fr"]) != trainingChoice["fr"] {
		t.Errorf("choice wrapped: %q", wrapMsg(trainingChoice["fr"]))
	}
	// characters the font does not have
	if ws := checkMsg("Hallo", "Hello ☺", true, charSet("Hello ")); !has(ws, "☺") {
		t.Errorf("chars: %v", ws)
	}
	// Silver Dusk's own lines fit in every language
	for _, e := range (&Projekt{}).textEntries(nil, nil) {
		if len(e.Warn) > 0 {
			t.Errorf("%s: %v", e.ID, e.Warn)
		}
	}
}

func TestTrHash(t *testing.T) {
	// the builder computes the same (trHash in template.html)
	if h := trHash(" Hallo, wie geht es euch?\r\n"); h != "86808d14" {
		t.Fatalf("hash %q", h)
	}
	if h := trHash("Grüße"); h != "b8226e38" {
		t.Fatalf("hash %q", h)
	}
}

func TestTrAPI(t *testing.T) {
	out, err := texteAPI("list", []byte(oldProj), []byte(`{"langs":["de","en","fr"],"chars":"abc"}`))
	if err != nil {
		t.Fatal(err)
	}
	var l struct {
		Lang    string      `json:"lang"`
		Entries []TextEntry `json:"entries"`
	}
	if err := json.Unmarshal(out, &l); err != nil || l.Lang != "de" || len(l.Entries) < 5 || strings.Join(l.Entries[0].Missing, ",") != "en,fr" {
		t.Fatalf("list: %v %s", err, out)
	}
	file, err := texteAPI("export", []byte(oldProj), []byte(`{"format":"csv","missing":true,"langs":["de","en","fr"]}`))
	if err != nil || !strings.HasPrefix(string(file), "\ufeffid;wo;sprache;quelle;de;en;fr\r\n") {
		t.Fatalf("export: %v %q", err, file)
	}
	rep, err := texteAPI("import", []byte(oldProj), []byte(strings.Replace(string(file), "Willkommen in Kalay!;Willkommen in Kalay!;;", "Willkommen in Kalay!;Willkommen in Kalay!;Welcome to Kalay!;Bienvenue à Kalay !", 1)))
	if err != nil || !strings.Contains(string(rep), `"id":"staedte/0/figuren/1/text","lang":"fr","text":"Bienvenue à Kalay !"`) {
		t.Fatalf("import: %v %s", err, rep)
	}
}

// Silver Dusk's own after-the-end lines come in all five languages, fit the
// text window, keep the German codes and use only characters the game's
// font has; a project's own translation of one of them wins.
func TestTrAfterEndBuiltin(t *testing.T) {
	de, err := afterEndTalks(nil)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := afterEndTr()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for f, m := range de {
		n += len(m)
		for c := range m {
			if tr[f][c] == nil {
				t.Errorf("%s/%s: no translations", f, c)
			}
		}
	}
	for f, m := range tr {
		for c := range m {
			if _, ok := de[f][c]; !ok {
				t.Errorf("%s/%s: translated, but no German text", f, c)
			}
		}
	}
	if n != 178 {
		t.Errorf("%d after-the-end lines, want 178", n)
	}
	// characters the EU font draws (checked against the ROM's texts)
	font := charSet(" !\"'(),-.0123456789:;?ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz" +
		"ÄÖÜäöüßÀÂÇÈÉÊÔàâçèéêëîïôùûœìòÌÒáíóúñÁÍÓÚÑ¡¿—…’«»")
	pr := &Projekt{NachEndeOffen: true}
	seen := 0
	for _, e := range pr.textEntries(nil, font) {
		if e.Kind != "nachEnde" {
			continue
		}
		seen++
		if e.Lang != "de" || len(e.Missing) > 0 {
			t.Errorf("%s: language %s, missing %v", e.ID, e.Lang, e.Missing)
		}
		for _, w := range e.Warn {
			t.Errorf("%s (%s): %s", e.ID, w.Lang, w.Msg)
		}
	}
	if seen != n {
		t.Errorf("%d after-the-end rows, want %d", seen, n)
	}
	talks, err := pr.afterEndTalksL()
	if err != nil {
		t.Fatal(err)
	}
	for f, m := range talks {
		for c, lt := range m {
			for _, l := range trLangs {
				if strings.TrimSpace(lt[l]) == "" {
					t.Errorf("%s/%s: no %s text for the build", f, c, l)
				}
			}
		}
	}
	// a project's translation wins; a project's own German text drops ours
	pr.NachEndeTr = map[string]map[string]trField{"ccho_1": {"397": {"fr": "Autre texte."}}}
	pr.NachEndeTexte = map[string]map[string]string{"ccho_1": {"398": "Eigener Text."}}
	talks, _ = pr.afterEndTalksL()
	if got := talks["ccho_1"]["397"]["fr"]; got != "Autre texte." {
		t.Errorf("project translation: %q", got)
	}
	if got := talks["ccho_1"]["397"]["it"]; got != tr["ccho_1"]["397"]["it"] {
		t.Errorf("built-in translation next to the project's: %q", got)
	}
	if got := talks["ccho_1"]["398"]["en"]; got != "" {
		t.Errorf("own German text keeps the old translation: %q", got)
	}
}

// the languages of the mod: only the written one (no missing translations
// named) or all (one line in the log); checks of written texts stay on
func TestTrModLanguages(t *testing.T) {
	logOf := func(pr *Projekt) string {
		var b strings.Builder
		pr.logTranslationsL(trLangs, nil, func(f string, a ...any) { b.WriteString(fmt.Sprintf(f, a...) + "\n") })
		return b.String()
	}
	pr := loadProj(t, oldProj)
	if pr.hasOwnTranslations() || pr.allLangs() {
		t.Fatal("an old project without translations is for its own language")
	}
	if s := logOf(pr); s != "" {
		t.Fatalf("own language: log\n%s", s)
	}
	pr.ModSprachen = "alle"
	if s := logOf(pr); s != "⚠ 5 Texte noch nicht übersetzt – Projekt → Übersetzungen\n" {
		t.Fatalf("all languages: log\n%s", s)
	}
	// a translation of its own: all languages unless set otherwise
	pr.ModSprachen = ""
	pr.Staedte[0].Figuren[0].Tr = trMap{"text": {"en": "Hello!", "@en": trHash(pr.Staedte[0].Figuren[0].Text)}}
	if !pr.hasOwnTranslations() || !pr.allLangs() {
		t.Fatal("a project with translations is for all languages")
	}
	if s := logOf(pr); !strings.Contains(s, "5 Texte noch nicht übersetzt") {
		t.Fatalf("log\n%s", s)
	}
	pr.ModSprachen = "eigene"
	if pr.allLangs() {
		t.Fatal("set to own language")
	}
	// a line too long for the window is named in either mode
	pr.Staedte[0].Figuren[1].Text = "Donaudampfschifffahrtsgesellschaftskapitän!"
	s := logOf(pr)
	if strings.Contains(s, "übersetzt") || !strings.Contains(s, "Zeile zu lang") {
		t.Fatalf("own language, long line: log\n%s", s)
	}
	// stored in the project
	b, _ := json.Marshal(pr)
	if !strings.Contains(string(b), `"modSprachen":"eigene"`) {
		t.Fatalf("not saved: %s", b)
	}
}
