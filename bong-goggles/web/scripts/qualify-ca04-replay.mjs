import assert from 'node:assert/strict';
import {readFileSync,writeFileSync,readdirSync} from 'node:fs';
import {join} from 'node:path';
import {gunzipSync} from 'node:zlib';
import {createHash} from 'node:crypto';
import {newCanasta,applyCanasta,canonicalCanasta,canastaLegalMoves,validateCanasta} from '../core/canasta-engine.js';
const [archive,out]=process.argv.slice(2),counts={2:0,3:0,4:0};let commands=0,failed=0;const seeds=new Set();
for(const folder of readdirSync(archive).filter(x=>/^ca04-sim-/.test(x)).sort()){
 for(const line of gunzipSync(readFileSync(join(archive,folder,'matches.jsonl.gz'))).toString().trim().split('\n')){
  const row=JSON.parse(line);assert.ok(!seeds.has(row.seed));seeds.add(row.seed);
  let s=newCanasta(row.players,{dealer:row.dealer,deck:row.decks[0]});s.events=[];let deckIndex=1;
  for(const [i,c] of row.commands.entries()){
   const before=row.error&&i===row.commands.length-1?canonicalCanasta(s):null;
   const r=applyCanasta(s,c,{nextDeck:c.type==='next'?row.decks[deckIndex++]:undefined});
   if(row.error&&i===row.commands.length-1){assert.equal(row.seed,3389300608);assert.equal(c.version,171);assert.equal(c.type,'capture');assert.equal(r.ok,false);assert.ok(['no-legal-exit','action'].includes(r.error));assert.equal(canonicalCanasta(s),before);assert.ok(canastaLegalMoves(s,s.turn).length>0);failed++;break}
   assert.ok(r.ok,row.seed+' '+i+' '+r.error);s=r.state;s.events=[];commands++;
  }
  if(!row.error){validateCanasta(s);assert.equal(s.phase,'match');assert.deepEqual(s.scores,row.terminal.scores);assert.deepEqual(s.winners,row.terminal.winners);assert.equal(createHash('sha256').update(canonicalCanasta(s)).digest('hex'),row.terminal.hash);counts[row.players]++}
 }
 console.log(folder+' replayed '+JSON.stringify(counts));
}
assert.deepEqual(counts,{2:1000,3:1000,4:999});assert.equal(seeds.size,3000);assert.equal(failed,1);
writeFileSync(out,JSON.stringify({retained:counts,uniqueSeeds:seeds.size,commands,blockedOriginalDeadlock:failed,unchangedTerminalHashes:2999,mode:'authoritative journal replay; no repeated AI decisions'},null,2)+'\n');
