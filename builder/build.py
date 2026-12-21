#!/usr/bin/env python3
# Builds the Silver Dusk builder pages from template.html, i18n_bk.js, namen.js, story.js, teilen.js, wirbel.js, bosse.js and the
# engine (build/sd.wasm.gz, made by build.sh). Nothing from the game goes into
# them; the parts are read from the player's ROM when the page starts.
#   src/web/baukasten.html                 page served by the app (not in git)
#   build/SilverDusk_Baukasten.html    single file with the engine inside
#   build/SilverDawnStoryPatch.html        the same as Silver Dawn Story Patch
#   build/SilverDusk_Baukasten_Test.html   engine locked by access codes
#   src/applock.json                       hashes of the codes for the app (not in git)
#   docs/baukasten/index.html          the open page, for GitHub
#   (with SD_LOCK=1 and builder/zugang.json: the app and the page locked
#    by access codes instead)
import json, base64, os, shutil, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(HERE)
OUT = os.path.join(REPO, 'build')
SRC = os.path.join(REPO, 'src')  # the Go program (embeds web/ and applock.json)
os.makedirs(OUT, exist_ok=True)
wasm_gz = os.path.join(OUT, 'sd.wasm.gz')
goroot = subprocess.check_output(['go', 'env', 'GOROOT'], text=True).strip()
wasm_exec = next(p for p in (os.path.join(goroot, 'lib', 'wasm', 'wasm_exec.js'),
                             os.path.join(goroot, 'misc', 'wasm', 'wasm_exec.js')) if os.path.exists(p))

t = open(os.path.join(HERE, 'template.html')).read()
plan = json.load(open(os.path.join(HERE, 'kalay_vorlage.json')))['staedte'][0]
for m in plan['marken']:
    m.pop('ziel', None); m.pop('schiff', None)
t = (t.replace('/*I18N*/', open(os.path.join(HERE, 'i18n_sp.js')).read() + open(os.path.join(HERE, 'i18n_bk.js')).read())
      .replace('/*NAMEN*/', open(os.path.join(HERE, 'namen.js')).read())
      .replace('/*STORY*/', open(os.path.join(HERE, 'story.js')).read())
      .replace('/*TEILEN*/', open(os.path.join(HERE, 'teilen.js')).read() + '\n' + open(os.path.join(HERE, 'uebersetzen.js')).read())
      .replace('/*STORYPATCH*/', open(os.path.join(HERE, 'storypatch.js')).read())
      .replace('/*WIRBEL*/', open(os.path.join(HERE, 'wirbel.js')).read())
      .replace('/*BOSSE*/', open(os.path.join(HERE, 'bosse.js')).read())
      .replace('/*WASMEXEC*/', open(wasm_exec).read())
      .replace('/*PLAN*/null', json.dumps(plan, separators=(',', ':'))))
assert '/*KATALOG*/' not in t and '/*BG*/' not in t

page = t.replace('"/*WASM*/"', '""')
open(os.path.join(SRC, 'web', 'baukasten.html'), 'w').write(page)
old = os.path.join(REPO, 'docs', 'baukasten', 'sd.wasm.gz')  # the open engine is not published
if os.path.exists(old):
    os.remove(old)
engine = open(wasm_gz, 'rb').read()
single = t.replace('/*WASM*/', base64.b64encode(engine).decode())
open(os.path.join(OUT, 'SilverDusk_Baukasten.html'), 'w').write(single)
# Silver Dawn Story Patch for the browser: the same page under its own name
open(os.path.join(OUT, 'SilverDawnStoryPatch.html'), 'w').write(
    single.replace('<head>', '<head><script>window.SD_VARIANT="storypatch"</script>', 1))
print('pages', len(page), len(single))

# Test version: the engine encrypted (AES-GCM); every access code in
# zugang.json unlocks its key (PBKDF2-SHA256). The codes are not in the page.
# Silver Dusk is open for everyone (beta): the app and the page on GitHub
# need no code. The locked test version is only built with SD_LOCK=1.
Z = os.path.join(HERE, 'zugang.json')
LOCKED = os.environ.get('SD_LOCK') == '1' and os.path.exists(Z)
os.makedirs(os.path.join(REPO, 'docs', 'baukasten'), exist_ok=True)
if not LOCKED:
    open(os.path.join(SRC, 'applock.json'), 'w').write('{}')  # open app
    open(os.path.join(REPO, 'docs', 'baukasten', 'index.html'), 'w').write(single)
    print('open version for GitHub', len(single))
if LOCKED:
    import hashlib
    from cryptography.hazmat.primitives.ciphers.aead import AESGCM
    codes = [c['code'].strip().upper() for c in json.load(open(Z))['codes']]
    key = os.urandom(32); iv = os.urandom(12)
    ct = AESGCM(key).encrypt(iv, engine, None)
    it = 150000; wraps = []
    for c in codes:
        salt = os.urandom(16); kek = hashlib.pbkdf2_hmac('sha256', c.encode(), salt, it, 32); wiv = os.urandom(12)
        wraps.append({'s': base64.b64encode(salt).decode(), 'i': base64.b64encode(wiv).decode(),
                      'c': base64.b64encode(AESGCM(kek).encrypt(wiv, key, None)).decode()})
    lock = {'iter': it, 'iv': base64.b64encode(iv).decode(), 'wraps': wraps}
    locked = t.replace('/*WASM*/', base64.b64encode(ct).decode()).replace('/*LOCK*/null', json.dumps(lock, separators=(',', ':')))
    open(os.path.join(OUT, 'SilverDusk_Baukasten_Test.html'), 'w').write(locked)
    # the app gets salted hashes of the codes (applock.go), not the codes
    hs = []
    for c in codes:
        salt = os.urandom(16)
        hs.append({'s': base64.b64encode(salt).decode(), 'h': base64.b64encode(hashlib.pbkdf2_hmac('sha256', c.encode(), salt, it, 32)).decode()})
    open(os.path.join(SRC, 'applock.json'), 'w').write(json.dumps({'iter': it, 'hashes': hs}))
    print('app lock', len(hs), 'codes')
    os.makedirs(os.path.join(REPO, 'docs', 'baukasten'), exist_ok=True)
    open(os.path.join(REPO, 'docs', 'baukasten', 'index.html'), 'w').write(locked)
    print('test version', len(locked), len(codes), 'codes')
