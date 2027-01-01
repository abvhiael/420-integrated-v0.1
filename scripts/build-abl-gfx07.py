import pathlib as P, json, hashlib, collections
from PIL import Image, ImageOps, ImageDraw, ImageFilter
D=P.Path("docs/games/a-buds-life"); R=D/"vehicle-registry.json"
reg=json.loads(R.read_text()); root=P.Path(reg["assetRoot"])
ev=P.Path("qualification/abl-gfx07"); ev.mkdir(parents=True,exist_ok=True)
def blob(b): return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def write(p,obj): p.write_text(json.dumps(obj,indent=2)+"\n")
def bounds(im): return im.getchannel("A").point(lambda a:255 if a>8 else 0).getbbox()
def normalize(im,center=False):
    im=im.copy(); im.putalpha(im.getchannel("A").point(lambda a:0 if a<=4 else min(255,round(a*255/254))))
    im=im.crop(bounds(im)); im.thumbnail((928,928),Image.Resampling.LANCZOS)
    out=Image.new("RGBA",(1024,1024)); out.paste(im,((1024-im.width)//2,(1024-im.height)//2 if center else 960-im.height))
    return out
rows=[]; details=[]; reviews=[]
for s in reg["sources"]:
    p=P.Path(s["path"]); source=p.read_bytes()
    assert blob(source)==s["sourceBlob"] and len(source)==s["sourceBytes"],str(p)
    with Image.open(p) as im: im.verify()
    with Image.open(p) as im:
        im.load(); assert im.mode=="RGBA" and im.format=="PNG"; native=im.copy()
    right=native if native.size==(1024,1024) else normalize(native)
    left=ImageOps.mirror(right); selection=normalize(left if s["originalDirection"]=="left" else right,True)
    b=bounds(right); half=int((b[2]-b[0])*.40)
    alpha=Image.new("L",(1024,1024)); ImageDraw.Draw(alpha).ellipse((512-half,895,512+half,979),fill=94)
    shadow=Image.new("RGBA",(1024,1024),(30,22,20,0)); shadow.putalpha(alpha.filter(ImageFilter.GaussianBlur(16)))
    stem="abl-vehicle-"+s["id"]
    paths={"right":p,"left":root/(stem+"-front-three-quarter-left.png"),"selection":root/(stem+"-selection.png"),"shadow":root/("abl-shadow-vehicle-"+s["id"]+".png")}
    images={"right":right,"left":left,"selection":selection,"shadow":shadow}
    for role,im in images.items():
        target=paths[role]
        if role!="right" or native.size!=(1024,1024): im.save(target,compress_level=7)
        bts=target.read_bytes()
        with Image.open(target) as check: check.verify()
        with Image.open(target) as check:
            check.load(); assert check.format=="PNG" and check.mode=="RGBA" and check.size==(1024,1024)
            alpha=check.getchannel("A"); hist=alpha.histogram(); ab=alpha.getbbox(); maximum=alpha.getextrema()[1]
            assert hist[0]>0 and ab and maximum>0
            if role!="shadow": assert maximum>=250
        rows.append(dict(assetId=target.stem,category="cast-shadow" if role=="shadow" else "vehicle-sprite",path=str(target),milestone="GFX-07",vehicleId=s["id"],role=role,view="front-three-quarter-"+role if role in ("left","right") else role,variant="base",revision=1,classification="runtime-candidate",approvalState="review",runtimeEligibility=False,width=1024,height=1024,format="PNG",colourSpace="original encoding",alphaRequirement="transparent",byteLength=len(bts),sha256=hashlib.sha256(bts).hexdigest(),gitBlob=blob(bts),alphaBounds=list(ab),transparentPixels=hist[0],opaquePixels=hist[255],maxAlpha=maximum,anchorType="center" if role=="selection" else "ground-proxy",anchorUnits="normalized",anchorCoordinates=[.5,.5 if role=="selection" else 960/1024],scaleReference="static normalized art; actual board fit downstream",provenance={"sourceCommit":reg["sourceCommit"],"sourceBlob":s["sourceBlob"],"sourcePath":s["path"]},technicalQualification={"status":"pass-static-candidate","fullPixelDecode":True,"reportRef":str(ev/"technical-qualification.json"),"runtimeApproval":False}))
    details.append(dict(id=s["id"],nativeDimensions=list(native.size),nativeAlpha=native.getchannel("A").getextrema(),sourceSha256=hashlib.sha256(source).hexdigest(),sourceBlob=s["sourceBlob"],files={k:str(v) for k,v in paths.items()}))
    reviews.append((s["id"],images))
assert len(rows)==88 and set(x["path"] for x in rows)==set(str(p) for p in root.glob("*.png"))
for dark in (False,True):
    for page in range(3):
        part=reviews[page*8:page*8+8]; sheet=Image.new("RGB",(960,len(part)*176),(48,50,55) if dark else (235,232,222)); draw=ImageDraw.Draw(sheet)
        for i,(id,images) in enumerate(part):
            for j,(role,im) in enumerate(images.items()):
                thumb=im.copy();thumb.thumbnail((220,150));x=j*240+(240-thumb.width)//2;y=i*176
                sheet.paste(thumb,(x,y),thumb);draw.text((j*240+5,y+150),id+" / "+role,fill="white" if dark else "black")
        sheet.save(ev/f"review-{page+1}-{'dark' if dark else 'light'}.jpg",quality=90)
report=dict(sourceCommit=reg["sourceCommit"],status="pass-static-technical-candidates",counts=dict(collections.Counter(x["role"] for x in rows)),assets=rows,sources=details,limitations=reg["limitations"],visualAcceptance="pending",runtimeQualification=False)
write(ev/"technical-qualification.json",report)
(ev/"SHA256SUMS.txt").write_text("".join(x["sha256"]+"  "+x["path"]+"\n" for x in rows))
reg.update(status="technical-candidates-produced-visual-disposition-pending",assets=rows,qualificationRef=str(ev/"technical-qualification.json"));write(R,reg)
ip=D/"artwork-inventory.json";inv=json.loads(ip.read_text())
assert not any(x.get("milestone")=="GFX-07" for x in inv["assets"])
inv["assets"].extend(rows);inv["assets"].sort(key=lambda x:x["path"])
for c in inv["categoryCoverage"]:
    if c["category"] in ("vehicle-sprite","cast-shadow"):
        added=sum(x["category"]==c["category"] for x in rows);c["registeredAssetCount"]+=added;c["technicallyQualifiedCount"]+=added;c["status"]="technical-candidates-registered"
for plan in inv["plannedProduction"]["plans"]:
    if plan["planId"]=="vehicle-identities": plan.update(target=22,status="technical-candidates-registered",registeredPhysicalAssets=66,notes="22 left, 22 right, 22 selection; 22 separate shadows. Visual disposition pending.")
inv["summary"]["physicalAssets"]+=88;inv["summary"]["technicallyQualified"]+=88;inv["summary"]["totalArtworkBytes"]+=sum(x["byteLength"] for x in rows);inv["summary"]["gfx07TechnicalCandidates"]=88
inv["publication"]["runtimeCandidateAssets"]+=88
inv["vehicleRegistry"]={"path":str(R),"sourceCommit":reg["sourceCommit"],"technicalCandidates":88,"runtimeApproved":0};write(ip,inv)
ap=D/"graphics-acceptance-register.json";ac=json.loads(ap.read_text());g=ac["milestones"][6]
g["status"]="in-progress-visual-disposition-pending";g["deliverableRefs"]=[str(R),str(ip),str(ev/"technical-qualification.json")]
g["gateResults"][1].update(status="pass-static-candidate-production",evidenceRefs=[str(R)],notes="88 physical candidates generated and registered.")
g["gateResults"][2].update(status="partial-technical-pass-visual-pending",evidenceRefs=[str(ev/"technical-qualification.json")],notes="88 PNGs decoded and checksummed; visual/asymmetric markings pending.")
write(ap,ac);print(json.dumps({"counts":report["counts"],"status":report["status"]}))
