#!/usr/bin/env python3
"""Narrow native static-art closeout: seven source-tail composites; all other source PNGs retained."""
import hashlib,json,math,os
from pathlib import Path
from PIL import Image,ImageDraw,ImageChops,ImageCms,ImageFont
import numpy as np
ROOT=Path("bong-goggles/web/assets/games/a-buds-life/characters/prairie-dawn")
E=Path("qualification/abl-gfx05-10/")
STAGES=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]
POSES=["celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate"]
SHAPES=json.loads("[[[[0,842],[200,842],[233,864],[229,886],[229,907],[241,927],[257,943],[275,951],[272,991],[257,1023],[234,1047],[210,1073],[0,1107]],[[0,881],[209,881],[224,899],[217,925],[222,953],[243,975],[267,998],[288,1001],[266,1039],[236,1063],[191,1093],[0,1134]],[55,881,289,1112],[277,274],[50,806]],[[[0,876],[135,876],[150,904],[197,923],[214,951],[212,987],[196,1033],[167,1094],[147,1142],[118,1182],[94,1210],[0,1223]],[[0,922],[132,922],[156,949],[161,981],[178,1003],[203,1025],[217,1030],[215,1066],[186,1108],[151,1151],[127,1181],[0,1205]],[16,935,218,1189],[239,300],[28,875]],[[[0,830],[184,830],[230,853],[221,882],[213,915],[207,954],[207,989],[218,1025],[230,1043],[225,1064],[202,1084],[0,1113]],[[0,887],[181,887],[210,900],[208,931],[216,958],[238,971],[279,973],[260,1012],[233,1047],[206,1083],[179,1108],[0,1155]],[52,897,280,1131],[258,265],[16,817]],[[[0,674],[153,674],[178,699],[185,731],[201,759],[216,782],[238,798],[230,828],[216,849],[199,871],[185,901],[170,918],[124,927],[70,922],[0,901]],[[0,753],[127,753],[161,773],[187,795],[215,822],[242,843],[237,879],[222,913],[204,938],[191,970],[160,990],[116,1001],[61,992],[0,981]],[16,763,243,1002],[268,282],[16,655]],[[[0,914],[211,914],[249,919],[249,948],[262,978],[287,988],[305,987],[300,1023],[282,1056],[256,1092],[213,1134],[182,1159],[0,1196]],[[0,905],[184,905],[218,929],[236,967],[269,993],[280,1001],[267,1036],[238,1076],[196,1111],[162,1152],[0,1178]],[55,909,281,1158],[285,314],[64,879]],[[[0,915],[154,915],[207,941],[234,958],[255,987],[257,1010],[232,1059],[200,1109],[160,1168],[124,1219],[101,1262],[91,1295],[0,1295]],[[0,850],[152,850],[197,867],[207,900],[231,920],[265,929],[265,956],[238,997],[197,1035],[169,1061],[137,1086],[0,1105]],[69,852,266,1085],[290,343],[31,908]],[[[0,928],[160,928],[222,939],[232,962],[251,991],[251,1027],[239,1065],[215,1107],[195,1143],[174,1179],[155,1203],[0,1228]],[[0,907],[163,907],[188,928],[222,953],[252,971],[271,981],[278,1013],[271,1049],[250,1090],[218,1127],[186,1159],[0,1187]],[66,907,279,1160],[275,327],[34,882]]]")
VIEWS=json.loads("[[[41,22,157,260],[294,22,131,260],[509,22,181,260],[727,22,225,210],[997,22,166,260],[1258,22,123,260],[1498,22,124,260]],[[17,22,205,260],[274,22,172,260],[487,22,225,255],[727,22,225,199],[987,22,186,260],[1236,22,167,260],[1464,22,191,260]],[[40,22,159,260],[288,22,144,260],[504,22,191,260],[727,22,225,228],[995,22,169,260],[1252,22,136,260],[1497,22,126,260]],[[11,22,217,260],[274,22,171,260],[487,22,225,242],[727,22,225,243],[988,22,183,260],[1233,22,174,260],[1469,22,182,260]],[[38,22,164,260],[290,22,140,260],[507,22,185,260],[727,22,225,238],[1003,22,153,260],[1248,22,144,260],[1493,22,134,260]],[[10,22,219,260],[275,22,169,260],[487,22,225,234],[727,22,225,250],[984,22,191,260],[1227,22,186,260],[1460,22,200,260]]]")
POINTS=json.loads("[[[[119,60],[139,65],[93,112],[140,165],[60,65],[182,60],[81,270],[172,269]],[[383,86],[405,99],[346,122],[373,165],[346,194],[387,195],[330,270],[386,270]],[[584,57],[606,67],[560,111],[613,165],[580,155],[651,128],[558,271],[617,269]],[[822,65],[850,69],[797,128],[843,181],[763,212],[903,135],[932,216],null,[827,213]],[[1085,65],[1107,71],[1059,115],[1104,167],[1053,131],[1140,115],[1047,270],[1121,270]],[[1330,60],[1352,64],[1307,109],[1343,166],[1328,138],[1350,103],[1292,271],[1357,270]],[[1567,63],[1587,68],[1544,113],[1584,169],[1569,114],[1597,103],[1542,269],[1596,269]]],[[[119,62],[145,70],[93,115],[153,164],[41,79],[196,59],[98,262],[168,263]],[[397,88],[417,100],[359,124],[383,165],[361,204],[396,205],[350,262],[404,261]],[[581,63],[606,68],[558,114],[620,167],[589,151],[663,122],[556,258],[632,253]],[[821,59],[847,66],[806,116],[846,157],[777,196],[902,129],[927,197],null,[838,202]],[[1078,64],[1104,69],[1061,112],[1110,156],[1038,116],[1145,100],[1053,263],[1130,263]],[[1318,65],[1345,69],[1301,113],[1354,160],[1324,135],[1350,100],[1304,263],[1372,262]],[[1571,66],[1600,69],[1551,118],[1598,161],[1573,118],[1618,110],[1556,264],[1613,261]]],[[[122,60],[143,65],[99,111],[142,166],[56,61],[182,59],[82,270],[165,267]],[[391,78],[413,90],[349,122],[375,163],[349,196],[391,196],[334,271],[388,267]],[[598,67],[621,70],[567,119],[610,155],[591,157],[677,109],[545,270],[630,268]],[[834,66],[856,70],[803,129],[853,178],[762,231],[912,140],[924,231],null,[819,236]],[[1090,62],[1109,70],[1061,113],[1104,165],[1050,127],[1140,109],[1048,271],[1133,268]],[[1332,64],[1356,68],[1312,112],[1347,169],[1334,146],[1354,100],[1294,270],[1364,267]],[[1567,61],[1589,66],[1547,111],[1585,165],[1565,115],[1601,111],[1541,270],[1600,267]]],[[[120,61],[145,67],[96,112],[145,162],[38,63],[205,59],[99,266],[171,265]],[[393,81],[414,92],[350,126],[388,166],[359,203],[401,204],[350,266],[420,264]],[[590,69],[617,75],[554,128],[603,180],[589,160],[665,140],[605,242],[673,240],[570,238]],[[811,63],[838,68],[777,115],[851,167],[772,98],[865,82],[878,232],[917,241],[790,228]],[[1077,65],[1101,70],[1054,119],[1112,160],[1064,122],[1133,113],[1065,266],[1142,263]],[[1320,66],[1348,70],[1304,118],[1361,166],[1330,140],[1352,101],[1301,265],[1380,263]],[[1553,67],[1582,71],[1534,117],[1588,160],[1553,114],[1602,112],[1551,265],[1622,264]]],[[[125,59],[148,66],[95,109],[142,164],[54,59],[187,58],[80,269],[171,269]],[[386,80],[408,93],[349,122],[378,165],[355,192],[390,195],[335,270],[391,268]],[[590,58],[615,63],[563,116],[620,160],[578,151],[676,97],[550,269],[642,269]],[[844,65],[869,69],[801,128],[855,188],[765,234],[878,94],[928,237],null,[830,244]],[[1086,65],[1109,72],[1064,116],[1105,165],[1068,108],[1140,101],[1049,270],[1120,270]],[[1329,61],[1354,66],[1305,111],[1353,165],[1318,128],[1357,91],[1299,269],[1364,269]],[[1560,64],[1584,67],[1544,113],[1583,165],[1556,107],[1594,115],[1542,270],[1601,269]]],[[[120,59],[146,66],[95,111],[161,164],[40,62],[205,54],[100,266],[181,263]],[[397,84],[421,97],[353,125],[389,166],[362,215],[403,215],[349,264],[417,263]],[[614,75],[638,85],[558,131],[603,185],[617,150],[659,146],[602,240],null,[566,228]],[[809,65],[837,71],[777,116],[855,160],[770,95],[868,82],[879,212],[918,248],[803,192]],[[1078,64],[1101,70],[1052,116],[1117,165],[1058,123],[1135,111],[1066,266],[1143,265]],[[1321,65],[1347,71],[1301,121],[1366,166],[1329,142],[1356,99],[1300,265],[1379,264]],[[1552,67],[1580,72],[1538,125],[1599,161],[1595,155],[1631,138],[1549,266],[1630,264]]]]")
SOURCE="eadaa0473757c6845fb4765276105da3e57d0c31"
def meta(p):
    b=p.read_bytes()
    return dict(path=str(p),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),gitBlob=hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest())
def load(p):
    with Image.open(p) as im:
        im.load();assert im.mode=="RGBA" and im.format=="PNG";return im.copy()
def save(im,p,profile=None):
    kw={"compress_level":6}
    if profile:kw["icc_profile"]=profile
    im.save(p,format="PNG",**kw)
    with Image.open(p) as ck:
        ck.load();assert ck.size==im.size and ck.mode==im.mode and ck.tobytes()==im.tobytes()
    return meta(p)
def mask(im,points):
    m=Image.new("L",im.size);ImageDraw.Draw(m).polygon([tuple(x) for x in points],fill=255);return m
def bounds_stats(im):
    a=np.array(im.getchannel("A"));bb=im.getchannel("A").getbbox(); assert bb
    sy,sx=np.where(a>=128);floor=int(sy.max());ground=[round(float(np.median(sx[sy>=floor-max(2,int((floor-sy.min())*.035))])),2),floor]
    return dict(dimensions=list(im.size),alphaBounds=list(bb),edgeAlpha=int(max(a[0,:].max(),a[-1,:].max(),a[:,0].max(),a[:,-1].max())),transparentPixels=int((a==0).sum()),opaquePixels=int((a==255).sum()),groundProxy=ground,solidBounds=[int(sx.min()),int(sy.min()),int(sx.max()+1),int(sy.max()+1)])
def main():
    report=json.loads((E/"final-native-qualification.json").read_text())
    records={(r["stage"],r["pose"]):r for r in report["records"]}
    for r in records.values():assert meta(Path(r["path"]))["gitBlob"]==r["gitBlob"]
    profile=ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
    patches=[]
    for pose,shape in zip(POSES,SHAPES):
        r=records[("vegetative-growth",pose)];d=records[("ripening",pose)];p=Path(r["path"]);target=load(p);donor=load(Path(d["path"]))
        tp,dp,db,sz,placement=shape;tm=mask(target,tp);dm=mask(donor,dp)
        tail=donor.copy();tail.putalpha(ImageChops.multiply(tail.getchannel("A"),dm));assert list(tail.getbbox())==db
        tail=tail.crop(tuple(db)).resize(tuple(sz),Image.Resampling.LANCZOS)
        fore=target.copy();fore.putalpha(ImageChops.multiply(target.getchannel("A"),ImageChops.invert(tm)))
        out=Image.new("RGBA",target.size);out.paste(tail,tuple(placement));out=Image.alpha_composite(out,fore)
        a=np.array(out);a[a[:,:,3]==0,:3]=0;out=Image.fromarray(a)
        stats=bounds_stats(out);assert stats["edgeAlpha"]==0 and stats["opaquePixels"]>0
        assert min(stats["alphaBounds"][0],stats["alphaBounds"][1],out.width-stats["alphaBounds"][2],out.height-stats["alphaBounds"][3])>=16
        orig=np.array(target);changed=np.any(orig!=a,axis=2);assert changed.sum()>1000
        # All changed visible pixels must be inside the traced tail or the donor patch rectangle.
        region=np.array(tm)>0;x,y=placement;region[y:y+sz[1],x:x+sz[0]]=True
        assert not np.any(changed & ~region & ((orig[:,:,3]>0)|(a[:,:,3]>0)))
        old=r["gitBlob"];r.update(save(out,p,profile));r.update(stats)
        r["visualStatus"]="static-art prairie-dog identity corrected; minor costume/pose variations retained"
        patches.append(dict(stage="vegetative-growth",pose=pose,path=str(p),oldGitBlob=old,newGitBlob=r["gitBlob"],donorGitBlob=d["gitBlob"],donorPath=d["path"],targetPolygon=tp,donorPolygon=dp,donorCrop=db,donorSize=sz,placement=placement,changedPixels=int(changed.sum()),method="Localized matching Prairie Dawn furry-tail source composite. No regenerated body or costume; donor proportionally resized only within tail patch."))
    images={}
    for stage in STAGES:
        data=[]
        for pose in POSES+["neutral"]:
            r=records[(stage,pose)];im=load(Path(r["path"]));assert meta(Path(r["path"]))["gitBlob"]==r["gitBlob"];images[(stage,pose)]=im;data.append((im,r))
        m=next(x for x in report["masters"] if x["stage"]==stage);mp=Path(m["path"])
        if stage=="vegetative-growth":
            cw=max(im.width for im,_ in data);ch=max(im.height for im,_ in data);master=Image.new("RGBA",(cw*4,ch*2))
            for k,(im,r) in enumerate(data):
                x=(k%4)*cw+(cw-im.width)//2;y=(k//4)*ch+ch-im.height;master.paste(im,(x,y));r.update(masterCell=k,masterCellOrigin=[x,y])
            m.update(save(master,mp,profile));m.update(dimensions=list(master.size),cellDimensions=[cw,ch],inputBlobs=[r["gitBlob"] for _,r in data],pixelExactCells=8)
        else: assert meta(mp)["gitBlob"]==m["gitBlob"]
        check=load(mp)
        for im,r in data:
            x,y=r["masterCellOrigin"];assert check.crop((x,y,x+im.width,y+im.height)).tobytes()==im.tobytes()
    order=["neutral"]+POSES;cw,ch=350,420;left,top=175,68
    review=Image.new("RGB",(left+8*cw,top+6*ch),(238,232,220));draw=ImageDraw.Draw(review)
    try:font=ImageFont.truetype("DejaVuSans.ttf",16);heading=ImageFont.truetype("DejaVuSans-Bold.ttf",22)
    except OSError:font=heading=ImageFont.load_default()
    draw.text((12,8),"GFX-05.10 | PRAIRIE DAWN | 48-POSE STATIC ART REVIEW",font=heading,fill=(35,34,34))
    for j,pose in enumerate(order):draw.text((left+j*cw+12,40),pose.upper(),font=font,fill=(35,34,34))
    cells=[]
    for i,stage in enumerate(STAGES):
        y=top+i*ch;draw.text((10,y+14),stage.replace("-"," ").title(),font=font,fill=(35,34,34))
        for j,pose in enumerate(order):
            x=left+j*cw;draw.rectangle((x,y,x+cw-1,y+ch-1),outline=(185,177,164));im=images[(stage,pose)]
            bb=im.getchannel("A").getbbox();proxy=im.crop(bb);proxy.thumbnail((cw-20,ch-18),Image.Resampling.LANCZOS)
            px=x+(cw-proxy.width)//2;py=y+ch-proxy.height-8;review.paste(proxy,(px,py),proxy)
            cells.append(dict(stage=stage,pose=pose,origin=[px,py],dimensions=list(proxy.size),sourceDimensions=list(im.size),sourceCrop=list(bb)))
    rp=Path(report["review"]["path"]);rm=save(review,rp);rm.update(dimensions=list(review.size),cells=cells);report["review"]=rm
    report.update(status="pass-native-integrity-and-exact-master-assembly; static-art identity correction",source=SOURCE,priorNativeRun=52846813190,finalAffectedRun=os.getenv("GITHUB_RUN_ID"),tailCorrections=patches,limitations=["Static artwork only; costume, age shading, self-embrace, decorative marks and embedded props are recorded candidate variations. No runtime activation or paired-scene/prop-binding approval.","Five master sheets and 35 expressive originals reused without modification; only seven native source-tail patches and affected review/master revised."])
    for r in report["records"]:
        if r["pose"]!="neutral":r["visualStatus"]="accepted-static-art-candidate; documented variation; no runtime eligibility"
    (E/"final-native-qualification.json").write_text(json.dumps(report,indent=2)+"\n")
    # Approximate, visually selected projected landmarks from the proportional native previews.
    refs=json.loads(Path("docs/games/a-buds-life/pose-reference-registry.json").read_text())["references"]
    refs={r["stageId"]:r for r in refs if r["characterId"]=="prairie-dawn"}
    neutralTorso=[[[192,275],[263,370]],[[186,273],[260,367]],[[188,274],[259,369]],[[195,274],[267,370]],[[199,278],[272,371]],[[201,276],[275,370]]]
    measured=[]
    for i,stage in enumerate(STAGES):
        ref=refs[stage]; nf=[ref["calibration"]["points"]["nearEyeCentre"],ref["calibration"]["points"]["noseCentre"]];nt=neutralTorso[i]
        for j,pose in enumerate(POSES):
            r=records[(stage,pose)];x,y,w,h=VIEWS[i][j];W,H=r["dimensions"]
            raw=POINTS[i][j];ps=[None if v is None else [round((v[0]-x)*W/w),round((v[1]-y)*H/h)] for v in raw]
            assert all(0<=v[0]<W and 0<=v[1]<H for v in ps if v is not None),(stage,pose,ps)
            fr=math.dist(*nf)/math.dist(ps[0],ps[1]);tr=math.dist(*nt)/math.dist(ps[2],ps[3]);dev=abs(tr/fr-1)
            names=["near-lens","nose","shoulder","hip","hand-1","hand-2","foot-1","foot-2","seat"]
            named=[dict(id=names[k],type="hand-proxy" if k in (4,5) else "contact-proxy" if k>=6 else "body-proxy",pixel=v) for k,v in enumerate(ps) if v is not None]
            seat=ps[8] if len(ps)>8 else None
            contact=dict(type="seat-proxy" if seat else "ground-proxy",pixel=seat or r["groundProxy"])
            named.append(dict(id="depth-sort",type="depth-sort",pixel=contact["pixel"]))
            measured.append(dict(stage=stage,pose=pose,path=r["path"],gitBlob=r["gitBlob"],sha256=r["sha256"],dimensions=r["dimensions"],relativeHeight=ref["relativeHeight"],scalePerBuddyHeight=ref["neutralScalePerBuddyHeight"]*fr,scaleStatus="accepted-art-only-projection-exception" if dev>.1 else "accepted-art-only-projected-scale",landmarks=dict(neutralFace=nf,poseFace=ps[:2],neutralShoulderHip=nt,poseShoulderHip=ps[2:4],ratios=[fr,tr],secondaryDeviation=dev,threshold=.1,previewRect=VIEWS[i][j],previewPoints=raw,precision="Approximate manually selected visible landmarks in proportional preview, projected to native grid; not anatomical ground truth."),anchors=dict(primaryContact=contact,namedPoints=named,units="native pixel-edge, top-left",status="accepted-art-layout-proxy",runtimeEligibility=False,note="Visible hand, ground or seat proxies only; no runtime grips or paired scene testing."),disposition="Static art projection only; expression/posture or foreshortening may change secondary projection; do not stretch the artwork."))
    assert len(measured)==42 and len(patches)==7 and len(cells)==48
    (E/"final-anchor-calibration.json").write_text(json.dumps(dict(milestone="GFX-05.10",status="accepted-static-art-only",sourceCommit=SOURCE,reviewSheet=rm,records=measured,projectionExceptions=sum(x["scaleStatus"].endswith("exception") for x in measured),limitations=["Approximate face/torso/hand/contact landmarks, not production animation rig. Embedded props, self-embrace, and age/wardrobe differences retained as static candidates. No runtime or paired scene eligibility."]),indent=2)+"\n")
    print("PASS: seven corrected source tails, 48 exact source master cells, 48 review cells, 42 approximate static art registrations.")
if __name__=="__main__":main()
