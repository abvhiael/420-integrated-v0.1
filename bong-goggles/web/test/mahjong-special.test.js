import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {INVENTORY,seededWall,tile} from '../core/mahjong-wall.js';
import {scoreHand,recognizeSpecialHands,settleWin} from '../core/mahjong-score.js';
import {handFromFixtureWall,applyHandCommand,expireClaimWindow,validateHandState} from '../core/mahjong-hand.js';
const raw=readFileSync(new URL('../../../docs/games/classics/mahjong/hong-kong-mahjong-bonggoggles-v1.json',import.meta.url));
const spec=JSON.parse(raw);
const fixtures=JSON.parse(readFileSync(new URL('../../../qualification/mj3-5/SPECIAL-FIXTURES.json',import.meta.url),'utf8'));
const trace=[],handTrace=[];
const catalogue=new Set(spec.specialHands.map(s=>s.id));
test('frozen eighteen-hand catalogue with positive and negative coverage',()=>{
 assert.equal(createHash('sha1').update('blob '+raw.length+'\0').update(raw).digest('hex'),fixtures.rulesetBlob);
 assert.deepEqual(fixtures.catalogue,spec.specialHands.map(({id,faan,category})=>({id,faan,category})));
 assert.equal(catalogue.size,18);assert.equal(fixtures.cases.length,101);
 for(const id of catalogue){assert.ok(fixtures.cases.some(f=>f.match.includes(id)),id+' positive');assert.ok(fixtures.cases.some(f=>f.absent.includes(id)),id+' negative');}
});
for(const f of fixtures.cases)test(f.name,()=>{
 const before=JSON.stringify(f.ctx),r=recognizeSpecialHands(f.ctx);
 assert.equal(JSON.stringify(f.ctx),before);assert.deepEqual(r.score,scoreHand(f.ctx));
 for(const id of f.match)assert.ok(r.matchedSpecialHands.includes(id),'missing '+id);
 for(const id of f.absent)assert.ok(!r.matchedSpecialHands.includes(id),'unexpected '+id);
 assert.deepEqual(r.matchedSpecialHands,[...new Set(r.matchedSpecialHands)].sort());assert.ok(r.matchedSpecialHands.every(id=>catalogue.has(id)));
 if(f.nullScore)assert.equal(r.score,null);
 if(f.faan!==undefined){assert.equal(r.score?.faan,f.faan);assert.equal(r.score.points,spec.scoring.pointsByFaan[f.faan]);}
 if(f.awards)assert.deepEqual(r.score?.awards,f.awards);
 if(f.limits)assert.deepEqual(r.score?.matchedLimits,f.limits);
 for(const id of f.forbiddenAwards||[])assert.ok(!r.score?.awards.includes(id));
 if(r.score){const payer=f.ctx.mode==='self'||f.ctx.mode==='flowers'?null:0;const d=settleWin(r.score,1,payer);assert.equal(d.reduce((a,b)=>a+b,0),0);}
 trace.push({name:f.name,result:r});
});
const face=id=>tile(id).face,allIds=INVENTORY.map(t=>t.id),points=[25000,25000,25000,25000];
const trad=[...spec.tiles.flowers,...spec.tiles.seasons];
function wallFor(hands,pins={}){
 const w=Array(148).fill(null),used=new Set();
 function put(i,f){assert.equal(w[i],null);const id=allIds.find(x=>face(x)===f&&!used.has(x));assert.ok(id,'unavailable '+f);w[i]=id;used.add(id);}
 for(const [i,f] of Object.entries(pins))put(+i,f);
 for(const [seat,fs] of Object.entries(hands)){const k=+seat,positions=[...Array.from({length:3},(_,b)=>Array.from({length:4},(_,j)=>b*16+k*4+j)).flat(),48+k,...(k===0?[52]:[])];assert.ok(fs.length<=positions.length);fs.forEach((f,i)=>put(positions[i],f));}
 const fill=seededWall(19283).filter(id=>!tile(id).bonus&&!used.has(id));
 for(let i=0;i<53;i++)if(w[i]===null){const id=fill.shift();assert.ok(id);w[i]=id;used.add(id);}
 const rest=seededWall(1189).filter(id=>!used.has(id));
 // Prefer ordinary rear replacements, while respecting explicitly pinned positions.
 const rear=rest.filter(id=>!tile(id).bonus);for(let i=147;i>=132;i--)if(w[i]===null&&rear.length){const id=rear.pop();w[i]=id;used.add(id);}
 const rem=rest.filter(id=>!used.has(id));for(let i=0;i<148;i++)if(w[i]===null)w[i]=rem.shift();
 return w;
}
function scenario(name,wall){
 let s=handFromFixtureWall(wall,0);const tr={name,wall,dealer:0,round:'east',points,initial:s,steps:[]};handTrace.push(tr);
 return {get s(){return s;},act(type,seat=s.turn,extra={}){const cmd={type,seat,rev:s.rev,...extra};const n=applyHandCommand(s,cmd);assert.ok(validateHandState(n));tr.steps.push({cmd,state:n});s=n;return n;},expire(){const token=s.window.token,n=expireClaimWindow(s,token);tr.steps.push({expire:token,state:n});s=n;return n;},discard(f){const id=s.players[s.turn].hand.find(id=>face(id)===f);assert.ok(id);return this.act('discard',s.turn,{id});},win(seat){const choice=s.window.choices[seat].findIndex(o=>o.kind==='mahjong');assert.ok(choice>=0,'special hand not eligible');this.act('claim',seat,{window:s.window.token,choice});this.expire();}};
}
test('Great Flowers wins immediately during deal with pending tiles conserved',()=>{
 const g=scenario('great-flowers-deal',wallFor({0:trad}));assert.equal(g.s.phase,'terminal');assert.equal(g.s.result.mode,'flowers');assert.equal(g.s.winner,0);assert.deepEqual(g.s.result.score.awards,['great-flowers']);assert.deepEqual(g.s.result.deltas,[5760,-1920,-1920,-1920]);assert.ok(validateHandState(g.s));
});
test('eighth traditional bonus wins immediately during live acquisition',()=>{
 const g=scenario('great-flowers-live',wallFor({0:['wan-1'],1:trad.slice(0,7)},{53:trad[7]}));assert.equal(g.s.phase,'discard');assert.equal(g.s.players[1].bonuses.length,7);g.discard('wan-1');g.expire();g.act('draw');assert.equal(g.s.phase,'terminal');assert.equal(g.s.winner,1);assert.equal(g.s.result.mode,'flowers');assert.deepEqual(g.s.result.score.awards,['great-flowers']);assert.equal(g.s.points.reduce((a,b)=>a+b),100000);
});
test('seven pairs and thirteen orphans accepted by actual claim reducer after opening',()=>{
 const pairs=['wan-1','wan-4','bamboo-2','bamboo-5','circle-3','circle-6'].flatMap(f=>[f,f]);pairs.push('wind-east');
 const orphans=['wan-1','wan-9','bamboo-1','bamboo-9','circle-1','circle-9','wind-east','wind-south','wind-west','wind-north','dragon-red','dragon-green','dragon-white'];
 for(const [name,hand,id,award] of [['seven-pairs-claim',pairs,'wind-east','seven-pairs'],['orphans-claim',orphans,'dragon-red','thirteen-orphans']]){
  const g=scenario(name,wallFor({0:['wan-5'],1:[],2:hand},{53:id}));g.discard('wan-5');g.expire();g.act('draw');g.act('discard',1,{id:g.s.lastDraw.id});g.win(2);assert.equal(g.s.phase,'terminal');assert.equal(g.s.winner,2);assert.equal(g.s.result.mode,'discard');assert.ok(g.s.result.score.awards.includes(award));assert.equal(g.s.points.reduce((a,b)=>a+b),100000);
 }
});
test.after(()=>{if(process.env.MJ35_SCORE_TRACE)writeFileSync(process.env.MJ35_SCORE_TRACE,JSON.stringify(trace));if(process.env.MJ35_HAND_TRACE)writeFileSync(process.env.MJ35_HAND_TRACE,JSON.stringify(handTrace));});
