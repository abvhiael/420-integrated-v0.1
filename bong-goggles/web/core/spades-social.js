// SP-7: account-bound social UI; never accept client-supplied results.
import {renderSpadesSettlement} from './spades-tabletop.js';
const base='/v1/spades-matches',route='/games/spades/online',emojis=['👍','❤️','😂','👏','♠️'];
const uid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export function spadesStatsLines(s){
 return [['Matches played',s.gamesPlayed],['Wins',s.wins],['Losses',s.losses],['Win percentage',s.winPercentage.toFixed(1)+'%'],['Hands played',s.handsPlayed],['Contracts fulfilled',s.contractsFulfilled],['Average bid',s.averageBid.toFixed(2)],['Average tricks',s.averageTricks.toFixed(2)],['Mean absolute bid error',s.biddingAccuracy.toFixed(2)],['Successful Nil bids',s.successfulNil],['Failed Nil bids',s.failedNil],['Career bags',s.bagsAccumulated],['Bag penalties',s.bagPenalties],['Current winning streak',s.winningStreak],['Best winning streak',s.bestStreak],['Best eligible partnership',s.bestPartnership?s.bestPartnership.name+' · '+s.bestPartnership.wins+'/'+s.bestPartnership.games+' wins':'At least three completed matches with a human partner required']];
}
export function mountSpadesSocial(host,w,request,{viewer,room=null,match=null,canModerate=false}={}){
 const doc=host.ownerDocument;let live=true,busy=false,timer=null,controller=null,chatRequest=null,signature='',shownHistory=null;
 const el=(tag,t)=>{const n=doc.createElement(tag);if(t!==undefined)n.textContent=t;return n;};
 const status=el('p');status.setAttribute('role','status');status.dataset.spSocialStatus='';
 const chat=el('section'),stats=el('section'),history=el('section');chat.dataset.spRoomChat='';stats.dataset.spStats='';history.dataset.spMatchHistory='';
 host.classList.add('sp-social');host.replaceChildren(status,chat,history,stats);
 function button(label,fn){const b=el('button',label);b.type='button';b.addEventListener('click',()=>void act(fn));return b;}
 function nav(label,path){return button(label,()=>{w.location.assign(path);});}
 function disable(v){for(const b of host.querySelectorAll('button'))b.disabled=v;}
 async function act(fn){if(!live||busy)return;busy=true;disable(true);try{await fn();}catch(e){if(live){status.textContent=e.message;if([401,403,404].includes(e.status)){chat.replaceChildren();history.replaceChildren();stats.replaceChildren();signature='';}}}finally{busy=false;if(live)disable(false);}}
 async function get(path,data){controller=new AbortController();try{const r=await request(w,path,data,controller.signal);if(r.subject!==viewer)throw Object.assign(Error('Account changed; sign in again.'),{status:401});return r;}finally{controller=null;}}
 function showMessages(rows){
  if(!live)return;const next=JSON.stringify(rows);if(next===signature&&chat.querySelector('form'))return;signature=next;
  if(!chat.querySelector('form')){
   const list=el('ol'),form=el('form'),input=el('input'),send=el('button','Send');input.required=true;input.maxLength=500;input.setAttribute('aria-label','Room message');form.append(input,send);chat.replaceChildren(el('h3','Room chat'),list,form);
   form.addEventListener('submit',ev=>{ev.preventDefault();const body=input.value.trim();if(!body)return;void act(async()=>{if(!chatRequest||chatRequest.body!==body)chatRequest={action:'send',requestId:w.crypto.randomUUID(),body};const {messages}=await get(base+'/rooms/'+room+'/chat',chatRequest);chatRequest=null;input.value='';showMessages(messages);});});
  }
  const list=chat.querySelector('ol');list.replaceChildren(...rows.map(m=>{
   const li=el('li');li.append(el('strong',m.name+': '),doc.createTextNode(m.body),el('p',Object.entries(m.reactions).map(([k,v])=>k+' '+v).join(' · ')));
   const controls=el('div');controls.className='sp-social-actions';
   for(const emoji of emojis)controls.append(button(emoji,async()=>showMessages((await get(base+'/rooms/'+room+'/chat',{action:'react',sequence:m.sequence,emoji})).messages)));
   if(canModerate||m.sender===viewer)controls.append(button('Hide',async()=>showMessages((await get(base+'/rooms/'+room+'/chat',{action:'hide',sequence:m.sequence})).messages)));
   if(m.sender!==viewer){
    controls.append(button('Report',async()=>{const reason=w.prompt('Reason for reporting this message (120 characters maximum)');if(!reason)return;showMessages((await get(base+'/rooms/'+room+'/chat',{action:'report',sequence:m.sequence,reason:reason.slice(0,120)})).messages);status.textContent='Report received.';}));
    if(uid.test(m.sender))controls.append(button('Block player',async()=>{if(!w.confirm('Block this player across BongGoggles? Room communication with them will be unavailable.'))return;const r=await w.fetch('/social-api/v1/relationships/block/'+m.sender,{method:'PUT',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:'{}'});if(!r.ok)throw Error('Block not confirmed.');chat.replaceChildren();signature='';status.textContent='Player blocked.';}));
   }
   li.append(controls);return li;
  }));
 }
 async function poll(){
  if(!live)return;if(room&&!busy){busy=true;try{const {messages}=await get(base+'/rooms/'+room+'/chat');if(live)showMessages(messages);}catch(e){if(live){chat.replaceChildren();signature='';status.textContent=e.message;}}finally{busy=false;}}
  if(live)timer=w.setTimeout(poll,3000);
 }
 function renderHistory(h){
  if(!live||h.id!==match||h.seats[h.seat]?.subject!==viewer)return;shownHistory=h;history.replaceChildren(el('h3','Match history'),el('p',h.phase+' · '+h.hands.length+' completed hands'));
  if(h.summary)history.append(el('p','Final score: '+h.summary.scores.join(' – ')+' · '+(h.summary.winnerTeam===h.seat%2?'Your partnership won':'Opposing partnership won')));
  if(h.hands.length){
   const selector=el('select'),review=el('div');selector.setAttribute('aria-label','Completed hand');for(const hand of h.hands){const opt=el('option','Hand '+hand.handNumber+' · '+hand.scores.join(' – '));opt.value=String(hand.handNumber);selector.append(opt);}selector.value=String(h.hands.at(-1).handNumber);
   const draw=(tab='scores')=>{const hand=h.hands.find(x=>x.handNumber===Number(selector.value));if(!hand)return;review.innerHTML=renderSpadesSettlement({phase:'hand-complete',handNumber:hand.handNumber,localSeat:h.seat,review:hand,players:h.seats.map(s=>({seat:s.seat,name:s.seat===h.seat?'You':s.difficulty?'Computer '+(s.seat+1):'Player '+(s.seat+1)}))},tab);};
   selector.addEventListener('change',()=>draw());review.addEventListener('click',e=>{const b=e.target.closest('[data-sp-review-tab-button]');if(b)draw(b.dataset.spReviewTabButton);});history.append(selector,review);draw();
  }
  if(h.phase==='match-complete'){
   history.append(button('Share completed result to BongGoggles feed',async()=>{await get(base+'/'+match+'/share',{});status.textContent='Completed result shared. No private cards or player identities published.';}));
   if(h.rematchRoom&&uid.test(h.rematchRoom))history.append(nav('Open rematch room',route+'?room='+h.rematchRoom));
   else history.append(el('p','Rematch requests: '+h.rematchVotes+'/'+h.seats.filter(s=>s.subject).length),button(h.voted?'Refresh rematch requests':'Request rematch',async()=>renderHistory((await get(base+'/'+match+(h.voted?'/history':'/rematch'),h.voted?undefined:{})).history)));
  }
  history.append(button('Refresh history',async()=>renderHistory((await get(base+'/'+match+'/history')).history)));
 }
 function renderStats(s,rows){
  if(!live)return;stats.replaceChildren(el('h3','My Spades statistics'));const dl=el('dl');for(const [k,v] of spadesStatsLines(s))dl.append(el('dt',k),el('dd',String(v)));stats.append(dl);
  stats.append(el('p','Leaderboard: public, completed four-human matches only; at least five matches; explicit opt-in. Private rooms and computer matches count only in personal statistics.'),button(s.leaderboardOptIn?'Hide me from leaderboard':'Join leaderboard',async()=>{await get(base+'/leaderboard',{enabled:!s.leaderboardOptIn});await loadStats();}));
  const list=el('ol');for(const r of rows)list.append(el('li',r.name+' · '+r.wins+'/'+r.games+' wins · '+r.winPercentage.toFixed(1)+'%'));stats.append(el('h3','Eligible leaderboard'),list,el('p','Completed shares use the ordinary BongGoggles feed. Game results, chat and reactions do not mint attention or Cannaseur rewards.'),button('Refresh statistics',loadStats),nav('Community XP','/account/xp'),nav('Attention / Cannaseur participation','/account/monetization'));
 }
 async function loadStats(){const {statistics}=await get(base+'/statistics'),{leaderboard}=await get(base+'/leaderboard');renderStats(statistics,leaderboard);}
 stats.append(button('My statistics & leaderboard',loadStats),nav('Community XP','/account/xp'),nav('Attention / Cannaseur participation','/account/monetization'));
 if(match)history.append(button('Review completed hands & match history',async()=>renderHistory((await get(base+'/'+match+'/history')).history)));
 if(room)void poll();
 return {dispose(){live=false;controller?.abort();if(timer!==null)w.clearTimeout(timer);host.replaceChildren();},refreshHistory(){if(shownHistory&&!busy)void act(async()=>renderHistory((await get(base+'/'+match+'/history')).history));}};
}
