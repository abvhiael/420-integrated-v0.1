#!/usr/bin/env python3
"""Normalize Prairie Dawn's actual source PNGs; verify exact native master cells."""
import hashlib, json, subprocess
from pathlib import Path
from PIL import Image, ImageCms, ImageDraw, ImageFont
import numpy as np
from scipy import ndimage as ndi
ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/prairie-dawn")
EVID=Path("qualification/abl-gfx05-10")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
SOURCE="c5e0d8ee6ef8ca1a75d59c509bcfae740af85a8b"
def meta(p):
    b=p.read_bytes()
    return dict(path=str(p),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
def edges(a):
    return int(max(a[0,:].max(),a[-1,:].max(),a[:,0].max(),a[:,-1].max()))
def save(im,p,profile=None):
    p.parent.mkdir(parents=True,exist_ok=True)
    kwargs={"compress_level":6}
    if profile: kwargs["icc_profile"]=profile
    im.save(p,format="PNG",**kwargs)
    with Image.open(p) as ck:
        ck.load()
        assert ck.mode==im.mode and ck.size==im.size and ck.tobytes()==im.tobytes(),(p,"readback")
    return meta(p)
def main():
    manifest=json.loads((EVID/"upload-reconciliation.json").read_text())
    sources={m["destination"]:m["sha"] for m in manifest["moves"]}
    sources.update({m["path"]:m["sha"] for m in manifest["canonicalNeutralsRetained"]})
    assert len(sources)==54
    profile=ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
    records=[]; corrections=[]; masters=[]; images={}; original_edge_count=0
    for stage in STAGES:
        data=[]
        for pose in POSES:
            path=ROOT/"poses"/f"abl-character-prairie-dawn-{stage}-{pose}.png"
            old=meta(path); assert old["gitBlob"]==sources[str(path)],(path,"source mismatch")
            with Image.open(path) as src:
                src.load(); assert src.format=="PNG" and src.mode=="RGBA" and not getattr(src,"is_animated",False)
                im=src.copy()
            if pose!="neutral":
                a=np.array(im); al=a[:,:,3]; before=edges(al); ceiling=int(al.max())
                assert before<20 and ceiling>=250,(path,"substantive source clipping or unexpected alpha ceiling")
                original_edge_count+=bool(before)
                labels,n=ndi.label(al>=20,np.ones((3,3)))
                counts=np.bincount(labels.ravel());counts[0]=0
                keep=counts>=max(24,int(counts.max()*0.00005));keep[0]=False
                mask=keep[labels]; assert mask.sum()>1000
                dist=ndi.distance_transform_edt(~mask)
                al[(dist>2.5)|(al<5)]=0
                al[:]=np.minimum(255,np.rint(al.astype(float)*255/ceiling)).astype("uint8")
                a[al==0,:3]=0
                cut=Image.fromarray(a);bb=cut.getbbox();assert bb
                cut=cut.crop(bb);im=Image.new("RGBA",(cut.width+32,cut.height+32))
                im.paste(cut,(16,16))
                m=save(im,path,profile)
                corrections.append(dict(stage=stage,pose=pose,previousGitBlob=old["gitBlob"],gitBlob=m["gitBlob"],sourceEdgeAlpha=before,sourceAlphaMaximum=ceiling,sourceBounds=list(bb),padding=16,method="Native alpha cleanup and sRGB metadata; no art repaint or resampling; significant detached components retained."))
            else:
                m=old
            a=np.array(im.getchannel("A")); counts=np.bincount(a.ravel(),minlength=256);bounds=im.getchannel("A").getbbox()
            assert bounds and counts[0]>0 and counts[255]>0,(path,"alpha")
            if pose!="neutral":
                assert edges(a)==0 and min(bounds[0],bounds[1],im.width-bounds[2],im.height-bounds[3])>=16
            solid=a>=128; sy,sx=np.where(solid); floor=int(sy.max())
            contact_x=sx[sy>=floor-max(2,int((floor-sy.min())*.035))]
            ground=[round(float(np.median(contact_x)),2),floor]
            m.update(stage=stage,pose=pose,dimensions=list(im.size),alphaBounds=list(bounds),edgeAlpha=edges(a),transparentPixels=int(counts[0]),opaquePixels=int(counts[255]),groundProxy=ground,solidBounds=[int(sx.min()),int(sy.min()),int(sx.max()+1),int(sy.max()+1)],status="pass-native-integrity",visualStatus="canonical-reference" if pose=="neutral" else "visual-disposition-pending")
            data.append((im,m));images[(stage,pose)]=im
        cw=max(im.width for im,_ in data);ch=max(im.height for im,_ in data)
        master=Image.new("RGBA",(cw*4,ch*2))
        for k,(im,r) in enumerate(data):
            x=(k%4)*cw+(cw-im.width)//2;y=(k//4)*ch+ch-im.height
            master.paste(im,(x,y));r.update(masterCell=k,masterCellOrigin=[x,y]);records.append(r)
        path=ROOT/"reference"/f"abl-contact-gfx-05-prairie-dawn-{stage}-poses.png"
        m=save(master,path,profile)
        with Image.open(path) as decoded:
            decoded.load()
            for im,r in data:
                x,y=r["masterCellOrigin"]
                assert decoded.crop((x,y,x+im.width,y+im.height)).tobytes()==im.tobytes(),(stage,r["pose"],"exact pixel mismatch")
        m.update(stage=stage,dimensions=list(master.size),cellDimensions=[cw,ch],inputBlobs=[r["gitBlob"] for _,r in data],pixelExactCells=8)
        masters.append(m);print(stage,"8/8 exact source cells",flush=True)
    order=["neutral"]+POSES[:-1];cw,ch=350,420;left,top=175,68
    review=Image.new("RGB",(left+8*cw,top+6*ch),(238,232,220));draw=ImageDraw.Draw(review)
    try: font=ImageFont.truetype("DejaVuSans.ttf",16);heading=ImageFont.truetype("DejaVuSans-Bold.ttf",22)
    except OSError: font=heading=ImageFont.load_default()
    draw.text((12,8),"GFX-05.10 | PRAIRIE DAWN | 48-POSE NATIVE ART REVIEW",font=heading,fill=(35,34,34))
    for j,pose in enumerate(order):draw.text((left+j*cw+12,40),pose.upper(),font=font,fill=(35,34,34))
    cells=[]
    for i,stage in enumerate(STAGES):
        y=top+i*ch;draw.text((10,y+14),stage.replace("-"," ").title(),font=font,fill=(35,34,34))
        for j,pose in enumerate(order):
            x=left+j*cw;draw.rectangle((x,y,x+cw-1,y+ch-1),outline=(185,177,164))
            im=images[(stage,pose)];bb=im.getchannel("A").getbbox();proxy=im.crop(bb)
            proxy.thumbnail((cw-20,ch-18),Image.Resampling.LANCZOS)
            px=x+(cw-proxy.width)//2;py=y+ch-proxy.height-8;review.paste(proxy,(px,py),proxy)
            cells.append(dict(stage=stage,pose=pose,origin=[px,py],dimensions=list(proxy.size),sourceDimensions=list(im.size),sourceCrop=list(bb)))
    rp=EVID/"abl-contact-gfx-05-prairie-dawn-all-poses.png";rm=save(review,rp);rm.update(dimensions=list(review.size),cells=cells)
    assert len(records)==48 and len(corrections)==42 and len(masters)==6 and len(cells)==48 and original_edge_count==21
    report=dict(milestone="GFX-05.10",status="pass-native-file-integrity-and-exact-master-assembly-only",source=SOURCE,originalEdgeDefects=original_edge_count,corrections=corrections,records=records,masters=masters,review=rm,limitations=["Technical corrections only. Visual holds and anatomical/interaction acceptance are not waived.","Ground proxies are silhouette measurements, not qualified anatomical landmarks.","No runtime activation."])
    (EVID/"final-native-qualification.json").write_text(json.dumps(report,indent=2)+"\n")
    print("42/42 expressive files normalized; 21/21 edge defects removed; 6/6 canonical neutrals retained; 48/48 exact master cells; 48 review cells; PASS (native integrity only)")
if __name__=="__main__":main()
