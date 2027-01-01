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
            dims=list(im.size); allowed=a["nativeDimensions"]
            if dims!=allowed: errors.append(str(p)+": unexpected native dimensions "+str(dims))
            if alpha.getextrema()[1] != (254 if a.get("nativeAlphaException") else 255): errors.append(str(p)+": alpha maximum mismatch")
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

# Produce canonical physical records using measurements from the exact checkout.
inv_path=REG.parent/"artwork-inventory.json"
inv=json.loads(inv_path.read_text())
prior=[x for x in inv["assets"] if x["category"]!="supporting-character"]
final=[]
for x in records:
    rec={**x,"milestone":"GFX-06","approvalState":"approved","approvalScope":"Native static-art source; exact hash and visual/scale proxy acceptance only; no runtime publication.",
         "provenance":{"origin":"Owner uploaded canonical native PNG","sourceCommit":r["sourceCommit"],"sourceBlob":x["gitBlob"],"originalPath":x["path"]},
         "encoding":{"bitDepth":8,"colourType":6,"channels":"RGBA","animated":False,"alphaChannel":True},
         "alpha":{"zeroAlpha":x["zeroAlpha"],"opaqueAlpha":x["opaqueAlpha"],"maxAlpha":x["maxAlpha"],"alphaBounds":x["visibleBounds"]},
         "view":"native illustrated view","variant":x.get("poseId",x.get("ageVariant","base")),
         "technicalQualification":{"status":"native-source-pass","fullPixelDecode":True,"reportSourceHead":head,"reportPath":"native-qualification.json","runtimeApproval":False},
         "nativeException":{"dimensions":x["nativeDimensions"],"baseline":[1536,2048],"colourSpace":x["colourSpace"],"minimumMargin":x["minimumMargin"],"alphaMaximum":x["maxAlpha"],"disposition":"Retain native source framing; no resampling or colour conversion."}}
    final.append(rec)
assert len(final)==220 and len({x["sha256"] for x in final})==220
assert len(prior)==800
inv["assets"]=sorted(prior+final,key=lambda x:x["assetId"])
assert len({x["assetId"] for x in inv["assets"]})==1020
assert len({x["path"] for x in inv["assets"]})==1020
existing={x["path"] for x in inv["excludedNonArtwork"]}
inv["excludedNonArtwork"] += [{**x,"type":"non-artwork"} for x in r["excludedNonArtwork"] if x["path"] not in existing]
cover=next(x for x in inv["categoryCoverage"] if x["category"]=="supporting-character")
cover.update(registeredAssetCount=220,technicallyQualifiedCount=220,runtimeApprovedCount=0,status="native-static-art-qualified")
plan=next(x for x in inv["plannedProduction"]["plans"] if x["planId"]=="supporting-character-assets")
plan.update(registeredPhysicalAssets=220,status="qualified-native-artwork-candidates",notes="220 native source artworks registered and hash-verified; no runtime allowlist.")
inv["publication"]["runtimeCandidateAssets"]=sum(x["classification"]=="runtime-candidate" for x in inv["assets"])
inv["summary"].update(physicalAssets=len(inv["assets"]),technicallyQualified=1020,totalArtworkBytes=sum(x["byteLength"] for x in inv["assets"]),excludedNonArtwork=len(inv["excludedNonArtwork"]),gfx06NativeCandidates=220,gfx06FullyDecoded=220,gfx06RuntimeApproved=0)
inv["supportingCharacterRegistry"].update(status="native-static-art-qualified",qualifiedSourceHead=head,registeredPhysicalAssets=220)
r["assets"]=final
r["status"]="native-static-art-qualified-pending-formal-integration"
r["qualifiedSourceHead"]=head
(OUT/"registered-artwork-inventory.json").write_text(json.dumps(inv,indent=2,ensure_ascii=False)+"\n")
(OUT/"registered-supporting-character-registry.json").write_text(json.dumps(r,indent=2,ensure_ascii=False)+"\n")
print("Registered 220 native source records; 1020 total physical inventory entries.")
