// GO-10: inspect the existing Pages project, preserve every existing
// production variable, then change only the explicit Go activation.
// Secret values are never printed or written to qualification evidence.
import assert from 'node:assert/strict';
import {appendFile,writeFile} from 'node:fs/promises';
import {GO_RELEASE_EVIDENCE} from '../core/runtime-config.js';
const mode=process.argv[2];
import {cloudflareCredentials} from './hr10-cloudflare-credentials.mjs';
const {token,account}=cloudflareCredentials();
const url='https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/bonggoggles';
async function api(method,body){
 let r;try{r=await fetch(url,{method,headers:{Authorization:'Bearer '+token,Accept:'application/json',...(body?{'Content-Type':'application/json'}:{})},...(body?{body:JSON.stringify(body)}:{}),signal:AbortSignal.timeout(30000)});}catch{throw Error('Cloudflare Pages '+method+' transport failed');}
 const j=await r.json().catch(()=>null);if(!r.ok||!j?.success||!j.result)throw Error('Cloudflare Pages '+method+' failed HTTP '+r.status);return j.result;
}
const before=await api('GET');assert.equal(before.name,'bonggoggles');assert.equal(before.production_branch,'main');
const vars=before.deployment_configs?.production?.env_vars;
assert.ok(vars&&typeof vars==='object'&&!Array.isArray(vars));
const online=process.env.GO10_ONLINE==='true';
const changes=online?{BG_GO_ACTIVATION:{type:'plain_text',value:'production'},BG_GO_RELEASE_AUTHORIZATION:{type:'plain_text',value:GO_RELEASE_EVIDENCE}}:{BG_GO_ACTIVATION:{type:'plain_text',value:'disabled'}};
for(const v of Object.values(vars))if(v?.type!=='plain_text'||typeof v.value!=='string')throw Error('Cannot safely preserve non-plaintext production variables');
assert.equal(vars.BG_ACCOUNT_SOCIAL_ACTIVATION?.value,'true');
assert.equal(vars.BG_SOCIAL_API_URL?.value,'https://bonggoggles-social.onrender.com');
if(mode==='prepare'){
 const set={...vars,...changes};
 const allowed=/^BG_(?:ACCOUNT_SOCIAL|CLASSIC_ROOMS|CLASSIC_COMMUNICATIONS|CHESS|WORD_SALAD|CHECKERS|BACKGAMMON|DOMINOES|CRAZY_EIGHTS|EUCHRE|ROLLIN_STONED|GO_FISH|HEARTS|GO)_(?:ACTIVATION|RELEASE_AUTHORIZATION)$/;
 const lines=[];for(const [k,v] of Object.entries(set)){if(!allowed.test(k)&&k!=='BG_SOCIAL_API_URL')continue;if(/[\r\n]/.test(v.value))throw Error('Invalid build variable');lines.push(k+'='+v.value);}
 await appendFile(process.env.GITHUB_ENV,lines.join('\n')+'\nCF_PAGES=1\nCF_PAGES_BRANCH=main\n');
 await writeFile('../../qualification/go10-live/pages-before.json',JSON.stringify({project:before.name,branch:before.production_branch,previousDeployment:before.canonical_deployment?.id??null,activation:vars.BG_GO_ACTIVATION?.value??'unset',preservedVariableCount:Object.keys(vars).length},null,2));
}else if(mode==='activate'){
 if(online){const r=await fetch('https://bonggoggles-social.onrender.com/social-api/go-readiness',{signal:AbortSignal.timeout(15000),redirect:'error'});const j=await r.json();assert.ok(r.ok&&j.ready===true&&j.rulesHash==='86ccdc6c1867beb68b20e4a2b6744877bef7e30a4b0823e89c52a54f9619f9ee'&&j.releaseAuthorization===GO_RELEASE_EVIDENCE,'Go backend not ready');}
 if(!online&&vars.BG_GO_ACTIVATION?.value==='production')throw Error('Refusing to disable existing live Go activation');
 const set={...vars,...changes};const result=await api('PATCH',{deployment_configs:{production:{env_vars:set}}});assert.equal(result.name,'bonggoggles');
 const after=await api('GET');const actual=after.deployment_configs.production.env_vars;for(const [k,v] of Object.entries(set)){assert.equal(actual[k]?.type,v.type,k);assert.equal(actual[k]?.value,v.value,k);}
 await writeFile('../../qualification/go10-live/pages-activation.json',JSON.stringify({project:after.name,goProduction:online,preservedVariables:Object.keys(vars).length},null,2));
}else throw Error('Unknown operation');
