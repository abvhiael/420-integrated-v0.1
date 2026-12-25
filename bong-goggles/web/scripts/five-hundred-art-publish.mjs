import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {FH_ART_NAMES} from '../core/five-hundred-art.js';
const manifest=JSON.parse(await readFile(new URL('../core/five-hundred-art.json',import.meta.url),'utf8'));
const prefix=manifest.root+'/';
export const fhArtPaths=new Set(FH_ART_NAMES.map(n=>prefix+n));
const hash=(algorithm,b)=>createHash(algorithm).update(b).digest('hex');
const blob=b=>createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex');
async function walk(root,relative=''){
 const result=[];
 for(const e of await readdir(resolve(root,relative),{withFileTypes:true})){
  const p=relative?relative+'/'+e.name:e.name;
  if(e.isDirectory())result.push(...await walk(root,p));
  else {assert.ok(e.isFile(),'Non-regular 500 asset: '+p);result.push(p);}
 }
 return result.sort();
}
async function verified(name,data){
 const pin=manifest.assets[name];
 assert.ok(pin&&data.length===pin.bytes&&blob(data)===pin.blob,'Changed 500 asset: '+name);
 const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});
 const m=await image.metadata();
 assert.ok(m.format==='png'&&m.width>0&&m.height>0&&m.width<=4096&&m.height<=4096,'Invalid 500 PNG: '+name);
 const stats=await image.stats();
 if(name.startsWith('cards/')){
  assert.deepEqual([m.width,m.height],manifest.cardDimensions,'Card dimensions: '+name);
  assert.ok(m.hasAlpha&&stats.channels.at(-1).min===0&&stats.channels.at(-1).max===255,'Card transparency: '+name);
 }else if(name!=='500-wallpaper.png'){
  assert.ok(m.hasAlpha&&stats.channels.at(-1).min===0&&stats.channels.at(-1).max===255,'UI transparency: '+name);
 }
 return {name,bytes:data.length,width:m.width,height:m.height,alpha:!!m.hasAlpha,sha256:hash('sha256',data),blob:pin.blob,runtime:pin.runtime};
}
export async function inventoryFiveHundred(root){
 assert.equal(Object.keys(manifest.assets).length,148);
 assert.equal(Object.keys(manifest.assets).filter(n=>n.startsWith('cards/')).length,56);
 assert.deepEqual([...FH_ART_NAMES].sort(),Object.keys(manifest.assets).filter(n=>manifest.assets[n].runtime).sort());
 assert.equal(FH_ART_NAMES.length,manifest.runtimeCount);
 const source=resolve(root,manifest.root);
 assert.deepEqual(await walk(source),[...Object.keys(manifest.assets),...manifest.ignoredNonArtwork].sort(),'500 source inventory');
 const inventory=[];
 for(const name of Object.keys(manifest.assets))inventory.push(await verified(name,await readFile(resolve(source,name))));
 assert.equal(inventory.filter(x=>x.runtime).reduce((n,x)=>n+x.bytes,0),manifest.runtimeBytes);
 return inventory;
}
export async function publishFiveHundredArt(root,out){
 const inventory=await inventoryFiveHundred(root);
 for(const x of inventory.filter(x=>x.runtime)){
  const target=resolve(out,prefix+x.name);await mkdir(dirname(target),{recursive:true});
  await writeFile(target,await readFile(resolve(root,prefix+x.name)));
 }
 return inventory;
}
export async function verifyPublishedFiveHundredArt(sourceRoot,out){
 const inventory=await inventoryFiveHundred(sourceRoot);
 const publicFiles=await walk(resolve(out,manifest.root));
 assert.deepEqual(publicFiles,[...FH_ART_NAMES].sort(),'500 publication allowlist');
 for(const x of inventory.filter(x=>x.runtime)){
  const actual=await readFile(resolve(out,prefix+x.name));
  assert.equal(hash('sha256',actual),x.sha256,'500 published checksum: '+x.name);
 }
 return {count:manifest.runtimeCount,total:manifest.runtimeBytes,inventory};
}
