// Mahjong social UI uses authenticated same-origin endpoints; no wallet or
// client-supplied participant identity. Text is rendered through textContent.
const uid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const mj='/v1/mahjong-matches',rooms='/v1/classic-rooms',route='/games/mahjong/play?mode=online';
export async function mjRequest(w,path,data,signal){
 const r=await w.fetch('/social-api'+path,{credentials:'same-origin',cache:'no-store',signal,...(data===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)})});
 if(!r.ok){const e=Error(r.status===401?'Sign in with 420ID.':r.status===404?'Room unavailable or not authorized.':r.status===409?'Room changed; refresh and try again.':r.status===403?'Action not authorized.':r.status===429?'Rate limit reached.':'Connection unavailable.');e.status=r.status;throw e;}return r.json();
}
export function historyText(h){
 const name=i=>h.participants?.find(p=>p.seat===i)?.name||'Seat '+(i+1);
 return (h.hands||[]).map(x=>({text:'Hand '+x.handNumber+' · '+(x.winner==null?'Draw':name(x.winner))+' · '+x.explanation.summary+' · '+(x.explanation.awards||[]).map(a=>a.label+' '+a.faan+' faan').join(', ')+(x.explanation.matchedLimits?.length?' · Special: '+x.explanation.matchedLimits.map(a=>a.label).join(', '):'')+' · Scores: '+x.points.join(' / ')}));
}
export function mountMahjongLobby(root,w,params,notify){
 const doc=root.ownerDocument;let live=true,busy=false,queued=null,timer=null,roomId=params.get('room'),previous='',principal='',chatCursor=0,chatRows=[],chatRequest=null,chatRoom='';
 const el=(tag,text)=>{const n=doc.createElement(tag);if(text!==undefined)n.textContent=text;return n;};
 const content=root.querySelector('[data-mj-network-content]');
 const shell=el('div');const status=el('p','');status.setAttribute('role','status');const controls=el('div'),detail=el('div'),messages=el('div');shell.append(status,controls,detail,messages);content.replaceChildren(shell);
 const avatarImage=n=>{const img=el('img');img.src='/assets/games/mahjong/avatars/avatar-player-'+String(n).padStart(2,'0')+'.png';img.alt='Avatar '+n;img.width=32;img.height=32;return img;};
 const link=(label,path)=>{const a=el('a',label);a.href=path;return a;};
 const setBusy=value=>{busy=value;for(const b of shell.querySelectorAll('button'))b.disabled=value;shell.setAttribute('aria-busy',String(value));};
 const button=(label,fn)=>{const b=el('button',label);b.type='button';b.disabled=busy;b.addEventListener('click',()=>void act(fn));return b;};
 const select=(options)=>{const s=el('select');for(const [value,label] of options){const o=el('option',label);o.value=String(value);s.append(o);}return s;};
 const append=(parent,...children)=>{const p=el('p');p.append(...children);parent.append(p);};
 async function act(fn){if(!live)return;if(busy){if(!queued)queued=fn;return;}setBusy(true);try{await fn();status.textContent='Updated.';}catch(e){status.textContent=e.message;}finally{previous='';doc.activeElement?.blur();setBusy(false);if(live)await refresh();}}
 function drain(){if(live&&queued&&!busy){const fn=queued;queued=null;void act(fn);}}
 function go(path){w.location.assign(path);}
 function showChat(room,people,viewer){
  if(chatRoom!==room){chatRoom=room;chatCursor=0;chatRows=[];chatRequest=null;messages.replaceChildren();}
  if(!messages.querySelector('form')){
   const list=el('ol'),form=el('form'),input=el('input'),send=el('button','Send');send.disabled=busy;input.required=true;input.maxLength=500;input.setAttribute('aria-label','Room message');form.append(input,send);messages.append(el('h3','Room chat'),list,form);
   form.addEventListener('submit',e=>{e.preventDefault();const body=input.value.trim();if(!body||[...body].length>500)return;void act(async()=>{if(!chatRequest||chatRequest.body!==body)chatRequest={requestId:w.crypto.randomUUID(),body};await mjRequest(w,rooms+'/'+room+'/chat?after='+chatCursor,chatRequest);chatRequest=null;input.value='';});});
  }
  return (async()=>{try{const {chat}=await mjRequest(w,rooms+'/'+room+'/chat?after='+chatCursor);if(!live||chatRoom!==room||chat.roomId!==room)return;for(const m of chat.messages){if(m.sequence>chatCursor){chatRows.push(m);chatCursor=m.sequence;}}chatRows=chatRows.slice(-200);const list=messages.querySelector('ol');list?.replaceChildren(...chatRows.map(m=>{const p=people.find(p=>p.subject===m.sender);const li=el('li');if(p)li.append(avatarImage(p.avatar));li.append(doc.createTextNode(m.displayName+' · '+new Date(m.createdAt).toLocaleTimeString()+' · '+m.body));return li;}));}catch(e){messages.replaceChildren();chatCursor=0;chatRows=[];chatRequest=null;status.textContent=e.message;}})();
 }
 async function refresh(){
  if(!live||busy)return;setBusy(true);
  try{
   const [{profile},{rooms:available},{matches},{statistics}]=await Promise.all([mjRequest(w,'/v1/me'),mjRequest(w,mj+'/rooms'),mjRequest(w,mj),mjRequest(w,mj+'/statistics')]);if(!live)return;
   const viewer=profile.subject;if(principal!==viewer){principal=viewer;queued=null;previous='';controls.replaceChildren();detail.replaceChildren();messages.replaceChildren();chatRoom='';chatRows=[];chatCursor=0;chatRequest=null;}let room=null,people=[],friends=[];
   if(roomId&&uid.test(roomId)){room=(await mjRequest(w,rooms+'/'+roomId)).room;if(room.gameId!=='mahjong')throw Error('Not a Mahjong room.');if(room.seats.some(s=>s.controller==='human'&&s.subject===viewer)&&room.status!=='cancelled'){people=(await mjRequest(w,mj+'/rooms/'+roomId+'/people')).people;}if(room.host===viewer&&['open','ready'].includes(room.status)&&!room.mahjongRematch)friends=(await mjRequest(w,rooms+'/friends')).friends;}
   if(!live)return;
   const signature=JSON.stringify([viewer,available,matches,statistics,room,people,friends]);
   if(signature!==previous&&(!previous||!shell.contains(doc.activeElement)||!doc.activeElement?.matches('input,textarea,select'))){previous=signature;controls.replaceChildren();detail.replaceChildren();
    const visibility=select([['public','Public'],['private','Private']]);append(controls,visibility,button('Create four-seat Mahjong room',async()=>{const x=await mjRequest(w,rooms,{gameId:'mahjong',visibility:visibility.value,seatCount:4});go(route+'&room='+x.room.id);}),button('Refresh rooms',async()=>{}));
    controls.append(el('h2','Rooms'));for(const r of available){if(!uid.test(r.id)||r.gameId!=='mahjong')continue;append(controls,link(r.visibility+' · '+r.status+' · 4 seats',route+'&room='+r.id));}
    controls.append(el('h2','My matches'));for(const m of matches){if(!uid.test(m.id))continue;append(controls,link(m.phase+' · '+m.id,route+'&match='+m.id));}
    controls.append(el('h2','My statistics'),el('p','Completed '+statistics.completed+' · Wins '+statistics.wins+' · Losses '+statistics.losses+' · Draws '+statistics.draws+' · Abandoned '+statistics.abandoned),el('p','Hand wins '+statistics.handWins+' · Hand draws '+statistics.handDraws+' · Special hands '+statistics.specialHands+' · Green Goddess '+statistics.greenGoddess));for(const [name,count] of Object.entries(statistics.specialCounts||{}))append(controls,el('span',name+': '+count));
    if(room){const host=room.host===viewer,own=room.seats.find(s=>s.controller==='human'&&s.subject===viewer),lobby=['open','ready'].includes(room.status);detail.append(el('h2',(room.mahjongRematch?'Rematch · ':'')+room.visibility+' Mahjong room'),el('p','Room '+room.status+' · '+room.seats.filter(s=>['human','bot'].includes(s.controller)).length+'/4 ready'));
     const change=(seat,action,extra={})=>mjRequest(w,rooms+'/'+room.id+'/change',{seat,action,expectedRevision:room.revision,...extra});
     for(const s of room.seats){const p=people.find(x=>x.seat===s.index),line=el('p');if(p)line.append(avatarImage(p.avatar));line.append(el('strong','Seat '+(s.index+1)+' · '+(p?.name||s.controller)+(s.difficulty?' · '+s.difficulty:'')+(p?' · Avatar '+p.avatar:'')));
      if(lobby&&s.controller==='invited'&&s.subject===viewer){line.append(button('Accept',()=>change(s.index,'accept')),button('Decline',()=>change(s.index,'decline')));}
      if(lobby&&!room.mahjongRematch){if(!own&&room.visibility==='public'&&s.controller==='empty')line.append(button('Join',()=>change(s.index,'join')));
       if(s.controller==='human'&&s.subject===viewer&&!host)line.append(button('Leave room',async()=>{await change(s.index,'leave');go(route);}));
       if(host&&s.index>0&&['empty','bot'].includes(s.controller)){const difficulty=select(['easy','medium','hard'].map(x=>[x,x]));line.append(difficulty,button('Set computer',()=>change(s.index,'bot',{difficulty:difficulty.value})));if(s.controller==='bot')line.append(button('Clear computer',()=>change(s.index,'clear-bot')));}
       if(host&&s.controller==='empty'&&friends.length){const friend=select(friends.map(x=>[x.subject,x.displayName]));line.append(friend,button('Invite',()=>change(s.index,'invite',{target:friend.value})));}
       if(host&&s.controller==='invited')line.append(button('Cancel invite',()=>change(s.index,'cancel-invite')));
      }detail.append(line);
     }
     if(own&&room.status!=='cancelled'){const av=select(Array.from({length:16},(_,i)=>[i+1,'Avatar '+(i+1)]));av.value=String(people.find(p=>p.subject===viewer)?.avatar||1);append(detail,av,button('Save avatar',()=>mjRequest(w,mj+'/rooms/'+room.id+'/people',{avatar:Number(av.value)})));}
     if(host&&lobby)append(detail,button('Close room',async()=>{await change(0,'cancel-room');go(route);}));
     if(host&&room.status==='ready')append(detail,button('Start Mahjong',async()=>{const {match}=await mjRequest(w,mj,{roomId:room.id});go(route+'&match='+match.id);}));
     const match=matches.find(m=>m.roomId===room.id);if(own&&match)append(detail,link('Resume / view match',route+'&match='+match.id));
    }
   }
   if(room&&people.some(p=>p.subject===viewer)){await showChat(room.id,people,viewer);}else{messages.replaceChildren();chatRoom='';chatRows=[];chatCursor=0;chatRequest=null;}
   notify('Authenticated Mahjong rooms and match history.');
  }catch(e){if(!live)return;status.textContent=e.message;if([401,403,404].includes(e.status)){queued=null;controls.replaceChildren();detail.replaceChildren();messages.replaceChildren();previous='';chatRoom='';chatRows=[];chatCursor=0;chatRequest=null;}}finally{setBusy(false);drain();}
 }
 const tick=async()=>{await refresh();if(live)timer=w.setTimeout(tick,4000);};void tick();
 return ()=>{live=false;queued=null;if(timer!==null)w.clearTimeout(timer);};
}
