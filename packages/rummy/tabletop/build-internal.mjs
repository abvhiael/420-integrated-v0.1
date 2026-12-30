// Internal acceptance bundle only. Existing public web build remains locked.
import {readFile,writeFile,cp,mkdir,lstat} from 'node:fs/promises';
import {resolve,dirname,relative,isAbsolute} from 'node:path';
import {createHash} from 'node:crypto';
import {fileURLToPath} from 'node:url';
import assert from 'node:assert/strict';
import {publishVerifiedRummyRuntime} from '../../../bong-goggles/web/scripts/rummy-art-publish.mjs';
const here=dirname(fileURLToPath(import.meta.url)),repo=resolve(here,'../../..'),web=resolve(repo,'bong-goggles/web');
const hash=b=>createHash('sha256').update(b).digest('hex');
export async function buildInternal(out,{env=process.env}={}){
 if(env.RUMMY_INTERNAL_TABLETOP!=='1'||env.CF_PAGES==='1'||env.NODE_ENV==='production')throw Error('Rummy public release is locked; internal acceptance only');
 out=resolve(out);const rel=relative(repo,out);if(!rel.startsWith('..')&&!isAbsolute(rel))throw Error('Internal tabletop output must be outside the repository and deployable dist');
 try{await lstat(out);throw Error('Output already exists')}catch(e){if(e.code!=='ENOENT')throw e}
 const canonical=await readFile(resolve(repo,'docs/games/classics/rummy/v1/profile.json'));assert.deepEqual(await readFile(resolve(here,'../profile.json')),canonical);
 const manifest=JSON.parse(await readFile(resolve(web,'core/rummy-art.json'),'utf8'));
 const source=[];for(const [name,a] of Object.entries(manifest.assets)){if(a.role!=='runtime')continue;const data=await readFile(resolve(web,manifest.root,name));source.push({name,sha256:hash(data)})}
 await mkdir(out,{recursive:true});
 const art=await publishVerifiedRummyRuntime(web,out,source);assert.equal(art.length,203);
 const files=[['engine.mjs',resolve(here,'../engine.mjs')],...['ai.mjs','ai-worker.mjs','ai-runtime.mjs'].map(n=>[n,resolve(here,'../'+n)]),['profile.json',resolve(here,'../profile.json')],['tabletop/art.js',resolve(web,'core/rummy-art.js')],...['index.html','entry.mjs','model.mjs','local.mjs','tabletop.mjs','tabletop.css','online.html','online.css','online-entry.mjs','online-model.mjs','accessibility.mjs'].map(n=>['tabletop/'+n,resolve(here,n)])];
 const records=[];for(const [name,path] of files){const dest=resolve(out,name);await mkdir(dirname(dest),{recursive:true});await cp(path,dest);const src=await readFile(path),dst=await readFile(dest);assert.deepEqual(src,dst);records.push({name,sha256:hash(dst),bytes:dst.length})}
 const report={scope:'internal Rummy tabletop only; not public deployment',entry:'tabletop/index.html',artCount:art.length,artBytes:art.reduce((n,a)=>n+a.bytes,0),art,files:records};
 await writeFile(resolve(out,'internal-manifest.json'),JSON.stringify(report,null,2)+'\n');return report
}
if(process.argv[1]&&resolve(process.argv[1])===fileURLToPath(import.meta.url)){if(!process.argv[2])throw Error('Specify a fresh external output directory');const r=await buildInternal(process.argv[2]);console.log(JSON.stringify({scope:r.scope,artCount:r.artCount,artBytes:r.artBytes,files:r.files.length,entry:r.entry}))}
