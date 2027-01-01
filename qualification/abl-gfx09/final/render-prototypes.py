#!/usr/bin/env python3
"""ABL-GFX-09 exact-source static artwork production; no game/runtime changes."""
import hashlib, json, pathlib, math, subprocess, re
from PIL import Image, ImageDraw, ImageFont, ImageOps, ImageFilter, ImageChops
import numpy as np
from fontTools.ttLib import TTFont

ROOT = pathlib.Path('bong-goggles/web/assets/games/a-buds-life')
DOC = pathlib.Path('docs/games/a-buds-life')
Q = pathlib.Path('qualification/abl-gfx09')
INPUT = Q/'final'/'inputs'
W,H=1920,1080
FONTROOT=ROOT/'fonts'
REPORT=Q/'final'
REPORT.mkdir(parents=True,exist_ok=True)

def load(p): return json.loads(pathlib.Path(p).read_text(encoding='utf-8'))
def write(p,obj):
 p=pathlib.Path(p);p.parent.mkdir(parents=True,exist_ok=True);p.write_text(json.dumps(obj,indent=2,ensure_ascii=False)+'\n',encoding='utf-8')
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
def blob(p):
 b=pathlib.Path(p).read_bytes();return hashlib.sha1(f'blob {len(b)}\0'.encode()+b).hexdigest()
def ensure(b,m):
 if not b: raise ValueError(str(m))
def scene_dir(cid): return ROOT/'history'/'scenes'/('card-'+cid)
def deck(cid): return cid.rsplit('-',1)[0]
def record_image(p,mode,dim):
 with Image.open(p) as im:
  im.load();ensure(im.format=='PNG' and im.mode==mode and im.size==dim,(str(p),im.mode,im.size))
  result={'path':str(p),'sha256':sha(p),'gitBlob':blob(p),'bytes':p.stat().st_size,'width':im.width,'height':im.height,'format':'PNG','mode':im.mode}
  if mode=='RGBA':
   a=np.asarray(im.getchannel('A'));result.update({'transparentPixels':int((a==0).sum()),'opaquePixels':int((a==255).sum()),'alphaBounds':list(im.getchannel('A').getbbox())});ensure(a.min()==0 and a.max()==255,p)
  return result

source=load(INPUT/'source-manifest.json');font_manifest=load(INPUT/'font-source-manifest.json');proof=load(Q/'prototype-review'/'prototype-registry.json');catdoc=load(DOC/'event-registry.json');cat={x['cardId']:x for x in catdoc['cards']}
ensure(len(cat)==512 and catdoc['status']=='owner-approved-artwork-content-baseline','unapproved catalogue')
ensure(len(proof['records'])==8,'proof count')
# Recover original independent backgrounds and foreground byte-for-byte from lossless transport.
asset_rows=[]
for r in source['transport']:
 n=pathlib.Path(r['name']).name;cid=re.match(r'abl-history-card-(.+?)-(?:background|foreground-table)\.png$',n).group(1)
 output=scene_dir(cid)/n;output.parent.mkdir(parents=True,exist_ok=True)
 if not output.exists():
  data=bytearray()
  for c in r['chunks']:
   p=INPUT/'chunks'/c['file'].replace('.b64.txt','.bin');ensure(p.stat().st_size==c['bytes'] and sha(p)==c['sha256'] and blob(p)==c['gitBlob'],p);data.extend(p.read_bytes())
  output.write_bytes(data)
 ensure(output.stat().st_size==r['bytes'] and sha(output)==r['sha256'] and blob(output)==r['gitBlob'],output)
 a=record_image(output,'RGBA' if 'foreground' in n else 'RGB',(W,H));a.update({'category':'card-scene-foreground' if 'foreground' in n else 'card-scene-background','cardId':cid,'sourceDisposition':'Exact original GFX-09.08 independent source; lossless transport','approvalState':'approved-static-candidate','runtimeEligibility':False});asset_rows.append(a)

# Exact, unmodified upstream fonts and full licenses, all planned weights.
font_rows=[];fonts={};cmap={};licenses={}
for r in font_manifest['files']:
 p=FONTROOT/r['family']/r['filename'];ensure(blob(p)==r['gitBlob'] and p.stat().st_size==r['bytes'],p)
 out={**r,'path':str(p),'sha256':sha(p),'bytes':p.stat().st_size}
 if p.suffix=='.txt':
  s=p.read_text(encoding='utf-8');ensure('SIL OPEN FONT LICENSE' in s.upper() and '1.1' in s,p);licenses[r['family']]=str(p);out['qualification']='OFL-1.1 full notice retained'
 else:
  f=TTFont(p);weight=f['OS/2'].usWeightClass;ensure(weight==r['weight'],(p,weight,r['weight']));m=f.getBestCmap();ensure(m,p);family=f['name'].getDebugName(1);style=f['name'].getDebugName(2);ensure(family and style,p)
  fonts[p.stem]=p;cmap[p.stem]=set(m);out.update({'familyName':family,'styleName':style,'weightClass':weight,'glyphCount':len(m),'version':f['name'].getDebugName(5),'qualification':'exact source, parsed font, weight verified'});f.close();ImageFont.truetype(str(p),32)
 font_rows.append(out)
ensure(len(fonts)==11 and len(licenses)==6,'font families/weights')

def missing(name,text): return sorted({f'U+{ord(c):04X}' for c in text if not c.isspace() and ord(c) not in cmap[name]})
def choose(primary,fallback,text):
 miss=missing(primary,text)
 if not miss:return primary,[]
 ensure(not missing(fallback,text),(primary,fallback,miss,missing(fallback,text)));return fallback,miss
roles={'headline':('Bangers-Regular','AtkinsonHyperlegible-Bold','title'),'narrative':('ComicNeue-Regular','AtkinsonHyperlegible-Regular','narrative'),'effect':('AtkinsonHyperlegible-Bold','AtkinsonHyperlegible-Regular','effectText')}
glyph_report={}
for role,(primary,fallback,key) in roles.items():
 fallback_cards=[]
 for cid,c in cat.items():
  text=c[key].upper() if role=='headline' else c[key];selected,miss=choose(primary,fallback,text)
  if miss:fallback_cards.append({'cardId':cid,'font':selected,'missingPrimary':miss})
 glyph_report[role]={'primary':primary,'fallback':fallback,'checkedCards':len(cat),'approvedFontFallbacks':fallback_cards,'uncovered':0}
# Specimens test role-specific glyphs, including signed amounts, ambiguities and accented Latin.
stress={'bangers':'Dude, Where’s My Van?  I l 1 O 0 B 8','atkinsonhyperlegible':'I l 1 O 0 B 8; café, Québec; “A Bud’s Life”; 18–25; −$500','ibmplexmono':'$185,000; +$5,000; −$2,000; 420 / 500; I l 1 O 0 B 8','comicneue':'Life happens. Roll with it. café, Québec; “A Bud’s Life”','kalam':'Creative Circuit — café, Québec','oleoscript':'The Story of Your Life — café, Québec'}
for r in font_rows:
 if not r['filename'].endswith('.ttf'):continue
 name=pathlib.Path(r['filename']).stem;s=stress[r['family']];m=missing(name,s)
 # Decorative fonts may have limited punctuation; preserve approved functional fallback for those glyphs.
 ensure(not missing('AtkinsonHyperlegible-Regular',s),('functional specimen',s))
 r['specimenText']=s;r['missingSpecimenGlyphs']=m;r['specimenDisposition']='role-specific glyph coverage; use Atkinson fallback for unsupported decorative characters' if m else 'all specimen characters covered'

# Render with original registered contact anchors, not alpha-cropped proof derivatives.
def read_font(name,size):return ImageFont.truetype(str(fonts[name]),size)
def wrap(text,font,width):
 lines=[];line=''
 for word in text.split():
  q=(line+' '+word).strip()
  if line and font.getlength(q)>width:lines.append(line);line=word
  else:line=q
 if line:lines.append(line)
 return lines

def placement(im,layer):
 alpha=im.getchannel('A');bb=alpha.point(lambda a:255 if a>20 else 0).getbbox();ensure(bb,'empty sprite');sx,sy=layer['sceneAnchor'];cx,cy=layer.get('registeredOriginalAnchor',layer['sourceAnchorPixels']);ensure(0<=cx<=im.width and 0<=cy<=im.height,(layer['canonicalPath'],cx,cy,im.size))
 factor=layer['visibleHeightFraction']*H/(bb[3]-bb[1]);size=(round(im.width*factor),round(im.height*factor));sprite=im.resize(size,Image.Resampling.LANCZOS);x=round(sx*W-cx*size[0]/im.width);y=round(sy*H-cy*size[1]/im.height);ab=sprite.getchannel('A').getbbox();bounds=[x+ab[0],y+ab[1],x+ab[2],y+ab[3]]
 ensure(0<=bounds[0]<bounds[2]<=W and 0<=bounds[1]<bounds[3]<=H,('clipped sprite',layer['canonicalPath'],bounds));actual=(x+cx*size[0]/im.width,y+cy*size[1]/im.height);err=math.hypot(actual[0]-sx*W,actual[1]-sy*H);ensure(err<=.75,(layer['canonicalPath'],err))
 info={**layer,'sourceFile':pathlib.Path(layer['canonicalPath']).name,'sourceDisposition':'Original canonical registered PNG, SHA-256 matched','sourceAnchorPixels':[cx,cy],'sourceVisibleBounds':list(bb),'scaleFactor':factor,'renderedBounds':bounds,'placement':[x,y],'sceneAnchorErrorPixels':round(err,4),'renderedVisibleHeightFraction':round((bounds[3]-bounds[1])/H,5)}
 info.pop('referenceDerivativeSha256',None);ensure(abs(info['renderedVisibleHeightFraction']-layer['visibleHeightFraction'])<.025,('visible scale deviation',info))
 return sprite,(x,y),info

def shadow(base,info):
 b=info['renderedBounds'];x,y=info['sceneAnchor'][0]*W,info['sceneAnchor'][1]*H;vehicle='/vehicles/' in info['canonicalPath'];half=(b[2]-b[0])*(.39 if vehicle else .29);r=22 if vehicle else 13;mask=Image.new('L',(W,H));ImageDraw.Draw(mask).ellipse((x-half,y-r,x+half,y+r),fill=105 if vehicle else 90);mask=mask.filter(ImageFilter.GaussianBlur(9 if vehicle else 6));s=Image.new('RGBA',(W,H),(27,20,16,0));s.putalpha(mask);base.alpha_composite(s)

def luminance(rgb):
 x=np.asarray(rgb,dtype=float)/255;x=np.where(x<=.04045,x/12.92,((x+.055)/1.055)**2.4);return x@np.array([.2126,.7152,.0722])

def draw_card(scene,old,c):
 frp=ROOT/'cards'/'frames'/old['face']['frame'];ensure(sha(frp)==old['face']['frameSha256'],frp);fr=Image.open(frp).convert('RGBA');ensure(fr.size==(1024,1536),frp);f=Image.new('RGBA',fr.size);x0,y0,x1,y1=old['face']['windowBounds'];f.alpha_composite(ImageOps.fit(scene,(x1-x0+8,y1-y0+8),Image.Resampling.LANCZOS),(x0-4,y0-4));f.alpha_composite(fr);text_layer=Image.new('RGBA',f.size);draw=ImageDraw.Draw(text_layer);ink='#231e16';title=c['title'].upper();narrative=c['narrative'];effect=c['effectText']
 hn,hm=choose('Bangers-Regular','AtkinsonHyperlegible-Bold',title);bn,bm=choose('ComicNeue-Bold','AtkinsonHyperlegible-Regular',narrative);en,em=choose('AtkinsonHyperlegible-Bold','AtkinsonHyperlegible-Regular',effect)
 tx0,ty0,tx1,ty1=old['face']['narrativeBounds'];bw=tx1-tx0;bh=ty1-ty0;layout=None
 for hs in range(46,26,-1):
  hf=read_font(hn,hs);hl=wrap(title,hf,bw);hstep=round(hs*1.16)
  if len(hl)>2 or any(hf.getlength(l)>bw for l in hl):continue
  for bs in range(35,23,-1):
   bf=read_font(bn,bs);bl=wrap(narrative,bf,bw);bstep=round(bs*1.18);height=hstep*len(hl)+9+bstep*len(bl)
   if height<=bh and all(bf.getlength(l)<=bw for l in bl):layout=(hf,hl,hstep,bf,bl,bstep,height);break
  if layout:break
 ensure(layout,(c['cardId'],'narrative fit'));hf,hl,hstep,bf,bl,bstep,height=layout;yy=ty0+(bh-height)//2
 def put(line,font,at,rect):
  bb=draw.textbbox(at,line,font=font,anchor='mt');ensure(bb[0]>=rect[0]-1 and bb[1]>=rect[1]-1 and bb[2]<=rect[2]+1 and bb[3]<=rect[3]+1,('glyph bounds',c['cardId'],line,bb,rect));draw.text(at,line,font=font,anchor='mt',fill=ink)
 for l in hl:put(l,hf,((tx0+tx1)/2,yy),(tx0,ty0,tx1,ty1));yy+=hstep
 yy+=9
 for l in bl:put(l,bf,((tx0+tx1)/2,yy),(tx0,ty0,tx1,ty1));yy+=bstep
 ensure(' '.join(hl)==title and ' '.join(bl)==narrative,(c['cardId'],'copy'))
 ex0,ey0,ex1,ey1=old['face']['effectBounds'];ew=ex1-ex0;eh=ey1-ey0;ef=None
 for fs in range(35,25,-1):
  candidate=read_font(en,fs);units=effect.split('; ');units=[u+';' if i<len(units)-1 else u for i,u in enumerate(units)];lines=[];curr=''
  for u in units:
   t=(curr+' '+u).strip()
   if curr and candidate.getlength(t)>ew:lines.append(curr);curr=u
   else:curr=t
  if curr:lines.append(curr)
  if any(candidate.getlength(l)>ew for l in lines):continue
  step=round(fs*1.16)
  if len(lines)*step+26<=eh:ef=candidate;break
 ensure(ef and ' '.join(lines)==effect,(c['cardId'],'effect fit'));yy=ey0+(eh-len(lines)*step-23)//2
 for l in lines:put(l,ef,((ex0+ex1)/2,yy),(ex0,ey0,ex1,ey1));yy+=step
 put(f'{c["number"]:03d} / 064',read_font('IBMPlexMono-Regular',19),((ex0+ex1)/2,yy+3),(ex0,ey0,ex1,ey1))
 glyph=text_layer.getchannel('A');halo=glyph.filter(ImageFilter.MaxFilter(5)).filter(ImageFilter.GaussianBlur(.65)).point(lambda a:round(a*.72));halo=ImageChops.lighter(halo,glyph.point(lambda a:round(a*.74)));paper=Image.new('RGBA',f.size,(240,227,201,0));paper.putalpha(halo);f.alpha_composite(paper)
 base=np.asarray(f.convert('RGB'));ink_array=np.asarray(text_layer);contrast={}
 for label,rect in [('narrative',old['face']['narrativeBounds']),('effect',old['face']['effectBounds'])]:
  ax0,ay0,ax1,ay1=rect;ga=ink_array[ay0:ay1,ax0:ax1];b=base[ay0:ay1,ax0:ax1];sel=ga[:,:,3]>=254;ensure(sel.any(),(c['cardId'],label));a1=luminance(ga[sel,:3]);a2=luminance(b[sel]);rat=(np.maximum(a1,a2)+.05)/(np.minimum(a1,a2)+.05);ensure((rat>=4.5).all(),('contrast',c['cardId'],label,float(rat.min())));contrast[label]={'minimumContrast':round(float(rat.min()),2),'solidGlyphPixelsSampled':int(sel.sum()),'medianContrast':round(float(np.median(rat)),2)}
 f.alpha_composite(text_layer)
 details={**old['face'],'headlineSizePx':hf.size,'bodySizePx':bf.size,'effectSizePx':ef.size,'titleLines':hl,'narrativeLines':bl,'effectLines':lines,'contrastMetrics':contrast,'typeFit':'pass; actual glyph bounds and exact source copy verified','typefaces':{'headline':hn,'narrative':bn,'effect':en,'cardNumber':'IBMPlexMono-Regular'},'approvedFontFallbacks':{'headline':hm,'narrative':bm,'effect':em}}
 return f,details

records=[];poses_verified=set();secondary_verified=set();contact_count=0
for old in proof['records']:
 cid=old['cardId'];c=cat[cid];ensure(c['title']==old['title'] and c['narrative']==old['narrative'] and c['effectText']==old['effectText'],cid);ensure(c['contentStatus']=='owner-approved-artwork-content-baseline',cid)
 sd=scene_dir(cid);bp=sd/old['background']['filename'];ensure(sha(bp)==old['background']['sha256'],bp);scene=Image.open(bp).convert('RGBA');queue=[];player_mask=Image.new('L',(W,H));layers=[]
 for layer in old['composition']['layers']:
  p=pathlib.Path(layer['canonicalPath']);ensure(sha(p)==layer['registeredSourceSha256'],('canonical sprite mismatch',p));ensure(not layer.get('registeredGitBlob') or blob(p)==layer['registeredGitBlob'],p);im=Image.open(p).convert('RGBA');sprite,xy,info=placement(im,layer);info['registeredGitBlob']=blob(p);queue.append((layer['sceneAnchor'][1],sprite,xy,info));contact_count+=1
  if layer['slotId']=='player':poses_verified.add(str(p));player_mask.paste(sprite.getchannel('A'),xy)
  else:secondary_verified.add(str(p))
 queue.sort(key=lambda x:x[0]);[shadow(scene,l) for _,_,_,l in queue]
 for _,sprite,xy,info in queue:scene.alpha_composite(sprite,xy);layers.append(info)
 fgrows=[]
 for fg in old['composition']['foregrounds']:
  p=sd/fg['file'];ensure(sha(p)==fg['sha256'],p);im=Image.open(p).convert('RGBA');ensure(im.size==(W,H),p);overlap=int(((np.asarray(player_mask)>20)&(np.asarray(im.getchannel('A'))>20)).sum());ensure(overlap>0,('foreground has no player overlap',cid));scene.alpha_composite(im);fgrows.append({**fg,'path':str(p),'playerOcclusionPixels':overlap})
 cp=sd/old['composition']['filename'];scene.convert('RGB').save(cp,compress_level=6);ar=record_image(cp,'RGB',(W,H));ar.update({'category':'card-prototype-composition','cardId':cid,'sourceDisposition':'Exact registered source sprites; static fictional sample','approvalState':'approved-static-candidate','runtimeEligibility':False});asset_rows.append(ar)
 face,detail=draw_card(scene,old,c);fp=ROOT/'cards'/deck(cid)/'faces'/old['face']['filename'];fp.parent.mkdir(parents=True,exist_ok=True);face.save(fp,compress_level=6);ar=record_image(fp,'RGBA',(1024,1536));ar.update({'category':'card-face','cardId':cid,'sourceDisposition':'Exact-source static prototype, not a runtime-specific player binding','approvalState':'approved-static-candidate','runtimeEligibility':False});asset_rows.append(ar)
 detail.update({'path':str(fp),'sha256':sha(fp),'gitBlob':blob(fp)})
 rec={**old,'contentStatus':c['contentStatus'],'effectStatus':c['effectStatus'],'background':{**old['background'],'path':str(bp),'gitBlob':blob(bp)},'composition':{**old['composition'],'path':str(cp),'sha256':sha(cp),'gitBlob':blob(cp),'layers':layers,'foregrounds':fgrows,'qualification':'Exact source static artwork, registered anchors and scene bounds; runtime binding downstream'},'face':detail};records.append(rec)
 print('qualified',cid,flush=True)
ensure(len(poses_verified)==8 and len(secondary_verified)==4 and contact_count==13 and len(asset_rows)==25,'expected output counts')
# Render visual evidence from the exact candidate, not regenerated concepts.
for kind,tile,cols in [('card',(360,540),4),('scene',(640,360),2)]:
 tw,th=tile;pad=14;img=Image.new('RGB',(cols*(tw+pad*2),math.ceil(len(records)/cols)*(th+40+pad*2)),'#d9cfb8');d=ImageDraw.Draw(img);ft=read_font('AtkinsonHyperlegible-Bold',20)
 for k,r in enumerate(records):
  x=(k%cols)*(tw+pad*2)+pad;y=(k//cols)*(th+40+pad*2)+pad;im=Image.open(r['face' if kind=='card' else 'composition']['path']).convert('RGBA').resize(tile,Image.Resampling.LANCZOS);img.paste(im,(x,y),im);d.text((x+tw/2,y+th+8),r['cardId'],font=ft,fill='#29251b',anchor='mt')
 img.save(REPORT/(kind+'-preview.jpg'),quality=89)
# Every selected binary has its own actual raster specimen.
spec=Image.new('RGB',(1400,1600),'#f1e5c9');d=ImageDraw.Draw(spec);y=25
for r in font_rows:
 if not r['filename'].endswith('.ttf'):continue
 name=pathlib.Path(r['filename']).stem;d.text((30,y),f"{r['familyName']} — weight {r['weightClass']}",font=read_font('AtkinsonHyperlegible-Bold',23),fill='#2a2118');y+=30
 text=r['specimenText'];selected=name if not r['missingSpecimenGlyphs'] else 'AtkinsonHyperlegible-Regular';sample=read_font(name,36);visible=''.join(c if c.isspace() or ord(c) in cmap[name] else ' ' for c in text);d.text((30,y),visible,font=sample,fill='#251d15');y+=55
 if selected!=name:d.text((30,y),'Unsupported decorative glyphs use approved Atkinson fallback.',font=read_font('AtkinsonHyperlegible-Regular',20),fill='#4a3c2d');y+=28
 y+=16
ensure(y<=spec.height,'font specimen overflow');spec.crop((0,0,spec.width,y+10)).save(REPORT/'font-specimens.jpg',quality=92)
report={'milestone':'ABL-GFX-09.09','status':'pass-static-exact-source','sourceCommit':source['sourceCommit'],'fontUpstreamCommit':font_manifest['upstreamCommit'],'approvedCatalogueCount':512,'exactCanonicalPlayerSprites':len(poses_verified),'exactSupportingAndVehicleSprites':len(secondary_verified),'placementChecks':contact_count,'assetRows':asset_rows,'fontFiles':font_rows,'fontGlyphCoverage':glyph_report,'prototypeRecords':records,'minimumSolidGlyphContrast':min(x['minimumContrast'] for r in records for x in r['face']['contrastMetrics'].values()),'limitations':['Original independent environments are enlarged from approved master sheets; no claim of new native painting resolution.','Static fictional sample compositions; game runtime integration, accessibility and responsive font loading remain downstream.','Approved proposed gameplay effects not balance-qualified.','Font binaries are unmodified upstream TTF for static production; webfont distribution format and browser loading are downstream.','Exact font and source pixel checks performed; independent final visual review of specimens required before milestone closure.']}
write(REPORT/'qualification.json',report);write(DOC/'event-prototype-registry.json',{'milestone':'GFX-09','status':'qualified-static-candidate','records':records,'qualificationRef':str(REPORT/'qualification.json')});write(DOC/'font-artwork-registry.json',{'milestone':'GFX-09','status':'qualified-static-artwork-fonts','upstreamCommit':font_manifest['upstreamCommit'],'files':font_rows,'glyphCoverage':glyph_report,'qualificationRef':str(REPORT/'qualification.json')});print('PASS 8 exact player sprites, 25 PNG assets, 11 fonts and 6 licenses',flush=True)
