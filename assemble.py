from pathlib import Path
from PIL import Image, ImageCms, ImageDraw, ImageFont
import json,hashlib,io
def git_blob(b): return hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
m=json.loads(Path('expected.json').read_text())
prior=json.loads(Path(m['priorReport']).read_text())
root=Path('bong-goggles/web/assets/games/a-buds-life/characters/marigold-marten/'); q=Path('qualification/abl-gfx05-04/')
stages=["germination","taking-root","vegetative-growth","flowering","ripening","harvest"]; poses=["neutral","celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate"]
report={'milestone':'GFX-05.04','status':'pass-native-file-integrity-and-master-assembly','source':m['source'],'records':[],'masters':[],'priorEvidence':'qualification/abl-gfx05-04/native-integrity-partial.json','priorRecordsRetained':32,'newRecordsQualified':16,'scope':'Native art integrity only; independent visual landmark and anchor review recorded separately.'}
srgb=ImageCms.ImageCmsProfile(ImageCms.createProfile('sRGB')).tobytes()
for stage in stages:
    old=next((x for x in m['masters'] if x['stage']==stage),None)
    master=Image.open(old['path']).convert('RGBA') if old else Image.new('RGBA',(1728,1152))
    if old: assert git_blob(Path(old['path']).read_bytes())==old['gitBlob']
    for idx,pose in enumerate(poses):
        a=next(x for x in m['assets'] if x['stage']==stage and x['pose']==pose)
        p=Path(a['path']); b=p.read_bytes()
        assert len(b)==a['bytes'] and git_blob(b)==a['gitBlob'],p
        pos=((idx%4)*432,(idx//4)*576)
        im=Image.open(io.BytesIO(b)); assert im.size==(432,576) and im.mode=='RGBA',p
        prev=next((x for x in prior['records'] if x['path']==a['path']),None)
        if prev:
            assert prev['gitBlob']==a['gitBlob'] and prev['bytes']==a['bytes']
            rec=prev
        else:
            with Image.open(io.BytesIO(b)) as chk: chk.verify()
            profile=ImageCms.ImageCmsProfile(io.BytesIO(im.info['icc_profile']))
            assert 'srgb' in ImageCms.getProfileName(profile).lower(),p
            hist=im.getchannel('A').histogram(); bounds=im.getbbox()
            assert hist[0]>0 and hist[255]>0 and bounds and bounds[0]>0 and bounds[1]>0 and bounds[2]<432 and bounds[3]<576,(p,bounds)
            rec={**a,'sha256':hashlib.sha256(b).hexdigest(),'dimensions':[432,576],'colourProfile':ImageCms.getProfileName(profile).strip(),'alphaBounds':bounds,'transparentPixels':hist[0],'opaquePixels':hist[255],'intermediatePixels':sum(hist[1:255]),'masterCell':idx,'masterCellOrigin':pos,'status':'pass-native-file-integrity'}
        report['records'].append(rec)
        if not old: master.paste(im,pos)
        assert master.crop((pos[0],pos[1],pos[0]+432,pos[1]+576)).tobytes()==im.tobytes(),p
    output=root/'reference'/f'abl-contact-gfx-05-marigold-marten-{stage}-poses.png'
    if not old:
        master.save(output,icc_profile=srgb)
        b=output.read_bytes()
        old={'stage':stage,'path':str(output),'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest(),'gitBlob':git_blob(b),'dimensions':[1728,1152],'inputBlobs':[a['gitBlob'] for a in m['assets'] if a['stage']==stage],'pixelExactCells':8,'classification':'source-only'}
    report['masters'].append(old)
# Consolidated contact sheet at exact native resolution, eight columns and six rows.
W=8*432; H=6*(576+36)+64
board=Image.new('RGBA',(W,H),(241,237,228,255)); draw=ImageDraw.Draw(board); font=ImageFont.truetype('DejaVuSans.ttf',24); title=ImageFont.truetype('DejaVuSans.ttf',32)
draw.text((16,12),'Marigold Marten | GFX-05.04 | 48 native pose cells',font=title,fill=(28,36,30,255))
for row,stage in enumerate(stages):
    for col,pose in enumerate(poses):
        x=col*432; y=64+row*612
        draw.text((x+8,y+4),stage+' / '+pose,font=font,fill=(28,36,30,255))
        a=next(a for a in m['assets'] if a['stage']==stage and a['pose']==pose)
        im=Image.open(a['path']).convert('RGBA'); board.alpha_composite(im,(x,y+36))
        assert board.crop((x,y+36,x+432,y+612)).size==(432,576)
out=q/'abl-contact-gfx-05-marigold-marten-all-poses.png';board.save(out,icc_profile=srgb); b=out.read_bytes()
report['review']={'path':str(out),'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest(),'gitBlob':git_blob(b),'dimensions':[W,H],'cells':48,'method':'Exact native sprites composited against neutral paper; six canonical neutrals, 42 expressive cells.'}
assert len(report['records'])==48 and len(report['masters'])==6
(q/'final-native-qualification.json').write_text(json.dumps(report,indent=2)+'\n')
print('48 source identities, 6 pixel-exact master sheets; 32 prior integrity records retained, 16 new records qualified.')
