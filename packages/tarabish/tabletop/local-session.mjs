import * as E from "../engine.mjs";
import * as A from "../ai.mjs";
export const SESSION_KEY="bonggoggles.tarabish.session.v1";
const copy=x=>JSON.parse(JSON.stringify(x));
const empty=()=>({schema:1,rules:E.RULES_VERSION,current:null,completed:[],preferences:null});
const validConfig=p=>{if(!p||typeof p.name!=="string"||p.name.length>32||typeof p.avatar!=="string"||!A.DIFFICULTIES.includes(p.difficulty)||!["match","practice"].includes(p.mode))throw Error("Invalid local settings");return {...p,profile:E.profile(p.profile)}};
function breakdown(h){
 const card=[0,0],bonus=[0,0];for(const t of h.tricks){const last=t.number===9?10:0;card[t.winner%2]+=t.points-last;bonus[t.winner%2]+=last;}
 const raw=card.map((n,i)=>n+bonus[i]+h.runAward[i]+h.bellaAward[i]);
 return {handNumber:h.handNumber,dealer:h.dealer,callerSeat:h.callerSeat,trump:h.trump,card,bonus,run:h.runAward,bella:h.bellaAward,raw,award:h.outcome==="redeal"?[0,0]:E.settle(raw,h.callerSeat%2).award,outcome:h.outcome,scores:h.scores,tricks:h.tricks};
}
function envelope(s,type,payload){return {rulesVersion:E.RULES_VERSION,matchId:s.matchId,commandId:"local-"+s.version,expectedVersion:s.version,type,payload}}
function replay(current){
 const config=validConfig(current.config);
 if(!Array.isArray(current.commands)||current.commands.length>20000)throw Error("Invalid local journal");
 let state=E.newMatch(config.profile,current.deal.dealer,current.deal.deck,current.matchId),memories=Array.from({length:4},A.newMemory),events=[];
 for(const item of current.commands){
  if(item.actor>0&&item.actor<4)memories[item.actor]=A.observe(E.project(state,item.actor),item.actor,memories[item.actor]);
  const r=E.apply(state,envelope(state,item.type,item.payload),item.actor);
  if(!r.accepted)throw Error("Invalid saved command: "+r.error);
  state=r.state;events=r.events;
 }
 return {state,config,memories,events};
}
// Only local sessions persist private deck material. No remote transport or credentials.
export function createLocalHost({storage,deal=E.secureDeal,choose=A.chooseAction,id=()=>globalThis.crypto.randomUUID()}={}){
 let record=empty(),state=null,config=null,memories=[],events=[],warning="";
 try{const raw=storage?.getItem(SESSION_KEY);if(raw){const loaded=JSON.parse(raw);if(loaded.schema!==1||loaded.rules!==E.RULES_VERSION||!Array.isArray(loaded.completed))throw Error("Unsupported save");if(loaded.current){const restored=replay(loaded.current);({state,config,memories,events}=restored);}record=loaded;}}catch{record=empty();state=null;warning="Saved game could not be recovered. Start a new match."}
 const persist=()=>{try{if(!storage)throw Error("Storage unavailable");storage.setItem(SESSION_KEY,JSON.stringify(record));warning="";return true;}catch{warning="Local storage is unavailable or full. Changes are not saved on this device.";return false;}};
 const history=()=>state.history.map(breakdown);
 return {
  persistent:true,
  warning:()=>warning,
  preferences:()=>copy(record.preferences),
  savePreferences(p){record.preferences=copy(p);persist();},
  saveInfo:()=>state?{config:copy(config),phase:state.phase,matchId:state.matchId,events:events.filter(e=>record.current.revealPending!==false||!["bella","run_resolved"].includes(e)),lastActor:record.current.commands.at(-1)?.actor??null}:null,
  start(p){config=validConfig({...p,mode:p.mode??"match"});const d=deal();const matchId=id();state=E.newMatch(config.profile,d.dealer,d.deck,matchId);record.current={config:copy(config),deal:copy(d),matchId,commands:[],revealPending:false};memories=Array.from({length:4},A.newMemory);events=[];persist();return this.read();},
  read(){return state?{view:E.project(state,0),history:copy(history()),completed:copy(record.completed),connections:["local","computer","computer","computer"]}:null;},
  command(type,payload,actor){
   if(!state)throw Error("No active match");const r=E.apply(state,envelope(state,type,payload),actor);
   if(!r.accepted)return {accepted:false,error:r.error,snapshot:this.read()};
   if(actor>0&&actor<4)memories[actor]=A.observe(E.project(state,actor),actor,memories[actor]);
   state=r.state;events=r.events.slice();record.current.commands.push(copy({type,payload,actor}));record.current.revealPending=events.includes("bella")||events.includes("run_resolved")&&state.runWinner!==null;
   if(events.includes("match_complete")&&config.mode==="match")record.completed.push({matchId:state.matchId,scores:state.scores.slice(),winner:state.winnerTeam,hands:history()});
   persist();return {accepted:true,events:events.slice(),snapshot:this.read()};
  },
  bot(){const a=state?.activeSeat;if(![1,2,3].includes(a))throw Error("No computer turn");const d=choose(E.project(state,a),a,config.difficulty,memories[a]);return this.command(d.action.type,d.action.payload,a);},
  next(){return this.command("advance_hand",{deck:deal().deck},-1);},
  archive(){return copy(record.completed);},
  acknowledgeReveal(){if(record.current?.revealPending){record.current.revealPending=false;persist();}},
  updateIdentity(p){if(!state)return;config=validConfig({...config,name:p.name,avatar:p.avatar});record.current.config=copy(config);persist();}
 };
}
