import {readFile,writeFile,mkdir,copyFile} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
// Separate restricted candidate overlay, never called by the production build.
export async function publishFF09Restricted(web,out,{env=process.env}={}){
 if(env.BG_FF09_RESTRICTED!=='1'||env.CF_PAGES==='1'||env.CF_PAGES_BRANCH)throw Error('Restricted qualification only');
 if(resolve(web)===resolve(out))throw Error('Separate output directory required');
 const page=resolve(out,'games/45s/online/index.html');await mkdir(dirname(page),{recursive:true});await mkdir(resolve(out,'core'),{recursive:true});
 await copyFile(resolve(web,'core/forty-fives-online.html'),page);
 for(const n of ['forty-fives-online.js','forty-fives-online-protocol.js','forty-fives-online.css'])await copyFile(resolve(web,'core',n),resolve(out,'core',n));
 const src=await readFile(resolve(web,'core/forty-fives-online-entry.js'),'utf8');if(!src.includes('{enabled:false}'))throw Error('Missing fail-closed entry');await writeFile(resolve(out,'core/forty-fives-online-entry.js'),src.replace('{enabled:false}','{enabled:true}'));
 const local=resolve(out,'games/45s/play/index.html');
 try{const html=await readFile(local,'utf8');if(!html.includes('Return to Games</a>'))throw Error('Local mode selector anchor missing');await writeFile(local,html.replace('Return to Games</a>','Return to Games</a><a href="/games/45s/online/">Online multiplayer (420ID)</a>'))}catch(e){if(e.code!=='ENOENT')throw e}
 
}
