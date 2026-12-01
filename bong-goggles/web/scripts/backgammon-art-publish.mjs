import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
export const prefix='assets/games/backgammon/';
const manifest=JSON.parse(await readFile(resolve(import.meta.dirname,'backgammon-art-manifest.json'),'utf8'));
export const runtimeAssets=manifest.assets.filter(a=>a.publication==='runtime');
export const paths=new Set(runtimeAssets.map(a=>prefix+a.name));
export const budget=runtimeAssets.reduce((sum,a)=>sum+a.bytes,0);
async function validate(data,item){
 assert.equal(data.length,item.bytes,item.name);
 assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),item.blob,item.name);
 const meta=await sharp(data,{failOn:'error'}).metadata();
 assert.equal(meta.format,'png',item.name);
 assert.ok(meta.width>0&&meta.height>0&&meta.width<=8192&&meta.height<=8192,item.name);
 assert.ok(data.length<=25*1024*1024,item.name);
 return meta;
}
export async function publishBackgammonArt(root,out){
 const dir=resolve(root,prefix),target=resolve(out,prefix);
 assert.deepEqual((await readdir(dir)).filter(n=>n.endsWith('.png')).sort(),manifest.assets.map(a=>a.name).sort());
 await mkdir(target,{recursive:true});
 for(const item of manifest.assets){
  const data=await readFile(resolve(dir,item.name));await validate(data,item);
  if(item.publication==='runtime')await writeFile(resolve(target,item.name),data);
 }
}
export async function verifyBackgammonArt(out){
 const dir=resolve(out,prefix);
 assert.deepEqual((await readdir(dir)).sort(),runtimeAssets.map(a=>a.name).sort());
 let bytes=0;for(const item of runtimeAssets){const data=await readFile(resolve(dir,item.name));await validate(data,item);bytes+=data.length;}
 assert.equal(bytes,budget);
 return bytes;
}
