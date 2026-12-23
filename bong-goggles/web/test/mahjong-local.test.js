import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {gunzipSync} from 'node:zlib';
import {RULESET_BLOB,tile,WINDS} from '../core/mahjong-wall.js';
import {createLocalMahjong,MJ_LOCAL_KEY,localMahjongView} from '../core/mahjong-local.js';
import {renderMahjongProjection,renderMahjongSidebar,renderMahjongRules} from '../core/mahjong-tabletop.js';
import {renderClassicGamePage,renderGameCatalogue} from '../core/games-ui.js';
import {renderClassicsCatalogue} from '../core/classics-ui.js';
import {classicGameById} from '../core/classics.js';
const traces=JSON.parse(gunzipSync(readFileSync(new URL('../../../qualification/mj3-8/match-traces.json.gz',import.meta.url))));
const handTraces=JSON.parse(gunzipSync(readFileSync(new URL('../../../qualification/mj3-7/cannabis-traces.json.gz',import.meta.url))));
function storage(){const data=new Map();return {getItem:k=>data.get(k)??null,setItem:(k,v)=>data.set(k,v)};}
function fixture(tr,store=storage()){const walls=tr.walls??[tr.wall];let i=1;const s=createLocalMahjong({storage:store,initialJournal:{schema:1,ruleset:RULESET_BLOB,dealer:tr.dealer,walls:[walls[0]],ops:[]},wallFactory:()=>{assert.ok(i<walls.length);return walls[i++];}});return {s,store};}
function action(s,c){const v=s.view();if(c.type==='discard'){const a=v.legalActions.find(a=>a.action==='discard');assert.ok(a?.tileIds.includes(c.id),'discard '+c.id);return s.apply({...a,tileId:c.id});}const a=v.legalActions.find(a=>a.command?.type===c.type&&(c.type==='claim'?a.command.choice===c.choice:c.type==='concealed-kong'?a.command.ids.slice().sort().join()===c.ids.slice().sort().join():c.type==='added-kong'?a.command.id===c.id&&a.command.meldIndex===c.meldIndex:true));assert.ok(a,'command '+c.type+' seat '+c.seat);return s.apply(a);}
function claimResponses(s,choices){while(s.snapshot().hand.window){const h=s.snapshot().hand,pass=s.view().legalActions.find(x=>x.action==='pass');assert.ok(pass);const seat=pass.command.seat;action(s,{type:'claim',choice:choices.get(seat)??0,seat});}choices.clear();}
function drive(s,tr,inspect=()=>{}){
 const choices=new Map();let steps=0;
 for(const st of tr.steps){
  if(st.reject)continue;
  const c=st.command??st.cmd,kind=st.kind??(c?'apply':'expire');
  if(kind==='apply'&&c.type==='claim'){choices.set(c.seat,c.choice);if(st.snapshot?.hand.window===null||st.state?.window===null){claimResponses(s,choices);inspect(s);}}
  else if(kind==='expire'){claimResponses(s,choices);inspect(s);}
  else if(kind==='next'){s.next(s.snapshot().handNumber);inspect(s);}
  else {action(s,c);inspect(s);}
  steps++;
 }
 assert.ok(steps>0);
}
function checkView(s){
 const state=s.snapshot(),v=s.view(),h=state.hand;
 assert.equal(v.players.length,4);assert.equal(Object.values(v.wall).reduce((a,b)=>a+b,0),h.tail-h.head);
 assert.equal(v.players.reduce((n,p)=>n+p.score,0),100000);
 assert.equal(v.players.reduce((n,p)=>n+p.concealedCount+p.bonuses.length+p.melds.reduce((n,m)=>n+m.tiles.length,0)+p.discards.filter(d=>!d.claimed).length,0)+h.tail-h.head,148);
 assert.equal(v.hand.length,h.players[(WINDS.indexOf(v.localWind)+h.dealer)%4].hand.length);
 const markup=renderMahjongProjection(v,null,1,true);for(const w of WINDS)assert.match(markup,new RegExp('data-mj-seat="'+w+'"'));
 assert.equal((markup.match(/data-mj-tile=/g)||[]).length,v.hand.length);
 if(state.phase!=='playing'){assert.equal(v.legalActions.length,0);assert.ok(v.result);assert.equal(v.result.explanation.faan,state.history.at(-1).explanation.faan);}
}
test('secure local deal, all four seats, exact physical conservation and hidden opponent hands',()=>{const s=createLocalMahjong({storage:storage()});checkView(s);const v=s.view();assert.ok(v.local&&!v.preview);assert.ok(v.players.every(p=>!Object.hasOwn(p,'hand')));assert.equal(s.journal().walls[0].length,148);assert.equal(v.players.every(p=>p.score===25000)||s.snapshot().phase==='between-hands',true);});
test('manual claim responses, all four seat control, legal actions and duplicate/stale rejection',()=>{
 const {s,store}=fixture(traces.find(t=>t.name==='capped-self-draw'));
 const v=s.view(),d=v.legalActions.find(a=>a.action==='discard'),id=d.tileIds.find(id=>tile(id).face==='circle-1');assert.ok(id);
 const command={...d,tileId:id};s.apply(command);const before=s.snapshot();assert.throws(()=>s.apply(command),/earlier turn|no longer legal/);assert.deepEqual(s.snapshot(),before);
 const seen=[];while(s.snapshot().hand.window){const pass=s.view().legalActions.find(a=>a.action==='pass');seen.push(pass.command.seat);s.apply(pass);assert.throws(()=>s.apply(pass));}
 assert.deepEqual(seen,[1,2,3]);assert.equal(s.snapshot().hand.turn,1);assert.equal(s.view().legalActions[0].action,'draw');
 const recovered=createLocalMahjong({storage:store});assert.deepEqual(recovered.snapshot(),s.snapshot());assert.match(recovered.view().notice,/recovered/);checkView(recovered);
});
for(const tr of traces)test('actual local match replay '+tr.name,()=>{
 const {s,store}=fixture(tr);drive(s,tr,checkView);
 const expected=tr.steps.filter(x=>!x.reject).at(-1).snapshot,actual=s.snapshot();
 assert.deepEqual(actual.points,expected.points);assert.deepEqual(actual.history,expected.history);assert.equal(actual.phase,expected.phase);assert.equal(actual.rotations,expected.rotations);assert.deepEqual(actual.placements,expected.placements);
 const recovered=createLocalMahjong({storage:store});assert.deepEqual(recovered.snapshot(),actual);
 if(tr.name==='full-match'){assert.equal(actual.history.length,31);assert.equal(actual.rotations,16);assert.equal(actual.phase,'complete');assert.equal(s.view().result.placements.length,4);assert.throws(()=>s.next(actual.handNumber));}
});
test('bonus exposure, replacement, kong and exhausted-wall cannabis lifecycle',()=>{
 for(const tr of handTraces){const {s}=fixture(tr);checkView(s);if(s.snapshot().phase==='playing'&&tr.steps.length)drive(s,tr,checkView);const final=tr.steps.filter(x=>!x.reject).at(-1)?.state??tr.initial;assert.deepEqual(s.snapshot().hand.players.map(p=>p.bonuses),final.players.map(p=>p.bonuses));assert.deepEqual(s.snapshot().hand.points,final.points);}
});
test('corrupt saves are preserved until explicit restart, storage failures remain playable',()=>{
 const st=storage();st.setItem(MJ_LOCAL_KEY,'{"invalid":true}');const s=createLocalMahjong({storage:st});assert.equal(s.view().phase,'recovery-error');assert.equal(st.getItem(MJ_LOCAL_KEY),'{"invalid":true}');assert.throws(()=>s.apply({}));s.restart();assert.ok(s.snapshot());assert.equal(JSON.parse(st.getItem(MJ_LOCAL_KEY)).schema,1);
 const volatile=createLocalMahjong({storage:{getItem(){throw Error('disabled');},setItem(){throw Error('disabled');}}});assert.ok(volatile.snapshot());assert.match(volatile.view().notice,/continues in memory/);
 const {s:valid,store}=fixture(traces[0]);let j=valid.journal();j.ops.push({kind:'apply',number:1,command:{type:'mahjong',seat:0,rev:999,score:13}});store.setItem(MJ_LOCAL_KEY,JSON.stringify(j));assert.equal(createLocalMahjong({storage:store}).view().phase,'recovery-error');
});
test('rules and local route copy expose scoring, special catalogue, print and wallet-free play',()=>{
 const r=renderMahjongRules();for(const x of ['148 tiles','Green Goddess','Thirteen Orphans','Great Flowers','Nine Gates','3,840'.replace(',',''),'Print rules','data-mj-rulebook','three faan','sixteen rotations'])assert.ok(r.includes(x),x);
 const intro=renderClassicGamePage('mahjong',{screen:'intro'});assert.match(intro,/Play local Mahjong/);assert.match(intro,/no wallet or account/);assert.doesNotMatch(intro,/preview only/);for(const markup of [renderGameCatalogue(),renderClassicsCatalogue()])assert.match(markup,/href="\/games\/mahjong\/play"[^>]*>Play local Mahjong/);assert.equal(classicGameById('mahjong').status,'playable','qualified wallet-free local gameplay is released');
});
