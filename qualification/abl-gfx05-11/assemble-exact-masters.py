#!/usr/bin/env python3
"""GFX-05.11 narrow static artwork closeout: exact master cells and evidence.
Run in repository root after the 42 corrected canonical PNGs are transferred.
Does not alter neutral images, activate runtime art, or mark the milestone closed.
"""
import hashlib, json, math, os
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
EXPECTED=["0a9c378ac4e8a044220463df2361e361b1705fac","3a3bf006e47c834a533b9bd20917d5284429cab7","3804502e06e160a6f9b302bc385e2075f0b88916","2531c39e0b725c091d81bf2f2f7020218df1d26a","c8150eab35bdbccffafa32aeca2bb39fc97a16bf","4c61013b3a0353eaa7875dd4ae4ba21d1a2be342","a01e563a0247a3ca60912628d8a5edcdef4822f7","8d7121dbdf0f1881d78e688b4eda693099e23536","f108abef4646d3e9210892f74711aff3ffa337cb","52be5f630be82680fa34b03e4434d62ba9740596","75b37058a70748e27653e9b0e817863da349c915","49311811170a6d2a7992e34cc719293fb12e2b23","78803ceeebb2b8d3ddc4ce1875e070145ed63275","0917a97e53678bfaaa19fb9d6220b4c86e05c9ab","4c989f0dcec352020b07d18440d02bd326eb09a5","3e501bc931bb756940dba7583032b54ec99491e1","582ac51437abb070d19f798d983857b52e93aaf8","d2f48f938ad1c85af9965776dd51dfaac27fe5e9","521aa1bf39dfdfa0ced498a2e985386fe3652e46","de43bb0f65e86fd248c921676fc4916e2ba2eece","8173d7dc6b442c92617300d2dbe6af1dfc0fc8cb","414b8964e479139ceb92268b4fd080e132811986","87d8477612992b618c194d1b3a5840f2176795b5","79861dfea5d9d59ee80c09b0564e73067346668e","0227455b464e155cc419c44ad433f6fefc265b8f","95b4a9977ee2889f69396a4522741e017f821952","3e854bca984b287a9519d551c9a682c9c48a588f","864f7236177dd382c527669641032a91558db0ee","c5e653ce7112851f6a15291d4307a26774e8c090","a71c74eb24067ce79cd681eef0e247d94b361389","0cfd76a739e0fe46f960b1dabb187a2c08a3aa34","7a2e8fea1e12385506dceb860003f3566d31585f","8b808699963aadc6a7a6c2bd37b39e6bc8d9a3a9","aca6dcf0b37b4c7b1d1d8ce8ae6baacc93cfe943","b8f7042c664b09fdea47afe7d8c97e06eb186ac5","f722def92ec6895ec0a3aac1cf9312293d03295e","a596c7d3379d244f24a1817092fb2e9cc746f7c9","6a5a04ffab7825ab1daa745a3fe218fbe8ef9bd0","affe4e544a5f07059b9c25ce3cd0b1d6c7047bf2","ff0ebdd486a3480d27a52f1bd7499899e9fc061a","0ab2262125f38a27ead5bf8491290c551a05dfaf","a58f7d8f87cf4ef1d86e519a30e6c669f0c9efd1"]
POINTS=[[86,40,106,40,75,73,94,117,76,94,129,32,67,185,115,182],[281,55,304,67,266,80,267,123,248,135,282,134,250,186,282,185],[452,42,471,47,434,74,453,119,466,88,492,84,433,186,472,185],[619,48,640,55,604,83,634,138,577,149,674,94,649,177,680,157,627,154],[807,39,828,49,789,77,811,119,778,76,849,77,784,186,835,185],[995,42,1014,45,975,76,998,119,1010,68,982,102,969,186,1013,185],[1167,42,1186,45,1151,77,1170,116,1123,84,1217,78,1148,186,1190,185],[96,241,117,234,76,267,106,315,32,245,138,220,77,386,142,384],[301,262,318,275,255,279,277,316,248,300,285,300,260,385,299,382],[462,265,474,276,435,284,467,327,452,306,488,306,473,385,517,384,441,353],[617,257,636,257,590,286,632,322,617,319,657,278,690,383,665,348,618,345],[816,236,836,242,798,271,818,323,766,297,864,296,786,386,846,384],[988,237,1009,236,976,272,1007,325,1008,260,992,297,983,386,1031,384],[1170,235,1196,238,1146,273,1180,330,1217,311,1198,312,1160,386,1226,384,1172,377],[97,440,118,433,76,469,108,517,33,446,142,417,77,586,140,583],[299,457,316,477,254,478,275,516,248,500,285,500,253,585,299,583],[462,467,475,481,424,487,473,533,434,502,489,506,470,585,516,585,432,558],[625,465,645,464,598,484,635,529,637,530,661,481,696,583,663,547,620,552],[816,436,837,440,792,468,819,522,761,486,873,487,784,586,851,584],[994,437,1015,438,974,470,1014,522,1011,459,990,495,983,586,1032,585],[1166,437,1191,441,1139,475,1185,530,1214,515,1200,520,1148,586,1230,586,1174,579],[96,641,116,634,75,668,106,716,33,646,136,622,77,786,140,784],[299,659,316,675,254,678,275,715,248,700,283,699,258,785,302,783],[462,665,475,678,435,685,466,728,451,705,490,707,473,785,517,784,441,753],[623,648,644,648,597,680,633,723,618,720,662,679,695,785,663,749,618,748],[816,636,836,640,797,669,820,723,768,697,865,696,786,786,851,784],[990,637,1011,638,976,670,1007,725,1007,660,989,697,981,786,1031,784],[1171,638,1195,640,1144,674,1180,729,1217,712,1201,714,1157,786,1226,784,1171,777],[96,841,117,834,75,868,106,916,32,846,142,821,77,986,140,984],[299,858,317,876,254,879,272,915,247,900,285,900,257,986,299,984],[459,869,475,882,430,884,469,927,451,909,488,909,476,985,516,984,439,953],[621,864,645,863,597,888,635,923,640,928,664,879,697,985,670,949,620,948],[817,836,838,839,794,868,820,922,761,886,872,887,784,986,851,985],[989,837,1013,839,974,870,1012,925,1009,861,990,899,983,986,1032,985],[1166,847,1189,848,1138,880,1184,928,1215,915,1200,918,1148,986,1226,984,1173,979],[96,1041,117,1034,73,1070,108,1116,29,1046,151,1023,78,1186,143,1184],[299,1060,316,1077,253,1078,276,1115,248,1099,286,1099,257,1185,299,1184],[459,1078,478,1091,430,1089,469,1130,451,1118,489,1115,475,1185,516,1184,441,1152],[624,1065,648,1066,598,1088,635,1126,639,1128,670,1080,698,1185,672,1149,620,1148],[817,1036,840,1040,796,1068,820,1124,763,1086,873,1087,785,1186,852,1184],[990,1037,1012,1039,974,1070,1011,1125,1010,1060,990,1098,983,1186,1032,1184],[1163,1060,1184,1060,1139,1088,1185,1135,1212,1124,1199,1127,1149,1186,1227,1184,1174,1178]]
NEUTRAL_TORSO=[[[174,292],[233,414]],[[169,291],[227,414]],[[166,291],[230,414]],[[166,282],[230,414]],[[158,286],[230,421]],[[158,290],[235,426]]]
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
            if pose!="neutral":
                assert m["gitBlob"]==EXPECTED[STAGES.index(stage)*7+POSES.index(pose)],(stage,pose,"upload hash mismatch")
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
    measured=[]
    for r in records:
        stage,pose=r["stage"],r["pose"]
        if pose=="neutral":continue
        i,j=STAGES.index(stage),POSES.index(pose);k=i*7+j;im=images[(stage,pose)];bb=im.getchannel("A").getbbox();t=im.crop(bb);t.thumbnail((168,184));x=j*180+(180-t.width)//2;y=i*200+190-t.height
        raw=POINTS[k];ps=[]
        for u,v in zip(raw[::2],raw[1::2]):
            p=[round(bb[0]+(u-x)*(bb[2]-bb[0])/t.width),round(bb[1]+(v-y)*(bb[3]-bb[1])/t.height)]
            assert 0<=p[0]<im.width and 0<=p[1]<im.height,(stage,pose,p)
            ps.append(p)
        ref=refs[stage];nf=[ref["calibration"]["points"]["nearEyeCentre"],ref["calibration"]["points"]["noseCentre"]];nt=NEUTRAL_TORSO[i]
        fr=math.dist(*nf)/math.dist(*ps[:2]);tr=math.dist(*nt)/math.dist(*ps[2:4]);dev=abs(tr/fr-1)
        seat=ps[8] if len(ps)>8 else None;primary=seat or [round((ps[6][0]+ps[7][0])/2),max(ps[6][1],ps[7][1])]
        names=["near-eye","nose","shoulder","hip","hand-1","hand-2","foot-1","foot-2","seat"]
        named=[dict(id=n,pixel=p,type="body-proxy" if n in names[:4] else "hand-proxy" if n in names[4:6] else "contact-proxy") for n,p in zip(names,ps)]
        named.append(dict(id="depth-sort",type="depth-sort",pixel=primary))
        measured.append(dict(stage=stage,pose=pose,path=r["path"],gitBlob=r["gitBlob"],sha256=r["sha256"],dimensions=r["dimensions"],relativeHeight=53,scalePerBuddyHeight=ref["neutralScalePerBuddyHeight"]*fr,scaleStatus="accepted-art-only-projection-exception" if dev>.1 else "accepted-art-only-projected-scale",landmarks=dict(neutralFace=nf,poseFace=ps[:2],neutralShoulderHip=nt,poseShoulderHip=ps[2:4],ratios=[fr,tr],secondaryDeviation=dev,threshold=.1,previewPoints=raw,precision="Approximate manual landmark locations in proportional 180x200 contact preview; projected to native pixel grid; closed eyelid centre used for closed eyes."),anchors=dict(primaryContact=dict(type="seat-proxy" if seat else "ground-proxy",pixel=primary),namedPoints=named,units="native pixel-edge, top-left",status="accepted-art-layout-proxy",runtimeEligibility=False),disposition="Static illustration registration only; seated working, embedded furniture and props, folded arms and wardrobe variation are not runtime compatible claims."))
    assert len(measured)==42
    (E/"final-anchor-calibration.json").write_text(json.dumps(dict(milestone="GFX-05.11",status="accepted-static-art-only",sourceCommit=os.getenv("GITHUB_SHA"),records=measured,projectionExceptions=sum(x["scaleStatus"].endswith("exception") for x in measured),limitations=["Approximate projected eye/nose and shoulder/hip landmarks, no production rig. Six exact retained neutrals, including previously accepted backing pixels. Static art only; embedded props and seated variants retained."]),indent=2)+"\n")
    print("PASS: 42 uploaded source hashes and static-art registrations.")
    print("PASS: 42 expressive sprites, 6 retained exact neutrals, 6 masters, 48 pixel-exact cells and consolidated review.")
if __name__=="__main__":main()
