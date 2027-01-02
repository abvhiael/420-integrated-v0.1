// BAC-05: isolated nonredeemable virtual-chip accounting; authority-only shoe adapters.
import * as E from './engine.mjs';
import * as S from './shoe.mjs';
function makeChips(E,S){
 const VERSION="baccarat-chips-v1",SCALE=100,START=500000,DENOMINATIONS=Object.freeze([1,5,10,25,50,100,500]),CHOICES=Object.freeze(["PLAYER","BANKER","TIE"]);
 const fail=code=>{const x=new Error(code);x.code=code;throw x;},check=(v,c)=>{if(!v)fail(c);};
 const plain=x=>x!==null&&typeof x==="object"&&!Array.isArray(x)&&(Object.getPrototypeOf(x)===Object.prototype||Object.getPrototypeOf(x)===null);
 const keys=(x,a)=>plain(x)&&Object.keys(x).length===a.length&&a.every(k=>Object.hasOwn(x,k));
 const token=x=>typeof x==="string"&&/^[A-Za-z0-9][A-Za-z0-9_.:-]{0,59}$/.test(x);
 const amount=x=>Number.isSafeInteger(x)&&x>=0,stake=x=>amount(x)&&x%SCALE===0;
 const add=(a,b)=>{const n=a+b;check(amount(n),"BALANCE_OVERFLOW");return n;};
 const safe=x=>{check(x>=0n&&x<=BigInt(Number.MAX_SAFE_INTEGER),"BALANCE_OVERFLOW");return Number(x);};
 const clone=x=>JSON.parse(JSON.stringify(x));
 const freeze=x=>{if(x&&typeof x==="object"&&!Object.isFrozen(x)){for(const v of Object.values(x))freeze(v);Object.freeze(x);}return x;};
 const trusted=new WeakSet(),seal=x=>{freeze(x);trusted.add(x);return x;};
 function quote(selection,outcome,stakeMinor){
   check(CHOICES.includes(outcome),"INVALID_OUTCOME");check(stake(stakeMinor),"INVALID_STAKE");
   if(stakeMinor===0){check(selection===null||CHOICES.includes(selection),"INVALID_SELECTION");return freeze({stakeMinor,creditMinor:0,netMinor:0,commissionMinor:0,status:"ABSTAIN"});}
   check(CHOICES.includes(selection),"INVALID_SELECTION");
   const n=BigInt(stakeMinor),win=selection===outcome,push=outcome==="TIE"&&selection!=="TIE";
   const profit=win?(selection==="BANKER"?n*19n/20n:selection==="TIE"?n*8n:n):0n;
   const credit=win?safe(n+profit):push?stakeMinor:0;
   return freeze({stakeMinor,creditMinor:credit,netMinor:credit-stakeMinor,commissionMinor:win&&selection==="BANKER"?safe(n/20n):0,status:win?"WIN":push?"PUSH":"LOSS"});
 }
 function newSession(sessionId,tableId){check(token(sessionId)&&token(tableId),"INVALID_SESSION");return seal({version:VERSION,sessionId,tableId,revision:0,epoch:1,balanceMinor:START,denomination:1,round:null,previous:null,lastRound:0,lastReceipt:null,events:[]});}
 function roundNumber(s,r){const prefix=s.tableId+":round:";check(typeof r.roundId==="string"&&r.roundId.startsWith(prefix),"WRONG_TABLE");const tail=r.roundId.slice(prefix.length),n=Number(tail);check(Number.isSafeInteger(n)&&n>0&&String(n)===tail,"INVALID_ROUND");return n;}
 function proof(s,r,phase){const v=E.validateRound(r);check(v.phase===phase,"INVALID_ROUND_PHASE");const n=roundNumber(s,v);return {v,n};}
 const same=(s,r)=>{check(s.round&&s.round.roundId===r.roundId&&s.round.shoeId===r.shoeId,"WRONG_ROUND");};
 function step(s,a){
   const payload={OPEN:["proof"],DENOMINATION:["denomination"],SELECT:["selection"],ADJUST:["direction"],UNDO:[],CLEAR:[],REPEAT:[],LOCK:["proof"],SETTLE:["proof"],VOID:["proof"],RESET:[]};
   check(plain(a)&&Object.hasOwn(payload,a.type)&&keys(a,["type","expectedRevision",...payload[a.type]])&&a.expectedRevision===s.revision,"INVALID_COMMAND");
   let n={...s,revision:s.revision+1};check(Number.isSafeInteger(n.revision),"REVISION_EXHAUSTED");
   const draft=()=>{check(s.round?.phase==="DRAFT","SELECTION_LOCKED");return s.round;};
   const change=(selection,stakeMinor,undo=true)=>{const r=draft();check(stake(stakeMinor)&&(stakeMinor===0||CHOICES.includes(selection)),"INVALID_STAKE");const available=add(s.balanceMinor,r.stakeMinor);check(stakeMinor<=available,"INSUFFICIENT_BALANCE");n.balanceMinor=available-stakeMinor;n.round={...r,selection,stakeMinor,undo:undo?[...r.undo,{selection:r.selection,stakeMinor:r.stakeMinor}]:r.undo.slice(0,-1)};};
   switch(a.type){
    case "OPEN":{check(s.round===null,"ROUND_IN_PROGRESS");const {v,n:seq}=proof(s,a.proof,"OPEN");check(seq>s.lastRound,"ROUND_ALREADY_ACCOUNTED");n.round={roundId:v.roundId,shoeId:v.shoeId,phase:"DRAFT",selection:null,stakeMinor:0,undo:[]};break;}
    case "DENOMINATION":check(s.round===null||s.round.phase==="DRAFT","SELECTION_LOCKED");check(DENOMINATIONS.includes(a.denomination),"INVALID_DENOMINATION");n.denomination=a.denomination;break;
    case "SELECT":{const r=draft();check(CHOICES.includes(a.selection),"INVALID_SELECTION");check(r.stakeMinor===0||r.selection===a.selection,"CLEAR_SELECTION_FIRST");if(r.selection!==a.selection)change(a.selection,r.stakeMinor);break;}
    case "ADJUST":{const r=draft();check(a.direction===1||a.direction===-1,"INVALID_ADJUSTMENT");check(CHOICES.includes(r.selection),"INVALID_SELECTION");const value=r.stakeMinor+a.direction*s.denomination*SCALE;check(stake(value),"INVALID_STAKE");change(r.selection,value);break;}
    case "UNDO":{const r=draft();check(r.undo.length>0,"NOTHING_TO_UNDO");const prev=r.undo.at(-1);change(prev.selection,prev.stakeMinor,false);break;}
    case "CLEAR":draft();change(null,0);break;
    case "REPEAT":draft();check(s.previous!==null,"NO_PREVIOUS_SELECTION");change(s.previous.selection,s.previous.stakeMinor);break;
    case "LOCK":{const r=draft();const {v}=proof(s,a.proof,"LOCKED");same(s,v);n.round={...r,phase:"LOCKED",selection:r.stakeMinor===0?null:r.selection,undo:[]};break;}
    case "SETTLE":{check(s.round?.phase==="LOCKED","SELECTION_NOT_LOCKED");const {v,n:seq}=proof(s,a.proof,"RESOLVED");same(s,v);check(seq>s.lastRound,"ROUND_ALREADY_ACCOUNTED");const r=s.round,q=quote(r.selection,v.result.outcome,r.stakeMinor);n.balanceMinor=add(s.balanceMinor,q.creditMinor);n.lastRound=seq;n.lastReceipt={roundId:r.roundId,selection:r.selection,outcome:v.result.outcome,...q,balanceMinor:n.balanceMinor};n.previous=r.stakeMinor?{selection:r.selection,stakeMinor:r.stakeMinor}:s.previous;n.round=null;break;}
    case "VOID":{const {v,n:seq}=proof(s,a.proof,"VOID");same(s,v);check(seq>s.lastRound,"ROUND_ALREADY_ACCOUNTED");const r=s.round;n.balanceMinor=add(s.balanceMinor,r.stakeMinor);n.lastRound=seq;n.lastReceipt={roundId:r.roundId,selection:r.selection,outcome:null,stakeMinor:r.stakeMinor,creditMinor:r.stakeMinor,netMinor:0,commissionMinor:0,status:"VOID",balanceMinor:n.balanceMinor};n.round=null;break;}
    case "RESET":check(s.round===null,"ROUND_IN_PROGRESS");n.balanceMinor=START;n.previous=null;n.denomination=1;n.lastReceipt=null;n.epoch++;check(Number.isSafeInteger(n.epoch),"SESSION_EXHAUSTED");break;
   }
   n.events=[...s.events,clone(a)];return seal(n);
 }
 function validateSession(s){if(plain(s)&&trusted.has(s))return s;check(plain(s)&&s.version===VERSION&&Array.isArray(s.events),"INVALID_SESSION_STATE");let v=newSession(s.sessionId,s.tableId);for(const a of s.events)v=step(v,a);check(E.canonical(v)===E.canonical(s),"INVALID_SESSION_STATE");return v;}
 function event(s,revision,type,payload={}){s=validateSession(s);check(revision===s.revision,"STALE_SESSION");return step(s,{type,expectedRevision:revision,...payload});}
 // The caller supplies the authoritative shoe, not a result or physical card.
 function openSelection(s,shoe,revision){s=validateSession(s);shoe=S.validateShoe(shoe);check(shoe.tableId===s.tableId&&shoe.active?.phase==="OPEN","INVALID_SHOE_CONTEXT");return event(s,revision,"OPEN",{proof:shoe.active});}
 function editSelection(s,revision,action){check(plain(action)&&["DENOMINATION","SELECT","ADJUST","UNDO","CLEAR","REPEAT","RESET"].includes(action.type),"INVALID_COMMAND");const {type,...payload}=action;check(!Object.hasOwn(payload,"expectedRevision"),"INVALID_COMMAND");return event(s,revision,type,payload);}
 function lockSelection(s,shoe,revision){s=validateSession(s);shoe=S.validateShoe(shoe);check(shoe.tableId===s.tableId&&shoe.active?.phase==="OPEN","INVALID_SHOE_CONTEXT");same(s,shoe.active);const next=S.advanceRound(shoe,shoe.active.roundId,shoe.active.revision);return freeze({session:event(s,revision,"LOCK",{proof:next.active}),shoe:next});}
 function settleSelection(s,shoe,revision){s=validateSession(s);shoe=S.validateShoe(shoe);check(shoe.tableId===s.tableId&&shoe.active?.phase==="RESOLVED","INVALID_SHOE_CONTEXT");const n=event(s,revision,"SETTLE",{proof:shoe.active});const next=S.confirmSettlement(shoe,shoe.active.roundId,shoe.active.revision);return freeze({session:n,shoe:next,receipt:n.lastReceipt});}
 function voidSelection(s,shoe,revision,reason){s=validateSession(s);shoe=S.validateShoe(shoe);check(shoe.tableId===s.tableId&&shoe.active!==null,"INVALID_SHOE_CONTEXT");same(s,shoe.active);const next=S.voidRound(shoe,shoe.active.roundId,shoe.active.revision,reason);const n=event(s,revision,"VOID",{proof:next.completed.at(-1)});return freeze({session:n,shoe:next,receipt:n.lastReceipt});}
 function historyReceipts(s){s=validateSession(s);let replay=newSession(s.sessionId,s.tableId);const receipts=[];for(const a of s.events){replay=step(replay,a);if(a.type==='SETTLE')receipts.push(clone(replay.lastReceipt));}return freeze(receipts);}
 function serializeSession(s){return JSON.stringify(validateSession(s));}
 function restoreSession(json){check(typeof json==="string","INVALID_SESSION_SNAPSHOT");let s;try{s=JSON.parse(json);}catch{fail("INVALID_SESSION_SNAPSHOT");}return validateSession(s);}
 function publicSession(s){s=validateSession(s);const {version,sessionId,tableId,revision,epoch,balanceMinor,denomination,round,previous,lastReceipt}=s;return freeze(clone({version,sessionId,tableId,revision,epoch,balanceMinor,denomination,round:round?{roundId:round.roundId,phase:round.phase,selection:round.selection,stakeMinor:round.stakeMinor,canUndo:round.undo.length>0}:null,previous,lastReceipt}));}
 function formatChips(minor){check(Number.isSafeInteger(minor),"INVALID_AMOUNT");const abs=BigInt(minor<0?-minor:minor);return (minor<0?"-":"")+(abs/100n).toString()+"."+(abs%100n).toString().padStart(2,"0");}
 return {VERSION,SCALE,START,DENOMINATIONS,CHOICES,quote,newSession,openSelection,editSelection,lockSelection,settleSelection,voidSelection,validateSession,historyReceipts,serializeSession,restoreSession,publicSession,formatChips};
}
export const {VERSION,SCALE,START,DENOMINATIONS,CHOICES,quote,newSession,openSelection,editSelection,lockSelection,settleSelection,voidSelection,validateSession,historyReceipts,serializeSession,restoreSession,publicSession,formatChips}=makeChips(E,S);
