#!/bin/sh
# Builds Silver Dusk: the builder engine (WebAssembly), the builder pages and
# the app for Linux (plus AppImage when appimagetool is there) and Windows.
set -e
cd "$(dirname "$0")"
mkdir -p build
# the app embeds the builder page, which builder/build.py writes later
[ -f src/web/baukasten.html ] || : > src/web/baukasten.html
[ -f src/applock.json ] || echo '{}' > src/applock.json
(cd src && GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o ../build/sd.wasm .)
gzip -9 -n -c build/sd.wasm > build/sd.wasm.gz
python3 builder/build.py
(cd src && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../build/silverdusk .)
(cd src && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../build/SilverDusk.exe .)
# Silver Dawn Story Patch: the same program under its own name (storypatch.go)
SP="-s -w -X main.appVariant=storypatch"
(cd src && CGO_ENABLED=0 go build -trimpath -ldflags="$SP" -o ../build/silverdawn-storypatch .)
# its own icon (tools/icon/storypatch_icon.py), linked only into this exe
cp src/winres/storypatch.syso src/zz_storypatch_windows_amd64.syso
trap 'rm -f src/zz_storypatch_windows_amd64.syso' EXIT
(cd src && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$SP" -o ../build/SilverDawnStoryPatch.exe .)
rm -f src/zz_storypatch_windows_amd64.syso
if command -v appimagetool >/dev/null; then
  mkdir -p AppDir/usr/bin
  cp build/silverdusk AppDir/usr/bin/silverdusk
  appimagetool AppDir build/SilverDusk-x86_64.AppImage
fi
