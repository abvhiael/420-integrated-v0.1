import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {bindGoTabletop} from './go-tabletop.js';
import {openGoReview,decodeGoReviewJournal} from './go-review.js';
import {mountRoomChat} from './classic-room-chat.js';
import {mountGoMyGames,mountGoNotifications,requestGoInvitation} from './go-history.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
const int=(x,l,h)=>Number.isSafeInteger(x)&&x>=l&&x<=h;
const arr=(x,n,f)=>Array.isArray(x)&&x.length===n&&x.every(f);
const points=x=>Array.isArray(x)&&x.length<=361&&x.every(p=>int(p,0,360))&&new Set(x).size===x.length;
const colors=['','Black','White'];
const profiles={'timed':[600000,0,0],'5+0':[300000,0,0],'10+0':[600000,0,0],'30+0':[1800000,0,0],'60+0':[3600000,0,0],'10+5x30':[600000,5,30000],'30+5x30':[1800000,5,30000],'5+3x60':[300000,3,60000]};
const board=b=>arr(b,361,c=>int(c,0,2));
export function normalizeGoSession(r,id){
 const s=r?.data?.session,v=s?.privateView;
 if(r?.status!==200||!safe(r)||!isSubjectID(id)||s?.id!==id||!isSubjectID(s.roomId)||s.gameId!=='go'||s.seatCount!==2||!int(s.viewerSeat,0,1)||!int(s.sequence,1,4097)||s.rulesVersion!=='v1'||!/^[0-9a-f]{64}$/.test(s.rulesHash)||!v||!['active','scoring','confirmation','cycle','finished'].includes(v.phase)||!int(v.revision,0,4096)||v.revision+1!==s.sequence||!board(v.board)||!(v.phase==='finished'?v.turn===0:int(v.turn,1,2))||!points(v.legalPoints)||!arr(v.captures,2,n=>int(n,0,361*4096))||!points(v.dead)||!points(v.seki)||!arr(v.accepted,2,n=>typeof n==='boolean')||![0,2,3,4,5,6,7,8,9].includes(v.handicap)||v.komi!==(v.handicap?1:13)||!int(v.ko,-1,360)||!int(v.last,-1,360)||!arr(v.scores,2,n=>int(n,-100,3000000))||!arr(v.proposedScores,2,n=>int(n,-100,3000000))||!int(v.winner,0,2))return null;
 if((v.phase==='scoring'||v.phase==='finished'&&v.reason==='score')&&(typeof v.territory!=='string'||!/^[0-9ab]{361}$/.test(v.territory)))return null;
 if(v.phase==='confirmation'&&(!board(v.confirmation)||!int(v.confirmationTurn,1,2)||!arr(v.confirmationBans,2,points)))return null;
 if(s.status==='active'?(v.phase==='finished'||s.turnSeat!==v.turn-1||s.winnerSeat!=null):s.status!=='finished'||v.phase!=='finished'||s.turnSeat!=null||s.winnerSeat!==(v.winner?v.winner-1:null))return null;
 const t=v.timing;if(t!==null){const p=profiles[t?.profile];if(!p||!int(t.at,1,253402300799999)||!arr(t.remaining,2,n=>int(n,0,p[0]))||(p[1]>0?!arr(t.periods,2,n=>int(n,0,p[1])):t.periods!==undefined))return null;
 const deadline=v.phase==='active'?t.at+t.remaining[v.turn-1]+(t.periods?.[v.turn-1]??0)*p[2]:null;if(deadline===null?s.deadline!==null:Date.parse(s.deadline)!==deadline)return null;
 }else if(s.deadline!==null)return null;
 return {id,roomId:s.roomId,seat:s.viewerSeat,sequence:s.sequence,status:s.status,view:v};
}
export function goOnlineClocks(v,now){
 if(!v?.timing)return {Black:'Untimed',White:'Untimed'};const t=v.timing,p=profiles[t.profile],out={};
 for(let i=0;i<2;i++){let elapsed=v.phase==='active'&&v.turn===i+1?Math.max(0,now-t.at):0,main=Math.max(0,t.remaining[i]-elapsed),periods=t.periods?.[i]??0;
 if(main===0&&periods){elapsed=Math.max(0,elapsed-t.remaining[i]);periods=Math.max(0,periods-Math.floor(elapsed/p[2]));main=periods?p[2]-elapsed%p[2]:0}const sec=Math.ceil(main/1000);out[colors[i+1]]=Math.floor(sec/60)+':'+String(sec%60).padStart(2,'0')+(t.periods?' · '+periods+' periods':'');
 }return out;
}
const empty={stones:Array(361).fill(null),turn:'Black',captures:{Black:0,White:0},move:0,last:null,legal:[],clocks:{Black:'—',White:'—'},komi:'—',phase:'setup',status:'Checking authenticated match'};
function project(s){const v=s.view,turn=v.phase==='confirmation'?v.confirmationTurn:v.turn,b=v.phase==='confirmation'?v.confirmation:v.board,active=['active','confirmation'].includes(v.phase),can=active?turn===s.seat+1:['scoring','cycle'].includes(v.phase);const territory=v.territory?Array.from(v.territory,c=>parseInt(c,16)):null;return {territory,removed:territory?territory.flatMap((n,i)=>v.board[i]&&(n===5||n===6)?[i]:[]):[],accepted:v.accepted,scores:v.phase==='scoring'?v.proposedScores:v.scores,stones:b.map(c=>colors[c]||null),turn:colors[turn],captures:{Black:v.captures[0],White:v.captures[1]},move:v.revision,last:v.last,legal:active&&can?v.legalPoints:[],phase:v.phase,humanCanAct:can,dead:v.dead,seki:v.seki,clocks:goOnlineClocks(v,Date.now()),komi:String(v.komi/2),status:v.phase==='finished'?(v.winner?colors[v.winner]+' wins':'No winner')+' · '+v.reason:v.phase==='scoring'?'Scoring · Black '+v.proposedScores[0]/2+' / White '+v.proposedScores[1]/2:v.phase==='cycle'?'Repetition · agree no result or resume':(v.phase==='confirmation'?'Hypothetical confirmation · ':'')+colors[turn]+' to play'};}
const validMove=m=>m&&['place','pass','dead','seki','accept','resume','resign','noresult','confirm-start','confirm-end','confirm-place','confirm-pass','confirm-ko-pass'].includes(m.type)&&Object.keys(m).every(k=>k==='type'||k==='point')&&(['place','dead','seki','confirm-place','confirm-ko-pass'].includes(m.type)?int(m.point,0,360):m.point===undefined);
export function mountGoNetwork(root,host,id,{win=window,fetchImpl=fetch}={}){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),doc=host.ownerDocument;
 let disposed=false,session=null,actor=null,room=null,chat=null,reading=null,busy=false,reviewing=false,timer=null,lastPresence=0,presence=null;
 const current=()=>!disposed&&host.isConnected&&win.navigator.onLine!==false&&new URLSearchParams(win.location.search).get('session')===id;
 const request=async(path,options={})=>{const c=new AbortController(),t=win.setTimeout(()=>c.abort(),8000);try{return await client.request(path,{...options,signal:c.signal})}finally{win.clearTimeout(t)}};
 const principal=async()=>{const r=await request('/v1/me'),p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error('Sign in with 420ID');return p.subject};
 const header=host.querySelector('.go-header'),notice=doc.createElement('p');notice.dataset.goOnlineStatus='';notice.setAttribute('role','status');header.after(notice);header.querySelector('span').textContent='Online Go · authoritative account session';
 const myGames=doc.createElement('a');myGames.href='/account/games';myGames.textContent='My Games';header.append(myGames);
 const rematch=doc.createElement('button');rematch.type='button';rematch.dataset.goOnlineRematch='';rematch.textContent='Invite rematch';rematch.hidden=true;notice.after(rematch);
 for(const c of ['Black','White']){const p=doc.createElement('p');p.dataset.goPresence=c;p.textContent='Connecting';host.querySelector('.go-seat[aria-label="'+c+' player"] div').append(p)}
 const controls=doc.createElement('div');controls.className='go-actions';controls.hidden=true;controls.innerHTML='<label>Mark group <select><option value="dead">Dead / living</option><option value="seki">Seki</option></select></label>'+Object.entries({'accept':'Accept score','resume':'Resume play','confirm-start':'Confirm dispute','confirm-end':'End confirmation','confirm-ko-pass':'Pass specific ko','noresult':'Agree no result'}).map(([t,label])=>'<button type="button" data-go-online-action="'+t+'">'+label+'</button>').join('');
 host.querySelector('.go-actions').after(controls);
 const table=bindGoTabletop(root,{initialView:empty,onAction:a=>void act(a)});
 const say=s=>notice.textContent=s,key=who=>'go.online.pending.v1:'+who+':'+id;
 const load=(who,seat)=>{try{const raw=win.localStorage.getItem(key(who));if(!raw)return null;const p=JSON.parse(raw),b=p.body;if(raw.length<=1024&&p.actor===who&&p.seat===seat&&p.id===id&&isSubjectID(b?.requestId)&&int(b.expectedSequence,2,4097)&&b.action==='move'&&validMove(b.move)&&Object.keys(b).length===4)return b;win.localStorage.removeItem(key(who))}catch{}return null};
 const forget=(who,b)=>{try{if(JSON.parse(win.localStorage.getItem(key(who)))?.body?.requestId===b.requestId)win.localStorage.removeItem(key(who))}catch{}};
 const clear=message=>{const dialog=host.querySelector('[data-go-dialog]');if(dialog.open)dialog.close();session=null;room=null;actor=null;presence=null;lastPresence=0;rematch.hidden=true;for(const p of host.querySelectorAll('[data-go-presence]'))p.textContent='Disconnected';chat?.destroy();chat=null;table.update(empty);controls.hidden=true;host.querySelector('.go-chat').textContent='Room chat unavailable until authenticated';say(message)};
 async function send(body,who,seat){if(await principal()!==who||!current())throw Error('Account changed');const r=await request('/v1/classic-sessions/'+id+'/action',{method:'POST',body});if(await principal()!==who||!current())throw Error('Account changed');const s=normalizeGoSession(r,id),ack=r.data?.acknowledgement;if(s&&s.seat===seat&&s.sequence>=body.expectedSequence&&ack?.requestId===body.requestId&&ack.sequence===body.expectedSequence){forget(who,body);return s}if([400,403,404,409].includes(r.status)){forget(who,body);return null}throw Error('Action not confirmed')}
 function publish(s){if(!current()||session&&s.sequence<session.sequence)return;session=s;rematch.hidden=s.status!=='finished';const v=s.view,p=project(s);table.update(p);controls.hidden=!['scoring','confirmation','cycle'].includes(v.phase);controls.querySelector('select').hidden=v.phase!=='scoring';for(const b of controls.querySelectorAll('button')){const t=b.dataset.goOnlineAction;b.hidden=v.phase==='scoring'?!['accept','resume','confirm-start'].includes(t):v.phase==='confirmation'?!['confirm-end','confirm-ko-pass'].includes(t):!['noresult','resume'].includes(t);b.disabled=(t==='accept'||t==='noresult')&&v.accepted[s.seat]}for(const [i,c] of ['Black','White'].entries())host.querySelector('.go-seat[aria-label="'+c+' player"] strong').textContent=c+' · '+(s.seat===i?'You':room.seats[i].controller==='bot'?room.seats[i].difficulty+' computer':'Opponent');for(const [i,c] of ['Black','White'].entries())host.querySelector('[data-go-presence="'+c+'"]').textContent=room.seats[i].controller==='bot'?'Computer':presence?.find(p=>p.seat===i)?.online?'Online':'Offline or reconnecting';say('Authenticated · '+colors[s.seat+1]+' · revision '+s.sequence+' · '+(s.status==='active'&&p.humanCanAct?'Your turn · ':'')+p.status)}
 async function read(){const who=await principal();if(!current())return;if(actor&&actor!==who)clear('Account changed. Reconnecting.');let s=normalizeGoSession(await request('/v1/classic-sessions/'+id),id);if(!s)throw Error('Match unavailable');const rr=await request('/v1/classic-rooms/'+s.roomId),r=rr.status===200&&safe(rr)?normalizeClassicRoom(rr.data.room,true):null;if(!r||r.gameId!=='go'||r.id!==s.roomId||r.seats[s.seat]?.subject!==who||r.seats[s.seat]?.controller!=='human'||await principal()!==who||!current())throw Error('Seat access denied');if(session&&session.seat!==s.seat)throw Error('Seat changed');actor=who;room=r;if(Date.now()-lastPresence>=5000){const beat=await request('/v1/classic-rooms/'+s.roomId+'/presence',{method:'POST',body:{}}),p=beat.data?.presence,humans=r.seats.filter(x=>x.controller==='human').map(x=>x.index);if(beat.status!==200||!safe(beat)||beat.data.playable!==false||p?.roomId!==r.id||p.revision!==r.revision||p.leaseSeconds!==20||!Array.isArray(p.seats)||p.seats.length!==humans.length||p.seats.some((x,i)=>x.seat!==humans[i]||typeof x.online!=='boolean'))throw Error('Presence unavailable');presence=p.seats;lastPresence=Date.now()}const pending=load(who,s.seat);if(pending){const ack=await send(pending,who,s.seat);if(ack&&ack.sequence>=s.sequence)s=ack;else if(!ack)s=normalizeGoSession(await request('/v1/classic-sessions/'+id),id)}if(!s||s.roomId!==r.id||r.seats[s.seat]?.subject!==who||await principal()!==who||!current())throw Error('Identity changed');publish(s);if(!chat){const node=host.querySelector('.go-chat');node.replaceChildren();chat=mountRoomChat(node,{client,roomId:s.roomId,principal,actor:who,win})}}
 function schedule(){win.clearTimeout(timer);if(current())timer=win.setTimeout(refresh,1000)}
 function refresh(){if(!current()||reading||busy)return;reading=(async()=>{try{await read()}catch{if(current())clear('Match unavailable · checking 420ID and reconnecting')}finally{reading=null;if(!busy)schedule()}})();return reading}
 async function act(a){if(a.type==='options'){host.classList.toggle('go-reduced');return}if(a.type==='review'){if(reviewing||host.querySelector('[data-go-dialog]').open)return;if(!current()||session?.status!=='finished'||!actor){say('Review is available after the authoritative match finishes.');return}const before=session,who=actor,v=before.view;reviewing=true;try{const r=await request('/v1/classic-sessions/'+id+'/go-review'),j=r.data?.review;if(r.status!==200||!safe(r)||j?.sessionId!==id||j.sequence!==before.sequence||await principal()!==who||actor!==who||session?.sequence!==before.sequence||!current())throw Error('Review access denied');const history=decodeGoReviewJournal(j.journal,v.revision);openGoReview(host,{config:{handicap:v.handicap,komi:v.komi,clock:0},history,online:true,terminal:{winner:v.winner,reason:v.reason,scores:v.scores}},win)}catch{say('Verified review unavailable; reconnect and retry.')}finally{reviewing=false}return}if(!current()||!session||busy||session.status!=='active')return;const before=session,who=actor,v=before.view,can=project(before).humanCanAct;let type=a.type,point=a.index;if(type==='score')type='accept';if(type==='dead')type=controls.querySelector('select').value;if(v.phase==='confirmation'&&type==='place')type='confirm-place';if(v.phase==='confirmation'&&type==='pass')type='confirm-pass';if(type==='confirm-ko-pass')point=v.confirmationBans[before.seat][0];if(!can&&!['resign','resume','confirm-end'].includes(type)||['accept','noresult'].includes(type)&&v.accepted[before.seat])return;if(type==='resign'&&!win.confirm('Resign this online match?'))return;const move={type,...(point===undefined?{}:{point})};if(!validMove(move))return;busy=true;win.clearTimeout(timer);try{if(reading)await reading;if(!session||actor!==who||session.sequence!==before.sequence||!current())throw Error('Revision changed');if(load(who,before.seat))throw Error('Previous command awaiting reconciliation');const body={requestId:win.crypto.randomUUID(),expectedSequence:before.sequence+1,action:'move',move};win.localStorage.setItem(key(who),JSON.stringify({actor:who,id,seat:before.seat,body}));const s=await send(body,who,before.seat);if(!s||s.roomId!==before.roomId)throw Error('Move rejected');publish(s)}catch{say('Action not confirmed · reconciling authoritative state');try{await read()}catch{clear('Match unavailable · reconnecting')}}finally{busy=false;schedule()}}
 for(const b of controls.querySelectorAll('button'))b.onclick=()=>void act({type:b.dataset.goOnlineAction});
 rematch.onclick=async()=>{if(!current()||!actor||session?.status!=='finished'||busy)return;busy=true;rematch.disabled=true;const who=actor;try{const roomId=await requestGoInvitation(client,win,who,'rematch',id,principal);if(current())win.location.assign('/games/rooms/'+roomId)}catch{say('Rematch not confirmed. Check My Games and existing rooms.')}finally{busy=false;rematch.disabled=false;schedule()}};
 const tick=win.setInterval(()=>{if(!current()||!session)return;const clocks=goOnlineClocks(session.view,Date.now());for(const c of ['Black','White'])host.querySelector('[data-go-clock="'+c+'"]').textContent=clocks[c]},250);
 const offline=()=>{if(!disposed&&host.isConnected)clear('Offline · reconnect to recover match')};win.addEventListener('offline',offline);win.addEventListener('online',refresh);void refresh();
 return ()=>{disposed=true;win.clearTimeout(timer);win.clearInterval(tick);win.removeEventListener('offline',offline);win.removeEventListener('online',refresh);chat?.destroy()};
}
let mounted=null,sessionKey=null,dispose=null;
// Room-scoped draft survives presence/event polling that replaces the form.
let startDraft=null,startPending=null;
const onlineKey=win=>win.location.pathname.replace(/\/+$/,'')==='/games/go/play'?new URLSearchParams(win.location.search).get('session'):null;
export function preserveGoOnline(root,win,enabled){return enabled&&onlineKey(win)!==null&&onlineKey(win)===sessionKey&&mounted?.isConnected&&root.contains(mounted)}
export function bindGoOnline(root,win=window,{enabled=false}={}){
 const notifications=root.querySelector('[data-go-notifications]');if(enabled&&notifications&&!notifications.dataset.bound){notifications.dataset.bound='true';mountGoNotifications(notifications,win)}
 const listing=root.querySelector('[data-go-my-games]');if(enabled&&listing&&!listing.dataset.bound){listing.dataset.bound='true';void mountGoMyGames(listing,win)}
 const key=onlineKey(win),host=key!==null?root.querySelector('[data-go-tabletop]'):null;
 if(host!==mounted||key!==sessionKey){dispose?.();dispose=null;mounted=host;sessionKey=key;if(host){if(!enabled||!isSubjectID(key))host.textContent='Online Go is not available. Sign in with 420ID on an enabled deployment.';else dispose=mountGoNetwork(root,host,key,{win})}}
 const roomId=win.location.pathname.split('/').at(-1);
 if(startDraft?.roomId!==roomId||!enabled)startDraft=null;
 const form=root.querySelector('[data-go-room-start]');
 if(enabled&&form&&isSubjectID(roomId)&&!form.dataset.bound){
  form.dataset.bound='true';
  const select=form.elements.namedItem('clockProfile'),button=form.querySelector('button');
  const allowed=p=>p==='untimed'||Object.hasOwn(profiles,p);
  if(startDraft&&allowed(startDraft.profile))select.value=startDraft.profile;
  const capture=()=>{if(allowed(select.value))startDraft={roomId,profile:select.value}};
  select.addEventListener('input',capture);select.addEventListener('change',capture);
  button.disabled=select.disabled=startPending===roomId;
  form.addEventListener('submit',async e=>{
   e.preventDefault();
   if(startPending!==null||win.location.pathname.split('/').at(-1)!==roomId||!allowed(select.value))return;
   capture();const clockProfile=startDraft.profile;
   startPending=roomId;button.disabled=select.disabled=true;
   try{
    const r=await createAccountSocialClient({enabled:true}).request('/v1/classic-sessions',{method:'POST',body:{roomId,clockProfile}}),s=r.data?.session;
    if(r.status!==201||!safe(r)||s?.gameId!=='go'||s.roomId!==roomId||!isSubjectID(s.id)||(s.privateView?.timing?.profile??'untimed')!==clockProfile)throw Error('Start profile not confirmed');
    if(win.location.pathname.split('/').at(-1)===roomId){startDraft=null;win.location.assign('/games/go/play?session='+s.id)}
   }catch{
    const live=root.querySelector('[data-go-room-start] [role=status]');if(win.location.pathname.split('/').at(-1)===roomId&&live)live.textContent='Start or clock profile not confirmed. Refresh room before retrying.';
   }finally{
    startPending=null;
    if(win.location.pathname.split('/').at(-1)===roomId){const live=root.querySelector('[data-go-room-start]');if(live){live.querySelector('button').disabled=false;live.elements.namedItem('clockProfile').disabled=false}}
   }
  })
 }
 return key!==null;
}
