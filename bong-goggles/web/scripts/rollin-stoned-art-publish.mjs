import assert from 'node:assert/strict';
import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import sharp from 'sharp';
import {RS_PREFIX,RS_ART,RS_PUBLISHED,RS_SOURCE_ONLY,RS_SOURCE_BYTES,RS_ART_BUDGET} from '../core/rollin-stoned-art.js';
export const rsArtPaths=new Set(RS_PUBLISHED.map(n=>RS_PREFIX+n));
async function walk(dir,base=''){const names=[];for(const e of await readdir(dir,{withFileTypes:true})){const n=base+e.name;if(e.isDirectory())names.push(...await walk(resolve(dir,e.name),n+'/'));else if(e.isFile())names.push(n);else throw Error('Unsupported artwork entry '+n);}return names.sort();}
const blob=data=>createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex');
export async function inspectRsPng(data,name){
 const image=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});const m=await image.metadata();
 assert.ok(m.format==='png'&&m.width>0&&m.height>0&&m.width<=4096&&m.height<=4096,name+' dimensions');
 const {data:rgba,info}=await image.toColourspace('srgb').ensureAlpha().raw().toBuffer({resolveWithObject:true});
 assert.equal(info.channels,4,name);assert.equal(rgba.length,m.width*m.height*4,name);
 let transparent=0,translucent=0,opaque=0;for(let i=3;i<rgba.length;i+=4){if(rgba[i]===0)transparent++;else if(rgba[i]===255)opaque++;else translucent++;}
 assert.ok(opaque+translucent>0,name+' invisible image');
 return {name,width:m.width,height:m.height,hasAlpha:!!m.hasAlpha,transparent,translucent,opaque};
}
export async function auditRsArt(root){
 const dir=resolve(root,RS_PREFIX),placeholders=['decor/a','dice/a','effects/a','logos/a','textures/a','ui/a'];
 assert.deepEqual(await walk(dir),[...Object.keys(RS_ART),...placeholders].sort());
 assert.deepEqual([...RS_PUBLISHED,...RS_SOURCE_ONLY].sort(),Object.keys(RS_ART).sort());
 const report=[];let total=0;const failures=[];
 for(const [name,pin] of Object.entries(RS_ART)){const data=await readFile(resolve(dir,name));assert.equal(data.length,pin.bytes,name);assert.equal(blob(data),pin.blob,name);try{const pixels=await inspectRsPng(data,name);report.push({...pixels,bytes:data.length,blob:pin.blob,published:RS_PUBLISHED.includes(name),requiresTransparency:requiresTransparency(name),needsCorrection:requiresTransparency(name)&&pixels.transparent===0});}catch(e){failures.push({name,error:e.message});}total+=data.length;}
 for(const name of placeholders)assert.equal(blob(await readFile(resolve(dir,name))),'8b137891791fe96927ad78e64b0aad7bded08bdc');
 assert.equal(total,RS_SOURCE_BYTES);assert.deepEqual(failures,[],'Full inventory decode failures');return {count:report.length,sourceBytes:total,publishedCount:RS_PUBLISHED.length,publishedBudget:RS_ART_BUDGET,transparencyDefects:report.filter(x=>x.needsCorrection).map(x=>x.name),assets:report};
}

// These are independent foreground sprites; backgrounds and panels may legitimately be opaque.
export function requiresTransparency(name){return /^(dice\/(face|held|tilted|ui-face)-[1-6]\.png|logos\/rollin-stoned-(logo|classic|double|triple|deluxe)\.png)$/.test(name);}
// Remove only border-connected, near-uniform background pixels, never interior pips.
// Fail closed on ambiguous corners rather than manufacture an empty transparent border.
export async function correctRsSprite(data,name){
 const before=await inspectRsPng(data,name);
 if(!requiresTransparency(name)||before.transparent>0)return data;
 const {data:rgba,info}=await sharp(data).toColourspace('srgb').ensureAlpha().raw().toBuffer({resolveWithObject:true});
 const {width:w,height:h}=info;
 const corners=[0,w-1,(h-1)*w,w*h-1].map(i=>Array.from(rgba.subarray(i*4,i*4+3)));
 const distance=(i,c)=>Math.max(...c.map((v,j)=>Math.abs(rgba[i*4+j]-v)));
 const similar=(a,b)=>Math.max(...a.map((v,j)=>Math.abs(v-b[j])))<=32;
 const candidates=corners.filter(c=>corners.filter(d=>similar(c,d)).length>=3);
 // When extraction already has a soft alpha matte, preserve it and clear only negligible alpha.
 let removed=0;
 if(before.translucent>0){for(let i=0;i<w*h;i++)if(rgba[i*4+3]<=12){rgba.fill(0,i*4,i*4+4);removed++;}}
 if(!removed){
  assert.ok(candidates.length,name+' ambiguous background requires artwork review');
  const visited=new Uint8Array(w*h),queue=new Int32Array(w*h);let end=0;
  const add=i=>{if(i<0||visited[i]||!candidates.some(c=>distance(i,c)<=32))return;visited[i]=1;queue[end++]=i;};
  for(let x=0;x<w;x++){add(x);add((h-1)*w+x);}for(let y=0;y<h;y++){add(y*w);add(y*w+w-1);}
  for(let k=0;k<end;k++){const i=queue[k],x=i%w,y=Math.floor(i/w);if(x>0)add(i-1);if(x<w-1)add(i+1);if(y>0)add(i-w);if(y<h-1)add(i+w);}
  for(let k=0;k<end;k++){const i=queue[k];rgba.fill(0,i*4,i*4+4);}removed=end;
 }
 assert.ok(removed>0&&removed<w*h*.85,name+' unsafe background extraction');
 const output=await sharp(rgba,{raw:{width:w,height:h,channels:4}}).png({compressionLevel:9}).toBuffer();
 const after=await inspectRsPng(output,name);assert.ok(after.transparent>0&&after.opaque+after.translucent>0,name+' invalid corrected sprite');
 return output;
}
export async function publishRsArt(root,out){
 await auditRsArt(root);let bytes=0;
 for(const name of RS_PUBLISHED){const source=await readFile(resolve(root,RS_PREFIX,name));const data=await correctRsSprite(source,name);const target=resolve(out,RS_PREFIX,name);await mkdir(dirname(target),{recursive:true});await writeFile(target,data);bytes+=data.length;}
 assert.ok(bytes<=RS_ART_BUDGET,'RS-2 independent runtime budget exceeded');
}
export async function verifyPublishedRsArt(root,out){
 const dir=resolve(out,RS_PREFIX);assert.deepEqual(await walk(dir),[...RS_PUBLISHED].sort());let bytes=0;
 for(const name of RS_PUBLISHED){const source=await readFile(resolve(root,RS_PREFIX,name));assert.equal(blob(source),RS_ART[name].blob,name);const data=await readFile(resolve(dir,name));const expected=await correctRsSprite(source,name);assert.deepEqual(data,expected,name+' not reproducible');const p=await inspectRsPng(data,name);if(requiresTransparency(name))assert.ok(p.transparent>0,name+' runtime transparency');bytes+=data.length;}
 assert.ok(bytes<=RS_ART_BUDGET,'RS-2 independent runtime budget exceeded');return bytes;
}
export async function auditPublishedRsArt(root,out){
 const bytes=await verifyPublishedRsArt(root,out),assets=[];
 for(const name of RS_PUBLISHED){const data=await readFile(resolve(out,RS_PREFIX,name));assets.push({...await inspectRsPng(data,name),bytes:data.length,sha256:createHash('sha256').update(data).digest('hex'),sourceBlob:RS_ART[name].blob,corrected:blob(data)!==RS_ART[name].blob});}
 return {bytes,budget:RS_ART_BUDGET,assets};
}
