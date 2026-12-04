import sys, glob
from PIL import Image
d=sys.argv[1]; fs=sorted(glob.glob(d+'/0*.png')); ims=[Image.open(f) for f in fs]
w,h=ims[0].size; cols=min(6,len(ims)); rows=(len(ims)+cols-1)//cols
o=Image.new('RGB',(w*cols,h*rows))
for i,im in enumerate(ims): o.paste(im,((i%cols)*w,(i//cols)*h))
o=o.resize((o.width//2,o.height//2)); o.save(d+'/sheet.png')
