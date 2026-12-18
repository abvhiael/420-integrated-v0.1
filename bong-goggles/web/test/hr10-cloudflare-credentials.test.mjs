import test from 'node:test';
import assert from 'node:assert/strict';
import {cloudflareCredentials} from '../scripts/hr10-cloudflare-credentials.mjs';
const raw='synthetic_token-0123456789',id='0123456789abcdef0123456789abcdef';
const env=(token=raw,account=id)=>({CLOUDFLARE_API_TOKEN:token,CLOUDFLARE_ACCOUNT_ID:account});
test('normalizes surrounding whitespace and constructs a valid bearer header',()=>{
 const c=cloudflareCredentials(env(' \r\n'+raw+'\r\n ', '\t'+id.toUpperCase()+'\n'));
 assert.deepEqual(c,{token:raw,account:id});
 assert.equal(new Headers({Authorization:'Bearer '+c.token}).get('Authorization'),'Bearer '+raw);
});
test('rejects missing credentials, embedded whitespace, copied commands and invalid account IDs without leaking input',()=>{
 for(const token of ['', ' ',raw+'\nabc','Bearer '+raw,'curl -H '+raw,'"'+raw+'"',raw+'\u0000',raw+'é']){
  assert.throws(()=>cloudflareCredentials(env(token)),e=>e instanceof Error&&!e.message.includes(raw));
 }
 for(const account of ['',id.slice(1),id+'x',id.slice(0,16)+'\n'+id.slice(16)])assert.throws(()=>cloudflareCredentials(env(raw,account)),e=>!e.message.includes(raw)&&!e.message.includes(id));
});
