import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {mountDominoesTable,dominoesLegalView} from './dominoes-ui.js';
import {mountDominoesLifecycle} from './dominoes-lifecycle.js';
import {normalizeClassicRoom} from './classic-rooms.js';
const safe=r=>r?.status===200&&r.data?.onChain===false&&r.data?.wager===false&&r.data?.rewards===false;
export function normalizeDominoesSession(r,id){
 const s=r?.data?.session,v=s?.privateView,c=v?.config;
 if(!safe(r)||!isSubjectID(id)||!s||s.id!==id||!isSubjectID(s.roomId)||s.gameId!=='dominoes'||![2,3,4].includes(s.seatCount)||!Number.isSafeInteger(s.sequence)||s.sequence<1||!Number.isInteger(s.viewerSeat)||s.viewerSeat<0||s.viewerSeat>=s.seatCount||!['active','finished','resigned','timed_out','cancelled'].includes(s.status))return null;
 if(!c||c.seatCount!==s.seatCount||!['block','draw','all-fives'].includes(c.variant)||![50,100,150,200,250].includes(c.target)||typeof c.partnerships!=='boolean'||c.partnerships&&c.seatCount!==4||!['playing','round-over','finished'].includes(v.phase)||!Array.isArray(v.board)||!Array.isArray(v.endpoints)||!Array.isArray(v.handCounts)||v.handCounts.length!==c.seatCount||v.handCounts.some(n=>!Number.isInteger(n)||n<0||n>28)||!Number.isInteger(v.boneyardCount)||v.boneyardCount<0||v.boneyardCount>28||!Array.isArray(v.scores)||v.scores.length!==(c.partnerships?2:c.seatCount)||!Number.isInteger(v.round)||v.round<1||Object.hasOwn(v,'hands')||Object.hasOwn(v,'boneyard')||Object.hasOwn(v,'seed'))return null;
 const hand=v.hand??[];
 if(!Array.isArray(hand)||hand.length!==v.handCounts[s.viewerSeat]||v.board.length+v.boneyardCount+v.handCounts.reduce((a,b)=>a+b,0)!==28)return null;
 const tiles=[...hand,...v.board.map(p=>p?.tile)];
 if(tiles.some(t=>!Number.isInteger(t?.low)||!Number.isInteger(t?.high)||t.low<0||t.high>6||t.low>t.high)||new Set(tiles.map(t=>t.low+':'+t.high)).size!==tiles.length)return null;
 if(s.status==='active'&&v.turn!==s.turnSeat)return null;
 return {id,roomId:s.roomId,seat:s.viewerSeat,sequence:s.sequence,status:s.status,winnerSeat:s.winnerSeat,view:{...v,hand}};
}
export function mountDominoesNetwork(root,id,{win=window,fetchImpl=fetch}={}){
 const client=createAccountSocialClient({enabled:true,fetchImpl});
 const storage=win.localStorage;
 const key=(who)=>'dm.pending.v1:'+who+':'+id;
 const load=(who,seat)=>{try{const p=JSON.parse(storage.getItem(key(who)));return p?.actor===who&&p.id===id&&p.seat===seat&&isSubjectID(p.body?.requestId)&&Number.isSafeInteger(p.body.expectedSequence)&&p.body.expectedSequence>=2&&['move','resign'].includes(p.body.action)?p.body:null;}catch{return null;}};
 const forget=who=>storage.removeItem(key(who));
 let disposed=false,busy=false,timer=null,actor=null,session=null,table=null,pending=null,lifecycle=null;
 const principal=async()=>{const r=await client.request('/v1/me');const p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error('Identity unavailable');return p.subject;};
 const clear=message=>{table?.dispose();table=null;lifecycle=null;session=null;root.textContent=message;};
 const current=()=>!disposed&&root.isConnected&&new URLSearchParams(win.location.search).get('session')===id;
 async function recover(who,next){const body=load(who,next.seat);if(!body)return next;if(await principal()!==who||!current())throw Error('Identity changed');const r=await client.request('/v1/classic-sessions/'+id+'/action',{method:'POST',body});if(!current()||await principal()!==who)throw Error('Identity changed');const ack=r.data?.acknowledgement,accepted=normalizeDominoesSession(r,id);if(accepted&&accepted.seat===next.seat&&ack?.requestId===body.requestId&&ack.sequence===body.expectedSequence){forget(who);return accepted;}if(r.status===409&&next.sequence>=body.expectedSequence){forget(who);return next;}throw Error('Pending action awaiting recovery');}
 function schedule(){win.clearTimeout(timer);if(current())timer=win.setTimeout(refresh,1500);}
 async function read(){
  const who=await principal();if(!current())return;
  if(actor&&who!==actor){pending=null;clear('Account changed. Reconnecting.');}
  actor=who;
  const r=await client.request('/v1/classic-sessions/'+id);
  if(!current())return;
  let next=normalizeDominoesSession(r,id);if(!next)throw Error('Session unavailable');
  const roomResult=await client.request('/v1/classic-rooms/'+next.roomId);
  const room=safe(roomResult)?normalizeClassicRoom(roomResult.data.room,true):null;
  if(!room||room.gameId!=='dominoes'||room.id!==next.roomId||room.seats[next.seat]?.subject!==actor||room.seats[next.seat]?.controller!=='human')throw Error('Room access denied');
  if(await principal()!==who||!current())throw Error('Identity changed');
  if(session&&(next.sequence<session.sequence||next.seat!==session.seat))throw Error('Stale session');
  if(!pending)next=await recover(who,next);
  const players=room.seats.map(s=>({name:s.controller==='bot'?'Computer · '+s.difficulty:s.subject===actor?'You':'Player '+(s.index+1)}));
  session=next;
  if(next.status!=='active'&&next.view.phase!=='finished'){clear('Match ended: '+next.status);session=next;}
  if(!table&&(next.status==='active'||next.view.phase==='finished'))table=mountDominoesTable(root,{view:next.view,seat:next.seat,players,submit,roomChat:{client,roomId:next.roomId,actor,principal,win}});
  else table?.update(next.view);
  lifecycle=mountDominoesLifecycle(root,{session:next,actor,client,principal,current,win,submit:kind=>submit(null,kind),previous:lifecycle});
  return next;
 }
 async function refresh(){if(!current()||busy)return;busy=true;try{await read();}catch{if(current())clear('Match unavailable. Reconnecting…');}finally{busy=false;schedule();}}
 async function submit(move,kind='move'){
  if(busy||!current()||!session||session.status!=='active'||pending)throw Error('Action unavailable');
  const before=session,who=actor;
  if(kind==='move'&&!dominoesLegalView(before.view,before.seat).some(m=>JSON.stringify(m)===JSON.stringify(move)))throw Error('Illegal action');
  busy=true;win.clearTimeout(timer);
  pending={requestId:win.crypto.randomUUID(),expectedSequence:before.sequence+1,action:kind,...(kind==='move'?{move}:{})};
  try{
   storage.setItem(key(who),JSON.stringify({actor:who,id,seat:before.seat,body:pending}));
   if(await principal()!==who||!current())throw Error('Identity changed');
   const r=await client.request('/v1/classic-sessions/'+id+'/action',{method:'POST',body:pending});
   const ack=r.data?.acknowledgement;
   const accepted=normalizeDominoesSession(r,id);
   if(r.status===400||r.status===403||r.status===409){if(await principal()===who)forget(who);}
   if(!accepted||ack?.requestId!==pending.requestId||ack.sequence!==pending.expectedSequence)throw Error('Action not confirmed');
   if(await principal()!==who||!current())throw Error('Identity changed');forget(who);
   const next=await read();if(!next||next.sequence<accepted.sequence)throw Error('Action not synchronized');
   return next.view;
  }catch(e){if(current())clear('Checking authoritative match state…');throw e;}
  finally{pending=null;busy=false;schedule();}
 }
 win.addEventListener('online',refresh);win.addEventListener('offline',refresh);
 void refresh();
 return {dispose(){disposed=true;win.removeEventListener('online',refresh);win.removeEventListener('offline',refresh);win.clearTimeout(timer);table?.dispose();table=null;session=null;actor=null;pending=null;}};
}
