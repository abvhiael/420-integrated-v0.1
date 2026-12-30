import {readFile,writeFile,mkdir,copyFile,readdir,stat} from 'node:fs/promises';
import {resolve,relative,isAbsolute,sep} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import {publishRummyArt,verifyPublishedRummyArt} from './rummy-art-publish.mjs';
import {writeRummyTabletopFiles} from '../../../packages/rummy/tabletop/build-internal.mjs';
import {resolveClassicBuildFlags} from './account-social-build-config.mjs';
export const RUMMY_RELEASE_AUTHORIZATION='rum12:b93da12a181e3720c35145ee6a97eeedec320a54:9d555afb84953b7ee08e2a703a5896ca2a0473e2:22a7f426f6308cbbafb11e1458caf079d26dd55c';
export const RUMMY_RULESET_BLOB='22a7f426f6308cbbafb11e1458caf079d26dd55c';
const READINESS_URL='https://bonggoggles.420integrated.org/social-api/rummy-readiness';
const ONLINE_SOURCE=Object.freeze({'online/index.html':'online.html','online/online-entry.mjs':'online-entry.mjs','online/online-model.mjs':'online-model.mjs','online/online.css':'online.css','online/tabletop.css':'tabletop.css','online/model.mjs':'model.mjs','online/accessibility.mjs':'accessibility.mjs','online/art.js':null});
const hash=b=>createHash('sha256').update(b).digest('hex');
const releaseFlag=mode=>(mode==='disabled'?'// RUM-12: source stays disabled. Only the gated publisher writes enabled modules.\n':'')+'export const RUMMY_LOCAL_ENABLED='+(mode!=='disabled')+';\nexport const RUMMY_ONLINE_ENABLED='+(mode==='production-online')+';\n';
export async function rummyReleaseMode(web,{env=process.env,production=false}={}){
 const mode=env.BG_RUMMY_ACTIVATION??(production&&env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main'?'production-local':'disabled');
 if(!['disabled','production-local','production-online'].includes(mode))throw Error('Invalid Rummy activation');
 if(mode==='disabled')return mode;
 if(!production||env.CF_PAGES!=='1'||env.CF_PAGES_BRANCH!=='main')throw Error('Rummy production requires main Cloudflare Pages');
 if(mode==='production-online'){
  const flags=resolveClassicBuildFlags({account:env.BG_ACCOUNT_SOCIAL_ACTIVATION,rooms:env.BG_CLASSIC_ROOMS_ACTIVATION,communications:env.BG_CLASSIC_COMMUNICATIONS_ACTIVATION,pages:env.CF_PAGES,branch:env.CF_PAGES_BRANCH});
  if(env.BG_RUMMY_RELEASE_AUTHORIZATION!==RUMMY_RELEASE_AUTHORIZATION||env.BG_ACCOUNT_SOCIAL_ACTIVATION!=='true'||flags.rooms!=='true'||flags.communications!=='true'||env.BG_SOCIAL_API_URL!=='https://bonggoggles-social.onrender.com')throw Error('RUM-12 production authorization or authenticated dependencies unavailable');
 }
 return mode;
}
// Actual production builds use global fetch and must see a healthy, matching
// service through the established same-origin social proxy before publishing.
export async function verifyRummyBackend(fetchImpl=globalThis.fetch){
 const r=await fetchImpl(READINESS_URL,{method:'GET',cache:'no-store',redirect:'error',headers:{Accept:'application/json'},signal:AbortSignal.timeout(15000)});
 if(!r.ok||r.url!==READINESS_URL||!r.headers.get('content-type')?.startsWith('application/json'))throw Error('RUM-12 production backend not ready');
 const v=await r.json();
 if(v.ready!==true||v.rummyProduction!==true||v.workerReady!==true||v.rulesetBlob!==RUMMY_RULESET_BLOB||v.toolchain!=='go1.26.12'||v.releaseAuthorization!==RUMMY_RELEASE_AUTHORIZATION)throw Error('RUM-12 backend readiness identity mismatch');
 return true;
}
async function writeLocal(web,out,mode='production-local'){
 const dest=resolve(out,'games/rummy');await mkdir(dest,{recursive:true});
 const records=await writeRummyTabletopFiles(dest,{entryDir:'play',online:false});
 await mkdir(resolve(dest,'online'),{recursive:true});
 const online=mode==='production-online';
 const source=online?ONLINE_SOURCE:{'online/index.html':null};
 for(const [name,file] of Object.entries(source)){
  const src=online?(file===null?resolve(web,'core/rummy-art.js'):resolve(web,'../../packages/rummy/tabletop',file)):resolve(web,'scripts/rummy-online-locked.html');
  const target=resolve(dest,name);await copyFile(src,target);const b=await readFile(target);records.push({name,sha256:hash(b),bytes:b.length});
 }
 await mkdir(resolve(out,'core'),{recursive:true});await writeFile(resolve(out,'core/rummy-release.js'),releaseFlag(mode));
 await writeFile(resolve(dest,'local-manifest.json'),JSON.stringify({entry:'games/rummy/play/index.html',online,files:records},null,2)+'\n');
 return records;
}
export async function publishRummyLocal(web,out,options={}){
 const mode=await rummyReleaseMode(web,options);
 if(mode==='production-online')await verifyRummyBackend(options.fetchImpl);
 const art=await publishRummyArt(web,out,{publicBuild:mode==='disabled'});
 if(mode==='disabled'){await mkdir(resolve(out,'core'),{recursive:true});await writeFile(resolve(out,'core/rummy-release.js'),releaseFlag(mode));return {enabled:false,online:false,art:art.published};}
 return {enabled:true,online:mode==='production-online',art:art.published,files:await writeLocal(web,out,mode)};
}
// Isolated candidate only: keep test output outside any
// repository directory, production build, or deployment output.
export async function buildRestrictedRummyCandidate(web,out,{env=process.env}={}){
 const repo=resolve(web,'../..'),rel=relative(repo,resolve(out));
 if(env.RUMMY_INTERNAL_TABLETOP!=='1'||env.CF_PAGES==='1'||env.NODE_ENV==='production'||!rel.startsWith('..'+sep)&&!isAbsolute(rel))throw Error('Restricted Rummy candidate must remain outside deployable output');
 try{await stat(out);throw Error('Output already exists')}catch(e){if(e.code!=='ENOENT')throw e}
 await mkdir(out,{recursive:true});
 const art=await publishRummyArt(web,out);
 return {enabled:true,restricted:true,art:art.published,files:await writeLocal(web,out)};
}
export async function verifyRummyLocal(web,out,{env=process.env,production=false}={}){
 const mode=await rummyReleaseMode(web,{env,production});
 const expected=releaseFlag(mode);
 assert.equal(await readFile(resolve(out,'core/rummy-release.js'),'utf8'),expected);
 const art=await verifyPublishedRummyArt(web,out,{publicBuild:mode==='disabled'});
 const dest=resolve(out,'games/rummy');
 if(mode==='disabled'){await assert.rejects(stat(dest),{code:'ENOENT'});return {enabled:false,art,paths:new Set(['core/rummy-release.js'])};}
 return {enabled:true,online:mode==='production-online',art,paths:await verifyLocalFiles(web,out,{online:mode==='production-online'})};
}
export async function verifyLocalFiles(web,out,{online=false}={}){
 const dest=resolve(out,'games/rummy');
 const report=JSON.parse(await readFile(resolve(dest,'local-manifest.json'),'utf8'));
 assert.equal(report.entry,'games/rummy/play/index.html');assert.equal(report.online,online);
 const names=report.files.map(x=>x.name).sort();
 assert.deepEqual(names,['ai-runtime.mjs','ai-worker-classic.js','ai-worker.mjs','ai.mjs','engine.mjs',...(online?Object.keys(ONLINE_SOURCE):['online/index.html']),'play/accessibility.mjs','play/art.js','play/entry.mjs','play/index.html','play/local.mjs','play/model.mjs','play/tabletop.css','play/tabletop.mjs','profile.json'].sort());
 async function walk(dir,prefix=''){const paths=[];for(const e of await readdir(dir,{withFileTypes:true})){const name=prefix+e.name;if(e.isDirectory())paths.push(...await walk(resolve(dir,e.name),name+'/'));else{assert.ok(e.isFile());paths.push(name)}}return paths}
 assert.deepEqual((await walk(dest)).sort(),[...names,'local-manifest.json'].sort());
 let bytes=0;for(const f of report.files){const b=await readFile(resolve(dest,f.name));assert.equal(b.length,f.bytes);assert.equal(hash(b),f.sha256);bytes+=b.length;const p=f.name.startsWith('online/')?(online?(ONLINE_SOURCE[f.name]===null?resolve(web,'core/rummy-art.js'):resolve(web,'../../packages/rummy/tabletop',ONLINE_SOURCE[f.name])):resolve(web,'scripts/rummy-online-locked.html')):f.name==='play/art.js'?resolve(web,'core/rummy-art.js'):f.name.startsWith('play/')?resolve(web,'../../packages/rummy/tabletop',f.name.slice(5)):f.name==='ai-worker-classic.js'?null:resolve(web,'../../packages/rummy',f.name);if(p)assert.deepEqual(b,await readFile(p),f.name+' source identity');}
 assert.ok(bytes<512*1024,'Rummy dedicated code allocation');
 return new Set(['core/rummy-release.js',...names.map(n=>'games/rummy/'+n),'games/rummy/local-manifest.json']);
}
