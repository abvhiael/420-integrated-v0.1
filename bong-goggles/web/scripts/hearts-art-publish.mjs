import {readFile,mkdir,writeFile,readdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {HR_ART,HR_NAMES,HR_PREFIX} from '../core/hearts-art.js';
// Publish only integrity-pinned existing assets; game activation remains separate.
export async function publishHeartsArt(root,out){
 const source=resolve(root,HR_PREFIX.slice(1)),target=resolve(out,HR_PREFIX.slice(1));
 const files=(await readdir(source,{recursive:true})).filter(x=>x.endsWith('.png')).sort();
 assert.deepEqual(files,[...HR_NAMES].sort(),'Hearts PNG inventory');
 let total=0,decoded=0,logoBytes=0,logoDecoded=0;const verified=[];
 for(const name of HR_NAMES){
  const data=await readFile(resolve(source,name)),pin=HR_ART[name];
  assert.equal(data.length,pin.bytes,name);
  assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),pin.blob,name);
  const im=sharp(data,{failOn:'warning',limitInputPixels:4096*4096}),meta=await im.metadata();
  assert.equal(meta.format,'png',name);
  const raw=await im.ensureAlpha().raw().toBuffer();if(name==='hearts-logo.png'){assert.ok(meta.hasAlpha&&meta.width===1448&&meta.height===1086,'Hearts logo dimensions and alpha');logoBytes=data.length;logoDecoded=raw.length;}else{decoded+=raw.length;total+=data.length;}
  verified.push([name,data]);
 }
 assert.ok(total<=16*1024*1024,'Hearts source budget');
 assert.ok(logoBytes===2287435&&logoDecoded===1448*1086*4,'Hearts separately pinned logo budget');
 assert.ok(decoded<=256*1024*1024,'Hearts decoded budget');
 await mkdir(target,{recursive:true});
 for(const [name,data] of verified){await writeFile(resolve(target,name),data);assert.deepEqual(await readFile(resolve(target,name)),data);}
 assert.deepEqual((await readdir(target)).sort(),[...HR_NAMES].sort());
 return {published:true,total:total+logoBytes,decoded:decoded+logoDecoded,count:verified.length};
}
