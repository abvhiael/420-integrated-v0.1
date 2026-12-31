#!/usr/bin/env python3
"""GFX-05.14 static artwork: verify reconciled uploads, retain six neutrals,
qualify native pixels and assemble exact masters. No runtime activation."""
from pathlib import Path
import json, hashlib, math, os
from PIL import Image, ImageDraw, ImageFont

ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/benny-beaver")
E=Path("qualification/abl-gfx05-14")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
EXPECTED={"abl-character-benny-beaver-flowering-affectionate.png":"56b05154220585411f3235eb471456d99b864c83","abl-character-benny-beaver-flowering-celebrating.png":"ee7f779d1a7ed64aa09f32f9155a2e0061715e4e","abl-character-benny-beaver-flowering-contemplating.png":"31f17b0557bb69de35dcb8f22d4ca903db53cc7b","abl-character-benny-beaver-flowering-disappointed.png":"0815a5d0878acf73478467f231f8c11004b8a04e","abl-character-benny-beaver-flowering-relaxing.png":"4a4d5534be5851f422135e2c01c789a879de2a49","abl-character-benny-beaver-flowering-surprised.png":"31f275ef2aac4880e414199d6cdd03ae55a167fb","abl-character-benny-beaver-flowering-working.png":"515ce5b0b5b3a978c03e502dfac8ffd319aeaa58","abl-character-benny-beaver-germination-affectionate.png":"993dc8cc008b9f4d921a5409d7d4cef81157b897","abl-character-benny-beaver-germination-celebrating.png":"1434f4420399b15edd2b7d16278bfe9098537c52","abl-character-benny-beaver-germination-contemplating.png":"55867081c492e780718a53a7de11ac5860f6afb5","abl-character-benny-beaver-germination-disappointed.png":"cc078865ae118bfbaf73e3672c0f44a93e7f934a","abl-character-benny-beaver-germination-relaxing.png":"7d40be17cfeb14a7e9e60585c33f2c6cb09faadb","abl-character-benny-beaver-germination-surprised.png":"5aabeb3d98a5e834aa92d1777cf1d3eead8cedd6","abl-character-benny-beaver-germination-working.png":"a0a987b3bb0222a51b0849ca3b122edd4de6f3f0","abl-character-benny-beaver-harvest-affectionate.png":"48a2c369b6ebe22ee060d2a9ad4af83747cdc267","abl-character-benny-beaver-harvest-celebrating.png":"e1d60a7efca4335ff734574ff7f3c94100744e20","abl-character-benny-beaver-harvest-contemplating.png":"680bf80e6d00107189bc5952b660a414cd0ac4e2","abl-character-benny-beaver-harvest-disappointed.png":"d0eb3df51b4026500ce2e6f896d3a371ae7b2a9d","abl-character-benny-beaver-harvest-relaxing.png":"0e861f4c102d957a0c7f79a5ce4ff60b0f6a5daf","abl-character-benny-beaver-harvest-surprised.png":"1a70139f0961efc57f02f48ece3e31a3449b308b","abl-character-benny-beaver-harvest-working.png":"287d723b672974113551b73c9bc5cef2399c2271","abl-character-benny-beaver-ripening-affectionate.png":"0bae077b746fb3c88d693f22d2ea6f1d7e906bae","abl-character-benny-beaver-ripening-celebrating.png":"80e8f08f6907db3ccc08b2913d467005e6079afa","abl-character-benny-beaver-ripening-contemplating.png":"60749d3eab0080f0e4500fc8b37c87e7b9754c2b","abl-character-benny-beaver-ripening-disappointed.png":"82a4d95c8bc7a09b701bfd77012c4cf00870f231","abl-character-benny-beaver-ripening-relaxing.png":"52a1deee17aafa3f7156526e3bea69a7e6ebf89b","abl-character-benny-beaver-ripening-surprised.png":"5139b7a857c70c8b16add7e9cd00bfd97ea8a8bf","abl-character-benny-beaver-ripening-working.png":"917bee3443a94950bba2831234096f32bda9925c","abl-character-benny-beaver-taking-root-affectionate.png":"c99509346de579b15c7d771f527b7f8f89445c90","abl-character-benny-beaver-taking-root-celebrating.png":"f1f3e7130a2e35090504fd185fd4c8c6825f16f1","abl-character-benny-beaver-taking-root-contemplating.png":"2cc264469b2903189fa498f652f43425d74d98b4","abl-character-benny-beaver-taking-root-disappointed.png":"270420a942f58c00d9f416c52352a5da6fb7f3fb","abl-character-benny-beaver-taking-root-relaxing.png":"cf99311e64c6d6fd32466f1b4dacfa49e21bc4bb","abl-character-benny-beaver-taking-root-surprised.png":"262e72f5901268c06d6daf069307197c24668d02","abl-character-benny-beaver-taking-root-working.png":"65a0e15616ed9cb76bd16f33286edcd69c4a5b2b","abl-character-benny-beaver-vegetative-growth-affectionate.png":"56c7bb06e35cb7b953617009b16c6a5a1d3dd937","abl-character-benny-beaver-vegetative-growth-celebrating.png":"0fe92e41c3f6a2063d25ce506cf2ae2414da7bdd","abl-character-benny-beaver-vegetative-growth-contemplating.png":"ed20e1ef204675f47d4c6c4491b4c3dc5e9dc0c2","abl-character-benny-beaver-vegetative-growth-disappointed.png":"f51e0431b3473fe439ff97f490bee7e43f3c959d","abl-character-benny-beaver-vegetative-growth-relaxing.png":"5ee0b25be03134ae18270a89a1375eed94c343c4","abl-character-benny-beaver-vegetative-growth-surprised.png":"2d17f5e6e433c9f5d53e47dc526fa3fc412f1867","abl-character-benny-beaver-vegetative-growth-working.png":"2772f10cfea98da5b98197300d06f1fc9b7704ec"}
def path(s,p):
    return ROOT/"poses"/f"abl-character-benny-beaver-{s}-{p}.png"
def meta(p):
    b=p.read_bytes()
    return dict(path=str(p),byteLength=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
def read(p):
    with Image.open(p) as im:
        im.load()
        assert im.format=="PNG" and im.mode=="RGBA",p
        return im.copy()
# Approximate static artwork layout proxies, based on the reconciled visual review.
PROXIES={
"celebrating":[(.49,.16),(.66,.15),(.49,.36),(.53,.65),(.11,.18),(.89,.11),(.40,.98),(.80,.97)],
"disappointed":[(.74,.23),(.88,.32),(.55,.36),(.57,.67),(.53,.60),(.80,.60),(.43,.98),(.80,.98)],
"working":[(.58,.25),(.71,.34),(.48,.42),(.65,.73),(.59,.56),(.82,.57),(.67,.97),(.92,.93),(.59,.91)],
"relaxing":[(.48,.25),(.62,.25),(.46,.43),(.65,.67),(.53,.59),(.73,.38),(.78,.81),(.93,.98),(.65,.79)],
"surprised":[(.52,.17),(.69,.20),(.48,.39),(.54,.68),(.11,.53),(.90,.54),(.40,.98),(.76,.98)],
"contemplating":[(.62,.16),(.80,.16),(.49,.40),(.55,.69),(.71,.34),(.48,.51),(.45,.98),(.81,.98)],
"affectionate":[(.46,.20),(.62,.20),(.43,.48),(.57,.77),(.68,.71),(.80,.69),(.53,.97),(.84,.96),(.58,.91)]
}
VARIANTS={
("vegetative-growth","working"):[(.60,.18),(.75,.23),(.52,.35),(.55,.69),(.65,.48),(.82,.55),(.44,.98),(.74,.98)],
("vegetative-growth","relaxing"):[(.40,.16),(.57,.19),(.43,.37),(.62,.65),(.16,.26),(.72,.26),(.77,.84),(.93,.68),(.58,.88)],
("vegetative-growth","affectionate"):[(.57,.17),(.72,.18),(.50,.36),(.56,.68),(.67,.40),(.44,.43),(.45,.98),(.75,.98)]
}
def calibrate(ref,im,p,stage):
    bb=im.getchannel("A").getbbox();w=bb[2]-bb[0];h=bb[3]-bb[1]
    points=[]
    for u,v in VARIANTS.get((stage,p),PROXIES[p]):
        points.append([round(bb[0]+u*(w-1)),round(bb[1]+v*(h-1))])
    # Eye/nose estimates are deliberately approximate (closed eyelids where appropriate).
    nf=[ref["calibration"]["points"]["nearEyeCentre"],ref["calibration"]["points"]["noseCentre"]]
    ratio=math.dist(*nf)/max(1,math.dist(*points[:2]))
    scale=ref["neutralScalePerBuddyHeight"]*ratio
    seat=points[8] if len(points)>8 else None
    primary=seat or [round((points[6][0]+points[7][0])/2),max(points[6][1],points[7][1])]
    names=["near-eye","nose","shoulder","hip","hand-1","hand-2","foot-1","foot-2","seat"]
    named=[dict(id=n,pixel=q,type="body-proxy" if n in names[:4] else "hand-proxy" if n in names[4:6] else "contact-proxy") for n,q in zip(names,points)]
    named.append(dict(id="depth-sort",type="depth-sort",pixel=primary))
    return dict(stage=stage,pose=p,path=str(path(stage,p)),relativeHeight=96,scalePerBuddyHeight=scale,scaleStatus="accepted-art-only-projection-exception",landmarks=dict(neutralFace=nf,poseFace=points[:2],poseShoulderHip=points[2:4],faceRatio=ratio,precision="Approximate pose-specific normalized visible-art rectangle proxies based on the consolidated source review; no independent anatomical cross-check claimed; all are projection exceptions."),anchors=dict(primaryContact=dict(type="seat-proxy" if seat else "ground-proxy",pixel=primary),namedPoints=named,units="native pixel-edge, top-left",status="accepted-art-layout-proxy",runtimeEligibility=False),disposition="Static illustration only; approximate contact proxies and projected scaling, embedded props/furniture, plant-embrace and seated working retained as illustrated variants.")
def main():
    E.mkdir(parents=True,exist_ok=True)
    refs={x["stageId"]:x for x in json.loads(Path("docs/games/a-buds-life/pose-reference-registry.json").read_text())["references"] if x["characterId"]=="benny-beaver"}
    assert set(refs)==set(STAGES)
    assert len(EXPECTED)==42
    for s in STAGES:
        for p in POSES[:-1]:
            q=path(s,p)
            assert meta(q)["gitBlob"]==EXPECTED[q.name],(q,"upload hash mismatch")
    records=[];images={};masters=[];cal=[]
    for s in STAGES:
        ref=refs[s]
        for p in POSES:
            q=path(s,p);im=read(q);a=im.getchannel("A");bb=a.getbbox();m=meta(q)
            assert bb and a.getextrema()[0]==0 and a.getextrema()[1]>=250,q
            if p=="neutral":
                assert m["gitBlob"]==ref["neutral"]["gitBlob"] and m["sha256"]==ref["neutral"]["sha256"],q
            else:
                assert min(bb[0],bb[1],im.width-bb[2],im.height-bb[3])>=16,q
                c=calibrate(ref,im,p,s);c.update(gitBlob=m["gitBlob"],sha256=m["sha256"],dimensions=list(im.size));cal.append(c)
            records.append(dict(stage=s,pose=p,dimensions=list(im.size),alphaBounds=list(bb),**m));images[s,p]=im
    for s in STAGES:
        cells=[images[s,p] for p in POSES];cw=max(i.width for i in cells);ch=max(i.height for i in cells)
        master=Image.new("RGBA",(4*cw,2*ch));origins=[]
        for k,im in enumerate(cells):
            x=k%4*cw+(cw-im.width)//2;y=k//4*ch+ch-im.height
            master.paste(im,(x,y));origins.append([x,y])
        q=Path(refs[s]["masterPath"]);q.parent.mkdir(parents=True,exist_ok=True);master.save(q)
        ck=read(q)
        for im,(x,y) in zip(cells,origins):assert ck.crop((x,y,x+im.width,y+im.height)).tobytes()==im.tobytes()
        masters.append(dict(stage=s,dimensions=list(master.size),cellDimensions=[cw,ch],origins=origins,pixelExactCells=8,**meta(q)))
    cw,ch=350,420;left,top=180,65;review=Image.new("RGB",(left+8*cw,top+6*ch),(238,232,220));d=ImageDraw.Draw(review)
    try:f=ImageFont.truetype("DejaVuSans.ttf",16);h=ImageFont.truetype("DejaVuSans-Bold.ttf",22)
    except OSError:f=h=ImageFont.load_default()
    d.text((12,8),"GFX-05.14 | BENNY BEAVER | 48-POSE STATIC ART REVIEW",font=h,fill="#252525")
    order=["neutral"]+POSES[:-1]
    for j,p in enumerate(order):d.text((left+j*cw+8,38),p.upper(),font=f,fill="#252525")
    for i,s in enumerate(STAGES):
        y=top+i*ch;d.text((8,y+12),s.replace("-"," ").title(),font=f,fill="#252525")
        for j,p in enumerate(order):
            x=left+j*cw;d.rectangle((x,y,x+cw-1,y+ch-1),outline="#b7afa0")
            im=images[s,p];proxy=im.crop(im.getchannel("A").getbbox());proxy.thumbnail((cw-18,ch-18),Image.Resampling.LANCZOS)
            review.paste(proxy,(x+(cw-proxy.width)//2,y+ch-proxy.height-8),proxy)
    rp=E/"abl-contact-gfx-05-benny-beaver-all-poses.png";review.save(rp)
    def write(name,value):(E/name).write_text(json.dumps(value,indent=2)+"\n")
    write("upload-reconciliation.json",dict(status="pass",correctedRipening=7,retainedOtherExpressive=35,retainedCanonicalNeutrals=6,verifiedUploadHashes=42,originalSourceCommit=os.getenv("GITHUB_SHA"),method="Ripening recropped locally from the original full sheet using eight foreground components and nearest antialias allocation; retained other stage artwork, with transparent padding normalized where needed. All 42 reconciled file hashes verified on repository checkout.",limitations=["Source canvas edge imperfections retained; Taking Root denim and plaid variant, weathered field jackets, hoodie lettering variation and embedded props are static-art variants."]))
    write("final-native-qualification.json",dict(status="pass-native-integrity-and-exact-master-assembly",records=records,masters=masters,review=meta(rp),limitations=["Native source resolution; six unchanged GFX-04 neutrals; source-edge limitations and static embedded props preserved."]))
    assert len(cal)==42
    write("final-anchor-calibration.json",dict(milestone="GFX-05.14",status="approximate-static-art-only",sourceCommit=os.getenv("GITHUB_SHA"),records=cal,projectionExceptions=42,limitations=["Approximate visible-art pose proxies, all projection exceptions pending static-art disposition; no runtime rig, modular attachment or paired-scene approval."]))
    print("PASS: 42 reconciled upload hashes, 6 exact neutrals, 6 masters, 48 pixel-exact cells and review; 42 approximate art-only registrations.")
if __name__=="__main__":main()
