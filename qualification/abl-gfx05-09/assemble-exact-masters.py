#!/usr/bin/env python3
"""GFX-05.09 source-only native master assembly and exact source verification."""
import hashlib, json, subprocess
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/fox-mulderp")
EVID=Path("qualification/abl-gfx05-09")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
NEUTRALS=["6910b972f6707ec75576d7b99de86d8ba030084c","81d0f950acc3987da9ad139ceca916685690f105","06e2bc26d1a4a3b4a3a0cea30b1d5c08feb6b0c1","bbd6a867617e25e0e51b82babb651d8685179499","4e34f78b1a677a16cd0f617c7b4fa882753018f1","48e9f38d0b6fcb5b78e835398b99778f171dc751"]
SOURCE="5cbbd21243080f620a54a70cec033302cd080b6a"
def meta(path):
    b=path.read_bytes()
    return dict(path=str(path),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
from PIL import ImageCms
import numpy as np
from scipy import ndimage as ndi
CORRECTIONS=[]
def correct_sources():
    profile=ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
    for stage in ("flowering","harvest"):
        for pose in POSES[:-1]:
            path=ROOT/"poses"/f"abl-character-fox-mulderp-{stage}-{pose}.png"
            old=meta(path)
            assert old["gitBlob"]==subprocess.check_output(["git","rev-parse",f"{SOURCE}:{path}"],text=True).strip()
            with Image.open(path) as im:
                a=np.array(im.convert("RGBA"))
            al=a[:,:,3]
            assert al.max()==254
            labels,n=ndi.label(al>=20,np.ones((3,3)))
            counts=np.bincount(labels.ravel());counts[0]=0
            main=labels==counts.argmax()
            assert counts.max()>1000
            dist=ndi.distance_transform_edt(~main)
            al[(dist>2.5)|(al<5)]=0
            al[:]=np.minimum(255,np.rint(al.astype(float)*255/254)).astype("uint8")
            a[al==0,:3]=0
            cut=Image.fromarray(a);bb=cut.getbbox();assert bb
            cut=cut.crop(bb)
            result=Image.new("RGBA",(cut.width+24,cut.height+24))
            result.paste(cut,(12,12))
            result.save(path,icc_profile=profile,optimize=True)
            m=meta(path);m.update(stage=stage,pose=pose,previousGitBlob=old["gitBlob"],dimensions=list(result.size),sourceBounds=list(bb),method="Native alpha cleanup, normalize 254 ceiling to 255, preserve near-edge antialiasing, explicit sRGB profile and 12px transparent border. No RGB repaint or resampling.")
            CORRECTIONS.append(m)
    assert len(CORRECTIONS)==14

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
        data=[source_image(ROOT/"poses"/f"abl-character-fox-mulderp-{stage}-{pose}.png",stage,pose) for pose in POSES]
        assert data[-1][1]["gitBlob"]==NEUTRALS[i],(stage,"canonical neutral mismatch")
        ims=[im for im,_ in data]; cw=max(im.width for im in ims);ch=max(im.height for im in ims)
        master=Image.new("RGBA",(cw*4,ch*2),(0,0,0,0))
        for k,(im,r) in enumerate(data):
            x=(k%4)*cw+(cw-im.width)//2;y=(k//4)*ch+ch-im.height
            master.paste(im,(x,y)) # unmasked copy retains all four channels
            r.update(masterCell=k,masterCellOrigin=[x,y]);records.append(r)
            all_images[(stage,r["pose"])]=im
        path=ROOT/"reference"/f"abl-contact-gfx-05-fox-mulderp-{stage}-poses.png"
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
    draw.text((12,8),"GFX-05.09 | FOX MULDERP | 48-POSE REVIEW",font=heading,fill=(35,34,34))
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
    rp=EVID/"abl-contact-gfx-05-fox-mulderp-all-poses.png";review.save(rp,format="PNG",compress_level=9)
    with Image.open(rp) as ck:ck.load();assert ck.tobytes()==review.tobytes()
    rm=meta(rp);rm.update(dimensions=list(review.size),cells=cells,method="48 exact-source PNGs rendered as review-only proportional LANCZOS proxies, source masters unscaled")
    assert len(records)==48 and len(masters)==6 and len(cells)==48
    report=dict(milestone="GFX-05.09",status="pass-native-file-integrity-and-master-assembly",source=SOURCE,corrections=CORRECTIONS,records=records,masters=masters,review=rm,limitations=["Native file integrity and exact master assembly only. Fourteen Flowering and Harvest cutouts normalized from exact uploaded PNGs. No resampling or invented source pixels. Visual and anchor acceptance recorded separately.","Review proxies scaled solely for inspection; canonical master source rectangles remain pixel exact.","No runtime activation."])
    out=EVID/"final-native-qualification.json";out.write_text(json.dumps(report,indent=2)+"\n")
    print("48/48 source sprites, 48/48 pixel-exact master cells, 48 review cells; PASS")
if __name__=="__main__": main()
