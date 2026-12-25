// Owner-approved catalogue redesigns. Only Chess replaces an existing gameplay logo.
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import sharp from 'sharp';
import {chessArt} from './chess-art.mjs';
const pins=Object.freeze({
 "assets/games/chess/chess-logo.png": {
  "bytes": 2167253,
  "blob": "6831e5788e92b83bfa2af921f59b049e77dee8af",
  "alpha": true
 },
 "assets/games/checkers/checkers-logo.png": {
  "bytes": 2888079,
  "blob": "0474b975e3407db285567af0a513cbe32e9a9f1b",
  "alpha": true
 },
 "assets/games/crazy-eights/logos/crazy-eights-logo.png": {
  "bytes": 2511927,
  "blob": "47579f95522de01bb3d9baf64c458ffdb23d96d9",
  "alpha": false
 },
 "assets/games/cross-country-chaos/cross-country-chaos-logo.png": {
  "bytes": 2750870,
  "blob": "57c84e1c12ee093f81fd1346077e5c7dfdfe3bed",
  "alpha": true
 },
 "assets/games/euchre/logos/euchre-logo.png": {
  "bytes": 2861493,
  "blob": "eee4923759c32c6e203eec2907e9463d264c5037",
  "alpha": true
 }
});
export const chessLogoSource='assets/games/chess/chess-logo.png';
export const chessLogoOutput='assets/games/chess/chess-logo.webp';
export const refreshedCatalogueLogoPaths=new Set(Object.keys(pins).filter(p=>p!==chessLogoSource));
export const refreshedCatalogueLogoBudget=11012369;
export async function verifyRefreshedLogo(path,bytes){
 const pin=pins[path];
 if(!Object.hasOwn(pins,path)||bytes.length!==pin.bytes||createHash('sha1').update('blob '+bytes.length+'\0').update(bytes).digest('hex')!==pin.blob)throw Error('Invalid or altered refreshed catalogue logo: '+path);
 const image=sharp(bytes,{failOn:'warning',limitInputPixels:4096*4096});
 const meta=await image.metadata();
 if(meta.format!=='png'||meta.width!==1254||meta.height!==1254||Boolean(meta.hasAlpha)!==pin.alpha)throw Error('Invalid refreshed logo metadata: '+path);
 const {channels}=await image.stats();
 if(pin.alpha&&(channels.at(-1).min!==0||channels.at(-1).max!==255))throw Error('Invalid refreshed logo transparency: '+path);
 return bytes.length;
}
async function readApproved(root,path){
 const data=await readFile(resolve(root,path));await verifyRefreshedLogo(path,data);return data;
}
async function write(out,path,data){
 const target=resolve(out,path);await mkdir(dirname(target),{recursive:true});await writeFile(target,data);
}
export async function publishRefreshedCatalogueLogos(root,out){
 const sources=await Promise.all([...refreshedCatalogueLogoPaths].map(async path=>[path,await readApproved(root,path)]));
 for(const [path,data] of sources)await write(out,path,data);
}
const chessEntry=chessArt.find(([name])=>name==='chess-logo');
async function chessDerivative(root,{width=chessEntry[1],cap=chessEntry[3]}={}){
 const data=await readApproved(root,chessLogoSource);
 // Preserve the existing per-file budget, trying lower quality/width only if needed.
 for(const w of [width,Math.min(width,768),Math.min(width,640),Math.min(width,512)])for(const quality of [80,72,64,56]){
  const result=await sharp(data,{failOn:'warning'}).resize({width:w,withoutEnlargement:true}).webp({quality,alphaQuality:100,effort:6}).toBuffer();
  if(result.length<=cap){
   const image=sharp(result),meta=await image.metadata(),stats=await image.stats();
   if(meta.format!=='webp'||meta.width!==meta.height||meta.width>w||!meta.hasAlpha||stats.channels.at(-1).min!==0||stats.channels.at(-1).max!==255)throw Error('Chess logo derivative geometry or transparency');
   return result;
  }
 }
 throw Error('Chess logo exceeds existing optimized budget');
}
export async function publishRefreshedChessLogo(root,out,options){
 await write(out,chessLogoOutput,await chessDerivative(root,options));
}
export async function verifyRefreshedCatalogueLogos(root,out){
 let total=0;
 for(const path of refreshedCatalogueLogoPaths){
  const source=await readApproved(root,path),actual=await readApproved(out,path);
  if(!actual.equals(source))throw Error('Refreshed logo publication mismatch: '+path);
  total+=actual.length;
 }
 if(total!==refreshedCatalogueLogoBudget)throw Error('Refreshed catalogue logo budget');
 if(!(await readFile(resolve(out,chessLogoOutput))).equals(await chessDerivative(root)))throw Error('Chess logo derivative publication mismatch');
 return total;
}
