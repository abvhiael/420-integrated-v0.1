import assert from 'node:assert/strict';
import {readFile,writeFile,readdir,mkdir,copyFile,rm} from 'node:fs/promises';
import {resolve,relative,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import {pathToFileURL} from 'node:url';
import {execFileSync} from 'node:child_process';
import {publishTarabishLocal,TARABISH_RELEASE_EVIDENCE} from './tarabish-local-publish.mjs';
import {publishTarabishArt,verifyPublishedTarabishArt,inventoryTarabish} from './tarabish-art-publish.mjs';
import {cloudflareCredentials} from './hr10-cloudflare-credentials.mjs';
const web=resolve(import.meta.dirname,'..'),repo=resolve(web,'../..'),dist=resolve(web,'dist'),evidence=resolve(process.env.TB11_EVIDENCE);
const canonical='https://bonggoggles.420integrated.org';
const recovery={recoverySource:'2a9c154e25a6048a432cff2c8aa3e174b0262292',recoveryArtifact:17988801965,recoveryDigest:'bb04b6347fedeb4f13ba456c2bb742e43a49159e6052e06cd39efed99145a56a'};
const baseline=Object.freeze(recovery);
const baseDir=resolve(repo,'qualification/ca09/run-52141887650/candidate');
const sha=b=>createHash('sha256').update(b).digest('hex');
const read=p=>readFile(p);
const json=async p=>JSON.parse(await read(p));
const save=(name,x)=>writeFile(resolve(evidence,name),JSON.stringify(x,null,2)+'\n');
const git=(...args)=>execFileSync('git',args,{cwd:repo,encoding:'utf8'}).trim();
const catalogue=['core/classics.js','core/classics-ui.js','core/games-ui.js'];
const core=['core/tarabish-art.js','core/tarabish-online.js','core/tarabish-online-entry.js','core/tarabish-online.css'];
const manifest=raw=>{const m=new Map();for(const l of raw.trim().split('\n')){const match=/^([a-f0-9]{64})  \.\/(.+)$/.exec(l);assert(match,l);const p=match[2];assert(!p.startsWith('/')&&!p.split('/').includes('..')&&!m.has(p),p);m.set(p,match[1]);}return m;};
async function inventory(dir=dist){const out=[];for(const e of await readdir(dir,{withFileTypes:true})){const p=resolve(dir,e.name);if(e.isDirectory())out.push(...await inventory(p));else{assert(e.isFile(),p);out.push(relative(dist,p));}}return out.sort();}
async function bytesAt(origin,path){const r=await fetch(origin+'/'+path,{cache:'no-store',redirect:'error',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200,origin+'/'+path);return Buffer.from(await r.arrayBuffer());}
async function pages(){
 const {token,account}=cloudflareCredentials();const r=await fetch('https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/bonggoggles',{headers:{Authorization:'Bearer '+token,Accept:'application/json'},signal:AbortSignal.timeout(30000)});const j=await r.json();assert(r.ok&&j.success,'Pages project metadata unavailable HTTP '+r.status);const p=j.result,c=p.canonical_deployment;
 assert.equal(p.name,'bonggoggles');assert.equal(p.production_branch,'main');assert(p.domains.includes('bonggoggles.420integrated.org'));assert.equal(c.latest_stage.status,'success');
 assert.match(c.id,/^[0-9a-f-]{36}$/i);const url=new URL(c.url);assert.equal(url.protocol,'https:');assert.match(url.hostname,/^[a-z0-9-]+\.bonggoggles\.pages\.dev$/);assert.equal(url.pathname,'/');const source=c.deployment_trigger?.metadata?.commit_hash;assert.match(source??'',/^[0-9a-f]{40}$/i);
 return {deployment:c.id,url:url.origin,source,domains:p.domains,productionBranch:p.production_branch,environmentNames:Object.keys(p.deployment_configs.production.env_vars??{}).sort()};
}
function confirmSource(source){
 // Read only: fetch current main, including commits made after the workflow checkout.
 // The release candidate remains pinned to its original GITHUB_SHA.
 git('fetch','--no-tags','origin','refs/heads/main:refs/remotes/origin/main');
 git('cat-file','-e',source+'^{commit}');
 git('merge-base','--is-ancestor',source,'refs/remotes/origin/main');
 git('merge-base','--is-ancestor',baseline.recoverySource,source);
}
async function inspect(){
 const current=await pages();await save('PAGES-BEFORE.json',current);
 confirmSource(current.source);
 const first=await liveBytes(current.url,'runtime-config.json');
 const cfg=JSON.parse(first);assert.equal(cfg.environment,'production');assert.equal(cfg.socialApiUrl,'https://bonggoggles-social.onrender.com');assert(cfg.features.accountSocial&&cfg.features.classicRooms&&cfg.features.classicCommunications);
 // The immutable deployment is the qualification authority. A later canonical
 // deployment does not invalidate successful verification of this snapshot.
 await save('RUNTIME-BEFORE.json',cfg);await writeFile(resolve(evidence,'RUNTIME-BEFORE.raw'),first);
 console.log('TB11 DYNAMIC CANONICAL PIN',JSON.stringify({deployment:current.deployment,source:current.source,url:current.url}));
}
const gitBytes=(ref,p)=>execFileSync('git',['show',ref+':bong-goggles/web/'+p],{cwd:repo,maxBuffer:64*1024*1024});
const copied=[...catalogue,...core,'core/tarabish-release.js'];
const potopoly=['core/potopoly-board.js','core/potopoly-dice.js','core/potopoly-local-ui.js','core/potopoly-table.css'];
function proof(state){
 const diff=git('diff','--no-renames','--name-only',baseline.recoverySource,state.source,'--','bong-goggles/web').split('\n').filter(Boolean).map(p=>p.slice('bong-goggles/web/'.length));
 const permitted=p=>copied.includes(p)||p.startsWith('assets/games/tarabish/')||p.startsWith('assets/games/a-buds-life/')||p.startsWith('test/')||p==='scripts/build.mjs'||p==='scripts/qualify-web.mjs'||/^scripts\/(?:qualify-tb08-|qualify-tb09-|tarabish-|tb09-atspi)/.test(p);
 assert(diff.every(permitted),diff.filter(p=>!permitted(p)).join(', '));assert(diff.filter(p=>p.startsWith('core/')).every(p=>copied.includes(p)),'Unrelated runtime core source delta');
 const original=gitBytes(baseline.recoverySource,'scripts/build.mjs').toString(),next=gitBytes(state.source,'scripts/build.mjs').toString();
 const strip=s=>s.split('\n').filter(l=>!/^(import \{publishTarabish(?:Art|Local)\}|await publishTarabish(?:Art|Local)\()/.test(l)).join('\n');
 assert.equal(strip(original),strip(next),'Non-Tarabish publication recipe changed');assert(!next.includes('a-buds-life'),'Artwork upload is not an unpublished source-only delta');
 return diff;
}
async function liveBytes(origin,path){
 let u=path==='index.html'?origin+'/':origin+'/'+path.replace(/\/index\.html$/,'/');
 for(let i=0;i<3;i++){
   const r=await fetch(u,{cache:'no-store',redirect:'manual',signal:AbortSignal.timeout(45000)});
   if([429,502,503,504].includes(r.status)&&i<2){await new Promise(resolve=>setTimeout(resolve,1000*(i+1)));continue;}
   if([301,302,307,308].includes(r.status)){const next=new URL(r.headers.get('location'),u);assert.equal(next.origin,origin,'Cross-origin redirect');u=next.href;continue;}
   assert.equal(r.status,200,path+' immutable response');return Buffer.from(await r.arrayBuffer());
 }throw Error('Redirect limit: '+path);
}
function sameBytes(actual,expected,path){
 if(actual.equals(expected))return 'exact';
 if(!path.endsWith('.html'))return null;
 const text=actual.toString('utf8');
 // Cloudflare may append its own analytics beacon to served HTML; do not package it.
 const cleaned=text.replace(/<script\b(?=[^>]*\bsrc=["']https:\/\/static\.cloudflareinsights\.com\/beacon\.min\.js[^"']*["'])[^>]*>\s*<\/script>/g,'');
 const want=expected.toString('utf8');return cleaned===want?'cloudflare-beacon-only':cleaned.replace(/\n(?=<\/body>)/g,'')===want?'cloudflare-beacon-only-with-injected-newline':null;
}
async function reconcile(){
 const state=await json(resolve(evidence,'PAGES-BEFORE.json')),changes=proof(state);
 const previous=manifest(await readFile(resolve(baseDir,'package.sha256'),'utf8'));
 assert.deepEqual(await inventory(),[...previous.keys()].sort());
 for(const [path,digest] of previous)assert.equal(sha(await read(resolve(dist,path))),digest,path+' retained recovery ZIP');
 // The pinned canonical recipe copies core and publishes only the Tarabish
 // art addition. Reconstitute that exact inventory, not a general web build.
 for(const path of copied){const bytes=gitBytes(state.source,path);await mkdir(dirname(resolve(dist,path)),{recursive:true});await writeFile(resolve(dist,path),bytes);}
 for(const path of potopoly){const source=gitBytes(state.source,path);const actual=await liveBytes(state.url,path);assert(actual.equals(source),path+' live/source identity');await writeFile(resolve(dist,path),source);}
 assert((await read(resolve(dist,'_headers'))).equals(gitBytes(state.source,'_headers')),'Deployment-control header file source identity');
 await writeFile(resolve(dist,'runtime-config.json'),await read(resolve(evidence,'RUNTIME-BEFORE.raw')));
 assert.equal(git('diff','--name-only',state.source,'HEAD','--','bong-goggles/web/assets/games/tarabish','bong-goggles/web/scripts/tarabish-art-publish.mjs','bong-goggles/web/scripts/tarabish-card-repair.mjs','bong-goggles/web/core/tarabish-art.js'),'','Artwork source changed after canonical deployment');
 await publishTarabishArt(web,dist);const art=await verifyPublishedTarabishArt(web,dist);assert.equal(art.sourceCount,94);assert.equal(art.count,90);
 const files=await inventory();const newFiles=files.filter(p=>!previous.has(p)),removed=[...previous.keys()].filter(p=>!files.includes(p));assert.deepEqual(removed,[]);assert(newFiles.every(p=>copied.includes(p)||p.startsWith('assets/games/tarabish/')));
 const hashes=new Map(),witnesses=[],errors=[];let next=0;
 await Promise.all(Array.from({length:12},async()=>{for(;;){const i=next++;if(i>=files.length)return;const path=files[i];try{const local=await read(resolve(dist,path));hashes.set(path,sha(local));if(path==='_headers'){witnesses.push({path,mode:'pinned-deployment-source',sha256:sha(local)});continue;}
   const remote=await liveBytes(state.url,path);const mode=sameBytes(remote,local,path);assert(mode,path+' retained/source bytes differ from actual immutable deployment');witnesses.push({path,mode,sha256:sha(local)});
 }catch(e){errors.push({path,error:e.message});}}}));
 await save('RECOVERY-WITNESSES.json',{status:errors.length?'FAIL':'PASS',deployment:state.deployment,files:files.length,witnesses:witnesses.sort((a,b)=>a.path.localeCompare(b.path)),errors});assert.deepEqual(errors,[],'Canonical recovery failed; do not substitute older package');
 const current=await pages();
 let canonicalWitnesses=0,canonicalChanged=current.deployment!==state.deployment;
 if(!canonicalChanged){
   const paths=[...copied,'runtime-config.json',...potopoly,'assets/games/tarabish/asset-manifest.json'];
   let mismatch=null;
   for(const path of paths){if(!(await liveBytes(canonical,path)).equals(await read(resolve(dist,path)))){mismatch=path;break;}canonicalWitnesses++;}
   const after=await pages();canonicalChanged=after.deployment!==state.deployment;
   if(!canonicalChanged)assert.equal(mismatch,null,'Canonical witness differs: '+mismatch);
 }
 await save('CANONICAL-FRESHNESS.json',{pinned:state,observed:await pages(),canonicalChanged,canonicalWitnesses,publicationAllowed:false,recheckRequiredBeforePublication:true});
 const updated=files.filter(p=>previous.get(p)!==hashes.get(p));assert(updated.every(p=>copied.includes(p)||potopoly.includes(p)||p==='runtime-config.json'||p.startsWith('assets/games/tarabish/')));
 await writeFile(resolve(evidence,'RECONCILED.sha256'),files.map(p=>hashes.get(p)+'  ./'+p).join('\n')+'\n');
 await save('CANONICAL.json',{status:'PASS',...state,baseline,canonicalChanged,canonicalWitnesses,sourceDifferences:changes,previousFiles:previous.size,files:files.length,newFiles,updated,removed,art,verified:witnesses.length,unrelatedRebuild:false,productionModified:false});
 console.log('TB11 CANONICAL RECOVERY PASS',JSON.stringify({files:files.length,previous:previous.size,updated:updated.length,witnesses:witnesses.length,art}));
}
async function snapshot(){const {renderGameCatalogue}=await import(pathToFileURL(resolve(dist,'core/games-ui.js')).href);const {renderClassicsCatalogue}=await import(pathToFileURL(resolve(dist,'core/classics-ui.js')).href);const filter=html=>html.match(/<article\b[\s\S]*?<\/article>/g)?.filter(x=>!x.includes('href="/games/tarabish"'));const games=filter(renderGameCatalogue()),classics=filter(renderClassicsCatalogue());assert(games?.length>10&&classics?.length>10);await save('CATALOGUE-'+process.argv[3]+'.json',{games,classics});}
async function assemble(){const before=manifest(await readFile(resolve(evidence,'RECONCILED.sha256'),'utf8'));const original=await inventory();assert.deepEqual(original,[...before.keys()].sort());for(const p of original)assert.equal(sha(await read(resolve(dist,p))),before.get(p),p+' original');const cfg=await json(resolve(dist,'runtime-config.json'));assert.deepEqual(cfg,await json(resolve(evidence,'RUNTIME-BEFORE.json')));
 const tmp=resolve(evidence,'disabled-fixture');await rm(tmp,{recursive:true,force:true});assert.deepEqual(await publishTarabishLocal(web,tmp),{enabled:false});for(const options of [{activation:'production'},{activation:'production',production:true,authenticated:true},{activation:'production',production:true,authorization:TARABISH_RELEASE_EVIDENCE},{activation:'restricted-acceptance',production:true}])await assert.rejects(()=>publishTarabishLocal(web,tmp,options),/TB-11/);
 for(const p of [...catalogue,...core]){await mkdir(dirname(resolve(dist,p)),{recursive:true});await copyFile(resolve(web,p),resolve(dist,p));}
 const art=(await json(resolve(evidence,'CANONICAL.json'))).art;
 await publishTarabishLocal(web,dist,{activation:'production',production:true,authorization:TARABISH_RELEASE_EVIDENCE,authenticated:!!(cfg.features.accountSocial&&cfg.features.classicRooms&&cfg.features.classicCommunications)});
 const files=await inventory();const now=new Map();for(const p of files)now.set(p,sha(await read(resolve(dist,p))));const changed=files.filter(p=>before.get(p)!==now.get(p)),removed=[...before.keys()].filter(p=>!now.has(p));
 const allowed=p=>catalogue.includes(p)||core.includes(p)||p==='core/tarabish-release.js'||p.startsWith('games/tarabish/')||p.startsWith('assets/games/tarabish/');
 assert.deepEqual(removed,[]);assert(changed.every(allowed),changed.filter(p=>!allowed(p)).join(', '));assert.equal(now.get('runtime-config.json'),before.get('runtime-config.json'));
 await writeFile(resolve(evidence,'PACKAGE.sha256'),[...now].sort(([a],[b])=>a<b?-1:a>b?1:0).map(([p,h])=>h+'  ./'+p).join('\n')+'\n');
 await save('PACKAGE-DELTA.json',{status:'PASS',baseline:await json(resolve(evidence,'PAGES-BEFORE.json')),source:git('rev-parse','HEAD'),previousFiles:before.size,files:files.length,changed,removed,unchanged:files.length-changed.length,unrelatedDifferences:0,art});
 console.log('TB11 RETAINED PRODUCTION PACKAGE OVERLAY PASS',JSON.stringify({previousFiles:before.size,files:files.length,changed:changed.length,art}));
}
async function verifyCandidate(){assert.deepEqual(await json(resolve(evidence,'CATALOGUE-before.json')),await json(resolve(evidence,'CATALOGUE-after.json')),'Existing game tiles changed');const {renderGameCatalogue,renderClassicGamePage}=await import(pathToFileURL(resolve(dist,'core/games-ui.js')).href);const {renderClassicsCatalogue}=await import(pathToFileURL(resolve(dist,'core/classics-ui.js')).href);for(const html of [renderGameCatalogue(),renderClassicsCatalogue(),renderClassicGamePage('tarabish',{screen:'intro'})]){assert(html.includes('/games/tarabish/play/'));assert(html.includes('/games/tarabish/online/'));}assert(renderClassicGamePage('tarabish',{screen:'intro'}).includes('Production release'));
 const release=await import(pathToFileURL(resolve(dist,'core/tarabish-release.js')).href);assert(release.TB_LOCAL_ENABLED&&release.TB_PRODUCTION_ENABLED);await save('CATALOGUE.json',{status:'PASS',existingTilesIdentical:true,local:'/games/tarabish/play/',online:'/games/tarabish/online/'});}
async function verifyBefore(){const current=await pages(),prior=await json(resolve(evidence,'PAGES-BEFORE.json'));assert.equal(current.deployment,prior.deployment,'Canonical Pages deployment changed; rebase or prove equivalent package before publication');assert.equal(current.source,prior.source);const r=await fetch('https://bonggoggles-social.onrender.com/social-api/tarabish-readiness',{cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200,'Backend not ready; do not publish');const v=await r.json();assert(v.ready&&v.tarabishProduction&&v.workerReady);assert.equal(v.rulesVersion,'v1');assert.equal(v.rulesHash,'5c8a407ee2eb505ec6bb1dc36e8bef5a86a77400bc2ecf7f53ad333b93a4ff2c');assert.equal(v.toolchain,'go1.26.12');assert.equal(v.releaseAuthorization,TARABISH_RELEASE_EVIDENCE);await save('BACKEND-READINESS.json',v);}
async function verifyLive(){const p=await pages();assert.notEqual(p.deployment,(await json(resolve(evidence,'PAGES-BEFORE.json'))).deployment);assert.equal(p.source,process.env.TB11_DEPLOY_SHA);const delta=await json(resolve(evidence,'PACKAGE-DELTA.json'));const m=manifest(await readFile(resolve(evidence,'PACKAGE.sha256'),'utf8'));for(const path of [...new Set([...delta.changed.filter(x=>!x.endsWith('.html')), ...catalogue,'runtime-config.json'])]){assert.equal(sha(await bytesAt(canonical,path)),m.get(path),path+' live identity');}for(const path of ['games/tarabish/play/index.html','games/tarabish/online/index.html','games/tarabish/play/rules.html']){const b=(await bytesAt(canonical,path)).toString();assert(b.includes('Tarabish'),path);assert(b.includes('Content-Security-Policy')||path.endsWith('rules.html'),path);}await save('PAGES-AFTER.json',p);}
await mkdir(evidence,{recursive:true});
const mode=process.argv[2];if(mode==='inspect')await inspect();else if(mode==='reconcile')await reconcile();else if(mode==='snapshot')await snapshot();else if(mode==='assemble')await assemble();else if(mode==='verify-candidate')await verifyCandidate();else if(mode==='verify-before')await verifyBefore();else if(mode==='verify-live')await verifyLive();else throw Error('unknown TB11 stage');
