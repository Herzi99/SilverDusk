package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The translation services, each against a stand-in server (no network).
func TestTranslateServices(t *testing.T) {
	if _, err := loopbackURL("http://192.168.1.5:11434", ""); err == nil {
		t.Fatal("a model on another computer must be refused")
	}
	if u, err := loopbackURL("", "http://127.0.0.1:11434"); err != nil || u != "http://127.0.0.1:11434" {
		t.Fatal(u, err)
	}
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = nil
		json.Unmarshal(b, &got)
		switch r.URL.Path {
		case "/api/tags":
			w.Write([]byte(`{"models":[{"name":"qwen2.5:7b"},{"name":"llama3:8b"}]}`))
		case "/v1/models":
			w.Write([]byte(`{"data":[{"id":"mistral-7b"}]}`))
		case "/api/chat":
			w.Write([]byte(`{"message":{"content":"Bonjour ⟦0⟧"}}`))
		case "/v1/chat/completions":
			w.Write([]byte(`{"choices":[{"message":{"content":"Ciao"}}]}`))
		case "/v2/translate":
			if r.Header.Get("Authorization") != "DeepL-Auth-Key k:fx" {
				w.WriteHeader(403)
				return
			}
			w.Write([]byte(`{"translations":[{"text":"Hello <x id=\"0\"/>"},{"text":"Two"}]}`))
		}
	}))
	defer srv.Close()
	m, err := llmModels("ollama", srv.URL)
	if err != nil || strings.Join(m, ",") != "llama3:8b,qwen2.5:7b" {
		t.Fatal(m, err)
	}
	if m, _ := llmModels("lmstudio", srv.URL); len(m) != 1 || m[0] != "mistral-7b" {
		t.Fatal(m)
	}
	if s, err := llmChat("ollama", srv.URL, "qwen2.5:7b", "sys", "Hallo ⟦0⟧"); err != nil || s != "Bonjour ⟦0⟧" || got["model"] != "qwen2.5:7b" {
		t.Fatal(s, err, got)
	}
	if s, _ := llmChat("lmstudio", srv.URL, "m", "sys", "Hallo"); s != "Ciao" {
		t.Fatal(s)
	}
	deeplFree = srv.URL
	tx, err := deeplTranslate("k:fx", []string{"Hallo <x id=\"0\"/>", "Zwei"}, "de", "en")
	if err != nil || tx[0] != `Hello <x id="0"/>` || got["target_lang"] != "EN-GB" || got["tag_handling"] != "xml" {
		t.Fatal(tx, err, got)
	}
}

// Bergamot: the newest model files of a pair from Remote Settings, downloaded
// once into the program's folder and listed for the engine.
func TestBergamotModels(t *testing.T) {
	model := []byte("MODEL-DATA")
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write([]byte("LEX"))
	zw.Close()
	h := func(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
	var tgz bytes.Buffer
	{
		g := gzip.NewWriter(&tgz)
		tw := tar.NewWriter(g)
		for _, f := range []string{"package/translator.js", "package/worker/translator-worker.js", "package/../evil.js"} {
			tw.WriteHeader(&tar.Header{Name: f, Mode: 0644, Size: 2, Typeflag: tar.TypeReg})
			tw.Write([]byte("//"))
		}
		tw.Close()
		g.Close()
	}
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		switch r.URL.Path {
		case "/records":
			recs := []map[string]any{
				{"name": "model.deen.bin", "fromLang": "de", "toLang": "en", "fileType": "model", "version": "1.0", "attachment": map[string]any{"hash": h(model), "size": len(model), "location": "a/model"}},
				{"name": "lex.deen.s2t.bin", "fromLang": "de", "toLang": "en", "fileType": "lex", "version": "1.0", "attachment": map[string]any{"hash": h(gz.Bytes()), "size": gz.Len(), "location": "a/lex"}},
				{"name": "model.old.bin", "fromLang": "de", "toLang": "en", "fileType": "model", "version": "0.9", "attachment": map[string]any{"location": "a/old"}},
				{"name": "model.pre.bin", "fromLang": "de", "toLang": "en", "fileType": "model", "version": "2.0a1", "attachment": map[string]any{"location": "a/pre"}},
				{"name": "vocab.deen.spm", "sourceLanguage": "de", "targetLanguage": "en", "fileType": "vocab", "version": "1.0", "attachment": map[string]any{"hash": h([]byte("V")), "size": 1, "location": "a/vocab"}},
			}
			json.NewEncoder(w).Encode(map[string]any{"data": recs})
		case "/a/model":
			w.Write(model)
		case "/a/lex":
			w.Write(gz.Bytes())
		case "/a/vocab":
			w.Write([]byte("V"))
		case "/npm.tgz":
			w.Write(tgz.Bytes())
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	rsRecordsURL, rsAttachmentBase, bergamotNpm, bergamotNpmSHA = srv.URL+"/records", srv.URL+"/", srv.URL+"/npm.tgz", ""
	dir := t.TempDir()
	a := &App{cfgPath: filepath.Join(dir, "SilverDawnStoryPatch", "config.json")}
	st, _ := a.bmStatus(false)
	pairs := st["pairs"].([]bmPair)
	if len(pairs) != 1 || pairs[0].From != "de" || pairs[0].Loaded || pairs[0].Size != int64(len(model)+gz.Len()+1) {
		t.Fatalf("%+v", st)
	}
	if err := a.bmLoad("de", "en"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(a.bergamotDir(), "models", "deen", "lex.deen.s2t.bin")); string(b) != "LEX" {
		t.Fatal("packed model file not unpacked", string(b))
	}
	if _, err := os.Stat(filepath.Join(a.bergamotDir(), "engine", "worker", "translator-worker.js")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(a.bergamotDir(), "evil.js")); err == nil {
		t.Fatal("a path out of the engine folder was written")
	}
	n := hits
	if err := a.bmLoad("de", "en"); err != nil || hits != n {
		t.Fatal("downloaded twice", err)
	}
	reg, err := a.bmRegistry()
	if err != nil || reg["deen"]["lex"].(map[string]any)["expectedSha256Hash"] != h([]byte("LEX")) || reg["deen"]["model"].(map[string]any)["name"] != "/api/sp/bergamot/datei/deen/model.deen.bin" {
		t.Fatalf("%v %v", reg, err)
	}
	if st, _ := a.bmStatus(false); !st["engine"].(bool) || !st["pairs"].([]bmPair)[0].Loaded {
		t.Fatalf("%+v", st)
	}
}
