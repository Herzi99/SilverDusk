import sys, glob, os
from PIL import Image
for d in sys.argv[1:]:
    for p in sorted(glob.glob(d + '/*.ppm')):
        Image.open(p).save(p[:-4] + '.png'); os.remove(p)
