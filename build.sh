#!/bin/sh
# Builds Silver Dusk: the builder engine (WebAssembly), the builder pages and
# the app for Linux (plus AppImage when appimagetool is there) and Windows.
set -e
cd "$(dirname "$0")"
mkdir -p build
# the app embeds the builder page, which builder/build.py writes later
[ -f src/web/baukasten.html ] || : > src/web/baukasten.html
[ -f src/applock.json ] || echo '{}' > src/applock.json
# the version file packages name (export.go): SD_VERSION, else the git tag
VER=${SD_VERSION:-$(git describe --tags --always 2>/dev/null || echo dev)}
LDF="-s -w -X main.silverDuskVersion=$VER"
(cd src && GOOS=js GOARCH=wasm go build -trimpath -ldflags="$LDF" -o ../build/sd.wasm .)
gzip -9 -n -c build/sd.wasm > build/sd.wasm.gz
python3 builder/build.py
(cd src && CGO_ENABLED=0 go build -trimpath -ldflags="$LDF" -o ../build/silverdusk .)
(cd src && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$LDF" -o ../build/SilverDusk.exe .)
if command -v appimagetool >/dev/null; then
  mkdir -p AppDir/usr/bin
  cp build/silverdusk AppDir/usr/bin/silverdusk
  appimagetool AppDir build/SilverDusk-x86_64.AppImage
fi
