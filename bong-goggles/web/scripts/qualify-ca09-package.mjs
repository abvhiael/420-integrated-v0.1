import assert from 'node:assert/strict';
import {readFile,writeFile,readdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {verifyPublishedCanastaArt,caArtPaths,caPrintPath} from './canasta-art-publish.mjs';
const root=resolve('.'),dist=resolve('dist'),evidence=resolve(process.env.CA09_EVIDENCE);
const sha=b=>createHash('sha256').update(b).digest('hex');
const paths=new Set([...caArtPaths,caPrintPath,'games/canasta/play/index.html','games/canasta/online/index.html','core/games-ui.js','core/classics.js','core/classics-ui.js','runtime-config.json']);
for(const name of await readdir(resolve(root,'core')))if(/^canasta-.*\.(js|css|html)$/.test(name))paths.add('core/'+name);
if(process.argv[2]==='package'){
 const prior=JSON.parse(await readFile(resolve(evidence,'previous-runtime.json')));assert.deepEqual(JSON.parse(await readFile(resolve(dist,'runtime-config.json'))),prior);
 const art=await verifyPublishedCanastaArt(root,dist);assert.equal(art.count,177);
 const files=[];for(const path of [...paths].sort()){const b=await readFile(resolve(dist,path));if(path.startsWith('core/')){const src=path==='core/canasta-online.html'?'scripts/canasta-online-locked.html':path;assert.deepEqual(b,await readFile(resolve(root,src)),path)}files.push({path,sha256:sha(b),bytes:b.length})}
 const locked=await readFile(resolve(root,'scripts/canasta-online-locked.html'));for(const path of ['games/canasta/online/index.html','core/canasta-online.html'])assert.deepEqual(await readFile(resolve(dist,path)),locked);
 assert.deepEqual(await readFile(resolve(dist,'games/canasta/play/index.html')),await readFile(resolve(root,'core/canasta-table.html')));
 await writeFile(resolve(evidence,'PACKAGE.json'),JSON.stringify({status:'PASS',assets:art.count,files,productionMultiplayer:false},null,2)+'\n');console.log('CA09 PACKAGE PASS',files.length,art.count);
}else if(process.argv[2]==='live'){
 const origin='https://bonggoggles.420integrated.org',report=JSON.parse(await readFile(resolve(evidence,'PACKAGE.json'))),results=[],analytics=[];
 function expectedPath(p){if(p.endsWith('/index.html'))return '/'+p.slice(0,-'index.html'.length);if(p.endsWith('.html'))return '/'+p.slice(0,-5);return '/'+p}
 for(const x of report.files){const r=await fetch(origin+'/'+x.path,{cache:'no-store',redirect:'follow',signal:AbortSignal.timeout(30000)});assert.equal(r.status,200,x.path);assert.equal(new URL(r.url).origin,origin);const pathname=new URL(r.url).pathname;assert.ok(pathname==='/'+x.path||pathname===expectedPath(x.path),x.path+' redirected to '+pathname);let b=Buffer.from(await r.arrayBuffer());
  if(x.path.endsWith('.html')&&sha(b)!==x.sha256){const html=b.toString('utf8').replace(/<script\s+defer\s+src="https:\/\/static\.cloudflareinsights\.com\/beacon\.min\.js[^"]*"[^>]*><\/script>/g,'');if(html!==b.toString('utf8'))analytics.push(x.path);b=Buffer.from(html)}
  assert.equal(sha(b),x.sha256,x.path);
  const type=r.headers.get('content-type')||'',cache=r.headers.get('cache-control')||'';const mime=x.path.endsWith('.png')?/image\/png/:x.path.endsWith('.js')?/(?:text|application)\/javascript/:x.path.endsWith('.css')?/text\/css/:x.path.endsWith('.json')?/application\/json/:/text\/html/;
  assert.match(type,mime,x.path);assert.match(cache,/no-store|no-cache|max-age=0/,x.path);results.push({path:x.path,canonical:pathname,sha256:x.sha256,type,cache});
 }
 for(const path of ['/games/canasta/play','/games/canasta/play/','/games/canasta/play/index.html','/core/canasta-table.html']){const r=await fetch(origin+path,{redirect:'follow',cache:'no-store'});assert.equal(r.status,200);assert.equal(new URL(r.url).origin,origin);assert.match(await r.text(),/id="ca-start"/);}
 for(const path of ['/games/canasta/online/','/core/canasta-online.html']){const r=await fetch(origin+path,{cache:'no-store'});assert.equal(r.status,200);const s=await r.text();assert.match(s,/Authenticated online multiplayer is not released/);assert.doesNotMatch(s,/id="online-match"|src="\/core\/canasta-online.js"/)}
 const api=await fetch(origin+'/social-api/v1/canasta-matches',{redirect:'manual',cache:'no-store',signal:AbortSignal.timeout(30000)});assert.ok([401,403,404,503].includes(api.status),'unexpected unauthenticated status '+api.status);
 const cfg=await fetch(origin+'/runtime-config.json',{cache:'no-store'});assert.deepEqual(await cfg.json(),JSON.parse(await readFile(resolve(evidence,'previous-runtime.json'))));
 await writeFile(resolve(evidence,'LIVE-HTTP.json'),JSON.stringify({status:'PASS',origin,files:results,analytics,unauthenticatedStatus:api.status,productionMultiplayer:false},null,2)+'\n');console.log('CA09 LIVE HTTP PASS',results.length,api.status);
}else throw Error('mode required');
