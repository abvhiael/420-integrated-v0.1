// BAC-07: wallet-free local authority with a single atomic browser snapshot.
import * as E from './engine.mjs';
import * as S from './shoe.mjs';
import * as C from './chips.mjs';
import {localHistory} from './history.mjs';
export const STORAGE_KEY='bac07.session.v1';
const visible=c=>({rank:c.rank,suit:c.suit});
const projection=r=>({roundId:r.roundId,phase:r.phase,revision:r.revision,player:r.player.map(visible),banker:r.banker.map(visible),result:r.result});
function restore(raw){
 const p=JSON.parse(raw);
 if(p?.version!==1)throw Error('INVALID_LOCAL_SNAPSHOT');
 const stock=S.restoreShoe(p.shoe),ledger=C.restoreSession(p.ledger);
 const a=stock.active,l=ledger.round;
 if(stock.tableId!==ledger.tableId||Boolean(a)!==Boolean(l)||a&&(a.roundId!==l.roundId||a.shoeId!==l.shoeId||(a.phase==='OPEN')!==(l.phase==='DRAFT')))throw Error('LOCAL_STATE_MISMATCH');
 const last=stock.completed.at(-1);
 if(last&&Number(last.roundId.split(':').at(-1))!==ledger.lastRound)throw Error('LOCAL_ROUND_MISMATCH');
 if(a&&Number(a.roundId.split(':').at(-1))!==ledger.lastRound+1)throw Error('LOCAL_ROUND_MISMATCH');
 return {stock,ledger};
}
export function createTable({shoe,storage=null,replace=false}={}){
 let saved=storage?.getItem(STORAGE_KEY)??null;
 let stock,ledger;
 if(saved!==null&&!replace)({stock,ledger}=restore(saved));
 else {stock=S.beginRound(shoe??S.createShoe('back-alley'));ledger=C.openSelection(C.newSession('local-player',stock.tableId),stock,0);}
 function persist(s,l){
  if(storage){
   if(storage.getItem(STORAGE_KEY)!==saved)throw Error('SESSION_CHANGED_IN_ANOTHER_TAB');
   const raw=JSON.stringify({version:1,shoe:S.serializeShoe(s),ledger:C.serializeSession(l)});
   storage.setItem(STORAGE_KEY,raw);saved=raw;
  }
  stock=s;ledger=l;
 }
 if(saved===null||replace)persist(stock,ledger);
 const view=()=>{
  const v=S.publicShoe(stock),l=C.publicSession(ledger);
  const settled=ledger.events.filter(e=>e.type==='SETTLE').slice(-40);
  const history=settled.map(({proof:r})=>({roundId:r.roundId,outcome:r.result.outcome,player:r.result.playerTotal,banker:r.result.bankerTotal}));
  const last=!stock.active&&l.lastReceipt?.outcome&&settled.at(-1)?.proof;
  return {shoe:v,session:l,round:v.round??(last?projection(last):null),history,canDeal:l.round?.phase==='DRAFT',canNext:stock.active===null};
 };
 function edit(type,payload={}){persist(stock,C.editSelection(ledger,ledger.revision,{type,...payload}));return view();}
 function lock(){const x=C.lockSelection(ledger,stock,ledger.revision);persist(x.shoe,x.session);return view();}
 function advance(){const r=stock.active;if(!r)throw Error('NO_ACTIVE_ROUND');persist(S.advanceRound(stock,r.roundId,r.revision),ledger);return view();}
 function settle(){const x=C.settleSelection(ledger,stock,ledger.revision);const s=S.completeRound(x.shoe,x.shoe.active.roundId,x.shoe.active.revision);persist(s,x.session);return view();}
 function next(){if(stock.active!==null)throw Error('ROUND_IN_PROGRESS');const s=S.beginRound(stock);persist(s,C.openSelection(ledger,s,ledger.revision));return view();}
 function reset(){if(stock.active!==null)throw Error('ROUND_IN_PROGRESS');return edit('RESET');}
 function voidActive(){if(stock.active===null)return view();const x=C.voidSelection(ledger,stock,ledger.revision,'Round interrupted');persist(x.shoe,x.session);return view();}
 function recover(){if(ledger.round?.phase==='LOCKED'){while(stock.active.phase!=='RESOLVED')advance();return settle();}return view();}
 function newGame(){if(ledger.round?.phase==='LOCKED')throw Error('ROUND_IN_PROGRESS');const s=S.beginRound(S.createShoe('back-alley'));persist(s,C.openSelection(C.newSession('local-player',s.tableId),s,0));return view();}
 function history(){return localHistory(ledger);}
 return Object.freeze({view,edit,lock,advance,settle,next,reset,voidActive,recover,newGame,history});
}
// Dialogue deliberately takes no shoe, deck, result history or private authority state.
export function participantDialogue(outcome){
 if(!['PLAYER','BANKER','TIE'].includes(outcome))return [];
 return [{name:'Racket Raccoon',text:'That round is in the books.'},{name:'Prickly Pete',text:outcome==='TIE'?'Even this time.':'Nice dealing, Jack.'},{name:'Skunky Brewster',text:'Every round is a fresh decision.'}];
}
export const points=cards=>cards.reduce((n,c)=>n+E.cardValue(c.rank),0)%10;
export const chips=C.formatChips;
export const denominations=C.DENOMINATIONS;
export const route=Object.freeze({id:'baccarat',title:"Catastrophe Jack's Back Alley Baccarat",href:'/games/baccarat/',returnHref:'/games',catalogueStatus:'planned',mode:'local-interface-preview'});
