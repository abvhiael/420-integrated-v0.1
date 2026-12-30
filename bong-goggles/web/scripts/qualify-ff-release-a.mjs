import assert from 'node:assert/strict';
import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
import {fortyFivesReleaseMode,verifyFortyFivesLocal} from './forty-fives-local-publish.mjs';
const web=resolve(import.meta.dirname,'..'),out=resolve(web,'dist'),evidence=resolve(process.env.FF_A_EVIDENCE);
const origin=process.env.FF_A_ORIGIN||null;
await mkdir(evidence,{recursive:true});
const digest=b=>createHash('sha256').update(b).digest('hex');
const at=p=>pathToFileURL(resolve(out,p)).href;
const fetchAsset=async(path,expected)=>{
 const r=await fetch(origin+'/'+path,{cache:'no-store',signal:AbortSignal.timeout(30000)});
 assert.equal(r.status,200,path);const b=Buffer.from(await r.arrayBuffer());assert.equal(digest(b),expected,path);return b.length;
};
if(!origin){
 assert.equal(fortyFivesReleaseMode({env:{},production:false}),'disabled');
 assert.equal(fortyFivesReleaseMode({env:{CF_PAGES:'1',CF_PAGES_BRANCH:'preview'},production:true}),'disabled');
 assert.throws(()=>fortyFivesReleaseMode({env:{CF_PAGES:'1',CF_PAGES_BRANCH:'preview',BG_FORTY_FIVES_ACTIVATION:'production-local'},production:true}));
 assert.equal(fortyFivesReleaseMode({env:{CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_FORTY_FIVES_ACTIVATION:'disabled'},production:true}),'disabled');
 const result=await verifyFortyFivesLocal(web,out,{production:true});assert.equal(result.enabled,true);
 const {classicGameById,CLASSIC_COLLECTIONS}=await import(at('core/classics.js'));
 const {renderGameCatalogue,renderClassicGamePage}=await import(at('core/games-ui.js'));
 const {renderClassicsCatalogue}=await import(at('core/classics-ui.js'));
 assert.equal(classicGameById('45s').status,'local');
 assert.ok(CLASSIC_COLLECTIONS.find(x=>x.id==='canadian').games.some(x=>x.id==='45s'));
 for(const html of [renderGameCatalogue(),renderClassicGamePage('45s'),renderClassicsCatalogue()])assert.ok(html.includes('href="/games/45s/play/"'));
 const paths=[...result.paths,'core/classics.js','core/games-ui.js','core/classics-ui.js','core/classic-rooms.js'];
 const records=[];for(const path of paths.sort()){const b=await readFile(resolve(out,path));records.push({path,bytes:b.length,sha256:digest(b)});}
 await writeFile(resolve(evidence,'published-files.json'),JSON.stringify({assets:453,files:records,localOnly:true},null,2)+'\n');
 console.log(JSON.stringify({scope:'production-local publisher, all source artwork and catalogue',assets:result.assets,files:records.length,bytes:result.bytes,localOnly:true}));
}else{
 const manifest=JSON.parse(await readFile(resolve(evidence,'published-files.json'),'utf8'));
 assert.equal(manifest.assets,453);assert.equal(manifest.localOnly,true);
 let verified=0;for(let i=0;i<manifest.files.length;i+=8)await Promise.all(manifest.files.slice(i,i+8).map(async r=>{
  // Cloudflare normalizes index.html redirects; fetch follows redirects and hashes actual response.
  assert.equal(await fetchAsset(r.path,r.sha256),r.bytes);verified++;
 }));
 await writeFile(resolve(evidence,'live-assets.json'),JSON.stringify({origin,verified,assets:453,failed:0},null,2)+'\n');
 console.log(JSON.stringify({origin,verified,assets:453,failed:0}));
}
