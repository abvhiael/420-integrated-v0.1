// Exact owner-approved logo PNGs, independently accounted from board and wallpaper art.
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {resolve,dirname} from 'node:path';
import sharp from 'sharp';
const pins=Object.freeze({
 'assets/games/cribbage/cribbage-logo.png':Object.freeze({bytes:2260217,blob:'f5b72f54224fde16ead1ee17f6cf44698d151dc4',width:1292,height:1217}),
 'assets/games/labyrinth-cribbage/labyrinth-cribbage-logo.png':Object.freeze({bytes:2741425,blob:'b51d8602a3c23f74a3f6c9f653b76f9b7cdd768e',width:1254,height:1254})
});
export const cribbageLogoPaths=new Set(Object.keys(pins));
export const cribbageLogoBudget=5001642;
export async function verifyCribbageLogo(path,bytes){
 const pin=pins[path];
 if(!Object.hasOwn(pins,path)||bytes.length!==pin.bytes||createHash('sha1').update('blob '+bytes.length+'\0').update(bytes).digest('hex')!==pin.blob)throw Error('Invalid or altered cribbage logo: '+path);
 const image=sharp(bytes,{failOn:'warning',limitInputPixels:4096*4096});
 const meta=await image.metadata();
 if(meta.format!=='png'||meta.width!==pin.width||meta.height!==pin.height||!meta.hasAlpha)throw Error('Invalid cribbage logo PNG geometry or alpha: '+path);
 const {channels}=await image.stats();
 const alpha=channels.at(-1);
 if(alpha.min!==0||alpha.max!==255)throw Error('Cribbage logo lacks visible artwork or transparent background: '+path);
 return bytes.length;
}
export async function verifyCribbageLogos(root){
 let total=0;
 for(const path of cribbageLogoPaths)total+=await verifyCribbageLogo(path,await readFile(resolve(root,path)));
 if(total!==cribbageLogoBudget)throw Error('Cribbage logo byte budget');
 return total;
}
export async function publishCribbageLogos(sourceRoot,outputRoot){
 // Validate both originals before publishing either one.
 await verifyCribbageLogos(sourceRoot);
 for(const path of cribbageLogoPaths){
  const bytes=await readFile(resolve(sourceRoot,path));
  await verifyCribbageLogo(path,bytes);
  const target=resolve(outputRoot,path);await mkdir(dirname(target),{recursive:true});await writeFile(target,bytes);
 }
}
