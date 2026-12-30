#!/usr/bin/env python3
"""GFX-05.07 source-only native master assembly and exact source verification."""
import hashlib, json, subprocess
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/skunky-brewster")
EVID=Path("qualification/abl-gfx05-07")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
NEUTRALS=["504751719e10fb0b04332527e8d70c25dacf1c1b","876ac0163e13cb09f8871fd13a0a109154aeb331","022f53461754e7930f07d8c255b83b27696862b8","a1149557c718d57ecc20c38a020ea99b8ce132da","03ecb956862e73d3972a356d6cc26c4249b7ad93","dd8133868c674aa322da3559ccf0dd0a33a475ff"]
SOURCE="0f648e19c9317ed1a7db545c40e49238f0dabf6b"
def meta(path):
    b=path.read_bytes()
    return dict(path=str(path),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
def source_image(path,stage,pose):
    m=meta(path)
    expected=subprocess.check_output(["git","rev-parse",f"{SOURCE}:{path}"],text=True).strip()
    assert m["gitBlob"]==expected,(path,"source blob mismatch")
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
    assert subprocess.check_output(["git","merge-base","--is-ancestor",SOURCE,"HEAD"]).decode()=="" 
    for i,stage in enumerate(STAGES):
        data=[source_image(ROOT/"poses"/f"abl-character-skunky-brewster-{stage}-{pose}.png",stage,pose) for pose in POSES]
        assert data[-1][1]["gitBlob"]==NEUTRALS[i],(stage,"canonical neutral mismatch")
        ims=[im for im,_ in data]; cw=max(im.width for im in ims);ch=max(im.height for im in ims)
        master=Image.new("RGBA",(cw*4,ch*2),(0,0,0,0))
        for k,(im,r) in enumerate(data):
            x=(k%4)*cw+(cw-im.width)//2;y=(k//4)*ch+ch-im.height
            master.paste(im,(x,y)) # unmasked copy retains all four channels
            r.update(masterCell=k,masterCellOrigin=[x,y]);records.append(r)
            all_images[(stage,r["pose"])]=im
        path=ROOT/"reference"/f"abl-contact-gfx-05-skunky-brewster-{stage}-poses.png"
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
    draw.text((12,8),"GFX-05.07 | SKUNKY BREWSTER | 48-POSE REVIEW",font=heading,fill=(35,34,34))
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
    rp=EVID/"abl-contact-gfx-05-skunky-brewster-all-poses.png";review.save(rp,format="PNG",compress_level=9)
    with Image.open(rp) as ck:ck.load();assert ck.tobytes()==review.tobytes()
    rm=meta(rp);rm.update(dimensions=list(review.size),cells=cells,method="48 exact-source PNGs rendered as review-only proportional LANCZOS proxies, source masters unscaled")
    assert len(records)==48 and len(masters)==6 and len(cells)==48
    report=dict(milestone="GFX-05.07",status="pass-native-file-integrity-and-master-assembly",source=SOURCE,records=records,masters=masters,review=rm,limitations=["Native file integrity and exact master cell assembly only; visual and anchor acceptance recorded separately.","Review proxies scaled solely for inspection; canonical master source rectangles remain pixel exact.","No runtime activation."])
    out=EVID/"final-native-qualification.json";out.write_text(json.dumps(report,indent=2)+"\n")
    print("48/48 source sprites, 48/48 pixel-exact master cells, 48 review cells; PASS")
if __name__=="__main__": main()
