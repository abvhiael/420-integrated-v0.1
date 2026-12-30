import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import {createHash} from 'node:crypto';
import worker from '../preview-worker.mjs';
import {validateRuntimeConfig,readiness} from '../core/config.js';
const root=path.resolve(import.meta.dirname,'..');
test('review worker cannot become the canonical authenticated website or relay',async()=>{
 let calls=0;
 const env={ASSETS:{fetch:async()=>{calls++;return new Response('static');}}};
 const host='https://preview.example';
 for(const p of ['/v1/health','/native/media/v1/assets','/420id-api/auth/session','/doobtube-auth/session']){
  const res=await worker.fetch(new Request(host+p),env);
  assert.equal(res.status,503);assert.equal(res.headers.get('cache-control'),'no-store');
  assert.equal(res.headers.get('access-control-allow-origin'),null);
  assert.equal((await res.json()).error.code,'CANONICAL_RUNTIME_REQUIRED');
 }
 assert.equal((await worker.fetch(new Request('https://doobtube.420integrated.org/'),env)).status,503);
 assert.equal((await worker.fetch(new Request(host+'/app.js',{method:'POST'}),env)).status,405);
 assert.equal((await worker.fetch(new Request(host+'/_headers'),env)).status,404);
 assert.equal(calls,0);
 assert.equal(await (await worker.fetch(new Request(host+'/app.js'),env)).text(),'static');
 assert.equal(calls,1);
});
test('exact frontend asset inventory, packaged runtime and no live worker routes',()=>{
 const dir=path.join(root,'dist');
 const m=JSON.parse(fs.readFileSync(path.join(dir,'asset-manifest.json'),'utf8'));
 const meta=JSON.parse(fs.readFileSync(path.join(dir,'build-meta.json'),'utf8'));
 assert.equal(m.sourceSha,meta.sourceSha);
 if(process.env.DOOBTUBE_SOURCE_SHA)assert.equal(m.sourceSha,process.env.DOOBTUBE_SOURCE_SHA);
 assert.equal(m.schema,'doobtube-web-assets-v1');
 const seen=new Set();
 for(const row of m.files){
  assert.ok(!seen.has(row.path)&&!row.path.includes('..')&&!path.isAbsolute(row.path));seen.add(row.path);
  const bytes=fs.readFileSync(path.join(dir,row.path));
  assert.equal(bytes.length,row.bytes);
  assert.equal(createHash('sha256').update(bytes).digest('hex'),row.sha256);
 }
 for(const n of ['index.html','app.js','runtime-config.json','build-meta.json','_headers'])assert.ok(seen.has(n));
 const cfg=validateRuntimeConfig(JSON.parse(fs.readFileSync(path.join(dir,'runtime-config.json'),'utf8')));
 assert.equal(readiness(cfg).ready,false);
 const wrangler=JSON.parse(fs.readFileSync(path.join(root,'wrangler.jsonc'),'utf8'));
 assert.equal(wrangler.name,'doobtube');assert.equal(wrangler.workers_dev,false);assert.equal(wrangler.preview_urls,false);
 assert.equal(wrangler.assets.directory,'./dist');assert.equal(wrangler.assets.run_worker_first,true);assert.equal(wrangler.routes,undefined);
});
