import assert from 'node:assert/strict';
import {readFile,readdir,mkdir,writeFile,lstat} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import sharp from 'sharp';
import {PT_ART_NAMES,PT_ART_ROOT,PT_DENOMINATIONS,potopolyDeed,potopolyDeckCard,potopolyDeckBack,potopolyMoney} from '../core/potopoly-art.js';
export const manifest=JSON.parse(await readFile(new URL('./potopoly-art-manifest.json',import.meta.url),'utf8'));
const prefix=manifest.root+'/';
export const ptArtPaths=new Set(PT_ART_NAMES.map(n=>prefix+n));
const sha256=b=>createHash('sha256').update(b).digest('hex');
const blob=b=>createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex');
async function walk(root,relative=''){
 const list=[];
 for(const e of await readdir(resolve(root,relative),{withFileTypes:true})){
  const p=relative?relative+'/'+e.name:e.name;
  if(e.isDirectory())list.push(...await walk(root,p));
  else{assert.ok(e.isFile(),'Non-regular Potopoly file: '+p);list.push(p);}
 }
 return list.sort();
}
export function validatePotopolyManifest(){
 assert.equal(manifest.schema,1);assert.equal(manifest.root,'assets/games/potopoly');
 assert.equal(PT_ART_ROOT,'/'+prefix);
 const names=Object.keys(manifest.assets);
 assert.equal(names.length,187);
 assert.equal(new Set(names).size,names.length);
 assert.equal(new Set(PT_ART_NAMES).size,PT_ART_NAMES.length);
 assert.deepEqual(PT_ART_NAMES.slice().sort(),names.filter(n=>manifest.assets[n].runtime).sort());
 assert.deepEqual(manifest.sourceOnly.slice().sort(),names.filter(n=>!manifest.assets[n].runtime).sort());
 assert.equal(PT_ART_NAMES.length,manifest.runtimeCount);
 assert.equal(names.reduce((s,n)=>s+manifest.assets[n].bytes,0),manifest.sourceBytes);
 assert.equal(PT_ART_NAMES.reduce((s,n)=>s+manifest.assets[n].bytes,0),manifest.runtimeBytes);
 assert.ok(manifest.sourceBytes<=128*1024*1024,'PT-01 independent source artwork budget');
 assert.deepEqual(PT_DENOMINATIONS,manifest.denominations);
 assert.deepEqual(manifest.deedDimensions,[300,400]);
 for(const n of names){assert.match(n,/^(?:[a-z0-9-]+\/)*[a-z0-9-]+\.png$/);const p=manifest.assets[n];assert.match(p.blob,/^[a-f0-9]{40}$/);assert.ok(Number.isSafeInteger(p.bytes)&&p.bytes>0&&p.bytes<=25*1024*1024,n);}
 const groups={'tokens/':16,'cards/good-karma/':33,'cards/high-risk/':33,'cards/property-deeds/':29,'currency/':6,'buildings/':2,'characters/':11,'dice/':2,'markers/':6,'ui/buttons/':16,'ui/decorations/':15,'ui/icons/':10,'ui/play-aids/':5};
 for(const [p,count] of Object.entries(groups))assert.equal(names.filter(n=>n.startsWith(p)).length,count,p);
 assert.deepEqual(names.filter(n=>!n.includes('/')).sort(),['potopoly-little-critters-board.png','potopoly-logo.png','potopoly-wallpaper.png']);
 assert.equal(new Set(Array.from({length:29},(_,i)=>potopolyDeed(i+1))).size,29);
 for(const deck of ['good-karma','high-risk']){
  assert.equal(new Set(Array.from({length:32},(_,i)=>potopolyDeckCard(deck,i+1))).size,32);
  assert.ok(potopolyDeckBack(deck));
 }
 for(const value of PT_DENOMINATIONS)assert.ok(potopolyMoney(value));
}
async function verified(name,data){
 const p=manifest.assets[name];assert.ok(p,'Unlisted asset '+name);
 assert.equal(data.length,p.bytes,'Changed asset length: '+name);
 assert.equal(blob(data),p.blob,'Changed/unreplaced asset: '+name);
 const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});
 const m=await image.metadata();
 assert.ok(m.format==='png'&&m.width>0&&m.height>0&&m.width<=4096&&m.height<=4096&&(!m.pages||m.pages===1),'Malformed Potopoly PNG: '+name);
 const stats=await image.stats();
 assert.ok(stats.channels.slice(0,Math.min(3,stats.channels.length)).some(c=>c.max>c.min),'Blank art: '+name);
 const alpha=stats.channels.at(-1);
 const isDeed=name.startsWith('cards/property-deeds/');
 const needsAlpha=isDeed||name.startsWith('tokens/')||name==='potopoly-logo.png';
 if(needsAlpha)assert.ok(m.hasAlpha&&alpha.min===0&&alpha.max===255,'Missing meaningful transparency: '+name);
 let opaqueBounds=null;
 if(needsAlpha){
  const {data:rgba,info}=await image.ensureAlpha().raw().toBuffer({resolveWithObject:true});
  assert.equal(info.channels,4);
  let left=info.width,top=info.height,right=-1,bottom=-1;
  for(let y=0;y<info.height;y++)for(let x=0;x<info.width;x++)if(rgba[(y*info.width+x)*4+3]>=128){
   left=Math.min(left,x);right=Math.max(right,x);top=Math.min(top,y);bottom=Math.max(bottom,y);
  }
  assert.ok(right>=left&&bottom>=top,'No visible foreground: '+name);
  opaqueBounds={left,top,right,bottom};
  if(name.startsWith('tokens/')){
   assert.deepEqual([m.width,m.height],[512,512],'Player token canvas: '+name);
   assert.ok(left>=2&&top>=2&&right<=m.width-3&&bottom<=m.height-3,'Player token visible foreground clips canvas: '+name);
  }
 }
 if(isDeed){
  assert.deepEqual([m.width,m.height],manifest.deedDimensions,'Corrected deed dimensions: '+name);
  const {data:rgba,info}=await image.ensureAlpha().raw().toBuffer({resolveWithObject:true});
  assert.equal(info.channels,4);
  for(let y=0;y<info.height;y++)for(let x=0;x<info.width;x++){
   if(x<5||y<5||x>=info.width-5||y>=info.height-5)assert.equal(rgba[(y*info.width+x)*4+3],0,'Deed transparent safety margin: '+name);
  }
 }
 return {name,bytes:data.length,blob:p.blob,sha256:sha256(data),width:m.width,height:m.height,alpha:!!m.hasAlpha,opaqueBounds,runtime:p.runtime};
}
export async function inventoryPotopoly(root){
 validatePotopolyManifest();
 const source=resolve(root,manifest.root);
 assert.ok((await lstat(source)).isDirectory(),'Potopoly source root');
 const names=Object.keys(manifest.assets);
 assert.deepEqual(await walk(source),[...names,...manifest.ignoredNonArtwork].sort(),'Potopoly inventory differs');
 for(const n of manifest.ignoredNonArtwork)assert.deepEqual(await readFile(resolve(source,n)),Buffer.from('\n'),'Nonart placeholder '+n);
 const entries=[];
 for(const n of names)entries.push(await verified(n,await readFile(resolve(source,n))));
 return entries;
}
export async function publishPotopolyArt(root,out){
 assert.notEqual(resolve(root),resolve(out),'Publication must not overwrite sources');
 const inventory=await inventoryPotopoly(root);
 for(const x of inventory.filter(x=>x.runtime)){
  const source=await readFile(resolve(root,prefix+x.name));
  assert.equal(sha256(source),x.sha256,'Asset changed during publication: '+x.name);
  const target=resolve(out,prefix+x.name);
  await mkdir(dirname(target),{recursive:true});await writeFile(target,source);
 }
 return inventory;
}
export async function verifyPublishedPotopolyArt(root,out){
 const inventory=await inventoryPotopoly(root);
 assert.deepEqual(await walk(resolve(out,manifest.root)),PT_ART_NAMES.slice().sort(),'Potopoly published allowlist');
 for(const x of inventory.filter(x=>x.runtime)){
  const published=await readFile(resolve(out,prefix+x.name));
  assert.equal(sha256(published),x.sha256,'Potopoly published checksum '+x.name);
 }
 return {count:manifest.runtimeCount,total:manifest.runtimeBytes,inventory};
}
