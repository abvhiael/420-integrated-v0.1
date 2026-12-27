import assert from 'node:assert/strict';
import {readFile,writeFile,readdir,mkdir,copyFile,stat} from 'node:fs/promises';
import {resolve,dirname,relative,extname} from 'node:path';
import {createHash} from 'node:crypto';
import {execFileSync} from 'node:child_process';
import {cloudflareCredentials} from './hr10-cloudflare-credentials.mjs';

const root=resolve('.'),dist=resolve('dist'),evidence=resolve(process.env.CA09_EVIDENCE);
const origin='https://bonggoggles.420integrated.org';
const sha=b=>createHash('sha256').update(b).digest('hex');
const load=async p=>JSON.parse(await readFile(p,'utf8'));
const save=async(p,x)=>writeFile(p,JSON.stringify(x,null,2)+'\n');
const git=(...args)=>execFileSync('git',args,{encoding:'utf8'}).trim();
const bases=[
 {archive:'qualification/ptux03/run-52062683572',archiveCommit:'5d4c3d212d2175da4028726c5fd2543314729de2',source:'dd3b7c4fb2ae0ca25d8b3735f3c4ce0ac80eaf42',artifact:'17957660244',digest:'0e56d8703a18d61c8d0f9cbf18845e08c751bf155494e0f8494a94dbc87d7b4a'},
 {archive:'qualification/ptux02/publication-52048706516',archiveCommit:'d5ec50f2c2198ee3e0097ee08751a98529111dc5',source:'b0252883f0c2c4d6123eab2fdee945965e8b6f5d',artifact:'17949254860',digest:'0f9244d6e4c5cfc579ad63f9c893f97c9a5296a4b09f60f8af53b1ffd5942a54'}
];
const archive=b=>resolve(root,'../..',b.archive);
function manifest(s){const result=new Map();for(const l of s.trim().split('\n')){const m=/^([0-9a-f]{64})  \.\/(.+)$/.exec(l);assert.ok(m,'Malformed package manifest');assert.ok(!result.has(m[2])&&!m[2].split('/').includes('..')&&!m[2].startsWith('/'),m[2]);result.set(m[2],m[1]);}return result;}
const catalogue=['core/classics.js','core/classics-ui.js','core/games-ui.js'];
function sourceOnly(p){return p.startsWith('bong-goggles/web/assets/games/a-buds-life/reference/')||p.startsWith('bong-goggles/web/test/')||['bong-goggles/web/scripts/qualify-ca08-release.mjs','bong-goggles/web/scripts/qualify-ca08-simulation.mjs','bong-goggles/web/scripts/qualify-ca08-summary.mjs'].includes(p);}
async function baseline(b){
 assert.equal(git('rev-parse','HEAD:'+b.archive),git('rev-parse',b.archiveCommit+':'+b.archive),'retained archive tree');
 const p=archive(b),r=await load(resolve(p,'RECEIPT.json')),a=await load(resolve(p,'PACKAGE-RECEIPT.json'));
 assert.equal(String(a.artifact),b.artifact);assert.equal(a.digest.replace(/^sha256:/,''),b.digest);
 assert.equal(a.source,b.source);assert.equal(a.result,'success');
 assert.ok(r.publication==='success'||r.tabletop==='success');
 const m=manifest(await readFile(resolve(p,'package.sha256'),'utf8'));assert.equal(m.size,2125);
 return m;
}
async function current(){
 const {token,account}=cloudflareCredentials();
 const response=await fetch('https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/bonggoggles',{headers:{Authorization:'Bearer '+token,Accept:'application/json'},signal:AbortSignal.timeout(30000)});
 const j=await response.json();assert.ok(response.ok&&j.success,'Pages project metadata unavailable');
 const p=j.result,c=p.canonical_deployment;assert.equal(p.name,'bonggoggles');assert.equal(p.production_branch,'main');assert.ok(p.domains.includes('bonggoggles.420integrated.org'));assert.equal(c.latest_stage?.status,'success');
 const source=c.deployment_trigger?.metadata?.commit_hash;assert.match(source??'',/^[0-9a-f]{40}$/i,'Missing full canonical source SHA');
 git('cat-file','-e',source+'^{commit}');
 const url=new URL(c.url);assert.equal(url.protocol,'https:');assert.match(url.hostname,/^[a-z0-9-]+\.bonggoggles\.pages\.dev$/);
 return {deployment:c.id,url:url.origin,source,domain:origin,variableNames:Object.keys(p.deployment_configs.production.env_vars).sort()};
}
async function select(mode){
 const state=await current(),old=await load(resolve(evidence,'pages-before.json')),cfg=await load(resolve(evidence,'previous-runtime.json'));
 assert.deepEqual(state.variableNames,old.variableNames);
 const maps=await Promise.all(bases.map(baseline));
 assert.deepEqual([...maps[0].keys()].sort(),[...maps[1].keys()].sort());
 const diff=[...maps[0]].filter(([p,h])=>maps[1].get(p)!==h).map(([p])=>p);
 assert.equal(diff.length,4,'Expected exact retained package delta');
 const witnesses=[...new Set([...diff,...catalogue,'runtime-config.json'])];
 const actual=new Map();
 for(const p of witnesses){
  let digest;
  for(const endpoint of [origin,state.url]){
   const r=await fetch(endpoint+'/'+p,{cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200,p);assert.equal(new URL(r.url).origin,endpoint);
   const b=Buffer.from(await r.arrayBuffer()),h=sha(b);
   if(p==='runtime-config.json')assert.deepEqual(JSON.parse(b),cfg);
   if(digest)assert.equal(h,digest,p+' canonical and immutable deployment differ');digest=h;
  }
  actual.set(p,digest);
 }
 const matches=[];
 for(let i=0;i<bases.length;i++){
  const b=bases[i],m=maps[i];
  if(witnesses.some(p=>actual.get(p)!==m.get(p)))continue;
  const changes=git('diff','--no-renames','--name-only',b.source,state.source,'--','bong-goggles/web').split('\n').filter(Boolean);
  // A retained package may precede staged Canasta work; it must agree with
  // actual production on every unrelated runtime source.
  if(changes.some(p=>!sourceOnly(p)&&!p.startsWith('bong-goggles/web/core/canasta-')))continue;
  matches.push({...b,sourceDifferences:changes});
 }
 assert.equal(matches.length,1,'Current canonical runtime is not an identifiable retained package: '+JSON.stringify({deployment:state,actual:Object.fromEntries(actual)}));
 const chosen=matches[0];assert.deepEqual(cfg,await load(resolve(archive(chosen),'previous-runtime.json')));
 const record={status:'PASS',...state,retained:chosen,witnesses:Object.fromEntries(actual),configUnchanged:true};
 if(mode==='verify-current'){
  const previous=await load(resolve(evidence,'RETAINED-PACKAGE.json'));
  assert.equal(previous.artifact,chosen.artifact,'Production package changed after candidate qualification; retain candidate without deploying');
  assert.equal(previous.digest,chosen.digest);assert.equal(previous.archive,chosen.archive);
 }else{
  await save(resolve(evidence,'RETAINED-PACKAGE.json'),{...chosen,files:2125,configUnchanged:true});
  await writeFile(resolve(evidence,'retained-package.sha256'),await readFile(resolve(archive(chosen),'package.sha256')));
 }
 let history=[];try{history=await load(resolve(evidence,'CANONICAL-RECONCILIATION.json'))}catch(e){if(e.code!=='ENOENT')throw e}
 history.push(record);await save(resolve(evidence,'CANONICAL-RECONCILIATION.json'),history);
 await save(resolve(evidence,'pages-before.json'),{...old,previousDeployment:state.deployment,previousURL:state.url,previousCommit:state.source});
 console.log('CA09 CANONICAL PACKAGE RECONCILED',JSON.stringify(record));
}
const caps={
 'core/canasta-rules.js':16384,'games/canasta/rules-print.html':16384,'core/canasta-engine.js':32768,
 'core/canasta-local.js':16384,'core/canasta-table.js':40960,'core/canasta-table.css':16384,'core/canasta-table.html':8192,
 'core/canasta-ai.js':24576,'core/canasta-ai-authority.js':12288,'core/canasta-online.js':32768,'core/canasta-online.css':4096,'core/canasta-online.html':4096,
 'core/canasta-accessibility.js':8192,'core/canasta-release.js':4096,'games/canasta/play/index.html':8192,'games/canasta/online/index.html':4096
};
async function inventory(dir){const a=[];for(const e of await readdir(dir,{withFileTypes:true})){const p=resolve(dir,e.name);if(e.isDirectory())a.push(...await inventory(p));else{assert.ok(e.isFile(),p);const n=relative(dist,p);assert.ok(!/(^|\/)(qualification|testdata|fixtures|\.git)(\/|$)|(?:\.test\.[cm]?js|\.env|\.pem|\.key|\.jsonl\.gz)$/i.test(n),n);a.push(n)}}return a.sort();}
async function assemble(){
 const base=await load(resolve(evidence,'RETAINED-PACKAGE.json')),old=manifest(await readFile(resolve(archive(base),'package.sha256'),'utf8'));
 const pre=await inventory(dist);assert.deepEqual(pre,[...old.keys()].sort());
 for(const p of pre)assert.equal(sha(await readFile(resolve(dist,p))),old.get(p),p+' retained package');
 const core=(await readdir(resolve(root,'core'))).filter(n=>/^canasta-.*\.(js|css|html)$/.test(n)).map(n=>'core/'+n);
 const paths=new Map([...catalogue,...core].map(p=>[p,p]));
 paths.set('core/canasta-online.html','scripts/canasta-online-locked.html');
 paths.set('games/canasta/play/index.html','core/canasta-table.html');
 paths.set('games/canasta/online/index.html','scripts/canasta-online-locked.html');
 for(const [p,s] of paths){const f=resolve(dist,p);await mkdir(dirname(f),{recursive:true});await copyFile(resolve(root,s),f);}
 const {canastaRulesHTML}=await import('../core/canasta-rules.js');
 const rules='games/canasta/rules-print.html';await writeFile(resolve(dist,rules),'<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Classic Canasta printable rules</title><body>'+canastaRulesHTML()+'</body></html>');
 const all=await inventory(dist),now=new Map();
 for(const p of all)now.set(p,sha(await readFile(resolve(dist,p))));
 const changed=all.filter(p=>old.get(p)!==now.get(p)),removed=[...old.keys()].filter(p=>!now.has(p));
 assert.deepEqual(removed,[]);assert.ok(changed.every(p=>paths.has(p)||p===rules),changed);
 for(const p of catalogue){assert.equal(now.get(p),sha(await readFile(resolve(root,p))));const growth=(await stat(resolve(dist,p))).size-(await stat(resolve(root,p))).size;assert.equal(growth,0);}
 const code=[];let bytes=0;for(const [p,cap] of Object.entries(caps)){const b=await readFile(resolve(dist,p));assert.ok(b.length>0&&b.length<=cap,p+' cap '+cap);if(paths.has(p))assert.deepEqual(b,await readFile(resolve(root,paths.get(p))),p);bytes+=b.length;code.push({path:p,bytes:b.length,cap,sha256:sha(b)});}
 assert.ok(bytes<=240*1024,'Canasta total code budget');
 const seen=new Set();
 async function dependencies(p){if(seen.has(p))return;seen.add(p);assert.ok(now.has(p),p+' missing dependency');const b=await readFile(resolve(dist,p)),s=b.toString('utf8');
  assert.ok(!/(?:BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY|postgres(?:ql)?:\/\/[^\s"'<>]+:[^\s"'<>]+@|CA0[4-9]_(?:COOKIE|TEST_DSN|CHILD_KEY)|ACCOUNT420_TEST_DSN)/i.test(s),p);
  if(extname(p)==='.js')for(const m of s.matchAll(/(?:^|\n)\s*(?:import|export)\s+(?:[^\n;]*?\sfrom\s*)?['"]([^'"]+)['"]/g)){assert.ok(m[1].startsWith('.'),p+' nonrelative dependency');const q=relative(dist,resolve(dirname(resolve(dist,p)),m[1]));assert.ok(!q.startsWith('..'),q);await dependencies(q);}
  if(extname(p)==='.html')for(const m of s.matchAll(/(?:src|href)="(\/[^"]+)"/g)){const q=m[1].split(/[?#]/)[0].slice(1);if(q.startsWith('core/'))await dependencies(q);else if(q.startsWith('assets/'))assert.ok(now.has(q),q);}
  if(extname(p)==='.css')for(const m of s.matchAll(/url\(\s*['"]?(\/[^)'"]+)['"]?\s*\)/g)){const q=m[1].slice(1);assert.ok(now.has(q),q);}
 }
 for(const p of [...core,'games/canasta/play/index.html','games/canasta/online/index.html'])await dependencies(p);
 const locked=await readFile(resolve(dist,'core/canasta-online.html'),'utf8');assert.ok(locked.includes("script-src 'none'")&&locked.includes("connect-src 'none'"));assert.ok(!/<script\b/i.test(locked));
 const local=await readFile(resolve(dist,'games/canasta/play/index.html'),'utf8');assert.ok(local.includes("connect-src 'none'")&&local.includes("object-src 'none'"));
 const added=changed.filter(p=>!old.has(p)),modified=changed.filter(p=>old.has(p));
 const delta={status:'PASS',baseline:base.artifact,previousFiles:old.size,files:now.size,unchanged:old.size-modified.length,added,changed:modified,removed,unrelatedDifferences:0,code,codeBytes:bytes,codeBudget:240*1024,resolvedDependencies:[...seen].sort(),productionMultiplayer:false};
 await save(resolve(evidence,'PACKAGE-DELTA.json'),delta);console.log('CA09 CANASTA-ONLY OVERLAY PASS',JSON.stringify(delta));
}
const mode=process.argv[2];if(mode==='select'||mode==='verify-current')await select(mode);else if(mode==='assemble')await assemble();else throw Error('Expected select, verify-current or assemble');
