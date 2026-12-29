import {readFile,writeFile,readdir,mkdir,lstat} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {RUMMY_SUITS,RUMMY_RANKS,RUMMY_AVATARS,RUMMY_BACKS,RUMMY_TABLES,RUMMY_JOKERS,RUMMY_RUNTIME_NAMES,rummyCardPath,RUMMY_ART_ROOT} from '../core/rummy-art.js';
const manifest=JSON.parse(await readFile(new URL('../core/rummy-art.json',import.meta.url),'utf8'));
const names=Object.keys(manifest.assets).sort();
const hash=(algorithm,b)=>createHash(algorithm).update(b).digest('hex');
const blob=b=>hash('sha1',Buffer.concat([Buffer.from('blob '+b.length+'\0'),b]));
const png=(b)=>sharp(b,{failOn:'warning',limitInputPixels:4096*4096});
const cardNames=new Set([...RUMMY_SUITS.flatMap(s=>RUMMY_RANKS.map(r=>rummyCardPath(s,r).slice(RUMMY_ART_ROOT.length))),...RUMMY_JOKERS,RUMMY_BACKS[0]]);
const backOptions=new Set(RUMMY_BACKS.slice(1));
const runtime=new Set(RUMMY_RUNTIME_NAMES);
assert.equal(names.length,230);assert.equal(cardNames.size,55);assert.equal(RUMMY_AVATARS.length,25);assert.equal(RUMMY_BACKS.length,6);assert.equal(RUMMY_TABLES.length,4);
assert.deepEqual(names.filter(n=>manifest.assets[n].role==='runtime'),[...runtime].sort());
for(const n of [...cardNames,...RUMMY_AVATARS,...RUMMY_BACKS,...RUMMY_TABLES])assert.ok(runtime.has(n),n);
async function walk(root,dir=''){const found=[];for(const e of await readdir(resolve(root,dir),{withFileTypes:true})){const n=dir?dir+'/'+e.name:e.name;if(e.isDirectory())found.push(...await walk(root,n));else{assert.ok(e.isFile(),'nonregular '+n);found.push(n);}}return found;}
export function countRummyPips(raw,w,h,suit){const mask=new Uint8Array(w*h);for(let y=15;y<h-15;y++)for(let x=15;x<w-15;x++){const p=(y*w+x)*4,r=raw[p],g=raw[p+1],b=raw[p+2];if(raw[p+3]>200&&(suit==='clubs'||suit==='spades'?r<100&&g<100&&b<100:r>80&&g<80&&b<80&&r>g+35))mask[y*w+x]=1;}
let count=0;for(let p=0;p<mask.length;p++){if(!mask[p])continue;const q=[p];mask[p]=0;let x0=w,x1=0,y0=h,y1=0;for(let i=0;i<q.length;i++){const a=q[i],x=a%w,y=Math.floor(a/w);x0=Math.min(x0,x);x1=Math.max(x1,x);y0=Math.min(y0,y);y1=Math.max(y1,y);for(const k of [a-1,a+1,a-w,a+w])if(mask[k]){mask[k]=0;q.push(k);}}if(q.length>140&&(x0+x1+1)/2>80&&(y0+y1+1)/2>85)count++;}return count;}
export async function verifyRummyAsset(n,data){const pin=manifest.assets[n];assert.ok(pin,n);assert.equal(data.length,pin.bytes,n+' size');assert.equal(blob(data),pin.blob,n+' Git blob');const image=png(data),m=await image.metadata();assert.equal(m.format,'png',n);assert.equal(m.pages??1,1,n);assert.ok(m.width>0&&m.height>0&&m.width<=4096&&m.height<=4096,n+' dimensions');
const {data:raw,info}=await image.ensureAlpha().raw().toBuffer({resolveWithObject:true});assert.equal(info.channels,4);assert.equal(raw.length,m.width*m.height*4);let transparent=0,maxAlpha=0;for(let i=3;i<raw.length;i+=4){transparent+=Number(raw[i]===0);maxAlpha=Math.max(maxAlpha,raw[i]);}
if(runtime.has(n)&&n!=='rummy-wallpaper.png')assert.ok(m.hasAlpha&&transparent>0&&transparent<m.width*m.height&&maxAlpha>=240,n+' transparency');
if(n==='rummy-wallpaper.png')assert.ok(m.width>=1280&&m.height>=720&&m.width>m.height&&transparent===0,n+' landscape');
if(cardNames.has(n)){assert.deepEqual([m.width,m.height],manifest.cardDimensions,n+' card dimensions');for(const [x,y] of [[0,0],[299,0],[0,419],[299,419]])assert.equal(raw[(y*m.width+x)*4+3],0,n+' card corners');}
if(RUMMY_AVATARS.includes(n))assert.deepEqual([m.width,m.height],manifest.avatarDimensions,n+' avatar dimensions');
const match=/^card-(clubs|diamonds|hearts|spades)-(2|3|4|5|6|7|8|9|10)\.png$/.exec(n);const pips=match?countRummyPips(raw,m.width,m.height,match[1]):null;if(match)assert.equal(pips,Number(match[2]),n+' pip count');
return {name:n,bytes:data.length,sha256:hash('sha256',data),blob:pin.blob,width:m.width,height:m.height,transparent,maxAlpha,pips,role:pin.role};}
function checksumDigest(records){return hash('sha256',Buffer.from(records.map(r=>r.sha256+'  '+r.name+'\n').join('')));}
// This is the same publication path used by the complete build. The complete
// entry point below additionally validates the full source inventory first.
export async function publishVerifiedRummyRuntime(root,out,records,{publicBuild=false,verifyOnly=false}={}){
 const selected=records.filter(r=>runtime.has(r.name)).sort((a,b)=>a.name<b.name?-1:a.name>b.name?1:0);
 assert.deepEqual(selected.map(r=>r.name),[...runtime].sort(),'complete verified runtime inventory');
 assert.equal(checksumDigest(selected),manifest.runtimeSha256ListSha256,'runtime SHA-256 list identity');
 const published=[];
 for(const r of selected){const n=r.name;if(publicBuild&&n!=='rummy-logo.png')continue;
  const b=await readFile(resolve(root,manifest.root,n));assert.equal(hash('sha256',b),r.sha256,n+' source changed during publication');assert.equal(blob(b),manifest.assets[n].blob,n+' source Git identity');
  const data=backOptions.has(n)?await png(b).resize(300,420,{fit:'fill'}).png().toBuffer():b;
  const meta=await png(data).metadata();if(backOptions.has(n)){assert.deepEqual([meta.width,meta.height],manifest.cardDimensions,n+' normalized back');assert.ok(meta.hasAlpha);const raw=await png(data).ensureAlpha().raw().toBuffer();for(const [x,y] of [[0,0],[299,0],[0,419],[299,419]])assert.equal(raw[(y*300+x)*4+3],0,n+' normalized back corner');}
  const target=resolve(out,manifest.root,n);if(!verifyOnly){await mkdir(dirname(target),{recursive:true});await writeFile(target,data);}assert.ok((await readFile(target)).equals(data),n+' published bytes');published.push({name:n,bytes:data.length,sha256:hash('sha256',data),width:meta.width,height:meta.height});
 }
 assert.deepEqual((await walk(resolve(out,manifest.root))).sort(),publicBuild?['rummy-logo.png']:[...runtime].sort(),'Rummy publication allowlist');return published;
}
export async function publishRummyArt(root,out,{publicBuild=false,verifyOnly=false}={}){const dir=resolve(root,manifest.root);assert.ok((await lstat(dir)).isDirectory());assert.deepEqual((await walk(dir)).sort(),[...names,...manifest.ignoredNonArtwork].sort(),'Rummy source inventory');
 for(const n of manifest.ignoredNonArtwork)assert.deepEqual(await readFile(resolve(dir,n)),Buffer.from('\n'),n+' marker');
 const source=[],seen=new Set();for(const n of names){const record=await verifyRummyAsset(n,await readFile(resolve(dir,n)));assert.ok(!seen.has(record.sha256),n+' duplicate');seen.add(record.sha256);source.push(record);}
 assert.equal(checksumDigest(source),manifest.sourceSha256ListSha256,'full source SHA-256 list identity');
 const published=await publishVerifiedRummyRuntime(root,out,source,{publicBuild,verifyOnly});return {source,published,publicBuild};}

// Read-only verification of the actual frontend output; never repair output during qualification.
export async function verifyPublishedRummyArt(root,out,{publicBuild=false}={}){
 for(const n of ['core/rummy-art.js','core/rummy-art.json'])assert.deepEqual(await readFile(resolve(out,n)),await readFile(resolve(root,n)),n+' published source identity');
 const report=await publishRummyArt(root,out,{publicBuild,verifyOnly:true});
 const total=report.published.reduce((s,r)=>s+r.bytes,0);
 assert.ok(total<=24*1024*1024,'RUM-01 independent compressed artwork allocation');
 return {...report,total,paths:new Set(report.published.map(r=>manifest.root+'/'+r.name))};
}
