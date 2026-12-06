import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';

export const prefix='assets/games/dominoes/';
export const budget=2124771;
export const sourceDigest='c02984dc22688278a79f546ff3f9bc4282ceac80de3398d974efa898f9eafec7';
const names=['bonggoggles-dominoes-wallpaper.png','dominoes-app-icon.png',...[
 ['app-icon','leaf-gold leaf-green single-tile tiles'],
 ['button','draw pass play'],
 ['icon','crown dominoes exit help leaf lobby rematch settings stats tile trophy'],
 ['logo','compact ornate primary white'],
 ['panel','player score'],
 ['reference','avatars branding game-elements'],
 ['state','last-move playable selected'],
 ['tile-back','botanical classic ornate wood']
].flatMap(([kind,items])=>items.split(' ').map(n=>'dominoes-'+kind+'-'+n+'.png')),
...('bearded-beanie sunglasses-woman striped-beanie blonde-woman wide-brim-elder leaf-face-woman olive-beanie redhead silver-beard black-beanie-woman curly-haired-woman rocker green-haired-woman silver-haired-woman bearded-cap'.split(' ').map((n,i)=>'dominoes-avatar-'+String(i+1).padStart(2,'0')+'-'+n+'.png')),
'dominoes-tile-rack.png','dominoes-title-lockup.png','dominoes-wordmark.png'];
export const tileNames=Object.freeze(Array.from({length:7},(_,a)=>Array.from({length:7-a},(_,b)=>'dominoes-tile-'+a+'-'+(a+b)+'.png')).flat());
export const sourceNames=Object.freeze([...names,...tileNames].sort());
export const runtimeNames=Object.freeze(sourceNames.filter(n=>!n.startsWith('dominoes-reference-')));
export const paths=new Set(runtimeNames.map(n=>prefix+n));
assert.equal(sourceNames.length,82);
assert.equal(new Set(sourceNames).size,82);
assert.equal(runtimeNames.length,79);
const sha=b=>createHash('sha256').update(b).digest('hex');
const patterns=[[],[4],[0,8],[0,4,8],[0,2,6,8],[0,2,4,6,8],[0,2,3,5,6,8]];

// Count dark pixels at the nine canonical positions and reject dark pixels
// anywhere else in each interior face. Validate both halves independently.
export function validatePips(pixels,width,height,name){
 const match=/^dominoes-tile-([0-6])-([0-6])\.png$/.exec(name);
 assert.ok(match&&Number(match[1])<=Number(match[2]),'Invalid tile identity '+name);
 assert.equal(width,128);assert.equal(height,256);
 assert.equal(pixels.length,width*height*4);
 for(let half=0;half<2;half++){
  const expected=new Set(patterns[Number(match[half+1])]);
  const ys=half?[149,181,213]:[27,59,91],xs=[30,64,98],counts=Array(9).fill(0);
  let stray=0;
  for(let y=half?140:18;y<=(half?235:114);y++)for(let x=20;x<=108;x++){
   const i=(y*width+x)*4;
   if(pixels[i+3]<241||Math.max(pixels[i],pixels[i+1],pixels[i+2])>=80)continue;
   let spot=-1;
   for(let row=0;row<3;row++)for(let col=0;col<3;col++)if(Math.abs(x-xs[col])<=9&&Math.abs(y-ys[row])<=9)spot=row*3+col;
   if(spot<0)stray++;else counts[spot]++;
  }
  assert.equal(stray,0,name+' stray face marks');
  counts.forEach((n,i)=>assert.ok(expected.has(i)?n>=175&&n<=210:n===0,name+' half '+half+' pip '+i+' count '+n));
 }
}
async function inspect(data,name){
 const image=sharp(data,{failOn:'warning',limitInputPixels:8192*8192});
 const meta=await image.metadata();
 assert.equal(meta.format,'png',name);
 assert.ok(meta.width>0&&meta.height>0&&meta.width<=8192&&meta.height<=8192,name);
 const {data:pixels,info}=await image.toColourspace('srgb').ensureAlpha().raw().toBuffer({resolveWithObject:true});
 assert.equal(info.channels,4);
 assert.ok(pixels.some((a,i)=>i%4===3&&a>0),name+' invisible');
 if(tileNames.includes(name))validatePips(pixels,info.width,info.height,name);
 return {name,bytes:data.length,sha256:sha(data),blob:createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),width:info.width,height:info.height,publication:runtimeNames.includes(name)?'runtime':'reference-only'};
}
export async function auditInventory(root){
 const dir=resolve(root,prefix);
 // Non-art repository markers are never published. Reject all unexpected PNGs.
 assert.deepEqual((await readdir(dir)).filter(n=>n.toLowerCase().endsWith('.png')).sort(),sourceNames);
 const original=JSON.parse(await readFile(resolve(import.meta.dirname,'dominoes-original-blobs.json'),'utf8'));
 assert.deepEqual(Object.keys(original).sort(),sourceNames);
 const records=[],mismatches=[];
 for(const name of sourceNames){
  const record=await inspect(await readFile(resolve(dir,name)),name);
  records.push(record);
  if(record.blob!==original[name])mismatches.push({name,expected:original[name],actual:record.blob,bytes:record.bytes});
 }
 assert.equal(mismatches.length,0,'Original ZIP asset differences: '+JSON.stringify(mismatches));
 assert.equal(sha(records.map(a=>a.name+':'+a.bytes+':'+a.sha256+'\n').join('')),sourceDigest,'Original archive inventory mismatch');
 assert.equal(records.filter(a=>a.publication==='runtime').reduce((n,a)=>n+a.bytes,0),budget);
 return {version:1,canonicalCount:82,runtimeByteBudget:budget,sourceDigest,assets:records};
}
export async function publishDominoesArt(root,out){
 const audit=await auditInventory(root);
 const dir=resolve(out,prefix);await mkdir(dir,{recursive:true});
 for(const a of audit.assets.filter(a=>a.publication==='runtime')){
  const data=await readFile(resolve(root,prefix,a.name));assert.equal(sha(data),a.sha256);
  await writeFile(resolve(dir,a.name),data);
 }
 return audit;
}
export async function verifyDominoesArt(out,sourceRoot){
 const audit=await auditInventory(sourceRoot);
 const dir=resolve(out,prefix);
 assert.deepEqual((await readdir(dir)).sort(),runtimeNames);
 let bytes=0;
 for(const a of audit.assets.filter(a=>a.publication==='runtime')){
  const data=await readFile(resolve(dir,a.name));assert.equal(sha(data),a.sha256,a.name);
  bytes+=data.length;
 }
 assert.equal(bytes,budget);
 return bytes;
}
