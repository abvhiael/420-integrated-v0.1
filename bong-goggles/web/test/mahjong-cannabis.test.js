import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {INVENTORY,CANNABIS,FLOWERS,SEASONS,tile,seededWall} from '../core/mahjong-wall.js';
import {handFromFixtureWall,applyHandCommand,expireClaimWindow,validateHandState,cannabisCollection,validateCannabisTransition} from '../core/mahjong-hand.js';
import {scoreHand} from '../core/mahjong-score.js';
const all=INVENTORY.map(t=>t.id),face=id=>tile(id).face,ids=CANNABIS.map(f=>f+'#1'),points=[25000,25000,25000,25000],traces=[];
const cp=x=>JSON.parse(JSON.stringify(x));
const runs=s=>Array.from({length:9},(_,i)=>s+'-'+(i+1));
function fixture(hands={},pins={}){
 const w=Array(148).fill(null),used=new Set();
 function put(i,f){assert.equal(w[i],null);const id=all.find(x=>face(x)===f&&!used.has(x));assert.ok(id,'fixture unavailable '+f);w[i]=id;used.add(id);}
 for(const [i,f] of Object.entries(pins))put(+i,f);
 for(const [seat,fs] of Object.entries(hands)){const k=+seat,positions=[...Array.from({length:3},(_,b)=>Array.from({length:4},(_,j)=>b*16+k*4+j)).flat(),48+k,...(k===0?[52]:[])];assert.ok(fs.length<=positions.length);fs.forEach((f,i)=>put(positions[i],f));}
 const fill=seededWall(19283).filter(id=>!tile(id).bonus&&!used.has(id));
 for(let i=0;i<53;i++)if(w[i]===null){const id=fill.shift();assert.ok(id);w[i]=id;used.add(id);}
 const rest=seededWall(1189).filter(id=>!used.has(id)),rear=rest.filter(id=>!tile(id).bonus);
 for(let i=147;i>=132;i--)if(w[i]===null&&rear.length){const id=rear.pop();w[i]=id;used.add(id);}
 const rem=rest.filter(id=>!used.has(id));for(let i=0;i<148;i++)if(w[i]===null)w[i]=rem.shift();
 return w;
}
function assertZones(s){
 assert.ok(validateHandState(s));const owned=new Set();
 for(let seat=0;seat<4;seat++){const p=s.players[seat],collection=cannabisCollection(s,seat);assert.deepEqual(collection,p.bonuses.filter(x=>ids.includes(x)));for(const id of collection){assert.ok(!owned.has(id));owned.add(id);}assert.ok(p.hand.every(x=>!ids.includes(x)));assert.ok(p.melds.every(m=>m.ids.every(x=>!ids.includes(x))));}
 assert.ok(s.discards.every(d=>!ids.includes(d.id)));if(s.window)assert.ok(!ids.includes(s.window.id));
}
function scenario(name,wall){
 let s=handFromFixtureWall(wall,0);assertZones(s);const tr={name,wall,dealer:0,round:'east',points,initial:s,steps:[]};traces.push(tr);
 return {get s(){return s;},act(type,seat=s.turn,extra={}){const cmd={type,seat,rev:s.rev,...extra},before=JSON.stringify(s),n=applyHandCommand(s,cmd);assert.equal(JSON.stringify(s),before);assertZones(n);assert.ok(validateCannabisTransition(s,n));tr.steps.push({cmd,state:n});s=n;return n;},reject(cmd){const before=JSON.stringify(s);assert.throws(()=>applyHandCommand(s,cmd));assert.equal(JSON.stringify(s),before);tr.steps.push({cmd,reject:true});},expire(){const token=s.window.token,n=expireClaimWindow(s,token);assertZones(n);assert.ok(validateCannabisTransition(s,n));tr.steps.push({expire:token,state:n});s=n;return n;},discard(){return this.act('discard',s.turn,{id:s.players[s.turn].hand[0]});}};
}
test('exactly four unique physical cannabis tiles and registered assets',()=>{
 assert.deepEqual(CANNABIS,['special-leaf','special-bong','special-jar','special-bud']);assert.equal(INVENTORY.length,148);
 const spec=JSON.parse(readFileSync(new URL('../../../docs/games/classics/mahjong/hong-kong-mahjong-bonggoggles-v1.json',import.meta.url),'utf8'));
 assert.deepEqual(CANNABIS,spec.tiles.cannabis);assert.equal(spec.tiles.bonusCopies,1);
 const art=readFileSync(new URL('../core/mahjong-art.json',import.meta.url),'utf8');
 for(const f of CANNABIS){const a=INVENTORY.filter(t=>t.face===f);assert.equal(a.length,1);assert.ok(a[0].bonus);assert.ok(art.includes('"tile-'+f+'.png"'));}
});
test('initial deal exposes all four cannabis tiles, draws replacements and does not win by bonuses alone',()=>{
 const h=['wan-1','wan-4','wan-7','bamboo-1','bamboo-4','bamboo-7','circle-1','circle-4','circle-7','wind-east'];
 const g=scenario('four-in-deal',fixture({0:[...CANNABIS,...h]},{147:'wind-south',146:'wind-west',145:'wind-north',144:'dragon-red'}));
 assert.deepEqual(cannabisCollection(g.s,0),ids);assert.equal(g.s.players[0].hand.length,14);assert.equal(g.s.tail,144);assert.equal(g.s.phase,'discard');
 g.reject({type:'mahjong',seat:0,rev:g.s.rev});for(const id of ids)g.reject({type:'discard',seat:0,rev:g.s.rev,id});
 g.reject({type:'concealed-kong',seat:0,rev:g.s.rev,ids});g.reject({type:'added-kong',seat:0,rev:g.s.rev,id:ids[0],meldIndex:0});
 const copy=cannabisCollection(g.s,0);copy.pop();assert.equal(cannabisCollection(g.s,0).length,4);
 const moved=cp(g.s);moved.players[0].bonuses.shift();moved.players[1].bonuses.push(ids[0]);assert.ok(validateHandState(moved));assert.throws(()=>validateCannabisTransition(g.s,moved));
 g.discard();assert.ok(g.s.window.choices.slice(1).flat().every(o=>o.ids.every(id=>!ids.includes(id))));g.reject({type:'claim',seat:1,window:g.s.window.token,choice:999,ids});g.expire();g.reject({type:'discard',seat:1,rev:g.s.rev,id:ids[0]});
});
test('new hand resets cannabis ownership instead of carrying the previous collection',()=>{
 const g=scenario('new-hand-reset',fixture({1:['special-leaf']},{147:'wind-east'}));assert.deepEqual(cannabisCollection(g.s,1),[ids[0]]);assert.deepEqual(cannabisCollection(g.s,0),[]);assert.equal(g.s.players.flatMap(p=>p.bonuses).filter(x=>ids.includes(x)).length,1);
 const clean=scenario('new-hand-empty',fixture());for(let i=0;i<4;i++)assert.deepEqual(cannabisCollection(clean.s,i),[]);
});
test('live draw chains all cannabis replacements into the drawing seat and scores each once',()=>{
 const ready=['wan-1','wan-2','wan-3','bamboo-1','bamboo-2','bamboo-3','circle-1','circle-2','circle-3','dragon-red','dragon-red','dragon-red','wind-east'];
 const g=scenario('live-four-chain',fixture({1:ready},{53:CANNABIS[0],147:CANNABIS[1],146:CANNABIS[2],145:CANNABIS[3],144:'wind-east'}));
 g.discard();g.expire();const head=g.s.head,tail=g.s.tail;g.act('draw');
 assert.equal(g.s.head,head+1);assert.equal(g.s.tail,tail-4);assert.deepEqual(cannabisCollection(g.s,1),ids);assert.equal(g.s.lastDraw.source,'replacement');assert.equal(face(g.s.lastDraw.id),'wind-east');assert.equal(g.s.phase,'discard');
 g.act('mahjong');assert.equal(g.s.result.score.faan,8);assert.equal(g.s.result.score.awards.filter(a=>a==='cannabis-bonus').length,4);assert.equal(g.s.winner,1);assert.equal(g.s.points.reduce((a,b)=>a+b),100000);
});
test('kong replacement cannabis chain breaks kong scoring and cannot transfer',()=>{
 const g=scenario('kong-four-chain',fixture({0:[...Array(4).fill('dragon-red'),...runs('bamboo'),'wind-east']},{147:CANNABIS[0],146:CANNABIS[1],145:CANNABIS[2],144:CANNABIS[3],143:'wind-east'}));
 const head=g.s.head,tail=g.s.tail;g.act('concealed-kong',0,{ids:g.s.players[0].hand.filter(x=>face(x)==='dragon-red')});
 assert.equal(g.s.head,head);assert.equal(g.s.tail,tail-5);assert.deepEqual(cannabisCollection(g.s,0),ids);assert.equal(g.s.kongChain,0);
 g.act('mahjong');assert.ok(!g.s.result.score.awards.includes('kong-replacement'));assert.ok(!g.s.result.score.awards.includes('double-kong'));assert.equal(g.s.result.score.awards.filter(a=>a==='cannabis-bonus').length,4);
});
test('exhausted replacement chain retains all cannabis and settles draw without automatic Mahjong',()=>{
 const trad=[...FLOWERS,...SEASONS],hands={};for(let i=0;i<4;i++)hands[i]=trad.slice(2*i,2*i+2);
 const g=scenario('exhausted-cannabis-chain',fixture(hands,{136:CANNABIS[0],137:CANNABIS[1],138:CANNABIS[2],139:CANNABIS[3]}));assert.equal(g.s.tail,140);
 let n=0;while(g.s.phase!=='terminal'){assert.ok(++n<300);if(g.s.phase==='discard')g.discard();else if(g.s.phase==='claims')g.expire();else if(g.s.phase==='draw')g.act('draw');else assert.fail(g.s.phase);}
 assert.equal(g.s.result.mode,'draw');assert.equal(g.s.head,g.s.tail);assert.deepEqual(g.s.points,points);assert.equal(g.s.players.flatMap(p=>p.bonuses).filter(x=>ids.includes(x)).length,4);
 assert.ok(g.s.players.some((_,i)=>cannabisCollection(g.s,i).length===4));
});
test('ordinary faan progression, no structural use and fixed Green Goddess exclusions',()=>{
 const hand=['wan-1','wan-2','wan-3','bamboo-1','bamboo-2','bamboo-3','circle-1','circle-2','circle-3','dragon-red','dragon-red','dragon-red','wind-east','wind-east'].map((f,i,a)=>f+'#'+(a.slice(0,i+1).filter(x=>x===f).length));
 const ctx={hand,winningId:hand.at(-1),mode:'discard',seatWind:'east',roundWind:'east'};
 for(let n=0;n<=4;n++){const sc=scoreHand({...ctx,bonuses:ids.slice(0,n)});assert.equal(sc.faan,3+n);assert.equal(sc.awards.filter(x=>x==='cannabis-bonus').length,n);}
 assert.throws(()=>scoreHand({...ctx,hand:[...hand.slice(0,-1),ids[0]],bonuses:[]}));assert.throws(()=>scoreHand({...ctx,bonuses:[ids[0],ids[0]]}));
 const b=['bamboo-1','bamboo-2','bamboo-3','bamboo-4','bamboo-5','bamboo-6','bamboo-7','bamboo-8','bamboo-9','bamboo-4','bamboo-5','bamboo-6','bamboo-8','bamboo-8'].map((f,i,a)=>f+'#'+(a.slice(0,i+1).filter(x=>x===f).length));
 const sc=scoreHand({...ctx,hand:b,winningId:b.at(-1),bonuses:ids});assert.equal(sc.faan,13);assert.deepEqual(sc.awards,['green-goddess']);
});
test.after(()=>{if(process.env.MJ36_TRACE)writeFileSync(process.env.MJ36_TRACE,JSON.stringify(traces));});
