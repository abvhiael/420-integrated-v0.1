import test from 'node:test';
import assert from 'node:assert/strict';
import {boundedJSON} from '../core/bounded-json.js';
import {readFileSync} from 'node:fs';
import {validateRuntimeConfig} from '../core/config.js';

test('streamed JSON admission preserves split UTF-8 and counts bytes',async()=>{
 const bytes=new TextEncoder().encode(JSON.stringify({title:'été'}));
 const stream=new ReadableStream({start(c){for(const b of bytes)c.enqueue(Uint8Array.of(b));c.close();}});
 assert.deepEqual(await boundedJSON(new Response(stream,{headers:{'content-type':'application/json'}}),bytes.length),{title:'été'});
});
test('bounded reader cancels when the decoded stream exceeds its budget',async()=>{
 let cancelled=false;
 const stream=new ReadableStream({pull(c){c.enqueue(new Uint8Array(512));},cancel(){cancelled=true;}});
 await assert.rejects(boundedJSON(new Response(stream,{headers:{'content-type':'application/json'}}),1024),/too large/);
 assert.equal(cancelled,true);
});
test('bounded reader rejects unsupported response types and declared over-budget sizes',async()=>{
 await assert.rejects(boundedJSON(new Response('{}',{headers:{'content-type':'text/plain'}}),64),/type rejected/);
 await assert.rejects(boundedJSON(new Response('{}',{headers:{'content-type':'application/json','content-length':'65'}}),64),/too large/);
 await assert.rejects(boundedJSON(new Response(Uint8Array.of(255),{headers:{'content-type':'application/json'}}),64),/invalid response/);
});
test('runtime config accepts only the current relay origin',()=>{
 const c=JSON.parse(readFileSync(new URL('../runtime-config.json',import.meta.url),'utf8'));
 const origin='https://doobtube.420integrated.org';
 c.services.doobtube.baseUrl=origin;c.services.media.baseUrl=origin+'/native/media';
 assert.deepEqual(validateRuntimeConfig(c,origin),c);
 c.services.media.baseUrl='https://different.example/native/media';
 assert.throws(()=>validateRuntimeConfig(c,origin),/service URL/);
});
test('static and private service enforce same-origin browser egress',()=>{
 const headers=JSON.parse(readFileSync(new URL('../security-headers.json',import.meta.url),'utf8')).headers;
 const policy=headers['Content-Security-Policy'];
 assert.match(policy,/connect-src 'self';/);
 assert.match(policy,/media-src 'self' blob:;/);
 assert.match(policy,/img-src 'self' data:;/);
 assert.ok(readFileSync(new URL('../../ops/service.py',import.meta.url),'utf8').includes(policy));
});
