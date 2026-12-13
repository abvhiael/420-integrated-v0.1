import {isSubjectID,createAccountSocialClient} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
export async function mountRollinStonedMyGames(root,win=window,fetchImpl=fetch){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),doc=root.ownerDocument;
 const current=()=>root.isConnected&&win.location.pathname==='/account/games';
 const principal=async()=>{const r=await client.request('/v1/me');const p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error();return p.subject;};
 root.textContent='Checking Rollin’ Stoned matches…';
 try{
 const actor=await principal(),r=await client.request('/v1/classic-sessions/history-rollin-stoned'),h=r.data?.history;
 if(r.status!==200||!safe(r)||!Array.isArray(h?.matches)||h.matches.length>20||!h.stats||await principal()!==actor||!current())throw Error();
 const title=doc.createElement('h2');title.textContent='Rollin’ Stoned My Games';root.replaceChildren(title);
 const stats=doc.createElement('p');stats.textContent=['sampleSize','completed','wins','losses'].map(k=>{if(!Number.isSafeInteger(h.stats[k])||h.stats[k]<0)throw Error();return k+': '+h.stats[k];}).join(' · ');root.append(stats);
 for(const s of h.matches){if(s.gameId!=='rollin-stoned'||!isSubjectID(s.id)||!isSubjectID(s.roomId)||!['active','finished','resigned','timed_out','cancelled'].includes(s.status))throw Error();const p=doc.createElement('p'),a=doc.createElement('a');a.href='/games/rollin-stoned/play?session='+s.id;a.textContent=(s.status==='active'?'Resume Rollin’ Stoned':'View Rollin’ Stoned · '+s.status)+' · '+s.id.slice(0,8);p.append(a);root.append(p);}
 if(!h.matches.length){const p=doc.createElement('p');p.textContent='No Rollin’ Stoned matches.';root.append(p);}
 }catch{if(current())root.textContent='Sign in with 420ID or refresh to recover Rollin’ Stoned matches.';}
}
