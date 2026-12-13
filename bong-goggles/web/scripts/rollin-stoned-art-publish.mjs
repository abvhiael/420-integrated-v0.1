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
 if(/^(dice\/(face|held|tilted|ui-face)-[1-6]\.png|logos\/rollin-stoned-(logo|classic|double|triple|deluxe)\.png)$/.test(name))assert.ok(m.hasAlpha&&transparent>0,name+' missing actual transparency');
 return {name,width:m.width,height:m.height,hasAlpha:!!m.hasAlpha,transparent,translucent,opaque};
}
export async function auditRsArt(root){
 const dir=resolve(root,RS_PREFIX),placeholders=['decor/a','dice/a','effects/a','logos/a','textures/a','ui/a'];
 assert.deepEqual(await walk(dir),[...Object.keys(RS_ART),...placeholders].sort());
 assert.deepEqual([...RS_PUBLISHED,...RS_SOURCE_ONLY].sort(),Object.keys(RS_ART).sort());
 const report=[];let total=0;
 for(const [name,pin] of Object.entries(RS_ART)){const data=await readFile(resolve(dir,name));assert.equal(data.length,pin.bytes,name);assert.equal(blob(data),pin.blob,name);report.push({...await inspectRsPng(data,name),bytes:data.length,blob:pin.blob,published:RS_PUBLISHED.includes(name)});total+=data.length;}
 for(const name of placeholders)assert.equal(blob(await readFile(resolve(dir,name))),'8b137891791fe96927ad78e64b0aad7bded08bdc');
 assert.equal(total,RS_SOURCE_BYTES);return {count:report.length,sourceBytes:total,publishedCount:RS_PUBLISHED.length,publishedBudget:RS_ART_BUDGET,assets:report};
}
export async function publishRsArt(root,out){await auditRsArt(root);for(const name of RS_PUBLISHED){const target=resolve(out,RS_PREFIX,name);await mkdir(dirname(target),{recursive:true});await writeFile(target,await readFile(resolve(root,RS_PREFIX,name)));}}
export async function verifyPublishedRsArt(root,out){const dir=resolve(out,RS_PREFIX);assert.deepEqual(await walk(dir),[...RS_PUBLISHED].sort());let bytes=0;for(const name of RS_PUBLISHED){const data=await readFile(resolve(dir,name));assert.equal(blob(data),RS_ART[name].blob,name);assert.equal(data.length,RS_ART[name].bytes,name);bytes+=data.length;}assert.equal(bytes,RS_ART_BUDGET);return bytes;}
