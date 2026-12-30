import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,mkdir,rm,readFile,writeFile,cp,stat} from 'node:fs/promises';
import {resolve} from 'node:path';
import {tmpdir} from 'node:os';
import {pathToFileURL} from 'node:url';
import {buildRestrictedRummyCandidate,publishRummyLocal,rummyReleaseMode,verifyRummyLocal,verifyLocalFiles} from '../scripts/rummy-local-publish.mjs';
const root=resolve(import.meta.dirname,'..');
const prod={CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_RUMMY_ACTIVATION:'production-local'};
test('RUM-11 production local is authorized, preview remains disabled and rollback is explicit',async()=>{
 const t=await mkdtemp(resolve(tmpdir(),'rum11-hold-'));try{
 const out=resolve(t,'out');assert.equal(await rummyReleaseMode(root,{env:prod,production:true}),'production-local');assert.equal(await rummyReleaseMode(root,{env:{CF_PAGES:'1',CF_PAGES_BRANCH:'main'},production:true}),'production-local');assert.equal(await rummyReleaseMode(root,{env:{CF_PAGES:'1',CF_PAGES_BRANCH:'preview'},production:false}),'disabled');
 await assert.rejects(rummyReleaseMode(root,{env:{...prod,CF_PAGES_BRANCH:'preview'},production:true}),/main Cloudflare/);
 await assert.rejects(buildRestrictedRummyCandidate(root,out,{env:{RUMMY_INTERNAL_TABLETOP:'1',CF_PAGES:'1'}}),/outside deployable/);
 await assert.rejects(buildRestrictedRummyCandidate(root,resolve(root,'dist/rum11'),{env:{RUMMY_INTERNAL_TABLETOP:'1'}}),/outside deployable/);
 await mkdir(resolve(out,'core'),{recursive:true});for(const n of ['rummy-art.js','rummy-art.json'])await cp(resolve(root,'core',n),resolve(out,'core',n));
 const report=await publishRummyLocal(root,out,{env:{CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_RUMMY_ACTIVATION:'disabled'},production:true});assert.equal(report.enabled,false);assert.deepEqual(report.art.map(x=>x.name),['rummy-logo.png']);
 assert.equal((await verifyRummyLocal(root,out,{env:{CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_RUMMY_ACTIVATION:'disabled'},production:true})).enabled,false);
 await assert.rejects(stat(resolve(out,'games/rummy')),{code:'ENOENT'});
 }finally{await rm(t,{recursive:true,force:true})}
});
test('RUM-11 restricted release-layout candidate has exact local files, catalogue and no online code',async()=>{
 const t=await mkdtemp(resolve(tmpdir(),'rum11-candidate-'));try{
 const out=resolve(t,'out');const r=await buildRestrictedRummyCandidate(root,out,{env:{RUMMY_INTERNAL_TABLETOP:'1'}});assert.equal(r.art.length,203);assert.equal(r.files.length,15);
 const paths=await verifyLocalFiles(root,out);assert.equal(paths.size,17);
 // Copy source core modules for the isolated catalogue render, never deploy.
 const flag=await readFile(resolve(out,'core/rummy-release.js'));await cp(resolve(root,'core'),resolve(out,'core'),{recursive:true});await writeFile(resolve(out,'core/rummy-release.js'),flag);await writeFile(resolve(out,'package.json'),'{"type":"module"}');
 const {classicGameById,CLASSIC_COLLECTIONS}=await import(pathToFileURL(resolve(out,'core/classics.js')));
 const {renderGameCatalogue,renderClassicGamePage}=await import(pathToFileURL(resolve(out,'core/games-ui.js')));
 const {renderClassicsCatalogue}=await import(pathToFileURL(resolve(out,'core/classics-ui.js')));
 assert.equal(classicGameById('rummy').status,'local');assert.ok(CLASSIC_COLLECTIONS.find(c=>c.id==='main').games.some(g=>g.id==='rummy'));
 for(const html of [renderGameCatalogue(),renderClassicGamePage('rummy'),renderClassicsCatalogue()]){assert.match(html,/href="\/games\/rummy\/play\//);assert.doesNotMatch(html,/href="\/games\/rummy\/online\//)}
 assert.match(renderGameCatalogue(),/\/assets\/games\/rummy\/rummy-logo\.png/);
 const lock=await readFile(resolve(out,'games/rummy/online/index.html'),'utf8');assert.match(lock,/multiplayer is deferred/);assert.doesNotMatch(lock,/<script\b/);
 const target=resolve(out,'games/rummy/play/entry.mjs');await writeFile(target,'corrupt');await assert.rejects(verifyLocalFiles(root,out));
 }finally{await rm(t,{recursive:true,force:true})}
});
