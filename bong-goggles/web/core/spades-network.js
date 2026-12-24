// SP-6: authenticated server authority. Only seat-local projections are rendered.
import {renderSpadesTabletop,bindSpadesTabletop} from './spades-tabletop.js';
import {mountSpadesSocial} from './spades-social.js';
const base='/v1/spades-matches',rooms='/v1/classic-rooms',route='/games/spades/online';
const uid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export async function spadesRequest(w,path,data,signal){
 const r=await w.fetch('/social-api'+path,{credentials:'same-origin',cache:'no-store',signal,...(data===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)})});
 if(!r.ok){const e=Error(r.status===401?'Sign in with 420ID to resume.':r.status===404?'Online Spades is unavailable or not authorized.':r.status===409?'Match or room changed. Synchronizing.':r.status===403?'Action not authorized.':r.status===429?'Rate limit reached.':'Connection unavailable. Reconnecting.');e.status=r.status;throw e;}return r.json();
}
export function acceptsSpadesRevision(previous,next,id){
 return next?.id===id&&next.state?.matchId===id&&Number.isSafeInteger(next.revision)&&next.revision===next.state.version+1&&Number.isInteger(next.seat)&&next.seat>=0&&next.seat<4&&(!previous||(next.seat===previous.seat&&next.revision>=previous.revision));
}
const card=id=>{const [suit,rank]=id.split('-');return {id,suit,rank};};
export function onlineSpadesView(m){
 const s=m.state,a=s.active,r=s.lastReview,complete=['hand-complete','match-complete'].includes(s.phase);
 const names=m.seats.map(p=>p.seat===m.seat?'You':p.difficulty?'Computer '+(p.seat+1)+' · '+p.difficulty:'Player '+(p.seat+1));
 const history=(a?.tricks??(complete?r?.tricks:[])??[]).map((t,i)=>({text:'Trick '+(i+1)+' — '+names[t.winner]+' won'}));
 return {online:true,local:false,preview:false,roomName:'Authenticated online Spades',matchId:m.id,phase:s.phase,localSeat:m.seat,turn:a?.turn??null,dealer:s.dealer,handNumber:s.handNumber,target:s.target,trumpBroken:a?.broken??complete,players:m.seats.map((p,i)=>({seat:i,name:names[i],avatar:['player-default','dankdoc','greenbuddy','cannaqueen'][i],status:p.difficulty?'computer':i===m.seat?'online':'unknown',bid:a?.bids[i]??(complete?r?.bids[i]:null),tricks:a?.taken?.[i]??(complete?r?.taken[i]:0),count:a?.handCounts[i]??0})),hand:(a?.hand??[]).map(card),trick:(a?.current??[]).map(p=>({seat:p.seat,card:card(p.card)})),winner:null,teams:s.scores.map((score,i)=>({score,bags:s.bags[i]})),history,chat:[],legalCards:a?.legalPlays??[],legalBids:a?.legalBids??[],capabilities:s.canAdvance?['advance']:[],review:complete?r:null,retainedReview:r,summary:s.summary,tiedAtTarget:s.tiedAtTarget,event:'none'};
}
function mountLobby(root,w,params,notify){
 const doc=root.ownerDocument,content=root.querySelector('[data-sp-network-content]'),roomID=params.get('room');
 let live=true,busy=false,timer=null,signature='',controller=null,social=null,socialKey='';
 const el=(tag,t)=>{const n=doc.createElement(tag);if(t!==undefined)n.textContent=t;return n;};
 const status=el('p'),controls=el('div'),detail=el('div'),socialHost=el('div');status.setAttribute('role','status');content.replaceChildren(status,controls,detail,socialHost);
 const link=(label,path)=>{const a=el('a',label);a.href=path;a.addEventListener('click',e=>{if(!e.ctrlKey&&!e.metaKey&&!e.shiftKey&&!e.altKey&&e.button===0){e.preventDefault();e.stopPropagation();w.location.assign(path);}});return a;};
 const select=opts=>{const s=el('select');for(const [v,l] of opts){const o=el('option',l);o.value=v;s.append(o);}return s;};
 const row=(p,...children)=>{const n=el('p');n.append(...children);p.append(n);};
 const button=(label,fn)=>{const b=el('button',label);b.type='button';b.addEventListener('click',()=>void act(fn));return b;};
 function disabled(value){for(const b of content.querySelectorAll('button'))b.disabled=value;}
 async function act(fn){if(!live||busy)return;busy=true;disabled(true);try{await fn();status.textContent='Updated.';}catch(e){status.textContent=e.message;}finally{busy=false;signature='';disabled(false);if(live)await refresh();}}
 async function refresh(){
  if(!live||busy)return;busy=true;controller=new AbortController();const request=(p)=>spadesRequest(w,p,undefined,controller.signal);
  try{
   const [{profile},{rooms:available},{matches}]=await Promise.all([request('/v1/me'),request(base+'/rooms'),request(base)]);
   const viewer=profile.subject;let room=null,ready=[],friends=[];
   if(roomID){if(!uid.test(roomID))throw Error('Invalid room ID.');room=(await request(rooms+'/'+roomID)).room;if(room.gameId!=='spades')throw Error('Not a Spades room.');const own=room.seats.some(s=>s.controller==='human'&&s.subject===viewer);
    if(own&&room.status==='ready')ready=(await request(base+'/rooms/'+roomID+'/ready')).ready;
    if(room.host===viewer&&['open','ready'].includes(room.status))friends=(await request(rooms+'/friends')).friends;
   }
   if(!live)return;const chatRoom=room?.seats.some(s=>s.controller==='human'&&s.subject===viewer)&&room.status!=='cancelled'?room.id:null;const key=JSON.stringify([viewer,chatRoom]);if(key!==socialKey){social?.dispose();socialKey=key;social=mountSpadesSocial(socialHost,w,spadesRequest,{viewer,room:chatRoom,canModerate:room?.host===viewer});}const next=JSON.stringify([viewer,available,matches,room,ready,friends]);
   if(next!==signature&&(!signature||!content.contains(doc.activeElement)||!doc.activeElement.matches('select,input'))){
    signature=next;controls.replaceChildren();detail.replaceChildren();
    const visibility=select([['public','Public'],['private','Private']]);row(controls,visibility,button('Create Spades room',async()=>{const {room}=await spadesRequest(w,rooms,{gameId:'spades',seatCount:4,visibility:visibility.value});w.location.assign(route+'?room='+room.id);}));
    controls.append(el('h2','Discover rooms'));for(const r of available){if(uid.test(r.id))row(controls,link(r.visibility+' · '+r.status+' · '+r.id.slice(0,8),route+'?room='+r.id));}
    controls.append(el('h2','My matches'));for(const m of matches){if(uid.test(m.id))row(controls,link(m.phase+' · '+m.id.slice(0,8),route+'?match='+m.id));}
    if(room){
     const host=room.host===viewer,own=room.seats.find(s=>s.controller==='human'&&s.subject===viewer),lobby=['open','ready'].includes(room.status);
     detail.append(el('h2',room.visibility+' room · '+room.status),el('p','Seats 1 and 3 are partners; seats 2 and 4 are partners. Join seat 3 to partner the host, or seat 2/4 to oppose the host. All human players confirm readiness after the roster is filled.'));
     const change=(seat,action,extra={})=>spadesRequest(w,rooms+'/'+room.id+'/change',{seat,action,expectedRevision:room.revision,...extra});
     for(const s of room.seats){
      const line=el('p');line.append(el('strong','Seat '+(s.index+1)+' · Partnership '+(s.team+1)+' · '+(s.subject===viewer?'You':s.controller)+(s.difficulty?' · '+s.difficulty:'')+(s.controller==='human'?' · '+(ready.includes(s.subject)?'Ready':'Not ready'):'')));
      if(lobby){
       if(s.controller==='invited'&&s.subject===viewer)line.append(button('Accept',()=>change(s.index,'accept')),button('Decline',()=>change(s.index,'decline')));
       if(!own&&room.visibility==='public'&&s.controller==='empty')line.append(button('Join seat '+(s.index+1),()=>change(s.index,'join')));
       if(own?.index===s.index&&!host)line.append(button('Leave room',async()=>{await change(s.index,'leave');w.location.assign(route);}));
       if(host&&s.index>0&&['empty','bot'].includes(s.controller)){const difficulty=select(['easy','medium','hard'].map(x=>[x,x]));difficulty.value=s.difficulty||'medium';line.append(difficulty,button('Set computer',()=>change(s.index,'bot',{difficulty:difficulty.value})));if(s.controller==='bot')line.append(button('Clear computer',()=>change(s.index,'clear-bot')));}
       if(host&&s.controller==='empty'&&friends.length){const friend=select(friends.map(f=>[f.subject,f.displayName]));line.append(friend,button('Invite',()=>change(s.index,'invite',{target:friend.value})));}
       if(host&&s.controller==='invited')line.append(button('Cancel invite',()=>change(s.index,'cancel-invite')));
      }detail.append(line);
     }
     if(own&&room.status==='ready')row(detail,button(ready.includes(viewer)?'Not ready':'Ready',()=>spadesRequest(w,base+'/rooms/'+room.id+'/ready',{expectedRevision:room.revision,ready:!ready.includes(viewer)})));
     if(host&&lobby)row(detail,button('Close room',async()=>{await change(0,'cancel-room');w.location.assign(route);}));
     if(host&&room.status==='ready'&&room.seats.filter(s=>s.controller==='human').every(s=>ready.includes(s.subject)))row(detail,button('Start Spades',async()=>{const {match}=await spadesRequest(w,base,{roomId:room.id});w.location.assign(route+'?match='+match.id);}));
     const m=matches.find(m=>m.roomId===room.id);if(own&&m)row(detail,link('Resume match',route+'?match='+m.id));
    }
   }
   notify('Authenticated Spades rooms · no wallet required.');status.textContent='';
  }catch(e){if(live){status.textContent=e.message;if([401,403,404].includes(e.status)){signature='';controls.replaceChildren();detail.replaceChildren();social?.dispose();social=null;socialKey='';}}}finally{busy=false;controller=null;}
 }
 const tick=async()=>{await refresh();if(live)timer=w.setTimeout(tick,3000);};void tick();
 return ()=>{live=false;social?.dispose();controller?.abort();if(timer!==null)w.clearTimeout(timer);};
}
export function mountSpadesOnline(root,w=window){
 const params=new URLSearchParams(w.location.search),id=params.get('match');let alive=true,busy=false,timer=null,polling=null,controller=null,current=null,binding=null,pending=null,lobby=null,social=null;
 root.innerHTML='<main id="main-content" class="sp-fullscreen" data-sp-route><section class="sp-landing"><h1>Online Spades</h1><nav><a href="/games/spades">Overview</a> · <a href="/games/spades/play/">Local play</a> · <a href="/social-api/auth/start">Sign in with 420ID</a> · <a href="/games/spades/online">Rooms</a></nav><p data-sp-network-status role="status">Connecting…</p><div data-sp-network-content></div></section></main>';
 const content=root.querySelector('[data-sp-network-content]'),status=root.querySelector('[data-sp-network-status]'),say=t=>{status.textContent=t;};
 if(id){const section=content.parentElement;section.classList.remove('sp-landing');section.querySelector('nav').classList.add('sp-online-nav');}
 function dispose(){alive=false;controller?.abort();lobby?.();social?.dispose();binding?.dispose();if(timer!==null)w.clearTimeout(timer);w.removeEventListener('pagehide',dispose);}
 w.addEventListener('pagehide',dispose);
 if(!id){lobby=mountLobby(root,w,params,say);return {dispose};}
 if(!uid.test(id)){say('Invalid match ID.');return {dispose};}
 async function api(suffix='',data){controller=new AbortController();try{return await spadesRequest(w,base+'/'+id+suffix,data,controller.signal);}finally{controller=null;}}
 function reject(e){if(!alive)return;say(e.message);if([401,403,404].includes(e.status)){current=null;pending=null;binding?.dispose();binding=null;social?.dispose();social=null;content.replaceChildren();dispose();}}
 function accept(m){if(!alive)return false;if(current&&m.seat!==current.seat){reject(Object.assign(Error('Account changed. Sign in again.'),{status:401}));return false;}if(!acceptsSpadesRevision(current,m,id))return false;
  const changed=!current||current.revision!==m.revision,historyChanged=!current||current.state.completedHands!==m.state.completedHands||current.state.phase!==m.state.phase&&m.state.phase==='match-complete';current=m;const view=onlineSpadesView(m);
  if(!binding){content.innerHTML=renderSpadesTabletop(view);binding=bindSpadesTabletop(content,{initialView:view,onCommand:mutate,onLeave:()=>{dispose();w.location.assign(route+'?room='+m.roomId);}});const panel=content.querySelector('[data-sp-online-social]');if(panel)social=mountSpadesSocial(panel,w,spadesRequest,{viewer:m.seats[m.seat].subject,room:m.roomId,match:m.id,canModerate:m.seats[0].subject===m.seats[m.seat].subject});}else if(changed){binding.update(view);if(historyChanged)social?.refreshHistory();}
  say('Synchronized · server revision '+m.revision);return true;
 }
 async function mutate(c){
  if(busy||pending||!current||!alive)throw Error('Synchronizing match.');
  const v=current;busy=true;try{
   if(polling)await polling;if(!alive||!current||current.revision!==v.revision)throw Error('Match changed; choose again.');
   pending={requestId:w.crypto.randomUUID(),expectedRevision:v.revision,handNumber:v.state.handNumber,action:c.type,...(c.type==='bid'?{bid:c.bid}:c.type==='play'?{card:c.cardId}:{})};
   const r=await api('/action',pending);pending=null;if(!accept(r.match))throw Error('Invalid server response');return onlineSpadesView(current);
  }catch(e){if(e.status)pending=null;reject(e);throw e;}finally{busy=false;}
 }
 async function poll(){
  if(!alive)return;
  if(!busy&&!polling){polling=(async()=>{try{
   if(pending){try{accept((await api('/action',pending)).match);pending=null;}catch(e){if(!e.status)throw e;pending=null;if(e.status!==409)throw e;}}
   accept((await api()).match);
  }catch(e){reject(e);}})();try{await polling;}finally{polling=null;}}
  if(alive)timer=w.setTimeout(poll,1000);
 }
 void poll();return {dispose};
}
