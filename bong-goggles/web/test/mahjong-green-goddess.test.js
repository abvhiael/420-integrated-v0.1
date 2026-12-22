import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {INVENTORY,CANNABIS,FLOWERS,SEASONS,tile,seededWall} from '../core/mahjong-wall.js';
import {scoreHand,recognizeSpecialHands,settleWin} from '../core/mahjong-score.js';
import {handFromFixtureWall,applyHandCommand,expireClaimWindow,validateHandState,cannabisCollection} from '../core/mahjong-hand.js';
const label='green-goddess',bonus=CANNABIS.map(f=>f+'#1'),trad=[...FLOWERS,...SEASONS].map(f=>f+'#1');
const b=(...r)=>r.map(n=>'bamboo-'+n),std=b(1,2,3,4,5,6,7,8,9,4,5,6,8,8),ready=std.slice(0,13);
const trace=[],transitions=[],points=[25000,25000,25000,25000],face=id=>tile(id).face;
function context(h=std,declared=[],extra={}){
 const count=new Map(),id=f=>{const n=(count.get(f)||0)+1;assert.ok(n<=4);count.set(f,n);return f+'#'+n;};
 const melds=declared.map(([kind,fs])=>({kind,ids:fs.map(id)})),hand=h.map(id);
 return {hand,melds,bonuses:bonus.slice(),winningId:hand.at(-1),mode:'discard',seatWind:'south',roundWind:'east',opening:false,earthly:false,last:false,kongChain:0,...extra};
}
function check(name,ctx,qualifies,primary=null,extraLimits=[],invalid=false){
 let result;
 if(invalid){assert.throws(()=>recognizeSpecialHands(ctx));result={score:null,matchedSpecialHands:[]};}
 else {result=recognizeSpecialHands(ctx);assert.deepEqual(result.score,scoreHand(ctx));}
 const {score,matchedSpecialHands}=result;
 assert.equal(matchedSpecialHands.includes(label),qualifies,name);assert.equal(score?.matchedLimits.includes(label)??false,qualifies,name);
 if(qualifies){assert.equal(score.faan,13);assert.equal(score.points,3840);assert.deepEqual(score.awards,[primary||label]);for(const l of extraLimits)assert.ok(score.matchedLimits.includes(l));assert.equal(new Set(score.matchedLimits).size,score.matchedLimits.length);assert.deepEqual(JSON.parse(JSON.stringify(score)).matchedLimits,score.matchedLimits);
  const self=ctx.mode==='self';assert.deepEqual(settleWin(score,1,self?null:0),self?[-1920,5760,-1920,-1920]:[-3840,3840,0,0]);
 }
 trace.push({name,ctx,qualifies,primary:primary||label,extraLimits,invalid,result});
}
test('frozen Green Goddess, exact fixed limit and approved Bamboo/cannabis artwork',()=>{
 const spec=JSON.parse(readFileSync(new URL('../../../docs/games/classics/mahjong/hong-kong-mahjong-bonggoggles-v1.json',import.meta.url),'utf8'));
 assert.equal(spec.specialHands.find(x=>x.id===label).faan,13);assert.equal(spec.scoring.pointsByFaan[13],3840);
 const art=JSON.parse(readFileSync(new URL('../core/mahjong-art.json',import.meta.url),'utf8'));
 for(const f of [...b(1,2,3,4,5,6,7,8,9),...CANNABIS])assert.ok(Object.keys(art.assets).some(p=>p.split('/').at(-1)==='tile-'+f+'.png'),f);
});
test('all cannabis subsets require all four distinct bonuses',()=>{
 for(let mask=0;mask<16;mask++)check('cannabis-mask-'+mask,context(std,[],{bonuses:bonus.filter((_,i)=>mask&(1<<i))}),mask===15);
});
test('all 256 traditional bonus subsets respect immediate Great Flowers precedence',()=>{
 for(let mask=0;mask<256;mask++){const bonuses=[...bonus,...trad.filter((_,i)=>mask&(1<<i))];check('traditional-mask-'+mask,context(std,[],{bonuses}),mask!==255);}
 check('great-flowers-terminal',context(std,[],{bonuses:[...bonus,...trad],mode:'flowers'}),false);
});
test('every legal declaration kind, open and closed, both permitted win modes',()=>{
 const variants=[
 ['closed',std,[]],
 ['chow',std.slice(3),[['chow',std.slice(0,3)]]],
 ['pung',b(3,4,5,4,5,6,7,8,9,8,8),[['pung',b(2,2,2)]]],
 ...['concealed-kong','exposed-kong','added-kong'].map(kind=>[kind,b(3,4,5,4,5,6,7,8,9,8,8),[[kind,b(2,2,2,2)]]]),
 ['seven-pairs',b(1,1,2,2,3,3,4,4,5,5,6,6,7,7),[]],
 ['all-pungs',b(1,1,1,3,3,3,5,5,5,7,7,7,9,9),[]]
 ];
 for(const [n,h,m] of variants)for(const mode of ['self','discard'])check(n+'-'+mode,context(h,m,{mode}),true);
});
test('reject non-Bamboo concealed and declared tiles, invalid shapes, forged bonuses and unsupported events',()=>{
 for(const f of ['wan-1','circle-1','wind-east','dragon-green']){
  check('foreign-pair-'+f,context([...std.slice(0,-2),f,f]),false);
  check('foreign-meld-'+f,context(std.slice(3),[['pung',[f,f,f]]]),false);
 }
 check('no-winning-shape',context(b(1,1,1,1,2,2,2,2,5,5,5,5,8,9)),false);
 check('bonus-only',context([],[],{winningId:null}),false);
 check('rob-is-not-frozen-discard',context(std,[],{mode:'rob'}),false);
 check('missing-winning-tile',context(std,[],{winningId:'bamboo-9#4'}),false);
 check('duplicate-bonus',context(std,[],{bonuses:[...bonus.slice(0,3),bonus[0]]}),false,null,[],true);
 check('duplicate-ordinary',context(std,[],{hand:Array(14).fill('bamboo-1#1'),winningId:'bamboo-1#1'}),false,null,[],true);
 check('bonus-in-hand',context(std,[],{hand:[...context().hand.slice(0,-1),bonus[0]],winningId:bonus[0]}),false,null,[],true);
});
test('overlapping limits retain Green Goddess identity without double settlement',()=>{
 check('heavenly-overlap',context(std,[],{mode:'self',seatWind:'east',opening:true}),true,label,['heavenly-hand']);
 check('earthly-overlap',context(std,[],{earthly:true}),true,'earthly-hand',[label]);
 const k=[1,3,5,7].map(n=>['concealed-kong',b(n,n,n,n)]);
 check('four-kongs-overlap',context(b(9,9),k,{mode:'self',kongChain:2,last:true}),true,'four-kongs',[label]);
 const gate=context(b(1,1,1,2,3,4,5,6,7,8,9,9,9,5),[],{mode:'self'});
 check('nine-gates-overlap',gate,true);
 check('capped-ordinary-overlap',context(b(1,1,1,3,3,3,5,5,5,7,7,7,9,9),[],{mode:'self',last:true}),true);
});
const all=INVENTORY.map(t=>t.id);
function fixture(hands={},pins={}){
 const w=Array(148).fill(null),used=new Set();
 function put(i,f){assert.equal(w[i],null);const id=all.find(x=>face(x)===f&&!used.has(x));assert.ok(id,'fixture unavailable '+f);w[i]=id;used.add(id);}
 for(const [i,f] of Object.entries(pins))put(+i,f);
 for(const [seat,fs] of Object.entries(hands)){const k=+seat,positions=[...Array.from({length:3},(_,i)=>Array.from({length:4},(_,j)=>i*16+k*4+j)).flat(),48+k,...(k===0?[52]:[])];assert.ok(fs.length<=positions.length);fs.forEach((f,i)=>put(positions[i],f));}
 const fill=seededWall(19283).filter(id=>!tile(id).bonus&&!used.has(id));
 for(let i=0;i<53;i++)if(w[i]===null){const id=fill.shift();assert.ok(id);w[i]=id;used.add(id);}
 const rest=seededWall(1189).filter(id=>!used.has(id)),rear=rest.filter(id=>!tile(id).bonus);
 for(let i=147;i>=132;i--)if(w[i]===null&&rear.length){const id=rear.pop();w[i]=id;used.add(id);}
 const rem=rest.filter(id=>!used.has(id));for(let i=0;i<148;i++)if(w[i]===null)w[i]=rem.shift();
 return w;
}
function scenario(name,w){
 let s=handFromFixtureWall(w,0);const tr={name,wall:w,dealer:0,round:'east',points,initial:s,steps:[]};transitions.push(tr);
 return {get s(){return s;},act(type,seat=s.turn,extra={}){const cmd={type,seat,rev:s.rev,...extra},n=applyHandCommand(s,cmd);assert.ok(validateHandState(n));tr.steps.push({cmd,state:n});s=n;return n;},expire(){const token=s.window.token,n=expireClaimWindow(s,token);tr.steps.push({expire:token,state:n});s=n;return n;},discard(f){const id=s.players[s.turn].hand.find(id=>face(id)===f);assert.ok(id,f);return this.act('discard',s.turn,{id});},claim(seat,kind){const choice=s.window.choices[seat].findIndex(o=>o.kind===kind);assert.ok(choice>=0,kind);this.act('claim',seat,{window:s.window.token,choice});this.expire();}};
}
function rear(h){return Object.fromEntries(h.map((f,i)=>[147-i,f]));}
function terminal(g,seat,mode,award=label){
 const s=g.s;assert.equal(s.phase,'terminal');assert.equal(s.winner,seat);assert.equal(s.result.mode,mode);assert.equal(s.result.score.faan,13);assert.equal(s.result.score.points,3840);assert.deepEqual(s.result.score.awards,[award]);assert.ok(s.result.score.matchedLimits.includes(label));assert.equal(cannabisCollection(s,seat).length,4);assert.equal(s.points.reduce((a,b)=>a+b),100000);
 assert.equal(s.result.deltas[seat],mode==='self'?5760:3840);assert.throws(()=>applyHandCommand(s,{type:'mahjong',seat,rev:s.rev}));
}
test('actual initial self-draw with all four and overlapping Heavenly Hand',()=>{
 const g=scenario('heavenly-green',fixture({0:[...CANNABIS,...std.slice(0,10)]},rear(std.slice(10))));
 g.act('mahjong');terminal(g,0,'self');assert.ok(g.s.result.score.matchedLimits.includes('heavenly-hand'));
});
test('actual live self-draw after initial replacement acquisition',()=>{
 const g=scenario('live-green',fixture({0:['wan-1'],1:[...CANNABIS,...ready.slice(0,9)]},{...rear(ready.slice(9)),53:std.at(-1)}));
 g.discard('wan-1');g.expire();g.act('draw');g.act('mahjong');terminal(g,1,'self');
});
test('actual opening discard wins retain identity even when Earthly Hand wins tie',()=>{
 const g=scenario('earthly-green',fixture({0:[std.at(-1)],1:[...CANNABIS,...ready.slice(0,9)]},rear(ready.slice(9))));
 g.discard(std.at(-1));g.claim(1,'mahjong');terminal(g,1,'discard','earthly-hand');
});
test('actual exposed chow then discard-claimed Green Goddess',()=>{
 // Seat 1 begins with 1,2 for the chow, a non-Bamboo discard, and a ten-tile Bamboo wait.
 const h=[...b(1,2,4,5,6,7,8,9,4,5,6,8),'wan-1'];
 const g=scenario('open-green',fixture({0:['bamboo-3'],1:[...CANNABIS,...h.slice(0,9)]},{...rear(h.slice(9)),53:'bamboo-8'}));
 g.discard('bamboo-3');g.claim(1,'chow');g.discard('wan-1');g.expire();g.act('draw');g.discard('bamboo-8');g.claim(1,'mahjong');terminal(g,1,'discard');assert.equal(g.s.players[1].melds[0].kind,'chow');
});
test.after(()=>{if(process.env.MJ37_SCORE_TRACE)writeFileSync(process.env.MJ37_SCORE_TRACE,JSON.stringify(trace));if(process.env.MJ37_HAND_TRACE)writeFileSync(process.env.MJ37_HAND_TRACE,JSON.stringify(transitions));});
