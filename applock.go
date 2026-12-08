package main

// Access codes for the app. A build made with builder/zugang.json carries
// salted PBKDF2 hashes of the codes (applock.json, written by
// builder/build.py; the codes themselves are not in the program). Such an
// app answers every page and API call with the code page until a valid code
// is entered; the code is kept in the settings so the next start opens
// directly. Without codes (empty applock.json) the app is open.

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

//go:embed applock.json
var appLockRaw []byte

type appLockFile struct {
	Iter   int `json:"iter"`
	Hashes []struct {
		S string `json:"s"`
		H string `json:"h"`
	} `json:"hashes"`
}

var appLock = func() *appLockFile {
	var l appLockFile
	if json.Unmarshal(appLockRaw, &l) != nil || len(l.Hashes) == 0 || l.Iter <= 0 {
		return nil
	}
	return &l
}()

// appLocked: this build needs an access code.
func appLocked() bool { return appLock != nil }

// codeOK checks a code against the hashes of the build.
func codeOK(code string) bool {
	if appLock == nil {
		return true
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return false
	}
	ok := false
	for _, h := range appLock.Hashes {
		salt, err1 := base64.StdEncoding.DecodeString(h.S)
		want, err2 := base64.StdEncoding.DecodeString(h.H)
		if err1 != nil || err2 != nil {
			continue
		}
		got, err := pbkdf2.Key(sha256.New, code, salt, appLock.Iter, len(want))
		if err == nil && subtle.ConstantTimeCompare(got, want) == 1 {
			ok = true
		}
	}
	return ok
}

// lockGate wraps the app's routes: while locked only the code page, the
// unlock call and the keep-alive ping answer.
func (a *App) lockGate(next http.Handler) http.Handler {
	if !appLocked() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		open := a.unlocked
		a.mu.Unlock()
		if open {
			next.ServeHTTP(w, r)
			return
		}
		switch r.URL.Path {
		case "/api/ping":
			a.mu.Lock()
			a.lastPing = time.Now()
			a.mu.Unlock()
			w.Write([]byte("ok"))
			return
		case "/api/unlock":
			var q struct{ Code string }
			json.NewDecoder(r.Body).Decode(&q)
			if !codeOK(q.Code) {
				time.Sleep(time.Second)
				writeJSON(w, map[string]any{"ok": false})
				return
			}
			a.mu.Lock()
			a.unlocked = true
			a.cfg.AccessCode = strings.ToUpper(strings.TrimSpace(q.Code))
			a.saveConfig()
			a.mu.Unlock()
			writeJSON(w, map[string]any{"ok": true})
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.Error(w, "access code needed", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(lockPage))
	})
}

const lockPage = `<!DOCTYPE html><html lang="de"><head><meta charset="utf-8"><title>Silver Dusk</title>
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#141118;color:#e8e2ef;font:15px/1.5 system-ui,sans-serif}
.dlg{background:#211c28;border:1px solid #3a3346;border-radius:14px;padding:22px 26px;width:min(560px,92vw);box-shadow:0 20px 60px #0008}
h2{margin:0 0 6px;color:#e9b955;font:700 22px Georgia,serif}
.tag{display:inline-block;font:700 10.5px/1.5 system-ui;letter-spacing:.06em;text-transform:uppercase;padding:0 7px;border-radius:999px;background:#e9b95522;color:#ffe1a0;border:1px solid #e9b95590;vertical-align:middle;margin-left:8px}
.lang{display:flex;justify-content:flex-end;gap:6px}
button{background:#2b2534;color:#e8e2ef;border:1px solid #4a4256;border-radius:8px;padding:6px 14px;font:inherit;cursor:pointer}
button.on{border-color:#e9b955;color:#e9b955}
.row{display:flex;gap:8px;margin-top:14px}
input{flex:1;background:#17131c;color:#e8e2ef;border:1px solid #4a4256;border-radius:8px;padding:8px 10px;font:15px ui-monospace,monospace;letter-spacing:1px;text-transform:uppercase}
p{color:#b9b0c6;margin:8px 0}.err{color:#f08a5d;min-height:1.5em}
</style></head><body><div class="dlg">
<div class="lang"><button data-l="de">Deutsch</button><button data-l="en">English</button></div>
<h2>Silver Dusk <span class="tag" data-t="tag"></span></h2>
<p data-t="intro"></p>
<div class="row"><input id="code" placeholder="SD-XXXX-XXXX" autocomplete="off" spellcheck="false"><button id="go" class="on" data-t="go"></button></div>
<p class="err" id="err"></p></div>
<script>
const TX={de:{tag:'Vorschau',intro:'Diese Testfassung braucht einen persönlichen Zugangscode. Du musst ihn nur einmal eingeben.',go:'Freischalten',bad:'Dieser Code passt nicht.',wait:'Code wird geprüft …'},
en:{tag:'Preview',intro:'This test version needs a personal access code. You only need to enter it once.',go:'Unlock',bad:'This code does not fit.',wait:'Checking the code …'}};
let L=(()=>{try{const s=localStorage.getItem('sd_lang');if(s)return s;}catch(e){}return (navigator.language||'en').toLowerCase().startsWith('de')?'de':'en';})();
function setL(l){L=l;try{localStorage.setItem('sd_lang',l);}catch(e){}document.documentElement.lang=l;
 for(const e of document.querySelectorAll('[data-t]')) e.textContent=TX[l][e.dataset.t];
 for(const b of document.querySelectorAll('.lang button')) b.classList.toggle('on',b.dataset.l===l);
 fetch('/api/ping').catch(()=>{});}
for(const b of document.querySelectorAll('.lang button')) b.onclick=()=>setL(b.dataset.l);
setL(L);
async function go(){const err=document.getElementById('err');err.textContent=TX[L].wait;
 try{const r=await fetch('/api/unlock',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({code:document.getElementById('code').value})});
  const j=await r.json(); if(j.ok){ try{localStorage.setItem('sd_code',document.getElementById('code').value.trim().toUpperCase());}catch(e){} location.reload(); } else err.textContent=TX[L].bad;
 }catch(e){err.textContent=String(e);}}
document.getElementById('go').onclick=go;
document.getElementById('code').onkeydown=e=>{if(e.key==='Enter')go();};
setInterval(()=>fetch('/api/ping').catch(()=>{}),30000);
</script></body></html>`
