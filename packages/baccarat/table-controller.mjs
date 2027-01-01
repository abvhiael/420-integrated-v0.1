// BAC-06 single-seat interface authority adapter. No persistence or multiplayer transport.
import * as E from './engine.mjs';
import * as S from './shoe.mjs';
import * as C from './chips.mjs';
export function createTable({shoe=S.createShoe('back-alley')}={}){
 let stock=S.beginRound(shoe),ledger=C.openSelection(C.newSession('local-player',stock.tableId),stock,0),last=null,history=[];
 const view=()=>{const v=S.publicShoe(stock),l=C.publicSession(ledger);return {shoe:v,session:l,round:v.round??last,history:history.slice(),canDeal:l.round?.phase==='DRAFT',canNext:stock.active===null};};
 function edit(type,payload={}){ledger=C.editSelection(ledger,ledger.revision,{type,...payload});return view();}
 function lock(){const x=C.lockSelection(ledger,stock,ledger.revision);ledger=x.session;stock=x.shoe;return view();}
 function advance(){const r=stock.active;stock=S.advanceRound(stock,r.roundId,r.revision);return view();}
 function settle(){const x=C.settleSelection(ledger,stock,ledger.revision);ledger=x.session;stock=x.shoe;last=S.publicShoe(stock).round;history.push({roundId:last.roundId,outcome:last.result.outcome,player:last.result.playerTotal,banker:last.result.bankerTotal});if(history.length>40)history.shift();stock=S.completeRound(stock,stock.active.roundId,stock.active.revision);return view();}
 function next(){if(stock.active!==null)throw Error('ROUND_IN_PROGRESS');stock=S.beginRound(stock);ledger=C.openSelection(ledger,stock,ledger.revision);last=null;return view();}
 function reset(){if(stock.active!==null)throw Error('ROUND_IN_PROGRESS');ledger=C.editSelection(ledger,ledger.revision,{type:'RESET'});return view();}
 function voidActive(){if(stock.active===null)return view();const x=C.voidSelection(ledger,stock,ledger.revision,'Round interrupted');ledger=x.session;stock=x.shoe;last=null;return view();}
 return Object.freeze({view,edit,lock,advance,settle,next,reset,voidActive});
}
export const points=cards=>cards.reduce((n,c)=>n+E.cardValue(c.rank),0)%10;
export const chips=C.formatChips;
export const denominations=C.DENOMINATIONS;
export const route=Object.freeze({id:'baccarat',title:"Catastrophe Jack's Back Alley Baccarat",href:'/games/baccarat/',returnHref:'/games',catalogueStatus:'planned',mode:'local-interface-preview'});
