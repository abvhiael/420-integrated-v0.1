import test from 'node:test';
import assert from 'node:assert/strict';
import {goReviewFrame,goReviewSGF,decodeGoReviewJournal} from '../core/go-review.js';
import {replay} from '../core/go-engine.js';
const a=(type,actor,point)=>({type,actor,...(point===undefined?{}:{point})});
test('GO8 replay captures, initial handicap, SGF pass and immutable record',()=>{
 const history=[a('place',1,1),a('place',2,0),a('place',1,19),a('pass',2),a('pass',1),a('resume',2),a('resign',1)];
 const config={handicap:0};const s=replay(config,history),record={config,history,terminal:{reason:s.reason,winner:s.winner,scores:s.scores}};
 const original=JSON.stringify(record);
 assert.deepEqual(goReviewFrame(record,3).captured,[0]);assert.deepEqual(goReviewFrame(record,3).captures,[1,0]);
 assert.equal(goReviewFrame(record,0).board.filter(Boolean).length,0);assert.equal(goReviewFrame(record,7).phase,'finished');
 assert.match(goReviewSGF(record),/RE\[W\+R\].*;B\[ba\];W\[aa\];B\[ab\];W\[\];B\[\]/);assert.equal(JSON.stringify(record),original);
 const handicap={config:{handicap:4},history:[]};assert.equal(goReviewFrame(handicap,0).board.filter(Boolean).length,4);assert.match(goReviewSGF(handicap),/HA\[4\]AB(?:\[[a-s]{2}\]){4}PL\[W\]/);
});
test('GO8 online timeout preserves verified outcome without synthetic played moves',()=>{
 const record={config:{handicap:0,clock:0},history:[a('timeout',1)],online:true,terminal:{reason:'timeout',winner:2,scores:[0,0]}};
 assert.equal(goReviewFrame(record,1).phase,'finished');assert.match(goReviewSGF(record),/RE\[W\+T\]/);
 assert.throws(()=>goReviewFrame({...record,terminal:{...record.terminal,winner:1}},1));
});
test('GO8 scoring freezes board, agreement is bilateral, resumed original position',()=>{
 const config={handicap:0},history=[a('pass',1),a('pass',2)],record={config,history};
 const f=goReviewFrame(record,2);assert.equal(f.phase,'scoring');assert.deepEqual(f.territory,Array(361).fill(7));assert.deepEqual(f.scores,[0,13]);
 const single=replay(config,[...history,a('accept',1)]);assert.equal(single.phase,'scoring');assert.deepEqual(single.accepted,[true,false]);
 const final=replay(config,[...history,a('accept',1),a('accept',2)]);assert.equal(final.phase,'finished');assert.deepEqual(final.scores,[0,13]);
 const resumed=replay(config,[...history,a('confirm-start',1),a('confirm-place',2,180),a('confirm-end',1),a('resume',2)]);assert.deepEqual(resumed.board,f.board);assert.equal(resumed.phase,'active');
 assert.throws(()=>replay(config,[...final.history,a('place',1,0)]));
});

test('GO8 compact journal rejects invalid points, kinds, count and padding',()=>{const pack=words=>btoa(String.fromCharCode(...words.flatMap(n=>[n>>8,n&255])));assert.deepEqual(decodeGoReviewJournal(pack([2,(1<<13)|(1<<9),(2<<9)]),3),[a('place',1,1),a('pass',2),a('resign',1)]);for(const n of [0,362,1<<14,14<<9,(1<<9)|1])assert.throws(()=>decodeGoReviewJournal(pack([n]),1));assert.throws(()=>decodeGoReviewJournal(pack([2]),2))});
