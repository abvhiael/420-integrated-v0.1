import {isSubjectID,createAccountSocialClient} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {normalizeClassicRoom} from './classic-rooms.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
export function mountDominoesLifecycle(root,{session:s,actor,client,principal,current,win,submit,previous}){
 const key=s.id+':'+s.sequence+':'+s.status+':'+actor;
 if(previous?.key===key&&previous.node.isConnected)return previous;
 previous?.node.remove();
 const doc=root.ownerDocument,node=doc.createElement('section'),button=doc.createElement('button'),message=doc.createElement('span');
 node.dataset.dmLifecycle='';button.type='button';message.setAttribute('role','status');
 const valid=()=>current()&&node.isConnected;
 if(s.status==='active'){
 button.textContent='Resign match';
 button.onclick=async()=>{if(!valid()||!win.confirm('Resign this match?'))return;button.disabled=true;try{if(await principal()!==actor||!valid())throw Error();await submit('resign');}catch{message.textContent='Resignation not confirmed.';}finally{button.disabled=false;}};
 }else{
 message.textContent='Match '+s.status+(Number.isInteger(s.winnerSeat)?' · winning seat '+(s.winnerSeat+1):'');
 button.textContent='Request rematch';button.disabled=!['finished','resigned','timed_out'].includes(s.status);
 button.onclick=async()=>{if(!valid())return;button.disabled=true;try{
 if(await principal()!==actor||!valid())throw Error();
 const k='dm.rematch.v1:'+actor+':'+s.id;let requestId=win.sessionStorage.getItem(k);if(!isSubjectID(requestId)){requestId=win.crypto.randomUUID();win.sessionStorage.setItem(k,requestId);}
 const r=await client.request('/v1/classic-sessions/'+s.id+'/rematch',{method:'POST',body:{requestId}});
 const room=r.status===201&&safe(r)&&r.data.playable===false?normalizeClassicRoom(r.data.room,true):null;
 const c=s.view.config,format=c.variant+':'+(c.partnerships?'partnerships':'individual')+':'+c.target;
 if(!room||room.host!==actor||room.gameId!=='dominoes'||room.variantId!==format||await principal()!==actor||!valid())throw Error();
 win.location.assign('/games/rooms/'+room.id);
 }catch{message.textContent='Rematch not confirmed. Retry or check rooms.';}finally{button.disabled=false;}};
 }
 node.append(message,button);const controls=root.querySelector('.dm-controls');(controls??root).append(node);return {key,node};
}
export async function mountDominoesMyGames(root,win=window,fetchImpl=fetch){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),doc=root.ownerDocument;
 const current=()=>root.isConnected&&win.location.pathname==='/account/games';
 const principal=async()=>{const r=await client.request('/v1/me');const p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error();return p.subject;};
 root.textContent='Checking Dominoes matches…';
 try{
 const actor=await principal(),r=await client.request('/v1/classic-sessions/history-dominoes'),h=r.data?.history;
 if(r.status!==200||!safe(r)||!Array.isArray(h?.matches)||h.matches.length>20||!h.stats||await principal()!==actor||!current())throw Error();
 const title=doc.createElement('h2');title.textContent='Dominoes My Games';root.replaceChildren(title);
 const stats=doc.createElement('p');stats.textContent=['sampleSize','completed','wins','losses'].map(k=>{if(!Number.isSafeInteger(h.stats[k])||h.stats[k]<0)throw Error();return k+': '+h.stats[k];}).join(' · ');root.append(stats);
 for(const s of h.matches){if(s.gameId!=='dominoes'||!isSubjectID(s.id)||!isSubjectID(s.roomId)||!['active','finished','resigned','timed_out','cancelled'].includes(s.status))throw Error();const p=doc.createElement('p'),a=doc.createElement('a');a.href='/games/dominoes/play?session='+s.id;a.textContent=(s.status==='active'?'Resume Dominoes':'View Dominoes · '+s.status)+' · '+s.id.slice(0,8);p.append(a);root.append(p);}
 if(!h.matches.length){const p=doc.createElement('p');p.textContent='No Dominoes matches.';root.append(p);}
 }catch{if(current())root.textContent='Sign in with 420ID or refresh to recover Dominoes matches.';}
}
