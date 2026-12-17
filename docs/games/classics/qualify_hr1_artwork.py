#!/usr/bin/env python3
"""Validate the pinned existing Hearts source inventory; report missing roles separately."""
import hashlib
import io
import json
import struct
import zlib
from pathlib import Path
from PIL import Image, ImageDraw

repo = Path(__file__).resolve().parents[3]
manifest = json.loads((repo / "docs/games/classics/HR-1-ARTWORK-INVENTORY.json").read_text())
root = repo / manifest["root"]
out = repo / "qualification/hr1"
out.mkdir(parents=True, exist_ok=True)

def require(ok, message):
    if not ok:
        raise ValueError(message)

entries = manifest["assets"]
names = {e["path"] for e in entries}
actual = {p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file()}
require(actual == names | set(manifest["placeholders"]), "source inventory changed")
require(len(names) == len(entries), "duplicate path")
cards = {f"card-{s}-{r}.png" for s in ("clubs","diamonds","hearts","spades") for r in ("a",*map(str,range(2,11)),"j","q","k")}
require(cards == {n for n in names if n.startswith("card-")}, "card mapping mismatch")
report = []
thumbs = []
alpha_defects = []
for e in entries:
    name = e["path"]
    data = (root / name).read_bytes()
    blob = hashlib.sha1(b"blob "+str(len(data)).encode()+b"\0"+data).hexdigest()
    require(len(data)==e["bytes"] and blob==e["gitBlob"], name+": pinned binary mismatch")
    require(data[:8]==bytes.fromhex("89504e470d0a1a0a"), name+": signature")
    pos = 8
    chunks = []
    while pos < len(data):
        require(pos+12 <= len(data), name+": truncated chunk")
        size, kind = struct.unpack_from(">I4s",data,pos)
        end = pos+12+size
        require(end <= len(data), name+": truncated payload")
        require(zlib.crc32(data[pos+4:end-4])==struct.unpack_from(">I",data,end-4)[0], name+": CRC")
        chunks.append(kind)
        pos=end
        if kind==b"IEND":
            require(size==0 and pos==len(data), name+": IEND")
            break
    require(chunks and chunks[0]==b"IHDR" and chunks.count(b"IHDR")==1 and b"IDAT" in chunks and chunks[-1]==b"IEND",name+": chunks")
    with Image.open(io.BytesIO(data)) as im:
        im.verify()
    with Image.open(io.BytesIO(data)) as im:
        require(im.format=="PNG" and getattr(im,"n_frames",1)==1,name+": PNG format")
        im.load()
        mode=im.mode
        rgba=im.convert("RGBA")
    w,h=rgba.size
    hist=rgba.getchannel("A").histogram()
    require(w>0 and h>0 and max(w,h)<=4096,name+": dimensions")
    if hist[255]==0 and not (name in cards and manifest["cardFaceVisualApproval"]["status"]=="APPROVED"): alpha_defects.append(name+": no opaque pixels")
    require(hist[0]<w*h,name+": entirely invisible")
    if name=="hearts-wallpaper.png":
        if not (w>=1280 and h>=720 and w>h and hist[255]==w*h): alpha_defects.append(name+": wallpaper dimensions/opacity")
    else:
        if hist[0]==0: alpha_defects.append(name+": no transparent pixels")
    report.append(dict(path=name,bytes=len(data),gitBlob=blob,sha256=hashlib.sha256(data).hexdigest(),width=w,height=h,mode=mode,transparentPixels=hist[0],opaquePixels=hist[255],maxAlpha=max(i for i,v in enumerate(hist) if v),decodedRgbaBytes=w*h*4))
    rgba.thumbnail((140,125))
    thumbs.append((name,rgba))
require(len({e["sha256"] for e in report})==len(report),"duplicate binaries")
total=sum(e["bytes"] for e in report)
require(total==manifest["totalBytes"],"source byte total")
require(total<=manifest["budgets"]["archiveBytes"],"compressed budget")
require(sum(e["decodedRgbaBytes"] for e in report)<=manifest["budgets"]["decodedRgbaBytes"],"decoded budget")
result=dict(binaryStatus="PASS",alphaStatus="FAIL" if alpha_defects else "PASS",alphaDefects=alpha_defects,visualStatus="CARD_FACES_OWNER_APPROVED",closureStatus="BLOCKED_MISSING_ARTWORK",missingRoles=manifest["missingRoles"],count=len(report),totalBytes=total,decodedRgbaBytes=sum(e["decodedRgbaBytes"] for e in report),assets=report)
(out/"manifest.json").write_text(json.dumps(result,indent=2)+"\n")
(out/"SHA256SUMS").write_text("".join(e["sha256"]+"  "+manifest["root"]+"/"+e["path"]+"\n" for e in report))
for label,color in [("light",(235,235,235)),("dark",(24,45,30))]:
    sheet=Image.new("RGB",(8*190,((len(thumbs)+7)//8)*155),color)
    draw=ImageDraw.Draw(sheet)
    for i,(name,im) in enumerate(thumbs):
        x,y=(i%8)*190,(i//8)*155
        sheet.paste(im,(x+(190-im.width)//2,y+2),im)
        draw.text((x+2,y+130),name,fill="black" if label=="light" else "white")
    sheet.save(out/f"contact-sheet-{label}.png")
print(json.dumps({k:v for k,v in result.items() if k!="assets"},indent=2))

require(not alpha_defects, "Opacity defects: "+ "; ".join(alpha_defects))
