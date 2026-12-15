import {isSubjectID,createAccountSocialClient} from './account-social.js';
import {normalizeAccountIdentity} from './account-identity.js';
import {FORMATS} from './rollin-stoned-engine.js';
const safe=r=>r?.data?.onChain===false&&r.data.wager===false&&r.data.rewards===false;
const fields=['gamesPlayed','wins','losses','ties','winPercentage','highestScore','averageScore','fiveOfAKind','fullHouses','smallStraights','largeStraights','upperBonuses'];
const names=['Games played','Wins','Losses','Ties','Win percentage','Highest score','Average score','Five of a kind','Full houses','Small straights','Large straights','Upper bonuses'];
const categories=['Ones','Twos','Threes','Fours','Fives','Sixes','Three of a kind','Four of a kind','Full house','Small straight','Large straight','Chance','Rollin’ Stoned'];
// Keep only the non-sensitive variant preference across asynchronous shell
// replacement; never retain account history or a private projection here.
const variantPreference=new WeakMap();
export async function mountRollinStonedMyGames(root,win=window,fetchImpl=fetch){
 const client=createAccountSocialClient({enabled:true,fetchImpl}),doc=root.ownerDocument;
 const current=()=>root.isConnected&&win.location.pathname==='/account/games';
 const principal=async()=>{const r=await client.request('/v1/me');const p=r.status===200?normalizeAccountIdentity(r.data):null;if(!p)throw Error();return p.subject;};
 const el=(tag,value)=>{const n=doc.createElement(tag);if(value!==undefined)n.textContent=value;return n;};
 root.textContent='Checking Rollin’ Stoned matches…';
 try{
 const actor=await principal(),r=await client.request('/v1/classic-sessions/history-rollin-stoned'),h=r.data?.history;
 if(r.status!==200||!safe(r)||!Array.isArray(h?.matches)||h.matches.length>20||!h.variants||await principal()!==actor||!current())throw Error();
 for(const v of Object.keys(FORMATS)){if(!fields.every(k=>Number.isFinite(h.variants[v]?.[k])&&h.variants[v][k]>=0))throw Error();}
 for(const s of h.matches){if(s.gameId!=='rollin-stoned'||!isSubjectID(s.id)||!isSubjectID(s.roomId)||!['active','finished','resigned','timed_out','cancelled'].includes(s.status)||!Object.hasOwn(FORMATS,s.variantId)||!Array.isArray(s.participants)||s.participants.length!==s.seatCount||!Array.isArray(s.cards)||s.cards.length!==s.seatCount||!Array.isArray(s.scores)||s.scores.length!==s.seatCount||s.participants[s.viewerSeat]?.subject!==actor)throw Error();for(const cols of s.cards){if(!Array.isArray(cols)||cols.length!==FORMATS[s.variantId]||cols.some(c=>!Array.isArray(c.cells)||c.cells.length!==13||c.cells.some(x=>x!==null&&(!Number.isSafeInteger(x)||x<0||x>50))))throw Error();}}
 const title=el('h2','Rollin’ Stoned My Games'),select=el('select');select.setAttribute('aria-label','Rollin’ Stoned variant');for(const v of Object.keys(FORMATS)){const o=el('option',v);o.value=v;select.append(o);}
 const preference=variantPreference.get(win);
 if(preference?.actor===actor&&Object.hasOwn(FORMATS,preference.variant))select.value=preference.variant;
 const panel=el('section');root.replaceChildren(title,select,panel);
 function render(){const v=select.value,st=h.variants[v];panel.replaceChildren(el('h3',v+' statistics'));const dl=el('dl');fields.forEach((k,i)=>{dl.append(el('dt',names[i]),el('dd',Number(st[k].toFixed(2))+(k==='winPercentage'?'%':'')));});panel.append(dl);
 for(const active of [true,false]){panel.append(el('h3',active?'Active matches':'Completed matches'));const matches=h.matches.filter(s=>s.variantId===v&&(s.status==='active')===active);if(!matches.length)panel.append(el('p','No matches.'));
 for(const s of matches){const section=el('section'),a=el('a',active?'Resume Game':'View result / Rematch');a.href='/games/rollin-stoned/play?session='+s.id;section.append(a,el('p',s.status+' · '+s.id.slice(0,8)+' · '+s.updatedAt));s.participants.forEach((p,i)=>{section.append(el('p','Seat '+(i+1)+': '+(p.controller==='bot'?p.difficulty+' computer':p.subject===actor?'You':p.subject)+' · '+s.scores[i]+' points'+(active&&s.turnSeat===i?' · current turn':'')));});
 if(!active){const details=el('details'),summary=el('summary','Final scorecards');details.append(summary);s.cards.forEach((cols,seat)=>{details.append(el('h4','Seat '+(seat+1)));cols.forEach((c,j)=>{details.append(el('p','Column '+(j+1)+': '+categories.map((name,i)=>name+' '+(c.cells[i]??'—')).join(' · ')));});});section.append(details);}panel.append(section);}}
 }
 let selectionGeneration=0;
 select.addEventListener('change',async()=>{
  if(!current())return;
  const variant=select.value,generation=++selectionGeneration;
  if(!Object.hasOwn(FORMATS,variant))return;
  // Capture intent before an identity request or shell render replaces the
  // selector. The replacement still fetches and verifies its own history.
  variantPreference.set(win,{actor,variant});
  panel.replaceChildren(el('p','Checking account access…'));
  try{
   if(await principal()!==actor)throw Error();
   if(!current()||generation!==selectionGeneration)return;
   render();
  }catch{
   if(current()&&generation===selectionGeneration){
    if(variantPreference.get(win)?.actor===actor)variantPreference.delete(win);
    root.textContent='Sign in again to view your matches.';
   }
  }
 });render();
 }catch{if(current())root.textContent='Sign in with 420ID or refresh to recover Rollin’ Stoned matches.';}
}
