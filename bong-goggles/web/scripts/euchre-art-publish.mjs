import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
import {EU_ART_PREFIX,EU_ART,EU_ART_BYTES,EU_PUBLISHED} from '../core/euchre-art.js';
export const euArtPaths=new Set(EU_PUBLISHED.map(n=>EU_ART_PREFIX+n));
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
 // The separately pinned catalogue logo does not alter the gameplay asset contract.
 assert.deepEqual((await inventory(dir)).filter(n=>n!=='logos/euchre-logo.png'),Object.keys(EU_ART).sort());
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
// Keep originals pinned. Remove isolated weak-alpha extraction specks and
// add a transparent safety border without cutting intentional glow or smoke.
export async function cleanEuchreSprite(data){
 const {data:rgba,info}=await sharp(data).ensureAlpha().raw().toBuffer({resolveWithObject:true});
 const {width:w,height:h}=info;
 const mask=new Uint8Array(w*h);
 const queue=new Int32Array(w*h);
 let end=0;
 // Strong-alpha seeds; retain connected soft edges, discard isolated fringe.
 for(let i=0;i<mask.length;i++)if(rgba[i*4+3]>=96){mask[i]=1;queue[end++]=i;}
 assert.ok(end,'Sprite has no visible foreground');
 for(let k=0;k<end;k++){
  const i=queue[k],x=i%w,y=Math.floor(i/w);
  for(const j of [x>0?i-1:-1,x<w-1?i+1:-1,y>0?i-w:-1,y<h-1?i+w:-1]){
   if(j>=0&&!mask[j]&&rgba[j*4+3]>=12){mask[j]=1;queue[end++]=j;}
  }
 }
 let left=w,top=h,right=-1,bottom=-1;
 for(let i=0;i<mask.length;i++){
  if(!mask[i])rgba.fill(0,i*4,i*4+4);
  else{const x=i%w,y=Math.floor(i/w);left=Math.min(left,x);right=Math.max(right,x);top=Math.min(top,y);bottom=Math.max(bottom,y);}
 }
 return sharp(rgba,{raw:{width:w,height:h,channels:4}}).extract({left,top,width:right-left+1,height:bottom-top+1}).extend({top:8,bottom:8,left:8,right:8,background:{r:0,g:0,b:0,alpha:0}}).png().toBuffer();
}
export async function publishEuchreArt(root,out){
 await verifyEuchreArt(root);
 for(const name of EU_PUBLISHED){
  const target=resolve(out,EU_ART_PREFIX,name);
  await mkdir(dirname(target),{recursive:true});
  const source=await readFile(resolve(root,EU_ART_PREFIX,name));
  await writeFile(target,name==='euchre-wallpaper.png'?source:await cleanEuchreSprite(source));
 }
}
export async function verifyPublishedEuchreArt(sourceRoot,out){
 const dir=resolve(out,EU_ART_PREFIX);
 assert.deepEqual((await inventory(dir)).filter(n=>n!=='logos/euchre-logo.png'),[...EU_PUBLISHED].sort());
 let bytes=0;
 for(const name of EU_PUBLISHED){
  const source=await readFile(resolve(sourceRoot,EU_ART_PREFIX,name));
  const actual=await readFile(resolve(dir,name));
  const expected=name==='euchre-wallpaper.png'?source:await cleanEuchreSprite(source);
  assert.deepEqual(actual,expected,name+' output differs from reproducible extraction');
  if(name!=='euchre-wallpaper.png'){
   const {data,info}=await sharp(actual).raw().toBuffer({resolveWithObject:true});
   assert.equal(info.channels,4,name);
   for(let y=0;y<info.height;y++)for(let x=0;x<info.width;x++)if(x<8||y<8||x>=info.width-8||y>=info.height-8)assert.equal(data[(y*info.width+x)*4+3],0,name+' unsafe margin');
  }
  bytes+=actual.length;
 }
 assert.ok(bytes<=euArtBudget,'Euchre published artwork budget');
 return bytes;
}
