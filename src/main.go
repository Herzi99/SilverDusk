package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// web/*.js: i18n.js and motion.js (builder/build.py writes motion.js)
//
//go:embed web/index.html web/*.js
var webFS embed.FS

type Config struct {
	LastROM string         `json:"lastRom"`
	LastOut string         `json:"lastOut"`
	Lang    int            `json:"lang,omitempty"`
	UILang  string         `json:"uiLang,omitempty"`
	Models  map[int]string `json:"models"`
	// BaseROMs: ROMs the builder can build from, by SHA-1 (sdmark.go)
	BaseROMs map[string]string `json:"baseRoms,omitempty"`
	// AccessCode: the code that unlocked a test version (applock.go)
	AccessCode string `json:"accessCode,omitempty"`
}

type App struct {
	mu         sync.Mutex
	unlocked   bool // test version: a valid access code was entered
	game       *Game
	rom        *ROM
	cfg        Config
	cfgPath    string
	sprites    map[string][]byte
	lastPing   time.Time
	sdat       *SDAT
	extraDirty bool
	mapViews   map[string]mapView
	allKinds   []InstKind
	buildUndo  map[string][]buildSnapshot
	// world map tile being built (wmgen.go): buildTerrain writes into these
	tileModel *MapModel
	tileCol   *ColFile
	texIndex  []TexEntry
	texPNG    map[string][]byte
	maxBudget *budget
	objSrc    map[string]string
	// langArg: interface language from the command line (--lang de/en);
	// it wins over the saved one until the language is chosen in the page
	langArg string
}

func (a *App) loadConfig() {
	dir, _ := os.UserConfigDir()
	if dir == "" {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	a.cfgPath = filepath.Join(dir, "silverdusk", "config.json")
	b, err := os.ReadFile(a.cfgPath)
	if err != nil { // settings of an earlier DawnLab-based version
		b, err = os.ReadFile(filepath.Join(dir, "dawnlab", "config.json"))
	}
	if err == nil {
		if err := json.Unmarshal(b, &a.cfg); err != nil {
			// a broken settings file: start with the defaults, but say so
			fmt.Println("Einstellungen nicht lesbar, Standardwerte:", a.cfgPath, err)
		}
	}
	if a.cfg.Models == nil {
		a.cfg.Models = map[int]string{}
	}
}

func (a *App) saveConfig() {
	os.MkdirAll(filepath.Dir(a.cfgPath), 0755)
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	os.WriteFile(a.cfgPath, b, 0644)
}

func (a *App) models() map[int]string {
	m := defaultModels()
	for k, v := range a.cfg.Models {
		m[k] = v
	}
	return m
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(400)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func (a *App) payload() map[string]interface{} {
	var folders []string
	for _, n := range a.rom.FilesUnder(a.rom.ModelDir()) {
		if strings.HasSuffix(n, ".cbarc") {
			parts := strings.Split(n, "/")
			folders = append(folders, parts[len(parts)-2])
		}
	}
	sort.Strings(folders)
	return map[string]interface{}{
		"rom":          a.rom.Path,
		"enemies":      a.game.Enemies,
		"groups":       a.game.Groups,
		"tables":       a.game.Tables,
		"areas":        a.game.Areas,
		"abilities":    a.game.Abilities,
		"abilityDesc":  a.game.AbilDesc,
		"items":        a.game.Items,
		"models":       a.models(),
		"modelFolders": folders,
		"suggestOut":   a.suggestOut(),
		"region":       a.game.Region,
		"languages":    a.game.Region.Langs,
		"lang":         a.game.Lang,
	}
}

func (a *App) suggestOut() string {
	if a.rom == nil {
		return ""
	}
	if a.cfg.LastOut != "" && a.cfg.LastOut != a.rom.Path {
		return a.cfg.LastOut
	}
	dir := filepath.Dir(a.rom.Path)
	base := strings.TrimSuffix(filepath.Base(a.rom.Path), filepath.Ext(a.rom.Path))
	if strings.HasSuffix(base, " [Hard]") {
		return a.rom.Path
	}
	return filepath.Join(dir, base+" [Hard].nds")
}

func (a *App) open(path string) error {
	path = strings.TrimSpace(path)
	if strings.HasPrefix(path, "file://") {
		path = strings.TrimPrefix(path, "file://")
	}
	r, err := LoadROM(path)
	if err != nil {
		return err
	}
	lang := a.cfg.Lang
	if lang == 0 {
		lang = 1
	}
	g, err := LoadGame(r, lang)
	if err != nil {
		return err
	}
	a.rom, a.game = r, g
	a.sprites = map[string][]byte{}
	a.sdat = nil
	a.extraDirty = false
	a.mapViews = map[string]mapView{}
	a.allKinds = nil
	a.buildUndo = nil
	a.texIndex = nil
	a.texPNG = nil
	a.maxBudget = nil
	a.objSrc = nil
	a.cfg.LastROM = path
	a.rememberBase(path, r.Data)
	a.saveConfig()
	return nil
}

// winPick shows the Windows file dialog through PowerShell. The start path is
// passed in an environment variable so it is never parsed as script.
func winPick(save bool, start string) (string, error) {
	kind := "OpenFileDialog"
	if save {
		kind = "SaveFileDialog"
	}
	script := `[Console]::OutputEncoding=[Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
$d = New-Object System.Windows.Forms.` + kind + `
$d.Title = 'Silver Dusk'
$d.Filter = 'Nintendo DS ROM (*.nds)|*.nds|All files (*.*)|*.*'
$s = $env:DAWNLAB_START
if ($s) { try { $d.InitialDirectory = [IO.Path]::GetDirectoryName($s); $d.FileName = [IO.Path]::GetFileName($s) } catch {} }
# an invisible owner window that stays on top, so the dialog does not
# open behind the browser
$o = New-Object System.Windows.Forms.Form
$o.TopMost = $true; $o.ShowInTaskbar = $false; $o.StartPosition = 'CenterScreen'
$o.Size = New-Object System.Drawing.Size(1,1); $o.Opacity = 0
$o.Show(); $o.Activate()
$r = $d.ShowDialog($o)
$o.Close()
if ($r -eq [System.Windows.Forms.DialogResult]::OK) { [Console]::Out.Write($d.FileName) } else { exit 1 }`
	cmd := exec.Command("powershell", "-NoProfile", "-STA", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.Env = append(os.Environ(), "DAWNLAB_START="+start)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 && stderr.Len() == 0 {
		return "", errors.New("cancelled")
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "", fmt.Errorf("the Windows file dialog could not be opened (%v %s); type the path instead", err, msg)
	}
	if len(out) == 0 {
		return "", errors.New("cancelled")
	}
	return strings.TrimSpace(string(out)), nil
}

func pickFile(save bool, start string) (string, error) {
	if runtime.GOOS == "windows" {
		return winPick(save, start)
	}
	args := []string{"--file-selection", "--title=Silver Dusk"}
	if save {
		args = append(args, "--save", "--confirm-overwrite")
	}
	if start != "" {
		args = append(args, "--filename="+start)
	}
	args = append(args, "--file-filter=Nintendo DS ROM | *.nds *.NDS", "--file-filter=All files | *")
	if _, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command("zenity", args...).Output()
		if err != nil {
			return "", errors.New("cancelled")
		}
		return strings.TrimSpace(string(out)), nil
	}
	if _, err := exec.LookPath("kdialog"); err == nil {
		mode := "--getopenfilename"
		if save {
			mode = "--getsavefilename"
		}
		out, err := exec.Command("kdialog", mode, start, "*.nds").Output()
		if err != nil {
			return "", errors.New("cancelled")
		}
		return strings.TrimSpace(string(out)), nil
	}
	return "", errors.New("no file dialog found, type the path instead")
}

// motionStub stands in for web/motion.js when the page was not built.
const motionStub = `window.SDM={hold(b,f,q){if(b&&f)b.onclick=()=>{if(confirm(q||'?'))f()};return b},ok:q=>confirm(q),` +
	`busy:()=>({progress(){},done(){}}),skel:()=>({done(){}}),reveal(){},reduced:()=>true,setReduced(){},setting:()=>false}`

func (a *App) routes() *http.ServeMux {
	mux := http.NewServeMux()
	a.routes2(mux)
	a.routesBuild(mux)
	a.routesBaukasten(mux)
	mux.HandleFunc("/i18n.js", func(w http.ResponseWriter, r *http.Request) {
		b, _ := webFS.ReadFile("web/i18n.js")
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(b)
	})
	// the motion module of the editors page; without a build only a stand-in
	// that keeps every hook working without motion
	mux.HandleFunc("/motion.js", func(w http.ResponseWriter, r *http.Request) {
		b, err := webFS.ReadFile("web/motion.js")
		if err != nil {
			b = []byte(motionStub)
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(b)
	})
	// "/" is the Silver Dusk builder (baukasten_app.go); the editors live
	// under /editor
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			b, _ := bkFS.ReadFile("web/baukasten.html")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(b)
			return
		}
		b, _ := webFS.ReadFile("web/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		a.lastPing = time.Now()
		a.mu.Unlock()
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.game == nil {
			writeJSON(w, map[string]interface{}{"loaded": false, "lastRom": a.cfg.LastROM})
			return
		}
		p := a.payload()
		p["loaded"] = true
		writeJSON(w, p)
	})
	mux.HandleFunc("/api/browse", func(w http.ResponseWriter, r *http.Request) {
		save := r.URL.Query().Get("save") == "1"
		p, err := pickFile(save, r.URL.Query().Get("start"))
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]string{"path": p})
	})
	mux.HandleFunc("/api/open", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Path string }
		json.NewDecoder(r.Body).Decode(&req)
		a.mu.Lock()
		defer a.mu.Unlock()
		if err := a.open(req.Path); err != nil {
			fail(w, err)
			return
		}
		p := a.payload()
		p["loaded"] = true
		writeJSON(w, p)
	})
	mux.HandleFunc("/api/lang", func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Lang int }
		json.NewDecoder(r.Body).Decode(&req)
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.game == nil {
			fail(w, errors.New("no ROM loaded"))
			return
		}
		if err := a.game.SetLang(req.Lang); err != nil {
			fail(w, err)
			return
		}
		a.sprites = map[string][]byte{}
		a.cfg.Lang = a.game.Lang
		a.saveConfig()
		p := a.payload()
		p["loaded"] = true
		writeJSON(w, p)
	})
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if r.Method == "POST" {
			var req struct {
				UILang string `json:"uiLang"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				fail(w, err)
				return
			}
			if req.UILang != "en" && req.UILang != "de" {
				fail(w, errors.New("unknown interface language"))
				return
			}
			a.cfg.UILang = req.UILang
			a.saveConfig()
			a.langArg = ""
		}
		lang := a.cfg.UILang
		if a.langArg != "" {
			lang = a.langArg
		}
		writeJSON(w, map[string]string{"uiLang": lang})
	})
	mux.HandleFunc("/api/region", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.game == nil {
			fail(w, errors.New("no ROM loaded"))
			return
		}
		writeJSON(w, a.game.Report())
	})
	mux.HandleFunc("/api/save", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enemies []Enemy    `json:"enemies"`
			Groups  []Group    `json:"groups"`
			Tables  []EncTable `json:"tables"`
			Out     string     `json:"out"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.game == nil {
			fail(w, errors.New("no ROM loaded"))
			return
		}
		out := strings.TrimSpace(req.Out)
		if out == "" {
			fail(w, errors.New("choose where to save the new ROM"))
			return
		}
		if !strings.HasSuffix(strings.ToLower(out), ".nds") {
			out += ".nds"
		}
		src, _ := filepath.Abs(a.rom.Path)
		dst, _ := filepath.Abs(out)
		orig := strings.TrimSuffix(filepath.Base(src), filepath.Ext(src))
		if src == dst && !strings.HasSuffix(orig, " [Hard]") {
			fail(w, errors.New("that is your original ROM, pick a different file name so the original stays safe"))
			return
		}
		a.game.Apply(req.Enemies, req.Groups, req.Tables)
		if err := a.game.Save(dst); err != nil {
			fail(w, err)
			return
		}
		a.cfg.LastOut = dst
		a.extraDirty = false
		a.saveConfig()
		writeJSON(w, map[string]string{"saved": dst})
	})
	mux.HandleFunc("/api/patch", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enemies []Enemy    `json:"enemies"`
			Groups  []Group    `json:"groups"`
			Tables  []EncTable `json:"tables"`
			Out     string     `json:"out"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			fail(w, err)
			return
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.game == nil {
			fail(w, errors.New("no ROM loaded"))
			return
		}
		out := strings.TrimSpace(req.Out)
		if out == "" {
			fail(w, errors.New("choose where to save the patch"))
			return
		}
		out = strings.TrimSuffix(out, filepath.Ext(out)) + ".xdelta"
		src, err := os.ReadFile(a.rom.Path)
		if err != nil {
			fail(w, err)
			return
		}
		clean := sha1Hex(src) == cleanEUSHA1
		a.game.Apply(req.Enemies, req.Groups, req.Tables)
		tgt := a.game.BuildROM()
		p := vcdiffEncode(src, tgt)
		if back, err := vcdiffDecode(src, p); err != nil || !bytes.Equal(back, tgt) {
			fail(w, errors.New("the patch did not check out, nothing was written"))
			return
		}
		if err := writeFileAtomic(out, p); err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]any{"saved": out, "bytes": len(p), "clean": clean, "base": sha1Hex(src)})
	})
	mux.HandleFunc("/api/model", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID     int    `json:"id"`
			Folder string `json:"folder"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		a.mu.Lock()
		defer a.mu.Unlock()
		if req.Folder == "" {
			delete(a.cfg.Models, req.ID)
		} else {
			a.cfg.Models[req.ID] = req.Folder
		}
		a.saveConfig()
		writeJSON(w, a.models())
	})
	mux.HandleFunc("/sprite/", func(w http.ResponseWriter, r *http.Request) {
		folder := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/sprite/"), ".png")
		size, _ := strconv.Atoi(r.URL.Query().Get("s"))
		if size < 32 || size > 512 {
			size = 128
		}
		a.mu.Lock()
		rom := a.rom
		key := fmt.Sprintf("%s@%d", folder, size)
		b, ok := a.sprites[key]
		a.mu.Unlock()
		if rom == nil {
			http.NotFound(w, r)
			return
		}
		if !ok {
			var err error
			b, err = RenderEnemyModel(rom, rom.modelPath(folder), size)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			a.mu.Lock()
			a.sprites[key] = b
			a.mu.Unlock()
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=3600")
		w.Write(b)
	})
	return mux
}

func openWindow(url string) {
	if b := strings.TrimSpace(os.Getenv("DAWNLAB_BROWSER")); b != "" {
		f := strings.Fields(b)
		cmd := exec.Command(f[0], append(f[1:], url)...)
		if cmd.Start() == nil {
			go cmd.Wait()
			return
		}
	}
	app := "--app=" + url
	if runtime.GOOS == "windows" {
		var paths []string
		for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
			base := os.Getenv(env)
			if base == "" {
				continue
			}
			paths = append(paths,
				filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "Vivaldi", "Application", "vivaldi.exe"),
				filepath.Join(base, "Chromium", "Application", "chrome.exe"))
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				cmd := exec.Command(p, app)
				if cmd.Start() == nil {
					go cmd.Wait()
					return
				}
			}
		}
		cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
		if cmd.Start() == nil {
			go cmd.Wait()
			return
		}
		fmt.Println("Open this address in your browser:", url)
		return
	}
	native := [][]string{
		{"brave-browser", app},
		{"brave", app},
		{"chromium", app},
		{"chromium-browser", app},
		{"google-chrome", app},
		{"google-chrome-stable", app},
		{"microsoft-edge", app},
		{"microsoft-edge-stable", app},
		{"vivaldi", app},
		{"vivaldi-stable", app},
		{"opera", app},
		{"firefox", "--new-window", url},
		{"firefox-esr", "--new-window", url},
		{"librewolf", "--new-window", url},
		{"waterfox", "--new-window", url},
		{"falkon", url},
		{"epiphany", url},
		{"midori", url},
	}
	flat := [][]string{
		{"com.brave.Browser", app},
		{"org.chromium.Chromium", app},
		{"com.google.Chrome", app},
		{"com.microsoft.Edge", app},
		{"com.vivaldi.Vivaldi", app},
		{"io.github.ungoogled_software.ungoogled_chromium", app},
		{"org.mozilla.firefox", "--new-window", url},
		{"io.gitlab.librewolf-community", "--new-window", url},
	}
	start := func(name string, args ...string) bool {
		cmd := exec.Command(name, args...)
		if cmd.Start() != nil {
			return false
		}
		go cmd.Wait()
		return true
	}
	_, hasFlatpak := exec.LookPath("flatpak")
	if hasFlatpak == nil && exec.Command("flatpak", "info", "com.brave.Browser").Run() == nil {
		if start("flatpak", "run", "com.brave.Browser", app, "--new-window") {
			return
		}
	}
	for _, t := range native {
		if _, err := exec.LookPath(t[0]); err == nil && start(t[0], t[1:]...) {
			return
		}
	}
	if hasFlatpak == nil {
		for _, t := range flat {
			if exec.Command("flatpak", "info", t[0]).Run() == nil && start("flatpak", append([]string{"run", t[0]}, t[1:]...)...) {
				return
			}
		}
	}
	for _, t := range [][]string{{"xdg-open", url}, {"gio", "open", url}, {"sensible-browser", url}, {"x-www-browser", url}, {"exo-open", url}} {
		if _, err := exec.LookPath(t[0]); err == nil && start(t[0], t[1:]...) {
			return
		}
	}
	fmt.Println("Open this address in your browser:", url)
}

// wasmEntry is set by the browser build (wasm_main.go).
var wasmEntry func()

// takeFlag takes a flag without a value (such as --editor) out of the
// command line and says whether it was there.
func takeFlag(name string) bool {
	found := false
	args := os.Args[:1]
	for _, arg := range os.Args[1:] {
		if arg == name {
			found = true
			continue
		}
		args = append(args, arg)
	}
	os.Args = args
	return found
}

// takeLangArg takes "--lang de" or "--lang=en" out of the command line and
// returns the language ("" when none or an unknown one is given). The
// builder and the editors start in it (see /api/settings).
func takeLangArg() string {
	lang := ""
	args := os.Args[:1]
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		switch {
		case arg == "--lang" && i+1 < len(os.Args):
			lang = os.Args[i+1]
			i++
		case strings.HasPrefix(arg, "--lang="):
			lang = strings.TrimPrefix(arg, "--lang=")
		default:
			args = append(args, arg)
		}
	}
	os.Args = args
	lang = strings.ToLower(lang)
	if lang != "de" && lang != "en" {
		return ""
	}
	return lang
}

func main() {
	if wasmEntry != nil {
		wasmEntry()
		return
	}
	// Silver Dawn's check of a built ROM: built again if an older builder
	// built it (rebuild.go). Without a window.
	if len(os.Args) > 2 && os.Args[1] == "--rebuild-if-old" {
		os.Exit(rebuildIfOld(os.Args[2]))
	}
	lang := takeLangArg()
	editor := takeFlag("--editor")
	if appLocked() && len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "--") {
		fmt.Println("Silver Dusk (test version): command line tools are not available.")
		return
	}
	if runExportTool(os.Args) { // file packages (export_cli.go)
		return
	}
	if runDevTool() {
		return
	}
	a := &App{sprites: map[string][]byte{}, mapViews: map[string]mapView{}, lastPing: time.Now(), langArg: lang}
	a.loadConfig()
	a.unlocked = appLocked() && codeOK(a.cfg.AccessCode)
	for _, arg := range os.Args[1:] {
		if strings.HasSuffix(strings.ToLower(arg), ".nds") {
			if err := a.open(arg); err != nil {
				fmt.Println(err)
			}
		}
	}
	if a.game == nil && a.cfg.LastROM != "" {
		a.open(a.cfg.LastROM)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", ln.Addr().(*net.TCPAddr).Port)
	if editor {
		url += "?editor" // the builder opens on its Editoren tab (Silver Dawn's launcher)
	}
	go func() {
		time.Sleep(15 * time.Second)
		for {
			time.Sleep(5 * time.Second)
			a.mu.Lock()
			idle := time.Since(a.lastPing)
			a.mu.Unlock()
			if idle > 150*time.Second {
				os.Exit(0)
			}
		}
	}()
	openWindow(url)
	fmt.Println("Silver Dusk running at", url)
	http.Serve(ln, a.lockGate(a.routes()))
}
