#!/usr/bin/env python3
"""GFX-05.11 narrow static artwork closeout: exact master cells and evidence.
Run in repository root after the 42 corrected canonical PNGs are transferred.
Does not alter neutral images, activate runtime art, or mark the milestone closed.
"""
import hashlib, json
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/molasses-mortimer")
E=Path("qualification/abl-gfx05-11")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate","neutral"]
def metadata(path):
    b=path.read_bytes()
    return dict(path=str(path),byteLength=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
def read(path):
    with Image.open(path) as im:
        im.load()
        assert im.format=="PNG" and im.mode=="RGBA",path
        return im.copy()
def main():
    refs=json.loads(Path("docs/games/a-buds-life/pose-reference-registry.json").read_text())["references"]
    refs={r["stageId"]:r for r in refs if r["characterId"]=="molasses-mortimer"}
    assert set(refs)==set(STAGES)
    E.mkdir(parents=True,exist_ok=True)
    images={};records=[];masters=[]
    # Validate all inputs before writing any master.
    for stage in STAGES:
        ref=refs[stage]
        for pose in POSES:
            path=Path(ref["neutral"]["path"]) if pose=="neutral" else ROOT/"poses"/f"abl-character-molasses-mortimer-{stage}-{pose}.png"
            im=read(path); m=metadata(path); a=im.getchannel("A"); bb=a.getbbox()
            assert bb and a.getextrema()[0]==0 and a.getextrema()[1]>=250,path
            if pose=="neutral":
                assert m["gitBlob"]==ref["neutral"]["gitBlob"] and m["sha256"]==ref["neutral"]["sha256"],path
            else:
                assert min(bb[0],bb[1],im.width-bb[2],im.height-bb[3])>=8,path
            records.append(dict(stage=stage,pose=pose,dimensions=list(im.size),alphaBounds=list(bb),**m))
            images[(stage,pose)]=im
    for stage in STAGES:
        cells=[images[(stage,p)] for p in POSES];cw=max(i.width for i in cells);ch=max(i.height for i in cells)
        master=Image.new("RGBA",(4*cw,2*ch)); positions=[]
        for k,im in enumerate(cells):
            x=k%4*cw+(cw-im.width)//2;y=k//4*ch+ch-im.height
            master.paste(im,(x,y));positions.append([x,y])
        path=Path(refs[stage]["masterPath"]);path.parent.mkdir(parents=True,exist_ok=True);master.save(path)
        ck=read(path)
        for k,im in enumerate(cells):
            x,y=positions[k];assert ck.crop((x,y,x+im.width,y+im.height)).tobytes()==im.tobytes(),(stage,POSES[k])
        masters.append(dict(stage=stage,dimensions=list(master.size),cellDimensions=[cw,ch],origins=positions,pixelExactCells=8,**metadata(path)))
    cw,ch=350,420;left,top=180,65
    review=Image.new("RGB",(left+8*cw,top+6*ch),(238,232,220));d=ImageDraw.Draw(review)
    try:f=ImageFont.truetype("DejaVuSans.ttf",16);h=ImageFont.truetype("DejaVuSans-Bold.ttf",22)
    except OSError:f=h=ImageFont.load_default()
    d.text((12,8),"GFX-05.11 | MOLASSES MORTIMER | 48-POSE STATIC ART REVIEW",font=h,fill="#252525")
    order=["neutral"]+POSES[:-1]
    for j,p in enumerate(order):d.text((left+j*cw+8,38),p.upper(),font=f,fill="#252525")
    for i,s in enumerate(STAGES):
        y=top+i*ch;d.text((8,y+12),s.replace("-"," ").title(),font=f,fill="#252525")
        for j,p in enumerate(order):
            x=left+j*cw;d.rectangle((x,y,x+cw-1,y+ch-1),outline="#b7afa0")
            im=images[(s,p)];proxy=im.crop(im.getchannel("A").getbbox());proxy.thumbnail((cw-18,ch-18),Image.Resampling.LANCZOS)
            review.paste(proxy,(x+(cw-proxy.width)//2,y+ch-proxy.height-8),proxy)
    rp=E/"abl-contact-gfx-05-molasses-mortimer-all-poses.png";review.save(rp)
    report=dict(status="pass-native-integrity-and-exact-master-assembly",records=records,masters=masters,review=metadata(rp),limitations=["Static artwork only; embedded props, furniture and wardrobe variations do not imply runtime interaction approval.","Anatomical landmark and contact registration must be reconciled before milestone closure."])
    (E/"final-native-qualification.json").write_text(json.dumps(report,indent=2)+"\n")
    print("PASS: 42 expressive sprites, 6 retained exact neutrals, 6 masters, 48 pixel-exact cells and consolidated review.")
if __name__=="__main__":main()
