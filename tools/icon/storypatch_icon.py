#!/usr/bin/env python3
# Draws the icon of Silver Dawn Story Patch (a gold four-pointed star on a dark
# round tile with a gold ring; nothing from the game) and writes
#   builder/storypatch.ico          the icon, 16–256 px
#   src/winres/storypatch.syso      Windows resource with the icon (needs llvm-windres)
# build.sh links the .syso only into SilverDawnStoryPatch.exe.
import math, os, subprocess, sys
from PIL import Image, ImageDraw

REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

def draw(n):
    s = n * 4
    im = Image.new('RGBA', (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.ellipse([s * .03, s * .03, s * .97, s * .97], fill=(43, 29, 18, 255))
    d.ellipse([s * .03, s * .03, s * .97, s * .97], outline=(214, 168, 72, 255), width=max(2, int(s * .05)))
    c, R, r = s / 2, s * .36, s * .09
    pts = []
    for k in range(8):
        a = math.pi / 4 * k - math.pi / 2
        rad = R if k % 2 == 0 else r
        pts.append((c + rad * math.cos(a), c + rad * math.sin(a)))
    d.polygon(pts, fill=(246, 206, 110, 255))
    d.ellipse([c - s * .05, c - s * .05, c + s * .05, c + s * .05], fill=(255, 240, 200, 255))
    return im.resize((n, n), Image.LANCZOS)

ico = os.path.join(REPO, 'builder', 'storypatch.ico')
big = draw(256)
big.save(ico, sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)])
os.makedirs(os.path.join(REPO, 'src', 'winres'), exist_ok=True)
rc = os.path.join(REPO, 'build', 'storypatch.rc')
os.makedirs(os.path.dirname(rc), exist_ok=True)
open(rc, 'w').write('1 ICON "%s"\n' % ico.replace('\\', '/'))
tool = next((t for t in ('llvm-windres', 'llvm-windres-18', 'x86_64-w64-mingw32-windres') if subprocess.call(['sh', '-c', 'command -v ' + t], stdout=subprocess.DEVNULL) == 0), None)
if not tool:
    sys.exit('no windres found: the .syso stays as it is')
out = os.path.join(REPO, 'src', 'winres', 'storypatch.syso')
subprocess.check_call([tool, '--target=pe-x86-64', '-O', 'coff', '-i', rc, '-o', out] if 'llvm' in tool else [tool, '-O', 'coff', '-i', rc, '-o', out])
print('icon', ico, out)
