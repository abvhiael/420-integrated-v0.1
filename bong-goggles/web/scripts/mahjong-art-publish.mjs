import {readFile,writeFile,mkdir,readdir,lstat} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import sharp from 'sharp';
const manifestBytes=await readFile(new URL('../core/mahjong-art.json',import.meta.url));
const manifest=JSON.parse(manifestBytes);
const rootPath='assets/games/mahjong';
const names=Object.keys(manifest.assets).sort();
const roles=['tile-back.png',...['wan','bamboo','circle'].flatMap(s=>Array.from({length:9},(_,i)=>'tile-'+s+'-'+(i+1)+'.png')),
 ...['east','south','west','north'].map(s=>'tile-wind-'+s+'.png'),
 ...['green','red','white'].map(s=>'tile-dragon-'+s+'.png'),
 ...['plum','orchid','chrysanthemum','bamboo'].map(s=>'tile-flower-'+s+'.png'),
 ...['spring','summer','autumn','winter'].map(s=>'tile-season-'+s+'.png'),
 ...['leaf','bong','jar','bud'].map(s=>'tile-special-'+s+'.png'),
 ...Array.from({length:16},(_,i)=>'avatars/avatar-player-'+String(i+1).padStart(2,'0')+'.png'),
 ...['dealer-crown','empty-01','empty-02','empty-03','empty-04','ready-green','turn-gold','winner-wreath'].map(s=>'avatars/avatar-frame-'+s+'.png'),
 'mahjong-logo.png','mahjong-wallpaper.png'];
assert.equal(manifest.schemaVersion,1);
assert.equal(manifest.root,rootPath);
assert.equal(manifest.requiredLogo,'mahjong-logo.png');
assert.equal(manifest.requiredWallpaper,'mahjong-wallpaper.png');
assert.deepEqual(manifest.budgets,{compressed:16*1024*1024,decoded:64*1024*1024});
assert.equal(names.length,218);
assert.equal(names.filter(n=>n.startsWith('tile-')).length,47);
assert.equal(names.filter(n=>n.includes('/')).length,169);
assert.ok(roles.every(n=>Object.hasOwn(manifest.assets,n)),'MJ-1 required artwork roles');
const pins=new Set();
for(const n of names){const p=manifest.assets[n];assert.match(n,/^(?:[a-z0-9-]+\/)?[a-z0-9-]+\.png$/);
 assert.ok(Number.isSafeInteger(p.bytes)&&p.bytes>0&&p.bytes<=manifest.budgets.compressed,n);
 assert.match(p.blob,/^[0-9a-f]{40}$/);assert.match(p.sha256,/^[0-9a-f]{64}$/);
 assert.ok(Number.isInteger(p.width)&&Number.isInteger(p.height)&&p.width>0&&p.height>0&&p.width<=4096&&p.height<=4096,n);
 assert.ok(!pins.has(p.sha256),'duplicate pinned image '+n);pins.add(p.sha256);
 if(n.startsWith('tile-'))assert.deepEqual([p.width,p.height],[160,208],n+' tile dimensions');}
export const mahjongArtPaths=new Set(names.map(n=>rootPath+'/'+n));
const ignored=new Set(manifest.ignoredNonArtwork);
assert.deepEqual([...ignored].sort(),['a','avatars/a','branding/a','bubbles/a','buttons/a','decor/a','icons/a','panels/a','status/a'].sort());
async function walk(root,dir=''){const found=[];for(const entry of await readdir(resolve(root,dir),{withFileTypes:true})){
 const name=dir?dir+'/'+entry.name:entry.name;
 if(entry.isDirectory()){assert.ok(names.some(n=>n.startsWith(name+'/')),'unexpected Mahjong artwork directory '+name);found.push(...await walk(root,name));}
 else {assert.ok(entry.isFile(),'nonregular Mahjong artwork '+name);found.push(name);}
 }return found;}
export async function assertMahjongInventory(root,{source=false}={}){
 const dir=resolve(root,rootPath);assert.ok((await lstat(dir)).isDirectory(),'Mahjong artwork root must be a directory');
 const found=await walk(dir);const actual=[];
 for(const n of found){if(source&&ignored.has(n)){const b=await readFile(resolve(dir,n));assert.deepEqual(b,Buffer.from('\n'),'unexpected placeholder content '+n);}else actual.push(n);}
 assert.deepEqual(actual.sort(),names,'Mahjong exact artwork inventory');return dir;}
export async function verifyMahjongAsset(name,data){
 const p=manifest.assets[name];assert.ok(p&&Object.hasOwn(manifest.assets,name),'unexpected Mahjong art '+name);
 assert.equal(data.length,p.bytes,name+' bytes');
 const blob=createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex');
 const sha256=createHash('sha256').update(data).digest('hex');
 assert.equal(blob,p.blob,name+' Git blob');assert.equal(sha256,p.sha256,name+' SHA-256');
 const img=sharp(data,{failOn:'warning',limitInputPixels:4096*4096});
 const m=await img.metadata();
 assert.equal(m.format,'png',name);assert.equal(m.pages??1,1,name+' pages');
 assert.deepEqual([m.width,m.height],[p.width,p.height],name+' dimensions');
 const {data:raw,info}=await img.ensureAlpha().raw().toBuffer({resolveWithObject:true});
 assert.equal(info.channels,4,name+' RGBA');assert.equal(raw.length,m.width*m.height*4,name+' decoded bytes');
 let transparent=0,visible=0,maxAlpha=0;
 for(let i=3;i<raw.length;i+=4){const v=raw[i];if(v===0)transparent++;else visible++;if(v>maxAlpha)maxAlpha=v;}
 if(name===manifest.requiredWallpaper){assert.ok(m.width>=1280&&m.height>=720&&m.width>m.height&&transparent===0,name+' opaque landscape');assert.ok(raw.every((v,i)=>i%4!==3||v===255),name+' opacity');}
 else assert.ok(m.hasAlpha&&transparent>0&&visible>0&&maxAlpha>=240,name+' transparency');
 return {name,bytes:data.length,blob,sha256,width:m.width,height:m.height,transparent,visible,maxAlpha,decodedBytes:raw.length};
}
async function validate(root,source){const dir=await assertMahjongInventory(root,{source});const records=[];let total=0,decoded=0;const hashes=new Set();
 for(const name of names){const data=await readFile(resolve(dir,name));const r=await verifyMahjongAsset(name,data);
 assert.ok(!hashes.has(r.sha256),'duplicate Mahjong artwork '+name);hashes.add(r.sha256);records.push(r);total+=r.bytes;decoded+=r.decodedBytes;}
 assert.ok(total<=manifest.budgets.compressed,'Mahjong compressed budget');assert.ok(decoded<=manifest.budgets.decoded,'Mahjong decoded budget');
 return {count:records.length,total,decoded,records};}
export async function publishMahjongArt(root,out){
 const report=await validate(root,true);
 for(const name of names){const source=resolve(root,rootPath,name),target=resolve(out,rootPath,name);await mkdir(dirname(target),{recursive:true});const bytes=await readFile(source);await verifyMahjongAsset(name,bytes);await writeFile(target,bytes);assert.deepEqual(await readFile(target),bytes,name+' publication');}
 await assertMahjongInventory(out);return report;}
export async function verifyPublishedMahjongArt(out){
 assert.deepEqual(await readFile(resolve(out,'core/mahjong-art.json')),manifestBytes,'Mahjong published manifest mismatch');
 return validate(out,false);}
