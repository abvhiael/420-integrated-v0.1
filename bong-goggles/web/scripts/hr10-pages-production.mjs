// HR-10: inspect the existing Pages project, preserve every existing
// production variable, then change only the explicit Hearts activation.
// Secret values are never printed or written to qualification evidence.
import assert from 'node:assert/strict';
import {appendFile,writeFile} from 'node:fs/promises';
import {HEARTS_RELEASE_EVIDENCE} from '../core/runtime-config.js';
const mode=process.argv[2];
const token=process.env.CLOUDFLARE_API_TOKEN,account=process.env.CLOUDFLARE_ACCOUNT_ID;
if(!token||!account||!/^[a-f0-9]{32}$/.test(account))throw Error('Cloudflare deployment secrets unavailable');
const url='https://api.cloudflare.com/client/v4/accounts/'+account+'/pages/projects/bonggoggles';
async function api(method,body){
 const r=await fetch(url,{method,headers:{Authorization:'Bearer '+token,Accept:'application/json',...(body?{'Content-Type':'application/json'}:{})},...(body?{body:JSON.stringify(body)}:{}),signal:AbortSignal.timeout(30000)});
 const j=await r.json().catch(()=>null);if(!r.ok||!j?.success||!j.result)throw Error('Cloudflare Pages '+method+' failed HTTP '+r.status);return j.result;
}
const before=await api('GET');assert.equal(before.name,'bonggoggles');assert.equal(before.production_branch,'main');
const vars=before.deployment_configs?.production?.env_vars;
assert.ok(vars&&typeof vars==='object'&&!Array.isArray(vars));
const changes={BG_HEARTS_ACTIVATION:{type:'plain_text',value:'production'},BG_HEARTS_RELEASE_AUTHORIZATION:{type:'plain_text',value:HEARTS_RELEASE_EVIDENCE}};
for(const v of Object.values(vars))if(v?.type!=='plain_text'||typeof v.value!=='string')throw Error('Cannot safely preserve non-plaintext production variables');
assert.equal(vars.BG_ACCOUNT_SOCIAL_ACTIVATION?.value,'true');
assert.equal(vars.BG_SOCIAL_API_URL?.value,'https://bonggoggles-social.onrender.com');
if(mode==='prepare'){
 const set={...vars,...changes};
 const allowed=/^BG_(?:ACCOUNT_SOCIAL|CLASSIC_ROOMS|CLASSIC_COMMUNICATIONS|CHESS|WORD_SALAD|CHECKERS|BACKGAMMON|DOMINOES|CRAZY_EIGHTS|EUCHRE|ROLLIN_STONED|GO_FISH|HEARTS)_(?:ACTIVATION|RELEASE_AUTHORIZATION)$/;
 const lines=[];for(const [k,v] of Object.entries(set)){if(!allowed.test(k)&&k!=='BG_SOCIAL_API_URL')continue;if(/[\r\n]/.test(v.value))throw Error('Invalid build variable');lines.push(k+'='+v.value);}
 await appendFile(process.env.GITHUB_ENV,lines.join('\n')+'\nCF_PAGES=1\nCF_PAGES_BRANCH=main\n');
 await writeFile('../../qualification/hr10-live/pages-before.json',JSON.stringify({project:before.name,branch:before.production_branch,previousDeployment:before.canonical_deployment?.id??null,activation:vars.BG_HEARTS_ACTIVATION?.value??'unset',preservedVariableCount:Object.keys(vars).length},null,2));
}else if(mode==='activate'){
 const set={...vars,...changes};const result=await api('PATCH',{deployment_configs:{production:{env_vars:set}}});assert.equal(result.name,'bonggoggles');
 const after=await api('GET');const actual=after.deployment_configs.production.env_vars;for(const [k,v] of Object.entries(set)){assert.equal(actual[k]?.type,v.type,k);assert.equal(actual[k]?.value,v.value,k);}
 await writeFile('../../qualification/hr10-live/pages-activation.json',JSON.stringify({project:after.name,heartsProduction:true,preservedVariables:Object.keys(vars).length},null,2));
}else throw Error('Unknown operation');
