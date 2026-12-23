import {readFile,writeFile,mkdir,readdir,lstat} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {SPADES_SUITS,SPADES_RANKS,spadesCardPath,SPADES_ART_ROOT} from '../core/spades-art.js';
const manifestBytes=await readFile(new URL('../core/spades-art.json',import.meta.url));
const manifest=JSON.parse(manifestBytes);
const rootPath='assets/games/spades';
const names=Object.keys(manifest.assets).sort();
const faces=SPADES_SUITS.flatMap(s=>SPADES_RANKS.map(r=>spadesCardPath(s,r).slice(SPADES_ART_ROOT.length)));
const cards=new Set([...faces,'card-back.png']);
const sha=data=>createHash('sha256').update(data).digest('hex');
const gitBlob=data=>createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex');
assert.equal(manifest.schemaVersion,1);
assert.equal(manifest.root,rootPath);
assert.deepEqual(manifest.cardDimensions,[250,350]);
assert.deepEqual(manifest.budgets,{compressed:16*1024*1024,decoded:48*1024*1024});
assert.deepEqual(manifest.ignoredNonArtwork,['a','ui/a']);
assert.equal(names.length,166);
assert.equal(cards.size,53);
assert.deepEqual(names.filter(n=>!n.startsWith('ui/')),[...cards,'spades-logo.png','spades-wallpaper.png'].sort());
assert.equal(names.filter(n=>n.startsWith('ui/')).length,111);
assert.deepEqual(names.filter(n=>n.includes('table-mat')),['ui/table-mat-red.png']);
assert.ok(names.includes('ui/player-panel-dynamic.png'));
const pins=new Set();
for(const n of names){
 assert.match(n,/^(?:ui\/)?[a-z0-9-]+\.png$/);
 const p=manifest.assets[n];
 assert.ok(Number.isSafeInteger(p.bytes)&&p.bytes>0&&p.bytes<=4*1024*1024,n);
 assert.match(p.blob,/^[0-9a-f]{40}$/);
 assert.ok(!pins.has(p.blob),'duplicate asset '+n);pins.add(p.blob);
}
assert.equal(sha(names.map(n=>manifest.assets[n].blob+'  '+n+'\n').join('')),manifest.gitBlobListSha256,'approved Git inventory identity');
export const spadesArtPaths=new Set(names.map(n=>rootPath+'/'+n));
async function walk(root,dir=''){
 const found=[];
 for(const e of await readdir(resolve(root,dir),{withFileTypes:true})){
  const n=dir?dir+'/'+e.name:e.name;
  if(e.isDirectory()){assert.equal(n,'ui','unexpected Spades directory');found.push(...await walk(root,n));}
  else{assert.ok(e.isFile(),'nonregular Spades asset '+n);found.push(n);}
 }
 return found;
}
export async function assertSpadesInventory(root,source=false){
 const dir=resolve(root,rootPath);
 assert.ok((await lstat(dir)).isDirectory(),'Spades artwork root');
 const actual=[];
 for(const n of await walk(dir)){
  if(source&&manifest.ignoredNonArtwork.includes(n))assert.deepEqual(await readFile(resolve(dir,n)),Buffer.from('\n'),n+' placeholder');
  else actual.push(n);
 }
 assert.deepEqual(actual.sort(),names,'exact Spades artwork inventory');return dir;
}
export function countSpadesPips(raw,width,height,suit){
 assert.equal(width,250);assert.equal(height,350);
 const mask=new Uint8Array(width*height);
 for(let y=45;y<305;y++)for(let x=38;x<212;x++){
  const p=(y*width+x)*4,r=raw[p],g=raw[p+1],b=raw[p+2];
  const ink=suit==='clubs'||suit==='spades'?r<100&&g<100&&b<100:r>70&&g<65&&b<75&&r>g+30;
  if(ink&&raw[p+3]>200)mask[y*width+x]=1;
 }
 let count=0;
 for(let y=45;y<305;y++)for(let x=38;x<212;x++){
  const start=y*width+x;if(!mask[start])continue;
  const q=[start];mask[start]=0;
  for(let j=0;j<q.length;j++){const p=q[j];for(const n of [p-1,p+1,p-width,p+width])if(mask[n]){mask[n]=0;q.push(n);}}
  if(q.length>50)count++;
 }
 return count;
}
export async function verifySpadesAsset(name,data){
 const pin=manifest.assets[name];assert.ok(pin&&Object.hasOwn(manifest.assets,name),name);
 assert.equal(data.length,pin.bytes,name+' bytes');
 assert.equal(gitBlob(data),pin.blob,name+' Git blob');
 const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});
 const m=await image.metadata();
 assert.equal(m.format,'png',name);assert.equal(m.pages??1,1,name);
 assert.ok(m.width>0&&m.height>0&&m.width<=4096&&m.height<=4096,name+' dimensions');
 const {data:raw,info}=await image.ensureAlpha().raw().toBuffer({resolveWithObject:true});
 assert.equal(info.channels,4,name);assert.equal(raw.length,m.width*m.height*4,name);
 let transparent=0,opaque=0,maxAlpha=0;
 for(let i=3;i<raw.length;i+=4){const v=raw[i];if(v===0)transparent++;if(v===255)opaque++;if(v>maxAlpha)maxAlpha=v;}
 if(name==='spades-wallpaper.png')assert.ok(m.width>=1280&&m.height>=720&&m.width>m.height&&opaque===m.width*m.height,name+' opaque landscape');
 else assert.ok(m.hasAlpha&&transparent>0&&transparent<m.width*m.height&&maxAlpha>=240,name+' alpha');
 if(cards.has(name)){
  assert.deepEqual([m.width,m.height],manifest.cardDimensions,name+' card dimensions');
  for(const [x,y] of [[0,0],[m.width-1,0],[0,m.height-1],[m.width-1,m.height-1]])assert.equal(raw[(y*m.width+x)*4+3],0,name+' transparent corner');
 }
 const match=/^card-(clubs|diamonds|hearts|spades)-(2|3|4|5|6|7|8|9|10)\.png$/.exec(name);
 const pips=match?countSpadesPips(raw,m.width,m.height,match[1]):null;
 if(match)assert.equal(pips,Number(match[2]),name+' central pip count');
 return {name,bytes:data.length,blob:pin.blob,sha256:sha(data),width:m.width,height:m.height,transparent,maxAlpha,decodedBytes:raw.length,pips};
}
async function validate(root,source){
 const dir=await assertSpadesInventory(root,source);
 const records=[];let total=0,decoded=0;const hashes=new Set();
 for(const n of names){
  const r=await verifySpadesAsset(n,await readFile(resolve(dir,n)));
  assert.ok(!hashes.has(r.sha256),'duplicate PNG '+n);hashes.add(r.sha256);
  records.push(r);total+=r.bytes;decoded+=r.decodedBytes;
 }
 const checksums=records.map(r=>r.sha256+'  '+r.name+'\n').join('');
 assert.equal(sha(checksums),manifest.sha256ListSha256,'approved SHA-256 checksum list');
 assert.deepEqual({compressed:total,decoded},manifest.expectedTotals,'exact asset totals');
 assert.ok(total<=manifest.budgets.compressed&&decoded<=manifest.budgets.decoded,'SP-1 isolated artwork budgets');
 return {count:records.length,total,decoded,checksums,records};
}
export async function publishSpadesArt(root,out){
 const report=await validate(root,true);
 for(const r of report.records){
  const data=await readFile(resolve(root,rootPath,r.name));
  assert.equal(sha(data),r.sha256,r.name+' changed during publication');
  const target=resolve(out,rootPath,r.name);
  await mkdir(dirname(target),{recursive:true});await writeFile(target,data);
  assert.deepEqual(await readFile(target),data,r.name+' published bytes');
 }
 await assertSpadesInventory(out);return report;
}
export async function verifyPublishedSpadesArt(out){
 assert.deepEqual(await readFile(resolve(out,'core/spades-art.json')),manifestBytes,'published Spades manifest');
 return validate(out,false);
}
