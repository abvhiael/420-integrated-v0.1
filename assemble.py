from pathlib import Path
from PIL import Image, ImageCms
import json,hashlib,io
def git_blob(b): return hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()
m=json.loads(Path('expected.json').read_text())
root=Path('bong-goggles/web/assets/games/a-buds-life/characters/marigold-marten/')
root.joinpath('reference').mkdir(parents=True,exist_ok=True)
stages=["germination","taking-root","vegetative-growth","harvest"]
poses=["neutral","celebrating","disappointed","working","relaxing","surprised","contemplating","affectionate"]
report={'milestone':'GFX-05.04','status':'partial-native-integrity-and-master-assembly','source':m['source'],'records':[],'masters':[],'limitations':['Artistic acceptance and anatomical scale/anchor review not performed by this automated integrity job. Flowering and Ripening remain blocked.']}
srgb=ImageCms.ImageCmsProfile(ImageCms.createProfile('sRGB')).tobytes()
for stage in stages:
    master=Image.new('RGBA',(1728,1152))
    inputs=[]
    for idx,pose in enumerate(poses):
        a=next(x for x in m['assets'] if x['stage']==stage and x['pose']==pose)
        p=Path(a['path'])
        b=p.read_bytes()
        assert len(b)==a['bytes'] and git_blob(b)==a['gitBlob'],p
        with Image.open(io.BytesIO(b)) as im: im.verify()
        im=Image.open(io.BytesIO(b))
        assert im.mode=='RGBA' and im.size==(432,576),p
        profile=ImageCms.ImageCmsProfile(io.BytesIO(im.info['icc_profile']))
        assert 'srgb' in ImageCms.getProfileName(profile).lower(),p
        alpha=im.getchannel('A'); hist=alpha.histogram(); bounds=alpha.getbbox()
        assert hist[0]>0 and hist[255]>0 and bounds,p
        assert bounds[0]>0 and bounds[1]>0 and bounds[2]<432 and bounds[3]<576, (p,bounds)
        pos=((idx%4)*432,(idx//4)*576)
        master.paste(im,pos)
        assert master.crop((pos[0],pos[1],pos[0]+432,pos[1]+576)).tobytes()==im.tobytes(),p
        rec={**a,'sha256':hashlib.sha256(b).hexdigest(),'dimensions':[432,576],'colourProfile':ImageCms.getProfileName(profile).strip(),'alphaBounds':bounds,'transparentPixels':hist[0],'opaquePixels':hist[255],'intermediatePixels':sum(hist[1:255]),'masterCell':idx,'masterCellOrigin':pos,'status':'pass-native-file-integrity'}
        report['records'].append(rec)
        inputs.append(a['gitBlob'])
    output=root/'reference'/f'abl-contact-gfx-05-marigold-marten-{stage}-poses.png'
    master.save(output,icc_profile=srgb)
    b=output.read_bytes()
    with Image.open(output) as im:
        assert im.size==(1728,1152) and im.mode=='RGBA'
        for idx,pose in enumerate(poses):
            a=next(x for x in m['assets'] if x['stage']==stage and x['pose']==pose)
            pos=((idx%4)*432,(idx//4)*576)
            assert im.crop((pos[0],pos[1],pos[0]+432,pos[1]+576)).tobytes()==Image.open(a['path']).tobytes()
    report['masters'].append({'stage':stage,'path':str(output),'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest(),'gitBlob':git_blob(b),'dimensions':[1728,1152],'inputBlobs':inputs,'pixelExactCells':8,'classification':'source-only'})
out=Path('qualification/abl-gfx05-04/native-integrity-partial.json');out.parent.mkdir(parents=True,exist_ok=True);out.write_text(json.dumps(report,indent=2)+'\n')
print('Verified',len(report['records']),'native PNGs;',len(report['masters']),'pixel-exact assembled masters.')
