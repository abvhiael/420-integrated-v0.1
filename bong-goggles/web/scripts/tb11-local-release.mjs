import assert from 'node:assert/strict';
import {readFile,writeFile,readdir,mkdir,copyFile,rm} from 'node:fs/promises';
import {resolve,relative,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import {pathToFileURL} from 'node:url';
import {execFileSync} from 'node:child_process';
import {publishTarabishLocal} from './tarabish-local-publish.mjs';
import {cloudflareCredentials} from './hr10-cloudflare-credentials.mjs';
const web=resolve(import.meta.dirname,'..'),repo=resolve(web,'../..'),dist=resolve(web,'dist'),evidence=resolve(process.env.TB_LOCAL_EVIDENCE);
const canonical='https://bonggoggles.420integrated.org';
const retained=resolve(repo,'qualification/tb11/local-input');
const baselineSource='c23a616ea8757526429cc625e503a69aff3f1a2a';
const sourceCommit='5c8676e3138945d3e29032c2dd7212c9e0a73f1b';
const catalogue=['core/classics.js','core/classics-ui.js','core/games-ui.js'];
const sourcePaths=[...catalogue,'core/tarabish-release.js','scripts/tarabish-local-publish.mjs','scripts/build.mjs','scripts/tarabish-online-locked.html'];
const exactPaths=sourcePaths.map(x=>'bong-goggles/web/'+x);
const sha=b=>createHash('sha256').update(b).digest('hex');
const read=p=>readFile(p);
const json=async p=>JSON.parse(await read(p));
const save=(name,x)=>writeFile(resolve(evidence,name),JSON.stringify(x,null,2)+'\n');
const git=(...args)=>execFileSync('git',args,{cwd:repo,encoding:'utf8'}).trim();
const gitBytes=(ref,p)=>execFileSync('git',['show',ref+':bong-goggles/web/'+p],{cwd:repo,maxBuffer:64*1024*1024});
const manifest=raw=>{const m=new Map();for(const l of raw.trim().split('\n')){const v=/^([a-f0-9]{64})  \.\/(.+)$/.exec(l);assert(v,l);assert(!v[2].startsWith('/')&&!v[2].split('/').includes('..')&&!m.has(v[2]),v[2]);m.set(v[2],v[1]);}return m;};
async function inventory(dir=dist){const out=[];for(const e of await readdir(dir,{withFileTypes:true})){const p=resolve(dir,e.name);if(e.isDirectory())out.push(...await inventory(p));else{assert(e.isFile(),p);out.push(relative(dist,p));}}return out.sort();}
const readManifest=async p=>manifest((await read(p)).toString('utf8'));
async function bytesManifest(){const m=new Map();for(const p of await inventory())m.set(p,sha(await read(resolve(dist,p))));return m;}
const manifestText=m=>[...m].sort(([a],[b])=>a<b?-1:a>b?1:0).map(([p,h])=>h+'  ./'+p).join('\n')+'\n';
const assertManifest=(a,b)=>assert.equal(manifestText(a),manifestText(b),'Package manifest differs');
function checkSource(source){
 git('fetch','--no-tags','origin','refs/heads/main:refs/remotes/origin/main');
 git('cat-file','-e',source+'^{commit}');
 git('merge-base','--is-ancestor',source,'refs/remotes/origin/main');
 git('merge-base','--is-ancestor',baselineSource,source);
 const delta=git('diff','--no-renames','--name-only',baselineSource,source,'--','bong-goggles/web','packages/tarabish',':(exclude)bong-goggles/web/assets/games/a-buds-life/**').split('\n').filter(Boolean);
 if(!delta.length)return 'baseline';
 assert.deepEqual([...delta].sort(),[...exactPaths].sort(),'Unrelated runtime source changes require fresh reconciliation');
 for(const p of sourcePaths)assert(gitBytes(source,p).equals(gitBytes(sourceCommit,p)),p+' exact authorized local source');
 return 'local';
}
async function verifyServed(origin,m,source){
 const paths=[...m.keys()].sort(),errors=[],witnesses=[];let next=0;
 await Promise.all(Array.from({length:12},async()=>{for(;;){const i=next++;if(i>=paths.length)return;const p=paths[i];try{const local=await read(resolve(dist,p));assert.equal(sha(local),m.get(p),p+' local manifest');
 if(p==='_headers'){assert(local.equals(gitBytes(source,p)),p+' source identity');witnesses.push({path:p,mode:'source-control',sha256:m.get(p)});continue;}
 const remote=await liveBytes(origin,p),mode=sameBytes(remote,local,p);assert(mode,p+' served bytes differ');
 witnesses.push({path:p,mode,sha256:m.get(p)});
 }catch(e){errors.push({path:p,error:e.message});}}}));
 return {status:errors.length?'FAIL':'PASS',source,origin,files:paths.length,verified:witnesses.length,witnesses:witnesses.sort((a,b)=>a.path.localeCompare(b.path)),errors};
}
async function pages(){
 const {token,account}=cloudflareCredentials();const r=await fetch('https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/bonggoggles',{headers:{Authorization:'Bearer '+token,Accept:'application/json'},signal:AbortSignal.timeout(30000)});const j=await r.json();assert(r.ok&&j.success,'Pages project metadata unavailable HTTP '+r.status);const p=j.result,c=p.canonical_deployment;
 assert.equal(p.name,'bonggoggles');assert.equal(p.production_branch,'main');assert(p.domains.includes('bonggoggles.420integrated.org'));assert.equal(c.latest_stage.status,'success');
 assert.match(c.id,/^[0-9a-f-]{36}$/i);const url=new URL(c.url);assert.equal(url.protocol,'https:');assert.match(url.hostname,/^[a-z0-9-]+\.bonggoggles\.pages\.dev$/);assert.equal(url.pathname,'/');const source=c.deployment_trigger?.metadata?.commit_hash;assert.match(source??'',/^[0-9a-f]{40}$/i);
 return {deployment:c.id,url:url.origin,source,domains:p.domains,productionBranch:p.production_branch,environmentNames:Object.keys(p.deployment_configs.production.env_vars??{}).sort()};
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

async function recover(){
 const receipt=await json(resolve(retained,'RECEIPT.json')),base=await readManifest(resolve(retained,'RECONCILED.sha256'));
 assert.equal(receipt.status,'FRONTEND_QUALIFIED_PRODUCTION_HELD');assert.equal(receipt.deployment.source,baselineSource);assert.equal(receipt.artifacts['tb11-reconciled-canonical-package'].id,18090877506);
 assert.equal(base.size,2225);assertManifest(await bytesManifest(),base);
 const current=await pages();await save('PAGES-BEFORE.json',current);assert.equal(checkSource(current.source),'baseline','Local publication already exists or current source is not the baseline');
 const proof=await verifyServed(current.url,base,current.source);await save('CANONICAL-WITNESSES.json',proof);assert.deepEqual(proof.errors,[],'Canonical baseline has changed');
 const runtime=await read(resolve(dist,'runtime-config.json'));assert(runtime.equals(await liveBytes(current.url,'runtime-config.json')));
 await save('BASELINE.json',{status:'PASS',...current,files:base.size,verified:proof.verified,packageArtifact:18090877506,sourceOnlyDriftAllowed:'unpublished A Bud’s Life artwork',productionModified:false});
 console.log('TB11 LOCAL BASELINE PASS',current.deployment,current.source,base.size);
}
async function snapshot(){
 const {renderGameCatalogue}=await import(pathToFileURL(resolve(dist,'core/games-ui.js')).href);
 const {renderClassicsCatalogue}=await import(pathToFileURL(resolve(dist,'core/classics-ui.js')).href);
 const filter=html=>(html.match(/<article\b[\s\S]*?<\/article>/g)??[]).filter(x=>!x.includes('href="/games/tarabish"'));
 await save('CATALOGUE-'+process.argv[3]+'.json',{games:filter(renderGameCatalogue()),classics:filter(renderClassicsCatalogue())});
}
async function assemble(){
 const before=await readManifest(resolve(retained,'RECONCILED.sha256')),qualified=await readManifest(resolve(retained,'PACKAGE.sha256'));
 assertManifest(await bytesManifest(),before);
 const tmp=resolve(evidence,'disabled-fixture');await rm(tmp,{recursive:true,force:true});
 assert.deepEqual(await publishTarabishLocal(web,tmp,{activation:'disabled',production:true}),{enabled:false});
 await assert.rejects(()=>publishTarabishLocal(web,tmp,{activation:'restricted-acceptance',production:true}),/TB-11/);
 await assert.rejects(()=>publishTarabishLocal(web,tmp,{activation:'production-local',production:false}),/TB-11/);
 await assert.rejects(()=>publishTarabishLocal(web,tmp,{activation:'production',production:true}),/Invalid/);
 for(const p of catalogue)await copyFile(resolve(web,p),resolve(dist,p));
 assert((await publishTarabishLocal(web,dist,{activation:'production-local',production:true})).enabled);
 const now=await bytesManifest(),changed=[...now.keys()].filter(p=>before.get(p)!==now.get(p)),removed=[...before.keys()].filter(p=>!now.has(p));
 assert.deepEqual(removed,[]);const allowed=p=>catalogue.includes(p)||p==='core/tarabish-release.js'||p.startsWith('games/tarabish/');
 assert(changed.every(allowed),'Unrelated publication delta');assert.equal(now.get('runtime-config.json'),before.get('runtime-config.json'));
 const frozen=[...qualified.keys()].filter(p=>p.startsWith('games/tarabish/')&&p!=='games/tarabish/online/index.html');
 assert.equal(frozen.length,9);for(const p of frozen)assert.equal(now.get(p),qualified.get(p),p+' qualified runtime changed');
 const lock=await read(resolve(dist,'games/tarabish/online/index.html'));assert(lock.equals(await read(resolve(web,'scripts/tarabish-online-locked.html'))));
 assert(lock.toString().includes("script-src 'none'")&&lock.toString().includes("connect-src 'none'")&&!/<script\b/i.test(lock.toString()));
 await writeFile(resolve(evidence,'PACKAGE.sha256'),manifestText(now));await save('PACKAGE-DELTA.json',{status:'PASS',baselineFiles:before.size,files:now.size,changed,removed,unrelatedDifferences:0,retainedQualifiedLocalFiles:frozen,onlineLocked:true,productionMultiplayer:false});
 console.log('TB11 LOCAL OVERLAY PASS',JSON.stringify({before:before.size,files:now.size,changed:changed.length,frozen:frozen.length}));
}
async function verifyCandidate(){
 assert.deepEqual(await json(resolve(evidence,'CATALOGUE-before.json')),await json(resolve(evidence,'CATALOGUE-after.json')),'Existing game tiles changed');
 const {renderGameCatalogue,renderClassicGamePage}=await import(pathToFileURL(resolve(dist,'core/games-ui.js')).href);
 const {renderClassicsCatalogue}=await import(pathToFileURL(resolve(dist,'core/classics-ui.js')).href);
 for(const html of [renderGameCatalogue(),renderClassicsCatalogue(),renderClassicGamePage('tarabish',{screen:'intro'})]){
  assert(html.includes('/games/tarabish/play/'));assert(!html.includes('/games/tarabish/online/'));assert(!html.includes('Local and online · no wallet')||!html.match(/<article\b[^>]*>[\s\S]*?<\/article>/g)?.find(x=>x.includes('href="/games/tarabish"')&&x.includes('Local and online · no wallet')));
 }
 const release=await import(pathToFileURL(resolve(dist,'core/tarabish-release.js')).href);assert(release.TB_LOCAL_ENABLED&&release.TB_LOCAL_ONLY);
 await save('CATALOGUE.json',{status:'PASS',existingTilesIdentical:true,local:'/games/tarabish/play/',onlineLinks:false,localOnly:true});
}
async function before(){
 const current=await pages(),kind=checkSource(current.source);
 const prior=await json(resolve(evidence,'BASELINE.json')),base=await readManifest(resolve(retained,'RECONCILED.sha256')),candidate=await readManifest(resolve(evidence,'PACKAGE.sha256'));
 // If another artwork-only deployment appeared, prove the same source/bytes for
 // critical shared files and runtime; the full equivalent baseline was already verified.
 const expect=kind==='local'?candidate:base;
 const paths=[...catalogue,'core/tarabish-release.js','runtime-config.json','core/potopoly-board.js','core/potopoly-dice.js','core/potopoly-local-ui.js','core/potopoly-table.css','core/canasta-release.js','assets/games/tarabish/asset-manifest.json'];
 for(const p of paths)assert.equal(sha(await liveBytes(current.url,p)),expect.get(p),p+' freshness witness');
 await save('PREDEPLOY.json',{status:'PASS',...current,kind,priorDeployment:prior.deployment,sourceCompatible:true,packageWitnesses:paths,productionMultiplayer:false});
 console.log('TB11 LOCAL PREDEPLOY PASS',current.deployment,kind);
}
async function live(){
 const current=await pages();await save('PAGES-OBSERVED.json',current);
 assert.equal(checkSource(current.source),'local','Canonical release source missing local-only integration');
 const m=await readManifest(resolve(evidence,'PACKAGE.sha256'));assertManifest(await bytesManifest(),m);
 const delta=await json(resolve(evidence,'PACKAGE-DELTA.json'));
 const paths=[...new Set([...delta.changed,...catalogue,'runtime-config.json','core/canasta-release.js','core/potopoly-board.js','assets/games/tarabish/asset-manifest.json'])];
 const records=[];
 for(const p of paths){
   const local=await read(resolve(dist,p)),immutable=await liveBytes(current.url,p);
   const record={path:p,expected:sha(local),immutable:sha(immutable),immutableMode:sameBytes(immutable,local,p),observations:[]};
   records.push(record);
   await save('LIVE-IDENTITY.json',{deployment:current.deployment,source:current.source,records});
   assert(record.immutableMode,p+' immutable deployed bytes differ from retained package');
   let matched=false;
   for(let attempt=0;attempt<4;attempt++){
     const remote=await liveBytes(canonical,p),mode=sameBytes(remote,local,p);
     record.observations.push({attempt:attempt+1,sha256:sha(remote),mode});
     await save('LIVE-IDENTITY.json',{deployment:current.deployment,source:current.source,records});
     if(mode){matched=true;break;}
     if(attempt<3)await new Promise(resolve=>setTimeout(resolve,3000*(attempt+1)));
   }
   assert(matched,p+' canonical bytes differ from immutable qualified package after bounded rechecks');
 }
 const online=(await liveBytes(canonical,'games/tarabish/online/index.html')).toString();assert(online.includes('Authenticated online multiplayer is deferred')&&online.includes("connect-src 'none'")&&!/<script\b(?![^>]*static\.cloudflareinsights\.com)/i.test(online),'Online route not fail closed');
 const final=await pages();assert.equal(checkSource(final.source),'local');assert.equal(final.deployment,current.deployment,'Canonical deployment changed during live byte qualification; retain the individual observations');
 await save('PAGES-AFTER.json',{status:'PASS',...current,verifiedPaths:paths,localProduction:true,productionMultiplayer:false,reusedQualifiedArtifact:18095950970,republication:false});
 console.log('TB11 LOCAL CANONICAL RELEASE PASS',current.deployment,current.source,records.length);
}
await mkdir(evidence,{recursive:true});
const mode=process.argv[2];if(mode==='recover')await recover();else if(mode==='snapshot')await snapshot();else if(mode==='assemble')await assemble();else if(mode==='verify-candidate')await verifyCandidate();else if(mode==='before')await before();else if(mode==='live')await live();else throw Error('Unknown local release stage');
