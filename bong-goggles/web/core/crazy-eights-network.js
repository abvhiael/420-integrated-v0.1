import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {mountCrazyEightsTable} from './crazy-eights-ui.js';
import {mountRoomChat} from './classic-room-chat.js';
import {DECK,SUITS} from './crazy-eights-engine.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
const statuses=['active','finished','resigned','timed_out','cancelled'];
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
export function normalizeCrazyEightsSession(r,id){
 const s=r?.data?.session,v=s?.privateView;
 if(r?.status!==200||!safe(r)||!isSubjectID(id)||s?.id!==id||!isSubjectID(s.roomId)||s.gameId!=='crazy-eights'||!integer(s.seatCount,2,4)||!integer(s.viewerSeat,0,s.seatCount-1)||!integer(s.sequence,1,Number.MAX_SAFE_INTEGER)||!statuses.includes(s.status)||!v)return null;
 const keys=['hand','handCounts','turn','seat','topDiscard','activeSuit','stockCount','recyclable','discardCount','phase','outcome','legal','scores','direction','pendingDraw','announcement'];
 if(Object.keys(v).some(k=>!keys.includes(k))||v.seat!==s.viewerSeat||!Array.isArray(v.hand)||!Array.isArray(v.handCounts)||v.handCounts.length!==s.seatCount||v.handCounts.some(n=>!integer(n,0,52))||v.hand.length!==v.handCounts[s.viewerSeat]||!integer(v.stockCount,0,52)||!integer(v.discardCount,1,52)||v.recyclable!==(v.discardCount>1)||v.handCounts.reduce((a,b)=>a+b,0)+v.stockCount+v.discardCount!==52)return null;
 if(v.direction!==undefined&&![1,-1].includes(v.direction)||v.pendingDraw!==undefined&&(!integer(v.pendingDraw,0,8)||v.pendingDraw%2!==0)||v.announcement!==undefined&&!['','+2 cards','+4 cards','+6 cards','+8 cards','+5 cards','miss a turn','reverse direction'].includes(v.announcement))return null;
 if(!DECK.includes(v.topDiscard)||[...v.hand].some(c=>!DECK.includes(c))||new Set([...v.hand,v.topDiscard]).size!==v.hand.length+1||!['play','choose-suit','complete'].includes(v.phase)||!Array.isArray(v.legal)||new Set(v.legal).size!==v.legal.length||v.legal.some(c=>!v.hand.includes(c))||!Array.isArray(v.scores)||v.scores.length!==s.seatCount||v.scores.some(n=>!integer(n,0,1)))return null;
 if(v.activeSuit!==''&&!SUITS.includes(v.activeSuit)||v.phase==='play'&&!SUITS.includes(v.activeSuit)||v.phase==='choose-suit'&&v.activeSuit!==''||s.status==='active'&&(v.phase==='complete'||v.turn!==s.turnSeat||!integer(v.turn,0,s.seatCount-1))||v.phase==='complete'&&v.turn!==-1||v.legal.length&&(v.phase!=='play'||v.turn!==s.viewerSeat))return null;
 if(v.phase==='complete'&&(!v.outcome||!['win','draw'].includes(v.outcome.type)||v.outcome.type==='win'&&(!integer(v.outcome.seat,0,s.seatCount-1)||v.handCounts[v.outcome.seat]!==0||v.outcome.seat!==s.winnerSeat)))return null;
 if(v.phase!=='complete'&&v.outcome!==null)return null;
 const terminal=s.status!=='active';
 return {id,roomId:s.roomId,seat:s.viewerSeat,sequence:s.sequence,status:s.status,view:{...v,phase:terminal?'complete':v.phase,turn:terminal?-1:v.turn,legal:terminal?[]:v.legal,hand:terminal?[]:v.hand,outcome:terminal?(s.winnerSeat!=null?{type:'win',seat:s.winnerSeat}:{type:'draw'}):null}};
}
export function mountCrazyEightsNetwork(root,id,{win=window,fetchImpl=fetch}={}){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),storage=win.sessionStorage;
 let disposed=false,busy=false,timer=null,actor=null,session=null,table=null,chat=null,pending=null;
 const current=()=>!disposed&&root.isConnected&&new URLSearchParams(win.location.search).get('session')===id;
 const principal=async()=>{const r=await client.request('/v1/me'),p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error('Identity unavailable');return p.subject;};
 const key=who=>'ce.pending.v1:'+who+':'+id;
 const clear=message=>{chat?.destroy();chat=null;table?.dispose();table=null;session=null;root.textContent=message;};
 const load=(who,seat)=>{try{const p=JSON.parse(storage.getItem(key(who)));return p?.actor===who&&p.id===id&&p.seat===seat&&isSubjectID(p.body?.requestId)&&integer(p.body.expectedSequence,2,Number.MAX_SAFE_INTEGER)&&p.body.action==='move'&&['play','draw','pass','choose-suit'].includes(p.body.move?.type)?p.body:null;}catch{return null;}};
 const forget=who=>storage.removeItem(key(who));
 async function send(body,who,seat){
  if(await principal()!==who||!current())throw Error('Identity changed');
  const r=await client.request('/v1/classic-sessions/'+id+'/action',{method:'POST',body});
  if(await principal()!==who||!current())throw Error('Identity changed');
  const next=normalizeCrazyEightsSession(r,id),ack=r.data?.acknowledgement;
  if(next&&next.seat===seat&&next.sequence>=body.expectedSequence&&ack?.requestId===body.requestId&&ack.sequence===body.expectedSequence){forget(who);return next;}
  if([400,403,409].includes(r.status)){forget(who);return null;}
  throw Error('Action awaiting recovery');
 }
 async function read(){
  const who=await principal();if(!current())return;
  if(actor&&who!==actor)clear('Account changed. Reconnecting.');
  actor=who;
  let next=normalizeCrazyEightsSession(await client.request('/v1/classic-sessions/'+id),id);
  if(!next||!current())throw Error('Session unavailable');
  const rr=await client.request('/v1/classic-rooms/'+next.roomId),room=rr.status===200&&safe(rr)?normalizeClassicRoom(rr.data.room,true):null;
  if(!room||room.gameId!=='crazy-eights'||room.id!==next.roomId||room.seats[next.seat]?.controller!=='human'||room.seats[next.seat]?.subject!==who||await principal()!==who||!current())throw Error('Room access denied');
  if(session&&(next.sequence<session.sequence||next.seat!==session.seat))throw Error('Stale session');
  const recovery=load(who,next.seat);
  if(recovery&&!pending){const accepted=await send(recovery,who,next.seat);if(accepted)next=accepted;else next=normalizeCrazyEightsSession(await client.request('/v1/classic-sessions/'+id),id);}
  if(!next||await principal()!==who||!current())throw Error('Session unavailable');
  const players=room.seats.map(s=>({name:s.controller==='bot'?'Computer · '+s.difficulty:s.subject===who?'You':'Player '+(s.index+1)}));
  next.view={...next.view,players,online:true};session=next;
  if(!table){table=mountCrazyEightsTable(root,{view:next.view,submit});chat=mountRoomChat(root.querySelector('[data-ce-room-chat]'),{client,roomId:next.roomId,actor:who,principal,win});}
  else table.update(next.view);
  return next;
 }
 function schedule(){win.clearTimeout(timer);if(current())timer=win.setTimeout(refresh,1500);}
 async function refresh(){if(busy||!current())return;busy=true;try{await read();}catch{if(current())clear('Online match unavailable. Reconnecting…');}finally{busy=false;schedule();}}
 async function submit(move){
  if(busy||!session||!current())throw Error('Action unavailable');
  busy=true;win.clearTimeout(timer);const who=actor,before=session;
  try{
   if(move.type==='rematch'){
    if(before.status==='active')throw Error('Match not complete');
    const k='ce.rematch.v1:'+who+':'+id;let requestId=storage.getItem(k);if(!isSubjectID(requestId)){requestId=win.crypto.randomUUID();storage.setItem(k,requestId);}
    if(await principal()!==who||!current())throw Error('Identity changed');
    const r=await client.request('/v1/classic-sessions/'+id+'/rematch',{method:'POST',body:{requestId}});
    const room=r.status===201&&safe(r)&&r.data.playable===false?normalizeClassicRoom(r.data.room,true):null;
    if(!room||room.gameId!=='crazy-eights'||room.host!==who||await principal()!==who||!current())throw Error('Rematch not confirmed');
    win.location.assign('/games/rooms/'+room.id);return;
   }
   if(before.status!=='active'||before.view.turn!==before.seat||!['play','draw','pass','choose-suit'].includes(move.type))throw Error('Action unavailable');
   pending={requestId:win.crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move};
   storage.setItem(key(who),JSON.stringify({actor:who,id,seat:before.seat,body:pending}));
   const accepted=await send(pending,who,before.seat);if(!accepted)throw Error('Action rejected');
   const next=await read();if(!next||next.sequence<accepted.sequence)throw Error('Action not synchronized');return next.view;
  }catch(e){if(current())clear('Checking authoritative match state…');throw e;}
  finally{pending=null;busy=false;schedule();}
 }
 win.addEventListener('online',refresh);win.addEventListener('offline',refresh);void refresh();
 return {dispose(){disposed=true;win.clearTimeout(timer);win.removeEventListener('online',refresh);win.removeEventListener('offline',refresh);clear('');actor=null;pending=null;}};
}
