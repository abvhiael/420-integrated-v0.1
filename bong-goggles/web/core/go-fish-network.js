import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {GF_RANKS,GF_SUITS} from './go-fish-art.js';
import {renderGoFishTabletop} from './go-fish-tabletop.js';
const FORMATS={'best-of-1':1,'best-of-3':3,'best-of-5':5};
import {mountRoomChat} from './classic-room-chat.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
const statuses=['active','finished','resigned','timed_out','cancelled'];
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
const card=c=>typeof c==='string'&&c.split(':').length===2&&GF_RANKS.includes(c.split(':')[0])&&GF_SUITS.includes(c.split(':')[1]);
export function normalizeGoFishSession(r,id){
 const s=r?.data?.session,v=s?.privateView;
 if(r?.status!==200||!safe(r)||!isSubjectID(id)||s?.id!==id||!isSubjectID(s.roomId)||s.gameId!=='go-fish'||!integer(s.seatCount,2,4)||!integer(s.viewerSeat,0,s.seatCount-1)||!integer(s.sequence,1,Number.MAX_SAFE_INTEGER)||!statuses.includes(s.status)||!v)return null;
 const keys=['seat','variant','players','revision','game','bestOf','phase','betweenGames','turn','hand','sizes','books','pondCount','scores','wins','winner'];
 if(Object.keys(v).some(k=>!keys.includes(k))||v.seat!==s.viewerSeat||v.players!==s.seatCount||!Object.hasOwn(FORMATS,v.variant)||v.bestOf!==FORMATS[v.variant]||!integer(v.game,1,v.bestOf)||!integer(v.revision,0,8192)||!['active','finished'].includes(v.phase)||typeof v.betweenGames!=='boolean'||!integer(v.pondCount,0,52))return null;
 if(!Array.isArray(v.sizes)||v.sizes.length!==v.players||v.sizes.some(n=>!integer(n,0,52))||!Array.isArray(v.books)||v.books.length!==v.players||v.books.some(b=>!Array.isArray(b)||b.some(x=>!GF_RANKS.includes(x))))return null;
 const hand=v.hand??[];if(!Array.isArray(hand)||hand.length!==v.sizes[v.seat]||hand.some(c=>!card(c))||new Set(hand).size!==hand.length)return null;
 const books=v.books.flat();if(new Set(books).size!==books.length||hand.some(c=>books.includes(c.split(':')[0]))||v.sizes.reduce((a,b)=>a+b,0)+v.pondCount+4*books.length!==52)return null;
 if(!Array.isArray(v.wins)||v.wins.length!==v.players||v.wins.some(n=>!integer(n,0,v.game))||!Array.isArray(v.scores)||v.scores.length!==v.players||v.scores.some((n,i)=>n!==v.books[i].length))return null;
 if(s.status==='active'&&(v.phase!=='active'||v.turn!==s.turnSeat||!integer(v.turn,0,v.players-1)||s.winnerSeat!=null))return null;
 if(s.status==='finished'&&(v.phase!=='finished'||v.turn!==-1||books.length!==13||v.winner!==s.winnerSeat))return null;
 if(s.winnerSeat!=null&&!integer(s.winnerSeat,0,v.players-1))return null;
 return {id,roomId:s.roomId,seat:s.viewerSeat,sequence:s.sequence,status:s.status,view:{...v,hand,turn:s.status==='active'?v.turn:null,phase:s.status==='active'?'active':'finished',winner:s.winnerSeat??null}};
}
function mountTable(board,{view,seats,seat,submit}){
 let state=view,rank=null,target=null,busy=false,notice='',dead=false;const doc=board.ownerDocument;
 const el=(tag,text,cls)=>{const n=doc.createElement(tag);if(text)n.textContent=text;if(cls)n.className=cls;return n;};
 function render(){if(dead)return;const v=state,can=!busy&&v.phase==='active'&&v.turn===seat,ask=can&&!v.betweenGames;
 const frame=el('div',null,'gf-local-frame');frame.dataset.revision=String(v.revision);frame.dataset.phase=v.phase;frame.dataset.turn=String(v.turn);
 const bar=el('div',null,'gf-local-bar');bar.append(el('span','Online match · game '+v.game+'/'+v.bestOf+' · '+(v.phase==='active'?'Player '+(v.turn+1)+' turn':v.winner===null?'Match ended · tie or cancellation':'Player '+(v.winner+1)+' wins')));const a=el('a','My Games');a.href='/account/games';bar.append(a,el('span',notice));frame.append(bar);
 const btn=(label,fn)=>{const n=el('button',label,'gf-button');n.type='button';n.disabled=busy;n.addEventListener('click',fn);return n;};
 const act=async move=>{if(busy)return;busy=true;render();try{await submit(move);notice='Action confirmed';}catch{notice='Action not confirmed; checking match state';}finally{busy=false;render();}};
 if(can&&v.betweenGames)bar.append(btn('Next game',()=>act({type:'next-game',revision:v.revision})));
 if(v.phase==='finished')bar.append(btn('Rematch',()=>act({type:'rematch'})));
 const root=el('div',null,'gf-local-table');frame.append(root);
 const players=seats.map((level,i)=>({id:String(i),name:'Player '+(i+1)+' · '+level,connected:true,cardCount:v.sizes[i],books:v.books[i],...(i===seat?{hand:v.hand.map(c=>{const [rank,suit]=c.split(':');return {rank,suit}})}:{})}));
 const actions={};if(ask){actions.selectCard=c=>{rank=c.rank;render()};actions.selectPlayer=id=>{const n=Number(id);if(n!==seat&&v.sizes[n]>0){target=n;render()}};actions.cancel=()=>{rank=null;target=null;render()};if(rank&&target!==null&&v.sizes[target]>0&&v.hand.some(c=>c.startsWith(rank+':')))actions.ask=()=>act({type:'ask',revision:v.revision,target,rank});}
 renderGoFishTabletop(root,{players,localPlayerId:String(seat),turnPlayerId:String(v.turn),pondCount:v.pondCount,banner:notice||'Authoritative match',messages:[]},actions);
 root.querySelector('.gf-chat')?.remove();for(const n of root.querySelectorAll('.gf-card-button'))n.setAttribute('aria-pressed',String(!!rank&&n.getAttribute('aria-label').startsWith('Select '+rank+' of ')));
 bar.append(el('span','Rank: '+(rank??'—')+' · Target: '+(target===null?'—':target+1)));board.replaceChildren(frame);
 }
 render();return {update(v){if(v.revision!==state.revision){rank=null;target=null;}state=v;render()},dispose(){dead=true;board.replaceChildren()}};
}
export function mountGoFishNetwork(root,id,{win=window,fetchImpl=fetch}={}){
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
 const key=who=>'gf.pending.v1:'+who+':'+id;
 const clear=message=>{chat?.destroy();chat=null;table?.dispose();table=null;session=null;root.textContent=message;};
 const exact=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
 const validMove=m=>integer(m?.revision,0,8192)&&(m.type==='next-game'?exact(m,['type','revision']):m.type==='ask'&&exact(m,['type','revision','target','rank'])&&integer(m.target,0,3)&&GF_RANKS.includes(m.rank));
 const load=(who,seat)=>{try{const raw=storage.getItem(key(who));if(!raw)return null;if(raw.length>1024){storage.removeItem(key(who));return null;}const p=JSON.parse(raw);if(exact(p,['actor','id','seat','body'])&&p.actor===who&&p.id===id&&p.seat===seat&&exact(p.body,['requestId','expectedSequence','action','move'])&&isSubjectID(p.body.requestId)&&integer(p.body.expectedSequence,2,Number.MAX_SAFE_INTEGER)&&p.body.action==='move'&&validMove(p.body.move))return p.body;storage.removeItem(key(who));return null;}catch{return null;}};
 const forget=(who,body)=>{try{const saved=JSON.parse(storage.getItem(key(who)));if(saved?.body?.requestId===body.requestId)storage.removeItem(key(who));}catch{}};
 async function send(body,who,seat){
  if(await principal()!==who||!current())throw Error('Identity changed');
  const r=await request('/v1/classic-sessions/'+id+'/action',{method:'POST',body});
  if(await principal()!==who||!current())throw Error('Identity changed');
  const next=normalizeGoFishSession(r,id),ack=r.data?.acknowledgement;
  if(next&&next.seat===seat&&next.sequence>=body.expectedSequence&&ack?.requestId===body.requestId&&ack.sequence===body.expectedSequence){forget(who,body);return next;}
  if([400,403,409].includes(r.status)){forget(who,body);return null;}
  throw Error('Action awaiting recovery');
 }
 async function read(){
  const who=await principal();if(!current())return;
  if(actor&&who!==actor)clear('Account changed. Reconnecting.');
  actor=who;
  let next=normalizeGoFishSession(await request('/v1/classic-sessions/'+id),id);
  if(!next||!current())throw Error('Session unavailable');
  const rr=await request('/v1/classic-rooms/'+next.roomId),room=rr.status===200&&safe(rr)?normalizeClassicRoom(rr.data.room,true):null;
  if(!room||room.gameId!=='go-fish'||room.variantId!==next.view.variant||room.id!==next.roomId||room.seats[next.seat]?.controller!=='human'||room.seats[next.seat]?.subject!==who||await principal()!==who||!current())throw Error('Room access denied');
  if(session&&next.seat!==session.seat)throw Error('Seat changed');
  const recovery=load(who,next.seat);
  if(recovery&&!pending){
   // An idempotent replay may return the historical acknowledged snapshot.
   // Keep the newer authenticated read, never replace it with that snapshot.
   const accepted=await send(recovery,who,next.seat);
   if(accepted&&accepted.sequence>=next.sequence)next=accepted;
   else if(!accepted)next=normalizeGoFishSession(await request('/v1/classic-sessions/'+id),id);
  }
  if(!next||next.roomId!==room.id||next.view.variant!==room.variantId||next.seat!==room.seats.find(s=>s.controller==='human'&&s.subject===who)?.index||await principal()!==who||!current())throw Error('Session unavailable');
  const seats=room.seats.map(s=>s.controller==='bot'?s.difficulty:s.subject===who?'you':'human');
  if(session&&(next.sequence<session.sequence||next.view.revision<session.view.revision))return session;
  const previousSequence=session?.sequence;session=next;
  if(!table){root.replaceChildren();const board=root.ownerDocument.createElement('div'),chatNode=root.ownerDocument.createElement('aside');root.classList.add('gf-network-layout');chatNode.className='gf-network-chat';root.append(board,chatNode);table=mountTable(board,{view:next.view,seats,seat:next.seat,submit});chat=mountRoomChat(chatNode,{client,roomId:next.roomId,actor:who,principal,win});}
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
    const k='gf.rematch.v1:'+who+':'+id;let requestId=storage.getItem(k);if(!isSubjectID(requestId)){requestId=win.crypto.randomUUID();storage.setItem(k,requestId);}
    if(await principal()!==who||!current())throw Error('Identity changed');
    const r=await request('/v1/classic-sessions/'+id+'/rematch',{method:'POST',body:{requestId}});
    const room=r.status===201&&safe(r)&&r.data.playable===false?normalizeClassicRoom(r.data.room,true):null;
    if(!room||room.gameId!=='go-fish'||room.host!==who||await principal()!==who||!current())throw Error('Rematch not confirmed');
    win.location.assign('/games/rooms/'+room.id);return;
   }
   if(move.revision!==before.view.revision||before.status!=='active'||before.view.turn!==before.seat||!validMove(move))throw Error('Action unavailable');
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
