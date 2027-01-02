import test from 'node:test';
import assert from 'node:assert/strict';
import {roads,statistics,validateHistory} from './history.mjs';
import {createTable,STORAGE_KEY} from './table-controller.mjs';
import * as S from './shoe.mjs';
const R=s=>[...s].map(k=>({B:'BANKER',P:'PLAYER',T:'TIE'})[k]);
const colors=(r,k)=>r[k].map(m=>m.kind==='RED'?'R':'B').join('');
test('chronological six-row Bead Plate, leading and consecutive ties and all-tie shoe',()=>{
 const x=roads(R('TTBBTPPBT'));assert.equal(x.bead.length,9);assert.deepEqual(x.bead.map(m=>[m.col,m.row]),[[0,0],[0,1],[0,2],[0,3],[0,4],[0,5],[1,0],[1,1],[1,2]]);
 assert.deepEqual(x.big.map(m=>[m.kind,m.col,m.row,m.ties]),[['BANKER',0,0,2],['BANKER',0,1,1],['PLAYER',1,0,0],['PLAYER',1,1,0],['BANKER',2,0,1]]);
 assert.deepEqual(roads(R('TTT')).big,[{kind:'TIE',col:0,row:0,ties:3,round:1}]);assert.equal(roads(R('TTT')).eye.length,0);
});
test('derived-road start thresholds, comparisons and independent fixed vectors',()=>{
 const x=roads(R('BBBPBBPPPPBPPB'));
 assert.equal(colors(x,'eye'),'BBBRBRBBBB'); // verified by logical columns, exact chronological mark order
 assert.equal(colors(x,'small'),'RBBRRBBRB');
 assert.equal(colors(x,'cockroach'),'RRBBRRR');
 assert.equal(roads(R('BP')).eye.length,0);
 assert.equal(colors(roads(R('BPP')),'eye'),'B');
 assert.equal(colors(roads(R('BPB')),'eye'),'R');
 assert.equal(roads(R('BPB')).small.length,0);
 assert.equal(colors(roads(R('BPBB')),'small'),'B');
 assert.equal(roads(R('BPBP')).cockroach.length,0);
 assert.equal(colors(roads(R('BPBPP')),'cockroach'),'B');
 const plain=roads(R('BBBPBBPPPPBPPB')),ties=roads(R('TBBTBPBBTPPPPBPTPB'));
 for(const key of ['eye','small','cockroach'])assert.equal(colors(plain,key),colors(ties,key));
});
test('dragon tails and collision-safe six-row placements',()=>{
 const x=roads(R('BBBBBBBBPPPPPPPPPPBBBBBBBBB'));
 for(const key of ['big','eye','small','cockroach']){const cells=x[key];assert.equal(new Set(cells.map(m=>m.col+':'+m.row)).size,cells.length);assert.ok(cells.every(m=>m.row>=0&&m.row<6));}
 assert.deepEqual(x.big.slice(0,8).map(m=>[m.col,m.row]),[[0,0],[0,1],[0,2],[0,3],[0,4],[0,5],[1,5],[2,5]]);
 assert.deepEqual(x.big.slice(8,14).map(m=>[m.col,m.row]),[[1,0],[1,1],[1,2],[1,3],[1,4],[2,4]]);
});
const card=(rank,suit='C')=>({rank,suit});
test('natural counts distinguish 8 and 9 including both hands, no false natural',()=>{
 const rows=validateHistory([
 {roundNo:1,generation:1,player:[card('4'),card('4','D')],banker:[card('4','H'),card('5')],result:{outcome:'BANKER',playerTotal:8,bankerTotal:9,natural:true,cardsDealt:4},own:{selection:'BANKER',stakeMinor:100,netMinor:95,balanceMinor:500095}},
 {roundNo:2,generation:1,player:[card('3'),card('2'),card('4')],banker:[card('3','D'),card('3','H')],result:{outcome:'PLAYER',playerTotal:9,bankerTotal:6,natural:false,cardsDealt:5},own:{selection:'BANKER',stakeMinor:100,netMinor:-100,balanceMinor:499995}},
 {roundNo:4,generation:2,player:[card('4'),card('4','D')],banker:[card('3','H'),card('5')],result:{outcome:'TIE',playerTotal:8,bankerTotal:8,natural:true,cardsDealt:4},own:{selection:'PLAYER',stakeMinor:100,netMinor:0,balanceMinor:499995}}
 ]);
 const s=statistics(rows);assert.deepEqual([s.rounds,s.PLAYER,s.BANKER,s.TIE,s.naturalRounds,s.playerNatural8,s.playerNatural9,s.bankerNatural8,s.bankerNatural9,s.wins,s.losses,s.pushes,s.netMinor],[3,1,1,1,2,2,0,1,1,1,1,1,-5]);
 assert.throws(()=>validateHistory([...rows,rows[0]]));
 assert.throws(()=>validateHistory([{...rows[0],result:{...rows[0].result,natural:false}}]));
 assert.throws(()=>validateHistory([{...rows[0],own:{...rows[0].own,netMinor:100}}]));
});
test('local ledger history replays full settled session, omits void, survives reload and reset',()=>{
 const m=new Map(),storage={getItem:k=>m.get(k)??null,setItem:(k,v)=>m.set(k,v)};let t=createTable({storage,shoe:S.createSeededFixture('history',123)});
 for(let i=0;i<45;i++){if(i%2===0){t.edit('SELECT',{selection:['BANKER','PLAYER','TIE'][i%3]});t.edit('ADJUST',{direction:1});}t.lock();t.recover();if(i!==44)t.next();}
 const rows=t.history();assert.equal(rows.length,45);assert.equal(t.view().history.length,40);assert.equal(statistics(rows).ownRounds,45);assert.equal(statistics(rows).abstentions,22);assert.equal(statistics(rows).netMinor,t.view().session.balanceMinor-500000);assert.ok(!JSON.stringify(rows).includes('"copy"'));const raw=storage.getItem(STORAGE_KEY);t=createTable({storage});assert.deepEqual(t.history(),rows);assert.equal(storage.getItem(STORAGE_KEY),raw);t.reset();assert.deepEqual(t.history(),rows);t.next();t.voidActive();assert.equal(t.history().length,45);t.newGame();assert.equal(t.history().length,0);
});
