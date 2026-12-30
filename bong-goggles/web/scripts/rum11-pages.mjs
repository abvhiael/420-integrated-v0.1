import assert from 'node:assert/strict';
import {readFile,writeFile,appendFile,readdir,stat} from 'node:fs/promises';
import {resolve,relative} from 'node:path';
import {createHash} from 'node:crypto';
import {cloudflareCredentials} from './hr10-cloudflare-credentials.mjs';
const root=resolve(import.meta.dirname,'..'),out=resolve(root,'dist'),evidence=resolve(process.env.RUM11_EVIDENCE),origin='https://bonggoggles.420integrated.org';
const {token,account}=cloudflareCredentials();const api='https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/bonggoggles';
const json=async p=>JSON.parse(await readFile(p,'utf8')),save=(n,v)=>writeFile(resolve(evidence,n),JSON.stringify(v,null,2)+'\n'),sha=b=>createHash('sha256').update(b).digest('hex');
async function project(){const r=await fetch(api,{headers:{Authorization:'Bearer '+token,Accept:'application/json'},signal:AbortSignal.timeout(30000)}),j=await r.json();assert.ok(r.ok&&j.success,'Pages project metadata unavailable');const p=j.result,c=p.canonical_deployment;assert.equal(p.name,'bonggoggles');assert.equal(p.production_branch,'main');assert.ok(p.domains.includes(new URL(origin).hostname));assert.equal(c.latest_stage?.status,'success');assert.match(c.deployment_trigger?.metadata?.commit_hash??'',/^[0-9a-f]{40}$/);assert.match(new URL(c.url).hostname,/^[a-z0-9-]+\.bonggoggles\.pages\.dev$/);return {p,c}}
async function bytes(base,path){const r=await fetch(base+'/'+path,{cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200,path);assert.equal(new URL(r.url).origin,base);return Buffer.from(await r.arrayBuffer())}
const mode=process.argv[2];
if(mode==='prepare'){
 const {p,c}=await project(),vars=p.deployment_configs.production.env_vars;
 const allowed=/^BG_(?:ACCOUNT_SOCIAL|CLASSIC_ROOMS|CLASSIC_COMMUNICATIONS|CHESS|WORD_SALAD|CHECKERS|BACKGAMMON|DOMINOES|CRAZY_EIGHTS|EUCHRE|ROLLIN_STONED|GO_FISH|HEARTS|GO|TARABISH)_(?:ACTIVATION|RELEASE_AUTHORIZATION)$/;
 const lines=[];for(const [k,v] of Object.entries(vars)){if(!allowed.test(k)&&k!=='BG_SOCIAL_API_URL')continue;assert.equal(v.type,'plain_text');assert.equal(typeof v.value,'string');assert.ok(!/[\r\n]/.test(v.value));lines.push(k+'='+v.value)}
 await appendFile(process.env.GITHUB_ENV,lines.join('\n')+'\nCF_PAGES=1\nCF_PAGES_BRANCH=main\nBG_RUMMY_ACTIVATION=production-local\n');
 const cfg=JSON.parse(await bytes(origin,'runtime-config.json'));await save('previous-runtime.json',cfg);
 const deployment=new URL(c.url).origin,witnesses={};
 for(const path of ['core/classics.js','core/classics-ui.js','core/games-ui.js','core/tarabish-release.js','core/canasta-release.js','runtime-config.json']){
 const a=await bytes(origin,path),b=await bytes(deployment,path);assert.deepEqual(a,b,path+' canonical and immutable mismatch');witnesses[path]=sha(a)}
 await save('pages-before.json',{id:c.id,url:deployment,source:c.deployment_trigger.metadata.commit_hash,witnesses,domains:p.domains,variableNames:Object.keys(vars).sort()});
}else if(mode==='candidate'){
 const prior=await json(resolve(evidence,'pages-before.json')),cfg=await json(resolve(evidence,'previous-runtime.json'));
 assert.deepEqual(await json(resolve(out,'runtime-config.json')),cfg,'Unrelated runtime config must not change');
 for(const path of ['core/tarabish-release.js','core/canasta-release.js'])assert.equal(sha(await readFile(resolve(out,path))),prior.witnesses[path],path+' unrelated live release flag');
 const {verifyRummyLocal}=await import('./rummy-local-publish.mjs'),result=await verifyRummyLocal(root,out,{production:true});
 assert.equal(result.enabled,true);assert.equal(result.art.published.length,203);
 const paths=[...result.paths,...result.art.paths,'core/classics.js','core/classics-ui.js','core/games-ui.js','core/rummy-art.js','core/rummy-art.json','runtime-config.json'];
 const files=[];for(const path of [...new Set(paths)].sort()){const data=await readFile(resolve(out,path));files.push({path,sha256:sha(data),bytes:data.length})}
 await save('PACKAGE.json',{source:process.env.GITHUB_SHA,artCount:203,files,productionMultiplayer:false,configUnchanged:true});
}else if(mode==='check-before'){
 const {c}=await project(),p=await json(resolve(evidence,'pages-before.json'));assert.equal(c.id,p.id,'Canonical deployment changed; do not overwrite');
 for(const [path,h] of Object.entries(p.witnesses))assert.equal(sha(await bytes(origin,path)),h,path+' changed');
}else if(mode==='live'){
 const {c}=await project(),prior=await json(resolve(evidence,'pages-before.json')),pkg=await json(resolve(evidence,'PACKAGE.json'));assert.notEqual(c.id,prior.id);assert.equal(c.deployment_trigger.metadata.commit_hash,pkg.source);
 const deployment=new URL(c.url).origin,results=[],failures=[];
 const sharp=(await import('sharp')).default;
 const pixels=async b=>{const {data,info}=await sharp(b,{failOn:'warning',limitInputPixels:4096*4096}).toColourspace('srgb').ensureAlpha().raw().toBuffer({resolveWithObject:true});return {sha256:sha(data),width:info.width,height:info.height,channels:info.channels}};
 async function readLive(endpoint,f){
  const expected=await readFile(resolve(out,f.path));assert.equal(sha(expected),f.sha256,'retained package identity '+f.path);
  const png=f.path.endsWith('.png');const attempts=[];
  for(const suffix of ['', '?rum11-readback='+pkg.source]){
   const response=await fetch(endpoint+'/'+f.path+suffix,{cache:'no-store',headers:{Accept:png?'image/png':'*/*','Accept-Encoding':'identity'},signal:AbortSignal.timeout(30000)});
   assert.equal(response.status,200,f.path);assert.equal(new URL(response.url).origin,endpoint);
   let data=Buffer.from(await response.arrayBuffer());const rawHash=sha(data),type=response.headers.get('content-type')||'';
   if(png)assert.match(type,/^image\/png(?:;|$)/,f.path+' PNG content type');
   if(f.path.endsWith('.html')&&rawHash!==f.sha256)data=Buffer.from(data.toString('utf8').replace(/<script\s+defer\s+src="https:\/\/static\.cloudflareinsights\.com\/beacon\.min\.js[^"]*"[^>]*><\/script>/g,''));
   const entry={endpoint,suffix,rawHash,normalizedHash:sha(data),type,cache:response.headers.get('cf-cache-status'),bytes:data.length};attempts.push(entry);
   if(sha(data)===f.sha256)return {mode:suffix?'cache-busted-exact':'exact',attempts};
   if(png){try{const a=await pixels(expected),b=await pixels(data);entry.expectedPixels=a;entry.livePixels=b;if(JSON.stringify(a)===JSON.stringify(b))return {mode:'identical-decoded-rgba',attempts};}catch(e){entry.decodeError=String(e.message)}}
  }
  throw Error(JSON.stringify({path:f.path,endpoint,expected:f.sha256,attempts}));
 }
 // Check the entire affected inventory; never stop at the first mismatch.
 for(let i=0;i<pkg.files.length;i+=8)await Promise.all(pkg.files.slice(i,i+8).map(async f=>{
   try{const endpoints=[];for(const endpoint of [deployment,origin])endpoints.push(await readLive(endpoint,f));results.push({...f,endpoints})}
   catch(e){failures.push({path:f.path,error:String(e.message)})}
 }));
 results.sort((a,b)=>a.path.localeCompare(b.path));
 await save('LIVE-HTTP.json',{origin,deployment,id:c.id,source:pkg.source,verificationSource:process.env.GITHUB_SHA,files:results,artCount:pkg.artCount,productionMultiplayer:false,failures});
 assert.deepEqual(failures,[],'Live files must be byte-identical or provably lossless PNG re-encodings');assert.equal(results.length,pkg.files.length);
 console.log('RUM11 LIVE READBACK PASS',results.length);

}else throw Error('Invalid mode');
