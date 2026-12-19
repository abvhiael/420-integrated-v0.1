import {readFile,mkdir,writeFile,readdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
const manifest=JSON.parse(await readFile(new URL('../core/go-art.json',import.meta.url),'utf8'));
export async function publishGoArt(root,out){
 const source=resolve(root,manifest.root),target=resolve(out,manifest.root);
 const names=Object.keys(manifest.assets).sort();
 const files=(await readdir(source,{withFileTypes:true})).filter(x=>!manifest.ignoredNonArtwork.includes(x.name));
 assert.ok(files.every(x=>x.isFile()),'Go unexpected directory');
 assert.deepEqual(files.map(x=>x.name).sort(),names,'Go artwork inventory');
 const records=[],verified=[],hashes=new Set();const geometry={};let total=0,decoded=0;
 for(const name of names){
  const data=await readFile(resolve(source,name)),pin=manifest.assets[name];
  assert.equal(data.length,pin.bytes,name);
  assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),pin.blob,name);
  const sha256=createHash('sha256').update(data).digest('hex');
  assert.equal(sha256,pin.sha256,name+' SHA-256');
  assert.ok(!hashes.has(sha256),'Duplicate Go artwork '+name);hashes.add(sha256);
  const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096}),meta=await image.metadata();
  assert.equal(meta.format,'png',name);assert.ok(meta.width>0&&meta.height>0&&Math.max(meta.width,meta.height)<=4096,name);
  assert.equal(meta.pages??1,1,name);
  const raw=await image.ensureAlpha().raw().toBuffer();let transparent=0,opaque=0;
  for(let i=3;i<raw.length;i+=4){if(raw[i]===0)transparent++;if(raw[i]===255)opaque++;}
  assert.ok(transparent<meta.width*meta.height,name+' invisible');
  if(name==='go-wallpaper.png')assert.ok(meta.width>=1280&&meta.height>=720&&meta.width>meta.height&&opaque===meta.width*meta.height,name);
  else assert.ok(meta.hasAlpha&&transparent>0&&opaque>0,name+' transparency');
  if(name==='board-19x19.png'){
   const b=manifest.board;assert.equal(meta.width,b.width);assert.equal(meta.height,b.height);
   const dark=(x,y)=>{const i=(y*meta.width+x)*4;return raw[i]<100&&raw[i+1]<100&&raw[i+2]<100&&raw[i+3]===255;};
   const expected=Array.from({length:19},(_,i)=>b.firstIntersection+i*b.spacing);
   for(const axis of [0,1]){
    const runs=[];for(let p=55;p<=970;p++)if(axis?dark(95,p):dark(p,95)){
     if(!runs.length||p!==runs.at(-1)[1]+1)runs.push([p,p]);else runs.at(-1)[1]=p;
    }
    assert.deepEqual(runs,expected.map(p=>[p-1,p+1]),'exact grid lines');
   }
   let stars=0,intersections=0;
   for(let y=0;y<19;y++)for(let x=0;x<19;x++){
    const cx=expected[x],cy=expected[y];assert.ok(dark(cx,cy),'missing intersection');intersections++;
    const star=[-4,4].every(dx=>[-4,4].every(dy=>dark(cx+dx,cy+dy)));
    assert.equal(star,b.starIndices.includes(x)&&b.starIndices.includes(y),'star-point geometry');
    if(star)stars++;
   }
   assert.equal(stars,9);assert.equal(intersections,361);Object.assign(geometry,{horizontal:19,vertical:19,intersections,stars});
  }
  if(name==='stone-black.png'||name==='stone-white.png'){
   const i=(Math.floor(meta.height/2)*meta.width+Math.floor(meta.width/2))*4;
   const luminance=(raw[i]+raw[i+1]+raw[i+2])/3;
   assert.ok(raw[i+3]>=240&&(name==='stone-black.png'?luminance<65:luminance>180),name+' central color legibility');
  }
  total+=data.length;decoded+=raw.length;
  records.push({name,sha256,bytes:data.length,width:meta.width,height:meta.height,transparent,opaque});verified.push([name,data]);
 }
 assert.ok(total<=manifest.budgets.compressed,'Go compressed budget');
 assert.ok(decoded<=manifest.budgets.decoded,'Go decoded budget');
 await mkdir(target,{recursive:true});
 for(const [name,data] of verified){await writeFile(resolve(target,name),data);assert.deepEqual(await readFile(resolve(target,name)),data);}
 assert.deepEqual((await readdir(target)).sort(),names);
 return {count:names.length,total,decoded,geometry,missingRoles:names.includes(manifest.requiredLogo)?[]:[manifest.requiredLogo],records};
}
