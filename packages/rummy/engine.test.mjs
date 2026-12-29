import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import * as E from './engine.mjs';
const fixtureURL=new URL('../../docs/games/classics/rummy/v1/fixtures.json',import.meta.url);
const {cases}=JSON.parse(readFileSync(fixtureURL,'utf8'));
const stable=x=>JSON.stringify(x===null||typeof x!=='object'?x:Array.isArray(x)?x.map(v=>JSON.parse(stable(v))):Object.fromEntries(Object.keys(x).sort().map(k=>[k,JSON.parse(stable(x[k]))])));
const digest=x=>createHash('sha256').update(stable(x)).digest('hex');
const reverse=a=>[...a].reverse();
const N=id=>({id,as:null}),J=(id,as)=>({id,as});
function outcome(fn){try{return fn()}catch(e){return e.message}}
const fixtureOps={
 deal:i=>E.deal(i.variant,i.players,i.dealer,i.deck),meld:i=>E.validMeld(i.variant,i.kind,i.cards),layoff:i=>E.validLayoff(i.variant,i.kind,i.existing,i.result),
 score:i=>E.score(i.hands,i.eligible,i.reason,i.winner),match:i=>E.matchResult(i.config,i.hand,i.scores),
 draw:i=>outcome(()=>E.drawCards(i.stock,i.discard,i.recycles,i.source,()=>i.permutation)),
 discard:i=>outcome(()=>E.discardCard(i.hand,i.drawnDiscard,i.cardId)),rotate:i=>E.rotate(i.dealer,i.players),expiry:i=>E.expiry(i.now,i.deadline,i.grace),
 guard:i=>E.guard(i),projection:i=>E.projectSubset(i,i.viewer),block:i=>E.blocked(i.turnsCompleted,i.stockCount,i.discardCount,i.recycles),rummy:i=>E.goingRummy(i.playedBeforeAtTurnStart,i.empty)
};
test('81 frozen contract vectors execute actual JavaScript rules functions',()=>{assert.equal(cases.length,81);for(const f of cases)assert.deepEqual(fixtureOps[f.op](f.input),f.expected,f.id)});
test('secure production shuffle and host start replay',()=>{for(const variant of ['classic','joker'])for(let i=0;i<16;i++){const deck=E.deckFor(variant),shuffled=E.secureShuffle(deck);assert(E.permutation(deck,shuffled));assert.notEqual(shuffled,deck)}const a=new E.Authority(settings('secure','classic',2));const first=a.start('secure-start');assert.deepEqual(a.start('secure-start'),first);assert(E.assertConservation(a.privateState()));assert.deepEqual(E.replay(E.transcript(a.privateState())).privateState(),a.privateState())});
function settings(id,variant,n,mode='local',limit=1){return {matchId:id,variant,mode,playerCount:n,config:{kind:'hands',limit},avatars:Array.from({length:n},(_,i)=>'avatar-0'+(i+1))}}
function arrange(variant,hands,discard,stockFirst=[]){const deck=E.deckFor(variant),used=new Set([...hands.flat(),discard,...stockFirst]);assert.equal(used.size,hands.flat().length+1+stockFirst.length);assert([...used].every(x=>deck.includes(x)));const out=[];for(let i=0;i<hands[0].length;i++)for(const h of hands)out.push(h[i]);return [...out,discard,...stockFirst,...deck.filter(x=>!used.has(x))]}
function random(seed){let x=seed>>>0;return n=>{x=(Math.imul(x,1664525)+1013904223)>>>0;return x%n}}
function shuffled(deck,r){const a=[...deck];for(let i=a.length-1;i>0;i--){const j=r(i+1);[a[i],a[j]]=[a[j],a[i]]}return a}
const traces=[];
function scenario(x){const a=new E.Authority(x,{testShuffle:reverse}),steps=[];let count=0,now=0;
 function step(actor,type,payload={},opts={}){const before=a.privateState(),envelope=opts.envelope??{version:E.VERSION,matchId:x.matchId,commandId:'cmd-'+(++count),expectedRevision:opts.rev??before.revision,type,payload};now=opts.now??now+1;let receipt=null,error=null;try{receipt=a.apply(actor,envelope,now)}catch(e){error=e.message}const after=a.privateState();assert(E.assertConservation(after));if(opts.error!==undefined)assert.equal(error,opts.error,x.matchId+' '+type);else assert.equal(error,null,x.matchId+' '+type);
 if(error&&after.revision===before.revision)assert.deepEqual(after,before,'rejected command mutated state');if(!error&&receipt.revision===before.revision+1)assert.equal(after.revision,before.revision+1);
 const pub=a.publicState(),seats=Array.from({length:x.playerCount},(_,i)=>a.seatState(i));for(const p of [pub,...seats])for(const key of ['stock','hands','discard','commandLedger','disconnectedUntil','playedBefore','rummyEligibleThisTurn'])assert(!Object.hasOwn(p,key),'concealed property '+key);for(let i=0;i<seats.length;i++){assert.deepEqual(seats[i].hand,after.hands[i]);if(i!==after.turn)assert.deepEqual(seats[i].legalActions,[])}if(after.status==='active'||after.status==='abandoned')assert.equal(pub.revealedHands,null);
 steps.push({actor,envelope,nowMs:now,error,receipt,digest:digest({state:after,public:pub,seats})});return {envelope,receipt,error}}
 function start(deck,dealer=x.playerCount-1){return step(null,'START',{deck,dealer})}
 function finish(){const state=a.privateState();assert.deepEqual(E.replay(E.transcript(state)).privateState(),state,'private transcript replay');traces.push({settings:x,steps,finalDigest:digest(state),finalStatus:state.status,scores:state.scores,recycles:state.recycles,handNumber:state.handNumber});return state}
 return {a,step,start,finish}}
test('deterministic full-state traces: rummy, wild cards, multi-card layoff, denial, replay and timers',()=>{
 let q=scenario(settings('going-rummy','classic',2,'local',3));let h0=['clubs-a','clubs-2','clubs-3','diamonds-4','hearts-4','spades-4','hearts-7','hearts-8','hearts-9','hearts-10'];let h1=['diamonds-a','diamonds-2','diamonds-3','diamonds-5','diamonds-6','diamonds-7','diamonds-8','diamonds-9','diamonds-10','diamonds-j'];let d=arrange('classic',[h0,h1],'spades-a',['spades-k']);q.start(d);q.step(1,'DRAW_STOCK',{}, {error:'NOT_YOUR_TURN'});q.step(0,'MELD',{kind:'run',cards:h0.slice(0,3).map(N)},{error:'WRONG_PHASE'});let draw=q.step(0,'DRAW_STOCK');q.step(0,'DRAW_STOCK',{}, {envelope:draw.envelope});q.step(0,'DRAW_DISCARD',{}, {error:'WRONG_PHASE'});q.step(0,'DISCARD',{cardId:'diamonds-a'},{error:'ILLEGAL_ACTION'});q.step(0,'MELD',{kind:'run',cards:h0.slice(0,3).map(N)});q.step(0,'MELD',{kind:'set',cards:h0.slice(3,6).map(N)});q.step(0,'MELD',{kind:'run',cards:h0.slice(6).map(N)});q.step(0,'DISCARD',{cardId:'spades-k'});assert.equal(q.a.privateState().settlement.rummy,true);assert.equal(q.a.privateState().status,'hand_complete');q.step(null,'NEXT_HAND',{deck:d});assert.equal(q.a.privateState().dealer,0);q.step(0,'LEAVE');q.finish();
 q=scenario(settings('joker-layoff','joker',2));h0=['hearts-3','hearts-5','joker-red','clubs-a','clubs-2','clubs-3','diamonds-7','diamonds-8','diamonds-9','spades-k'];h1=['hearts-2','hearts-4','hearts-6','hearts-7','hearts-8','clubs-4','clubs-5','diamonds-a','diamonds-2','spades-2'];q.start(arrange('joker',[h0,h1],'spades-a',['spades-q','spades-j']));q.step(0,'DRAW_DISCARD');q.step(0,'DISCARD',{cardId:'spades-a'},{error:'ILLEGAL_ACTION'});q.step(0,'MELD',{kind:'run',cards:[N('hearts-3'),J('joker-red','hearts-4'),N('hearts-5')]});q.step(0,'DISCARD',{cardId:'spades-k'});q.step(1,'DRAW_STOCK');q.step(1,'LAY_OFF',{meldId:'m1',cards:[N('hearts-4')]},{error:'ILLEGAL_ACTION'});assert(q.a.seatState(1).legalActions.some(x=>x.type==='LAY_OFF'&&x.cards.length===4));q.step(1,'LAY_OFF',{meldId:'m1',cards:[N('hearts-2'),N('hearts-6'),N('hearts-7'),N('hearts-8')]});assert.equal(q.a.privateState().melds[0].owner,0);q.step(1,'LEAVE');q.finish();
 q=scenario(settings('online-deadline','classic',2,'online'));q.start(E.deckFor('classic'));q.step(null,'DISCONNECT',{seat:1,nowMs:100},{now:100});q.step(1,'DRAW_STOCK',{}, {now:101,error:'UNAUTHORIZED'});q.step(null,'RECONNECT',{seat:1,nowMs:200},{now:200});assert.equal(q.a.privateState().deadlineMs,90001);q.step(0,'DRAW_STOCK',{}, {now:90001,error:'MATCH_NOT_ACTIVE'});assert.equal(q.a.privateState().abandonment.reason,'turn_timeout');q.finish();
 q=scenario(settings('online-explicit-expiry','joker',3,'online'));q.start(E.deckFor('joker'));q.step(null,'EXPIRE',{nowMs:90001},{now:90001});q.finish();
 q=scenario(settings('revision-errors','classic',2));q.start(E.deckFor('classic'));q.step(0,'DRAW_STOCK',{}, {rev:0,error:'STALE_REVISION'});draw=q.step(0,'DRAW_STOCK');q.step(0,'DRAW_DISCARD',{}, {envelope:{...draw.envelope,type:'DRAW_DISCARD'},error:'COMMAND_ID_REUSED'});q.step(0,'LEAVE');q.finish();
});
test('randomized property matches, all configurations, exact legal actions and conservation',()=>{
 for(const variant of ['classic','joker'])for(const n of [2,3,4])for(let seed=1;seed<=4;seed++){
 const r=random(seed*100+n+(variant==='joker'?1000:0)),q=scenario(settings('random-'+variant+'-'+n+'-'+seed,variant,n));q.start(shuffled(E.deckFor(variant),r),r(n));let steps=0;
 while(q.a.privateState().status==='active'){assert(++steps<650,'finite match');const s=q.a.privateState(),actions=q.a.seatState(s.turn).legalActions;assert(actions.length,'no legal actions');let candidates=actions;if(s.phase==='play'){const melds=actions.filter(a=>a.type==='MELD'||a.type==='LAY_OFF');const discards=actions.filter(a=>a.type==='DISCARD');if(melds.length&&r(4)!==0)candidates=melds;else if(discards.length)candidates=discards}const {type,...payload}=candidates[r(candidates.length)];q.step(s.turn,type,payload)}
 const final=q.finish();assert.equal(final.status,'complete');assert.equal(final.settlementHistory.length,1);
 }
 // Exhaust stock, exercise one recycle, then block without using melds.
 const q=scenario(settings('forced-recycle','classic',2));q.start(E.deckFor('classic'));let steps=0;while(q.a.privateState().status==='active'){assert(++steps<500);const s=q.a.privateState();if(s.phase==='draw')q.step(s.turn,'DRAW_STOCK');else q.step(s.turn,'DISCARD',{cardId:s.hands[s.turn][0]})}const s=q.finish();assert.equal(s.recycles,1);assert.equal(s.settlement.reason,'blocked');assert.deepEqual(s.scores,[0,0]);
});

test('protected-discard continuation is rejected atomically by both engines',()=>{
 const q=scenario(settings('protected-discard-authority','classic',2));
 const h0=['clubs-a','clubs-2','clubs-3','clubs-4','clubs-5','clubs-6','clubs-7','hearts-9','diamonds-9','spades-9'],h1=['spades-k','hearts-a','hearts-2','hearts-3','hearts-4','hearts-5','hearts-6','hearts-7','hearts-8','hearts-10'];
 q.start(arrange('classic',[h0,h1],'clubs-k',['spades-q','spades-j']));
 q.step(0,'DRAW_STOCK');q.step(0,'MELD',{kind:'run',cards:h0.slice(0,7).map(N)});q.step(0,'DISCARD',{cardId:'spades-q'});q.step(1,'DRAW_STOCK');q.step(1,'DISCARD',{cardId:'spades-k'});q.step(0,'DRAW_DISCARD');
 assert(!q.a.seatState(0).legalActions.some(x=>x.type==='MELD'&&x.cards.length===3));
 q.step(0,'MELD',{kind:'set',cards:h0.slice(7).map(N)},{error:'ILLEGAL_ACTION'});q.step(0,'DISCARD',{cardId:'spades-9'});q.step(1,'LEAVE');q.finish();
});


test('protected-discard multi-card layoff is rejected by direct authority',()=>{
 const q=scenario(settings('protected-discard-layoff','classic',2));
 const h0=['clubs-a','clubs-2','clubs-3','clubs-4','clubs-5','clubs-6','clubs-7','hearts-9','diamonds-9','spades-9'],h1=['spades-k','hearts-a','hearts-2','hearts-3','hearts-4','hearts-5','hearts-6','hearts-7','hearts-8','hearts-10'];
 q.start(arrange('classic',[h0,h1],'clubs-k',['spades-q','spades-j']));
 q.step(0,'DRAW_STOCK');q.step(0,'MELD',{kind:'run',cards:h0.slice(0,4).map(N)});q.step(0,'MELD',{kind:'set',cards:h0.slice(7).map(N)});q.step(0,'DISCARD',{cardId:'spades-q'});q.step(1,'DRAW_STOCK');q.step(1,'DISCARD',{cardId:'spades-k'});q.step(0,'DRAW_DISCARD');
 assert(!q.a.seatState(0).legalActions.some(x=>x.type==='LAY_OFF'&&x.cards.length===3));q.step(0,'LAY_OFF',{meldId:'m1',cards:h0.slice(4,7).map(N)},{error:'ILLEGAL_ACTION'});q.step(0,'DISCARD',{cardId:'clubs-7'});q.step(1,'LEAVE');q.finish();
});


test('consumed protected discard does not prohibit an ordinary final discard',()=>{
 const q=scenario(settings('protected-discard-consumed','classic',2));
 const h0=['clubs-a','clubs-2','clubs-3','diamonds-4','hearts-4','spades-4','hearts-7','hearts-8','hearts-9','spades-k'],h1=['diamonds-a','diamonds-2','diamonds-3','diamonds-5','diamonds-6','diamonds-7','diamonds-8','diamonds-9','diamonds-10','diamonds-j'];
 q.start(arrange('classic',[h0,h1],'clubs-4'));
 q.step(0,'DRAW_DISCARD');q.step(0,'MELD',{kind:'run',cards:[...h0.slice(0,3),'clubs-4'].map(N)});q.step(0,'MELD',{kind:'run',cards:h0.slice(6,9).map(N)});q.step(0,'MELD',{kind:'set',cards:h0.slice(3,6).map(N)});q.step(0,'DISCARD',{cardId:'spades-k'});assert.equal(q.finish().status,'complete');
});

test('emit exact shared command traces for independent Go authority',()=>{assert.equal(traces.length,33);const output=process.env.RUMMY_PARITY_OUTPUT;if(output)writeFileSync(output,JSON.stringify({version:E.VERSION,traces})+'\n');console.log(JSON.stringify({scenarios:traces.length,commands:traces.reduce((a,t)=>a+t.steps.length,0),recycled:traces.filter(x=>x.recycles>0).length,finished:traces.filter(x=>x.finalStatus==='complete').length}))});
