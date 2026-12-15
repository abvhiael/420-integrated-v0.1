import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {FORMATS,standings} from './rollin-stoned-engine.js';
import {mountRoomChat} from './classic-room-chat.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
const statuses=['active','finished','resigned','timed_out','cancelled'];
const scoreCell=(n,i)=>n===null||integer(n,0,50)&&(i<6?n<=5*(i+1)&&n%(i+1)===0:i===8?n===0||n===25:i===9?n===0||n===30:i===10?n===0||n===40:i===12?n===0||n===50:n<=30);
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
export function normalizeRollinStonedSession(r,id){
 const s=r?.data?.session,v=s?.privateView;
 if(r?.status!==200||!safe(r)||!isSubjectID(id)||s?.id!==id||!isSubjectID(s.roomId)||s.gameId!=='rollin-stoned'||!integer(s.seatCount,2,4)||!integer(s.viewerSeat,0,s.seatCount-1)||!integer(s.sequence,1,Number.MAX_SAFE_INTEGER)||!statuses.includes(s.status)||!v)return null;
 const keys=['seat','variant','players','revision','round','phase','turn','rolls','dice','held','cards','scores','standings','winner'];
 if(Object.keys(v).some(k=>!keys.includes(k))||v.seat!==s.viewerSeat||v.players!==s.seatCount||!Object.hasOwn(FORMATS,v.variant)||!integer(v.revision,0,8192)||!integer(v.rolls,0,3)||!['active','finished'].includes(v.phase)||!Array.isArray(v.dice)||v.dice.length!==5||v.dice.some(n=>!integer(n,v.rolls?1:0,v.rolls?6:0))||!Array.isArray(v.held)||v.held.length!==5||v.held.some(h=>typeof h!=='boolean'||!v.rolls&&h))return null;
 if(!Array.isArray(v.cards)||v.cards.length!==s.seatCount||v.cards.some(cols=>!Array.isArray(cols)||cols.length!==FORMATS[v.variant]||cols.some(c=>!c||Object.keys(c).some(k=>!['cells','repeats'].includes(k))||!integer(c.repeats,0,12)||!Array.isArray(c.cells)||c.cells.length!==13||c.cells.some((n,i)=>!scoreCell(n,i))||c.repeats>0&&c.cells[12]!==50)))return null;
 if(!Array.isArray(v.scores)||v.scores.length!==s.seatCount||v.scores.some(n=>!integer(n,0,100000)))return null;
 if(s.status==='active'&&(v.phase!=='active'||!integer(v.turn,0,s.seatCount-1)||v.turn!==s.turnSeat))return null;
 if(!integer(v.round,1,79)||s.winnerSeat!=null&&!integer(s.winnerSeat,0,s.seatCount-1)||s.status==='active'&&s.winnerSeat!=null)return null;
 const terminal=s.status!=='active',ranks=standings(v);
 if(s.status==='finished'&&(v.phase!=='finished'||v.turn!==-1||v.cards.some(cols=>cols.some(c=>c.cells.some(n=>n===null)))||s.winnerSeat!==(ranks.filter(x=>x.rank===1).length===1?ranks[0].seat:null)))return null;
 if(ranks.some(x=>v.scores[x.seat]!==x.total))return null;
 const winners=s.status==='finished'?ranks.filter(x=>x.rank===1).map(x=>x.seat):s.winnerSeat==null?[]:[s.winnerSeat];
 return {id,roomId:s.roomId,seat:s.viewerSeat,sequence:s.sequence,status:s.status,view:{version:1,variant:v.variant,players:v.players,revision:v.revision,turn:terminal?null:v.turn,phase:terminal?'finished':'active',rolls:v.rolls,dice:v.rolls?v.dice:null,held:v.held,cards:v.cards,outcome:terminal?{standings:ranks,winners}:null}};
}
export function mountRollinStonedNetwork(root,id,{win=window,fetchImpl=fetch,mountTable}={}){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),storage=win.localStorage;
 let disposed=false,busy=false,reading=null,timer=null,actor=null,session=null,table=null,chat=null,pending=null;
 // Bound stalled polling and writes. An uncertain write is recovered with its
 // original persisted request ID; a timeout is never permission to invent a move.
 const request=async(path,options={})=>{
  const controller=new AbortController(),deadline=win.setTimeout(()=>controller.abort(),8000);
  try{return await client.request(path,{...options,signal:controller.signal});}
  finally{win.clearTimeout(deadline);}
 };
 const current=()=>!disposed&&root.isConnected&&new URLSearchParams(win.location.search).get('session')===id;
 const principal=async()=>{const r=await request('/v1/me'),p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error('Identity unavailable');return p.subject;};
 const key=who=>'rs.pending.v1:'+who+':'+id;
 const clear=message=>{chat?.destroy();chat=null;table?.dispose();table=null;session=null;root.textContent=message;};
 const exact=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
 const validMove=m=>integer(m?.revision,0,8192)&&(m.type==='roll'?exact(m,['type','revision']):m.type==='hold'?exact(m,['type','revision','index','held'])&&integer(m.index,0,4)&&typeof m.held==='boolean':m.type==='score'&&exact(m,['type','revision','column','category'])&&integer(m.column,0,5)&&['ones','twos','threes','fours','fives','sixes','three-kind','four-kind','full-house','small-straight','large-straight','chance','rollin-stoned'].includes(m.category));
 const load=(who,seat)=>{try{const raw=storage.getItem(key(who));if(!raw)return null;if(raw.length>1024){storage.removeItem(key(who));return null;}const p=JSON.parse(raw);if(exact(p,['actor','id','seat','body'])&&p.actor===who&&p.id===id&&p.seat===seat&&exact(p.body,['requestId','expectedSequence','action','move'])&&isSubjectID(p.body.requestId)&&integer(p.body.expectedSequence,2,Number.MAX_SAFE_INTEGER)&&p.body.action==='move'&&validMove(p.body.move))return p.body;storage.removeItem(key(who));return null;}catch{return null;}};
 const forget=(who,body)=>{try{const saved=JSON.parse(storage.getItem(key(who)));if(saved?.body?.requestId===body.requestId)storage.removeItem(key(who));}catch{}};
 async function send(body,who,seat){
  if(await principal()!==who||!current())throw Error('Identity changed');
  const r=await request('/v1/classic-sessions/'+id+'/action',{method:'POST',body});
  if(await principal()!==who||!current())throw Error('Identity changed');
  const next=normalizeRollinStonedSession(r,id),ack=r.data?.acknowledgement;
  if(next&&next.seat===seat&&next.sequence>=body.expectedSequence&&ack?.requestId===body.requestId&&ack.sequence===body.expectedSequence){forget(who,body);return next;}
  if([400,403,409].includes(r.status)){forget(who,body);return null;}
  throw Error('Action awaiting recovery');
 }
 async function read(){
  const who=await principal();if(!current())return;
  if(actor&&who!==actor)clear('Account changed. Reconnecting.');
  actor=who;
  let next=normalizeRollinStonedSession(await request('/v1/classic-sessions/'+id),id);
  if(!next||!current())throw Error('Session unavailable');
  const rr=await request('/v1/classic-rooms/'+next.roomId),room=rr.status===200&&safe(rr)?normalizeClassicRoom(rr.data.room,true):null;
  if(!room||room.gameId!=='rollin-stoned'||room.variantId!==next.view.variant||room.id!==next.roomId||room.seats[next.seat]?.controller!=='human'||room.seats[next.seat]?.subject!==who||await principal()!==who||!current())throw Error('Room access denied');
  if(session&&next.seat!==session.seat)throw Error('Seat changed');
  const recovery=load(who,next.seat);
  if(recovery&&!pending){
   // An idempotent replay may return the historical acknowledged snapshot.
   // Keep the newer authenticated read, never replace it with that snapshot.
   const accepted=await send(recovery,who,next.seat);
   if(accepted&&accepted.sequence>=next.sequence)next=accepted;
   else if(!accepted)next=normalizeRollinStonedSession(await request('/v1/classic-sessions/'+id),id);
  }
  if(!next||next.roomId!==room.id||next.view.variant!==room.variantId||next.seat!==room.seats.find(s=>s.controller==='human'&&s.subject===who)?.index||await principal()!==who||!current())throw Error('Session unavailable');
  const seats=room.seats.map(s=>s.controller==='bot'?s.difficulty:s.subject===who?'you':'human');
  if(session&&(next.sequence<session.sequence||next.view.revision<session.view.revision))return session;
  const previousSequence=session?.sequence;session=next;
  if(!table){root.replaceChildren();const board=root.ownerDocument.createElement('div'),chatNode=root.ownerDocument.createElement('aside');root.classList.add('rs-network-layout');chatNode.className='rs-room-chat';root.append(board,chatNode);table=mountTable(board,{view:next.view,seats,seat:next.seat,submit});chat=mountRoomChat(chatNode,{client,roomId:next.roomId,actor:who,principal,win});}
  else if(next.sequence!==previousSequence)table.update(next.view);
  return next;
 }
 function schedule(){win.clearTimeout(timer);if(current())timer=win.setTimeout(refresh,session?.view.phase==='active'&&session.view.turn!==session.seat?750:1500);}
 function refresh(){if(busy||reading||!current())return;reading=(async()=>{try{await read();}catch{if(current())clear('Online match unavailable. Reconnecting…');}finally{reading=null;if(!busy)schedule();}})();return reading;}
 async function submit(move){
  if(busy||!session||!current())throw Error('Action unavailable');
  busy=true;win.clearTimeout(timer);const intendedActor=actor;
  try{
   if(reading)await reading;
   if(!session||!current()||actor!==intendedActor)throw Error('Session changed');
   const who=actor,before=session;
   if(move.type==='rematch'){
    if(before.status==='active')throw Error('Match not complete');
    const k='rs.rematch.v1:'+who+':'+id;let requestId=storage.getItem(k);if(!isSubjectID(requestId)){requestId=win.crypto.randomUUID();storage.setItem(k,requestId);}
    if(await principal()!==who||!current())throw Error('Identity changed');
    const r=await request('/v1/classic-sessions/'+id+'/rematch',{method:'POST',body:{requestId}});
    const room=r.status===201&&safe(r)&&r.data.playable===false?normalizeClassicRoom(r.data.room,true):null;
    if(!room||room.gameId!=='rollin-stoned'||room.host!==who||await principal()!==who||!current())throw Error('Rematch not confirmed');
    win.location.assign('/games/rooms/'+room.id);return;
   }
   if(move.revision!==before.view.revision||before.status!=='active'||before.view.turn!==before.seat||!['roll','hold','score'].includes(move.type))throw Error('Action unavailable');
   const outstanding=load(who,before.seat);
   if(outstanding){await send(outstanding,who,before.seat);await read();throw Error('Previous action reconciled; select from the current state');}
   pending={requestId:win.crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move};
   storage.setItem(key(who),JSON.stringify({actor:who,id,seat:before.seat,body:pending}));
   const accepted=await send(pending,who,before.seat);if(!accepted)throw Error('Action rejected');
   // send() has revalidated the principal and acknowledgement. The previous
   // room membership remains bound to this session and seat. Publish the
   // accepted frame before another network round trip can stall the controls.
   if(accepted.roomId!==before.roomId||accepted.view.variant!==before.view.variant||accepted.view.revision<before.view.revision)throw Error('Action not synchronized');
   if(session&&accepted.sequence>=session.sequence&&accepted.view.revision>=session.view.revision){session=accepted;table?.update(accepted.view);}
   return session.view;
  }catch(e){
   pending=null;
   if(current()){
    try{
     const recovered=await read();
     if(recovered&&actor===intendedActor&&!load(actor,recovered.seat)&&move.type!=='rematch'&&recovered.view.revision>move.revision)return recovered.view;
    }catch{clear('Checking authoritative match state…');}
   }
   throw e;
  }
  finally{pending=null;busy=false;schedule();}
 }
 win.addEventListener('online',refresh);win.addEventListener('offline',refresh);void refresh();
 return {dispose(){disposed=true;win.clearTimeout(timer);win.removeEventListener('online',refresh);win.removeEventListener('offline',refresh);clear('');actor=null;pending=null;}};
}
