import {TB_LOCAL_ENABLED} from './tarabish-release.js';
import {TB_LOGO,tarabishArt} from './tarabish-art.js';
const ID=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const CARD=/^[SHCD](6|7|8|9|10|J|Q|K|A)$/;
const SUIT={S:'spades',H:'hearts',C:'clubs',D:'diamonds'};
const ROOM='/v1/classic-rooms',SESSION='/v1/classic-sessions',ROUTE='/games/tarabish/online/';
const STAT_FIELDS=[['matchesPlayed','Matches played'],['matchesWon','Matches won'],['winPercentage','Win percentage'],['handsPlayed','Hands played'],['callsMade','Calls made'],['successfulCalls','Successful calls'],['bates','Bates'],['halfBates','Half-bates'],['twenties','Twenties'],['fifties','Fifties'],['bella','Bella'],['sweeps','Sweeps'],['highestHand','Highest hand'],['largestVictory','Largest victory']];
export async function tbRequest(path,body,signal){
 const r=await fetch('/social-api'+path,{credentials:'same-origin',cache:'no-store',redirect:'error',signal,...(body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})});
 if(!r.ok){const e=Error(({401:'Sign in with 420ID or passkey.',403:'Action not authorized.',404:'Room or match unavailable.',409:'State changed; refreshing.',429:'Rate limited; retry shortly.'})[r.status]||'Connection unavailable.');e.status=r.status;throw e}
 const data=await r.json();if(data.onChain===true||data.wager===true||data.rewards===true)throw Error('Unexpected online authority.');return data;
}
export function acceptsTBSession(previous,n,id){
 const v=n?.privateView;
 return n?.id===id&&n.gameId==='tarabish'&&n.seatCount===4&&Number.isInteger(n.viewerSeat)&&n.viewerSeat>=0&&n.viewerSeat<4&&Number.isSafeInteger(n.sequence)&&n.sequence>=1&&(!previous||previous.viewerSeat===n.viewerSeat&&n.sequence>=previous.sequence)&&v?.profile?.id==='tarabish-cb-v1'&&Number.isSafeInteger(v.version)&&v.version>=0&&(!['active','finished'].includes(n.status)||n.sequence===v.version+1)&&Array.isArray(v.ownCards)&&v.ownCards.every(c=>CARD.test(c))&&new Set(v.ownCards).size===v.ownCards.length&&v.ownCards.length<=9&&Array.isArray(v.handCounts)&&v.handCounts.length===4&&v.handCounts.every(x=>Number.isInteger(x)&&x>=0&&x<=9)&&v.handCounts[n.viewerSeat]===v.ownCards.length&&Array.isArray(v.scores)&&v.scores.length===2&&v.scores.every(x=>Number.isSafeInteger(x)&&x>=0)&&v.legal&&Array.isArray(v.currentTrick)&&v.currentTrick.length<=4&&!['hands','packets','seed','history','claims','captured'].some(k=>k in v);
}
export function tbLegalMoves(s){
 if(s?.status!=='active'||s.turnSeat!==s.viewerSeat)return [];
 const v=s.privateView,l=v.legal;
 if(v.phase==='trick_complete')return [{type:'advance_trick'}];
 if(['hand_complete','redeal_pending'].includes(v.phase))return [{type:'advance_hand'}];
 if(v.phase==='bidding')return [...(l.pass?[{type:'pass'}]:[]),...(l.call||[]).filter(x=>Object.hasOwn(SUIT,x)).map(suit=>({type:'call',suit}))];
 if(v.phase!=='playing')return [];
 return (l.cards||[]).filter(c=>CARD.test(c)&&v.ownCards.includes(c)).map(card=>({type:'play',card}));
}
function cardLabel(c){const rank=c.slice(1);return ({A:'Ace',K:'King',Q:'Queen',J:'Jack'}[rank]||rank)+' of '+SUIT[c[0]]}
function cardURL(c){if(!CARD.test(c))throw Error('Invalid card');return tarabishArt('cards/'+SUIT[c[0]]+'-'+c.slice(1).toLowerCase()+'.png')}
export function mountTarabishOnline(root,{request=tbRequest,win=window}={}){
 const doc=root.ownerDocument,el=(tag,text,cls)=>{const n=doc.createElement(tag);if(text!==undefined)n.textContent=String(text);if(cls)n.className=cls;return n};
 const button=(label,fn,disabled=false)=>{const b=el('button',label);b.type='button';b.disabled=disabled;b.addEventListener('click',fn);return b};
 const link=(label,href)=>{const a=el('a',label);a.href=href;return a};
 const route=(key,id)=>ROUTE+'?'+key+'='+encodeURIComponent(id);
 const params=new URLSearchParams(win.location.search),roomID=params.get('room'),matchID=params.get('match');
 if(!TB_LOCAL_ENABLED||roomID&&!ID.test(roomID)||matchID&&!ID.test(matchID)||roomID&&matchID){root.textContent='Tarabish online is not released or the link is invalid.';return {dispose(){}}}
 const header=el('header'),logo=el('img');logo.src=TB_LOGO;logo.alt='Tarabish';const title=el('div');title.append(el('h1','Tarabish — Cape Breton tables'),el('p','4 players · fixed partnerships · 420ID or passkey · no wallet'));
 const nav=el('nav');nav.setAttribute('aria-label','Table tools');const fullscreen=button('Full screen',async()=>{try{if(doc.fullscreenElement)await doc.exitFullscreen();else if(root.requestFullscreen&&doc.fullscreenEnabled)await root.requestFullscreen();else throw Error('Unsupported')}catch{note('Fullscreen unavailable on this device.')}});fullscreen.setAttribute('aria-pressed','false');const fullscreenChanged=()=>fullscreen.setAttribute('aria-pressed',String(!!doc.fullscreenElement));doc.addEventListener('fullscreenchange',fullscreenChanged);nav.append(link('Online rooms',ROUTE),link('Local play','/games/tarabish/play/'),link('Rules','/games/tarabish/play/rules.html'),link('Sign in','/social-api/auth/start'),fullscreen);header.append(logo,title,nav);
 const status=el('p','Connecting…');status.setAttribute('role','status');
 const content=el('div');content.id='tb-online-content';content.tabIndex=-1;const historyPanel=el('section',undefined,'tb-panel'),chat=el('section',undefined,'tb-panel tb-chat');chat.hidden=true;
 const skip=link('Skip to table','#tb-online-content');skip.className='tb-skip';root.replaceChildren(skip,header,status,content,historyPanel);historyPanel.hidden=!!matchID;
 let disposed=false,busy=false,actionWaiting=false,holdUntil=0,seenSequence=0,timer,viewer=null,session=null,room=null,last='',pending=null,history=null,historyBusy=false,historyAttempted=false,chatRoom=null,chatTimer=null,chatBusy=false,chatCursor=0,chatRows=[],mod={muted:[],reported:[]},rematchID=null,controller=new AbortController(),selected=null;
 const api=(path,body)=>request(path,body,controller.signal);
 const note=x=>{if(!disposed&&status.textContent!==x)status.textContent=x};
 const go=(key,id)=>{if(ID.test(id))win.location.assign(route(key,id))};
 const select=(values,labels=values)=>{const s=el('select');for(let i=0;i<values.length;i++){const o=el('option',labels[i]);o.value=values[i];s.append(o)}return s};
 function showHistory(){
  historyPanel.replaceChildren(el('h2','History and player statistics'),button('Refresh history',()=>void loadHistory()));
  if(!history)return;
  historyPanel.append(el('p','Recent '+history.limit+' authorized matches; completed matches determine wins. Individual calls and declarations; partnership sweeps and scores. Settled hands only.'));
  const stats=el('dl',undefined,'tb-stats');for(const [key,label] of STAT_FIELDS){const d=el('div');d.append(el('dt',label),el('dd',key==='winPercentage'?Number(history.stats[key]).toFixed(1)+'%':history.stats[key]));stats.append(d)}historyPanel.append(stats,el('h3','Private invitations'));
  for(const i of history.invitations||[])if(ID.test(i.roomId)){const p=el('p');p.append(link('Invitation · seat '+(i.seat+1),route('room',i.roomId)));historyPanel.append(p)}
  historyPanel.append(el('h3','Recent matches'));
  for(const m of history.matches||[])if(ID.test(m.id)){const p=el('p');p.append(link(m.status+' · '+m.scores.join('–')+' · '+m.hands.length+' hands',route('match',m.id)));historyPanel.append(p)}
 }
 async function loadHistory(){if(historyBusy||disposed)return;historyBusy=true;historyAttempted=true;const actor=viewer;try{const h=(await api(SESSION+'/history-tarabish')).history;if(!disposed&&viewer===actor&&h&&Array.isArray(h.matches)&&Array.isArray(h.invitations)&&STAT_FIELDS.every(([k])=>Number.isFinite(h.stats?.[k]))){history=h;showHistory()}}catch(e){note(e.message)}finally{historyBusy=false}}
 function lobby(list,matches,friends){
  const panel=el('section',undefined,'tb-panel');panel.append(el('h2','Create a table'));
  const vis=select(['public','private']),format=select(['untimed','timed-120','timed-300'],['Untimed','2-minute turns','5-minute turns']);vis.setAttribute('aria-label','Visibility');format.setAttribute('aria-label','Timing');const r=el('div',undefined,'tb-row');r.append(el('span','Visibility'),vis,el('span','Timing'),format,button('Create room',()=>void act(async()=>{const x=await api(ROOM,{gameId:'tarabish',visibility:vis.value,seatCount:4,format:format.value});go('room',x.room.id)})));panel.append(r,el('h2','Available tables'));
  for(const x of list.filter(x=>x.gameId==='tarabish'&&ID.test(x.id))){const p=el('p');p.append(link(x.visibility+' · '+x.status+' · '+x.id.slice(0,8),route('room',x.id)));panel.append(p)}
  panel.append(el('h2','My matches'));for(const x of matches.filter(x=>x.gameId==='tarabish'&&ID.test(x.id))){const p=el('p');p.append(link(x.status+' · '+x.id.slice(0,8),route('match',x.id)));panel.append(p)}
  if(room){
   const own=room.seats.find(s=>s.controller==='human'&&s.subject===viewer),host=room.host===viewer,editable=['open','ready'].includes(room.status);
   panel.append(el('h2',room.visibility+' table · '+room.status),el('p','Seats 1 and 3 are partners; seats 2 and 4 are partners.'));
   for(const s of room.seats){
    const row=el('div',undefined,'tb-row');row.append(el('strong','Seat '+(s.index+1)+' · Team '+(s.team+1)+' · '+(s.subject===viewer?'You':s.controller)+(s.difficulty?' · '+s.difficulty:'')));
    const change=(a,extras={})=>void roomAction(a,s,extras);
    if(editable){
     if(!own&&room.visibility==='public'&&s.controller==='empty')row.append(button('Join',()=>change('join')));
     if(s.controller==='invited'&&s.subject===viewer)row.append(button('Accept invitation',()=>change('accept')),button('Decline',()=>change('decline')));
     if(host&&s.index>0&&['empty','bot'].includes(s.controller)){const difficulty=select(['easy','medium','hard']);difficulty.value=s.difficulty||'medium';difficulty.setAttribute('aria-label','Computer difficulty for seat '+(s.index+1));row.append(difficulty,button('Set computer',()=>change('bot',{difficulty:difficulty.value})));if(s.controller==='bot')row.append(button('Clear computer',()=>change('clear-bot')))}
     if(host&&s.controller==='empty'&&friends.length){const f=select(friends.map(x=>x.subject),friends.map(x=>x.displayName));f.setAttribute('aria-label','Friend for seat '+(s.index+1));row.append(f,button('Invite friend',()=>change('invite',{target:f.value})))}
     if(host&&s.controller==='invited')row.append(button('Cancel invitation',()=>change('cancel-invite')));
     if(own?.index===s.index&&!host)row.append(button('Leave',()=>change('leave')));
    }
    panel.append(row);
   }
   if(host&&editable)panel.append(button('Close room',()=>void roomAction('cancel-room',room.seats[0],{})));
   if(host&&room.status==='ready')panel.append(button('Start match',()=>void act(async()=>{const current=(await api(ROOM+'/'+room.id)).room;if(current.revision!==room.revision||current.status!=='ready')throw Error('Room changed. Review the roster.');const x=await api(SESSION,{roomId:room.id});go('match',x.session.id)})));
   for(const m of matches.filter(x=>x.gameId==='tarabish'&&x.roomId===room.id))panel.append(link('Resume match',route('match',m.id)));
   if(own)panel.append(chat);
  }
  content.replaceChildren(panel);
 }
 async function roomAction(action,seat,extras){const displayed=room;await act(async()=>{const current=(await api(ROOM+'/'+displayed.id)).room;if(current.gameId!=='tarabish'||current.revision!==displayed.revision||!['open','ready'].includes(current.status))throw Error('Room changed. Review the roster.');await api(ROOM+'/'+current.id+'/change',{action,seat:seat.index,expectedRevision:current.revision,...extras});if(['leave','decline','cancel-room'].includes(action))win.location.assign(ROUTE)})}
 function img(c,cls){const n=el('img',undefined,cls);n.src=cardURL(c);n.alt=cardLabel(c);return n}
 function renderMatch(){
  const focused=doc.activeElement,focusedCard=focused?.dataset?.card;
  const v=session.privateView,turn=session.status==='active'&&session.turnSeat===session.viewerSeat&&!pending&&Date.now()>=holdUntil,grid=el('div',undefined,'tb-grid'),table=el('section',undefined,'tb-panel tb-table'),side=el('aside',undefined,'tb-panel');
  table.append(el('h2','Hand '+v.handNumber+' · trick '+v.trickNumber),el('p',session.status==='active'?(turn?'Your turn':'Waiting for seat '+(session.turnSeat+1)):('Match '+session.status)));
  const seats=el('div',undefined,'tb-seats');for(let i=0;i<4;i++){const s=room?.seats?.find(s=>s.index===i);seats.append(el('div','Seat '+(i+1)+' · '+(i===session.viewerSeat?'You':s?.controller==='bot'?'Computer ('+s.difficulty+')':i%2===session.viewerSeat%2?'Partner':'Opponent')+' · '+v.handCounts[i]+' cards', 'tb-seat'+(session.turnSeat===i?' tb-active':'')))}table.append(seats);
  const trick=el('div',undefined,'tb-cards');for(const p of v.currentTrick||[])if(CARD.test(p.card)){const n=el('div');n.append(el('small','Seat '+(p.seat+1)),img(p.card,'tb-played'));trick.append(n)}table.append(trick);
  const moves=tbLegalMoves(session),cards=el('div',undefined,'tb-cards'),controls=el('div',undefined,'tb-row');
  for(const c of v.ownCards){const b=button('',()=>{selected=c;renderMatch()},!turn||!moves.some(x=>x.card===c));b.className='tb-card';b.dataset.card=c;b.setAttribute('aria-label',cardLabel(c));b.setAttribute('aria-pressed',String(selected===c));b.append(img(c));cards.append(b)}
  table.append(el('h3','Your hand'),cards);
  if(turn&&v.phase==='playing'){
   const announce=el('input');announce.type='checkbox';const announceLabel=el('label','Announce run ');announceLabel.append(announce);if(v.legal.announceRun)controls.append(announceLabel);
   const claimBoxes=[];for(const r of v.legal.runClaims||[]){const cb=el('input');cb.type='checkbox';const label=el('label',r.cards.join(' ')+' · '+r.points+' ');label.append(cb);controls.append(label);claimBoxes.push([cb,r.cards])}
   const bella=el('input');bella.type='checkbox';const bellaLabel=el('label','Declare Bella ');bellaLabel.append(bella);if(v.legal.bellaCards?.includes(selected)||v.legal.bellaRunClaims?.length)controls.append(bellaLabel);
   controls.append(button('Play selected card',()=>{const m={type:'play',card:selected};if(announce.checked)m.announceRun=true;const runs=claimBoxes.filter(([cb])=>cb.checked).map(([,cs])=>cs);if(runs.length)m.runs=runs;if(bella.checked)m.bella=true;void send(m)},!moves.some(x=>x.card===selected)));
  }else for(const m of moves.filter(x=>x.type!=='play'))controls.append(button(m.type==='call'?'Call '+SUIT[m.suit]:m.type==='pass'?'Pass':m.type==='advance_trick'?'Continue trick':'Next hand',()=>void send(m),!turn));
  table.append(controls);
  side.append(el('h2','Scorecard'));const scores=el('table');scores.setAttribute('aria-label','Partnership scores');const headings=el('tr');for(const label of ['Category','Team 1','Team 2']){const th=el('th',label);th.scope='col';headings.append(th)}scores.append(headings);for(const [label,vals] of [['Match',v.scores],['Tricks',v.trickPoints],['Runs',v.runAward],['Bella',v.bellaAward]]){const tr=el('tr');const rowLabel=el('th',label);rowLabel.scope='row';tr.append(rowLabel,el('td',vals?.[0]??0),el('td',vals?.[1]??0));scores.append(tr)}side.append(scores,el('p','Trump: '+(SUIT[v.trump]||'Not called')),el('p','Your team: '+(session.viewerSeat%2+1)));
  if(v.lastHandResult)side.append(el('p','Last hand: '+v.lastHandResult.outcome+' · '+v.lastHandResult.award.join('–')));
  if(['finished','resigned','timed_out'].includes(session.status))side.append(button('Invite rematch',()=>void act(async()=>{rematchID??=win.crypto.randomUUID();const x=await api(SESSION+'/'+matchID+'/rematch',{requestId:rematchID});go('room',x.room.id)})));
  const chatFocused=chat.contains(focused);side.append(chat);grid.append(table,side);content.replaceChildren(grid);if(chatFocused&&focused.isConnected)focused.focus({preventScroll:true});else if(focusedCard){const next=Array.from(cards.querySelectorAll('button')).find(b=>b.dataset.card===focusedCard&&!b.disabled);if(next)next.focus({preventScroll:true});else content.focus({preventScroll:true})}
 }
 async function send(move){if(!session||pending||Date.now()<holdUntil||session.turnSeat!==session.viewerSeat||session.status!=='active')return;pending={requestId:win.crypto.randomUUID(),action:'move',expectedSequence:session.sequence+1,move};selected=null;last='';renderMatch();await refresh()}
 async function act(fn){if(actionWaiting||disposed)return;actionWaiting=true;try{const deadline=Date.now()+10000;while(busy&&!disposed&&Date.now()<deadline)await new Promise(r=>win.setTimeout(r,25));if(busy||disposed){note('Synchronizing; retry your action.');return}busy=true;try{await fn();note('Connected')}catch(e){note(e.message)}finally{busy=false;last=''}}finally{actionWaiting=false;void refresh()}}
 function closeChat(){win.clearTimeout(chatTimer);chatRoom=null;chatRows=[];chatCursor=0;chat.hidden=true;chat.replaceChildren()}
 function mountChat(id){if(chatRoom===id)return;closeChat();if(!id)return;chatRoom=id;chat.hidden=false;const heading=el('h3','Room chat'),policy=el('p','Social conversation only: no card disclosure or strategic signalling. Reports are reviewed separately; chat never changes match scores.'),log=el('div',undefined,'tb-chat-log'),form=el('form'),input=el('textarea'),send=el('button','Send'),notice=el('p');log.setAttribute('role','log');notice.setAttribute('role','status');input.maxLength=500;input.required=true;input.setAttribute('aria-label','Room message');send.type='submit';form.append(input,send);chat.append(heading,policy,log,notice,form);
  const ctl=ROOM+'/'+id+'/chat-control',path=ROOM+'/'+id+'/chat';let draft=null;let chatSignature='';
  function renderChat(){if(chatRoom!==id)return;const signature=JSON.stringify([chatRows,mod]);if(signature===chatSignature)return;chatSignature=signature;log.replaceChildren();for(const m of chatRows.filter(m=>!mod.muted.includes(m.sender))){const p=el('p');p.append(el('strong',m.displayName+': '),doc.createTextNode(m.body));if(m.sender!==viewer){const reasons=select(['table-talk','harassment','spam','privacy','other']);reasons.setAttribute('aria-label','Report reason');p.append(reasons,button(mod.reported.includes(m.sequence)?'Reported':'Report',()=>void change({action:'report',sequence:m.sequence,reason:reasons.value}),mod.reported.includes(m.sequence)),button('Mute',()=>void change({action:'mute',target:m.sender,requestId:win.crypto.randomUUID()})))}log.append(p)}for(const target of mod.muted)log.append(button('Unmute player '+target.slice(0,8),()=>void change({action:'unmute',target,requestId:win.crypto.randomUUID()})));log.scrollTop=log.scrollHeight}
  async function change(a){if(chatRoom!==id||chatBusy)return;chatBusy=true;try{mod=(await api(ctl,a)).moderation;chatRows=[];chatCursor=0;renderChat()}catch(e){notice.textContent=e.message}finally{chatBusy=false;void tick()}}
  async function tick(){if(disposed||chatRoom!==id)return;win.clearTimeout(chatTimer);if(!chatBusy){chatBusy=true;try{mod=(await api(ctl)).moderation;let page=(await api(path+'?after='+chatCursor,draft??undefined)).chat;if(draft){if(input.value===draft.body)input.value='';draft=null;send.disabled=false}if(chatRoom!==id)return;if(page.roomId!==id||!Array.isArray(page.messages))throw Error('Invalid chat response');for(const m of page.messages)if(Number.isSafeInteger(m.sequence)&&m.sequence>chatCursor&&ID.test(m.sender)&&typeof m.body==='string'&&typeof m.displayName==='string'){chatCursor=m.sequence;chatRows.push(m)}chatRows=chatRows.slice(-100);renderChat();input.disabled=false;send.disabled=!!draft;if(notice.textContent!=='Connected')notice.textContent='Connected'}catch(e){notice.textContent=e.message;if([401,403,404].includes(e.status)){chatRows=[];chatCursor=0;chatSignature='';draft=null;log.replaceChildren();input.disabled=true;send.disabled=true}else if([400,409].includes(e.status)){draft=null;send.disabled=false}}finally{chatBusy=false}}if(!disposed&&chatRoom===id)chatTimer=win.setTimeout(tick,5000)}
  form.addEventListener('submit',e=>{e.preventDefault();if(draft||input.disabled||!input.value.trim())return;draft={requestId:win.crypto.randomUUID(),body:input.value.trim()};send.disabled=true;void tick()});void tick();
 }
 async function refresh(){if(disposed||busy||actionWaiting)return;busy=true;try{
  const me=(await api('/v1/me')).profile?.subject;if(!ID.test(me))throw Error('Sign in with 420ID.');
  if(viewer&&viewer!==me){session=null;room=null;pending=null;history=null;historyAttempted=false;selected=null;closeChat();last='';content.replaceChildren();showHistory()}
  viewer=me;
  if(matchID){if(pending){try{const x=(await api(SESSION+'/'+matchID+'/action',pending)).session;if(!acceptsTBSession(session,x,matchID))throw Error('Invalid action response');session=x;pending=null}catch(e){if([400,403,404,409].includes(e.status))pending=null;else throw e;note(e.message)}}
   const x=(await api(SESSION+'/'+matchID)).session;if(!acceptsTBSession(session,x,matchID))throw Error('Invalid or stale Tarabish session');if(session?.sequence!==x.sequence)selected=null;session=x;
   room=(await api(ROOM+'/'+session.roomId)).room;if(room.gameId!=='tarabish'||!room.seats.some(s=>s.index===session.viewerSeat&&s.subject===viewer&&s.controller==='human'))throw Error('Invalid participant room');
   if(seenSequence!==session.sequence){seenSequence=session.sequence;holdUntil=session.privateView.phase==='trick_complete'?Date.now()+1100:0}const sig=JSON.stringify([session.sequence,session.status,!!pending,room.revision,Date.now()<holdUntil]);if(sig!==last){last=sig;renderMatch()}mountChat(room.id);
  }else{
   const [rs,ms]=await Promise.all([api(ROOM),api(SESSION)]);let friends=[];
   if(roomID){room=(await api(ROOM+'/'+roomID)).room;if(room.gameId!=='tarabish')throw Error('Not a Tarabish room');if(room.host===viewer)friends=(await api(ROOM+'/friends')).friends}
   const sig=JSON.stringify([viewer,rs.rooms.filter(x=>x.gameId==='tarabish'),ms.sessions.filter(x=>x.gameId==='tarabish'),room,friends]);if(sig!==last&&!content.contains(doc.activeElement?.closest('select'))){last=sig;lobby(rs.rooms,ms.sessions,friends)}
   mountChat(room?.seats?.some(s=>s.controller==='human'&&s.subject===viewer)?room.id:null);if(!historyAttempted)void loadHistory();
  }
  if(chatRoom)await api(ROOM+'/'+chatRoom+'/presence',{});
  note('Connected · authenticated server state');
 }catch(e){if(!disposed){note(e.message);if([401,403,404].includes(e.status)||!viewer){session=null;room=null;pending=null;history=null;historyAttempted=false;last='';closeChat();content.replaceChildren();showHistory()}}}finally{busy=false}}
 function loop(){if(disposed)return;void refresh().finally(()=>{if(!disposed)timer=win.setTimeout(loop,2500)})}
 showHistory();loop();return {dispose(){disposed=true;doc.removeEventListener('fullscreenchange',fullscreenChanged);controller.abort();win.clearTimeout(timer);closeChat();root.replaceChildren()}};
}
