import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,rm,readFile,writeFile,cp} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {rummyReleaseMode,verifyRummyBackend,publishRummyLocal,verifyRummyLocal,verifyLocalFiles,RUMMY_RELEASE_AUTHORIZATION,RUMMY_RULESET_BLOB} from '../scripts/rummy-local-publish.mjs';
const root=resolve(import.meta.dirname,'..');
const prod={CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_RUMMY_ACTIVATION:'production-online',BG_ACCOUNT_SOCIAL_ACTIVATION:'true',BG_SOCIAL_API_URL:'https://bonggoggles-social.onrender.com',BG_RUMMY_RELEASE_AUTHORIZATION:RUMMY_RELEASE_AUTHORIZATION};
const url='https://bonggoggles.420integrated.org/social-api/rummy-readiness';
const ready={ready:true,rummyProduction:true,workerReady:true,rulesetBlob:RUMMY_RULESET_BLOB,toolchain:'go1.26.12',releaseAuthorization:RUMMY_RELEASE_AUTHORIZATION};
const reply=(data=ready,overrides={})=>async (u,options)=>{assert.equal(u,url);assert.equal(options.redirect,'error');return {ok:true,url,headers:new Headers({'content-type':'application/json'}),json:async()=>data,...overrides}};
test('RUM-12 exact opt-in; local and rollback defaults preserved',async()=>{
 assert.equal(await rummyReleaseMode(root,{env:prod,production:true}),'production-online');
 assert.equal(await rummyReleaseMode(root,{env:{CF_PAGES:'1',CF_PAGES_BRANCH:'main'},production:true}),'production-local');
 assert.equal(await rummyReleaseMode(root,{env:{...prod,BG_RUMMY_ACTIVATION:'disabled'},production:true}),'disabled');
 for(const changed of [{BG_RUMMY_RELEASE_AUTHORIZATION:''},{BG_ACCOUNT_SOCIAL_ACTIVATION:'false'},{BG_CLASSIC_ROOMS_ACTIVATION:'false'},{BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'false'},{BG_SOCIAL_API_URL:'https://example.org'},{CF_PAGES_BRANCH:'preview'},{CF_PAGES:'0'}])await assert.rejects(rummyReleaseMode(root,{env:{...prod,...changed},production:true}));
 await assert.rejects(rummyReleaseMode(root,{env:prod,production:false}));
});
test('RUM-12 fails closed on unhealthy or different live backend',async()=>{
 assert.equal(await verifyRummyBackend(reply()),true);
 for(const change of [{ready:false},{rummyProduction:false},{workerReady:false},{rulesetBlob:'other'},{toolchain:'go1.26.11'},{releaseAuthorization:'wrong'}])await assert.rejects(verifyRummyBackend(reply({...ready,...change})));
 for(const change of [{ok:false},{url:'https://example.org'},{headers:new Headers({'content-type':'text/html'})}])await assert.rejects(verifyRummyBackend(reply(ready,change)));
 await assert.rejects(verifyRummyBackend(async()=>{throw Error('unavailable')}));
});
test('RUM-12 isolated production-layout package uses exact online code, navigation and local play',async()=>{
 const t=await mkdtemp(resolve(tmpdir(),'rum12-online-'));try{
 const out=resolve(t,'out');
 await assert.rejects(publishRummyLocal(root,out,{env:prod,production:true,fetchImpl:reply({...ready,ready:false})}),/readiness identity/);
 const r=await publishRummyLocal(root,out,{env:prod,production:true,fetchImpl:reply()});assert.equal(r.online,true);assert.equal(r.art.length,203);assert.equal(r.files.length,22);
 assert.equal((await verifyLocalFiles(root,out,{online:true})).size,24);
 await assert.rejects(verifyLocalFiles(root,out));
 const flag=await readFile(resolve(out,'core/rummy-release.js'));await cp(resolve(root,'core'),resolve(out,'core'),{recursive:true});await writeFile(resolve(out,'core/rummy-release.js'),flag);await writeFile(resolve(out,'package.json'),'{"type":"module"}');
 assert.equal((await verifyRummyLocal(root,out,{env:prod,production:true})).online,true);
 const {renderGameCatalogue,renderClassicGamePage}=await import(pathToFileURL(resolve(out,'core/games-ui.js')));
 const {renderClassicsCatalogue}=await import(pathToFileURL(resolve(out,'core/classics-ui.js')));
 for(const html of [renderGameCatalogue(),renderClassicGamePage('rummy'),renderClassicsCatalogue()]){assert.match(html,/href="\/games\/rummy\/play\//);assert.match(html,/href="\/games\/rummy\/online\//)}
 const online=await readFile(resolve(out,'games/rummy/online/index.html'),'utf8');assert.match(online,/online-entry\.mjs/);assert.doesNotMatch(online,/multiplayer is deferred/);
 await writeFile(resolve(out,'games/rummy/online/online-model.mjs'),'corrupt');await assert.rejects(verifyLocalFiles(root,out,{online:true}));
 }finally{await rm(t,{recursive:true,force:true})}
});
