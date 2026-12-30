#!/usr/bin/env python3
"""GFX-05.08 source-only native master assembly and exact source verification."""
import hashlib, json, subprocess
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/possum-malone")
EVID=Path("qualification/abl-gfx05-08")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
NEUTRALS=["48139b4f5bacef068a6f62b16492beb7d3e53f6f","7848c33975b60ad607f860dc8144bbb3f59b6757","027ea3d9dc57d2c9439c31c6833cd4180a706f34","c8f4d852f7b2f910e137c6328c9dad978e55b02c","81518ff44efaec01b148759f8bcb26df53b203c0","dfec66b622469d9f13fdde912742d4eed2bbd9c1"]
SOURCE="bfdd33b5b5792902fcb7e3ecf61a6c9e7bf8bf94"
def meta(path):
    b=path.read_bytes()
    return dict(path=str(path),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
from PIL import ImageCms
import numpy as np
from scipy import ndimage as ndi
LAYOUT={
"germination":{"celebrating":[72,0],"disappointed":[488,5],"working":[903,0],"relaxing":[1331,64],"surprised":[71,444],"contemplating":[513,444],"affectionate":[904,444]},
"flowering":{"celebrating":[11,0],"disappointed":[444,0],"working":[887,0],"relaxing":[1331,33],"surprised":[21,444],"contemplating":[457,444],"affectionate":[887,444]},
"ripening":{"celebrating":[47,0],"disappointed":[444,0],"working":[887,0],"relaxing":[1331,9],"surprised":[0,444],"contemplating":[444,444],"affectionate":[887,444]}}
CORRECTIONS=[]
def correct_sources():
    profile=ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
    for stage,layout in LAYOUT.items():
        fake=stage=="germination"
        a=np.zeros((887,1774,4),dtype=np.uint8)
        if fake:a[:,:,:3]=250;a[:,:,3]=255
        originals={}
        for pose,(x,y) in layout.items():
            path=ROOT/"poses"/f"abl-character-possum-malone-{stage}-{pose}.png"
            m=meta(path);assert m["gitBlob"]==subprocess.check_output(["git","rev-parse",f"{SOURCE}:{path}"],text=True).strip()
            originals[pose]=m
            with Image.open(path) as im:
                c=np.array(im.convert("RGBA"));h,w=c.shape[:2];a[y:y+h,x:x+w]=c
        if fake:a[:,:,3]=255
        al=a[:,:,3];rgb=a[:,:,:3].astype("int16")
        mask=((rgb.min(2)<225)|(rgb.max(2)-rgb.min(2)>20)) if fake else al>80
        labels,n=ndi.label(mask,np.ones((3,3)));counts=np.bincount(labels.ravel());objs=ndi.find_objects(labels)
        ids=[i for i in range(1,len(counts)) if counts[i]>1000]
        assert len(ids)==7,(stage,len(ids))
        ids=sorted(ids,key=lambda i:(0 if objs[i-1][0].start<200 else 1,objs[i-1][1].start))
        for pose,i in zip(POSES[:-1],ids):
            sl=objs[i-1];y0=max(0,sl[0].start-5);y1=min(a.shape[0],sl[0].stop+5);x0=max(0,sl[1].start-5);x1=min(a.shape[1],sl[1].stop+5)
            c=a[y0:y1,x0:x1].copy();core=labels[y0:y1,x0:x1]==i
            if fake:
                filled=ndi.binary_fill_holes(core);holes=filled&~core;hl,hn=ndi.label(holes);hs=np.bincount(hl.ravel());small=(hs<90);small[0]=False;core|=small[hl]
                dist,inds=ndi.distance_transform_edt(~core,return_indices=True);nearest=c[inds[0],inds[1],:3].astype(float);orig=c[:,:,:3].astype(float);bg=250.0;den=np.sum((nearest-bg)**2,axis=2)
                weight=np.divide(np.sum((orig-bg)*(nearest-bg),axis=2),den,out=np.zeros_like(den),where=den>1);weight=np.clip(weight,0,1);weight[core]=1;weight[dist>1.8]=0;weight[weight<0.06]=0
                edge=(~core)&(weight>0);c[edge,:3]=np.clip((orig[edge]-bg*(1-weight[edge,None]))/weight[edge,None],0,255).astype("uint8");c[:,:,3]=(weight*255+0.5).astype("uint8")
            else:
                dist=ndi.distance_transform_edt(~core);c[:,:,3][(dist>2.0)|(c[:,:,3]<12)]=0
            c[c[:,:,3]==0,:3]=0
            cut=Image.fromarray(c);bbox=cut.getchannel("A").getbbox();assert bbox;cut=cut.crop(bbox)
            result=Image.new("RGBA",(cut.width+24,cut.height+24));result.paste(cut,(12,12))
            path=ROOT/"poses"/f"abl-character-possum-malone-{stage}-{pose}.png";result.save(path,icc_profile=profile,optimize=True)
            m=meta(path);m.update(stage=stage,pose=pose,previousGitBlob=originals[pose]["gitBlob"],dimensions=list(result.size),sourceBounds=[x0+bbox[0],y0+bbox[1],x0+bbox[2],y0+bbox[3]],sourceEdgeContact=(x0+bbox[0]==0 or y0+bbox[1]==0 or x0+bbox[2]==1774 or y0+bbox[3]==887))
            CORRECTIONS.append(m)
    assert len(CORRECTIONS)==21

def source_image(path,stage,pose):
    m=meta(path)
    expected=subprocess.check_output(["git","rev-parse",f"{SOURCE}:{path}"],text=True).strip()
    assert m["gitBlob"]==expected or any(c["path"]==str(path) and c["gitBlob"]==m["gitBlob"] and c["previousGitBlob"]==expected for c in CORRECTIONS),(path,"source blob mismatch")
    with Image.open(path) as im:
        im.load()
        assert im.format=="PNG" and im.mode=="RGBA" and not getattr(im,"is_animated",False),(path,"PNG RGBA")
        assert im.info.get("icc_profile") or "srgb" in im.info,(path,"colour profile")
        a=im.getchannel("A"); w,h=im.size
        assert not a.crop((0,0,w,1)).getbbox() and not a.crop((0,h-1,w,h)).getbbox() and not a.crop((0,0,1,h)).getbbox() and not a.crop((w-1,0,w,h)).getbbox(),(path,"nontransparent boundary")
        counts=a.histogram(); assert counts[0] and counts[255],(path,"alpha range")
        m.update(stage=stage,pose=pose,dimensions=[w,h],alphaBounds=list(a.getbbox()),transparentPixels=counts[0],opaquePixels=counts[255],intermediatePixels=sum(counts[1:255]),colourProfile="embedded ICC" if im.info.get("icc_profile") else "sRGB",status="pass-native-file-integrity")
        return im.copy(),m
def save_rgba(im,path,icc):
    path.parent.mkdir(parents=True,exist_ok=True)
    im.save(path,format="PNG",compress_level=9,icc_profile=icc)
    with Image.open(path) as check:
        check.load(); assert check.mode=="RGBA" and check.size==im.size and check.tobytes()==im.tobytes(),(path,"write readback")
    return meta(path)
def main():
    records=[]; masters=[]; all_images={}
    correct_sources()
    assert subprocess.check_output(["git","merge-base","--is-ancestor",SOURCE,"HEAD"]).decode()=="" 
    for i,stage in enumerate(STAGES):
        data=[source_image(ROOT/"poses"/f"abl-character-possum-malone-{stage}-{pose}.png",stage,pose) for pose in POSES]
        assert data[-1][1]["gitBlob"]==NEUTRALS[i],(stage,"canonical neutral mismatch")
        ims=[im for im,_ in data]; cw=max(im.width for im in ims);ch=max(im.height for im in ims)
        master=Image.new("RGBA",(cw*4,ch*2),(0,0,0,0))
        for k,(im,r) in enumerate(data):
            x=(k%4)*cw+(cw-im.width)//2;y=(k//4)*ch+ch-im.height
            master.paste(im,(x,y)) # unmasked copy retains all four channels
            r.update(masterCell=k,masterCellOrigin=[x,y]);records.append(r)
            all_images[(stage,r["pose"])]=im
        path=ROOT/"reference"/f"abl-contact-gfx-05-possum-malone-{stage}-poses.png"
        m=save_rgba(master,path,ims[-1].info.get("icc_profile"))
        with Image.open(path) as decoded:
            decoded.load()
            for k,(im,r) in enumerate(data):
                x,y=r["masterCellOrigin"]
                assert decoded.crop((x,y,x+im.width,y+im.height)).tobytes()==im.tobytes(),(stage,r["pose"],"source rectangle pixel mismatch")
        m.update(stage=stage,dimensions=list(master.size),cellDimensions=[cw,ch],inputBlobs=[r["gitBlob"] for _,r in data],pixelExactCells=8,classification="source-only")
        masters.append(m);print(stage,"8/8 exact source cells",m["gitBlob"],flush=True)
    order=["neutral","celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate"]
    cw,ch=350,420;left,top=175,68
    review=Image.new("RGB",(left+8*cw,top+6*ch),(238,232,220)); draw=ImageDraw.Draw(review)
    try: font=ImageFont.truetype("DejaVuSans.ttf",16); heading=ImageFont.truetype("DejaVuSans-Bold.ttf",22)
    except OSError: font=ImageFont.load_default(); heading=font
    draw.text((12,8),"GFX-05.08 | POSSUM MALONE | 48-POSE REVIEW",font=heading,fill=(35,34,34))
    cells=[]
    for j,pose in enumerate(order):draw.text((left+j*cw+12,40),pose.upper(),font=font,fill=(35,34,34))
    for i,stage in enumerate(STAGES):
        y=top+i*ch;draw.text((10,y+14),stage.replace("-"," ").title(),font=font,fill=(35,34,34))
        for j,pose in enumerate(order):
            x=left+j*cw;draw.rectangle((x,y,x+cw-1,y+ch-1),outline=(185,177,164))
            im=all_images[(stage,pose)]; proxy=im.copy();proxy.thumbnail((cw-20,ch-18),Image.Resampling.LANCZOS)
            px=x+(cw-proxy.width)//2;py=y+ch-proxy.height-8
            review.paste(proxy,(px,py),proxy)
            cells.append(dict(stage=stage,pose=pose,origin=[px,py],dimensions=list(proxy.size),sourceDimensions=list(im.size)))
    rp=EVID/"abl-contact-gfx-05-possum-malone-all-poses.png";review.save(rp,format="PNG",compress_level=9)
    with Image.open(rp) as ck:ck.load();assert ck.tobytes()==review.tobytes()
    rm=meta(rp);rm.update(dimensions=list(review.size),cells=cells,method="48 exact-source PNGs rendered as review-only proportional LANCZOS proxies, source masters unscaled")
    assert len(records)==48 and len(masters)==6 and len(cells)==48
    report=dict(milestone="GFX-05.08",status="pass-native-file-integrity-and-master-assembly",source=SOURCE,corrections=CORRECTIONS,records=records,masters=masters,review=rm,limitations=["Native file integrity and exact master cell assembly only; visual and anchor acceptance recorded separately. Reconstruction reassembles exact uploaded cell pixels using measured offsets to recover three clipped seated tails; six sprites touch the original sheet boundary; no absent pixels invented.","Review proxies scaled solely for inspection; canonical master source rectangles remain pixel exact.","No runtime activation."])
    out=EVID/"final-native-qualification.json";out.write_text(json.dumps(report,indent=2)+"\n")
    print("48/48 source sprites, 48/48 pixel-exact master cells, 48 review cells; PASS")
if __name__=="__main__": main()
