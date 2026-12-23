import {readFile,writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {verifyPublishedSpadesArt,verifySpadesAsset,assertSpadesInventory} from './spades-art-publish.mjs';
const root=resolve(import.meta.dirname,'..'),out=resolve(root,'dist');
const evidence=resolve(process.env.SP1_EVIDENCE_DIR??resolve(root,'../../qualification/sp1'));
await mkdir(evidence,{recursive:true});
await assertSpadesInventory(root,true);
const r=await verifyPublishedSpadesArt(out);
assert.equal(r.count,166);assert.equal(r.records.filter(x=>x.pips!==null).length,36);
for(const a of r.records){
 const source=await readFile(resolve(root,'assets/games/spades',a.name));
 assert.equal(createHash('sha256').update(source).digest('hex'),a.sha256,a.name+' source/readback');
}
const sample=await readFile(resolve(root,'assets/games/spades/card-spades-2.png'));
await assert.rejects(verifySpadesAsset('card-spades-3.png',sample));
await assert.rejects(verifySpadesAsset('card-spades-2.png',Buffer.concat([sample,Buffer.from([0])])));
await assert.rejects(verifySpadesAsset('not-approved.png',sample));
await writeFile(resolve(evidence,'SHA256SUMS'),r.records.map(x=>x.sha256+'  bong-goggles/web/dist/assets/games/spades/'+x.name+'\n').join(''));
await writeFile(resolve(evidence,'ARTWORK-QUALIFICATION.json'),JSON.stringify({status:'PASS',commit:process.env.SP1_SHA??null,count:r.count,compressed:r.total,decoded:r.decoded,negativeChecks:3,records:r.records},null,2)+'\n');
console.log('SP-1 exact source and published artwork qualification passed',r.count,r.total,r.decoded);
