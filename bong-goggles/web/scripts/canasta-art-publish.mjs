import {readFile,readdir,mkdir,writeFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
const manifest=JSON.parse(await readFile(new URL('../assets/games/canasta/asset-manifest.json',import.meta.url),'utf8'));
const prefix=manifest.root+'/';
export const caArtPaths=new Set(manifest.assets.filter(x=>x.runtime).map(x=>prefix+x.path));
export const caPrintPath='games/canasta/rules-print.html';
const hash=(algorithm,b)=>createHash(algorithm).update(b).digest('hex');
const blob=b=>createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex');
async function walk(root,rel=''){let a=[];for(const e of await readdir(resolve(root,rel),{withFileTypes:true})){const p=rel?rel+'/'+e.name:e.name;if(e.isDirectory())a.push(...await walk(root,p));else{assert.ok(e.isFile(),p);a.push(p);}}return a.sort();}
export async function inventoryCanasta(root){const dir=resolve(root,manifest.root);const expected=[...manifest.assets.map(x=>x.path),...manifest.ignoredNonArtwork,'APPROVED_ASSETS.md','asset-manifest.json','asset-manifest.csv'].sort();assert.deepEqual(await walk(dir),expected);assert.equal(manifest.assets.length,203);assert.equal(new Set(manifest.assets.map(x=>x.blob)).size,203);let a=[];for(const pin of manifest.assets){const b=await readFile(resolve(dir,pin.path));assert.equal(b.length,pin.bytes,pin.path);assert.equal(blob(b),pin.blob,pin.path);const im=sharp(b,{failOn:'warning',limitInputPixels:4096*4096});const m=await im.metadata();const s=await im.stats();assert.equal(m.format,'png',pin.path);assert.ok(m.width&&m.height,pin.path);if(pin.path.startsWith('cards/'))assert.deepEqual([m.width,m.height],manifest.cardDimensions,pin.path);if(pin.path!=='canasta-wallpaper.png')assert.ok(m.hasAlpha&&s.channels.at(-1).min===0&&s.channels.at(-1).max>=240,pin.path);a.push({...pin,width:m.width,height:m.height,alpha:!!m.hasAlpha,sha256:hash('sha256',b)});}assert.equal(a.reduce((n,x)=>n+x.bytes,0),manifest.sourceBytes);const checksumList=a.map(x=>x.sha256+'  '+x.path+'\n').join('');assert.equal(hash('sha256',checksumList),manifest.sourceChecksumListSHA256);return {assets:a,checksumList};}
// Derive repaired runtime assets without altering the approved source masters.
async function corrected(root,name,data){
 if(!Object.hasOwn(manifest.corrections,name))return data;
 if(name==='icons/tile-player.png'){
   const clipped=await sharp(data).extract({left:0,top:0,width:45,height:58}).png().toBuffer();
   return sharp(clipped).extend({left:0,right:7,top:0,bottom:0,background:{r:0,g:0,b:0,alpha:0}}).png().toBuffer();
 }
 const donor=await readFile(resolve(root,prefix+'cards/clubs-j.png'));
 const queen=name==='cards/clubs-q.png';
 const shape=queen?'<ellipse cx="37" cy="99" rx="24" ry="24"/>':'<polygon points="9,9 80,9 80,43 62,43 62,60 55,75 9,75"/>';
 const mask=Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" width="180" height="252"><defs><filter id="b"><feGaussianBlur stdDeviation="0.7"/></filter></defs><g fill="white" filter="url(#b)">'+shape+'</g></svg>');
 let clean=donor;
 if(!queen){
  const blank=await sharp(donor).extract({left:62,top:8,width:20,height:17}).resize(25,40).png().toBuffer();
  clean=await sharp(donor).composite([{input:blank,left:60,top:8}]).png().toBuffer();
 }
 const overlay=await sharp(clean).composite([{input:mask,blend:'dest-in'}]).png().toBuffer();
 return sharp(data).composite([{input:overlay}]).png().toBuffer();
}
export async function publishCanastaArt(root,out){const report=await inventoryCanasta(root);for(const x of report.assets.filter(x=>x.runtime)){const target=resolve(out,prefix+x.path);await mkdir(dirname(target),{recursive:true});await writeFile(target,await corrected(root,x.path,await readFile(resolve(root,prefix+x.path))));}return report;}
export async function verifyPublishedCanastaArt(root,out){const report=await inventoryCanasta(root);assert.deepEqual(await walk(resolve(out,manifest.root)),[...caArtPaths].map(x=>x.slice(prefix.length)).sort());let total=0;for(const x of report.assets.filter(x=>x.runtime)){const b=await readFile(resolve(out,prefix+x.path));const expected=await corrected(root,x.path,await readFile(resolve(root,prefix+x.path)));assert.ok(b.equals(expected),x.path);total+=b.length;}assert.ok(total<=16*1024*1024,'Canasta art budget');return {...report,count:caArtPaths.size,total};}
