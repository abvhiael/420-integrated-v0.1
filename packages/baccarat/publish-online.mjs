import {resolve,dirname} from 'node:path';
import {mkdir,copyFile,readFile,writeFile} from 'node:fs/promises';
import {publishTable} from './publish-table.mjs';
const root=resolve(import.meta.dirname,'../..');
export async function publishBAC09Restricted(out,{env=process.env}={}){
 if(env.BG_BAC09_RESTRICTED!=='1'||env.CF_PAGES==='1'||env.CF_PAGES_BRANCH)throw Error('BAC-09 restricted candidate only');
 out=resolve(out);if(out===root||out.startsWith(resolve(root,'bong-goggles/web')+'/'))throw Error('Separate output required');
 await publishTable(out);const dir=resolve(out,'games/baccarat/online');await mkdir(dir,{recursive:true});
 for(const [target,src] of Object.entries({'index.html':'packages/baccarat/ui/online.html','online.mjs':'packages/baccarat/ui/online.mjs','online.css':'packages/baccarat/ui/online.css','protocol.mjs':'packages/baccarat/ui/online-protocol.mjs','art.js':'bong-goggles/web/core/baccarat-art.js','account-social.js':'bong-goggles/web/core/account-social.js','design-system.js':'bong-goggles/web/core/design-system.js','classic-room-chat.js':'bong-goggles/web/core/classic-room-chat.js'}))await copyFile(resolve(root,src),resolve(dir,target));
 const local=resolve(out,'games/baccarat/index.html');const html=await readFile(local,'utf8');if(!html.includes('Return to Games</a>'))throw Error('Local mode selector anchor missing');
 await writeFile(local,html.replace('Return to Games</a>','Return to Games</a><a href="/games/baccarat/online/">Online multiplayer (420ID)</a>'));
}
if(process.argv[1]&&resolve(process.argv[1])===resolve(import.meta.filename)){await publishBAC09Restricted(process.argv[2]);}
