package main

// Automatic translation of the project's texts (builder/uebersetzen.js).
// Nothing leaves the computer unless the user set a service up and confirmed
// the texts in the page:
//
//   - Bergamot (offline, the default): Mozilla's translation engine runs in
//     the page (WebAssembly). The engine (npm package
//     @browsermt/bergamot-translator, MPL-2.0) and the language models
//     (Firefox Translations, from Mozilla's Remote Settings) are downloaded
//     once, when the user clicks to download a language, into the program's
//     folder (bergamot/), and served to the page from there.
//   - a local language model: Ollama or LM Studio on this computer (only
//     loopback addresses are reached).
//   - DeepL with the user's own key (online).
//
// The page sends texts in which the game's control codes and the glossary's
// terms are already protected; the services only see placeholders for them.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// TrSettings: the user's choice, kept in the program's settings.
type TrSettings struct {
	// Dienst: "" (none), "bergamot", "ollama", "lmstudio", "deepl"
	Dienst   string `json:"dienst,omitempty"`
	LLMURL   string `json:"llmUrl,omitempty"`
	Modell   string `json:"modell,omitempty"`
	DeepLKey string `json:"deeplKey,omitempty"`
}

func uiLangOK(l string) bool {
	switch l {
	case "de", "en", "fr", "it", "es":
		return true
	}
	return false
}

// the hosts of the downloads (variables for the tests)
var (
	bergamotNpm      = "https://registry.npmjs.org/@browsermt/bergamot-translator/-/bergamot-translator-0.4.9.tgz"
	bergamotNpmSHA   = "sha512-bNuuCwM/JnsIYQCKXcYKFT4Qc5vLMoB8Nbvz8ReIgs7xzebK8Sa+R8iEK8mLvNBe/WaZ6zrPaUQilLsRT/ea8Q==" // npm integrity of 0.4.9
	rsRecordsURL     = "https://firefox.settings.services.mozilla.com/v1/buckets/main/collections/translations-models/records"
	rsAttachmentBase = "https://firefox-settings-attachments.cdn.mozilla.net/"
	deeplFree        = "https://api-free.deepl.com"
	deeplPro         = "https://api.deepl.com"
	trClient         = &http.Client{Timeout: 10 * time.Minute}
)

func (a *App) trSettings() TrSettings {
	if a.cfg.Uebersetzer == nil {
		return TrSettings{}
	}
	return *a.cfg.Uebersetzer
}

func (a *App) bergamotDir() string { return filepath.Join(filepath.Dir(a.cfgPath), "bergamot") }

func trJSON(w http.ResponseWriter, v any, err error) {
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, v)
}

// loopbackURL: a local language model only, never a host elsewhere.
func loopbackURL(raw, def string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		raw = def
	}
	u, err := url.Parse(strings.TrimRight(raw, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("Ungültige Adresse des Sprachmodells")
	}
	host := u.Hostname()
	if host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return "", errors.New("Das Sprachmodell muss auf diesem Rechner laufen (localhost)")
		}
	}
	return u.String(), nil
}

func llmDefault(art string) string {
	if art == "lmstudio" {
		return "http://127.0.0.1:1234"
	}
	return "http://127.0.0.1:11434"
}

func postJSON(u string, hdr map[string]string, body, out any) error {
	b, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", u, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := trClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	rb, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s: %s %s", u, resp.Status, strings.TrimSpace(string(rb[:min(len(rb), 300)])))
	}
	return json.Unmarshal(rb, out)
}

func getJSON(u string, out any) error {
	resp, err := trClient.Get(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("%s: %s", u, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(out)
}

// llmModels lists the models installed in Ollama or LM Studio.
func llmModels(art, base string) ([]string, error) {
	var out []string
	if art == "lmstudio" {
		var j struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := getJSON(base+"/v1/models", &j); err != nil {
			return nil, err
		}
		for _, m := range j.Data {
			out = append(out, m.ID)
		}
	} else {
		var j struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := getJSON(base+"/api/tags", &j); err != nil {
			return nil, err
		}
		for _, m := range j.Models {
			out = append(out, m.Name)
		}
	}
	sort.Strings(out)
	return out, nil
}

// llmChat asks the local model once (a system text and the text to translate).
func llmChat(art, base, model, system, prompt string) (string, error) {
	msgs := []map[string]string{{"role": "system", "content": system}, {"role": "user", "content": prompt}}
	if art == "lmstudio" {
		var j struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := postJSON(base+"/v1/chat/completions", nil, map[string]any{"model": model, "messages": msgs, "temperature": 0.2, "stream": false}, &j); err != nil {
			return "", err
		}
		if len(j.Choices) == 0 {
			return "", errors.New("leere Antwort des Sprachmodells")
		}
		return j.Choices[0].Message.Content, nil
	}
	var j struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := postJSON(base+"/api/chat", nil, map[string]any{"model": model, "messages": msgs, "stream": false, "options": map[string]any{"temperature": 0.2}}, &j); err != nil {
		return "", err
	}
	return j.Message.Content, nil
}

// deeplTranslate: the user's own key (keys of the free plan end in ":fx").
func deeplTranslate(key string, texts []string, from, to string) ([]string, error) {
	if key == "" {
		return nil, errors.New("Kein DeepL-Schlüssel eingetragen")
	}
	base := deeplPro
	if strings.HasSuffix(key, ":fx") {
		base = deeplFree
	}
	tgt := strings.ToUpper(to)
	if tgt == "EN" {
		tgt = "EN-GB"
	}
	var j struct {
		Translations []struct {
			Text string `json:"text"`
		} `json:"translations"`
	}
	err := postJSON(base+"/v2/translate", map[string]string{"Authorization": "DeepL-Auth-Key " + key},
		map[string]any{"text": texts, "source_lang": strings.ToUpper(from), "target_lang": tgt, "tag_handling": "xml", "preserve_formatting": true}, &j)
	if err != nil {
		return nil, err
	}
	if len(j.Translations) != len(texts) {
		return nil, errors.New("DeepL: falsche Zahl von Antworten")
	}
	out := make([]string, len(texts))
	for i, t := range j.Translations {
		out[i] = t.Text
	}
	return out, nil
}

// ---- Bergamot: engine and models in the program's folder ----

// rsRecord: a file of a translation model in Mozilla's Remote Settings.
type rsRecord struct {
	Name           string `json:"name"`
	FromLang       string `json:"fromLang"`
	ToLang         string `json:"toLang"`
	SourceLanguage string `json:"sourceLanguage"`
	TargetLanguage string `json:"targetLanguage"`
	FileType       string `json:"fileType"`
	Version        string `json:"version"`
	Filter         string `json:"filter_expression"`
	Attachment     struct {
		Hash     string `json:"hash"`
		Size     int64  `json:"size"`
		Location string `json:"location"`
	} `json:"attachment"`
}

func (r rsRecord) from() string { return firstNonEmpty(r.FromLang, r.SourceLanguage) }
func (r rsRecord) to() string   { return firstNonEmpty(r.ToLang, r.TargetLanguage) }

// versionKey orders "1.0" < "1.1" < "2.0"; pre-releases ("2.0a1") are left out.
func versionKey(v string) (string, bool) {
	if strings.ContainsAny(v, "ab") || v == "" {
		return "", false
	}
	var parts []string
	for _, p := range strings.Split(v, ".") {
		parts = append(parts, fmt.Sprintf("%06s", p))
	}
	return strings.Join(parts, "."), true
}

// bmModels: the newest released model files of each language pair, by pair ("deen").
func bmModels(recs []rsRecord) map[string]map[string]rsRecord {
	best := map[string]string{}
	for _, r := range recs {
		k, ok := versionKey(r.Version)
		if !ok || r.Filter != "" || len(r.from()) != 2 || len(r.to()) != 2 {
			continue
		}
		p := r.from() + r.to()
		if k > best[p] {
			best[p] = k
		}
	}
	out := map[string]map[string]rsRecord{}
	for _, r := range recs {
		k, ok := versionKey(r.Version)
		p := r.from() + r.to()
		if !ok || r.Filter != "" || k != best[p] {
			continue
		}
		if out[p] == nil {
			out[p] = map[string]rsRecord{}
		}
		out[p][r.FileType] = r
	}
	return out
}

func (a *App) bmRecords(refresh bool) ([]rsRecord, error) {
	f := filepath.Join(a.bergamotDir(), "records.json")
	var j struct {
		Data []rsRecord `json:"data"`
	}
	if b, err := os.ReadFile(f); err == nil && !refresh {
		if json.Unmarshal(b, &j) == nil {
			return j.Data, nil
		}
	}
	if err := getJSON(rsRecordsURL, &j); err != nil {
		return nil, err
	}
	os.MkdirAll(a.bergamotDir(), 0755)
	b, _ := json.Marshal(j)
	os.WriteFile(f, b, 0644)
	return j.Data, nil
}

// bmLangs: the game's languages; a model goes from or to English.
var bmLangs = []string{"de", "fr", "it", "es"}

type bmPair struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Size   int64  `json:"size"`
	Loaded bool   `json:"loaded"`
}

func (a *App) bmFile(r rsRecord) string {
	return filepath.Join(a.bergamotDir(), "models", r.from()+r.to(), filepath.Base(r.Name))
}

func (a *App) bmStatus(refresh bool) (map[string]any, error) {
	_, engErr := os.Stat(filepath.Join(a.bergamotDir(), "engine", "translator.js"))
	out := map[string]any{"engine": engErr == nil, "engineSize": 5300000, "pairs": []bmPair{}}
	recs, err := a.bmRecords(refresh)
	if err != nil {
		out["error"] = err.Error()
		return out, nil
	}
	ms := bmModels(recs)
	var pairs []bmPair
	for _, l := range bmLangs {
		for _, p := range [][2]string{{l, "en"}, {"en", l}} {
			files := ms[p[0]+p[1]]
			if len(files) == 0 {
				continue
			}
			bp := bmPair{From: p[0], To: p[1], Loaded: true}
			for _, r := range files {
				bp.Size += r.Attachment.Size
				if st, err := os.Stat(a.bmFile(r)); err != nil || st.Size() == 0 {
					bp.Loaded = false
				}
			}
			pairs = append(pairs, bp)
		}
	}
	out["pairs"] = pairs
	return out, nil
}

func trDownload(u string) ([]byte, error) {
	resp, err := trClient.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 512<<20))
}

// bmEngine downloads the engine once (the npm package, checked by its integrity).
func (a *App) bmEngine() error {
	dir := filepath.Join(a.bergamotDir(), "engine")
	if _, err := os.Stat(filepath.Join(dir, "translator.js")); err == nil {
		return nil
	}
	b, err := trDownload(bergamotNpm)
	if err != nil {
		return err
	}
	if want := strings.TrimPrefix(bergamotNpmSHA, "sha512-"); want != "" {
		h := sha512.Sum512(b)
		if base64.StdEncoding.EncodeToString(h[:]) != want {
			return errors.New("Bergamot: die Datei des Übersetzers stimmt nicht (Prüfsumme)")
		}
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	tmp := dir + ".tmp"
	os.RemoveAll(tmp)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := path.Clean(strings.TrimPrefix(h.Name, "package/"))
		if h.Typeflag != tar.TypeReg || strings.HasPrefix(name, "..") || path.IsAbs(name) {
			continue
		}
		f := filepath.Join(tmp, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(f), 0755)
		data, err := io.ReadAll(io.LimitReader(tr, 64<<20))
		if err != nil {
			return err
		}
		if err := os.WriteFile(f, data, 0644); err != nil {
			return err
		}
	}
	os.RemoveAll(dir)
	return os.Rename(tmp, dir)
}

// bmLoad downloads the model files of one language pair (and the engine).
func (a *App) bmLoad(from, to string) error {
	if err := a.bmEngine(); err != nil {
		return err
	}
	recs, err := a.bmRecords(false)
	if err != nil {
		return err
	}
	files := bmModels(recs)[from+to]
	if len(files) == 0 {
		return fmt.Errorf("Kein Sprachmodell %s → %s", from, to)
	}
	for _, r := range files {
		f := a.bmFile(r)
		if st, err := os.Stat(f); err == nil && st.Size() > 0 {
			continue
		}
		b, err := trDownload(rsAttachmentBase + strings.TrimLeft(r.Attachment.Location, "/"))
		if err != nil {
			return err
		}
		if h := sha256.Sum256(b); r.Attachment.Hash != "" && hex.EncodeToString(h[:]) != r.Attachment.Hash {
			return fmt.Errorf("Sprachmodell %s: Prüfsumme stimmt nicht", r.Name)
		}
		if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b { // stored packed
			if zr, err := gzip.NewReader(bytes.NewReader(b)); err == nil {
				if u, err := io.ReadAll(zr); err == nil {
					b = u
				}
			}
		}
		os.MkdirAll(filepath.Dir(f), 0755)
		if err := os.WriteFile(f+".tmp", b, 0644); err != nil {
			return err
		}
		if err := os.Rename(f+".tmp", f); err != nil {
			return err
		}
	}
	return nil
}

// bmRegistry: the engine's model list (translator.js), the files served from here.
func (a *App) bmRegistry() (map[string]map[string]any, error) {
	recs, err := a.bmRecords(false)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]any{}
	for pair, files := range bmModels(recs) {
		ok := true
		ent := map[string]any{}
		for typ, r := range files {
			f := a.bmFile(r)
			st, err := os.Stat(f)
			if err != nil {
				ok = false
				break
			}
			// the hash is of the file as served (it may have been unpacked)
			b, _ := os.ReadFile(f)
			h := sha256.Sum256(b)
			ent[typ] = map[string]any{"name": "/api/sp/bergamot/datei/" + pair + "/" + filepath.Base(r.Name), "size": st.Size(), "expectedSha256Hash": hex.EncodeToString(h[:])}
		}
		if ok && len(ent) > 0 {
			out[pair] = ent
		}
	}
	return out, nil
}

func (a *App) routesTranslate(mux *http.ServeMux) {
	a.routesGlossary(mux)
	mux.HandleFunc("/api/sp/uebersetzer", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if r.Method == "POST" {
			var s TrSettings
			if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
				fail(w, err)
				return
			}
			old := a.trSettings()
			if s.DeepLKey == "•" { // the page does not know the key: keep it
				s.DeepLKey = old.DeepLKey
			}
			a.cfg.Uebersetzer = &s
			a.saveConfig()
		}
		s := a.trSettings()
		if s.DeepLKey != "" {
			s.DeepLKey = "•"
		}
		writeJSON(w, s)
	})
	mux.HandleFunc("/api/sp/llm/modelle", func(w http.ResponseWriter, r *http.Request) {
		art := r.URL.Query().Get("art")
		base, err := loopbackURL(r.URL.Query().Get("url"), llmDefault(art))
		if err != nil {
			fail(w, err)
			return
		}
		m, err := llmModels(art, base)
		trJSON(w, map[string]any{"modelle": m, "url": base}, err)
	})
	mux.HandleFunc("/api/sp/llm", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ System, Prompt string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		s := a.trSettings()
		a.mu.Unlock()
		if s.Dienst != "ollama" && s.Dienst != "lmstudio" {
			fail(w, errors.New("Kein lokales Sprachmodell eingerichtet"))
			return
		}
		base, err := loopbackURL(s.LLMURL, llmDefault(s.Dienst))
		if err != nil {
			fail(w, err)
			return
		}
		t, err := llmChat(s.Dienst, base, s.Modell, req.System, req.Prompt)
		trJSON(w, map[string]any{"text": t}, err)
	})
	mux.HandleFunc("/api/sp/deepl", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Texts    []string
			From, To string
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		s := a.trSettings()
		a.mu.Unlock()
		if s.Dienst != "deepl" {
			fail(w, errors.New("DeepL ist nicht eingerichtet"))
			return
		}
		t, err := deeplTranslate(s.DeepLKey, req.Texts, req.From, req.To)
		trJSON(w, map[string]any{"texts": t}, err)
	})
	mux.HandleFunc("/api/sp/bergamot/status", func(w http.ResponseWriter, r *http.Request) {
		st, err := a.bmStatus(r.URL.Query().Has("neu"))
		trJSON(w, st, err)
	})
	mux.HandleFunc("/api/sp/bergamot/laden", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ From, To string }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		err := a.bmLoad(req.From, req.To)
		trJSON(w, map[string]any{"ok": err == nil}, err)
	})
	mux.HandleFunc("/api/sp/bergamot/registry.json", func(w http.ResponseWriter, r *http.Request) {
		reg, err := a.bmRegistry()
		trJSON(w, reg, err)
	})
	serve := func(w http.ResponseWriter, base, rel string) {
		rel = path.Clean("/" + rel)[1:]
		f := filepath.Join(base, filepath.FromSlash(rel))
		b, err := os.ReadFile(f)
		if err != nil || rel == "" {
			http.NotFound(w, nil)
			return
		}
		ct := mime.TypeByExtension(filepath.Ext(f))
		switch filepath.Ext(f) {
		case ".js":
			ct = "text/javascript; charset=utf-8"
		case ".wasm":
			ct = "application/wasm"
		case "":
			ct = "application/octet-stream"
		}
		w.Header().Set("Content-Type", ct)
		w.Write(b)
	}
	mux.HandleFunc("/api/sp/bergamot/engine/", func(w http.ResponseWriter, r *http.Request) {
		serve(w, filepath.Join(a.bergamotDir(), "engine"), strings.TrimPrefix(r.URL.Path, "/api/sp/bergamot/engine/"))
	})
	mux.HandleFunc("/api/sp/bergamot/datei/", func(w http.ResponseWriter, r *http.Request) {
		serve(w, filepath.Join(a.bergamotDir(), "models"), strings.TrimPrefix(r.URL.Path, "/api/sp/bergamot/datei/"))
	})
}
