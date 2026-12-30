// Internal acceptance bundle only. Existing public web build remains locked.
import {readFile,writeFile,cp,mkdir,lstat} from 'node:fs/promises';
import {resolve,dirname,relative,isAbsolute} from 'node:path';
import {createHash} from 'node:crypto';
import {fileURLToPath} from 'node:url';
import assert from 'node:assert/strict';
import {Script} from 'node:vm';
import {deckFor} from '../engine.mjs';
import {publishVerifiedRummyRuntime} from '../../../bong-goggles/web/scripts/rummy-art-publish.mjs';
const here=dirname(fileURLToPath(import.meta.url)),repo=resolve(here,'../../..'),web=resolve(repo,'bong-goggles/web');
const hash=b=>createHash('sha256').update(b).digest('hex');
export async function buildInternal(out,{env=process.env}={}){
 if(env.RUMMY_INTERNAL_TABLETOP!=='1'||env.CF_PAGES==='1'||env.NODE_ENV==='production')throw Error('Rummy public release is locked; internal acceptance only');
 out=resolve(out);const rel=relative(repo,out);if(!rel.startsWith('..')&&!isAbsolute(rel))throw Error('Internal tabletop output must be outside the repository and deployable dist');
 try{await lstat(out);throw Error('Output already exists')}catch(e){if(e.code!=='ENOENT')throw e}
 const manifest=JSON.parse(await readFile(resolve(web,'core/rummy-art.json'),'utf8'));
 const source=[];for(const [name,a] of Object.entries(manifest.assets)){if(a.role!=='runtime')continue;const data=await readFile(resolve(web,manifest.root,name));source.push({name,sha256:hash(data)})}
 await mkdir(out,{recursive:true});
 const art=await publishVerifiedRummyRuntime(web,out,source);assert.equal(art.length,203);
 const records=await writeRummyTabletopFiles(out);
 const report={scope:'internal Rummy tabletop only; not public deployment',entry:'tabletop/index.html',artCount:art.length,artBytes:art.reduce((n,a)=>n+a.bytes,0),art,files:records};
 await writeFile(resolve(out,'internal-manifest.json'),JSON.stringify(report,null,2)+'\n');return report
}
// Shared byte-identical packaging for the internal and qualified local-only output.
export async function writeRummyTabletopFiles(out,{entryDir='tabletop',online=true}={}){
 if(!['tabletop','play'].includes(entryDir)||entryDir==='play'&&online)throw Error('Invalid Rummy entry layout');
 const canonical=await readFile(resolve(repo,'docs/games/classics/rummy/v1/profile.json'));assert.deepEqual(await readFile(resolve(here,'../profile.json')),canonical);
 const files=[['engine.mjs',resolve(here,'../engine.mjs')],...['ai.mjs','ai-worker.mjs','ai-runtime.mjs'].map(n=>[n,resolve(here,'../'+n)]),['profile.json',resolve(here,'../profile.json')],[entryDir+'/art.js',resolve(web,'core/rummy-art.js')],...['index.html','entry.mjs','model.mjs','local.mjs','tabletop.mjs','tabletop.css',...(online?['online.html','online.css','online-entry.mjs','online-model.mjs']:[]),'accessibility.mjs'].map(n=>[entryDir+'/'+n,resolve(here,n)])];
 const records=[];for(const [name,path] of files){const dest=resolve(out,name);await mkdir(dirname(dest),{recursive:true});await cp(path,dest);const src=await readFile(path),dst=await readFile(dest);assert.deepEqual(src,dst);records.push({name,sha256:hash(dst),bytes:dst.length})}
 // Standalone classic worker avoids WebKit module/JSON worker import failures.
 // Its AI code is generated verbatim from the canonical decision module; only
 // module syntax is removed and the authoritative deck lookup is precomputed.
 const ai=await readFile(resolve(here,'../ai.mjs'),'utf8'),worker=await readFile(resolve(here,'../ai-worker.mjs'),'utf8');
 const aiImport="import {deckFor} from './engine.mjs';",workerImport="import {decide} from './ai.mjs';";
 assert.equal(ai.split(aiImport).length,2);assert.equal(worker.split(workerImport).length,2);
 const decks=Object.fromEntries(['classic','joker'].map(v=>[v,deckFor(v)]));
 const classic="'use strict';\n(()=>{\nconst decks="+JSON.stringify(decks)+";\nconst deckFor=v=>{if(!Object.hasOwn(decks,v))throw Error('ILLEGAL_ACTION');return [...decks[v]]};\n"+ai.replace(aiImport,'').replace(/^export (?=(?:const|function) )/gm,'')+'\n'+worker.replace(workerImport,'')+'\n})();\n';
 new Script(classic,{filename:'ai-worker-classic.js'});const workerPath=resolve(out,'ai-worker-classic.js');await writeFile(workerPath,classic);const workerBytes=await readFile(workerPath);records.push({name:'ai-worker-classic.js',sha256:hash(workerBytes),bytes:workerBytes.length});
 return records
}
if(process.argv[1]&&resolve(process.argv[1])===fileURLToPath(import.meta.url)){if(!process.argv[2])throw Error('Specify a fresh external output directory');const r=await buildInternal(process.argv[2]);console.log(JSON.stringify({scope:r.scope,artCount:r.artCount,artBytes:r.artBytes,files:r.files.length,entry:r.entry}))}
