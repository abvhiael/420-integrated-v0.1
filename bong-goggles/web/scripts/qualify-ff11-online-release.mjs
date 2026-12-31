import assert from 'node:assert/strict';
import {cp,mkdir,mkdtemp,readFile,writeFile,rm} from 'node:fs/promises';
import {resolve} from 'node:path';
import {tmpdir} from 'node:os';
import {pathToFileURL} from 'node:url';
import {createHash} from 'node:crypto';
import {publishFortyFivesLocal,verifyFortyFivesLocal,FF_RELEASE_EVIDENCE} from './forty-fives-local-publish.mjs';

const web=resolve(import.meta.dirname,'..'),out=resolve(web,'dist'),evidence=resolve(process.env.FF_A_EVIDENCE);
const temp=await mkdtemp(resolve(tmpdir(),'ff11-release-'));
const hash=b=>createHash('sha256').update(b).digest('hex');
const env={...process.env,CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_ACCOUNT_SOCIAL_ACTIVATION:'true',BG_CLASSIC_ROOMS_ACTIVATION:'true',BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'true',BG_SOCIAL_API_URL:'https://bonggoggles-social.onrender.com',BG_FORTY_FIVES_ACTIVATION:'production-online',BG_FORTY_FIVES_RELEASE_AUTHORIZATION:FF_RELEASE_EVIDENCE};
const originalFlag=await readFile(resolve(out,'core/forty-fives-release.js'));
try{
 // Reuse the already-built artwork bytes and shared core dependencies; the
 // opt-in release is staged separately and is never the uploaded package.
 await cp(resolve(out,'core'),resolve(temp,'core'),{recursive:true});
 await cp(resolve(out,'assets/games/45s'),resolve(temp,'assets/games/45s'),{recursive:true});
 await cp(resolve(out,'games/45s'),resolve(temp,'games/45s'),{recursive:true});
 await writeFile(resolve(temp,'package.json'),'{"type":"module"}');
 const result=await publishFortyFivesLocal(web,temp,{production:true,env});assert.equal(result.enabled,true);
 const verified=await verifyFortyFivesLocal(web,temp,{production:true,env});
 const at=p=>pathToFileURL(resolve(temp,p)).href;
 const {classicGameById,CLASSIC_COLLECTIONS}=await import(at('core/classics.js'));
 const {renderGameCatalogue,renderClassicGamePage}=await import(at('core/games-ui.js'));
 const {renderClassicsCatalogue}=await import(at('core/classics-ui.js'));
 assert.equal(classicGameById('45s').status,'local');
 assert.ok(CLASSIC_COLLECTIONS.find(x=>x.id==='canadian').games.some(x=>x.id==='45s'));
 for(const html of [renderGameCatalogue(),renderClassicGamePage('45s'),renderClassicsCatalogue()]){
  assert.ok(html.includes('href="/games/45s/play/"'));
  assert.ok(html.includes('href="/games/45s/online/"'));
 }
 assert.match(await readFile(resolve(temp,'games/45s/online/index.html'),'utf8'),/id="ff-online"/);
 assert.match(await readFile(resolve(temp,'games/45s/play/index.html'),'utf8'),/href="\/games\/45s\/online\/"/);
 assert.match(await readFile(resolve(temp,'core/forty-fives-online-entry.js'),'utf8'),/\{enabled:true\}/);
 const onlinePaths=[];for(const name of [...verified.paths].sort()){const b=await readFile(resolve(temp,name));onlinePaths.push({path:name,bytes:b.length,sha256:hash(b)});}
 // Explicit rollback must restore the locked route and disabled entry.
 await publishFortyFivesLocal(web,temp,{production:true,env:{...env,BG_FORTY_FIVES_ACTIVATION:'production-local'}});
 const rollback=await verifyFortyFivesLocal(web,temp,{production:true,env:{...env,BG_FORTY_FIVES_ACTIVATION:'production-local'}});
 assert.match(await readFile(resolve(temp,'games/45s/online/index.html'),'utf8'),/Online multiplayer is not yet available/);
 assert.match(await readFile(resolve(temp,'core/forty-fives-online-entry.js'),'utf8'),/\{enabled:false\}/);
 assert.doesNotMatch(await readFile(resolve(temp,'games/45s/play/index.html'),'utf8'),/href="\/games\/45s\/online\/"/);
 assert.deepEqual(await readFile(resolve(out,'core/forty-fives-release.js')),originalFlag);
 await mkdir(evidence,{recursive:true});
 await writeFile(resolve(evidence,'online-release-candidate.json'),JSON.stringify({productionOptIn:true,onlineCandidateOnly:true,productionActivation:false,assets:verified.assets,files:onlinePaths,rollbackVerified:rollback.enabled},null,2)+'\n');
 console.log('FF11_ONLINE_RELEASE_PACKAGE_PASS assets='+verified.assets+' rollback=pass; production package unchanged');
}finally{await rm(temp,{recursive:true,force:true});}
