import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {mountEuchreTable} from './euchre-ui.js';
import {mountRoomChat} from './classic-room-chat.js';
import {EU_DECK} from './euchre-local.js';
import {EU_SUITS} from './euchre-art.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
const statuses=['active','finished','resigned','timed_out','cancelled'];
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
export function normalizeEuchreSession(r,id){
 const s=r?.data?.session,v=s?.privateView;
 if(r?.status!==200||!safe(r)||!isSubjectID(id)||s?.id!==id||!isSubjectID(s.roomId)||s.gameId!=='euchre'||s.seatCount!==4||!integer(s.viewerSeat,0,3)||!integer(s.sequence,1,Number.MAX_SAFE_INTEGER)||!statuses.includes(s.status)||!v)return null;
 const keys=['seat','team','teams','round','revision','dealer','turn','phase','hand','handCounts','upcard','trump','maker','alone','trick','completed','tricks','scores','legal','target','winner'];
 if(Object.keys(v).some(k=>!keys.includes(k))||v.seat!==s.viewerSeat||v.team!==v.seat%2||JSON.stringify(v.teams)!=='[0,1,0,1]'||v.target!==10||!integer(v.round,1,1000000)||!integer(v.revision,0,8192)||!integer(v.dealer,0,3)||!integer(v.maker,-1,3)||typeof v.alone!=='boolean'||!['bid-first','bid-second','discard','play','redeal','hand-over','finished'].includes(v.phase))return null;
 if(!Array.isArray(v.hand)||!Array.isArray(v.handCounts)||v.handCounts.length!==4||v.handCounts.some(n=>!integer(n,0,6))||v.hand.length!==v.handCounts[v.seat]||v.hand.some(c=>!EU_DECK.includes(c))||new Set(v.hand).size!==v.hand.length||v.upcard!==''&&!EU_DECK.includes(v.upcard)||v.trump!==''&&!EU_SUITS.includes(v.trump))return null;
 const trick=v.trick??[],completed=v.completed??[],legal=v.legal??[];
 if(!Array.isArray(trick)||!Array.isArray(completed)||completed.length>5||!Array.isArray(legal)||legal.length>13)return null;
 const validPlay=p=>p&&Object.keys(p).every(k=>['seat','card'].includes(k))&&integer(p.seat,0,3)&&EU_DECK.includes(p.card);
 if(![trick,...completed].every(t=>Array.isArray(t)&&t.length<=4&&t.every(validPlay)))return null;
 if(!Array.isArray(v.scores)||v.scores.length!==2||v.scores.some(n=>!integer(n,0,13))||!Array.isArray(v.tricks)||v.tricks.length!==2||v.tricks.some(n=>!integer(n,0,5)))return null;
 if(s.status==='active'&&(!integer(v.turn,0,3)||v.turn!==s.turnSeat||v.phase==='finished')||legal.length&&v.turn!==v.seat)return null;
 if(legal.some(m=>!m||Object.keys(m).some(k=>!['type','revision','suit','card','alone'].includes(k))||m.revision!==v.revision||!['pass','call','discard','play','next-hand'].includes(m.type)||m.type==='call'&&!EU_SUITS.includes(m.suit)||['discard','play'].includes(m.type)&&!v.hand.includes(m.card)))return null;
 const terminal=s.status!=='active';
 return {id,roomId:s.roomId,seat:s.viewerSeat,sequence:s.sequence,status:s.status,view:{...v,trick,completed,legal:terminal?[]:legal,phase:terminal?'finished':v.phase,turn:terminal?-1:v.turn,hand:terminal?[]:v.hand,announcement:''}};
}
export function mountEuchreNetwork(root,id,{win=window,fetchImpl=fetch}={}){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),storage=win.localStorage;
 let disposed=false,busy=false,timer=null,actor=null,session=null,table=null,chat=null,pending=null;
 const current=()=>!disposed&&root.isConnected&&new URLSearchParams(win.location.search).get('session')===id;
 const principal=async()=>{const r=await client.request('/v1/me'),p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error('Identity unavailable');return p.subject;};
 const key=who=>'eu.pending.v1:'+who+':'+id;
 const clear=message=>{chat?.destroy();chat=null;table?.dispose();table=null;session=null;root.textContent=message;};
 const load=(who,seat)=>{try{const p=JSON.parse(storage.getItem(key(who)));return p?.actor===who&&p.id===id&&p.seat===seat&&isSubjectID(p.body?.requestId)&&integer(p.body.expectedSequence,2,Number.MAX_SAFE_INTEGER)&&p.body.action==='move'&&['pass','call','discard','play','next-hand'].includes(p.body.move?.type)?p.body:null;}catch{return null;}};
 const forget=(who,body)=>{try{const saved=JSON.parse(storage.getItem(key(who)));if(saved?.body?.requestId===body.requestId)storage.removeItem(key(who));}catch{}};
 async function send(body,who,seat){
  if(await principal()!==who||!current())throw Error('Identity changed');
  const r=await client.request('/v1/classic-sessions/'+id+'/action',{method:'POST',body});
  if(await principal()!==who||!current())throw Error('Identity changed');
  const next=normalizeEuchreSession(r,id),ack=r.data?.acknowledgement;
  if(next&&next.seat===seat&&next.sequence>=body.expectedSequence&&ack?.requestId===body.requestId&&ack.sequence===body.expectedSequence){forget(who,body);return next;}
  if([400,403,409].includes(r.status)){forget(who,body);return null;}
  throw Error('Action awaiting recovery');
 }
 async function read(){
  const who=await principal();if(!current())return;
  if(actor&&who!==actor)clear('Account changed. Reconnecting.');
  actor=who;
  let next=normalizeEuchreSession(await client.request('/v1/classic-sessions/'+id),id);
  if(!next||!current())throw Error('Session unavailable');
  const rr=await client.request('/v1/classic-rooms/'+next.roomId),room=rr.status===200&&safe(rr)?normalizeClassicRoom(rr.data.room,true):null;
  if(!room||room.gameId!=='euchre'||room.id!==next.roomId||room.seats[next.seat]?.controller!=='human'||room.seats[next.seat]?.subject!==who||await principal()!==who||!current())throw Error('Room access denied');
  if(session&&(next.sequence<session.sequence||next.seat!==session.seat))throw Error('Stale session');
  const recovery=load(who,next.seat);
  if(recovery&&!pending){const accepted=await send(recovery,who,next.seat);if(accepted)next=accepted;else next=normalizeEuchreSession(await client.request('/v1/classic-sessions/'+id),id);}
  if(!next||next.seat!==room.seats.find(s=>s.controller==='human'&&s.subject===who)?.index||await principal()!==who||!current())throw Error('Session unavailable');
  const players=room.seats.map(s=>({name:s.controller==='bot'?'Computer · '+s.difficulty:s.subject===who?'You':'Player '+(s.index+1)}));
  const previousSequence=session?.sequence,previous=session?.view;const v=next.view;let announcement='';if(previous&&next.sequence>previousSequence){if(v.trump&&(!previous.trump||previous.round!==v.round))announcement=v.trump.toUpperCase()+' ARE TRUMP'+(v.alone?' · GOING ALONE':'');if(v.round===previous.round&&v.completed.length>previous.completed.length){const team=v.tricks[0]>previous.tricks[0]?0:1;announcement='TRICK WON — TEAM '+(team+1);const delta=v.scores.map((score,i)=>score-previous.scores[i]);const scored=delta.findIndex(x=>x>0);if(scored>=0)announcement+=' · '+(scored!==v.maker%2?'EUCHRED! — 2 POINTS':delta[scored]===4?'LONER! — 4 POINTS':delta[scored]===2?'MARCH! — 2 POINTS':'1 POINT');}if(v.phase==='redeal')announcement='REDEAL';}next.view={...v,players,online:true,announcement};session=next;
  if(!table){table=mountEuchreTable(root,{view:next.view,submit});chat=mountRoomChat(root.querySelector('[data-eu-room-chat]'),{client,roomId:next.roomId,actor:who,principal,win});}
  else if(next.sequence!==previousSequence)table.update(next.view);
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
    const k='eu.rematch.v1:'+who+':'+id;let requestId=storage.getItem(k);if(!isSubjectID(requestId)){requestId=win.crypto.randomUUID();storage.setItem(k,requestId);}
    if(await principal()!==who||!current())throw Error('Identity changed');
    const r=await client.request('/v1/classic-sessions/'+id+'/rematch',{method:'POST',body:{requestId}});
    const room=r.status===201&&safe(r)&&r.data.playable===false?normalizeClassicRoom(r.data.room,true):null;
    if(!room||room.gameId!=='euchre'||room.host!==who||await principal()!==who||!current())throw Error('Rematch not confirmed');
    win.location.assign('/games/rooms/'+room.id);return;
   }
   if(before.status!=='active'||before.view.turn!==before.seat||!['pass','call','discard','play','next-hand'].includes(move.type))throw Error('Action unavailable');
   const outstanding=load(who,before.seat);
   if(outstanding){await send(outstanding,who,before.seat);await read();throw Error('Previous action reconciled; select from the current state');}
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
