#!/usr/bin/env python3
"""Qualify Go Fish source artwork; fail closed on inventory or binary defects."""
import hashlib
import io
import json
import struct
import zlib
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

repo = Path(__file__).resolve().parents[3]
manifest = json.loads((repo / "docs/games/classics/GF-1-ARTWORK-INVENTORY.json").read_text())
root = repo / manifest["root"]
output = repo / "qualification" / "gf1"
output.mkdir(parents=True, exist_ok=True)

def require(condition, message):
    if not condition:
        raise ValueError(message)

entries = manifest["assets"]
names = [e["path"] for e in entries]
ranks = ["ace", *map(str, range(2, 11)), "jack", "queen", "king"]
suits = ["clubs", "diamonds", "hearts", "spades"]
cards = {f"card-{s}-{r}.png" for s in suits for r in ranks}
require(len(names) == len(set(names)) == 90, "expected 90 distinct assets")
require(set(names) == {p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file()}, "inventory mismatch")
require(cards == {n for n in names if any(n.startswith("card-"+s+"-") for s in suits)}, "52-card mapping mismatch")
require(len({e["gitBlob"] for e in entries}) == 90, "duplicate blobs")
report = []
thumbs = []
for e in entries:
    name = e["path"]
    data = (root / name).read_bytes()
    gitblob = hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()
    require(len(data) == e["bytes"] and gitblob == e["gitBlob"], name + ": pinned content mismatch")
    require(data.startswith(bytes.fromhex("89504e470d0a1a0a")), name + ": PNG signature")
    offset = 8
    chunks = []
    while offset < len(data):
        require(offset + 12 <= len(data), name + ": truncated chunk")
        size, kind = struct.unpack_from(">I4s", data, offset)
        end = offset + 12 + size
        require(end <= len(data), name + ": truncated payload")
        require(zlib.crc32(data[offset+4:end-4]) == struct.unpack_from(">I", data, end-4)[0], name + ": CRC")
        chunks.append(kind)
        offset = end
        if kind == b"IEND":
            require(size == 0 and offset == len(data), name + ": IEND")
            break
    require(chunks[0] == b"IHDR" and chunks.count(b"IHDR") == 1 and b"IDAT" in chunks and chunks[-1] == b"IEND", name + ": required chunks")
    with Image.open(io.BytesIO(data)) as im:
        im.verify()
    with Image.open(io.BytesIO(data)) as im:
        im.load()
        require(im.format == "PNG", name + ": format")
        require(getattr(im, "n_frames", 1) == 1, name + ": animated asset")
        mode = im.mode
        rgba = im.convert("RGBA")
    w, h = rgba.size
    alpha = rgba.getchannel("A")
    bounds = alpha.getbbox()
    require(bounds is not None, name + ": invisible asset")
    hist = alpha.histogram()
    wallpaper = name == "go-fish-wallpaper.png"
    if wallpaper:
        require(w >= 1280 and h >= 720 and w > h, name + ": wallpaper dimensions")
        require(hist[255] == w*h, name + ": wallpaper must be opaque")
    else:
        require("A" in mode or hist[0] > 0, name + ": missing alpha")
        require(hist[0] > 0 and hist[255] > 0, name + ": missing transparent or opaque pixels")
    edge = sum(alpha.crop(box).histogram()[0] for box in [(0,0,w,1),(0,h-1,w,h),(0,0,1,h),(w-1,0,w,h)])
    report.append(dict(path=name, bytes=len(data), gitBlob=gitblob, sha256=hashlib.sha256(data).hexdigest(), width=w,height=h,mode=mode,transparentPixels=hist[0],opaquePixels=hist[255],alphaBounds=bounds,transparentEdgeSamples=edge,edgeSamples=2*(w+h),decodedRgbaBytes=w*h*4,role="wallpaper" if wallpaper else "decorative-only" if name.startswith(("chip-","leaf-token-")) else "artwork"))
    rgba.thumbnail((144,126))
    thumbs.append((name,rgba))
total=sum(e["bytes"] for e in report)
decoded=sum(e["decodedRgbaBytes"] for e in report)
require(total == manifest["totalBytes"], "total bytes mismatch")
require(total <= manifest["budgets"]["archiveBytes"], "source PNG budget exceeded")
require(decoded <= manifest["budgets"]["decodedRgbaBytes"], "decoded RGBA budget exceeded")
for background, color in [("dark",(24,45,30)),("light",(235,235,235))]:
    sheet=Image.new("RGB",(8*180,((len(thumbs)+7)//8)*154),color)
    draw=ImageDraw.Draw(sheet)
    font=ImageFont.load_default()
    for i,(name,im) in enumerate(thumbs):
        x,y=(i%8)*180,(i//8)*154
        sheet.paste(im,(x+(180-im.width)//2,y+2),im)
        draw.text((x+3,y+132),name,fill="white" if background=="dark" else "black",font=font)
    sheet.save(output / ("contact-sheet-"+background+".png"))
shared={}
for game in ("crazy-eights","euchre"):
    paths=list((root.parent/game).rglob("*.png"))
    hashes={hashlib.sha256(p.read_bytes()).hexdigest():p.relative_to(root.parent).as_posix() for p in paths}
    shared[game]={"pngCount":len(paths),"identicalAssets":{e["path"]:hashes[e["sha256"]] for e in report if e["sha256"] in hashes}}
result={"binaryStatus":"PASS","visualStatus":"REVIEW_REQUIRED","count":len(report),"totalBytes":total,"decodedRgbaBytes":decoded,"budgets":manifest["budgets"],"sharedComparison":shared,"missingStandaloneArtwork":["Go Fish logo","Go Fish announcement","book-completion announcement","victory announcement"],"assets":report}
(output/"manifest.json").write_text(json.dumps(result,indent=2)+"\n")
(output/"SHA256SUMS").write_text("".join(e["sha256"]+"  "+manifest["root"]+"/"+e["path"]+"\n" for e in report))
print(json.dumps({k:v for k,v in result.items() if k!="assets"},indent=2))
