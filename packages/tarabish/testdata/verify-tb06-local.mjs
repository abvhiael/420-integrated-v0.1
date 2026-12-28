import assert from "node:assert/strict";
import * as E from "../engine.mjs";
import * as A from "../ai.mjs";
import {createLocalHost,SESSION_KEY} from "../tabletop/local-session.mjs";
import {writeFile} from "node:fs/promises";
const report={checks:0,commands:0,scenarios:{},seeds:[],reloads:0};
const ok=(v,msg)=>{assert.ok(v,msg);report.checks++};
const eq=(a,b,msg)=>{assert.deepEqual(a,b,msg);report.checks++};
const config=(difficulty="easy",mode="match",profile=E.DEFAULT_PROFILE)=>({name:"Tavern Guest",avatar:"fox-mulderp",difficulty,mode,profile});
function device(raw=null){return {getItem:key=>{assert.equal(key,SESSION_KEY);return raw},setItem:(key,val)=>{assert.equal(key,SESSION_KEY);raw=val},raw:()=>raw};}
function fixture(seed,dealer=3){return ()=>({dealer,deck:E.shuffle(E.seededWord(seed))})}
function accepted(r){ok(r.accepted,r.error);report.commands++;return r;}
function mark(name,seed){report.scenarios[name]??=seed;}
function runHand(seed){
 const storage=device(),deal=fixture(seed),h=createLocalHost({storage,deal,id:()=>("seed-"+seed)});h.start(config());
 const claims=new Set();let v=h.read().view;
 eq(v.ownCards.length,6);eq(v.ownKitty.length,0);eq(v.handCounts,[6,6,6,6]);
 for(let i=0;i<70;i++){
  v=h.read().view;
  if(v.phase==="hand_complete"||v.phase==="match_complete"){
   mark(v.lastHandResult.outcome,seed);
   eq(v.trickPoints.reduce((a,b)=>a+b,0),162);
   const expected=E.settle(v.lastHandResult.raw,v.callerTeam);
   eq(v.lastHandResult.award,expected.award);eq(v.scores,expected.award);eq(h.read().history[0].outcome,expected.outcome);
   report.seeds.push({seed,outcome:expected.outcome,caller:v.callerSeat,runAward:v.runAward,bellaAward:v.bellaAward});return;
  }
  if(v.phase==="trick_complete"){
   if(v.trickNumber===2){
    if(claims.size>=2)mark("competing-runs",seed);
    if(claims.size>=2&&v.runWinner===null){mark("cancelled-runs",seed);eq(v.runAward,[0,0]);}
    for(const r of v.winningRuns)mark("run-"+r.points,seed);
   }
   accepted(h.command("advance_trick",{},-1));continue;
  }
  let r;
  if(v.activeSeat===0){
   const d=A.chooseAction(v,0,"easy",A.newMemory());
   if(v.phase==="bidding"&&d.action.type==="pass")mark("human-pass",seed);
   if(v.phase==="playing"){
    const invalid=v.ownCards.find(c=>!v.legal.cards.includes(c));
    if(invalid){const before=storage.raw(),snap=h.read();const bad=h.command("play",{card:invalid},0);eq(bad.accepted,false);eq(bad.error,"ILLEGAL_MOVE");eq(h.read(),snap);eq(storage.raw(),before);mark("invalid-card-rejected",seed);}
    if(v.currentTrick.some(x=>x.card[0]===v.trump)&&v.legal.cards.some(c=>c[0]===v.trump)&&v.ownCards.some(c=>c[0]===v.trump&&!v.legal.cards.includes(c))&&v.legal.cards.every(c=>c[0]===v.trump)){
     mark("mandatory-overtrumping",seed);ok(v.legal.cards.every(c=>E.rank(c,v.trump)<Math.min(...v.currentTrick.filter(x=>x.card[0]===v.trump).map(x=>E.rank(x.card,v.trump)))));
    }
    mark("valid-card-selection",seed);
   }
   r=accepted(h.command(d.action.type,d.action.payload,0));
  }else r=accepted(h.bot());
  if(r.events.includes("run_sealed"))claims.add(v.activeSeat);
  if(r.events.includes("bella")){mark("bella",seed);ok(r.snapshot.view.bellaAward.includes(20));}
  if(r.events.includes("call")){
   const w=r.snapshot.view;mark(w.callerSeat===0?"human-call":w.callerSeat===2?"partner-call":"opponent-call",seed);mark("kitty-reveal",seed);eq(w.ownCards.length,9);eq(w.ownKitty.length,3);eq(w.handCounts,[9,9,9,9]);
  }
 }
 throw Error("Hand did not complete: "+seed);
}
for(const seed of [1,2,3,4,6,8,10,16,27,43,122])runHand(seed);
{
 const storage=device(),deal=fixture(9,0),choose=(v,a,l,m)=>({action:{type:"pass",payload:{}},memory:m});
 const h=createLocalHost({storage,deal,choose,id:()=>"forced"});h.start(config());for(let i=0;i<3;i++)accepted(h.bot());
 const before=storage.raw();eq(h.read().view.activeSeat,0);eq(h.read().view.legal.pass,false);
 const bad=h.command("pass",{},0);eq(bad.error,"FORCED_CALL");eq(storage.raw(),before);
 accepted(h.command("call",{suit:"H"},0));mark("human-forced-dealer","explicit");
}
{
 const storage=device(),deal=fixture(9,3),h=createLocalHost({storage,deal,id:()=>"human-pass"});
 h.start(config());accepted(h.command("pass",{},0));mark("human-pass","explicit");eq(h.read().view.activeSeat,1);
}
{
 const storage=device(),deal=fixture(9,3),choose=(v,a,l,m)=>({action:{type:"pass",payload:{}},memory:m});
 const h=createLocalHost({storage,deal,choose,id:()=>"redeal"});h.start(config("easy","match",{...E.DEFAULT_PROFILE,forcedDealer:false}));
 accepted(h.command("pass",{},0));for(let i=0;i<3;i++)accepted(h.bot());
 eq(h.read().view.phase,"redeal_pending");eq(h.read().view.scores,[0,0]);accepted(h.next());eq(h.read().view.dealer,0);mark("all-pass-redeal","explicit");
}
{
 const storage=device();let seed=10,ids=0;const deal=()=>({dealer:0,deck:E.shuffle(E.seededWord(seed++))}),id=()=>("match-"+(++ids));
 let h=createLocalHost({storage,deal,id});h.savePreferences({...config(),sort:"rank"});h.start(config());let n=0;
 while(h.read().view.phase!=="match_complete"&&n<1000){
  const v=h.read().view;let r;
  if(v.phase==="trick_complete")r=h.command("advance_trick",{},-1);
  else if(v.phase==="hand_complete"||v.phase==="redeal_pending")r=h.next();
  else if(v.activeSeat!==0)r=h.bot();
  else{const d=A.chooseAction(v,0,"easy",A.newMemory());r=h.command(d.action.type,d.action.payload,0);}
  accepted(r);n++;
  if(n%15===0||r.events.includes("call")||r.events.includes("bella")||r.events.includes("hand_settled")){
   const snap=h.read(),raw=storage.raw();h=createLocalHost({storage,deal,id});eq(h.read(),snap);eq(storage.raw(),raw);eq(h.preferences().sort,"rank");report.reloads++;
  }
 }
 eq(h.read().view.phase,"match_complete");ok(h.read().view.scores.some(x=>x>=500));eq(h.archive().length,1);
 const terminal=h.read();h=createLocalHost({storage,deal,id});eq(h.read(),terminal);eq(h.archive().length,1);
 mark("match-completion","multi-hand");mark("save-reload-resume","multi-hand");
 const old=h.read().view.matchId;h.start(config());ok(h.read().view.matchId!==old);eq(h.read().view.scores,[0,0]);eq(h.archive().length,1);mark("rematch","multi-hand");
 report.match={commands:n,scores:terminal.view.scores,completed:terminal.completed.length};
}
for(const difficulty of ["medium","hard"]){
 const storage=device(),deal=fixture(8,2),id=()=>difficulty;
 const h=createLocalHost({storage,deal,id});h.start(config(difficulty));ok(h.read().view.activeSeat!==0);
 const r=createLocalHost({storage:device(storage.raw()),deal,id});eq(h.bot(),r.bot());mark("difficulty-"+difficulty,"explicit");
}
{
 const d=device("{broken");const h=createLocalHost({storage:d});eq(h.read(),null);ok(h.warning().includes("could not be recovered"));
 const storage={getItem:()=>null,setItem:()=>{throw Error("quota")}},live=createLocalHost({storage,deal:fixture(1),id:()=>"quota"});live.start(config());ok(live.warning().includes("not saved"));accepted(live.command("call",{suit:"H"},0));mark("storage-failure","explicit");
}
for(const name of ["human-call","human-pass","human-forced-dealer","partner-call","opponent-call","kitty-reveal","valid-card-selection","invalid-card-rejected","mandatory-overtrumping","run-20","run-50","competing-runs","cancelled-runs","bella","made","bate","half-bate","match-completion","save-reload-resume","rematch"])ok(Object.hasOwn(report.scenarios,name),"Missing scenario "+name);
report.status="PASS";console.log(JSON.stringify(report,null,2));if(process.argv[2])await writeFile(process.argv[2],JSON.stringify(report,null,2)+"\n");
