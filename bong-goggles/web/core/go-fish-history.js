import {isSubjectID,createAccountSocialClient} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
export async function mountGoFishMyGames(root,win=window,fetchImpl=fetch){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),doc=root.ownerDocument;
 const current=()=>root.isConnected&&win.location.pathname==='/account/games';
 const principal=async()=>{const r=await client.request('/v1/me'),p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error();return p.subject;};
 const el=(tag,text)=>{const n=doc.createElement(tag);n.textContent=text;return n;};root.textContent='Checking Go Fish matches…';
 try{const actor=await principal(),r=await client.request('/v1/classic-sessions/history-go-fish'),h=r.data?.history;
 if(r.status!==200||r.data.onChain!==false||r.data.wager!==false||r.data.rewards!==false||!Array.isArray(h?.matches)||h.matches.length>20||await principal()!==actor||!current())throw Error();
 const nodes=[el('h2','Go Fish My Games')];for(const s of h.matches){if(s.gameId!=='go-fish'||!isSubjectID(s.id)||!isSubjectID(s.roomId)||!['active','finished','resigned','timed_out','cancelled'].includes(s.status)||!Number.isInteger(s.viewerSeat)||!Array.isArray(s.scores)||s.scores.length!==s.seatCount)throw Error();const section=el('section',''),a=el('a',s.status==='active'?'Resume Game':'View result / Rematch');a.href='/games/go-fish/play?session='+s.id;section.append(a,el('p',s.status+' · '+s.scores.map((n,i)=>'Player '+(i+1)+': '+n+' books').join(' · ')));nodes.push(section);}if(h.matches.length===0)nodes.push(el('p','No matches yet.'));root.replaceChildren(...nodes);
 }catch{if(current())root.textContent='Sign in again or refresh to recover Go Fish matches.';}
}
