import test from 'node:test';
import assert from 'node:assert/strict';
import {writeFileSync} from 'node:fs';
import {INVENTORY,seededWall,tile} from '../core/mahjong-wall.js';
import {handFromFixtureWall,newSeededHand,newSecureHand,applyHandCommand,expireClaimWindow,validateHandState} from '../core/mahjong-hand.js';
import {scoreHand,settleWin} from '../core/mahjong-score.js';
const traces=[];
const face=id=>tile(id).face,allIds=INVENTORY.map(t=>t.id);
const regular=INVENTORY.filter(t=>!t.bonus).map(t=>t.id);
const runs=(s)=>Array.from({length:9},(_,i)=>s+'-'+(i+1));
const initialPoints=[25000,25000,25000,25000];
function fixture(hands={},pins={},dealer=0){
 const w=Array(148).fill(null),used=new Set();
 function put(i,f){assert.equal(w[i],null);let id=allIds.includes(f)?f:allIds.find(x=>face(x)===f&&!used.has(x));assert.ok(id&&!used.has(id),'fixture tile unavailable '+f);w[i]=id;used.add(id);}
 for(const [i,f] of Object.entries(pins))put(+i,f);
 for(const [seat,fs] of Object.entries(hands)){const k=(+seat-dealer+4)%4,positions=[...Array.from({length:3},(_,b)=>Array.from({length:4},(_,j)=>b*16+k*4+j)).flat(),48+k,...(k===0?[52]:[])];assert.ok(fs.length<=positions.length);fs.forEach((f,i)=>put(positions[i],f));}
 const fill=seededWall(91823).filter(id=>!tile(id).bonus&&!used.has(id));
 for(let i=0;i<53;i++)if(w[i]===null){let id=fill.shift();assert.ok(id);w[i]=id;used.add(id);}
 const rest=[...regular,...INVENTORY.filter(t=>t.bonus).map(t=>t.id)].filter(id=>!used.has(id));
 for(let i=0;i<148;i++)if(w[i]===null)w[i]=rest.shift();
 return w;
}
function scenario(name,wall,dealer=0){
 let s=handFromFixtureWall(wall,dealer);const trace={name,wall,dealer,round:'east',points:initialPoints,initial:s,steps:[]};traces.push(trace);
 return {
 get s(){return s;},
 act(type,seat=s.turn,extra={}){const cmd={type,seat,rev:s.rev,...extra};const before=JSON.stringify(s);const n=applyHandCommand(s,cmd);assert.equal(JSON.stringify(s),before);assert.ok(validateHandState(n));trace.steps.push({cmd,state:n});s=n;return n;},
 reject(cmd){const before=JSON.stringify(s);assert.throws(()=>applyHandCommand(s,cmd));assert.equal(JSON.stringify(s),before);trace.steps.push({cmd,reject:true});},
 expire(token=s.window.token){const before=JSON.stringify(s);const n=expireClaimWindow(s,token);assert.equal(JSON.stringify(s),before);trace.steps.push({expire:token,state:n});s=n;return n;},
 rejectExpiry(token){assert.throws(()=>expireClaimWindow(s,token));trace.steps.push({expire:token,reject:true});},
 choice(seat,kind){return s.window.choices[seat].findIndex(o=>o.kind===kind);},
 claim(seat,kind){const choice=this.choice(seat,kind);assert.ok(choice>=0,'missing '+kind+' for '+seat);return this.act('claim',seat,{window:s.window.token,choice});},
 discard(f){const id=s.players[s.turn].hand.find(id=>face(id)===f);assert.ok(id,'missing discard '+f);return this.act('discard',s.turn,{id});},
 draw(){return this.act('draw');}
 };
}
function pass(g){g.expire();}
function normalDrawAndReturn(g){g.draw();g.act('discard',g.s.turn,{id:g.s.lastDraw.id});pass(g);}
const wait=(s)=>[...runs(s),s+'-1',s+'-2',s+'-3','wind-east'];
test('claim window, chow eligibility, priority, stale and duplicate claims, called discard',()=>{
 const g=scenario('pung-beats-chow',fixture({0:['wan-1'],1:['wan-2','wan-3'],2:['wan-1','wan-1','wan-2','wan-3']}));
 g.discard('wan-1');const token=g.s.window.token;
 assert.ok(g.choice(1,'chow')>=0);assert.equal(g.choice(2,'chow'),-1);assert.ok(g.choice(2,'pung')>=0);
 g.reject({type:'claim',seat:1,window:token-1,choice:0});
 g.claim(1,'chow');g.reject({type:'claim',seat:1,window:token,choice:0});
 g.claim(2,'pung');g.claim(3,'pass');assert.equal(g.s.turn,2);assert.equal(g.s.phase,'called-discard');assert.equal(g.s.players[2].melds[0].kind,'pung');assert.equal(g.s.discards[0].claimedBy,2);
 g.reject({type:'draw',seat:2,rev:g.s.rev});g.reject({type:'mahjong',seat:2,rev:g.s.rev});g.rejectExpiry(token);
 g.act('discard',2,{id:g.s.players[2].hand[0]});g.reject({type:'claim',seat:1,window:token,choice:0});pass(g);assert.equal(g.s.turn,3);assert.equal(g.s.phase,'draw');
});
test('chow moves ownership and requires caller to discard',()=>{
 const g=scenario('chow',fixture({0:['bamboo-5'],1:['bamboo-4','bamboo-6']}));g.discard('bamboo-5');g.claim(1,'chow');pass(g);assert.equal(g.s.turn,1);assert.equal(g.s.phase,'called-discard');assert.equal(g.s.players[1].melds[0].kind,'chow');assert.equal(g.s.players[1].hand.length,11);
});
test('exposed kong takes rear tile and resumes caller turn',()=>{
 const g=scenario('exposed-kong',fixture({0:['dragon-red'],2:['dragon-red','dragon-red','dragon-red']},{147:'circle-9'}));g.discard('dragon-red');const head=g.s.head,tail=g.s.tail;g.claim(2,'exposed-kong');pass(g);assert.equal(g.s.phase,'discard');assert.equal(g.s.turn,2);assert.equal(g.s.tail,tail-1);assert.equal(g.s.head,head);assert.equal(g.s.players[2].melds[0].kind,'exposed-kong');assert.equal(face(g.s.lastDraw.id),'circle-9');assert.equal(g.s.kongChain,1);
});
test('concealed kong replacement win and settlement',()=>{
 const g=scenario('concealed-kong-win',fixture({0:[...Array(4).fill('dragon-red'),...runs('bamboo'),'wind-east']},{147:'wind-east'}));
 const ids=g.s.players[0].hand.filter(x=>face(x)==='dragon-red');g.reject({type:'concealed-kong',seat:0,rev:g.s.rev,ids:[ids[0],ids[0],ids[1],ids[2]]});
 g.act('concealed-kong',0,{ids});assert.equal(g.s.players[0].melds[0].kind,'concealed-kong');assert.equal(g.s.kongChain,1);g.act('mahjong');assert.equal(g.s.result.mode,'self');assert.ok(g.s.result.score.awards.includes('kong-replacement'));assert.equal(g.s.points.reduce((a,b)=>a+b),100000);g.reject({type:'discard',seat:0,rev:g.s.rev,id:g.s.players[0].hand[0]});
});
test('consecutive kongs and replacement bonuses',()=>{
 const g=scenario('double-kong',fixture({0:[...Array(4).fill('dragon-red'),...Array(4).fill('dragon-green'),...runs('bamboo').slice(0,6)]},{147:'wind-east',146:'wind-east'}));
 for(const f of ['dragon-red','dragon-green'])g.act('concealed-kong',0,{ids:g.s.players[0].hand.filter(x=>face(x)===f)});
 assert.equal(g.s.kongChain,2);g.act('mahjong');assert.ok(g.s.result.score.awards.includes('double-kong'));assert.ok(!g.s.result.score.awards.includes('kong-replacement'));
 const b=scenario('kong-bonus-break',fixture({0:[...Array(4).fill('dragon-red'),...runs('bamboo'),'wind-east']},{147:'special-bong',146:'special-leaf',145:'wind-east'}));b.act('concealed-kong',0,{ids:b.s.players[0].hand.filter(x=>face(x)==='dragon-red')});assert.equal(b.s.kongChain,0);assert.equal(b.s.players[0].bonuses.length,2);b.act('mahjong');assert.ok(!b.s.result.score.awards.includes('kong-replacement'));
});
function added(name,rob){
 const g=scenario(name,fixture({0:['wan-5'],1:['wan-5','wan-5'],2:[...runs('bamboo'),'wan-4','wan-6','wind-east','wind-east']},{53:'circle-7',54:'circle-8',55:'circle-9',56:'wan-5',147:'dragon-white'}));
 g.discard('wan-5');assert.ok(g.choice(2,'mahjong')>=0);g.claim(1,'pung');pass(g);assert.ok(g.s.players[2].passed.includes('wan-5'));
 g.act('discard',1,{id:g.s.players[1].hand[0]});pass(g);
 for(let i=0;i<3;i++)normalDrawAndReturn(g);assert.equal(g.s.turn,1);g.draw();assert.ok(!g.s.players[2].passed.includes('wan-5'));const id=g.s.lastDraw.id;assert.equal(face(id),'wan-5');
 g.act('added-kong',1,{id,meldIndex:0});assert.equal(g.s.phase,'rob-claims');assert.equal(g.s.players[1].melds[0].kind,'pung');assert.ok(g.s.players[1].hand.includes(id));assert.ok(g.choice(2,'mahjong')>=0);
 for(let i=0;i<4;i++)if(i!==1)assert.ok(g.s.window.choices[i].every(x=>['pass','mahjong'].includes(x.kind)));
 if(rob){g.claim(2,'mahjong');pass(g);assert.equal(g.s.result.mode,'rob');assert.equal(g.s.winner,2);assert.equal(g.s.result.payer,1);assert.equal(g.s.players[1].melds[0].kind,'pung');assert.ok(!g.s.players[1].hand.includes(id));assert.ok(g.s.players[2].hand.includes(id));assert.ok(g.s.result.score.awards.includes('robbing-added-kong'));}
 else{const tail=g.s.tail;pass(g);assert.equal(g.s.players[1].melds[0].kind,'added-kong');assert.equal(g.s.players[1].melds[0].ids.length,4);assert.equal(g.s.tail,tail-1);assert.equal(g.s.phase,'discard');assert.equal(g.s.turn,1);}
}
test('added kong commits only after robbery window passes',()=>added('added-kong',false));
test('rob added kong retains pung and transfers offered tile exactly once',()=>added('rob-kong',true));
test('self-draw opening and deterministic simultaneous discard wins',()=>{
 const h=scenario('heavenly',fixture({0:[...runs('bamboo'),...runs('bamboo').slice(0,3),'wind-east','wind-east']}));h.act('mahjong');assert.equal(h.s.result.score.faan,13);assert.ok(h.s.result.score.matchedLimits.includes('heavenly-hand'));assert.deepEqual(h.s.result.deltas,[5760,-1920,-1920,-1920]);
 const w=fixture({0:['wind-east'],1:wait('bamboo'),2:wait('circle')});
 for(const order of [[2,1],[1,2]]){const g=scenario('simultaneous-'+order.join('-'),w);g.discard('wind-east');for(const seat of order)g.claim(seat,'mahjong');pass(g);assert.equal(g.s.winner,1);assert.equal(g.s.result.payer,0);assert.equal(g.s.result.score.faan,13);assert.deepEqual(g.s.result.deltas,[-3840,3840,0,0]);}
});
test('declined Mahjong same face is blocked until own wall draw',()=>{
 const g=scenario('declined-win',fixture({0:['wan-5'],2:[...runs('bamboo'),'wan-4','wan-6','wind-east','wind-east']},{53:'wan-5',54:'circle-7'}));g.discard('wan-5');assert.ok(g.choice(2,'mahjong')>=0);pass(g);g.draw();g.act('discard',1,{id:g.s.lastDraw.id});assert.equal(g.choice(2,'mahjong'),-1);pass(g);g.draw();assert.deepEqual(g.s.players[2].passed,[]);
});
test('ordinary and replacement exhaustion, terminal actions rejected',()=>{
 for(const seed of [0,1,42]){const w=seededWall(seed);const g=scenario('traverse-'+seed,w);let n=0;while(g.s.phase!=='terminal'){assert.ok(++n<400);if(g.s.phase==='discard')g.act('discard',g.s.turn,{id:g.s.players[g.s.turn].hand[0]});else if(g.s.phase==='claims')pass(g);else g.draw();}assert.ok(validateHandState(g.s));if(g.s.result.mode==='draw')assert.equal(g.s.head,g.s.tail);g.reject({type:'draw',seat:g.s.turn,rev:g.s.rev});}
});
test('secure constructor, forged ownership and stale turn commands',()=>{
 assert.ok(validateHandState(newSecureHand()));let s=newSeededHand(42);if(s.phase==='terminal')return;assert.throws(()=>applyHandCommand(s,{type:'discard',seat:(s.turn+1)%4,rev:s.rev,id:s.players[s.turn].hand[0]}));assert.throws(()=>applyHandCommand(s,{type:'discard',seat:s.turn,rev:s.rev+1,id:s.players[s.turn].hand[0]}));
 for(const edit of [x=>x.players[0].hand.push(x.wall[x.head]),x=>x.players[0].hand[0]=x.players[0].hand[1],x=>x.points[0]++,x=>x.players[0].melds.push({kind:'pung',ids:['fake','fake','fake'],from:null,discardIndex:null})]){const n=structuredClone(s);edit(n);assert.throws(()=>validateHandState(n));}
});
test('frozen minimum and virtual settlement bounds',()=>{
 const ids=['wan-1#1','wan-2#1','wan-3#1','bamboo-1#1','bamboo-2#1','bamboo-3#1','circle-1#1','circle-2#1','circle-3#1','wind-east#1','wind-east#2'];
 const melds=[{kind:'chow',ids:['wan-4#1','wan-5#1','wan-6#1']}],ctx={hand:ids,melds,bonuses:['flower-orchid#1'],winningId:'wind-east#2',mode:'discard',seatWind:'east',roundWind:'east'};
 assert.equal(scoreHand(ctx),null);const sc=scoreHand({...ctx,bonuses:['flower-orchid#1','special-leaf#1','special-bong#1']});assert.equal(sc.faan,3);assert.deepEqual(settleWin(sc,2,0),[-80,0,80,0]);assert.throws(()=>settleWin(sc,2,2));
});
test('Mahjong defeats simultaneous pung and chow',()=>{
 const g=scenario('mahjong-priority',fixture({0:['wan-5'],1:['wan-4','wan-6'],2:['wan-5','wan-5'],3:[...runs('bamboo'),'wan-4','wan-6','wind-east','wind-east']}));
 g.discard('wan-5');g.claim(1,'chow');g.claim(2,'pung');g.claim(3,'mahjong');assert.equal(g.s.winner,3);assert.equal(g.s.result.mode,'discard');assert.equal(g.s.discards[0].claimedBy,3);assert.equal(g.s.players[1].melds.length,0);assert.equal(g.s.players[2].melds.length,0);
});
test.after(()=>{if(process.env.MJ33_TRACE)writeFileSync(process.env.MJ33_TRACE,JSON.stringify(traces));});
