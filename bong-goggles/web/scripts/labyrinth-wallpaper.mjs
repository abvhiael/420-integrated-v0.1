// Exact owner-approved Labyrinth wallpaper. No recompression or derivative.
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {resolve,dirname} from 'node:path';
export const wallpaperPath='assets/games/labyrinth-cribbage/labyrinth-wallpaper.png';
export const wallpaperGitBlob='bd85f7cd658c18922a4097e29bbe9ecc2be8dbf6';
export function verifyWallpaper(bytes){
 const hash=createHash('sha1').update('blob '+bytes.length+'\0').update(bytes).digest('hex');
 if(hash!==wallpaperGitBlob||bytes.length<1024||bytes.length>25*1024*1024||bytes.subarray(0,8).toString('hex')!=='89504e470d0a1a0a'||bytes.toString('ascii',12,16)!=='IHDR')throw Error('Invalid or altered approved Labyrinth wallpaper PNG');
 const width=bytes.readUInt32BE(16),height=bytes.readUInt32BE(20);
 if(width<1200||width<=height||!height)throw Error('Invalid landscape Labyrinth wallpaper dimensions');
 return {width,height};
}
export async function publishLabyrinthWallpaper(sourceRoot,outputRoot){
 const bytes=await readFile(resolve(sourceRoot,wallpaperPath));verifyWallpaper(bytes);
 const target=resolve(outputRoot,wallpaperPath);await mkdir(dirname(target),{recursive:true});await writeFile(target,bytes);
}
