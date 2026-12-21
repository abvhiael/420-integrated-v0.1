import {isSubjectID,createAccountSocialClient} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';

const int=(x,min,max)=>Number.isSafeInteger(x)&&x>=min&&x<=max;
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
export function normalizeGoHistory(r){
 const h=r?.data?.history;if(r?.status!==200||!safe(r)||!h||!Array.isArray(h.matches)||h.matches.length>20||!Array.isArray(h.invitations)||h.invitations.length>20)return null;
 const stats={sampleSize:0,completed:0,wins:0,losses:0,draws:0,noResults:0};
 const ids=new Set();
 for(const m of h.matches){
  if(!m||!isSubjectID(m.id)||ids.has(m.id)||!isSubjectID(m.roomId)||m.gameId!=='go'||m.seatCount!==2||!int(m.viewerSeat,0,1)||!int(m.sequence,1,4097)||!Number.isFinite(Date.parse(m.updatedAt))||!Array.isArray(m.scores)||m.scores.length!==2||!m.scores.every(n=>int(n,0,3000000)))return null;
  ids.add(m.id);const [b,w]=m.scores;
  if(m.status==='active'){if(m.goReason||m.winnerSeat!==null||b||w||typeof m.interrupted!=='boolean'||!int(m.turnSeat,0,1))return null;continue}
  if(m.status!=='finished'||m.turnSeat!==null||m.interrupted!==undefined)return null;
  stats.sampleSize++;stats.completed++;
  const winner=m.winnerSeat,reason=m.goReason;
  if(reason==='score'){if(winner!==(b===w?null:b>w?0:1))return null;if(winner===null){stats.draws++;continue}}
  else if(['resign','timeout'].includes(reason)){if(!int(winner,0,1)||b||w)return null}
  else if(['no-result','journal-capacity'].includes(reason)){if(winner!==null||b||w)return null;stats.noResults++;continue}
  else return null;
  stats[winner===m.viewerSeat?'wins':'losses']++;
 }
 if(!h.stats||Object.keys(stats).some(k=>h.stats[k]!==stats[k]))return null;
 const invitations=new Set();for(const i of h.invitations){if(!i||!isSubjectID(i.roomId)||invitations.has(i.roomId)||!isSubjectID(i.inviter)||!int(i.seat,0,1)||!Number.isFinite(Date.parse(i.expiresAt)))return null;invitations.add(i.roomId)}
 return h;
}
export function goResultText(m){
 if(m.status==='active')return m.interrupted?'Interrupted · resume from server':'Active';
 if(m.goReason==='score')return (m.winnerSeat===null?'Draw':m.winnerSeat===m.viewerSeat?'Won':'Lost')+' · Black '+m.scores[0]/2+' / White '+m.scores[1]/2;
 if(['no-result','journal-capacity'].includes(m.goReason))return 'No result · '+m.goReason;
 return (m.winnerSeat===m.viewerSeat?'Won':'Lost')+' · '+m.goReason;
}
export async function requestGoInvitation(client,win,actor,kind,value,principal){
 if(!isSubjectID(actor)||!isSubjectID(value)||!['challenge','rematch'].includes(kind)||await principal()!==actor)throw Error('Identity changed');
 // Retry the same immutable request ID if the network loses the response.
 const key='go.invite.v1:'+actor+':'+kind+':'+value;let requestId=win.sessionStorage.getItem(key);
 if(!isSubjectID(requestId)){requestId=win.crypto.randomUUID();win.sessionStorage.setItem(key,requestId)}
 const r=await client.request(kind==='challenge'?'/v1/classic-sessions/challenge-go':'/v1/classic-sessions/'+value+'/rematch',{method:'POST',body:kind==='challenge'?{target:value,requestId}:{requestId}});
 const room=r.status===201&&safe(r)&&r.data.playable===false?normalizeClassicRoom(r.data.room,true):null;
 if(!room||room.gameId!=='go'||room.host!==actor||room.visibility!=='private'||!['open','ready'].includes(room.status)||!room.seats.some(s=>s.controller==='human'&&s.subject===actor)||kind==='challenge'&&(room.goRematch||room.seats[1]?.subject!==value||room.seats[1]?.controller!=='invited')||kind==='rematch'&&!room.goRematch||await principal()!==actor)throw Error('Invitation not confirmed. Check existing rooms before retrying.');
 win.sessionStorage.removeItem(key);return room.id;
}
export async function mountGoMyGames(root,win=window,fetchImpl=fetch){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),doc=root.ownerDocument;
 const current=()=>root.isConnected&&win.location.pathname==='/account/games';
 const principal=async()=>{const r=await client.request('/v1/me'),p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error('Sign in with 420ID');return p.subject};
 const el=(tag,text)=>{const n=doc.createElement(tag);if(text!==undefined)n.textContent=text;return n};
 const link=(href,text)=>{const a=el('a',text);a.href=href;return a};
 let busy=false,actor=null,timer=null,closed=false,selection='';
 const status=el('p','Checking Go matches…');status.setAttribute('role','status');root.replaceChildren(el('h2','Go My Games'),status);
 async function sync(){
  if(closed||!current()||busy)return;busy=true;
  try{
   const who=await principal();if(actor&&actor!==who)root.replaceChildren(el('h2','Go My Games'),status);
   const [r,fr]=await Promise.all([client.request('/v1/classic-sessions/history-go'),client.request('/v1/classic-rooms/friends')]);
   const h=normalizeGoHistory(r),friends=fr.data?.friends;
   if(!h||fr.status!==200||fr.data.onChain!==false||!Array.isArray(friends)||friends.length>100||friends.some(f=>!isSubjectID(f.subject)||typeof f.displayName!=='string'||f.displayName.length>320)||await principal()!==who||!current())throw Error();
   selection=actor===who?(root.querySelector('[data-go-challenge] select')?.value??selection):'';actor=who;const s=h.stats,nodes=[el('h2','Go My Games'),link('/games/rooms/go','Go rooms'),status];
   status.textContent=h.invitations.length+' pending invitations · '+h.matches.filter(m=>m.status==='active'&&m.turnSeat===m.viewerSeat).length+' awaiting your turn';
   const stats=el('p',s.completed+' completed · '+s.wins+' wins · '+s.losses+' losses · '+s.draws+' draws · '+s.noResults+' no-results (recent 20 matches)');stats.dataset.goStats='';nodes.push(stats);
   const list=el('section');list.append(el('h3','Go invitations'));for(const i of h.invitations)list.append(link('/games/rooms/'+i.roomId,'Open invitation · '+(i.seat===0?'Black':'White')),el('p','Expires '+new Date(i.expiresAt).toLocaleString()));if(!h.invitations.length)list.append(el('p','No pending invitations.'));nodes.push(list);
   const invite=async(kind,value)=>{if(busy||!current())return;busy=true;try{const id=await requestGoInvitation(client,win,actor,kind,value,principal);if(current()&&await principal()===actor)win.location.assign('/games/rooms/'+id)}catch{status.textContent='Invitation not confirmed. Check existing rooms before retrying.'}finally{busy=false;if(current()&&!closed){win.clearTimeout(timer);timer=win.setTimeout(sync,15000)}}};
   if(friends.length){const form=el('form'),label=el('label','Challenge a mutual friend '),select=el('select');select.name='target';for(const f of friends){const o=el('option',f.displayName);o.value=f.subject;select.append(o)}if(friends.some(f=>f.subject===selection))select.value=selection;label.append(select);const b=el('button','Send Go challenge');b.type='submit';form.dataset.goChallenge='';form.append(label,b);form.onsubmit=e=>{e.preventDefault();void invite('challenge',select.value)};nodes.push(form)}
   const matches=el('section');matches.append(el('h3','Verified Go matches'));for(const m of h.matches){const row=el('section');row.dataset.goMatch=m.id;row.append(link('/games/go/play?session='+m.id,m.status==='active'?'Resume Go':'View result'),el('p',(m.viewerSeat===0?'Black':'White')+' · '+goResultText(m)+' · '+new Date(m.updatedAt).toLocaleString()));if(m.status==='finished'){const b=el('button','Invite rematch');b.type='button';b.dataset.goRematch=m.id;b.onclick=()=>void invite('rematch',m.id);row.append(b)}matches.append(row)}if(!h.matches.length)matches.append(el('p','No matches yet.'));nodes.push(matches);root.replaceChildren(...nodes);
  }catch{if(current())root.replaceChildren(el('h2','Go My Games'),el('p','Sign in again or refresh to recover verified Go matches.'));actor=null}
  finally{busy=false;if(current()&&!closed)timer=win.setTimeout(sync,15000)}
 }
 await sync();return ()=>{closed=true;win.clearTimeout(timer)};
}

// Extend the existing Notifications surface with account-scoped Go notices.
// Wallet/on-chain notification authority is unchanged. No private engine
// projection, peer token, or locally manufactured result enters this inbox.
export function mountGoNotifications(root,win=window,fetchImpl=fetch){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),doc=root.ownerDocument;
 const current=()=>root.isConnected&&win.location.pathname==='/notifications';
 const principal=async()=>{const r=await client.request('/v1/me'),p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error();return p.subject};
 const el=(tag,text)=>{const n=doc.createElement(tag);if(text!==undefined)n.textContent=text;return n};
 const link=(href,text)=>{const a=el('a',text);a.href=href;return a};
 let busy=false;
 async function sync(){
  if(!current()||busy)return;busy=true;
  try{
   const who=await principal(),h=normalizeGoHistory(await client.request('/v1/classic-sessions/history-go'));
   if(!h||await principal()!==who||!current())throw Error();
   const list=el('ul');for(const i of h.invitations){const row=el('li');row.append(link('/games/rooms/'+i.roomId,'Go invitation · '+(i.seat===0?'Black':'White')));list.append(row)}
   for(const m of h.matches){if(m.status==='active'&&m.turnSeat!==m.viewerSeat)continue;const row=el('li');row.append(link('/games/go/play?session='+m.id,m.status==='active'?'Go · Your turn':'Go result · '+goResultText(m)));list.append(row)}
   const p=el('p',h.invitations.length+' pending invitations · '+h.matches.filter(m=>m.status==='active'&&m.turnSeat===m.viewerSeat).length+' awaiting your turn');p.setAttribute('role','status');
   root.replaceChildren(el('h2','Go notifications'),p,list,link('/account/games','Go My Games'));if(!list.children.length)list.append(el('li','No current Go notices.'));
  }catch{if(current())root.replaceChildren(el('h2','Go notifications'),el('p','Sign in with 420ID to see account match notices.'))}
  finally{busy=false;if(current())win.setTimeout(sync,15000)}
 }
 void sync();
}
