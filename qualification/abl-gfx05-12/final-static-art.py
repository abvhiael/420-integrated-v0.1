#!/usr/bin/env python3
"""GFX-05.12 static artwork: restore two grid extractions, retain six neutrals,
qualify native pixels and assemble exact masters. No runtime activation."""
from pathlib import Path
import json, hashlib, math, os
import numpy as np
from scipy.ndimage import label, binary_dilation
from PIL import Image, ImageDraw, ImageFont

ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/buddy-badger")
E=Path("qualification/abl-gfx05-12")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
EXPECTED={"abl-character-buddy-badger-flowering-affectionate.png":"bb34bb5ca726c3edae6051e6abf4fbc48ce8a312","abl-character-buddy-badger-flowering-celebrating.png":"4a71e3628d2fef2821025ddc815e7a38059ab642","abl-character-buddy-badger-flowering-contemplating.png":"db40ade60f01a2c4f50b5479a3020ef22e144772","abl-character-buddy-badger-flowering-disappointed.png":"8c832ea483989c3589e6433de1f72b6dcd2b2d69","abl-character-buddy-badger-flowering-neutral.png":"154926932ad18723cf93b0e31e1cf4d6e8110cc1","abl-character-buddy-badger-flowering-relaxing.png":"65ed87b7bdb850adb572a812a48729ad72219974","abl-character-buddy-badger-flowering-surprised.png":"2be4769c4384a37f9a4710ca1d7cf8fa489dc297","abl-character-buddy-badger-flowering-working.png":"25cd3d596b338b64406541ae45a4628199e6de0a","abl-character-buddy-badger-germination-affectionate.png":"95b3c119cccbfc2b8404ecd13367dfb2aabc85d2","abl-character-buddy-badger-germination-celebrating.png":"4b01685e9bce6c86a7d66e00b14b22b5dca0f10f","abl-character-buddy-badger-germination-contemplating.png":"94e42f983efd90b7428454e77f158b276af1640f","abl-character-buddy-badger-germination-disappointed.png":"71f13fc7dc482412c4f1507ac6f6fd6d0d7a7803","abl-character-buddy-badger-germination-neutral-standing.png":"ae891e43b7d47d94c7fad907f07bbf929ca0c95b","abl-character-buddy-badger-germination-neutral.png":"9b5b2f3a77c3aadb7e0776a66715dd285335d7bf","abl-character-buddy-badger-germination-relaxing.png":"5a874622ff6d93a948fb6ebb2925ecc7bc6e56a7","abl-character-buddy-badger-germination-surprised.png":"bf66c80109b13e9843fb7a936d0cbc03d76b92eb","abl-character-buddy-badger-germination-working.png":"eb083727bfb24486b4496f5072c7cf4b37bf2aa2","abl-character-buddy-badger-harvest-affectionate.png":"32c05df154f5391b94749fb20198eff2381de7ac","abl-character-buddy-badger-harvest-celebrating.png":"da592a29616a0ed24dc7aa413785b77e257bdb1c","abl-character-buddy-badger-harvest-contemplating.png":"a259104d2b36b4f67c879808bbbb68572fcd2cab","abl-character-buddy-badger-harvest-disappointed.png":"367af9dbdff7f8de2763eff6fa680b683f258a75","abl-character-buddy-badger-harvest-neutral.png":"a92c1edb63125838112dd061b528b64987991fa1","abl-character-buddy-badger-harvest-relaxing.png":"365b4a63cd4562d0d0eaa399840c576428645188","abl-character-buddy-badger-harvest-surprised.png":"c669f90226e067d288c4d75c4347d0a36add58c3","abl-character-buddy-badger-harvest-working.png":"108fb5630732f8b86a51107c52f81ae0998efe48","abl-character-buddy-badger-ripening-affectionate.png":"b7d75a2aa8e9d0d830b192b6da12f89aa6f195d6","abl-character-buddy-badger-ripening-celebrating.png":"7003ea937b14b167b546b968afc76f5ac46872fb","abl-character-buddy-badger-ripening-contemplating.png":"44b1982bd317c9bdef6a0f5e22d1f074afef9002","abl-character-buddy-badger-ripening-disappointed.png":"3c3ea60c6b9bc35ede2e967181d27b348c4f1a43","abl-character-buddy-badger-ripening-neutral-standing.png":"fbe492463aa2ee99c78d0dff1064cc9b4e82a6cb","abl-character-buddy-badger-ripening-neutral.png":"5bfd344ba4dab3551e678b40dd524c577215110b","abl-character-buddy-badger-ripening-relaxing.png":"0d85cee4f3c6c262f155a6d3717d24b72cb8b807","abl-character-buddy-badger-ripening-surprised.png":"622d1d317845352fc6613709ab62ef547b529d02","abl-character-buddy-badger-ripening-working.png":"86ba71b637c60faa14d603ad758d0b9267e10c76","abl-character-buddy-badger-taking-root-affectionate.png":"1595a6d05b088479c1c05adc4e3464705cfc809a","abl-character-buddy-badger-taking-root-celebrating.png":"4474951da0239b1b1752b0cc304663b8dcc31bc6","abl-character-buddy-badger-taking-root-contemplating.png":"cbe7995c59db8bcbd9580744c738f86116049aae","abl-character-buddy-badger-taking-root-disappointed.png":"7fbbdfc8a502b0317b745bec79d176df2ed73a9d","abl-character-buddy-badger-taking-root-neutral.png":"105edc996d8c13c4f14e9908dc10859b808bf251","abl-character-buddy-badger-taking-root-relaxing.png":"189a08a31a63940eb0fbd0285551a52c76305941","abl-character-buddy-badger-taking-root-surprised.png":"c6213ca81053d6fc4848611820bd2042875c3d85","abl-character-buddy-badger-taking-root-working.png":"dda1f3783f1e16c8cee9801cbd1835dc893d96ec","abl-character-buddy-badger-vegetative-growth-affectionate.png":"9904252848c13a26e76e4594d784fa88265f308b","abl-character-buddy-badger-vegetative-growth-celebrating.png":"506249b63bdeaa0e983993f058f3df60829b9e81","abl-character-buddy-badger-vegetative-growth-contemplating.png":"a29d8168c10e0fc2419f58a1cfcac75af772c818","abl-character-buddy-badger-vegetative-growth-disappointed.png":"955e6c2c8867a900335cbaf505be6139b96df7c0","abl-character-buddy-badger-vegetative-growth-neutral.png":"9b2a87775b97640439734219e021d9dc4346d994","abl-character-buddy-badger-vegetative-growth-relaxing.png":"5654a87a960de2466f9f87a617e3da1b66eafbf7","abl-character-buddy-badger-vegetative-growth-surprised.png":"792a6568660ab1dbe44032c12f3f57c6e28111f1","abl-character-buddy-badger-vegetative-growth-working.png":"3e551f59e6469baca3a0a49901e780ed21b9cb2c"}
SOURCE_PIXELS={"germination":"1694e6ca1e9a4e80ea73a1bb7bd082c959e752b305b649df3fe8307c0f83f194","ripening":"dd9505d9438548108786364d8af322c95ef28a0c15bbecb9744344bd06c74cef"}
CORRECTED_PIXELS={"germination":"066bf346e2c60314aa3ec860b21d7aae0670c24ae197c3935b90efed55f10e70 b32f9a6d96ab5c0a63fc4d135b6b18ba1505e10ed966fea44f9abf33a289f2f5 965cd0d288c0fd5c9b1793efca4f0b98ce050d22628ea09bfd1954d9e86c736a 85375e6d6ad91482687fcc35d9eabc9b34f0e288d1739ba170b30b921c03416e 4643d028da576701b7ec4dcb353f7a89bd7471fd6e26cd816ccc8751ada730d5 8cf1f7dc10bc3646b8fcbe9e8f099f91171b7d071edbfbcfa23a105448b2976f 8eff1b193f6ddc473d1bf0830cc008ea5bcfe6955b133a31928a6979719fde0b".split(),"ripening":"2576ae78847532b2eb3c2f90b6aed42cd892436da5a896370035e58dcc4f76c7 7413826e8d795908340580ac2595c24bf1be6a3bde78106eaee49c234096dee1 f8d0034bdbc9cc070a46c089b76ac5b442e933347cf819c1d4a5c4872d8ad270 e6a5a43c9e1b7552916886e2b82082a76e5aba50ba45215318ec552f59ac3e31 6acec67e49c6c726de784e16e84772dddfaab04250d62d6a542f9d9a106a80f9 e8b56acab4f4a1dfb3214b44f4583e50fe8de0057671ea4d59723d8f4e073832 60d78ac454a47f0662a233fb133272a08e4c5afe420d39e61054aac3d4d044f2".split()}
def path(s,p):
    return ROOT/"poses"/f"abl-character-buddy-badger-{s}-{p}.png"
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
        im=read(path(s,p));sheet.paste(im,(xs[k%4]+(28 if s=="germination" and k==4 else 0),ys[k//4]))
    rgba=np.array(sheet);normalized=rgba.copy();normalized[normalized[:,:,3]==0]=0
    assert hashlib.sha256(normalized.tobytes()).hexdigest()==SOURCE_PIXELS[s],(s,"reconstructed visible pixels mismatch")
    h,w=rgba.shape[:2];a=rgba[:,:,3];lum=rgba[:,:,:3].mean(2);cost=(a.astype(float)/255)**1.5*(2+8*lum/255)
    yseam=seam(cost,432,477,450 if s=="germination" else 457);Y,X=np.indices((h,w));top=Y<yseam[None,:]
    pending=[]
    for r in range(2):
        rowmask=top if r==0 else ~top;rr=cost.copy();rr[~rowmask]=0
        ranges=[(385,465,420),(730,865,790),(1215,1400,1295)] if r==0 else [(400,485,430),(790,870,830),(1280,1380,1325)]
        vs=[seam(rr.T,lo,hi,t) for lo,hi,t in ranges]
        for c in range(4):
            k=r*4+c
            if k==7:continue
            region=rowmask.copy()
            if c:region &= X>=vs[c-1][:,None]
            if c<3:region &= X<vs[c][:,None]
            lab,n=label(region&(a>16));sizes=np.bincount(lab.ravel());sizes[0]=0
            mask=np.isin(lab,np.where(sizes>400)[0])
            mask=binary_dilation(mask,iterations=2)&region&(a>0)
            if s=="ripening":mask &= a>16
            ar=rgba.copy();ar[~mask]=0;im=Image.fromarray(ar);im=im.crop(im.getchannel("A").getbbox())
            canvas=Image.new("RGBA",(im.width+32,im.height+32));canvas.paste(im,(16,16))
            assert hashlib.sha256(canvas.tobytes()).hexdigest()==CORRECTED_PIXELS[s][k],(s,POSES[k],"corrected pixel mismatch")
            pending.append((path(s,POSES[k]),canvas))
    for p,im in pending:im.save(p)
    return dict(stage=s,reconstructedVisiblePixelsSHA256=SOURCE_PIXELS[s],corrected=7,method="Reconstruct exact visible source from original uploaded grid crops; contour seams, retain primary components, remove low-alpha backdrop on Ripening; 16px transparent padding; match locally visually reviewed RGBA digests.")
# Approximate landmarks selected from the stage review: per-pose normalized visible
# rectangle proxies, with stage-specific face/torso adjustments for age and framing.
# Not a rig or production attachment geometry. The two seated scenes use seat proxies.
PROXIES={
"celebrating":[(.49,.12),(.65,.12),(.39,.29),(.49,.61),(.13,.10),(.86,.09),(.39,.98),(.72,.98)],
"disappointed":[(.70,.28),(.85,.37),(.40,.29),(.55,.64),(.43,.55),(.77,.55),(.40,.98),(.77,.98)],
"working":[(.60,.26),(.67,.33),(.44,.33),(.65,.60),(.55,.47),(.82,.46),(.61,.98),(.86,.98),(.50,.77)],
"relaxing":[(.54,.18),(.66,.19),(.45,.34),(.69,.54),(.54,.52),(.78,.24),(.78,.72),(.91,.98),(.65,.70)],
"surprised":[(.52,.12),(.69,.15),(.40,.30),(.51,.64),(.14,.42),(.87,.43),(.39,.98),(.70,.98)],
"contemplating":[(.58,.12),(.78,.15),(.41,.30),(.54,.64),(.69,.31),(.57,.48),(.40,.98),(.74,.98)],
"affectionate":[(.43,.15),(.57,.16),(.32,.35),(.51,.72),(.54,.70),(.66,.69),(.41,.96),(.66,.96),(.55,.92)]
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
    return dict(stage=stage,pose=p,path=str(path(stage,p)),relativeHeight=100,scalePerBuddyHeight=scale,scaleStatus="accepted-art-only-projection-exception",landmarks=dict(neutralFace=nf,poseFace=points[:2],poseShoulderHip=points[2:4],faceRatio=ratio,precision="Approximate pose-specific normalized visible-art rectangle proxies visually checked against the consolidated source review; no independent anatomical cross-check claimed; treat all as projection exceptions."),anchors=dict(primaryContact=dict(type="seat-proxy" if seat else "ground-proxy",pixel=primary),namedPoints=named,units="native pixel-edge, top-left",status="accepted-art-layout-proxy",runtimeEligibility=False),disposition="Static illustration only; approximate contact proxies and projected scaling, embedded props/furniture, plant-embrace and seated working retained as illustrated variants.")
def main():
    E.mkdir(parents=True,exist_ok=True)
    refs={x["stageId"]:x for x in json.loads(Path("docs/games/a-buds-life/pose-reference-registry.json").read_text())["references"] if x["characterId"]=="buddy-badger"}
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
    d.text((12,8),"GFX-05.12 | BUDDY BADGER | 48-POSE STATIC ART REVIEW",font=h,fill="#252525")
    order=["neutral"]+POSES[:-1]
    for j,p in enumerate(order):d.text((left+j*cw+8,38),p.upper(),font=f,fill="#252525")
    for i,s in enumerate(STAGES):
        y=top+i*ch;d.text((8,y+12),s.replace("-"," ").title(),font=f,fill="#252525")
        for j,p in enumerate(order):
            x=left+j*cw;d.rectangle((x,y,x+cw-1,y+ch-1),outline="#b7afa0")
            im=images[s,p];proxy=im.crop(im.getchannel("A").getbbox());proxy.thumbnail((cw-18,ch-18),Image.Resampling.LANCZOS)
            review.paste(proxy,(x+(cw-proxy.width)//2,y+ch-proxy.height-8),proxy)
    rp=E/"abl-contact-gfx-05-buddy-badger-all-poses.png";review.save(rp)
    def write(name,value):(E/name).write_text(json.dumps(value,indent=2)+"\n")
    write("upload-reconciliation.json",dict(status="pass",repairs=repairs,retainedExpressive=28,retainedCanonicalNeutrals=6,reviewOnlyDuplicatesRemoved=2,originalSourceCommit=os.getenv("GITHUB_SHA")))
    write("final-native-qualification.json",dict(status="pass-native-integrity-and-exact-master-assembly",records=records,masters=masters,review=meta(rp),limitations=["Native source resolution; six unchanged GFX-04 neutrals; source-edge limitations and static embedded props preserved."]))
    assert len(cal)==42
    write("final-anchor-calibration.json",dict(milestone="GFX-05.12",status="approximate-static-art-only",sourceCommit=os.getenv("GITHUB_SHA"),records=cal,projectionExceptions=42,limitations=["Approximate visible-art pose proxies, all projection exceptions pending static-art disposition; no runtime rig, modular attachment or paired-scene approval."]))
    print("PASS: 14 corrected sprites match reviewed RGBA pixels, 28 retained expressive sprites, 6 exact neutrals, 6 masters, 48 pixel-exact cells and review; 42 approximate art-only registrations.")
if __name__=="__main__":main()
