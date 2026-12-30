import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir,cp} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import sharp from 'sharp';
import {FF_RUNTIME_ASSETS} from '../core/forty-fives-art.js';
const prefix='assets/games/45s/';
const blob=b=>createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex');
export async function publishFortyFivesArt(root,out){
 const manifest=JSON.parse(await readFile(resolve(root,prefix,'asset-manifest.json'),'utf8'));
 const approved=manifest.assets.filter(a=>a.role==='runtime');assert.deepEqual(approved.map(a=>a.path).sort(),[...FF_RUNTIME_ASSETS].sort());
 const published=[];
 for(const a of approved){const b=await readFile(resolve(root,prefix,a.path));assert.equal(b.length,a.bytes,a.path);assert.equal(blob(b),a.blob,a.path);if(a.sha256)assert.equal(createHash('sha256').update(b).digest('hex'),a.sha256,a.path);
  const m=await sharp(b,{failOn:'warning',limitInputPixels:4096*4096}).metadata();assert.equal(m.format,'png',a.path);if(a.path.startsWith('cards/')||a.path.startsWith('card-backs/'))assert.deepEqual([m.width,m.height],[250,350],a.path);
  if(a.path!=='wallpaper.png')assert.ok(m.hasAlpha,a.path);if(manifest.correctiveOverlay?.paths.includes(a.path)){assert.deepEqual([m.width,m.height],[a.width,a.height],a.path);const {data,info}=await sharp(b).ensureAlpha().raw().toBuffer({resolveWithObject:true});let min=255,max=0;for(let y=0;y<info.height;y++)for(let x=0;x<info.width;x++){const alpha=data[(y*info.width+x)*info.channels+info.channels-1];min=Math.min(min,alpha);max=Math.max(max,alpha);if(x===0||y===0||x===info.width-1||y===info.height-1)assert.equal(alpha,0,a.path+' edge');}assert.equal(min,0,a.path);assert.ok(max>0,a.path);}const dst=resolve(out,prefix,a.path);await mkdir(dirname(dst),{recursive:true});await writeFile(dst,b);
  published.push({path:a.path,bytes:b.length,sha256:createHash('sha256').update(b).digest('hex'),width:m.width,height:m.height,alpha:!!m.hasAlpha});}
 await writeFile(resolve(out,prefix,'asset-manifest.json'),JSON.stringify({schemaVersion:1,assets:published},null,2)+'\n');
 const preview=resolve(out,'games/45s/artwork/index.html');await mkdir(dirname(preview),{recursive:true});await cp(resolve(root,'core/forty-fives-artwork-preview.html'),preview);return published;
}
