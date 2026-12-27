import assert from 'node:assert/strict';
import {appendFile,writeFile,readFile} from 'node:fs/promises';
import {cloudflareCredentials} from './hr10-cloudflare-credentials.mjs';
const {token,account}=cloudflareCredentials();
const origin='https://bonggoggles.420integrated.org',root='../../qualification/ca09-live';
const url='https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/bonggoggles';
async function api(path=''){const r=await fetch(url+path,{headers:{Authorization:'Bearer '+token,Accept:'application/json'},signal:AbortSignal.timeout(30000)});const j=await r.json().catch(()=>null);if(!r.ok||!j?.success||!j.result)throw Error('Cloudflare Pages read failed HTTP '+r.status);return j.result;}
const project=await api();assert.equal(project.name,'bonggoggles');assert.equal(project.production_branch,'main');
const mode=process.argv[2];
if(mode==='prepare'){
 const vars=project.deployment_configs?.production?.env_vars;assert.ok(vars&&typeof vars==='object');
 const allowed=/^BG_(?:ACCOUNT_SOCIAL|CLASSIC_ROOMS|CLASSIC_COMMUNICATIONS|CHESS|WORD_SALAD|CHECKERS|BACKGAMMON|DOMINOES|CRAZY_EIGHTS|EUCHRE|ROLLIN_STONED|GO_FISH|HEARTS|GO)_(?:ACTIVATION|RELEASE_AUTHORIZATION)$/;
 const lines=[];for(const [k,v] of Object.entries(vars)){if(!allowed.test(k)&&k!=='BG_SOCIAL_API_URL')continue;assert.equal(v.type,'plain_text');assert.equal(typeof v.value,'string');assert.ok(!/[\r\n]/.test(v.value));lines.push(k+'='+v.value);}
 assert.equal(vars.BG_ACCOUNT_SOCIAL_ACTIVATION?.value,'true');assert.equal(vars.BG_SOCIAL_API_URL?.value,'https://bonggoggles-social.onrender.com');
 await appendFile(process.env.GITHUB_ENV,lines.join('\n')+'\nCF_PAGES=1\nCF_PAGES_BRANCH=main\n');
 assert.ok(project.canonical_deployment?.id,'rollback target must exist');
 const cfg=await fetch(origin+'/runtime-config.json',{cache:'no-store',signal:AbortSignal.timeout(20000)});assert.equal(cfg.status,200);
 await writeFile(root+'/previous-runtime.json',JSON.stringify(await cfg.json(),null,2));
 await writeFile(root+'/pages-before.json',JSON.stringify({project:project.name,branch:project.production_branch,previousDeployment:project.canonical_deployment.id,previousURL:project.canonical_deployment.url,productionDeploymentsEnabled:project.source?.config?.production_deployments_enabled??null,variableNames:Object.keys(vars).sort(),domains:project.domains},null,2));
}else if(mode==='check-before'){
 const prior=JSON.parse(await readFile(root+'/pages-before.json'));assert.equal(project.canonical_deployment?.id,prior.previousDeployment,'Canonical deployment changed while qualifying');
 const r=await fetch(origin+'/runtime-config.json',{cache:'no-store',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200);assert.deepEqual(await r.json(),JSON.parse(await readFile(root+'/previous-runtime.json')));
}else if(mode==='verify'){
 const prior=JSON.parse(await readFile(root+'/pages-before.json'));
 const desired=process.env.CA09_DEPLOY_SHA??process.env.GITHUB_SHA;
 const canonical=project.canonical_deployment;assert.ok(canonical&&canonical.id!==prior.previousDeployment,'new canonical deployment');
 assert.equal(canonical.deployment_trigger?.metadata?.commit_hash,desired);
 assert.equal(canonical.latest_stage?.status,'success');
 assert.ok(project.domains.includes('bonggoggles.420integrated.org'),'canonical domain association');
 await writeFile(root+'/pages-after.json',JSON.stringify({project:project.name,production:true,deployment:canonical.id,url:canonical.url,commit:desired,previousDeployment:prior.previousDeployment,domains:project.domains},null,2));
}else throw Error('expected prepare or verify');
