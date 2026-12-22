import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {INVENTORY,FLOWERS,SEASONS,tile,seededWall} from '../core/mahjong-wall.js';
import {newSecureMatch,matchFromFixtureWalls} from '../core/mahjong-match.js';
import {scoreHand,settleWin,FAAN_POINTS} from '../core/mahjong-score.js';
const points=[25000,25000,25000,25000],all=INVENTORY.map(t=>t.id),face=id=>tile(id).face,trad=[...FLOWERS,...SEASONS],traces=[],payments=[];
const clone=x=>JSON.parse(JSON.stringify(x)),runs=s=>Array.from({length:9},(_,i)=>s+'-'+(i+1));
function fixture(hands={},pins={},dealer=0){
 const w=Array(148).fill(null),used=new Set();
 function put(i,f){assert.equal(w[i],null);const id=all.find(x=>face(x)===f&&!used.has(x));assert.ok(id,'fixture unavailable '+f);w[i]=id;used.add(id);}
 for(const [i,f] of Object.entries(pins))put(+i,f);
 for(const [seat,fs] of Object.entries(hands)){const k=(+seat-dealer+4)%4,pos=[...Array.from({length:3},(_,b)=>Array.from({length:4},(_,j)=>b*16+k*4+j)).flat(),48+k,...(k===0?[52]:[])];assert.ok(fs.length<=pos.length);fs.forEach((f,i)=>put(pos[i],f));}
 const fill=seededWall(91823).filter(id=>!tile(id).bonus&&!used.has(id));for(let i=0;i<53;i++)if(w[i]===null){const id=fill.shift();assert.ok(id);w[i]=id;used.add(id);}
 const rest=[...INVENTORY.filter(t=>!t.bonus),...INVENTORY.filter(t=>t.bonus)].map(t=>t.id).filter(id=>!used.has(id));for(let i=0;i<148;i++)if(w[i]===null)w[i]=rest.shift();
 return w;
}
function check(s){
 assert.equal(s.points.reduce((a,b)=>a+b),100000);let p=points.slice();
 for(let i=0;i<s.history.length;i++){const h=s.history[i],r=h.result,e=h.explanation;assert.equal(h.handNumber,i+1);assert.equal(r.deltas.reduce((a,b)=>a+b),0);p=p.map((x,j)=>x+r.deltas[j]);assert.deepEqual(h.points,p);assert.deepEqual(e.deltas,r.deltas);assert.equal(e.dealerMultiplier,1);assert.equal(e.faan,r.score?.faan??0);assert.equal(e.points,r.score?.points??0);assert.equal(e.uncappedFaan-e.capReduction,e.faan);assert.equal(e.awards.reduce((n,x)=>n+x.faan,0),e.uncappedFaan);assert.ok(e.summary.length>10);assert.ok(e.awards.every(x=>x.label.length>0));assert.deepEqual(e.matchedLimits.map(x=>x.id),r.score?.matchedLimits??[]);}
 assert.deepEqual(p,s.points);assert.deepEqual(s.hand.points,s.points);assert.equal(s.history.length,s.handNumber-(s.phase==='playing'?1:0));
}
function scenario(name,walls,dealer=0){
 const m=matchFromFixtureWalls(walls,dealer),initial=m.snapshot();check(initial);const tr={name,walls,dealer,initial,steps:[]};traces.push(tr);
 function op(kind,number,arg,reject=false){
  const before=m.snapshot(),step={kind,number,...(kind==='apply'?{command:arg}:kind==='expire'?{token:arg}:{}),reject};
  const run=()=>kind==='apply'?m.apply(number,arg):kind==='expire'?m.expire(number,arg):m.next(number);
  if(reject){assert.throws(run);assert.deepEqual(m.snapshot(),before);}
  else{const s=run();check(s);assert.deepEqual(m.snapshot(),s);step.snapshot=s;}
  tr.steps.push(step);return m.snapshot();
 }
 return {m,get s(){return m.snapshot();},get h(){return m.snapshot().hand;},act(type,seat=this.h.turn,extra={}){return op('apply',this.s.handNumber,{type,seat,rev:this.h.rev,...extra});},reject(c,number=this.s.handNumber){return op('apply',number,c,true);},expire(){return op('expire',this.s.handNumber,this.h.window.token);},next(){return op('next',this.s.handNumber);},rejectNext(number=this.s.handNumber){return op('next',number,null,true);},discard(f){const id=this.h.players[this.h.turn].hand.find(x=>face(x)===f);assert.ok(id,f);return this.act('discard',this.h.turn,{id});},claim(seat,kind){const choice=this.h.window.choices[seat].findIndex(o=>o.kind===kind);assert.ok(choice>=0,kind);return this.act('claim',seat,{window:this.h.window.token,choice});}};
}
test('all frozen point schedule entries, every seat and payer, exact conservation',()=>{
 const spec=JSON.parse(readFileSync(new URL('../../../docs/games/classics/mahjong/hong-kong-mahjong-bonggoggles-v1.json',import.meta.url),'utf8'));
 assert.deepEqual(FAAN_POINTS,spec.scoring.pointsByFaan);assert.equal(spec.scoring.settlement.dealerMultiplier,1);
 for(let faan=3;faan<=13;faan++)for(let winner=0;winner<4;winner++)for(const payer of [null,0,1,2,3].filter(p=>p!==winner)){
  const score={faan,points:FAAN_POINTS[faan]},p=score.points,deltas=settleWin(score,winner,payer),expected=points.map((_,i)=>i===winner?(payer===null?3*p/2:p):payer===null?-p/2:i===payer?-p:0);
  assert.deepEqual(deltas,expected);assert.equal(deltas.reduce((a,b)=>a+b),0);payments.push({score,winner,payer,deltas});
 }
 assert.equal(payments.length,176);for(const f of [0,1,2,14])assert.throws(()=>settleWin({faan:f,points:10},0,null));assert.throws(()=>settleWin({faan:3,points:3840},0,null));assert.throws(()=>settleWin({faan:3,points:80},0,0));
});
test('minimum legal score uses only actual tiles and permitted bonuses',()=>{
 const ctx={hand:['wan-1#1','wan-2#1','wan-3#1','bamboo-1#1','bamboo-2#1','bamboo-3#1','circle-1#1','circle-2#1','circle-3#1','wind-east#1','wind-east#2'],melds:[{kind:'chow',ids:['wan-4#1','wan-5#1','wan-6#1']}],bonuses:['flower-orchid#1'],winningId:'wind-east#2',mode:'discard',seatWind:'east',roundWind:'east'};
 assert.equal(scoreHand(ctx),null);assert.equal(scoreHand({...ctx,bonuses:[...ctx.bonuses,'special-leaf#1']}),null);assert.equal(scoreHand({...ctx,bonuses:[...ctx.bonuses,'special-leaf#1','special-bong#1']}).faan,3);
});
test('real capped self-draw, human explanation and score forgery rejection',()=>{
 const ready=[1,1,2,2,4,4,5,5,7,7,8,8,9].map(n=>'wan-'+n);
 const g=scenario('capped-self-draw',[fixture({0:['circle-1'],1:ready},{53:'wan-9'})]);
 g.rejectNext();g.discard('circle-1');g.expire();g.act('draw');
 const cmd={type:'mahjong',seat:1,rev:g.h.rev};for(const field of ['score','faan','points','awards','winner','payer','deltas','result','state'])g.reject({...cmd,[field]:13});
 g.reject({...cmd},0);
 const detached=g.m.snapshot();detached.hand.players[1].hand=[];detached.points[1]=999999;assert.equal(g.h.players[1].hand.length,14);assert.deepEqual(g.s.points,points);
 g.act('mahjong');const r=g.s.history[0];assert.equal(r.result.mode,'self');assert.equal(r.result.score.faan,13);assert.ok(r.explanation.capReduction>0);assert.ok(r.explanation.awards.some(a=>a.id==='seven-pairs'));assert.deepEqual(r.result.deltas,[-1920,5760,-1920,-1920]);assert.equal(g.s.rotations,1);assert.equal(g.s.dealer,1);g.reject(cmd);
 const copy=g.m.snapshot();copy.history[0].result.score.faan=3;assert.equal(g.s.history[0].result.score.faan,13);
});
test('actual opening discard fixed limit with one payer and dealer rotation',()=>{
 const ready=['wan-1','wan-4','bamboo-2','bamboo-5','circle-3','circle-6'].flatMap(f=>[f,f]);ready.push('wind-east');
 const g=scenario('earthly-discard',[fixture({0:['wind-east'],1:ready})]);
 g.discard('wind-east');g.claim(1,'mahjong');g.expire();const r=g.s.history[0];assert.equal(r.result.mode,'discard');assert.deepEqual(r.result.score.awards,['earthly-hand']);assert.equal(r.explanation.uncappedFaan,13);assert.equal(r.explanation.capReduction,0);assert.deepEqual(r.result.deltas,[-3840,3840,0,0]);assert.equal(g.s.dealer,1);
});
test('actual robbed added kong uses payer-only settlement and no duplicate points',()=>{
 const g=scenario('rob-added-kong',[fixture({0:['wan-5'],1:['wan-5','wan-5'],2:[...runs('bamboo'),'wan-4','wan-6','wind-east','wind-east']},{53:'circle-7',54:'circle-8',55:'circle-9',56:'wan-5',147:'dragon-white'})]);
 g.discard('wan-5');g.claim(1,'pung');g.expire();g.act('discard',1,{id:g.h.players[1].hand[0]});g.expire();
 for(let i=0;i<3;i++){g.act('draw');g.act('discard',g.h.turn,{id:g.h.lastDraw.id});g.expire();}
 g.act('draw');assert.equal(face(g.h.lastDraw.id),'wan-5');g.act('added-kong',1,{id:g.h.lastDraw.id,meldIndex:0});g.claim(2,'mahjong');g.expire();
 const r=g.s.history[0];assert.equal(r.result.mode,'rob');assert.equal(r.result.payer,1);assert.ok(r.explanation.awards.some(a=>a.id==='robbing-added-kong'));assert.deepEqual(r.result.deltas,[0,-r.result.score.points,r.result.score.points,0]);assert.equal(g.s.history.length,1);
});
test('complete actual match: draw, dealer retention, negative balances, all four rounds and tied placement',()=>{
 const hands={};for(let i=0;i<4;i++)hands[i]=trad.slice(2*i,2*i+2);
 const walls=[fixture(hands)];for(let i=0;i<14;i++)walls.push(fixture({0:trad},{},0));
 for(let i=0;i<16;i++){const dealer=i%4;walls.push(fixture({[(dealer+1)%4]:trad},{},dealer));}
 const g=scenario('full-match',walls);let n=0;
 while(g.s.phase==='playing'){assert.ok(++n<400);if(g.h.phase==='discard')g.act('discard',g.h.turn,{id:g.h.players[g.h.turn].hand[0]});else if(g.h.phase==='claims')g.expire();else if(g.h.phase==='draw')g.act('draw');else assert.fail(g.h.phase);}
 assert.equal(g.s.history[0].result.mode,'draw');assert.deepEqual(g.s.points,points);assert.equal(g.s.rotations,0);assert.equal(g.s.dealer,0);
 for(let i=0;i<14;i++){const old=g.s.handNumber;g.next();assert.equal(g.s.handNumber,old+1);assert.equal(g.s.rotations,0);assert.equal(g.s.dealer,0);assert.equal(g.s.roundWind,'east');assert.equal(g.s.history.at(-1).result.mode,'flowers');g.rejectNext(old);}
 assert.ok(g.s.points[1]<0);assert.equal(g.s.phase,'between-hands');
 for(let i=0;i<16;i++){g.next();assert.equal(g.s.rotations,i+1);assert.equal(g.s.dealer,(i+1)%4);assert.equal(g.s.history.at(-1).roundWind,['east','south','west','north'][Math.floor(i/4)]);}
 assert.equal(g.s.phase,'complete');assert.equal(g.s.roundWind,null);assert.equal(g.s.history.length,31);assert.deepEqual(g.s.points,[105640,-1880,-1880,-1880]);assert.deepEqual(g.s.placements.map(p=>p.place),[1,2,2,2]);g.rejectNext();g.reject({type:'mahjong',seat:0,rev:g.h.rev});
});
test('secure constructor starts an authoritative four-seat match',()=>{
 const m=newSecureMatch(),s=m.snapshot();check(s);assert.equal(s.initialDealer,s.hand.dealer);assert.equal(s.handNumber,1);assert.equal(s.hand.wall.length,148);
});
test.after(()=>{if(process.env.MJ38_MATCH_TRACE)writeFileSync(process.env.MJ38_MATCH_TRACE,JSON.stringify(traces));if(process.env.MJ38_PAYMENT_TRACE)writeFileSync(process.env.MJ38_PAYMENT_TRACE,JSON.stringify(payments));});
