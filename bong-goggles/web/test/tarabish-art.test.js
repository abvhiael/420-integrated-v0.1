import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,readFile,rm,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {tmpdir} from 'node:os';
import {TB_CARD_NAMES,TB_NAMES,TB_REFERENCES,TB_LOGO,TB_CARD_BACK,tarabishArt} from '../core/tarabish-art.js';
import {TB_CARD_REPAIRS} from '../scripts/tarabish-card-repair.mjs';
import {publishTarabishArt,verifyPublishedTarabishArt} from '../scripts/tarabish-art-publish.mjs';
const root=resolve(import.meta.dirname,'..');
test('TB-01 registration has exactly one complete 36-card deck and excludes reference-only panels',()=>{
 const expected=['clubs','diamonds','hearts','spades'].flatMap(s=>['10','6','7','8','9','a','j','k','q'].map(r=>'cards/'+s+'-'+r+'.png'));
 assert.deepEqual(TB_CARD_NAMES,expected);
 assert.equal(TB_NAMES.length,90);assert.equal(TB_REFERENCES.length,4);
 for(const n of TB_REFERENCES)assert.throws(()=>tarabishArt(n));
 assert.throws(()=>tarabishArt('../missing.png'));
 assert.equal(TB_LOGO,'/assets/games/tarabish/tarabish-logo.png');
 assert.equal(TB_CARD_BACK,'/assets/games/tarabish/cards/back-tartan.png');
});
test('TB-01 publication verifies all pinned sources, corrections, normalized back and output identity',async()=>{
 const out=await mkdtemp(resolve(tmpdir(),'tarabish-art-'));
 try{
  await publishTarabishArt(root,out);
  const result=await verifyPublishedTarabishArt(root,out);assert.equal(result.sourceCount,94);assert.equal(result.count,90);
  const dir=resolve(out,'assets/games/tarabish');
  const m=JSON.parse(await readFile(resolve(dir,'asset-manifest.json'),'utf8'));
  assert.equal(m.sourceAssets.length,94);assert.equal(m.publishedAssets.length,90);
  assert.deepEqual(m.publishedAssets.filter(p=>p.corrected).map(p=>p.path).sort(),[...TB_CARD_REPAIRS,'cards/back-tartan.png'].sort());
  for(const p of m.publishedAssets){if(p.corrected)assert.notEqual(p.sha256,p.sourceSha256,p.path);else assert.equal(p.sha256,p.sourceSha256,p.path);if(p.path.startsWith('cards/'))assert.deepEqual([p.width,p.height,p.alpha],[158,209,true]);}
  await writeFile(resolve(dir,'cards/spades-6.png'),'corrupt');
  await assert.rejects(verifyPublishedTarabishArt(root,out));
 }finally{await rm(out,{recursive:true,force:true});}
});
