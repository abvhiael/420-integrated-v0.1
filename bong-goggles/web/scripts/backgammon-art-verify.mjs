import {readFile,readdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
const root=resolve(import.meta.dirname,'../assets/games/backgammon');
const {assets}=JSON.parse(await readFile(resolve(import.meta.dirname,'backgammon-art-manifest.json'),'utf8'));
assert.deepEqual((await readdir(root)).filter(x=>x.endsWith('.png')).sort(),assets.map(x=>x.name).sort());
for(const item of assets){
 const data=await readFile(resolve(root,item.name));
 assert.equal(data.length,item.bytes,item.name);
 assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),item.blob,item.name);
 const image=sharp(data,{failOn:'error'});
 const m=await image.metadata();
 assert.equal(m.format,'png');assert.ok(m.width>0&&m.height>0,item.name);
 await image.raw().toBuffer();
}
console.log('Verified original PNG inventory:',assets.length);
