import {readFile,writeFile,mkdir,copyFile,readdir,stat} from 'node:fs/promises';
import {resolve,relative,isAbsolute,sep} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
import {publishRummyArt,verifyPublishedRummyArt} from './rummy-art-publish.mjs';
import {writeRummyTabletopFiles} from '../../../packages/rummy/tabletop/build-internal.mjs';
const hash=b=>createHash('sha256').update(b).digest('hex');
const enabled='export const RUMMY_LOCAL_ENABLED=true;\n';
const disabled='// RUM-11: source stays disabled. Only the gated publisher writes an enabled module.\nexport const RUMMY_LOCAL_ENABLED=false;\n';
export async function rummyReleaseMode(web,{env=process.env,production=false}={}){
 const mode=env.BG_RUMMY_ACTIVATION??'disabled';
 if(!['disabled','production-local'].includes(mode))throw Error('Invalid Rummy activation');
 if(mode==='disabled')return mode;
 if(!production||env.CF_PAGES!=='1'||env.CF_PAGES_BRANCH!=='main')throw Error('Rummy production local requires main Cloudflare Pages');
 const rights=JSON.parse(await readFile(resolve(web,'core/rummy-release-rights.json'),'utf8'));
 const art=JSON.parse(await readFile(resolve(web,'core/rummy-art.json'),'utf8'));
 // No environment variable can substitute for a committed rights disposition.
 if(rights.schemaVersion!==1||rights.status!=='cleared'||rights.runtimeSha256ListSha256!==art.runtimeSha256ListSha256||typeof rights.determination!=='string'||!rights.determination.trim())throw Error('RUM-01 artwork rights hold: documented determination or approved replacement required');
 return mode;
}
async function writeLocal(web,out){
 const dest=resolve(out,'games/rummy');await mkdir(dest,{recursive:true});
 const records=await writeRummyTabletopFiles(dest,{entryDir:'play',online:false});
 await mkdir(resolve(dest,'online'),{recursive:true});await copyFile(resolve(web,'scripts/rummy-online-locked.html'),resolve(dest,'online/index.html'));
 const lock=await readFile(resolve(dest,'online/index.html'));records.push({name:'online/index.html',sha256:hash(lock),bytes:lock.length});
 await mkdir(resolve(out,'core'),{recursive:true});await writeFile(resolve(out,'core/rummy-release.js'),enabled);
 await writeFile(resolve(dest,'local-manifest.json'),JSON.stringify({entry:'games/rummy/play/index.html',online:false,files:records},null,2)+'\n');
 return records;
}
export async function publishRummyLocal(web,out,options={}){
 const mode=await rummyReleaseMode(web,options);
 const art=await publishRummyArt(web,out,{publicBuild:mode==='disabled'});
 if(mode==='disabled'){await mkdir(resolve(out,'core'),{recursive:true});await writeFile(resolve(out,'core/rummy-release.js'),disabled);return {enabled:false,art:art.published};}
 return {enabled:true,art:art.published,files:await writeLocal(web,out)};
}
// Restricted candidate only: cannot place the uncleared artwork inside any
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
 const expected=mode==='production-local'?enabled:disabled;
 assert.equal(await readFile(resolve(out,'core/rummy-release.js'),'utf8'),expected);
 const art=await verifyPublishedRummyArt(web,out,{publicBuild:mode==='disabled'});
 const dest=resolve(out,'games/rummy');
 if(mode==='disabled'){await assert.rejects(stat(dest),{code:'ENOENT'});return {enabled:false,art,paths:new Set(['core/rummy-release.js'])};}
 return {enabled:true,art,paths:await verifyLocalFiles(web,out)};
}
export async function verifyLocalFiles(web,out){
 const dest=resolve(out,'games/rummy');
 const report=JSON.parse(await readFile(resolve(dest,'local-manifest.json'),'utf8'));
 assert.equal(report.entry,'games/rummy/play/index.html');assert.equal(report.online,false);
 const names=report.files.map(x=>x.name).sort();
 assert.deepEqual(names,['ai-runtime.mjs','ai-worker-classic.js','ai-worker.mjs','ai.mjs','engine.mjs','online/index.html','play/accessibility.mjs','play/art.js','play/entry.mjs','play/index.html','play/local.mjs','play/model.mjs','play/tabletop.css','play/tabletop.mjs','profile.json'].sort());
 async function walk(dir,prefix=''){const paths=[];for(const e of await readdir(dir,{withFileTypes:true})){const name=prefix+e.name;if(e.isDirectory())paths.push(...await walk(resolve(dir,e.name),name+'/'));else{assert.ok(e.isFile());paths.push(name)}}return paths}
 assert.deepEqual((await walk(dest)).sort(),[...names,'local-manifest.json'].sort());
 let bytes=0;for(const f of report.files){const b=await readFile(resolve(dest,f.name));assert.equal(b.length,f.bytes);assert.equal(hash(b),f.sha256);bytes+=b.length;const p=f.name==='online/index.html'?resolve(web,'scripts/rummy-online-locked.html'):f.name==='play/art.js'?resolve(web,'core/rummy-art.js'):f.name.startsWith('play/')?resolve(web,'../../packages/rummy/tabletop',f.name.slice(5)):f.name==='ai-worker-classic.js'?null:resolve(web,'../../packages/rummy',f.name);if(p)assert.deepEqual(b,await readFile(p),f.name+' source identity');}
 assert.ok(bytes<512*1024,'Rummy dedicated code allocation');
 return new Set(['core/rummy-release.js',...names.map(n=>'games/rummy/'+n),'games/rummy/local-manifest.json']);
}
