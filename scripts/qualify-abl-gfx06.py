#!/usr/bin/env python3
"""Exact-source GFX-06 candidate audit; no runtime approval or artwork mutation."""
import hashlib, json, pathlib, subprocess, collections
from PIL import Image, ImageDraw
ROOT=pathlib.Path("bong-goggles/web/assets/games/a-buds-life")
REG=pathlib.Path("docs/games/a-buds-life/supporting-character-registry.json")
OUT=pathlib.Path("gfx06-qualification")
OUT.mkdir(exist_ok=True)
r=json.loads(REG.read_text())
items=r["assets"]
expected={"established":68,"occupational":56,"children":48,"spouses":24,"elders":12,"pets":12}
assert collections.Counter(a["group"] for a in items)==expected
assert len({a["assetId"] for a in items})==len({a["path"] for a in items})==220
actual={str(p) for d in ["supporting-characters","family-characters"] for p in (ROOT/d).glob("*.png")}
assert actual=={a["path"] for a in items}, "missing or unexpected PNGs"
for d in ["supporting-characters","family-characters"]:
    assert not any(p.is_dir() for p in (ROOT/d).iterdir()), "non-flat directory"
errors=[]; records=[]; groups=collections.defaultdict(list)
for a in items:
    p=pathlib.Path(a["path"]); b=p.read_bytes()
    blob=hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
    if blob!=a["gitBlob"] or len(b)!=a["byteLength"]: errors.append(str(p)+": source identity mismatch")
    try:
        with Image.open(p) as im: im.verify()
        with Image.open(p) as im:
            im.load()
            if im.format!="PNG" or im.mode!="RGBA" or getattr(im,"is_animated",False): errors.append(str(p)+": unexpected format")
            alpha=im.getchannel("A"); hist=alpha.histogram(); bounds=alpha.getbbox()
            if not bounds or not hist[0] or max(i for i,v in enumerate(hist) if v)<254: errors.append(str(p)+": alpha failure")
            dims=list(im.size); allowed=[1254,1254] if a["group"]=="occupational" and a.get("batch")==1 else [512,512]
            if dims!=allowed: errors.append(str(p)+": unexpected native dimensions "+str(dims))
            if not hist[255] and a["assetId"] not in {"sparky-watts","moss-mcroot"}: errors.append(str(p)+": no opaque pixel")
            margin=min(bounds[0],bounds[1],im.width-bounds[2],im.height-bounds[3])
            rec={**a,"width":im.width,"height":im.height,"format":"PNG","colourSpace":"sRGB chunk" if "srgb" in im.info else "ICC profile present; unverified" if "icc_profile" in im.info else "untagged","sha256":hashlib.sha256(b).hexdigest(),"visibleBounds":list(bounds),"alphaRequirement":"transparent","zeroAlpha":hist[0],"opaqueAlpha":hist[255],"maxAlpha":alpha.getextrema()[1],"minimumMargin":margin,"anchorType":"ground-proxy","anchorUnits":"normalized","anchorCoordinates":[(bounds[0]+bounds[2])/(2*im.width),bounds[3]/im.height],"scaleReference":"native static artwork; scene calibration downstream"}
            records.append(rec); thumb=im.copy(); thumb.thumbnail((156,166)); groups[a["group"]].append((a["assetId"],thumb))
    except Exception as e: errors.append(str(p)+": "+str(e))
for group, entries in groups.items():
    for dark in (False,True):
        bg=(53,57,64) if dark else (235,232,224); fg="white" if dark else "black"
        sheet=Image.new("RGB",(8*180,((len(entries)+7)//8)*195),bg); draw=ImageDraw.Draw(sheet)
        for i,(name,im) in enumerate(entries):
            x=i%8*180; y=i//8*195; sheet.paste(im,(x+(180-im.width)//2,y+170-im.height),im)
            draw.text((x+3,y+173),name[:27],fill=fg); draw.text((x+3,y+184),name[27:],fill=fg)
        sheet.save(OUT/(group+("-dark" if dark else "-light")+".jpg"),quality=92)
head=subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
report={"head":head,"status":"pass-native-technical-candidate-check" if not errors else "fail","qualificationLimits":"No visual approval, native exception approval, runtime integration or formal closure asserted by automation.","errors":errors,"counts":expected,"assets":records}
(OUT/"native-qualification.json").write_text(json.dumps(report,indent=2)+"\n")
(OUT/"SHA256SUMS.txt").write_text("".join(x["sha256"]+"  "+x["path"]+"\n" for x in records))
print(json.dumps({"head":head,"count":len(records),"errors":errors},indent=2))
if errors: raise SystemExit(1)
