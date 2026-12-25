import {FH_LOGO,FH_BACK,FH_AVATARS,fiveHundredAsset} from './five-hundred-art.js';
import {renderFHHistory,createFHSocial} from './five-hundred-social.js';
import {previewAllowed,productionHost} from './five-hundred-table.js';
import {canonicalDeck,contractPoints,SUITS} from './five-hundred-engine.js';
const base='/v1/classic-sessions',rooms='/v1/classic-rooms',route='/core/five-hundred-online.html';
const uid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const deck=new Set(canonicalDeck());
const esc=x=>String(x??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
export async function fhRequest(path,body,signal){const r=await fetch('/social-api'+path,{credentials:'same-origin',cache:'no-store',signal,...(body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})});if(!r.ok){const e=Error(r.status===401?'Sign in with 420ID.':r.status===404?'Room or match unavailable.':r.status===409?'State changed; synchronizing.':r.status===403?'Action not authorized.':r.status===429?'Rate limit; reconnecting.':'Connection unavailable; retrying.');e.status=r.status;throw e;}return r.json();}
export function acceptsFHSession(old,n,id){
 const v=n?.privateView;
 return n?.id===id&&n.gameId==='500'&&n.seatCount===4&&Number.isInteger(n.viewerSeat)&&n.viewerSeat>=0&&n.viewerSeat<4&&Number.isSafeInteger(n.sequence)&&n.sequence>=1&&(!old||old.viewerSeat===n.viewerSeat&&old.sequence<=n.sequence)&&v?.ruleset==='canadian-500'&&v.revision==='1.0.0'&&Number.isSafeInteger(v.version)&&v.version>=0&&(n.status==='active'||n.status==='finished'?n.sequence===v.version+1:true)&&Array.isArray(v.hand)&&v.hand.every(c=>deck.has(c))&&new Set(v.hand).size===v.hand.length&&Array.isArray(v.handCounts)&&v.handCounts.length===4&&v.handCounts[n.viewerSeat]===v.hand.length&&v.handCounts.every(x=>Number.isInteger(x)&&x>=0&&x<=16)&&Array.isArray(v.scores)&&v.scores.length===2&&!['hands','kitty','discards','seed'].some(k=>k in v);
}
function card(c){return '<img class="fh-card-img" src="'+fiveHundredAsset('cards/'+c+'.png')+'" alt="'+esc(c)+'" draggable="false">';}
function link(label,id,key){return '<a href="'+route+'?'+key+'='+encodeURIComponent(id)+'">'+esc(label)+'</a>';}
function button(action,label,disabled=false,attrs=''){return '<button type="button" data-action="'+action+'" '+(disabled?'disabled ':'')+attrs+'>'+esc(label)+'</button>';}
function header(){return '<header class="fh-header"><img class="fh-logo" src="'+FH_LOGO+'" alt=""><div class="fh-title"><h1>500 — Cinq Cent</h1><span>Authenticated Canadian 500 · no wallet required</span></div><nav><a href="'+route+'">Rooms</a><a href="/core/five-hundred-table.html">Local play</a><a href="/social-api/auth/start">Sign in</a>'+button('rules','Rules')+button('fullscreen','Full screen')+'</nav></header>';}
function rules(){return '<dialog aria-labelledby="online-rules"><h2 id="online-rules">Canadian 500 — Rules</h2><p>Four opposite-seat partners, 46 cards (four through ace and two jokers). Each player receives ten cards; six form the veuve. One bid or pass per seat; four passes redeal. Six through ten tricks, ordered spades, clubs, diamonds, hearts, no trump. Nullo equals ten hearts; only ten no trump outranks it.</p><p>The bidder takes the veuve and discards six, then leads. Follow effective suit; in trump contracts the black joker, red joker, right bower and left bower are highest. No-trump jokers are suitless; a follower may play one only when void. A joker lead nominates a suit previously led by the bidder with an ordinary card.</p><p>Nullo: partner gives one private card and sits out; bidder discards one without taking the veuve. The bidder must lose all ten tricks; any trick won fails the contract. The bidding team earns the contract value on success; otherwise the opposing team earns it. Nullo = 500. First team to 1,000 wins. No wagers.</p><table class="fh-score-table"><thead><tr><th>Tricks</th>'+[...SUITS,'no-trump'].map(s=>'<th>'+s+'</th>').join('')+'</tr></thead><tbody>'+[6,7,8,9,10].map(n=>'<tr><th>'+n+'</th>'+[...SUITS,'no-trump'].map(s=>'<td>'+contractPoints(n+'-'+s)+'</td>').join('')+'</tr>').join('')+'</tbody></table><footer>'+button('print','Print')+button('close','Close')+'</footer></dialog>';}
const FH08_EVIDENCE='fh08:cb65a474cea800eb3450b374355c012d22cbb079:a0e5b7dc47ab8bd3d0571bcfff0d09f0b286d0f8';
export function acceptsFHReadiness(v){return v?.ready===true&&v.fiveHundredProduction===true&&v.workerReady===true&&v.rulesVersion==='v1'&&v.rulesHash==='c5d57590120c4b59936cd507ae34ed67994ece4b869d5f3e8aeb539c1cf134f6'&&v.toolchain==='go1.26.12'&&v.releaseAuthorization===FH08_EVIDENCE;}
let authorizedProduction=false;
export function mountFHOnline(root){
 const params=new URLSearchParams(location.search),id=params.get('match'),roomID=params.get('room');
 if(!(previewAllowed(location.hostname)||productionHost(location.hostname)&&authorizedProduction)||id&&!uid.test(id)||roomID&&!uid.test(roomID)||id&&roomID){root.textContent='Online 500 is not released or the link is invalid.';return {dispose(){}};}
 let live=true,busy=false,timer=null,controller=null,session=null,room=null,viewer=null,selected=[],bid='',nomination='',arranging=false,order=[],notice='',held=null,holdUntil=0,lastSignature='',pending=null,history=null,historyError='',historyBusy=false,social=null,rematchRequest=null,actionWaiting=false;
 const key=id?'fh05-pending-'+id:'';
 try{if(id){const x=JSON.parse(sessionStorage.getItem(key)||'null');if(x&&uid.test(x.requestId)&&Number.isSafeInteger(x.expectedSequence)&&(x.action==='move'&&x.move||x.action==='resign'))pending=x;}}catch{}
 function setPending(x){pending=x;try{if(x)sessionStorage.setItem(key,JSON.stringify(x));else sessionStorage.removeItem(key);}catch{}}
 const get=(path)=>fhRequest(path,undefined,controller?.signal);
 const post=(path,data)=>fhRequest(path,data,controller?.signal);
 const status=x=>{notice=x;const p=root.querySelector('[data-notice]');if(p)p.textContent=x;};
 function socialMount(){const own=room?.seats?.some(s=>s.controller==='human'&&(s.subject===viewer||id&&s.index===session?.viewerSeat));const roomKey=own&&room.status!=='cancelled'?room.id:null;if(social&&social.room!==roomKey){social.dispose();social=null;}if(!roomKey)return;if(!social)social=createFHSocial(roomKey,fhRequest);const target=root.querySelector('[data-fh-chat]');if(target)social.mount(target);}
 async function loadHistory(){if(historyBusy||!live)return;historyBusy=true;historyError='';try{history=(await fhRequest(base+'/history-500')).history;}catch(e){historyError=e.message;if([401,403,404].includes(e.status))history=null;}finally{historyBusy=false;const el=root.querySelector('[data-fh-history]');if(el)el.innerHTML=renderFHHistory(history,historyError,route);}}
 function renderLobby(list,matches,friends){
  const own=room?.seats.find(s=>s.subject===viewer&&s.controller==='human'),host=room?.host===viewer,canEdit=room&&['open','ready'].includes(room.status);
  let detail='';
  if(room){detail='<h2>'+esc(room.visibility)+' room · '+esc(room.status)+'</h2><p>Seats 1 &amp; 3 are partners; seats 2 &amp; 4 are partners.</p>'+room.seats.map(s=>{
   const attr='data-seat="'+s.index+'"',opts='<select data-difficulty="'+s.index+'">'+['easy','medium','hard'].map(x=>'<option '+(s.difficulty===x?'selected':'')+'>'+x+'</option>').join('')+'</select>';
   let actions='';
   if(canEdit){if(!own&&room.visibility==='public'&&s.controller==='empty')actions+=button('join','Join seat '+(s.index+1),false,attr);
    if(s.controller==='invited'&&s.subject===viewer)actions+=button('accept','Accept invitation',false,attr)+button('decline','Decline',false,attr);
    if(host&&s.index>0&&['empty','bot'].includes(s.controller)){actions+=opts+button('bot','Set computer',false,attr);if(s.controller==='bot')actions+=button('clear-bot','Clear computer',false,attr);}
    if(host&&s.controller==='empty'&&friends.length)actions+='<select data-friend="'+s.index+'">'+friends.map(f=>'<option value="'+esc(f.subject)+'">'+esc(f.displayName)+'</option>').join('')+'</select>'+button('invite','Invite friend',false,attr);
    if(host&&s.controller==='invited')actions+=button('cancel-invite','Cancel invite',false,attr);
    if(own?.index===s.index&&!host)actions+=button('leave','Leave',false,attr);
   }
   return '<div class="fh-lobby-row" data-room-seat="'+s.index+'"><strong>Seat '+(s.index+1)+' · Team '+(s.team+1)+' · '+esc(s.subject===viewer?'You':s.controller)+(s.difficulty?' · '+esc(s.difficulty):'')+'</strong>'+actions+'</div>';
  }).join('')+(host&&canEdit?button('cancel-room','Close room',false,'data-seat="0"'):'')+(host&&room.status==='ready'?button('start','Start match'):'')+matches.filter(x=>x.roomId===room.id).map(x=>link('Resume match',x.id,'match')).join('')+(own?'<section data-fh-chat></section>':'');}
  root.innerHTML='<div class="fh-shell fh-online-shell">'+header()+'<section class="fh-panel fh-lobby"><h2>Online rooms</h2><p data-notice role="status">'+esc(notice)+'</p><div class="fh-lobby-row"><label>Visibility <select id="fh-visibility"><option>public</option><option>private</option></select></label>'+button('create','Create room')+'</div><h2>Discover available rooms</h2>'+list.filter(x=>x.gameId==='500'&&uid.test(x.id)).map(x=>'<p>'+link(x.visibility+' · '+x.status+' · '+x.id.slice(0,8),x.id,'room')+'</p>').join('')+'<h2>My matches</h2>'+matches.map(x=>'<p>'+link(x.status+' · '+x.id.slice(0,8),x.id,'match')+'</p>').join('')+detail+'<section data-fh-history>'+renderFHHistory(history,historyError,route)+'</section></section>'+rules()+'</div>';socialMount();
 }
 function renderMatch(){
  if(!session)return;const v=session.privateView,seat=session.viewerSeat,active=session.status==='active',turn=active&&session.turnSeat===seat&&!held&&!pending,complete=v.phase==='hand-complete'||v.phase==='match-complete';
  const name=i=>i===seat?'You':room?.seats[i]?.controller==='bot'?'Computer '+(i+1)+' · '+room.seats[i].difficulty:'Player '+(i+1);
  const seats=[2,3,1,0].map(relative=>{const i=(seat+relative)%4;return '<section class="fh-player fh-seat-'+relative+(i===v.turn?' fh-turn':'')+(i===v.inactive?' fh-inactive':'')+'" data-seat="'+i+'"><div class="fh-player-main"><img class="fh-avatar" src="'+FH_AVATARS[i]+'" alt=""><div><strong>'+esc(name(i))+'</strong><small>Team '+(i%2+1)+' · Tricks '+v.wins[i]+'</small></div></div><div class="fh-count"><img class="fh-back" src="'+FH_BACK+'" alt="">'+v.handCounts[i]+' cards'+(v.dealer===i?' · Dealer':'')+'</div></section>';}).join('');
  const visible=held?.plays??v.trick;
  const trick=[2,3,1,0].map(relative=>{const i=(seat+relative)%4,p=visible.find(x=>x.seat===i);return '<div class="fh-trick-seat fh-trick-'+relative+'"><span>'+esc(name(i))+'</span>'+(p?'<div class="fh-played" data-played="'+esc(p.card)+'">'+card(p.card)+(p.nominate?'<small>'+esc(p.nominate)+'</small>':'')+'</div>':'<div class="fh-empty-card"></div>')+'</div>';}).join('');
  const count=v.phase==='kitty-discard'?6:['nullo-discard','nullo-exchange','playing'].includes(v.phase)?1:0;
  order=order.filter(x=>v.hand.includes(x));for(const c of v.hand)if(!order.includes(c))order.push(c);
  const hand=order.map(c=>{const legal=v.phase==='playing'?v.legalCards.some(x=>x.card===c):count>0;return '<button type="button" data-action="card" data-card="'+esc(c)+'" '+(!turn||!legal&&!arranging?'disabled ':'')+'aria-label="'+esc(c)+'" aria-pressed="'+selected.includes(c)+'" class="fh-card'+(legal?' fh-legal':'')+(selected.includes(c)?' fh-selected':'')+'">'+card(c)+'</button>';}).join('');
  let actions='';
  if(held)actions='<p data-hold class="fh-hold">'+esc(name(held.winner))+' wins the trick</p>';
  else if(!active)actions='<section class="fh-final" data-terminal><h2>'+ (session.status==='finished'?'Final match summary':'Match ended — '+esc(session.status))+'</h2><p>'+v.scores.map((n,i)=>'Team '+(i+1)+': '+n).join(' · ')+' · '+v.completedHands+' completed hands</p><p>'+(session.status==='finished'&&v.winner>=0?'Team '+(v.winner+1)+' wins the match':esc(session.finishedReason||session.status)+' — no competitive win recorded')+'</p>'+ (['finished','resigned','timed_out'].includes(session.status)?button('rematch','Request rematch'):'')+link('Return to lobby',session.roomId,'room')+'</section>';
  else if(pending)actions='<p>Synchronizing submitted action…</p>';
  else if(!turn)actions='<p>Waiting for '+esc(name(v.turn))+'</p>';
  else if(v.phase==='bidding')actions='<label>Contract <select id="fh-online-bid"><option value="">Choose</option>'+v.legalBids.filter(x=>x!=='pass').map(x=>'<option value="'+esc(x)+'" '+(bid===x?'selected':'')+'>'+esc(x)+' · '+contractPoints(x)+'</option>').join('')+'</select></label>'+button('bid','Confirm bid',!bid)+button('pass','Pass');
  else if(v.phase==='hand-complete')actions=button('advance','Next deal');
  else if(count){const choices=v.phase==='playing'?v.legalCards.filter(x=>x.card===selected[0]):[];actions='<span>'+(v.phase==='kitty-discard'?'Discard six':v.phase==='nullo-exchange'?'Give one card to partner':v.phase==='nullo-discard'?'Discard one':'Play a legal card')+' · '+selected.length+'/'+count+'</span>'+(choices.some(x=>x.nominate)?'<select id="fh-online-nomination"><option value="">Nominate suit</option>'+choices.map(x=>'<option '+(nomination===x.nominate?'selected':'')+'>'+esc(x.nominate)+'</option>').join('')+'</select>':'')+button('confirm','Confirm',selected.length!==count||v.phase==='playing'&&!choices.some(x=>x.nominate===nomination));}
  const settlement=complete&&v.lastSettlement?'<p>'+esc(v.lastSettlement.contract)+' · '+(v.lastSettlement.success?'Made':'Failed')+' · Team '+(v.lastSettlement.awarded+1)+' +'+v.lastSettlement.points+'</p>':'';
  root.innerHTML='<div class="fh-shell fh-online-shell" data-phase="'+esc(v.phase)+'" data-sequence="'+session.sequence+'" data-turn="'+(session.turnSeat??-1)+'" data-viewer="'+seat+'">'+header()+'<div class="fh-main"><section class="fh-board fh-felt-blue"><div class="fh-seats">'+seats+'</div><div class="fh-table"><div class="fh-trick">'+trick+'</div></div></section><aside class="fh-side"><section class="fh-panel"><h2>Team scores · Target 1,000</h2><div class="fh-score-numbers">'+v.scores.map((s,i)=>'<div>Team '+(i+1)+'<strong data-score="'+i+'">'+s+'</strong></div>').join('')+'</div></section><section class="fh-panel"><h2>'+esc(v.contract||'Bidding')+'</h2><p>Deal '+v.dealNumber+' · '+v.history.length+'/10 tricks</p><p>'+esc(v.lead||'')+'</p>'+settlement+'</section><section class="fh-panel"><h2>Auction</h2>'+v.auction.map(x=>'<p>'+esc(name(x.seat))+' · '+esc(x.contract)+'</p>').join('')+'<p data-deadline>'+esc(session.deadline||'')+'</p></section><section data-fh-chat></section></aside></div><section class="fh-bottom"><p data-notice role="status">'+esc(notice)+'</p><div class="fh-status" data-status>'+esc(v.phase)+' · '+(active?esc(name(v.turn)):esc(session.status))+'</div><div class="fh-hand" data-hand>'+hand+'</div><div class="fh-decision">'+actions+'</div><div class="fh-hand-tools">'+button('sort','Sort hand')+(active?button('resign','Leave match (abandon)',!!pending):'')+'</div></section>'+rules()+'</div>';socialMount();
 }
 function adopt(n){if(!acceptsFHSession(session,n,id))throw Error('Invalid or stale seat projection');if(session&&n.sequence===session.sequence)return;
  const prior=session?.privateView,v=n.privateView;
  if((prior&&prior.dealNumber===v.dealNumber&&v.history.length>prior.history.length)||(!prior&&v.history.length>0&&v.trick.length===0&&Date.now()-Date.parse(n.updatedAt)<1050)){held=v.history.at(-1);holdUntil=performance.now()+1050;}
  session=n;selected=[];bid='';nomination='';order=order.filter(x=>v.hand.includes(x));
 }
 async function refresh(){if(!live||busy)return;busy=true;controller=new AbortController();try{
  if(id){
   if(pending){try{const r=await post(base+'/'+id+'/action',pending);adopt(r.session);setPending(null);}catch(e){if([400,403,404,409].includes(e.status)){setPending(null);status(e.message);}else throw e;}}
   const r=await get(base+'/'+id);adopt(r.session);
   if(!room){const r=await get(rooms+'/'+session.roomId);room=r.room;}
   if(held&&performance.now()>=holdUntil)held=null;
   const sig=JSON.stringify([session.sequence,!!held,!!pending,notice]);
   if(sig!==lastSignature&&!root.querySelector('dialog[open]')){lastSignature=sig;renderMatch();}
  }else{
   const [me,rs,ms]=await Promise.all([get('/v1/me'),get(rooms),get(base)]);viewer=me.profile.subject;
   let friends=[];if(roomID){room=(await get(rooms+'/'+roomID)).room;if(room.gameId!=='500')throw Error('Not a 500 room.');if(room.host===viewer)friends=(await get(rooms+'/friends')).friends;}
   const matches=ms.sessions.filter(x=>x.gameId==='500'&&uid.test(x.id));
   const sig=JSON.stringify([viewer,rs.rooms.filter(x=>x.gameId==='500'),matches,room,friends,notice]);if(sig!==lastSignature&&!root.querySelector('dialog[open]')&&!root.contains(document.activeElement?.closest('select'))){lastSignature=sig;renderLobby(rs.rooms,matches,friends);if(!history&&!historyError)void loadHistory();}
  }
 }catch(e){if(live){if([401,403,404].includes(e.status)){session=null;room=null;history=null;social?.dispose();social=null;root.innerHTML='<div class="fh-shell">'+header()+'<section class="fh-panel"><p data-notice>'+esc(e.message)+'</p></section>'+rules()+'</div>';}else status(e.message);}}finally{busy=false;controller=null;}}
 async function send(kind,fields={}){if(pending||held||!session||session.status!=='active'||session.turnSeat!==session.viewerSeat)return;
  const request={requestId:crypto.randomUUID(),action:'move',expectedSequence:session.sequence+1,move:{kind,version:session.privateView.version,seat:session.viewerSeat,...fields}};setPending(request);lastSignature='';renderMatch();await refresh();}
 // Serialize user intent with background reads instead of silently dropping
 // clicks during a poll. Rebase unrelated roster changes, not the target seat.
 async function acquireAction(){if(actionWaiting||!live)return false;actionWaiting=true;const limit=performance.now()+10000;while(busy&&live&&performance.now()<limit)await new Promise(r=>setTimeout(r,25));if(!live||busy){actionWaiting=false;if(live)status('Synchronization busy; retry your action.');return false;}busy=true;controller=new AbortController();return true;}
 function releaseAction(){busy=false;actionWaiting=false;controller=null;}
 async function lifecycle(action){if(!session||pending||actionWaiting)return;
  if(action==='resign'&&(session.status!=='active'||!confirm('Abandon this match? It will be recorded separately from completed competitive matches.')))return;
  if(!await acquireAction())return;
  try{
   if(!session||pending)return;
   if(action==='resign'){if(session.status!=='active')return;setPending({requestId:crypto.randomUUID(),action:'resign',expectedSequence:session.sequence+1});lastSignature='';renderMatch();return;}
   if(!['finished','resigned','timed_out'].includes(session.status))return;
   rematchRequest??=crypto.randomUUID();const r=await post(base+'/'+id+'/rematch',{requestId:rematchRequest});location.assign(route+'?room='+r.room.id);
  }catch(e){status(e.message);}finally{releaseAction();lastSignature='';await refresh();}}
 async function lobbyAct(action,seat){if(actionWaiting||!live)return;
  const displayed=room,original=displayed?.seats?.find(s=>s.index===seat);
  const visibility=root.querySelector('#fh-visibility')?.value;
  const difficulty=root.querySelector('[data-difficulty="'+seat+'"]')?.value;
  const target=root.querySelector('[data-friend="'+seat+'"]')?.value;
  if(!await acquireAction())return;
  try{
   if(action==='create'){const r=await post(rooms,{gameId:'500',seatCount:4,visibility});location.assign(route+'?room='+r.room.id);return;}
   if(!displayed)throw Error('Room unavailable.');
   room=(await get(rooms+'/'+displayed.id)).room;
   if(room.gameId!=='500'||room.id!==displayed.id||!['open','ready'].includes(room.status))throw Error('Room changed; review current state.');
   if(action==='start'){if(room.status!=='ready')throw Error('Room changed; review current roster.');const r=await post(base,{roomId:room.id});location.assign(route+'?match='+r.session.id);return;}
   const current=room.seats.find(s=>s.index===seat);
   if(!original||!current||['controller','subject','difficulty','team'].some(k=>original[k]!==current[k]))throw Error('Seat changed; review current roster.');
   const data={action,seat,expectedRevision:room.revision};
   if(action==='bot')data.difficulty=difficulty;
   if(action==='invite')data.target=target;
   room=(await post(rooms+'/'+room.id+'/change',data)).room;notice='';if(['leave','cancel-room','decline'].includes(action))location.assign(route);
  }catch(e){status(e.message);}finally{releaseAction();lastSignature='';await refresh();}}
 function click(e){const b=e.target.closest('[data-action]');if(!b||b.disabled)return;const a=b.dataset.action;
  if(a==='rules'){root.querySelector('dialog')?.showModal();return;}if(a==='close'){root.querySelector('dialog')?.close();lastSignature='';return;}if(a==='print'){window.print();return;}if(a==='fullscreen'){if(document.fullscreenElement)document.exitFullscreen?.();else root.requestFullscreen?.();return;}
  if(a==='refresh-history'){void loadHistory();return;}if(a==='resign'||a==='rematch'){void lifecycle(a);return;}if(!id){void lobbyAct(a,Number(b.dataset.seat));return;}if(!session||held||pending)return;const v=session.privateView;
  if(a==='sort'){order.sort();renderMatch();return;}
  if(session.turnSeat!==session.viewerSeat||session.status!=='active')return;
  if(a==='card'){const c=b.dataset.card,n=v.phase==='kitty-discard'?6:1;if(selected.includes(c))selected=selected.filter(x=>x!==c);else if(n===1)selected=[c];else if(selected.length<n)selected.push(c);nomination='';renderMatch();return;}
  if(a==='pass')void send('bid',{contract:'pass'});if(a==='bid')void send('bid',{contract:bid});if(a==='advance')void send('advance');
  if(a==='confirm'){if(v.phase==='nullo-exchange')void send('exchange',{card:selected[0]});else if(v.phase==='playing')void send('play',{card:selected[0],nominate:nomination});else void send('discard',{cards:[...selected]});}
 }
 function change(e){if(e.target.id==='fh-online-bid'){bid=e.target.value;renderMatch();}else if(e.target.id==='fh-online-nomination'){nomination=e.target.value;renderMatch();}}
 root.addEventListener('click',click);root.addEventListener('change',change);
 root.innerHTML='<div class="fh-shell">'+header()+'<section class="fh-panel"><p data-notice>Connecting…</p></section>'+rules()+'</div>';
 const tick=async()=>{await refresh();if(live)timer=setTimeout(tick,id?1000:3000);};void tick();
 return {dispose(){live=false;clearTimeout(timer);controller?.abort();social?.dispose();root.removeEventListener('click',click);root.removeEventListener('change',change);root.replaceChildren();}};
}
const root=typeof document==='undefined'?null:document.querySelector('#fh-online');
if(root){
 if(previewAllowed(location.hostname))mountFHOnline(root);
 else if(productionHost(location.hostname)){
  root.innerHTML='<p role="status">Checking online availability…</p><a href="/core/five-hundred-table.html">Play local 500 — no wallet</a>';
  void (async()=>{try{const r=await fetch('/social-api/five-hundred-readiness',{cache:'no-store',credentials:'omit',signal:AbortSignal.timeout(8000)});authorizedProduction=r.ok&&acceptsFHReadiness(await r.json());}catch{}if(authorizedProduction)mountFHOnline(root);else root.querySelector('[role=status]').textContent='Online 500 is not available yet. Local play is available.';})();
 }else root.textContent='Online 500 is not available on this host.';
}
