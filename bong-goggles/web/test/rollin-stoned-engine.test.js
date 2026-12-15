import test from 'node:test';
import assert from 'node:assert/strict';
import {FORMATS,CATEGORIES,rawScore,columnTotal,createMatch,scoringOptions,applyAction,replay,standings,secureDice} from '../core/rollin-stoned-engine.js';
const act=(s,type,fields={},seat=s.turn)=>applyAction(s,seat,{type,revision:s.revision,...fields});
const roll=(s,values)=>act(s,'roll',{values});
const score=(s,column,category)=>act(s,'score',{column,category});
test('exhaustive 7776 ordered dice outcomes against independent oracle',()=>{
 let n=0;for(let a=1;a<=6;a++)for(let b=1;b<=6;b++)for(let c=1;c<=6;c++)for(let d=1;d<=6;d++)for(let e=1;e<=6;e++){
 const dice=[a,b,c,d,e],sorted=[...dice].sort(),unique=[...new Set(sorted)].join(''),groups=[...new Set(sorted)].map(x=>sorted.filter(y=>y===x).length).sort().join(''),total=dice.reduce((x,y)=>x+y);
 const expected=[...Array.from({length:6},(_,i)=>dice.filter(x=>x===i+1).reduce((x,y)=>x+y,0)), /[345]/.test(groups)?total:0,/[45]/.test(groups)?total:0,groups==='23'?25:0,['1234','2345','3456'].some(x=>unique.includes(x))?30:0,['12345','23456'].includes(unique)?40:0,total,groups==='5'?50:0];
 assert.deepEqual(CATEGORIES.map(k=>rawScore(dice,k)),expected);n++;
 }assert.equal(n,7776);
});
test('roll and hold constraints, stale revisions, input immutability',()=>{
 let s=createMatch({variant:'classic',players:2});const initial=JSON.stringify(s);
 assert.throws(()=>score(s,0,'chance'));assert.throws(()=>act(s,'hold',{index:0,held:true}));assert.throws(()=>roll(s,[1,2,3,4]));assert.throws(()=>act(s,'roll',{values:[1,2,3,4,5]},1));assert.equal(JSON.stringify(s),initial);
 s=roll(s,[1,2,3,4,5]);const old=s;s=act(s,'hold',{index:0,held:true});assert.throws(()=>applyAction(s,0,{type:'score',revision:old.revision,column:0,category:'chance'}));
 s=roll(s,[6,6,6,6]);assert.deepEqual(s.dice,[1,6,6,6,6]);s=roll(s,[2,2,2,2]);assert.throws(()=>roll(s,[1,1,1,1]));assert.throws(()=>act(s,'hold',{index:0,held:false}));s=score(s,0,'rollin-stoned');assert.equal(s.cards[0][0].cells[12],0);assert.equal(s.turn,1);assert.equal(s.rolls,0);assert.equal(s.dice,null);
});
test('all held prevents reroll; releasing restores legal roll',()=>{let s=roll(createMatch({variant:'classic',players:1}),[1,2,3,4,5]);for(let i=0;i<5;i++)s=act(s,'hold',{index:i,held:true});assert.throws(()=>roll(s,[]));s=act(s,'hold',{index:4,held:false});s=roll(s,[6]);assert.deepEqual(s.dice,[1,2,3,4,6]);});
test('column isolation, repeat bonus, forced upper and joker lower',()=>{
 let s=createMatch({variant:'double',players:1});const five=()=>{s=roll(s,[6,6,6,6,6]);};
 five();s=score(s,0,'rollin-stoned');assert.equal(s.cards[0][0].repeats,0);
 five();assert.throws(()=>score(s,0,'full-house'));assert.equal(scoringOptions(s,0).find(x=>x.column===1&&x.category==='full-house').score,0);s=score(s,1,'full-house');assert.equal(s.cards[0][1].cells[8],0);assert.equal(s.cards[0][0].repeats,0);five();s=score(s,1,'rollin-stoned');assert.equal(s.cards[0][1].repeats,0);five();s=score(s,0,'sixes');assert.equal(s.cards[0][0].repeats,1);five();s=score(s,0,'full-house');assert.equal(s.cards[0][0].cells[8],25);assert.equal(s.cards[0][0].repeats,2);assert.equal(columnTotal(s.cards[0][0]).repeatBonus,200);
});

test('joker exhausted lower forces zero upper; zero five-kind never earns repeat',()=>{
 let s=createMatch({variant:'classic',players:1});const commit=(d,k)=>{s=score(roll(s,d),0,k);};
 commit([6,6,6,6,6],'rollin-stoned');commit([6,6,6,6,6],'sixes');
 for(const k of CATEGORIES.slice(6,12))commit([6,6,6,6,6],k);
 s=roll(s,[6,6,6,6,6]);assert.ok(scoringOptions(s,0).every(x=>x.score===0&&x.repeatBonus===100));s=score(s,0,'ones');assert.equal(s.cards[0][0].cells[0],0);
 let z=score(roll(createMatch({variant:'classic',players:1}),[1,2,3,4,5]),0,'rollin-stoned');z=roll(z,[2,2,2,2,2]);assert.ok(scoringOptions(z,0).every(x=>x.repeatBonus===0));assert.equal(scoringOptions(z,0).find(x=>x.category==='full-house').score,0);
});
test('upper bonus and weighted entire column',()=>{const cells=[3,6,9,12,15,18,0,0,0,0,0,0,50];assert.deepEqual(columnTotal({cells,repeats:1},3),{upper:63,upperBonus:35,repeatBonus:100,raw:248,weighted:744});cells[0]=2;assert.equal(columnTotal({cells,repeats:0}).upperBonus,0);});
test('randomized complete matches in all variants and player counts, exact replay',()=>{
 let seed=420;const next=n=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed%n;};
 for(const variant of Object.keys(FORMATS))for(let players=1;players<=4;players++)for(let trial=0;trial<4;trial++){
 const cfg={variant,players},journal=[];let s=createMatch(cfg),turns=Array(players).fill(0);
 const run=(type,fields)=>{const action={type,revision:s.revision,...fields},seat=s.turn;journal.push({seat,action});s=applyAction(s,seat,action);};
 while(s.phase==='active'){
 run('roll',{values:Array.from({length:5},()=>next(6)+1)});
 for(let r=0;r<next(3);r++){if(s.rolls===3)break;const index=next(5);if(!s.held[index])run('hold',{index,held:true});const n=s.held.filter(x=>!x).length;if(n)run('roll',{values:Array.from({length:n},()=>next(6)+1)});}
 const options=scoringOptions(s,s.turn),pick=options[next(options.length)];assert.ok(pick);turns[s.turn]++;run('score',{column:pick.column,category:pick.category});
 }
 assert.deepEqual(turns,Array(players).fill(13*FORMATS[variant]));assert.deepEqual(replay(cfg,journal),s);assert.deepEqual(s.outcome.standings,standings(s));assert.ok(s.cards.flat().every(c=>c.cells.every(v=>v!==null)));assert.throws(()=>act(s,'roll',{values:[1,2,3,4,5]}));
 }
});
test('tied participants share first rank',()=>{let s=createMatch({variant:'classic',players:2});for(const k of CATEGORIES)for(let i=0;i<2;i++)s=score(roll(s,[1,2,3,4,5]),0,k);assert.deepEqual(s.outcome.winners,[0,1]);assert.deepEqual(s.outcome.standings.map(x=>x.rank),[1,1]);});
test('unbiased local entropy rejection and bad inputs',()=>{let calls=0;const crypto={getRandomValues(a){calls++;a.fill(255);if(calls===2)a.set([0,1,2,3,5]);}};assert.deepEqual(secureDice(5,crypto),[1,2,3,4,6]);assert.equal(calls,2);assert.throws(()=>createMatch({variant:'__proto__',players:1}));assert.throws(()=>createMatch({variant:'classic',players:0}));assert.throws(()=>rawScore([1,2,3,4,7],'chance'));assert.throws(()=>replay({variant:'classic',players:1},[{seat:0,action:{type:'roll',revision:2,values:[1,2,3,4,5]}}]));});

test('repeat bonus unlocks only after all variant cells are filled',()=>{for(const [variant,n] of Object.entries(FORMATS)){let s=createMatch({variant,players:1});for(let col=0;col<n;col++){s=roll(s,[6,6,6,6,6]);assert.ok(scoringOptions(s,0).every(o=>o.repeatBonus===0));s=score(s,col,'rollin-stoned');}s=roll(s,[6,6,6,6,6]);assert.ok(scoringOptions(s,0).every(o=>o.repeatBonus===100));s=score(s,0,'sixes');assert.equal(s.cards[0][0].repeats,1);}});
