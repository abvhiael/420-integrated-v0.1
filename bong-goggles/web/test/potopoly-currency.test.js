import test from 'node:test';
import assert from 'node:assert/strict';
import {newGame,applyCommand,restoreGame,denominations,DENOMINATIONS} from '../core/potopoly-engine.js';
import {cashView,layoutCash,createJackpotController,MAX_STACKS,CASH_WIDTH,CASH_HEIGHT} from '../core/potopoly-currency.js';
import {initialCashPreview,previewCashCommand} from '../core/potopoly-currency-preview.js';
const cmd=(s,kind,extra={})=>applyCommand(s,{kind,actor:s.turn,matchId:s.matchId,seq:s.seq,...extra});
const tax=s=>{s.players[s.turn].position=0;return cmd(s,'roll',{d1:1,d2:1});};
function restored(amounts,id='cash-preview'){
 const s=newGame(3,420,id);
 for(const amount of amounts){const seq=++s.seq,bills=denominations(amount);s.pot+=amount;s.potBills=s.potBills.map((n,i)=>n+bills[i]);s.ledger.push({id:s.matchId+':'+seq+':licensing:2',seq,origin:seq,actor:0,reason:'licensing',source:2,amount,due:150,writeOff:150-amount,balance:s.pot,bills,status:amount===150?'paid':'bankrupt'});}
 return restoreGame(s);
}
function exact(v){assert.equal(v.stacks.reduce((s,x)=>s+x.value*x.count,0),v.total);assert.deepEqual(DENOMINATIONS.map(d=>v.stacks.filter(x=>x.value===d).reduce((n,x)=>n+x.count,0)),v.bills);assert.ok(v.stacks.length<=MAX_STACKS);assert.ok(v.stacks.every(x=>x.x>0&&x.x<CASH_WIDTH&&x.y>0&&x.y<CASH_HEIGHT&&Number.isFinite(x.angle)));assert.equal(new Set(v.stacks.map(x=>x.z)).size,v.stacks.length);}
test('empty jackpot, actual $1 bankruptcy, mixed deposits, collection and write-off',()=>{
 const empty=newGame(3,1,'one');assert.equal(cashView(empty).view.stacks.length,0);
 empty.players[0].cash=1;const debt=tax(empty);assert.equal(debt.pot,0);const paid=cmd(debt,'bankrupt');assert.equal(paid.pot,1);assert.deepEqual(paid.potBills,[0,0,0,0,0,1]);exact(cashView(paid).view);
 let s=initialCashPreview();s=previewCashCommand(s,'payment');assert.equal(s.pot,150);assert.deepEqual(s.potBills,[0,1,2,0,0,0]);s=previewCashCommand(s,'payment');exact(cashView(s).view);assert.equal(s.pot,300);s=previewCashCommand(s,'collection');assert.equal(s.pot,0);assert.equal(s.ledger.at(-1).amount,300);exact(cashView(s).view);
});
test('restored hundreds and exceptionally large valid journals; exact bounded deterministic layout',()=>{
 for(const n of [0,1,100,1000,10000]){const s=restored(Array.from({length:n},(_,i)=>[150,149,1,36,0][i%5]));const v=cashView(s).view;exact(v);assert.deepEqual(cashView(JSON.parse(JSON.stringify(s))).view,v);if(n===10000)assert.ok(v.notes>10000);}
 const huge=[1000000000000,1000000000,99999,12345,500,321];const stacks=layoutCash('huge',huge);exact({stacks,bills:huge,total:huge.reduce((s,n,i)=>s+n*DENOMINATIONS[i],0)});assert.equal(stacks.length,MAX_STACKS);
 assert.throws(()=>layoutCash('invalid',[Number.MAX_SAFE_INTEGER,0,0,0,0,0]),/CASH_INVENTORY/);
});
test('adjacent events animate once, duplicates/gaps/restoration do not replay, stale and corrupt snapshots rejected',()=>{
 const renders=[],animations=[],controller=createJackpotController({render:v=>renders.push(v),animate:e=>animations.push(e.map(x=>x.id))});
 let s=initialCashPreview();controller.restore(s);const p=previewCashCommand(s,'payment');controller.update(p);assert.equal(animations.length,1);assert.equal(controller.update(p),null);assert.equal(animations.length,1);
 assert.throws(()=>controller.update(s),/CASH_STALE/);let bad=structuredClone(p);bad.pot++;assert.throws(()=>controller.update(bad),/LEDGER/);
 const p2=previewCashCommand(p,'payment'),p3=previewCashCommand(p2,'payment');controller.update(p3);assert.equal(animations.length,1);assert.equal(renders.at(-1).total,450);
 controller.restore(JSON.parse(JSON.stringify(p3)));assert.equal(animations.length,1);const c=previewCashCommand(p3,'collection');controller.update(c);assert.equal(animations.length,2);assert.equal(renders.at(-1).total,0);
 const newController=createJackpotController({render:v=>renders.push(v),animate:()=>assert.fail('replay')});newController.update(p3);assert.deepEqual(renders.at(-1),cashView(p3).view);
});
test('same-command bail then collection, empty collection and zero write-off preserve exact inventory',()=>{
 const s=restored([150]);s.players[0].locked=true;s.players[0].position=30;s.players[0].attempts=2;
 const events=[];const c=createJackpotController({render:exact,animate:e=>events.push(e.map(v=>v.reason))});c.restore(s);const next=cmd(s,'roll',{d1:4,d2:6});c.update(next);assert.deepEqual(events,[['bail','chill']]);assert.equal(next.pot,0);
 const empty=initialCashPreview();c.restore(empty);c.update(previewCashCommand(empty,'collection'));assert.equal(events.length,1);
 const d=newGame(3,1,'zero');d.players[0].cash=0;const debt=tax(d);c.restore(debt);c.update(cmd(debt,'bankrupt'));assert.equal(events.length,1);
});
test('layout stress: 2000 inventories, six denominational counts, stable scatter',()=>{let notes=0;for(let i=0;i<2000;i++){const b=DENOMINATIONS.map((_,j)=>(i*(j+7)*131+j*37)%100000);const stacks=layoutCash('match-'+i,b);exact({stacks,bills:b,total:b.reduce((s,n,j)=>s+n*DENOMINATIONS[j],0)});notes+=b.reduce((a,c)=>a+c,0);}console.log(JSON.stringify({inventories:2000,notes,maximumStacks:MAX_STACKS}));});
