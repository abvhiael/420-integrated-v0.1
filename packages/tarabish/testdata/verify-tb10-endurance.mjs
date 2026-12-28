// Independently replay the actual Go bot's shared deterministic fixtures.
import assert from "node:assert/strict";
import {createHash} from "node:crypto";
import {createReadStream,readFileSync,writeFileSync} from "node:fs";
import {createGunzip} from "node:zlib";
import {createInterface} from "node:readline";
import {join} from "node:path";
import * as E from "../engine.mjs";
const out=process.argv[2];if(!out)throw Error("evidence directory required");
const canonical=x=>Array.isArray(x)?x.map(canonical):x&&typeof x==="object"?Object.fromEntries(Object.keys(x).sort().map(k=>[k,canonical(x[k])])):x;
const stat={hands:0,matches:0,commands:0,plays:0,projections:0,fixtures:0,parityFailures:0,unauthorizedDisclosures:0};
function check(s,h,events,ids){
 const live=s.hands.flat().concat(s.trump===null?s.packets.flatMap(p=>p.kitty):[],s.completedTricks.flatMap(t=>t.plays.map(p=>p.card)),s.currentTrick.length===4?[]:s.currentTrick.map(p=>p.card));
 assert.equal(live.length,36);assert.equal(new Set(live).size,36);assert(live.every(c=>E.DECK.includes(c)));
 const views=[];
 for(let seat=-1;seat<4;seat++){
  const v=E.project(s,seat);
  for(const key of ["seed","hands","packets","claims","captured","history"])assert(!Object.hasOwn(v,key),key);
  assert.deepEqual(v.ownCards,seat<0?[]:s.hands[seat]);
  assert.deepEqual(v.ownKitty,seat<0||s.trump===null?[]:s.packets[seat].kitty);
  if(seat<0||!["hand_complete","match_complete"].includes(s.phase))assert.equal(v.completedDeal,null);
  views.push(v);stat.projections++;
 }
 h.update(JSON.stringify(canonical({state:s,views,events,eventIds:ids}))+"\n");
}
const lines=createInterface({input:createReadStream(join(out,"fixtures.jsonl.gz")).pipe(createGunzip()),crlfDelay:Infinity});
const start=Date.now();
for await(const line of lines){
 const f=JSON.parse(line),h=createHash("sha256");
 let s=E.newMatch(f.profile,f.dealer,f.deck,f.id),hands=0;
 check(s,h,[],[]);
 for(const {actor,command} of f.steps){
  const old=s,r=E.apply(s,command,actor);
  assert(r.accepted,f.id+":"+old.version+":"+r.error);assert.equal(r.version,old.version+1);
  assert.deepEqual(r.eventIds,r.events.map((_,i)=>r.version+":"+i));
  if(command.type==="play")stat.plays++;
  s=r.state;s.history=[];
  const settled=r.events.filter(x=>x==="hand_settled").length;assert(settled<=1);
  if(settled){hands++;stat.hands++;assert.equal(s.trickPoints[0]+s.trickPoints[1],162);assert.equal(s.completedTricks.length,9);assert.deepEqual(s.scores,old.scores.map((v,i)=>v+s.lastHandResult.award[i]));assert.deepEqual(E.settle(s.lastHandResult.raw,s.lastHandResult.callerTeam),{award:s.lastHandResult.award,outcome:s.lastHandResult.outcome});}
  else assert.deepEqual(s.scores,old.scores);
  stat.commands++;check(s,h,r.events,r.eventIds);
 }
 assert.equal(h.digest("hex"),f.digest,"full canonical state/projection/receipt digest "+f.id);
 assert.equal(hands,f.hands);assert.equal(s.phase,f.match?"match_complete":"hand_complete");
 if(f.match){assert.notEqual(s.winnerTeam,null);assert(s.scores[s.winnerTeam]>=500);stat.matches++;}
 stat.fixtures++;
}
const go=JSON.parse(readFileSync(join(out,"go-endurance.json"),"utf8"));
for(const k of ["hands","matches","commands","plays","projections","fixtures"])assert.equal(stat[k],go[k],k);
const smoke=process.env.TB10_SMOKE==="1";assert.equal(stat.hands,smoke?20:10000);assert.equal(stat.matches,smoke?2:1000);assert.equal(stat.plays,stat.hands*36);
stat.elapsedMs=Date.now()-start;
writeFileSync(join(out,"js-parity.json"),JSON.stringify(stat,null,2)+"\n");
console.log("TB10 JS PARITY PASS",JSON.stringify(stat));
