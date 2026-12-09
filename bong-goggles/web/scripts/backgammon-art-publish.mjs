import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
export const prefix='assets/games/backgammon/';
export const manifest=JSON.parse(await readFile(resolve(import.meta.dirname,'backgammon-art-manifest.json'),'utf8'));
export const runtimeAssets=manifest.assets.filter(a=>a.publication==='runtime');
export const paths=new Set(runtimeAssets.map(a=>prefix+a.name));
export const budget=manifest.runtimeByteBudget;
export function validateInventory(m){
 assert.equal(m.canonicalCount,m.assets.length);
 assert.equal(m.inventoryStatus,'owner-approved');
 const names=new Set(),blobs=new Set();
 for(const a of m.assets){
  assert.match(a.name,/^(?:backgammon|bonggoggles-backgammon)-[a-z0-9]+(?:-[a-z0-9]+)*\.png$/);
  assert.ok(!names.has(a.name),'duplicate filename '+a.name);names.add(a.name);
  assert.match(a.blob,/^[a-f0-9]{40}$/);
  assert.ok(!blobs.has(a.blob),'duplicate original content '+a.name);blobs.add(a.blob);
  assert.ok(Number.isSafeInteger(a.bytes)&&a.bytes>0&&a.bytes<=25*1024*1024,a.name);
  assert.ok(['runtime','reference-only'].includes(a.publication));
  assert.ok(['allow-opaque','inspect-transparency'].includes(a.alphaPolicy));
 }
 assert.equal(m.assets.filter(a=>a.publication==='runtime').reduce((s,a)=>s+a.bytes,0),m.runtimeByteBudget);
 assert.equal(m.assets.find(a=>a.name==='bonggoggles-backgammon-wallpaper.png')?.publication,'runtime');
 assert.equal(m.assets.find(a=>a.name==='backgammon-logo-sheet-alternate.png')?.publication,'reference-only');
}
validateInventory(manifest);
export async function inspectAsset(data,item){
 assert.equal(data.length,item.bytes,item.name);
 assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),item.blob,item.name);
 const image=sharp(data,{failOn:'warning',limitInputPixels:8192*8192});
 const meta=await image.metadata();
 assert.equal(meta.format,'png',item.name);
 assert.ok(meta.width>0&&meta.height>0&&meta.width<=8192&&meta.height<=8192,item.name);
 const {data:pixels,info}=await image.toColourspace('srgb').ensureAlpha().raw().toBuffer({resolveWithObject:true});
 assert.equal(info.width,meta.width);assert.equal(info.height,meta.height);assert.equal(info.channels,4);
 let transparent=0,partial=0,opaque=0;
 for(let i=3;i<pixels.length;i+=4){
  const a=pixels[i];if(a===0){transparent++;pixels[i-3]=0;pixels[i-2]=0;pixels[i-1]=0;}else if(a===255)opaque++;else partial++;
 }
 assert.ok(opaque+partial>0,'fully invisible artwork '+item.name);
 assert.equal(transparent+partial+opaque,meta.width*meta.height);
 if(!meta.hasAlpha)assert.equal(transparent+partial,0,item.name);
 // Report actual alpha rather than manufacturing transparent edges in owner-approved originals.
 const pixelHash=createHash('sha256').update(info.width+'x'+info.height+':RGBA:').update(pixels).digest('hex');
 return {name:item.name,width:info.width,height:info.height,hasAlpha:Boolean(meta.hasAlpha),transparent,partial,opaque,alphaPolicy:item.alphaPolicy,alphaStatus:transparent+partial>0?'transparent':'opaque',sha256:createHash('sha256').update(data).digest('hex'),pixelHash,bytes:data.length,publication:item.publication};
}
export async function auditInventory(root){
 const dir=resolve(root,prefix);
 assert.deepEqual((await readdir(dir)).filter(n=>n.endsWith('.png')).sort(),manifest.assets.map(a=>a.name).sort());
 const records=[],seen=new Map(),duplicates=[];
 for(const item of manifest.assets){
  const record=await inspectAsset(await readFile(resolve(dir,item.name)),item);
  if(seen.has(record.pixelHash))duplicates.push([seen.get(record.pixelHash),item.name]);else seen.set(record.pixelHash,item.name);
  records.push(record);
 }
 return {count:records.length,runtimeBytes:budget,records,duplicates};
}
export async function publishBackgammonArt(root,out){
 const dir=resolve(root,prefix),target=resolve(out,prefix);
 await auditInventory(root);
 await mkdir(target,{recursive:true});
 for(const item of runtimeAssets)await writeFile(resolve(target,item.name),await readFile(resolve(dir,item.name)));
}
export async function verifyBackgammonArt(out){
 const dir=resolve(out,prefix);
 assert.deepEqual((await readdir(dir)).sort(),runtimeAssets.map(a=>a.name).sort());
 let bytes=0;for(const item of runtimeAssets){const data=await readFile(resolve(dir,item.name));await inspectAsset(data,item);bytes+=data.length;}
 assert.equal(bytes,budget);
 return bytes;
}
