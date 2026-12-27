#!/bin/sh
# Builds the test programs for melonDS and NooDS (docs/EMULATOREN.md).
#   MELONDS=<melonDS source> NOODS=<NooDS source> ./build.sh
# Sources: git clone https://github.com/melonDS-emu/melonDS and
# https://github.com/Hydr8gon/NooDS, each in a directory of its own.
set -e
cd "$(dirname "$0")"
: "${MELONDS:?set MELONDS to the melonDS source}" "${NOODS:?set NOODS to the NooDS source}"
OUT=${OUT:-build}
mkdir -p "$OUT/nobj"
# melonDS: its core only (no Qt frontend), JIT on, software renderer
cmake -S "$MELONDS" -B "$OUT/melon" -G Ninja -DCMAKE_BUILD_TYPE=Release -DBUILD_QT_SDL=OFF \
  -DENABLE_OGLRENDERER=OFF -DENABLE_GDBSTUB=OFF -DENABLE_LTO_RELEASE=OFF
ninja -C "$OUT/melon" -j2 core
g++ -O2 -std=gnu++17 -DARCHITECTURE_x86_64=1 -DJIT_ENABLED -I"$OUT/melon/src" -I"$MELONDS/src" \
  -I"$MELONDS/src/teakra/include" melon_run.cpp melon_platform.cpp "$OUT/melon/src/libcore.a" \
  "$OUT/melon/src/teakra/src/libteakra.a" -lpthread -lrt -o "$OUT/melon_run"
# NooDS: its core only (no wxWidgets frontend), HLE BIOS, direct boot
S="$NOODS/src/core"; objs=""
for f in $(find "$S" -name '*.cpp'); do
  o="$OUT/nobj/$(echo "$f" | sed "s|$S/||; s|/|_|g; s|.cpp$|.o|")"
  [ -f "$o" ] || g++ -O2 -std=c++17 -DLOG_LEVEL=0 -c "$f" -o "$o"
  objs="$objs $o"
done
g++ -O2 -std=c++17 -I"$S" noods_run.cpp $objs -o "$OUT/noods_run" -lpthread
echo "built $OUT/melon_run $OUT/noods_run"
