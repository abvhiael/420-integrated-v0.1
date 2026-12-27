import test from 'node:test';
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {writeFileSync} from 'node:fs';
import {actingSeat,publicBotView,createPotopolyPolicy} from '../core/potopoly-bot.js';
import {RULES,BOARD,CARDS,newGame,applyCommand,rentDue,shuffleDecks,restoreGame,validateCardState,validateLedger,denominations,DENOMINATIONS} from '../core/potopoly-engine.js';

const trace=[],counts={accepted:0,rejected:0,scenarios:0,completedMatches:0,cards:0,ledgerEntries:0,contributions:0,collections:0,writeOffs:0};
const canonical=x=>Array.isArray(x)?'['+x.map(canonical).join(',')+']':x!==null&&typeof x==='object'?'{'+Object.keys(x).sort().map(k=>JSON.stringify(k)+':'+canonical(x[k])).join(',')+'}':JSON.stringify(x);
const digest=s=>createHash('sha256').update(canonical(s)).digest('hex');
const idx=id=>BOARD.find(b=>b.id===id).index;
const own=(s,i,...ids)=>{for(const id of ids)s.assets[idx(id)].owner=i;};
const stateCheck=s=>{
 assert.equal(validateCardState(s),true);assert.equal(validateLedger(s),true);
 assert.ok(s.players.every(p=>Number.isSafeInteger(p.cash)&&p.cash>=0&&p.position>=0&&p.position<40&&(!p.locked||p.position===RULES.lockup)));
 assert.ok(s.pot>=0&&Number.isSafeInteger(s.pot));assert.ok(s.players[s.turn]&&!s.players[s.turn].bankrupt);
 for(const b of BOARD){const a=s.assets[b.index];assert.ok(a.owner>=-1&&a.owner<s.players.length);if(a.owner===-1)assert.ok(!a.mortgaged&&a.level===0);else{assert.ok(b.id>0&&!s.players[a.owner].bankrupt);if(a.level){assert.ok(!a.mortgaged&&b.kind==='property');const group=BOARD.filter(x=>x.group===b.group);assert.ok(group.every(x=>s.assets[x.index].owner===a.owner&&!s.assets[x.index].mortgaged));assert.ok(Math.max(...group.map(x=>s.assets[x.index].level))-Math.min(...group.map(x=>s.assets[x.index].level))<=1);}}}
 if(s.phase==='complete'){assert.equal(s.players.filter(p=>!p.bankrupt).length,1);assert.equal(s.winner,s.turn);}else assert.equal(s.winner,-1);
};
function scenario(name,count=2,fixture=null,seed=0x4202026){
 let s=newGame(count,seed,name);const legacyFixture=!name.startsWith('initial-')&&!name.startsWith('match-');if(legacyFixture)for(const p of s.players)p.position=RULES.chill;if(fixture)fixture(s);stateCheck(s);
 trace.push({scenario:name,count,seed,matchId:s.matchId,initial:fixture||legacyFixture?s:null,digest:digest(s)});counts.scenarios++;
 return {get s(){return s},do(kind,args={},expected=null){const c={matchId:s.matchId,seq:s.seq,actor:s.phase==='auction'?s.auction.actor:s.phase==='debt'?s.debt.from:s.turn,kind,...args};const before=digest(s);
  if(expected){assert.throws(()=>applyCommand(s,c),e=>e.message===expected,name+' '+kind);assert.equal(digest(s),before);counts.rejected++;trace.push({command:c,error:expected,digest:before});return s;}
  const n=applyCommand(s,c);assert.equal(digest(s),before,name+' mutated input');assert.equal(n.seq,s.seq+1);stateCheck(n);assert.deepEqual(n.ledger.slice(0,s.ledger.length),s.ledger);for(const e of n.ledger.slice(s.ledger.length)){counts.ledgerEntries++;if(e.reason==='chill')counts.collections++;else counts.contributions++;if(e.writeOff>0)counts.writeOffs++;}s=n;counts.accepted++;trace.push({command:c,error:'',digest:digest(s)});return s;
 }};
}
test('PT-03.1–.3 canonical board, player state, dice and sequencing',()=>{
 assert.equal(BOARD.length,40);assert.equal(new Set(BOARD.filter(b=>b.id).map(b=>b.id)).size,29);assert.equal(BOARD.filter(b=>b.kind==='property').length,23);assert.equal(BOARD.filter(b=>b.kind==='network').length,4);assert.equal(BOARD.filter(b=>b.kind==='utility').length,2);
 assert.equal(BOARD.filter(b=>b.kind==='tax').length,3);assert.equal(BOARD.filter(b=>b.kind==='good-karma').length,2);assert.equal(BOARD.filter(b=>b.kind==='high-risk').length,2);
 assert.deepEqual([0,10,20,30].map(i=>BOARD[i].kind),['chill','busted','harvest','lockup']);assert.ok(BOARD.every((b,i)=>b.index===i&&b.x>0&&b.y>0&&b.x<1254&&b.y<1254));assert.equal(new Set(BOARD.map(b=>b.x+','+b.y)).size,40);
 for(const n of [1,9,2.5,0])assert.throws(()=>newGame(n),/PLAYER_COUNT/);
 assert.equal(RULES.start,RULES.harvest);assert.equal(RULES.chill,0);
 for(let n=2;n<=6;n++){let t=scenario('initial-'+n,n);assert.equal(t.s.players.length,n);assert.ok(t.s.players.every(p=>p.cash===1500&&p.position===RULES.harvest));}
 const t=scenario('turn-and-dice',3);
 t.do('roll',{actor:1,d1:1,d2:2},'ACTOR');t.do('roll',{seq:1,d1:1,d2:2},'STALE');t.do('roll',{d1:0,d2:7},'DICE');t.do('end',{},'PHASE');
 t.do('roll',{d1:1,d2:1});assert.equal(t.s.players[0].position,2);assert.equal(t.s.pot,150);assert.equal(t.s.players[0].cash,1350);t.do('end');assert.equal(t.s.turn,0);t.do('roll',{d1:1,d2:2});assert.equal(t.s.players[0].position,5);t.do('buy');assert.equal(t.s.assets[5].owner,0);t.do('end');assert.equal(t.s.turn,1);
});
test('PT-03.4 corners, pot, crossing Harvest Day and card landing',()=>{
 const t=scenario('harvest-cross',2,s=>s.players[0].position=18);t.do('roll',{d1:1,d2:2});assert.equal(t.s.players[0].cash,1700);assert.equal(t.s.players[0].position,21);t.do('buy');assert.equal(t.s.players[0].cash,1640);
 const h=scenario('harvest-land',2,s=>s.players[0].position=17);h.do('roll',{d1:1,d2:2});assert.equal(h.s.players[0].position,20);assert.equal(h.s.players[0].cash,1700);
 const p=scenario('pot-payout',2,s=>{s.players[0].position=37;seedPot(s,[150,200,200]);});p.do('roll',{d1:1,d2:2});assert.equal(p.s.players[0].position,0);assert.equal(p.s.players[0].cash,2050);assert.equal(p.s.pot,0);
 const w=scenario('wrap-no-harvest',2,s=>s.players[0].position=39);w.do('roll',{d1:1,d2:2});assert.equal(w.s.players[0].cash,1350);assert.equal(w.s.pot,150);
 const b=scenario('busted',2,s=>s.players[0].position=7);b.do('roll',{d1:1,d2:2});assert.equal(b.s.players[0].position,30);assert.equal(b.s.players[0].locked,true);assert.equal(b.s.extra,false);
 const v=scenario('visit-lockup',2,s=>s.players[0].position=27);v.do('roll',{d1:1,d2:2});assert.equal(v.s.players[0].position,30);assert.equal(v.s.players[0].locked,false);
 const c=scenario('card-boundary',2,s=>{s.players[0].position=21;top(s,33);});c.do('roll',{d1:1,d2:2});assert.equal(c.s.deck,'high-risk');c.do('end',{},'PHASE');c.do('draw-card');assert.deepEqual(c.s.draws,[0,1]);assert.equal(c.s.phase,'end');assert.equal(c.s.pot,50);
});
test('PT-03.5–.6 purchase, property rents, utility and network boundaries',()=>{
 const p=scenario('buy-deed',2,s=>s.players[0].position=18);p.do('roll',{d1:1,d2:2});p.do('buy');assert.equal(p.s.assets[idx(1)].owner,0);p.do('buy',{},'PHASE');
 const t=scenario('complete-group-rent',2,s=>{s.players[0].position=19;own(s,1,1,2,3);});t.do('roll',{d1:1,d2:2});assert.equal(t.s.players[0].cash,1692);assert.equal(t.s.players[1].cash,1508);
 const m=scenario('mortgaged-no-rent',2,s=>{s.players[0].position=19;own(s,1,2);s.assets[idx(2)].mortgaged=true;});m.do('roll',{d1:1,d2:2});assert.equal(m.s.players[0].cash,1700);assert.equal(m.s.players[1].cash,1500);
 for(let n=1;n<=4;n++){const a=scenario('network-'+n,2,s=>{s.players[0].position=25;own(s,1,...[7,15,23,27].slice(0,n));});a.do('roll',{d1:1,d2:2});assert.equal(a.s.players[0].cash,1500-[25,50,100,200][n-1]);}
 for(let n=1;n<=2;n++){const a=scenario('utility-'+n,2,s=>{s.players[0].position=32;own(s,1,...[11,19].slice(0,n));});a.do('roll',{d1:1,d2:2});assert.equal(a.s.players[0].cash,1500-3*[4,10][n-1]);}
 const a=scenario('complex-rent',2,s=>{s.players[0].position=18;own(s,1,1,2,3);for(const id of [1,2,3])s.assets[idx(id)].level=4;});a.do('roll',{d1:1,d2:2});assert.equal(a.s.players[1].cash,1820);
});
test('PT-03.7 auctions with cash-backed bids, irrevocable passes and no bidders',()=>{
 const a=scenario('auction-win',3);a.do('roll',{d1:1,d2:2});a.do('auction');assert.equal(a.s.auction.space,3);a.do('bid',{amount:0},'BID');a.do('bid',{amount:20});a.do('bid',{amount:1501},'BID');a.do('bid',{amount:21});a.do('pass');a.do('pass');assert.equal(a.s.assets[3].owner,1);assert.equal(a.s.players[1].cash,1479);assert.equal(a.s.phase,'end');
 const b=scenario('auction-no-bids',2);b.do('roll',{d1:1,d2:2});b.do('auction');b.do('pass');b.do('pass');assert.equal(b.s.assets[3].owner,-1);assert.equal(b.s.phase,'end');
 const c=scenario('cannot-buy',2,s=>s.players[0].cash=20);c.do('roll',{d1:1,d2:2});c.do('buy',{},'FUNDS');c.do('auction');c.do('pass');c.do('bid',{amount:5});assert.equal(c.s.assets[3].owner,1);
});
test('PT-03.8–.10 even development, mortgage and atomic trades',()=>{
 const t=scenario('develop-liquidate',2,s=>own(s,0,1,2,3));assert.equal(rentDue(t.s,idx(1),7),8);
 t.do('develop',{space:idx(1)});t.do('develop',{space:idx(1)},'EVEN_BUILD');t.do('mortgage',{space:idx(2)},'MORTGAGE');
 for(const id of [2,3,1,2,3,1,2,3,1,2,3])t.do('develop',{space:idx(id)});
 assert.equal(t.s.assets[idx(1)].level,4);assert.equal(t.s.players[0].cash,900);assert.equal(rentDue(t.s,idx(1),7),320);
 t.do('develop',{space:idx(1)},'EVEN_BUILD');for(const id of [1,2,3,1,2,3,1,2,3,1,2,3])t.do('sell-development',{space:idx(id)});assert.equal(t.s.players[0].cash,1200);
 t.do('mortgage',{space:idx(1)});assert.equal(t.s.players[0].cash,1230);assert.equal(rentDue(t.s,idx(1),7),0);t.do('mortgage',{space:idx(1)},'MORTGAGE');t.do('develop',{space:idx(2)},'GROUP');t.do('unmortgage',{space:idx(1)});assert.equal(t.s.players[0].cash,1197);
 const x=scenario('trade-atomic',3,s=>{own(s,0,1);own(s,1,7);s.assets[idx(1)].mortgaged=true;});
 x.do('offer-trade',{other:1,give:[idx(1),idx(1)]},'TRADE');x.do('offer-trade',{other:1,give:[idx(7)]},'TRADE_ASSET');
 x.do('offer-trade',{other:1,giveCash:20,takeCash:10,give:[idx(1)],take:[idx(7)]});
 x.do('roll',{d1:1,d2:2},'TRADE_PENDING');x.do('accept-trade',{actor:2},'ACTOR');x.do('accept-trade',{actor:1});
 assert.equal(x.s.players[0].cash,1490);assert.equal(x.s.players[1].cash,1510);assert.equal(x.s.assets[idx(1)].owner,1);assert.ok(x.s.assets[idx(1)].mortgaged);assert.equal(x.s.assets[idx(7)].owner,0);
 x.do('offer-trade',{other:1,giveCash:5});x.do('cancel-trade',{actor:1});assert.equal(x.s.players[0].cash,1490);
});
test('PT-03.11 doubles, Lockup release, mandatory bail',()=>{
 const d=scenario('third-double',2);d.do('roll',{d1:1,d2:1});d.do('end');d.do('roll',{d1:1,d2:1});d.do('buy');d.do('end');d.do('roll',{d1:1,d2:1});assert.equal(d.s.players[0].locked,true);assert.equal(d.s.players[0].position,30);d.do('end');assert.equal(d.s.turn,1);
 const b=scenario('voluntary-bail',2,s=>{s.players[0].position=30;s.players[0].locked=true;});b.do('bail');assert.equal(b.s.players[0].cash,1450);assert.equal(b.s.pot,50);assert.equal(b.s.players[0].locked,false);
 const e=scenario('doubles-release',2,s=>{s.players[0].position=30;s.players[0].locked=true;s.players[0].attempts=1;});e.do('roll',{d1:1,d2:1});assert.equal(e.s.players[0].position,32);assert.equal(e.s.extra,false);e.do('buy');e.do('end');assert.equal(e.s.turn,1);
 const f=scenario('third-lockup-fail',2,s=>{s.players[0].position=30;s.players[0].locked=true;s.players[0].attempts=2;});f.do('roll',{d1:1,d2:2});assert.equal(f.s.players[0].position,33);assert.equal(f.s.pot,50);assert.equal(f.s.players[0].cash,1450);
 const q=scenario('locked-failed-roll',2,s=>{s.players[0].position=30;s.players[0].locked=true;});q.do('roll',{d1:1,d2:2});assert.equal(q.s.players[0].position,30);assert.equal(q.s.players[0].attempts,1);q.do('end');assert.equal(q.s.turn,1);
});
test('PT-03.12–.13 debt, liquidation, creditor and bank bankruptcy, winner',()=>{
 const t=scenario('tax-debt-liquidation',2,s=>{s.players[0].cash=20;own(s,0,29);});t.do('roll',{d1:1,d2:1});assert.equal(t.s.phase,'debt');assert.equal(t.s.debt.amount,150);t.do('end',{},'PHASE');t.do('settle',{},'FUNDS');t.do('bankrupt',{},'LIQUIDATE_FIRST');t.do('mortgage',{space:idx(29)});t.do('settle');assert.equal(t.s.pot,150);assert.equal(t.s.players[0].cash,70);
 const j=scenario('bail-debt-resume',2,s=>{s.players[0].cash=10;s.players[0].position=30;s.players[0].locked=true;s.players[0].attempts=2;own(s,0,7);});j.do('roll',{d1:1,d2:2});assert.equal(j.s.phase,'debt');assert.equal(j.s.debt.move,3);j.do('mortgage',{space:idx(7)});j.do('settle');assert.equal(j.s.players[0].position,33);assert.equal(j.s.players[0].locked,false);assert.equal(j.s.pot,50);assert.equal(j.s.phase,'buy');
 const c=scenario('creditor-bankruptcy',3,s=>{s.players[0].cash=5;s.players[0].position=19;own(s,1,2);s.assets[idx(2)].owner=1;own(s,0,7);s.assets[idx(7)].mortgaged=true;s.players[0].cash=1;});c.do('roll',{d1:1,d2:2}); // harvest bonus prevents insolvency; dedicated fixture below tests actual rent debt
 const a=scenario('rent-bankruptcy',3,s=>{s.players[0].cash=5;s.players[0].position=35;own(s,1,14);own(s,0,7);s.assets[idx(7)].mortgaged=true;});a.do('roll',{d1:1,d2:2});assert.equal(a.s.debt.to,1);a.do('bankrupt');assert.equal(a.s.players[1].cash,1505);assert.equal(a.s.assets[idx(7)].owner,1);assert.equal(a.s.players[0].bankrupt,true);assert.equal(a.s.turn,1);
 const b=scenario('bankruptcy-winner',2,s=>{s.players[0].cash=10;own(s,0,7);s.assets[idx(7)].mortgaged=true;});b.do('roll',{d1:1,d2:1});b.do('bankrupt');assert.equal(b.s.pot,10);assert.equal(b.s.assets[idx(7)].owner,-1);assert.equal(b.s.assets[idx(7)].mortgaged,false);assert.equal(b.s.winner,1);assert.equal(b.s.phase,'complete');b.do('roll',{actor:1,d1:1,d2:2},'COMPLETE');
});

function top(s,id){const d=id<=32?0:1;s.decks[d]=[id,...s.decks[d].filter(x=>x!==id)];}
function hold(s,id,seat){const slot=id===5?0:1;s.decks[0]=s.decks[0].filter(x=>x!==id);s.releaseOwners[slot]=seat;}
function cardFixture(s,id,pos){const d=id<=32?'good-karma':'high-risk';s.players[0].position=pos??(d==='good-karma'?16:24);s.phase='card';s.deck=d;s.dice=[1,2];top(s,id);}
const expectedCards=[
 ['collect',42],['collect',200],['collect',150],['collect-each',10],['release'],['collect',75],['collect',150],['collect',50],['collect',100],['move',0],['collect-each',25],['collect',50],['move',28],['collect',75],['extra'],['collect',200],['collect',100],['collect',50],['collect',100],['collect',120],['collect',50],['release'],['collect',75],['harvest'],['collect',100],['move',21],['collect-each',15],['collect',175],['collect',100],['collect',45],['move',19],['collect',420],
 ['pay',50],['pay',100],['move',21],['pay',40],['lock'],['pay',250],['skip'],['pay',150],['pay',75],['pay',100],['pay',50],['move',6],['pay',125],['pay-each',10],['pay',200],['move',19],['skip'],['pay',75],['pay',50],['pay',60],['pay',100],['move',20],['lock'],['pay',50],['move',28],['pay',40],['pay',200],['pay',45],['pay',100],['tax',200],['pay',80],['move',27]
];
test('PT-04 every individual card matches the original 64 effect specifications',()=>{
 assert.equal(CARDS.length,64);assert.equal(new Set(CARDS.map(c=>c.asset)).size,64);
 for(let id=1;id<=64;id++){
  const [effect,value]=expectedCards[id-1];
  const t=scenario('card-'+id,3,s=>{cardFixture(s,id);seedPot(s,[75]);own(s,0,1,2,3);
   s.assets[idx(1)].level=3;s.assets[idx(2)].level=3;s.assets[idx(3)].level=4;
  });
  const d=id<=32?0:1;const before=t.s.players.map(p=>p.cash);const oldPos=t.s.players[0].position;
  t.do('draw-card',{card:id},'CARD_SELECTION');t.do('draw-card',{actor:1},'ACTOR');t.do('draw-card');
  const s=t.s,p=s.players[0];assert.equal(s.lastCard,id);assert.equal(s.draws[d],1);
  if(effect==='release'){assert.equal(s.releaseOwners[id===5?0:1],0);assert.equal(s.decks[d].includes(id),false);assert.equal(s.decks[d].length,31);}else{assert.equal(s.decks[d].at(-1),id);assert.equal(s.decks[d].length,32);}
  if(effect==='collect'){assert.equal(p.cash,before[0]+value);assert.equal(s.pot,75);}
  if(effect==='pay'){assert.equal(p.cash,before[0]-value);assert.equal(s.pot,75+value);}
  if(effect==='collect-each'){assert.equal(p.cash,before[0]+value*2);assert.equal(s.players[1].cash,before[1]-value);assert.equal(s.players[2].cash,before[2]-value);assert.equal(s.pot,75);}
  if(effect==='pay-each'){assert.equal(p.cash,before[0]-value*2);assert.equal(s.players[1].cash,before[1]+value);assert.equal(s.players[2].cash,before[2]+value);assert.equal(s.pot,75);}
  if(effect==='move'||effect==='tax'){
   assert.equal(p.position,effect==='tax'?29:value,'destination '+id);
   const forward=[10,13,26,31,44,57,62,64].includes(id);const steps=forward?(p.position-oldPos+40)%40:0;
   const harvest=forward&&Array.from({length:steps},(_,i)=>(oldPos+i+1)%40).includes(20)?200:0;
   const expectedCash=before[0]+harvest+(p.position===0?75:0)-(effect==='tax'?200:0);
   assert.equal(p.cash,expectedCash,'movement cash card '+id);
   assert.equal(s.pot,p.position===0?0:effect==='tax'?275:75);
   const b=BOARD[p.position];const phase=b.kind==='good-karma'||b.kind==='high-risk'?'card':b.id&&s.assets[b.index].owner===-1?'buy':'end';assert.equal(s.phase,phase,'destination phase '+id);
  }
  if(effect==='harvest'){assert.equal(p.position,20);assert.equal(p.cash,before[0]+200);}
  if(effect==='lock'){assert.equal(p.position,30);assert.equal(p.locked,true);assert.equal(p.cash,before[0]);}
  if(effect==='skip'){assert.equal(p.skip,1);assert.equal(p.cash,before[0]);}
  if(effect==='extra'){assert.equal(s.cardExtra,1);assert.equal(p.cash,before[0]);}
  if(effect==='pay'){assert.equal(last(s).reason,'high-risk');assert.equal(last(s).source,id);assert.equal(last(s).amount,value);}else if(effect==='tax'){assert.equal(last(s).reason,'tax');assert.equal(last(s).source,29);}else if(effect==='move'&&p.position===0){assert.equal(last(s).reason,'chill');assert.equal(last(s).amount,75);}else assert.equal(s.ledger.length,1);
  assert.deepEqual(restoreGame(JSON.parse(JSON.stringify(s))),s);counts.cards++;
 }
});
test('PT-04 seeded shuffle, retained cards, release transfer and replay rejection',()=>{
 const a=shuffleDecks(123),b=shuffleDecks(123),c=shuffleDecks(456);assert.deepEqual(a,b);assert.notDeepEqual(a,c);assert.throws(()=>newGame(2,0),/SEED/);assert.equal(new Set([...a[0],...a[1]]).size,64);
 const seeded=scenario('alternate-seed-123',2,null,123);assert.deepEqual(seeded.s.decks,a);
 const seeded2=scenario('alternate-seed-456',6,null,456);assert.deepEqual(seeded2.s.decks,c);
 const d=scenario('deck-cycle-withheld-release',2,s=>{hold(s,5,0);hold(s,22,1);cardFixture(s,1);});
 d.do('draw-card');assert.equal(d.s.decks[0].length,30);assert.equal(d.s.decks[0].at(-1),1);assert.ok(!d.s.decks[0].includes(5)&&!d.s.decks[0].includes(22));
 const t=scenario('release-trade-use',3,s=>{hold(s,5,0);hold(s,22,1);s.players[1].position=30;s.players[1].locked=true;});
 t.do('offer-trade',{other:1,giveCards:[22]},'TRADE_CARD');t.do('offer-trade',{other:1,giveCards:[5,5]},'TRADE_CARD');
 t.do('offer-trade',{other:1,giveCards:[5],takeCards:[22]});t.do('accept-trade',{actor:2},'ACTOR');t.do('accept-trade',{actor:1});assert.deepEqual(t.s.releaseOwners,[1,0]);t.do('roll',{d1:1,d2:2});t.do('buy');t.do('end');
 t.do('use-release',{card:22},'CARD_OWNER');const old=t.s.seq;t.do('use-release',{card:5});assert.equal(t.s.players[1].locked,false);assert.equal(t.s.players[1].cash,1500);assert.equal(t.s.decks[0].at(-1),5);t.do('use-release',{card:5,seq:old},'STALE');t.do('use-release',{card:5},'PHASE');
 const h=scenario('held-card-bankruptcy',2,s=>{hold(s,5,0);cardFixture(s,33);s.players[0].cash=5;});h.do('draw-card');h.do('bankrupt');assert.equal(h.s.winner,1);assert.equal(h.s.releaseOwners[0],-1);assert.equal(h.s.decks[0].at(-1),5);
 const k=scenario('held-card-creditor-bankruptcy',3,s=>{hold(s,22,0);cardFixture(s,46);s.players[0].cash=5;});k.do('draw-card');k.do('bankrupt');assert.equal(k.s.releaseOwners[1],1);assert.equal(k.s.turn,1);assert.equal(k.s.payments.length,0);
 const bad=newGame(2);bad.decks[0][0]=bad.decks[0][1];assert.throws(()=>restoreGame(bad),/CARD_STATE/);
 const oldState=newGame(2);oldState.version=2;assert.throws(()=>restoreGame(oldState),/CARD_STATE/);
});
test('PT-04 chained movement into purchase, auction, rent, taxes and Harvest',()=>{
 const u=scenario('move-utility-purchase',3,s=>cardFixture(s,48,11));u.do('draw-card');assert.equal(u.s.players[0].position,6);assert.equal(u.s.phase,'buy');u.do('auction');u.do('bid',{amount:10});u.do('pass');u.do('pass');assert.equal(u.s.assets[6].owner,0);
 const c=scenario('move-network-purchase',2,s=>cardFixture(s,26,34));c.do('draw-card');assert.equal(c.s.players[0].position,39);assert.equal(c.s.phase,'buy');c.do('buy');assert.equal(c.s.assets[39].owner,0);
 const t=scenario('backwards-harvest',3,s=>cardFixture(s,54,24));t.do('draw-card');assert.equal(t.s.players[0].position,20);assert.equal(t.s.players[0].cash,1500);
 const n=scenario('network-rent-after-move',3,s=>{cardFixture(s,13,16);own(s,1,7,15);});n.do('draw-card');assert.equal(n.s.players[0].position,28);assert.equal(n.s.players[0].cash,1650);assert.equal(n.s.players[1].cash,1550);
 const w=scenario('chill-with-crossing',2,s=>{cardFixture(s,10,16);seedPot(s,[150,150]);});w.do('draw-card');assert.equal(w.s.players[0].cash,2000);assert.equal(w.s.pot,0);
 const debt=scenario('movement-tax-debt',2,s=>{cardFixture(s,62,24);s.players[0].cash=5;own(s,0,29);});debt.do('draw-card');assert.equal(debt.s.players[0].position,29);assert.equal(debt.s.debt.amount,200);debt.do('mortgage',{space:idx(29)});debt.do('settle');assert.equal(debt.s.pot,200);assert.equal(debt.s.players[0].cash,5);
 const rd=scenario('movement-rent-debt',2,s=>{cardFixture(s,44,24);s.players[0].cash=1;own(s,1,19,11);own(s,0,7);});rd.do('draw-card');assert.equal(rd.s.debt.from,0);assert.equal(rd.s.debt.to,1);assert.equal(rd.s.debt.amount,30);rd.do('mortgage',{space:idx(7)});rd.do('settle');assert.equal(rd.s.players[1].cash,1530);
});
test('PT-04 recoverable card obligations, bankruptcy and turn control',()=>{
 const p=scenario('penalty-debt',3,s=>{cardFixture(s,33);s.players[0].cash=10;own(s,0,7);});p.do('draw-card');assert.equal(p.s.debt.from,0);assert.equal(p.s.debt.to,-2);assert.equal(p.s.pot,0);assert.deepEqual(restoreGame(JSON.parse(JSON.stringify(p.s))),p.s);
 p.do('settle',{},'FUNDS');p.do('mortgage',{space:idx(7)});p.do('settle');assert.equal(p.s.pot,50);assert.equal(p.s.players[0].cash,60);assert.equal(p.s.lastCard,33);p.do('draw-card',{},'PHASE');
 const c=scenario('opponent-debt-queue',4,s=>{cardFixture(s,11);s.players[1].cash=5;s.players[2].cash=2;own(s,1,7);hold(s,5,2);});
 c.do('draw-card');assert.equal(c.s.turn,0);assert.equal(c.s.debt.from,1);assert.equal(c.s.payments.length,2);c.do('settle',{actor:0},'ACTOR');c.do('mortgage',{space:idx(7)});c.do('settle');assert.equal(c.s.debt.from,2);assert.equal(c.s.players[0].cash,1525);assert.deepEqual(restoreGame(JSON.parse(JSON.stringify(c.s))),c.s);const corrupt=JSON.parse(JSON.stringify(c.s));corrupt.payments[0].amount=1;assert.throws(()=>restoreGame(corrupt),/CARD_STATE/);c.do('bankrupt');assert.equal(c.s.players[2].bankrupt,true);assert.equal(c.s.releaseOwners[0],0);assert.equal(c.s.players[0].cash,1552);assert.equal(c.s.phase,'end');assert.equal(c.s.turn,0);c.do('end');assert.equal(c.s.turn,1);
 const e=scenario('extra-turn-control',3,s=>{cardFixture(s,15);s.extra=true;s.streak=1;});e.do('draw-card');e.do('end');assert.equal(e.s.turn,0);assert.equal(e.s.cardExtra,1);e.do('roll',{d1:1,d2:2});e.do('buy');e.do('end');assert.equal(e.s.turn,0);assert.equal(e.s.cardExtra,0);assert.equal(e.s.streak,0);
 const skip=scenario('skip-next-turn',2,s=>cardFixture(s,39,24));skip.do('draw-card');skip.do('end');assert.equal(skip.s.turn,1);skip.do('roll',{d1:1,d2:2});skip.do('buy');skip.do('end');assert.equal(skip.s.turn,1);assert.equal(skip.s.players[0].skip,0);
 const zero=scenario('zero-development-penalty',2,s=>cardFixture(s,38));zero.do('draw-card');assert.equal(zero.s.pot,0);assert.equal(zero.s.phase,'end');
});


 // Preloaded pots in existing isolated fixtures represent already-posted historical
 // entries, not a production setter. New live matches always start with zero.
function seedPot(s,amounts){for(const amount of amounts){const reason=amount===75?'high-risk':amount===150?'licensing':'tax',source=amount===75?41:amount===150?2:17;const seq=++s.seq,bills=denominations(amount);s.pot+=amount;s.potBills=s.potBills.map((n,i)=>n+bills[i]);s.ledger.push({id:s.matchId+':'+seq+':'+reason+':'+source,seq,origin:seq,actor:0,reason,source,amount,due:amount,writeOff:0,balance:s.pot,bills,status:'paid'});}}
function last(s){return s.ledger.at(-1);}
test('PT-05.1–.6 exact denomination and contribution ledger',()=>{
 assert.deepEqual(DENOMINATIONS,[500,100,25,10,5,1]);assert.deepEqual(denominations(42),[0,0,1,1,1,2]);assert.deepEqual(denominations(550),[1,0,2,0,0,0]);
 for(const n of [...Array.from({length:5001},(_,i)=>i),999999,Number.MAX_SAFE_INTEGER]){
  const b=denominations(n);assert.ok(b.every(x=>Number.isSafeInteger(x)&&x>=0));assert.equal(b.reduce((sum,x,i)=>sum+x*DENOMINATIONS[i],0),n);
 }
 for(const n of [-1,0.5,Infinity,Number.MAX_SAFE_INTEGER+1])assert.throws(()=>denominations(n),/AMOUNT/);
 assert.throws(()=>newGame(2,123,'../bad'),/MATCH/);
 const t=scenario('ledger-licensing',3);const initial=t.s.seq;t.do('roll',{matchId:'another-match',d1:1,d2:1},'MATCH');t.do('roll',{d1:1,d2:1});
 assert.equal(last(t.s).reason,'licensing');assert.equal(last(t.s).source,2);assert.equal(last(t.s).due,150);assert.equal(last(t.s).amount,150);assert.equal(last(t.s).actor,0);assert.equal(last(t.s).origin,1);assert.equal(last(t.s).seq,1);assert.deepEqual(t.s.potBills,[0,1,2,0,0,0]);
 t.do('roll',{seq:initial,d1:1,d2:1},'STALE');t.do('roll',{d1:1,d2:1},'PHASE');assert.equal(t.s.ledger.length,1);
 for(const [pos,source] of [[14,17],[26,29]]){const p=scenario('ledger-tax-'+source,2,s=>s.players[0].position=pos);p.do('roll',{d1:1,d2:2});assert.equal(last(p.s).reason,'tax');assert.equal(last(p.s).source,source);assert.equal(last(p.s).amount,200);}
 const b=scenario('ledger-voluntary-bail',2,s=>{s.players[0].locked=true;s.players[0].position=30;});b.do('bail');assert.equal(last(b.s).reason,'bail');assert.equal(last(b.s).amount,50);b.do('bail',{},'PHASE');assert.equal(b.s.ledger.length,1);
 const c=scenario('ledger-card-fixed',2,s=>cardFixture(s,33));c.do('draw-card');assert.equal(last(c.s).reason,'high-risk');assert.equal(last(c.s).source,33);assert.equal(last(c.s).amount,50);c.do('draw-card',{seq:0},'STALE');
 const opp=scenario('ledger-opponent-excluded',3,s=>cardFixture(s,46));opp.do('draw-card');assert.equal(opp.s.ledger.length,0);assert.equal(opp.s.pot,0);
 const zero=scenario('ledger-zero-development',2,s=>cardFixture(s,38));zero.do('draw-card');assert.equal(zero.s.ledger.length,0);
});
test('PT-05.7–.8 landing, exact inventory and atomic collection',()=>{
 const t=scenario('ledger-bail-and-payout',2,s=>{seedPot(s,[150,200]);s.players[0].position=30;s.players[0].locked=true;s.players[0].attempts=2;});
 const old=t.s.seq;t.do('roll',{d1:4,d2:6});assert.equal(t.s.players[0].position,0);assert.equal(t.s.players[0].cash,1850);assert.equal(t.s.pot,0);assert.deepEqual(t.s.potBills,[0,0,0,0,0,0]);
 const entries=t.s.ledger.slice(-2);assert.equal(entries[0].reason,'bail');assert.equal(entries[0].amount,50);assert.equal(entries[1].reason,'chill');assert.equal(entries[1].amount,400);assert.equal(entries[0].seq,entries[1].seq);assert.notEqual(entries[0].id,entries[1].id);assert.deepEqual(entries[1].bills,[0,3,4,0,0,0]);
 t.do('roll',{seq:old,d1:4,d2:6},'STALE');t.do('collect',{},'COMMAND');assert.equal(t.s.ledger.length,4);assert.deepEqual(restoreGame(JSON.parse(JSON.stringify(t.s))),t.s);
 const p=scenario('ledger-pass-chill',2,s=>{seedPot(s,[150]);s.players[0].position=38;});p.do('roll',{d1:1,d2:2});assert.equal(p.s.players[0].position,1);assert.equal(p.s.pot,150);assert.equal(p.s.ledger.length,1);
 const e=scenario('ledger-empty-landing',2,s=>s.players[0].position=37);e.do('roll',{d1:1,d2:2});assert.equal(last(e.s).reason,'chill');assert.equal(last(e.s).amount,0);assert.equal(e.s.players[0].cash,1500);
 const g=scenario('ledger-card-chill',2,s=>{seedPot(s,[150,150]);cardFixture(s,10,16);});g.do('draw-card');assert.equal(last(g.s).amount,300);assert.deepEqual(last(g.s).bills,[0,2,4,0,0,0]);assert.equal(g.s.players[0].cash,2000);assert.equal(g.s.pot,0);
});
test('PT-05.9–.10 deferred settlement, actual cash write-off, persisted state and replay rejection',()=>{
 const t=scenario('ledger-deferred-tax',3,s=>{s.players[0].cash=20;own(s,0,29);});t.do('roll',{d1:1,d2:1});assert.equal(t.s.ledger.length,0);assert.equal(t.s.debt.origin,1);assert.equal(t.s.debt.reason,'licensing');assert.equal(t.s.pot,0);
 assert.deepEqual(restoreGame(JSON.parse(JSON.stringify(t.s))),t.s);t.do('settle',{},'FUNDS');t.do('mortgage',{space:idx(29)});const seq=t.s.seq;t.do('settle');assert.equal(last(t.s).origin,1);assert.equal(last(t.s).seq,seq+1);assert.equal(last(t.s).amount,150);assert.equal(t.s.players[0].cash,70);t.do('settle',{seq},'STALE');t.do('settle',{},'PHASE');
 const b=scenario('ledger-partial-bankruptcy',3,s=>{s.players[0].cash=10;own(s,0,1);});b.do('roll',{d1:1,d2:1});b.do('bankrupt',{},'LIQUIDATE_FIRST');b.do('mortgage',{space:idx(1)});b.do('bankrupt');assert.equal(last(b.s).amount,40);assert.equal(last(b.s).due,150);assert.equal(last(b.s).writeOff,110);assert.equal(last(b.s).status,'bankrupt');assert.equal(b.s.pot,40);assert.equal(b.s.players[0].cash,0);
 const z=scenario('ledger-zero-bankruptcy',2,s=>s.players[0].cash=0);z.do('roll',{d1:1,d2:1});z.do('bankrupt');assert.equal(last(z.s).amount,0);assert.equal(last(z.s).writeOff,150);assert.equal(z.s.pot,0);
 const h=scenario('ledger-high-risk-debt',3,s=>{cardFixture(s,33);s.players[0].cash=4;own(s,0,7);});h.do('draw-card');assert.equal(h.s.ledger.length,0);assert.equal(h.s.debt.reason,'high-risk');assert.equal(h.s.debt.source,33);h.do('mortgage',{space:idx(7)});h.do('settle');assert.equal(last(h.s).origin,1);assert.equal(last(h.s).source,33);assert.equal(h.s.pot,50);
 const j=scenario('ledger-bail-deferred',3,s=>{s.players[0].position=30;s.players[0].locked=true;s.players[0].attempts=2;s.players[0].cash=10;own(s,0,7);});j.do('roll',{d1:4,d2:6});assert.equal(j.s.debt.reason,'bail');assert.equal(j.s.ledger.length,0);j.do('mortgage',{space:idx(7)});j.do('settle');assert.deepEqual(j.s.ledger.map(e=>e.reason),['bail','chill']);assert.equal(j.s.ledger[0].origin,1);assert.equal(j.s.ledger[1].amount,50);assert.equal(j.s.players[0].cash,110);assert.equal(j.s.pot,0);
 for(const tamper of [s=>s.pot++,s=>s.potBills[5]++,s=>s.ledger[0].balance++,s=>s.ledger[0].id+='x',s=>s.ledger.push({...s.ledger[0]}),s=>s.matchId='other',s=>s.ledger[0].source=29]){
  const bad=JSON.parse(JSON.stringify(t.s));tamper(bad);assert.throws(()=>restoreGame(bad),/LEDGER/);
 }
 const pending=scenario('ledger-false-paid-debt',2,s=>{s.players[0].cash=0;});pending.do('roll',{d1:1,d2:1});const bad=JSON.parse(JSON.stringify(pending.s));bad.debt.origin=0;assert.throws(()=>restoreGame(bad),/LEDGER/);
});

function random(seed){return n=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return (seed>>>0)%n;};}
function policy(t,rng){
 const s=t.s,phase=s.phase,actor=phase==='debt'?s.debt.from:s.turn,p=s.players[actor];
 if(s.trade.from>=0){t.do('accept-trade',{actor:s.trade.to});return;}
 if(phase==='roll'){
  // Consolidate near-complete districts at a cash-backed negotiated price.
  for(const group of new Set(BOARD.filter(b=>b.kind==='property').map(b=>b.group))){
   const tiles=BOARD.filter(b=>b.group===group),missing=tiles.filter(b=>s.assets[b.index].owner!==s.turn),held=tiles.length-missing.length;
   if(!held||!missing.length||tiles.some(x=>s.assets[x.index].level!==0))continue;
   for(const b of missing){const a=s.assets[b.index],price=Math.ceil(b.price*1.3),sellerHeld=tiles.filter(x=>s.assets[x.index].owner===a.owner).length;
    if(a.owner>=0&&(held>sellerHeld||held===sellerHeld&&s.turn<a.owner)&&p.cash>=price+150&&!a.mortgaged){t.do('offer-trade',{other:a.owner,giveCash:price,take:[b.index]});return;}}
  }
  if(p.locked){const held=[5,22].find((_,i)=>s.releaseOwners[i]===s.turn);if(held){t.do('use-release',{card:held});return;}if(p.cash>200){t.do('bail');return;}}
  for(const b of BOARD){if(b.kind!=='property'||s.assets[b.index].owner!==s.turn||p.cash<b.development+150)continue;const group=BOARD.filter(x=>x.group===b.group);if(group.every(x=>s.assets[x.index].owner===s.turn&&!s.assets[x.index].mortgaged)&&s.assets[b.index].level<4&&s.assets[b.index].level===Math.min(...group.map(x=>s.assets[x.index].level))){t.do('develop',{space:b.index});return;}}
  t.do('roll',{d1:1+rng(6),d2:1+rng(6)});return;
 }
 if(phase==='buy'){const b=BOARD[p.position];t.do(p.cash>=b.price+30?'buy':'auction');return;}
 if(phase==='auction'){const a=s.auction,b=BOARD[a.space],bid=a.bid+10;if(bid<=Math.floor(b.price*.7)&&s.players[a.actor].cash>=bid+30&&rng(3)!==0)t.do('bid',{amount:bid});else t.do('pass');return;}
 if(phase==='card'){t.do('draw-card');return;}
 if(phase==='end'){t.do('end');return;}
 if(phase==='debt'){
  if(p.cash>=s.debt.amount){t.do('settle');return;}
  for(const b of BOARD){const a=s.assets[b.index];if(a.owner===actor&&a.level>0&&a.level===Math.max(...BOARD.filter(x=>x.group===b.group).map(x=>s.assets[x.index].level))){t.do('sell-development',{space:b.index});return;}}
  for(const b of BOARD){const a=s.assets[b.index];if(a.owner===actor&&!a.mortgaged&&(b.kind!=='property'||BOARD.filter(x=>x.group===b.group).every(x=>!s.assets[x.index].level))){t.do('mortgage',{space:b.index});return;}}
  t.do('bankrupt');return;
 }
 assert.fail('unknown phase '+phase);
}
test('PT-04 historical Chill Zone full-match replay with original synthetic policy',()=>{
 const outcomes=[];
 for(const [n,seed] of [[2,17],[4,197],[6,613]]){const t=scenario('legacy-match-'+n,n),rng=random(seed);let i=0;for(;i<12000&&t.s.phase!=='complete';i++)policy(t,rng);outcomes.push({seats:n,seed,commands:i,phase:t.s.phase,winner:t.s.winner});}
 console.log(JSON.stringify({historicalSynthetic:outcomes}));
 assert.ok(outcomes.every(x=>x.phase==='complete'),'all historical synthetic replay fixtures must complete');
});
test('PT-UX01 Harvest Day full matches with unmodified production AI and exact state parity',()=>{
 const outcomes=[];
 for(const [n,seed] of [[2,17],[4,197],[6,613]]){
  const t=scenario('match-'+n,n,null,seed),policies=Array.from({length:n},(_,i)=>createPotopolyPolicy(['Easy','Medium','Hard'][i%3])),rng=random(seed^0x9e3779b9);
  assert.ok(t.s.players.every(p=>p.position===20&&p.cash===1500));assert.equal(t.s.pot,0);
  let i=0;for(;i<6000&&t.s.phase!=='complete';i++){
   const actor=actingSeat(t.s),intent=policies[actor].decide(publicBotView(t.s,actor)),{kind,...args}=intent;
   if(kind==='roll'){args.d1=1+rng(6);args.d2=1+rng(6);}t.do(kind,{...args,actor});
  }
  if(t.s.phase==='complete')counts.completedMatches++;
  outcomes.push({seats:n,seed,commands:i,phase:t.s.phase,winner:t.s.winner});
 }
 console.log(JSON.stringify({harvestProductionPolicy:outcomes,...counts}));
 assert.equal(counts.completedMatches,3,'all three Harvest Day production-policy matches must complete');
});
test.after(()=>{if(process.env.PT05_TRACE)writeFileSync(process.env.PT05_TRACE,trace.map(x=>JSON.stringify(x)).join('\n')+'\n');if(process.env.PT05_SUMMARY)writeFileSync(process.env.PT05_SUMMARY,JSON.stringify(counts,null,2)+'\n');});

test('PT-11 eight seats and queued card debt preserve canonical financial authority',()=>{
 for(let n=2;n<=8;n++){const s=newGame(n,197,'eight-seat-'+n);assert.equal(s.players.length,n);assert.equal(s.auction.passed.length,n);assert.deepEqual(restoreGame(s),s);}
 const s=newGame(8,197,'eight-seat-obligations'),c=CARDS.find(c=>c.effect==='pay-each');assert.ok(c);
 s.players[0].position=c.deck==='good-karma'?16:11;s.phase='card';s.deck=c.deck;const d=c.deck==='good-karma'?0:1;
 s.decks[d]=[c.id,...s.decks[d].filter(x=>x!==c.id)];s.players[0].cash=0;s.assets[1].owner=0;
 const next=applyCommand(s,{kind:'draw-card',actor:0,matchId:s.matchId,seq:s.seq});
 assert.equal(next.phase,'debt');assert.equal(next.payments.length,6);assert.deepEqual(restoreGame(next),next);
});
