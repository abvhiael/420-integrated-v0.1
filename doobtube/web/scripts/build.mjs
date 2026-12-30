import fs from 'node:fs';
import path from 'node:path';
import {createHash} from 'node:crypto';
import {spawnSync} from 'node:child_process';
const root=path.resolve(import.meta.dirname,'..'),dist=path.join(root,'dist');
const commit=/^[0-9a-f]{40}$/;
const git=spawnSync('git',['rev-parse','HEAD'],{cwd:root,encoding:'utf8'});
const actual=git.status===0?git.stdout.trim():null;
const hints=[process.env.DOOBTUBE_SOURCE_SHA,process.env.WORKERS_CI_COMMIT_SHA,process.env.CF_PAGES_COMMIT_SHA,process.env.GITHUB_SHA].filter(Boolean);
if(hints.some(x=>!commit.test(x)))throw Error('Invalid source revision');
const source=actual||hints[0]||'local';
if(process.env.DOOBTUBE_RELEASE_BUILD==='1'&&(!commit.test(source)||hints.some(x=>x!==source)))throw Error('Exact release source revision required');
if(actual&&!commit.test(actual))throw Error('Invalid checked-out revision');
fs.rmSync(dist,{recursive:true,force:true});fs.mkdirSync(dist,{recursive:true});
for(const f of ['index.html','app.js','420id-client.mjs','styles.css','runtime-config.json','doobtube-logo.webp'])fs.copyFileSync(path.join(root,f),path.join(dist,f));
fs.cpSync(path.join(root,'core'),path.join(dist,'core'),{recursive:true});
fs.copyFileSync(path.join(dist,'index.html'),path.join(dist,'404.html'));
const headers=JSON.parse(fs.readFileSync(path.join(root,'security-headers.json'),'utf8')).headers;
fs.writeFileSync(path.join(dist,'_headers'),['/*','  Cache-Control: no-store',...Object.entries(headers).map(([k,v])=>'  '+k+': '+v)].join('\n')+'\n');
fs.writeFileSync(path.join(dist,'build-meta.json'),JSON.stringify({schema:'doobtube-web-build-v1',sourceSha:source,productionOrigin:null,execution:'FAIL_CLOSED_UNTIL_CANONICAL_RUNTIME_RESOLVED',runtimeConfig:'PACKAGED_FAIL_CLOSED; canonical gateway generates its own runtime response'},null,2)+'\n');
function inventory(dir,relative=''){
 return fs.readdirSync(dir,{withFileTypes:true}).sort((a,b)=>a.name<b.name?-1:a.name>b.name?1:0).flatMap(entry=>{
  const rel=relative+entry.name,full=path.join(dir,entry.name);
  if(entry.isDirectory())return inventory(full,rel+'/');
  if(!entry.isFile())throw Error('Unexpected non-file in built assets');
  const bytes=fs.readFileSync(full);return [{path:rel,bytes:bytes.length,sha256:createHash('sha256').update(bytes).digest('hex')}];
 });
}
fs.writeFileSync(path.join(dist,'asset-manifest.json'),JSON.stringify({schema:'doobtube-web-assets-v1',sourceSha:source,files:inventory(dist)},null,2)+'\n');
console.log('DoobTube static web build PASS:',source);
