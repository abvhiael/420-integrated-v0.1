import test from 'node:test';
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {writeFileSync} from 'node:fs';
import {RULES,BOARD,newGame,applyCommand,rentDue} from '../core/potopoly-engine.js';

const trace=[],counts={accepted:0,rejected:0,scenarios:0,completedMatches:0};
const canonical=x=>Array.isArray(x)?'['+x.map(canonical).join(',')+']':x!==null&&typeof x==='object'?'{'+Object.keys(x).sort().map(k=>JSON.stringify(k)+':'+canonical(x[k])).join(',')+'}':JSON.stringify(x);
const digest=s=>createHash('sha256').update(canonical(s)).digest('hex');
const idx=id=>BOARD.find(b=>b.id===id).index;
const own=(s,i,...ids)=>{for(const id of ids)s.assets[idx(id)].owner=i;};
const stateCheck=s=>{
 assert.ok(s.players.every(p=>Number.isSafeInteger(p.cash)&&p.cash>=0&&p.position>=0&&p.position<40&&(!p.locked||p.position===RULES.lockup)));
 assert.ok(s.pot>=0&&Number.isSafeInteger(s.pot));assert.ok(s.players[s.turn]&&!s.players[s.turn].bankrupt);
 for(const b of BOARD){const a=s.assets[b.index];assert.ok(a.owner>=-1&&a.owner<s.players.length);if(a.owner===-1)assert.ok(!a.mortgaged&&a.level===0);else{assert.ok(b.id>0&&!s.players[a.owner].bankrupt);if(a.level){assert.ok(!a.mortgaged&&b.kind==='property');const group=BOARD.filter(x=>x.group===b.group);assert.ok(group.every(x=>s.assets[x.index].owner===a.owner&&!s.assets[x.index].mortgaged));assert.ok(Math.max(...group.map(x=>s.assets[x.index].level))-Math.min(...group.map(x=>s.assets[x.index].level))<=1);}}}
 if(s.phase==='complete'){assert.equal(s.players.filter(p=>!p.bankrupt).length,1);assert.equal(s.winner,s.turn);}else assert.equal(s.winner,-1);
};
function scenario(name,count=2,fixture=null){
 let s=newGame(count);if(fixture)fixture(s);stateCheck(s);
 trace.push({scenario:name,count,initial:fixture?s:null,digest:digest(s)});counts.scenarios++;
 return {get s(){return s},do(kind,args={},expected=null){const c={seq:s.seq,actor:s.phase==='auction'?s.auction.actor:s.turn,kind,...args};const before=digest(s);
  if(expected){assert.throws(()=>applyCommand(s,c),e=>e.message===expected,name+' '+kind);assert.equal(digest(s),before);counts.rejected++;trace.push({command:c,error:expected,digest:before});return s;}
  const n=applyCommand(s,c);assert.equal(digest(s),before,name+' mutated input');assert.equal(n.seq,s.seq+1);stateCheck(n);s=n;counts.accepted++;trace.push({command:c,error:'',digest:digest(s)});return s;
 }};
}
test('PT-03.1–.3 canonical board, player state, dice and sequencing',()=>{
 assert.equal(BOARD.length,40);assert.equal(new Set(BOARD.filter(b=>b.id).map(b=>b.id)).size,29);assert.equal(BOARD.filter(b=>b.kind==='property').length,23);assert.equal(BOARD.filter(b=>b.kind==='network').length,4);assert.equal(BOARD.filter(b=>b.kind==='utility').length,2);
 assert.equal(BOARD.filter(b=>b.kind==='tax').length,3);assert.equal(BOARD.filter(b=>b.kind==='good-karma').length,2);assert.equal(BOARD.filter(b=>b.kind==='high-risk').length,2);
 assert.deepEqual([0,10,20,30].map(i=>BOARD[i].kind),['chill','busted','harvest','lockup']);assert.ok(BOARD.every((b,i)=>b.index===i&&b.x>0&&b.y>0&&b.x<1254&&b.y<1254));assert.equal(new Set(BOARD.map(b=>b.x+','+b.y)).size,40);
 for(const n of [1,7,2.5,0])assert.throws(()=>newGame(n),/PLAYER_COUNT/);
 for(let n=2;n<=6;n++){let t=scenario('initial-'+n,n);assert.equal(t.s.players.length,n);assert.ok(t.s.players.every(p=>p.cash===1500&&p.position===0));}
 const t=scenario('turn-and-dice',3);
 t.do('roll',{actor:1,d1:1,d2:2},'ACTOR');t.do('roll',{seq:1,d1:1,d2:2},'STALE');t.do('roll',{d1:0,d2:7},'DICE');t.do('end',{},'PHASE');
 t.do('roll',{d1:1,d2:1});assert.equal(t.s.players[0].position,2);assert.equal(t.s.pot,150);assert.equal(t.s.players[0].cash,1350);t.do('end');assert.equal(t.s.turn,0);t.do('roll',{d1:1,d2:2});assert.equal(t.s.players[0].position,5);t.do('buy');assert.equal(t.s.assets[5].owner,0);t.do('end');assert.equal(t.s.turn,1);
});
test('PT-03.4 corners, pot, crossing Harvest Day and card landing',()=>{
 const t=scenario('harvest-cross',2,s=>s.players[0].position=18);t.do('roll',{d1:1,d2:2});assert.equal(t.s.players[0].cash,1700);assert.equal(t.s.players[0].position,21);t.do('buy');assert.equal(t.s.players[0].cash,1640);
 const h=scenario('harvest-land',2,s=>s.players[0].position=17);h.do('roll',{d1:1,d2:2});assert.equal(h.s.players[0].position,20);assert.equal(h.s.players[0].cash,1700);
 const p=scenario('pot-payout',2,s=>{s.players[0].position=37;s.pot=550;});p.do('roll',{d1:1,d2:2});assert.equal(p.s.players[0].position,0);assert.equal(p.s.players[0].cash,2050);assert.equal(p.s.pot,0);
 const w=scenario('wrap-no-harvest',2,s=>s.players[0].position=39);w.do('roll',{d1:1,d2:2});assert.equal(w.s.players[0].cash,1350);assert.equal(w.s.pot,150);
 const b=scenario('busted',2,s=>s.players[0].position=7);b.do('roll',{d1:1,d2:2});assert.equal(b.s.players[0].position,30);assert.equal(b.s.players[0].locked,true);assert.equal(b.s.extra,false);
 const v=scenario('visit-lockup',2,s=>s.players[0].position=27);v.do('roll',{d1:1,d2:2});assert.equal(v.s.players[0].position,30);assert.equal(v.s.players[0].locked,false);
 const c=scenario('card-boundary',2,s=>s.players[0].position=21);c.do('roll',{d1:1,d2:2});assert.equal(c.s.deck,'high-risk');c.do('end',{},'PHASE');c.do('ack-card');assert.deepEqual(c.s.draws,[0,1]);assert.equal(c.s.phase,'end');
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
function random(seed){return n=>{seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return (seed>>>0)%n;};}
function policy(t,rng){
 const s=t.s,p=s.players[s.turn],phase=s.phase;
 if(s.trade.from>=0){t.do('accept-trade',{actor:s.trade.to});return;}
 if(phase==='roll'){
  // Consolidate near-complete districts at a cash-backed negotiated price.
  for(const group of new Set(BOARD.filter(b=>b.kind==='property').map(b=>b.group))){
   const tiles=BOARD.filter(b=>b.group===group),missing=tiles.filter(b=>s.assets[b.index].owner!==s.turn),held=tiles.length-missing.length;
   if(!held||!missing.length||tiles.some(x=>s.assets[x.index].level!==0))continue;
   for(const b of missing){const a=s.assets[b.index],price=Math.ceil(b.price*1.3),sellerHeld=tiles.filter(x=>s.assets[x.index].owner===a.owner).length;
    if(a.owner>=0&&(held>sellerHeld||held===sellerHeld&&s.turn<a.owner)&&p.cash>=price+150&&!a.mortgaged){t.do('offer-trade',{other:a.owner,giveCash:price,take:[b.index]});return;}}
  }
  if(p.locked&&p.cash>200){t.do('bail');return;}
  for(const b of BOARD){if(b.kind!=='property'||s.assets[b.index].owner!==s.turn||p.cash<b.development+150)continue;const group=BOARD.filter(x=>x.group===b.group);if(group.every(x=>s.assets[x.index].owner===s.turn&&!s.assets[x.index].mortgaged)&&s.assets[b.index].level<4&&s.assets[b.index].level===Math.min(...group.map(x=>s.assets[x.index].level))){t.do('develop',{space:b.index});return;}}
  t.do('roll',{d1:1+rng(6),d2:1+rng(6)});return;
 }
 if(phase==='buy'){const b=BOARD[p.position];t.do(p.cash>=b.price+30?'buy':'auction');return;}
 if(phase==='auction'){const a=s.auction,b=BOARD[a.space],bid=a.bid+10;if(bid<=Math.floor(b.price*.7)&&s.players[a.actor].cash>=bid+30&&rng(3)!==0)t.do('bid',{amount:bid});else t.do('pass');return;}
 if(phase==='card'){t.do('ack-card');return;}
 if(phase==='end'){t.do('end');return;}
 if(phase==='debt'){
  if(p.cash>=s.debt.amount){t.do('settle');return;}
  for(const b of BOARD){const a=s.assets[b.index];if(a.owner===s.turn&&a.level>0&&a.level===Math.max(...BOARD.filter(x=>x.group===b.group).map(x=>s.assets[x.index].level))){t.do('sell-development',{space:b.index});return;}}
  for(const b of BOARD){const a=s.assets[b.index];if(a.owner===s.turn&&!a.mortgaged&&(b.kind!=='property'||BOARD.filter(x=>x.group===b.group).every(x=>!s.assets[x.index].level))){t.do('mortgage',{space:b.index});return;}}
  t.do('bankrupt');return;
 }
 assert.fail('unknown phase '+phase);
}
test('PT-03.14 deterministic full-match core replay and invariant coverage',()=>{
 const outcomes=[];
 for(const [n,seed] of [[2,17],[4,197],[6,613]]){const t=scenario('match-'+n,n),rng=random(seed);let i=0;for(;i<5000&&t.s.phase!=='complete';i++)policy(t,rng);const done=t.s.phase==='complete';if(done)counts.completedMatches++;outcomes.push({seats:n,seed,commands:i,phase:t.s.phase,winner:t.s.winner});}
 assert.equal(counts.completedMatches,3,'all three core matches must complete');console.log(JSON.stringify({outcomes,...counts}));
});
test.after(()=>{if(process.env.PT03_TRACE)writeFileSync(process.env.PT03_TRACE,trace.map(x=>JSON.stringify(x)).join('\n')+'\n');if(process.env.PT03_SUMMARY)writeFileSync(process.env.PT03_SUMMARY,JSON.stringify(counts,null,2)+'\n');});
