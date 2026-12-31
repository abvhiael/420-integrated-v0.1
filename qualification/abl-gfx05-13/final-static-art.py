#!/usr/bin/env python3
"""GFX-05.13 static artwork: restore three grid extractions, retain six neutrals,
qualify native pixels and assemble exact masters. No runtime activation."""
from pathlib import Path
import json, hashlib, math, os
import numpy as np
from scipy.ndimage import label, binary_dilation
from PIL import Image, ImageDraw, ImageFont

ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/ophelia-opossum")
E=Path("qualification/abl-gfx05-13")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
EXPECTED={"abl-character-ophelia-opossum-flowering-affectionate.png":"6ee0434b7195a5e396a746c543c0c4f14f3cacef","abl-character-ophelia-opossum-flowering-celebrating.png":"52a2348e7693ceeae5d4c9b696dfa82c1ef28127","abl-character-ophelia-opossum-flowering-contemplating.png":"997d143f08810482e57e277fd7cd25de95a852b4","abl-character-ophelia-opossum-flowering-disappointed.png":"20f922fec2614adfc33f76fbabbeef6573a3fc6c","abl-character-ophelia-opossum-flowering-neutral.png":"a2a60bb16570facd7ab74a625e8b25f6f5d8f420","abl-character-ophelia-opossum-flowering-relaxing.png":"95ce1a44bd0740c0cff56eacae2c5bd94f425985","abl-character-ophelia-opossum-flowering-surprised.png":"35426e492d4c8b15b4daf9a802a04f121b579ecd","abl-character-ophelia-opossum-flowering-working.png":"a2050b5436c8c11d8ce8ff9ab0c74965c1d53256","abl-character-ophelia-opossum-germination-affectionate.png":"ffbc17384053910bf937107f3d48641fb2c7d92e","abl-character-ophelia-opossum-germination-celebrating.png":"34787d1e9f82a128ad3023d860df19e79e907731","abl-character-ophelia-opossum-germination-contemplating.png":"525366ed89bb2dbe07794169a562d212633c8a5b","abl-character-ophelia-opossum-germination-disappointed.png":"1674b1b640b3c69a563e4009b9bef14c597a1eed","abl-character-ophelia-opossum-germination-neutral-standing.png":"b00d0d3a47be0577418250cb235f28a26e0fd8c4","abl-character-ophelia-opossum-germination-neutral.png":"07666a6b6fa17c4956fbd3259a412c8881b0360f","abl-character-ophelia-opossum-germination-relaxing.png":"3a857d31d150392486e444d913f28b7557c61569","abl-character-ophelia-opossum-germination-surprised.png":"79a808a701afd200e1056fb5cfa92d27efd3881c","abl-character-ophelia-opossum-germination-working.png":"d771274e7a2150beb33658e66b950d10dafaec62","abl-character-ophelia-opossum-harvest-affectionate.png":"9efc4626dc87a1ef795d02c72006f1c791f156c4","abl-character-ophelia-opossum-harvest-celebrating.png":"6412e6a7487b1bce4346466e064fd22fcb7197ce","abl-character-ophelia-opossum-harvest-contemplating.png":"75e1b97ee56061cbd3fce8ebe38fbb19490e5493","abl-character-ophelia-opossum-harvest-disappointed.png":"919e4adce2b6897b3670479f240427490d7d7636","abl-character-ophelia-opossum-harvest-neutral.png":"feed90a8e038ce200ba93e7e922a6a709d1725e8","abl-character-ophelia-opossum-harvest-relaxing.png":"b4036ed39ffda549b52d821343cf44ba7a35b660","abl-character-ophelia-opossum-harvest-surprised.png":"4f61f92256488c259074a0eebe4093dbe2dea614","abl-character-ophelia-opossum-harvest-working.png":"d37c1525c07c0d49984bbf420180a0e5677538d6","abl-character-ophelia-opossum-ripening-affectionate.png":"3350b4692d81d980e4ac7484edc1917ac1a7bbc9","abl-character-ophelia-opossum-ripening-celebrating.png":"3b705520e81dcfc51e9d7be950e5403867b24196","abl-character-ophelia-opossum-ripening-contemplating.png":"a9925fa3a39cacd55e5b904380b4c31dfb9d5d51","abl-character-ophelia-opossum-ripening-disappointed.png":"a92b247b00773fe60ed749811f7fc2b43a446bec","abl-character-ophelia-opossum-ripening-neutral.png":"a53da624cc509ab04f2a8e4f61119d0f9e1d9772","abl-character-ophelia-opossum-ripening-relaxing.png":"24bb2b3158e84f0def529b25a39236496fa66e5e","abl-character-ophelia-opossum-ripening-surprised.png":"f9f2fed455554d10d74d64c21a06f927d6201580","abl-character-ophelia-opossum-ripening-working.png":"6007fd900b3fc46f3ac8507044fa32e4d3de3847","abl-character-ophelia-opossum-taking-root-affectionate.png":"639cbcb70c5501fafccbb3522b00766f53e0a440","abl-character-ophelia-opossum-taking-root-celebrating.png":"6e28fa9bba3a7667e0380546edf9bf6332562f22","abl-character-ophelia-opossum-taking-root-contemplating.png":"29873b75f71bc6e0416bdd3066ac13a1c66fac5a","abl-character-ophelia-opossum-taking-root-disappointed.png":"562334f1e5733df3c94d3ff8d8338e92fe613273","abl-character-ophelia-opossum-taking-root-neutral-standing.png":"f7a3567cd08b0b8550dd1f1fc38084eaed95203f","abl-character-ophelia-opossum-taking-root-neutral.png":"def2e8ca18289fd972380dc4bbc74cea1986c4f9","abl-character-ophelia-opossum-taking-root-relaxing.png":"b83d5f18d24565a26d2265f0da6f122a5832762d","abl-character-ophelia-opossum-taking-root-surprised.png":"1f02cd36548bbb8e179f6e067cc85681cb8edc31","abl-character-ophelia-opossum-taking-root-working.png":"d6cb3955a9a3ff11315ab0a0b352c481d043f4f3","abl-character-ophelia-opossum-vegetative-growth-affectionate.png":"bb98715bbca8aa8fa5673954af143d99bc1c2250","abl-character-ophelia-opossum-vegetative-growth-celebrating.png":"6291494c3ad8d3281bf9f1b83d7ccf4d4cdf4d2e","abl-character-ophelia-opossum-vegetative-growth-contemplating.png":"9f38470be5d39b59cefaf5c1e3b9abc0f2221529","abl-character-ophelia-opossum-vegetative-growth-disappointed.png":"44904e7fc881dfc83ce00d295e4a39db820c2fbb","abl-character-ophelia-opossum-vegetative-growth-neutral-standing.png":"481a74a3e9eaaeb2e8713d23004280f1ccbe405a","abl-character-ophelia-opossum-vegetative-growth-neutral.png":"85ab60ac6fb2b723741301bdbc6304c21264944b","abl-character-ophelia-opossum-vegetative-growth-relaxing.png":"51cb17fd72e48fcf590e906d59aa5ffcb913b74e","abl-character-ophelia-opossum-vegetative-growth-surprised.png":"c9ce4d4e53ccffa4a9927d021ee07f14e2d5c0de","abl-character-ophelia-opossum-vegetative-growth-working.png":"a7bc19fbb0fd1e7c104416dce6219bca91d917e7"}
SOURCE_PIXELS={"germination":"62a1652e1476c40724e9860fd78fc65c94f4afe6e21e90759009250b3fb9a8a6","taking-root":"5c27bf0a5d58d963d0a6f737217a0d8f2d76fd6eb8702fd7f36743f930dbbfa1","vegetative-growth":"3e7dc1eff5721349bba7a937dc8420b4edfc9d849e7ae233cb4b17d19a571953"}
CORRECTED_PIXELS={"germination":["1151d4579b51f664d2b7d49731e321c834d93943d26de5c84c3bff7f2ec83035","76488815ebc9891a651cdd53be961a06628a91844c357eba9d85cf4442daeff9","5dcf6dfb182581350347f06c5dd585bf7e8c99ec0685b26d9d40da8d0e74087a","07cbd645061824d0ac84174c244dd0cea27bbc071d7978fed3482c95c4a0013f","de0084a2923809fe00f5f7c475bf23b74c8ca4c1db3fb7e1683b95b88f1470a5","19c57e4587ffb2a06ed1f9a889e4c9a17ebc818b8a84a64212bb9618b50c1f99","31381fddbce2b6b98cbb576ee4b468ed450b09930439c50029b441a3f2a6a237"],"taking-root":["3e9d9e82e2f264d5781d7edf6c27fa23c59bf439d63fce20930a6fb16ac17d79","69921912d1ae73d197c4d38c50b19bb1386ab2af628e3b874bdb10b2a0a1a925","39e55265f8e505d86accf4eee2dde0a1ba36fa9d452b5887f3ea157391b24fcc","39d727d39c6e55ad1b20f01cb30b61a2c9f0974f722fdb90aa039de5751e31c2","8738a6667512dc09b9c47935d86aff46c6c240e7aefe1ff68e03af818e0eb49d","09e66d4aaa4f9998a4f27c5eb2b2d7ee0611b6eacb69132518819e5e7f1028af","0608b9380e8cdf7cec27f2af8c2e7c43a7f80865a109b35605d0a01c7f2ac612"],"vegetative-growth":["225ea8a3c7d779529bbd084dc2525ae0cad07459e542e3a177a56aa692088a4f","c912321622331ec2ce8601004ebc103fa97701f73e4f1e2a6b6874b29c666db3","f8e20ce2c6f18a37c870df40e600f01339840cd099663913a0dc59ccd9b68243","08f5b5ada99f81fc61c9c8f02c1b43ecdde2904bf927d0832d490c82351b6f76","4714ef231eb7f944655c402ba75f72bcd04f6e6a287e34f14bb4093b3aec7610","e61b316e68f9c91a661cab4604f46b1796f3ca450840e22255d8d5360d3cc81d","dbef60b73badd9604c31c0b98d7c09ccbcd6005f47d9933c3dc9955c85598e9d"]}
def path(s,p):
    return ROOT/"poses"/f"abl-character-ophelia-opossum-{s}-{p}.png"
def meta(p):
    b=p.read_bytes()
    return dict(path=str(p),byteLength=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
def read(p):
    with Image.open(p) as im:
        im.load()
        assert im.format=="PNG" and im.mode=="RGBA",p
        return im.copy()
def seam(cost,lo,hi,target):
    c=cost[lo:hi].astype(np.float32); n,w=c.shape
    c+=.012*np.abs(np.arange(lo,hi)[:,None]-target)
    prev=c[:,0].copy(); back=np.zeros((n,w),np.int8)
    for x in range(1,w):
        opts=np.stack([np.r_[np.full(k,1e9),prev[:-k]]+abs(k)*.13 if k>0 else np.r_[prev[-k:],np.full(-k,1e9)]+abs(k)*.13 if k<0 else prev for k in range(-3,4)])
        idx=opts.argmin(0);prev=c[:,x]+opts[idx,np.arange(n)];back[:,x]=idx-3
    y=int(prev.argmin());out=np.zeros(w,int)
    for x in range(w-1,-1,-1):
        out[x]=y+lo;y-=int(back[y,x])
    return out
def repair(s):
    sheet=Image.new("RGBA",(1774,887)); xs=[0,443,887,1330,1774];ys=[0,443,887]
    for k,p in enumerate(POSES[:-1]+["neutral-standing"]):
        im=read(path(s,p));sheet.paste(im,(xs[k%4]+{"germination":[29,2,0,0,0,0,0,0],"taking-root":[12,0,0,0,3,0,0,29],"vegetative-growth":[19,0,0,0,0,0,0,0]}[s][k],ys[k//4]))
    rgba=np.array(sheet);normalized=rgba.copy();normalized[normalized[:,:,3]==0]=0
    assert hashlib.sha256(normalized.tobytes()).hexdigest()==SOURCE_PIXELS[s],(s,"reconstructed visible pixels mismatch")
    h,w=rgba.shape[:2];a=rgba[:,:,3];lum=rgba[:,:,:3].mean(2);cost=(a.astype(float)/255)**1.5*(2+8*lum/255)
    yseam=seam(cost,420,465,442);Y,X=np.indices((h,w));top=Y<yseam[None,:]
    pending=[]
    for r in range(2):
        rowmask=top if r==0 else ~top;rr=cost.copy();rr[~rowmask]=0
        ranges=[(390,490,420),(745,855,790),(1230,1370,1290)] if r==0 else [(395,485,435),(775,880,825),(1280,1395,1320)]
        vs=[seam(rr.T,lo,hi,t) for lo,hi,t in ranges]
        for c in range(4):
            k=r*4+c
            if k==7:continue
            region=rowmask.copy()
            if c:region &= X>=vs[c-1][:,None]
            if c<3:region &= X<vs[c][:,None]
            lab,n=label(region&(a>16));sizes=np.bincount(lab.ravel());sizes[0]=0
            mask=np.isin(lab,np.where(sizes>300)[0])
            mask=binary_dilation(mask,iterations=2)&region&(a>0)
            ar=rgba.copy();ar[~mask]=0;im=Image.fromarray(ar);im=im.crop(im.getchannel("A").getbbox())
            canvas=Image.new("RGBA",(im.width+32,im.height+32));canvas.paste(im,(16,16))
            assert hashlib.sha256(canvas.tobytes()).hexdigest()==CORRECTED_PIXELS[s][k],(s,POSES[k],"corrected pixel mismatch")
            pending.append((path(s,POSES[k]),canvas))
    for p,im in pending:im.save(p)
    return dict(stage=s,reconstructedVisiblePixelsSHA256=SOURCE_PIXELS[s],corrected=7,method="Reconstruct exact visible source from original uploaded grid crops; contour seams, retain primary components, 16px transparent padding; match locally visually reviewed RGBA digests.")
# Approximate landmarks selected from the stage review: per-pose normalized visible
# rectangle proxies, with stage-specific face/torso adjustments for age and framing.
# Not a rig or production attachment geometry. The two seated scenes use seat proxies.
PROXIES={
"celebrating":[(.56,.15),(.70,.17),(.51,.35),(.55,.62),(.27,.11),(.90,.10),(.36,.98),(.71,.98)],
"disappointed":[(.70,.26),(.86,.36),(.57,.36),(.56,.64),(.52,.59),(.73,.59),(.49,.98),(.77,.98)],
"working":[(.60,.29),(.72,.39),(.48,.43),(.66,.72),(.56,.55),(.86,.56),(.72,.98),(.91,.94),(.60,.90)],
"relaxing":[(.52,.19),(.64,.20),(.50,.41),(.72,.63),(.59,.61),(.74,.34),(.77,.82),(.94,.98),(.72,.75)],
"surprised":[(.56,.15),(.74,.17),(.50,.39),(.55,.65),(.20,.57),(.91,.58),(.45,.98),(.72,.98)],
"contemplating":[(.60,.15),(.81,.16),(.52,.39),(.56,.65),(.75,.35),(.48,.49),(.47,.98),(.79,.98)],
"affectionate":[(.47,.22),(.65,.23),(.43,.48),(.57,.80),(.72,.72),(.80,.70),(.58,.98),(.86,.95),(.58,.93)]
}
def calibrate(ref,im,p,stage):
    bb=im.getchannel("A").getbbox();w=bb[2]-bb[0];h=bb[3]-bb[1]
    points=[]
    for u,v in PROXIES[p]:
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
    return dict(stage=stage,pose=p,path=str(path(stage,p)),relativeHeight=75,scalePerBuddyHeight=scale,scaleStatus="accepted-art-only-projection-exception",landmarks=dict(neutralFace=nf,poseFace=points[:2],poseShoulderHip=points[2:4],faceRatio=ratio,precision="Approximate pose-specific normalized visible-art rectangle proxies visually checked against the consolidated source review; no independent anatomical cross-check claimed; treat all as projection exceptions."),anchors=dict(primaryContact=dict(type="seat-proxy" if seat else "ground-proxy",pixel=primary),namedPoints=named,units="native pixel-edge, top-left",status="accepted-art-layout-proxy",runtimeEligibility=False),disposition="Static illustration only; approximate contact proxies and projected scaling, embedded props/furniture, plant-embrace and seated working retained as illustrated variants.")
def main():
    E.mkdir(parents=True,exist_ok=True)
    refs={x["stageId"]:x for x in json.loads(Path("docs/games/a-buds-life/pose-reference-registry.json").read_text())["references"] if x["characterId"]=="ophelia-opossum"}
    assert set(refs)==set(STAGES)
    for s in STAGES:
        for p in POSES+ (["neutral-standing"] if s in SOURCE_PIXELS else []):
            q=path(s,p)
            assert meta(q)["gitBlob"]==EXPECTED[q.name],q
    repairs=[repair(s) for s in SOURCE_PIXELS]
    # Review-only crops are redundant, not replacements for GFX-04 canonical neutrals.
    for s in SOURCE_PIXELS:path(s,"neutral-standing").unlink()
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
    d.text((12,8),"GFX-05.13 | OPHELIA OPOSSUM | 48-POSE STATIC ART REVIEW",font=h,fill="#252525")
    order=["neutral"]+POSES[:-1]
    for j,p in enumerate(order):d.text((left+j*cw+8,38),p.upper(),font=f,fill="#252525")
    for i,s in enumerate(STAGES):
        y=top+i*ch;d.text((8,y+12),s.replace("-"," ").title(),font=f,fill="#252525")
        for j,p in enumerate(order):
            x=left+j*cw;d.rectangle((x,y,x+cw-1,y+ch-1),outline="#b7afa0")
            im=images[s,p];proxy=im.crop(im.getchannel("A").getbbox());proxy.thumbnail((cw-18,ch-18),Image.Resampling.LANCZOS)
            review.paste(proxy,(x+(cw-proxy.width)//2,y+ch-proxy.height-8),proxy)
    rp=E/"abl-contact-gfx-05-ophelia-opossum-all-poses.png";review.save(rp)
    def write(name,value):(E/name).write_text(json.dumps(value,indent=2)+"\n")
    write("upload-reconciliation.json",dict(status="pass",repairs=repairs,retainedExpressive=21,retainedCanonicalNeutrals=6,reviewOnlyDuplicatesRemoved=3,originalSourceCommit=os.getenv("GITHUB_SHA")))
    write("final-native-qualification.json",dict(status="pass-native-integrity-and-exact-master-assembly",records=records,masters=masters,review=meta(rp),limitations=["Native source resolution; six unchanged GFX-04 neutrals; source-edge limitations and static embedded props preserved."]))
    assert len(cal)==42
    write("final-anchor-calibration.json",dict(milestone="GFX-05.13",status="approximate-static-art-only",sourceCommit=os.getenv("GITHUB_SHA"),records=cal,projectionExceptions=42,limitations=["Approximate visible-art pose proxies, all projection exceptions pending static-art disposition; no runtime rig, modular attachment or paired-scene approval."]))
    print("PASS: 21 corrected sprites match reviewed RGBA pixels, 21 retained expressive sprites, 6 exact neutrals, 6 masters, 48 pixel-exact cells and review; 42 approximate art-only registrations.")
if __name__=="__main__":main()
