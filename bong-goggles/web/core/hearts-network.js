import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {DECK} from './hearts-engine.js';
import {heartsArt} from './hearts-art.js';
import {heartsRulesButton} from './hearts-rules.js';
import {mountRoomChat} from './classic-room-chat.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
const card=c=>DECK.includes(c);
const statuses=['active','finished','resigned','timed_out','cancelled'];
export function normalizeHeartsSession(r,id){
 const s=r?.data?.session,v=s?.privateView;
 if(r?.status!==200||!safe(r)||!isSubjectID(id)||s?.id!==id||!isSubjectID(s.roomId)||s.gameId!=='hearts'||s.seatCount!==4||!integer(s.viewerSeat,0,3)||!integer(s.sequence,1,Number.MAX_SAFE_INTEGER)||!statuses.includes(s.status)||!v)return null;
 const keys=['seat','players','revision','round','phase','turn','target','direction','hand','sizes','passed','trick','lastTrick','trickCount','broken','scores','history','legalCards','winner'];
 if(Object.keys(v).length!==keys.length||Object.keys(v).some(k=>!keys.includes(k))||v.seat!==s.viewerSeat||v.players!==4||v.target!==100||!integer(v.revision,0,8192)||!integer(v.round,1,32)||!['pass','play','between-rounds','finished'].includes(v.phase)||!['left','right','across','hold'].includes(v.direction)||typeof v.broken!=='boolean'||!integer(v.trickCount,0,13))return null;
 const hand=v.hand??[],legal=v.legalCards??[];if(!Array.isArray(hand)||hand.some(c=>!card(c))||new Set(hand).size!==hand.length||!Array.isArray(legal)||legal.some(c=>!hand.includes(c)))return null;
 if(!Array.isArray(v.sizes)||v.sizes.length!==4||v.sizes.some(n=>!integer(n,0,13))||hand.length!==v.sizes[v.seat]||!Array.isArray(v.passed)||v.passed.length!==4||v.passed.some(x=>typeof x!=='boolean')||!Array.isArray(v.scores)||v.scores.length!==4||v.scores.some(n=>!integer(n,0,125)))return null;
 const trick=t=>Array.isArray(t)&&t.length<=4&&t.every(x=>x&&Object.keys(x).length===2&&integer(x.seat,0,3)&&card(x.card))&&new Set(t.map(x=>x.seat)).size===t.length&&new Set(t.map(x=>x.card)).size===t.length&&!t.some(x=>hand.includes(x.card));
 if(!trick(v.trick)||v.trick.length>3||v.lastTrick!==null&&(!v.lastTrick||Object.keys(v.lastTrick).length!==2||!integer(v.lastTrick?.winner,0,3)||!trick(v.lastTrick.cards)||v.lastTrick.cards.length!==4)||!Array.isArray(v.history)||v.history.length>32||v.history.some(h=>!h||Object.keys(h).length!==2||!Array.isArray(h.raw)||!Array.isArray(h.points)||h.raw.length!==4||h.points.length!==4||[...h.raw,...h.points].some(n=>!integer(n,0,26))))return null;
 if(v.direction!==['left','right','across','hold'][(v.round-1)%4]||new Set(legal).size!==legal.length||v.sizes.reduce((a,b)=>a+b,0)+4*v.trickCount+v.trick.length!==52)return null;
 const ended=v.phase==='between-rounds'||v.phase==='finished',totals=[0,0,0,0];if(v.history.length!==v.round-Number(!ended))return null;
 for(const h of v.history){if(h.raw.reduce((a,b)=>a+b,0)!==26)return null;const moon=h.raw.indexOf(26);for(let i=0;i<4;i++){if(h.points[i]!== (moon<0?h.raw[i]:i===moon?0:26))return null;totals[i]+=h.points[i];}}
 if(totals.some((n,i)=>n!==v.scores[i])||v.phase!=='finished'&&v.scores.some(n=>n>=100)||v.phase==='finished'&&!v.scores.some(n=>n>=100))return null;
 if(v.phase==='pass'&&(v.trickCount!==0||v.trick.length!==0||v.sizes.some(n=>n!==13)||v.direction==='hold')||ended&&v.trickCount!==13||v.phase!=='pass'&&v.passed.some(Boolean)||legal.length>0&&(v.phase!=='play'||v.turn!==v.seat))return null;
 if(s.status==='active'&&(v.phase==='finished'||v.turn!==s.turnSeat||!integer(v.turn,0,3)||s.winnerSeat!=null))return null;
 if(s.status==='finished'&&(v.phase!=='finished'||v.turn!==-1||v.winner!==s.winnerSeat))return null;
 return {id,roomId:s.roomId,seat:s.viewerSeat,sequence:s.sequence,status:s.status,view:{...v,hand,legalCards:legal,turn:s.status==='active'?v.turn:null,phase:s.status==='active'?v.phase:'finished',winner:s.winnerSeat??null}};
}
function mountTable(board,{view,seats,seat,submit}){
 let state=view,selected=new Set(),busy=false,notice='',dead=false,confirmResign=false;const doc=board.ownerDocument;
 const el=(tag,text,cls)=>{const n=doc.createElement(tag);if(text!=null)n.textContent=text;if(cls)n.className=cls;return n;};
 const avatars=['benny-beaver','marigold-marten','racket-raccoon','prairie-dawn'];
 function render(){if(dead)return;const v=state,can=!busy&&v.phase!=='finished'&&v.turn===seat;
 const frame=el('div',null,'hr-preview hr-local-game hr-network-frame');frame.dataset.revision=String(v.revision);frame.dataset.phase=v.phase;frame.dataset.turn=String(v.turn);
 const bar=el('div',null,'hr-nav');bar.append(el('strong','Online Hearts · Round '+v.round+' · target '+v.target));const a=el('a','My Games');a.href='/account/games';bar.append(a,el('span',notice));const logo=el('img',null,'hr-game-logo');logo.src=heartsArt('hearts-logo.png');logo.alt='Hearts';logo.width=1448;logo.height=1086;bar.prepend(logo);bar.append(heartsRulesButton(doc));frame.append(bar);
 const btn=(label,fn,disabled=false)=>{const n=el('button',label,'hr-button');n.type='button';n.disabled=busy||disabled;n.addEventListener('click',fn);return n;};
 const act=async move=>{if(busy)return;busy=true;render();try{await submit(move);notice='Action confirmed';}catch{notice='Action not confirmed; checking match state';}finally{busy=false;render();}};
 const picture=(c,interactive=false)=>{const [rank,suit]=c.split(':');const label=({a:'Ace',j:'Jack',q:'Queen',k:'King'}[rank]??rank)+' of '+suit;const fig=el('figure',null,'hr-card'),img=el('img');img.src=heartsArt('card-'+suit+'-'+rank+'.png');img.alt=label;if(interactive){const b=btn('',()=>{if(v.phase==='pass'){if(selected.has(c))selected.delete(c);else if(selected.size<3)selected.add(c);render()}else void act({type:'play',revision:v.revision,card:c})},!can||v.phase==='play'&&!v.legalCards.includes(c)||v.phase!=='play'&&v.phase!=='pass');b.className='hr-card-button';b.dataset.card=c;b.setAttribute('aria-label',(v.phase==='pass'?'Select ':'Play ')+label);if(v.phase==='pass')b.setAttribute('aria-pressed',String(selected.has(c)));b.append(img);fig.append(b)}else fig.append(img);fig.append(el('figcaption',label));return fig};
 const status=el('p',v.phase==='finished'?(v.winner===null?'Match ended · tie or cancellation':'Player '+(v.winner+1)+' wins'):v.phase==='pass'?'Pass '+v.direction+' · Player '+(v.turn+1)+' selecting':v.phase==='between-rounds'?'Round complete':'Player '+(v.turn+1)+' turn');status.setAttribute('role','status');frame.append(status);
 const layout=el('div',null,'hr-layout'),table=el('section',null,'hr-table');
 const seatNode=(i,pos)=>{const n=el('section',null,'hr-seat hr-'+pos),img=el('img',null,'hr-avatar');img.src=heartsArt('avatar-'+avatars[i]+'.png');img.alt='';n.append(img,el('strong','Player '+(i+1)+' · '+seats[i]),el('span',v.scores[i]+' points'),el('span',v.sizes[i]+' cards'));if(i===v.turn)n.dataset.active='true';return n};
 table.append(seatNode((seat+2)%4,'north'),seatNode((seat+1)%4,'west'));
 const trick=el('section',null,'hr-trick');trick.append(el('h2','Trick '+Math.min(13,v.trickCount+1)),el('p',v.broken?'Hearts broken':'Hearts not broken'));const cards=el('div',null,'hr-trick-cards');for(const x of v.trick.length?v.trick:v.lastTrick?.cards??[]){const f=picture(x.card);f.append(el('span','Player '+(x.seat+1)));cards.append(f)}trick.append(cards);table.append(trick,seatNode((seat+3)%4,'east'));
 const south=el('section',null,'hr-south');south.append(seatNode(seat,'local'));const hand=el('div',null,'hr-hand');if(v.phase==='play'||v.phase==='pass')for(const c of v.hand)hand.append(picture(c,true));south.append(hand);
 if(can&&v.phase==='pass')south.append(btn('Pass selected cards',()=>act({type:'pass',revision:v.revision,cards:[...selected].sort()}),selected.size!==3));
 if(can&&v.phase==='between-rounds')south.append(btn('Next round',()=>act({type:'next-round',revision:v.revision})));
 if(v.phase==='finished')south.append(btn('Rematch',()=>act({type:'rematch'})));
 else if(confirmResign)south.append(btn('Confirm resignation',()=>{confirmResign=false;void act({type:'resign',revision:v.revision})}),btn('Keep playing',()=>{confirmResign=false;render()}));
 else south.append(btn('Resign match',()=>{confirmResign=true;render()}));
 table.append(south);const sidebar=el('aside',null,'hr-sidebar');sidebar.append(el('h2','Scorecard'));for(let i=0;i<4;i++)sidebar.append(el('p','Player '+(i+1)+' · '+v.scores[i]+' points'));for(const h of v.history)sidebar.append(el('p','Round: '+h.points.join(' / ')));layout.append(table,sidebar);frame.append(layout);board.replaceChildren(frame);
 }
 render();return {update(v){if(v.revision!==state.revision)selected.clear();state=v;render()},dispose(){dead=true;board.replaceChildren()}};
}
export function mountHeartsNetwork(root,id,{win=window,fetchImpl=fetch}={}){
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
 const key=who=>'hr.pending.v1:'+who+':'+id;
 const clear=message=>{chat?.destroy();chat=null;table?.dispose();table=null;session=null;root.textContent=message;};
 const exact=(o,keys)=>o&&typeof o==='object'&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
 const validMove=m=>integer(m?.revision,0,8192)&&(m.type==='next-round'?exact(m,['type','revision']):m.type==='play'?exact(m,['type','revision','card'])&&card(m.card):m.type==='pass'&&exact(m,['type','revision','cards'])&&Array.isArray(m.cards)&&m.cards.length===3&&new Set(m.cards).size===3&&m.cards.every(card)&&m.cards.join(',')===[...m.cards].sort().join(','));
 const load=(who,seat)=>{try{const raw=storage.getItem(key(who));if(!raw)return null;if(raw.length>1024){storage.removeItem(key(who));return null;}const p=JSON.parse(raw);if(exact(p,['actor','id','seat','body'])&&p.actor===who&&p.id===id&&p.seat===seat&&(p.body.action==='resign'?exact(p.body,['requestId','expectedSequence','action']):exact(p.body,['requestId','expectedSequence','action','move']))&&isSubjectID(p.body.requestId)&&integer(p.body.expectedSequence,2,Number.MAX_SAFE_INTEGER)&&(p.body.action==='resign'||p.body.action==='move'&&validMove(p.body.move)))return p.body;storage.removeItem(key(who));return null;}catch{return null;}};
 const forget=(who,body)=>{try{const saved=JSON.parse(storage.getItem(key(who)));if(saved?.body?.requestId===body.requestId)storage.removeItem(key(who));}catch{}};
 async function send(body,who,seat){
  if(await principal()!==who||!current())throw Error('Identity changed');
  const r=await request('/v1/classic-sessions/'+id+'/action',{method:'POST',body});
  if(await principal()!==who||!current())throw Error('Identity changed');
  const next=normalizeHeartsSession(r,id),ack=r.data?.acknowledgement;
  if(next&&next.seat===seat&&next.sequence>=body.expectedSequence&&ack?.requestId===body.requestId&&ack.sequence===body.expectedSequence){forget(who,body);return next;}
  if([400,403,409].includes(r.status)){forget(who,body);return null;}
  throw Error('Action awaiting recovery');
 }
 async function read(){
  if(win.navigator.onLine===false)throw Error('Offline');
  const who=await principal();if(!current())return;
  if(actor&&who!==actor)clear('Account changed. Reconnecting.');
  actor=who;
  let next=normalizeHeartsSession(await request('/v1/classic-sessions/'+id),id);
  if(!next||!current())throw Error('Session unavailable');
  const rr=await request('/v1/classic-rooms/'+next.roomId),room=rr.status===200&&safe(rr)?normalizeClassicRoom(rr.data.room,true):null;
  if(!room||room.gameId!=='hearts'||room.id!==next.roomId||room.seats[next.seat]?.controller!=='human'||room.seats[next.seat]?.subject!==who||await principal()!==who||!current())throw Error('Room access denied');
  if(session&&next.seat!==session.seat)throw Error('Seat changed');
  const recovery=load(who,next.seat);
  if(recovery&&!pending){
   // An idempotent replay may return the historical acknowledged snapshot.
   // Keep the newer authenticated read, never replace it with that snapshot.
   const accepted=await send(recovery,who,next.seat);
   if(accepted&&accepted.sequence>=next.sequence)next=accepted;
   else if(!accepted)next=normalizeHeartsSession(await request('/v1/classic-sessions/'+id),id);
  }
  if(win.navigator.onLine===false||!next||next.roomId!==room.id||next.seat!==room.seats.find(s=>s.controller==='human'&&s.subject===who)?.index||await principal()!==who||!current())throw Error('Session unavailable');
  const seats=room.seats.map(s=>s.controller==='bot'?s.difficulty:s.subject===who?'you':'human');
  if(session&&(next.sequence<session.sequence||next.view.revision<session.view.revision))return session;
  const previousSequence=session?.sequence;session=next;
  if(!table){root.replaceChildren();const board=root.ownerDocument.createElement('div'),chatNode=root.ownerDocument.createElement('aside');root.classList.add('hr-network-layout');chatNode.className='hr-network-chat';root.append(board,chatNode);table=mountTable(board,{view:next.view,seats,seat:next.seat,submit});chat=mountRoomChat(chatNode,{client,roomId:next.roomId,actor:who,principal,win});}
  else if(next.sequence!==previousSequence)table.update(next.view);
  return next;
 }
 function schedule(){win.clearTimeout(timer);if(current())timer=win.setTimeout(refresh,session?.status==='active'&&session.view.turn!==session.seat?750:1500);}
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
    const k='hr.rematch.v1:'+who+':'+id;let requestId=storage.getItem(k);if(!isSubjectID(requestId)){requestId=win.crypto.randomUUID();storage.setItem(k,requestId);}
    if(await principal()!==who||!current())throw Error('Identity changed');
    const r=await request('/v1/classic-sessions/'+id+'/rematch',{method:'POST',body:{requestId}});
    const room=r.status===201&&safe(r)&&r.data.playable===false?normalizeClassicRoom(r.data.room,true):null;
    if(!room||room.gameId!=='hearts'||room.host!==who||await principal()!==who||!current())throw Error('Rematch not confirmed');
    win.location.assign('/games/rooms/'+room.id);return;
   }
   if(move.revision!==before.view.revision||before.status!=='active'||(move.type!=='resign'&&(before.view.turn!==before.seat||!validMove(move))))throw Error('Action unavailable');
   const outstanding=load(who,before.seat);
   if(outstanding){await send(outstanding,who,before.seat);await read();throw Error('Previous action reconciled; select from the current state');}
   pending={requestId:win.crypto.randomUUID(),expectedSequence:before.sequence+1,...(move.type==='resign'?{action:'resign'}:{action:'move',move})};
   storage.setItem(key(who),JSON.stringify({actor:who,id,seat:before.seat,body:pending}));
   const accepted=await send(pending,who,before.seat);if(!accepted)throw Error('Action rejected');
   // send() has revalidated the principal and acknowledgement. The previous
   // room membership remains bound to this session and seat. Publish the
   // accepted frame before another network round trip can stall the controls.
   if(accepted.roomId!==before.roomId||accepted.view.revision<before.view.revision)throw Error('Action not synchronized');
   if(session&&accepted.sequence>=session.sequence&&accepted.view.revision>=session.view.revision){session=accepted;table?.update(accepted.view);}
   return session.view;
  }catch(e){
   pending=null;
   if(current()){
    try{
     const recovered=await read();
     // Reconciliation may have rejected a stale command. Never infer success from another player's revision advance.
    }catch{clear('Checking authoritative match state…');}
   }
   throw e;
  }
  finally{pending=null;busy=false;schedule();}
 }
 const offline=()=>{if(current())clear('Offline · reconnect to recover Hearts');};
 win.addEventListener('online',refresh);win.addEventListener('offline',offline);void refresh();
 return {dispose(){disposed=true;win.clearTimeout(timer);win.removeEventListener('online',refresh);win.removeEventListener('offline',offline);clear('');actor=null;pending=null;}};
}
