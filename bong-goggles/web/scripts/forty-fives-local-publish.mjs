import {readFile,writeFile,mkdir,stat,readdir} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
const hash=b=>createHash('sha256').update(b).digest('hex');
const enabled='export const FF_LOCAL_ENABLED=true;\n',disabled='export const FF_LOCAL_ENABLED=false;\n';
const base='games/45s/';
const engine=['engine.mjs','profile.mjs','bot.mjs','bot-observation.mjs','bot-policy.mjs','trick-bot-tools.mjs'];
const play=['index.html','table.css','entry.mjs','controller.mjs','persistence.mjs'];
export function fortyFivesReleaseMode({env=process.env,production=false}={}){
 const mode=env.BG_FORTY_FIVES_ACTIVATION??(production&&env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main'?'production-local':'disabled');
 if(!['disabled','production-local','restricted-local'].includes(mode))throw Error('Invalid Forty-Fives activation');
 if(mode==='restricted-local'&&(production||env.BG_FF09_RESTRICTED!=='1'||env.CF_PAGES==='1'||env.CF_PAGES_BRANCH))throw Error('Restricted local staging only');
 if(mode==='production-local'&&(!production||env.CF_PAGES!=='1'||env.CF_PAGES_BRANCH!=='main'))throw Error('Forty-Fives production release requires main Cloudflare Pages');
 return mode;
}
function sources(web){
 const p=resolve(web,'../../packages/forty-fives');
 return new Map([...engine.map(n=>[n,resolve(p,n)]),...play.map(n=>['play/'+n,resolve(p,'tabletop',n)]),['play/art.mjs',resolve(web,'core/forty-fives-art.js')],['online/index.html',resolve(web,'scripts/forty-fives-online-locked.html')]]);
}
export async function publishFortyFivesLocal(web,out,options={}){
 const mode=fortyFivesReleaseMode(options),flag=resolve(out,'core/forty-fives-release.js');
 await mkdir(dirname(flag),{recursive:true});
 if(mode==='disabled'){await writeFile(flag,disabled);return {enabled:false};}
 const records=[];
 for(const [name,source] of sources(web)){
  const b=await readFile(source),dest=resolve(out,base,name);await mkdir(dirname(dest),{recursive:true});await writeFile(dest,b);records.push({name,bytes:b.length,sha256:hash(b)});
 }
 await writeFile(resolve(out,base,'local-manifest.json'),JSON.stringify({schemaVersion:1,entry:base+'play/index.html',online:false,files:records},null,2)+'\n');
 await writeFile(flag,enabled);
 return {enabled:true,files:records};
}
export async function verifyFortyFivesLocal(web,out,options={}){
 const mode=fortyFivesReleaseMode(options),flag='core/forty-fives-release.js',paths=new Set([flag]);
 assert.equal(await readFile(resolve(out,flag),'utf8'),mode!=='disabled'?enabled:disabled);
 const artRoot='assets/games/45s/',sourceManifest=JSON.parse(await readFile(resolve(web,artRoot,'asset-manifest.json'),'utf8'));
 const approved=sourceManifest.assets.filter(a=>a.role==='runtime');assert.equal(approved.length,453);
 const art=JSON.parse(await readFile(resolve(out,artRoot,'asset-manifest.json'),'utf8'));assert.equal(art.assets.length,approved.length);
 const artNames=new Set();
 for(const a of approved){
  const name=artRoot+a.path,b=await readFile(resolve(out,name)),original=await readFile(resolve(web,name));
  assert.deepEqual(b,original,name);assert.equal(b.length,a.bytes);assert.equal(createHash('sha1').update('blob '+b.length+'\0').update(b).digest('hex'),a.blob);
  assert.ok(!artNames.has(name));artNames.add(name);paths.add(name);
  const record=art.assets.find(x=>x.path===a.path);assert.ok(record);assert.equal(record.sha256,hash(b));assert.equal(record.bytes,b.length);
 }
 for(const [name,source] of [['games/45s/artwork/index.html','core/forty-fives-artwork-preview.html'],['core/forty-fives-art.js','core/forty-fives-art.js'],['core/forty-fives-artwork-preview.html','core/forty-fives-artwork-preview.html'],['core/forty-fives-artwork-preview.js','core/forty-fives-artwork-preview.js'],['core/forty-fives-artwork.css','core/forty-fives-artwork.css']]){
  assert.deepEqual(await readFile(resolve(out,name)),await readFile(resolve(web,source)),name);paths.add(name);
 }
 paths.add(artRoot+'asset-manifest.json');
 if(mode==='disabled'){
  for(const name of ['play','online','local-manifest.json','engine.mjs'])await assert.rejects(stat(resolve(out,base,name)),{code:'ENOENT'});
 }else{
  const expected=sources(web),report=JSON.parse(await readFile(resolve(out,base,'local-manifest.json'),'utf8'));
  assert.equal(report.entry,base+'play/index.html');assert.equal(report.online,false);assert.deepEqual(report.files.map(x=>x.name).sort(),[...expected.keys()].sort());
  let codeBytes=0;for(const rec of report.files){const b=await readFile(resolve(out,base,rec.name));assert.deepEqual(b,await readFile(expected.get(rec.name)),rec.name);assert.equal(b.length,rec.bytes);assert.equal(hash(b),rec.sha256);codeBytes+=b.length;paths.add(base+rec.name);}
  assert.ok(codeBytes<256*1024,'bounded Forty-Fives runtime');paths.add(base+'local-manifest.json');
  async function walk(dir,prefix=''){const result=[];for(const e of await readdir(dir,{withFileTypes:true})){if(e.isDirectory())result.push(...await walk(resolve(dir,e.name),prefix+e.name+'/'));else{assert.ok(e.isFile());result.push(prefix+e.name)}}return result;}
  assert.deepEqual((await walk(resolve(out,base))).sort(),['artwork/index.html','local-manifest.json',...expected.keys()].sort());
 }
 let bytes=0;for(const name of paths)bytes+=(await stat(resolve(out,name))).size;
 return {enabled:mode!=='disabled',assets:453,paths,bytes};
}
