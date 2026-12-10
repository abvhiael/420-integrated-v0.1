import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {EU_ART_PREFIX,EU_ART,EU_ART_BYTES} from '../core/euchre-art.js';
export const euArtPaths=new Set(Object.keys(EU_ART).map(n=>EU_ART_PREFIX+n));
export const euArtBudget=7*1024*1024;
async function inventory(dir,base=''){
 const result=[];
 for(const entry of await readdir(dir,{withFileTypes:true})){
  const name=base+entry.name;
  if(entry.isDirectory())result.push(...await inventory(resolve(dir,entry.name),name+'/'));
  else if(entry.isFile()&&/\.png$/i.test(name))result.push(name);
 }
 return result.sort();
}
export async function verifyEuchreArt(root){
 const dir=resolve(root,EU_ART_PREFIX);
 assert.deepEqual(await inventory(dir),Object.keys(EU_ART).sort());
 let total=0;
 for(const [name,pin] of Object.entries(EU_ART)){
  const data=await readFile(resolve(dir,name));
  assert.equal(data.length,pin.bytes,name);
  assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),pin.blob,name);
  const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});
  const meta=await image.metadata();
  assert.ok(meta.format==='png'&&meta.width>0&&meta.height>0&&meta.width<=4096&&meta.height<=4096,name);
  const stats=await image.stats();
  if(meta.hasAlpha)assert.ok(stats.channels[stats.channels.length-1].max>0,name+' is fully transparent');
  total+=data.length;
 }
 assert.equal(total,EU_ART_BYTES);
 assert.ok(total<=euArtBudget,'Euchre artwork budget');
 return total;
}
export async function publishEuchreArt(root,out){
 await verifyEuchreArt(root);
 for(const name of Object.keys(EU_ART)){
  const target=resolve(out,EU_ART_PREFIX,name);
  await mkdir(dirname(target),{recursive:true});
  await writeFile(target,await readFile(resolve(root,EU_ART_PREFIX,name)));
 }
}
