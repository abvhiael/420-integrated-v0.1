import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import sharp from 'sharp';
import assert from 'node:assert/strict';
import {CE_ART_PREFIX,CE_ART,CE_ART_BYTES} from '../core/crazy-eights-art.js';
export const ceArtPaths=new Set(Object.keys(CE_ART).map(n=>CE_ART_PREFIX+n));
async function inventory(dir,base=''){
 const result=[];
 for(const entry of await readdir(dir,{withFileTypes:true})){
  const name=base+entry.name;
  if(entry.isDirectory())result.push(...await inventory(resolve(dir,entry.name),name+'/'));
  else if(entry.isFile()&&/\.png$/i.test(name))result.push(name);
 }
 return result.sort();
}
async function verify(root){
 const dir=resolve(root,CE_ART_PREFIX);
 // The separately pinned catalogue logo does not alter the gameplay asset contract.
 assert.deepEqual((await inventory(dir)).filter(n=>n!=='logos/crazy-eights-logo.png'),Object.keys(CE_ART).sort());
 let total=0;
 for(const [name,pin] of Object.entries(CE_ART)){
  const data=await readFile(resolve(dir,name));
  assert.equal(data.length,pin.bytes,name);
  assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),pin.blob,name);
  const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});
  const meta=await image.metadata();
  assert.ok(meta.format==='png'&&meta.width>0&&meta.height>0&&meta.width<=4096&&meta.height<=4096,name);
  await image.stats();
  total+=data.length;
 }
 assert.equal(total,CE_ART_BYTES);
 return total;
}
export async function publishCrazyEightsArt(root,out){
 await verify(root);
 for(const name of Object.keys(CE_ART)){
  const target=resolve(out,CE_ART_PREFIX,name);
  await mkdir(dirname(target),{recursive:true});
  await writeFile(target,await readFile(resolve(root,CE_ART_PREFIX,name)));
 }
}
export const verifyCrazyEightsArt=verify;
