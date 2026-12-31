import {readFile,writeFile,mkdir,stat,readdir} from 'node:fs/promises';
import {resolve,dirname} from 'node:path';
import {createHash} from 'node:crypto';
import assert from 'node:assert/strict';
const hash=b=>createHash('sha256').update(b).digest('hex');
export const FF_RELEASE_EVIDENCE='ff10:0759a52125436bc19198fc1761cd43fd1f6e5591:53029519538';
const flagSource=(local,online=false)=>'export const FF_LOCAL_ENABLED='+local+';\nexport const FF_ONLINE_ENABLED='+online+';\n';
const disabled=flagSource(false);
const onlineModules=['forty-fives-online-entry.js','forty-fives-online.js','forty-fives-online-protocol.js','forty-fives-online.css'];
const base='games/45s/';
const engine=['engine.mjs','profile.mjs','bot.mjs','bot-observation.mjs','bot-policy.mjs','trick-bot-tools.mjs'];
const play=['index.html','table.css','entry.mjs','controller.mjs','persistence.mjs'];
export function fortyFivesReleaseMode({env=process.env,production=false}={}){
 const mode=env.BG_FORTY_FIVES_ACTIVATION??(production&&env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main'?'production-local':'disabled');
 if(!['disabled','production-local','production-online','restricted-local'].includes(mode))throw Error('Invalid Forty-Fives activation');
 if(mode==='restricted-local'&&(production||env.BG_FF09_RESTRICTED!=='1'||env.CF_PAGES==='1'||env.CF_PAGES_BRANCH))throw Error('Restricted local staging only');
 if(mode.startsWith('production-')&&(!production||env.CF_PAGES!=='1'||env.CF_PAGES_BRANCH!=='main'))throw Error('Forty-Fives production release requires main Cloudflare Pages');
 if(mode==='production-online'&&(env.BG_FORTY_FIVES_RELEASE_AUTHORIZATION!==FF_RELEASE_EVIDENCE||env.BG_ACCOUNT_SOCIAL_ACTIVATION!=='true'||![undefined,'true'].includes(env.BG_CLASSIC_ROOMS_ACTIVATION)||![undefined,'true'].includes(env.BG_CLASSIC_COMMUNICATIONS_ACTIVATION)||env.BG_SOCIAL_API_URL!=='https://bonggoggles-social.onrender.com'||env.BG_FF09_RESTRICTED==='1'))throw Error('FF-11 online release requires explicit evidence and production authenticated dependencies');
 return mode;
}
function sources(web,mode){
 const p=resolve(web,'../../packages/forty-fives');
 return new Map([...engine.map(n=>[n,resolve(p,n)]),...play.map(n=>['play/'+n,resolve(p,'tabletop',n)]),['play/art.mjs',resolve(web,'core/forty-fives-art.js')],['online/index.html',resolve(web,mode==='production-online'?'core/forty-fives-online.html':'scripts/forty-fives-online-locked.html')]]);
}
async function publishedBytes(source,name,online){
 const b=await readFile(source);
 if(online&&name==='play/index.html'){
  const html=b.toString('utf8');assert.ok(html.includes('Return to Games</a>'),'local navigation anchor');
  return Buffer.from(html.replace('Return to Games</a>','Return to Games</a><a href="/games/45s/online/">Online multiplayer (420ID)</a>'));
 }
 if(online&&name==='core/forty-fives-online-entry.js'){
  const js=b.toString('utf8');assert.ok(js.includes('{enabled:false}'),'fail-closed source entry');
  return Buffer.from(js.replace('{enabled:false}','{enabled:true}'));
 }
 return b;
}
export async function publishFortyFivesLocal(web,out,options={}){
 const mode=fortyFivesReleaseMode(options),flag=resolve(out,'core/forty-fives-release.js');
 await mkdir(dirname(flag),{recursive:true});
 // Every non-online publication explicitly restores the disabled entry, even
 // when invoked against a previously generated package.
 if(mode!=='production-online')await writeFile(resolve(out,'core/forty-fives-online-entry.js'),await readFile(resolve(web,'core/forty-fives-online-entry.js')));
 if(mode==='disabled'){await writeFile(flag,disabled);return {enabled:false};}
 const records=[],online=mode==='production-online',onlineFiles=[];
 for(const [name,source] of sources(web,mode)){
  const b=await publishedBytes(source,name,online),dest=resolve(out,base,name);await mkdir(dirname(dest),{recursive:true});await writeFile(dest,b);records.push({name,bytes:b.length,sha256:hash(b)});
 }
 if(online)for(const module of onlineModules){const name='core/'+module,b=await publishedBytes(resolve(web,name),name,true);await writeFile(resolve(out,name),b);onlineFiles.push({name,bytes:b.length,sha256:hash(b)});}
 await writeFile(resolve(out,base,'local-manifest.json'),JSON.stringify({schemaVersion:1,entry:base+'play/index.html',online,files:records,...(online?{onlineFiles}: {})},null,2)+'\n');
 await writeFile(flag,flagSource(true,online));
 return {enabled:true,files:records};
}
export async function verifyFortyFivesLocal(web,out,options={}){
 const mode=fortyFivesReleaseMode(options),flag='core/forty-fives-release.js',paths=new Set([flag]);
 const online=mode==='production-online';
 assert.equal(await readFile(resolve(out,flag),'utf8'),flagSource(mode!=='disabled',online));
 if(!online){const name='core/forty-fives-online-entry.js';assert.deepEqual(await readFile(resolve(out,name)),await readFile(resolve(web,name)),name);}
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
  const expected=sources(web,mode),report=JSON.parse(await readFile(resolve(out,base,'local-manifest.json'),'utf8'));
  assert.equal(report.entry,base+'play/index.html');assert.equal(report.online,online);assert.deepEqual(report.files.map(x=>x.name).sort(),[...expected.keys()].sort());
  let codeBytes=0;for(const rec of report.files){const b=await readFile(resolve(out,base,rec.name));assert.deepEqual(b,await publishedBytes(expected.get(rec.name),rec.name,online),rec.name);assert.equal(b.length,rec.bytes);assert.equal(hash(b),rec.sha256);codeBytes+=b.length;paths.add(base+rec.name);}
  if(online){
   assert.deepEqual(report.onlineFiles.map(x=>x.name).sort(),onlineModules.map(x=>'core/'+x).sort());
   for(const rec of report.onlineFiles){const b=await readFile(resolve(out,rec.name));assert.deepEqual(b,await publishedBytes(resolve(web,rec.name),rec.name,true),rec.name);assert.equal(b.length,rec.bytes);assert.equal(hash(b),rec.sha256);codeBytes+=b.length;paths.add(rec.name);}
  }
  assert.ok(codeBytes<256*1024,'bounded Forty-Fives runtime');paths.add(base+'local-manifest.json');
  async function walk(dir,prefix=''){const result=[];for(const e of await readdir(dir,{withFileTypes:true})){if(e.isDirectory())result.push(...await walk(resolve(dir,e.name),prefix+e.name+'/'));else{assert.ok(e.isFile());result.push(prefix+e.name)}}return result;}
  assert.deepEqual((await walk(resolve(out,base))).sort(),['artwork/index.html','local-manifest.json',...expected.keys()].sort());
 }
 let bytes=0;for(const name of paths)bytes+=(await stat(resolve(out,name))).size;
 return {enabled:mode!=='disabled',assets:453,paths,bytes};
}
