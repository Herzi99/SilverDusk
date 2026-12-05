#!/usr/bin/env python3
"""Collision for the new bridge to Kalay on world tile wm03x_06z (DD EU).

World-map collision file (.col, inner file 0 of each tile narc):
  u32 n; n x 52-byte triangles (3 x fx32 vertex, fx32 normal, u16 type, u16 0);
  bbox (6 x fx32, tile-local); u32 ne; ne x 44-byte edges
  (u32 tri, u32 edge no., fx32 start[3], vec[3], normal[3] pointing to the walkable side);
  then a spatial index built from the ORIGINAL triangle footprints.
The game merges the edge list (must stay sorted by tri) with the triangles found
near the player, so a wall works only if its tri is a triangle near that spot.
New triangles cannot be added (not in the index): instead the river/cliff triangles
under the bridge are flattened onto the deck plane (type 8, like DD's own bridges),
and side walls are added keyed to those triangles.
usage: wm_bridge_kalay.py original.col out.col
"""
import struct, math, sys
src, dst = sys.argv[1], sys.argv[2]
d = bytearray(open(src, 'rb').read()); n = struct.unpack_from('<I', d, 0)[0]
X0, X1 = -197.3, -194.9          # deck width (bridge instance at x -196)
Z0, Z1 = 14.4, 19.8
def plane(z):                      # deck: y 6.5 at the cliff top, 4.2 on the sand
    z = min(max(z, 14.6), 19.6); return 6.5 - (z - 14.6) * (2.3 / 5.0)
for k in range(n):
    o = 4 + 52 * k
    v = list(struct.unpack_from('<9i3iHH', d, o))
    if v[12] not in (6, 15):       # only river and cliff
        continue
    P = [(v[i] / 4096, v[i + 1] / 4096, v[i + 2] / 4096) for i in (0, 3, 6)]
    xs = [p[0] for p in P]; zs = [p[2] for p in P]
    if max(xs) < X0 or min(xs) > X1 or max(zs) < Z0 or min(zs) > Z1:
        continue
    Q = [(min(max(p[0], X0), X1), 0, min(max(p[2], Z0), Z1)) for p in P]
    a, b, c = [(q[0], plane(q[2]), q[2]) for q in Q]
    u = [b[i] - a[i] for i in range(3)]; w = [c[i] - a[i] for i in range(3)]
    nx, ny, nz = u[1]*w[2]-u[2]*w[1], u[2]*w[0]-u[0]*w[2], u[0]*w[1]-u[1]*w[0]
    L = math.sqrt(nx*nx + ny*ny + nz*nz)
    if L < 1e-4:
        continue
    if ny < 0:
        b, c = c, b; nx, ny, nz = -nx, -ny, -nz
    vals = [*a, *b, *c, nx / L, ny / L, nz / L]
    struct.pack_into('<12iHH', d, o, *[int(round(x * 4096)) for x in vals], 8, 0)
e = 4 + 52 * n + 24; ne = struct.unpack_from('<I', d, e)[0]
rec = lambda k: e + 4 + 44 * k
# cliff-top edge east of the bridge ends at the deck; the two edges under the deck go
o = rec(28); vx, vy, vz = struct.unpack_from('<3i', d, o + 20); f = 2.8 / 3.6
struct.pack_into('<3i', d, o + 20, int(vx * f), int(vy * f), int(vz * f))
for k in (29, 41):
    struct.pack_into('<3i', d, rec(k) + 20, 0, 0, 0)
recs = [bytes(d[rec(k):rec(k) + 44]) for k in range(ne)]
edge = lambda t, s, v, m: struct.pack('<II9i', t, 0, *[int(round(x * 4096)) for x in (*s, *v, *m)])
W = lambda t: edge(t, (X0, 6.5, 14.3), (0, -2.4, 5.6), (1, 0, 0))
E = lambda t: edge(t, (X1, 6.5, 14.3), (0, -2.4, 5.6), (-1, 0, 0))
new = [E(224), E(325), E(414), E(331), W(226), W(227), W(328), W(334), W(365)]
allr = sorted(recs + new, key=lambda r: struct.unpack_from('<I', r)[0])
out = d[:e] + struct.pack('<I', len(allr)) + b''.join(allr) + d[rec(ne):]
open(dst, 'wb').write(out)
