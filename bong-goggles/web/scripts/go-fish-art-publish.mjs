import {readFile,mkdir,writeFile,readdir} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {GF_ART,GF_NAMES,GF_PREFIX} from '../core/go-fish-art.js';
export async function publishGoFishArt(root,out){
 const source=resolve(root,GF_PREFIX);const files=(await readdir(source)).filter(x=>x.endsWith('.png')).sort();assert.deepEqual(files,[...GF_NAMES].sort());let total=0,decoded=0;
 for(const name of GF_NAMES){const data=await readFile(resolve(source,name)),pin=GF_ART[name];assert.equal(data.length,pin.bytes,name);assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),pin.blob,name);const img=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});const meta=await img.metadata();assert.equal(meta.format,'png',name);assert.ok(meta.width&&meta.height);const raw=await img.ensureAlpha().raw().toBuffer();decoded+=raw.length;total+=data.length;const target=resolve(out,GF_PREFIX,name);await mkdir(dirname(target),{recursive:true});await writeFile(target,data);}
 assert.ok(total<=6000000&&decoded<=16777216,'Go Fish artwork budget');return {total,decoded,count:GF_NAMES.length};
}
