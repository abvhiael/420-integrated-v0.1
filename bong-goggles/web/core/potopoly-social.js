// PT-12: authenticated social UI. All data and rewards are server-derived.
export function createPotopolySocial({request,base,getViewer}){
 const q=id=>document.getElementById(id),el=(tag,text)=>{const n=document.createElement(tag);if(text!==undefined)n.textContent=text;return n;};
 const btn=(text,fn)=>{const b=el('button',text);b.type='button';b.addEventListener('click',fn);return b;};
 let room=null,roomKey='',busy=false,generation=0,timer=null,priorSignature='';
 const info=s=>q('pt-social-status').textContent=s;
 const chat=q('pt-social-chat'),target=q('pt-social-target'),input=q('pt-social-body'),messages=q('pt-social-messages');
 const renderMessages=list=>{const sig=JSON.stringify(list);if(sig===priorSignature)return;priorSignature=sig;messages.replaceChildren();for(const m of list){
  const item=el('li');item.dataset.sequence=String(m.sequence);item.append(el('strong',(m.target?'Private · ':'Room · ')+(m.name||'Player')+': '),el('span',m.body));
  const actions=el('div');actions.className='pt-social-buttons';
  actions.append(btn('Hide message',()=>void mutate({action:'hide',sequence:m.sequence})));
  if(m.sender!==getViewer()){
   const reason=el('select');reason.setAttribute('aria-label','Report reason for message '+m.sequence);for(const v of ['spam','harassment','privacy','other']){const o=el('option',v);o.value=v;reason.append(o);}
   actions.append(reason,btn('Report message',()=>void mutate({action:'report',sequence:m.sequence,reason:reason.value})),btn('Block player platform-wide',async()=>{if(!window.confirm('Block this player across BongGoggles? Existing gameplay may continue.'))return;try{const res=await fetch('/social-api/v1/relationships/block/'+encodeURIComponent(m.sender),{method:'PUT',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:'{}'});if(!res.ok)throw Error('Block failed');await refreshChat();info('Player blocked.');}catch(e){info(e.message);}}));
  }
  item.append(actions);messages.append(item);
 }};
 async function refreshChat(){if(!roomKey||busy||chat.hidden)return;const gen=generation,key=roomKey;busy=true;try{const x=await request(base+'/'+key+'/chat');if(gen===generation&&key===roomKey)renderMessages(x.messages);}catch(e){if(gen===generation){messages.replaceChildren();priorSignature='';info(e.message);}}finally{busy=false;}}
 async function mutate(action){if(!roomKey||busy)return;const gen=generation,key=roomKey;busy=true;try{const x=await request(base+'/'+key+'/chat',action);if(gen===generation&&key===roomKey){renderMessages(x.messages);if(action.action==='send')input.value='';info(action.action==='report'?'Report recorded.':'Updated.');}}catch(e){if(gen===generation)info(e.message);}finally{busy=false;}}
 function update(next){
  const key=next&&next.seat>=0&&next.status!=='cancelled'?next.id:'',changed=key!==roomKey||next?.matchId!==room?.matchId;
  room=next;if(changed){generation++;priorSignature='';messages.replaceChildren();input.value='';roomKey=key;}
  chat.hidden=!key;if(!key)return;
  const value=target.value;target.replaceChildren();const publicOption=el('option','Room chat');publicOption.value='';target.append(publicOption);
  if(next.status==='active')for(const [i,s] of next.seats.entries())if(s.subject&&s.subject!==getViewer()){const o=el('option','Private negotiation with player '+(i+1));o.value=s.subject;target.append(o);}
  if([...target.options].some(o=>o.value===value))target.value=value;
  if(changed)void refreshChat();
 }
 q('pt-social-send').addEventListener('click',()=>{const body=input.value.trim();if(body)void mutate({action:'send',requestId:crypto.randomUUID(),body,target:target.value});});
 q('pt-social-refresh-chat').addEventListener('click',()=>void refreshChat());
 timer=setInterval(()=>void refreshChat(),4000);addEventListener('pagehide',()=>clearInterval(timer));
 const renderStats=s=>{const fields=[['Completed matches','completed'],['Wins','wins'],['Losses','losses'],['Win percentage','winPercentage'],['Multiplayer completions','multiplayer'],['Properties purchased','purchases'],['Grow Rooms built','growRooms'],['Cannabis Complexes built','complexes'],['Jackpots collected','jackpots'],['Jackpot cash (fictional $)','jackpotCash'],['Pot fees paid (fictional $)','fees'],['Trades settled','trades'],['Trade cash given','tradeGiven'],['Trade cash received','tradeReceived'],['Opponents bankrupted by debt to you','eliminations'],['Cumulative final net worth','finalWorth'],['Cumulative final cash','finalCash']];q('pt-social-stats').replaceChildren(...fields.map(([label,key])=>el('li',label+': '+(key==='winPercentage'?s[key].toFixed(1)+'%':s[key]))));q('pt-social-achievements').replaceChildren(...s.achievements.map(a=>el('li',a)));q('pt-social-achievement-count').textContent=s.achievements.length+'/15 cosmetic achievements';q('pt-social-consent').checked=s.leaderboardOptIn;};
 const renderRanks=rows=>{q('pt-social-ranks').replaceChildren(...rows.map((r,i)=>el('li',(i+1)+'. '+(r.name||'Player')+' · '+r.wins+' wins / '+r.games+' matches · '+r.winPercentage.toFixed(1)+'%')));};
 async function dashboard(){try{const [s,h,l]=await Promise.all([request(base+'/social/statistics'),request(base+'/social/history'),request(base+'/social/leaderboard')]);renderStats(s.statistics);renderRanks(l.leaderboard);q('pt-social-history').replaceChildren(...h.history.map(m=>{const li=el('li',new Date(m.completedAt).toLocaleDateString()+' · '+m.mode+' · '+(m.won?'Won':'Completed')+' · '+m.seats+' seats · $'+m.worth+' fictional net worth ');li.append(btn('Share my result to BongGoggles',async()=>{if(!window.confirm('Publish your own result to the BongGoggles feed? No opponent names are shared.'))return;try{await request(base+'/social/share/'+m.matchId,{});info('Result shared under the existing contribution policy.');}catch(e){info(e.message);}}));return li;}));info('Social statistics updated.');}catch(e){info(e.message);}}
 q('pt-social-dashboard').addEventListener('click',()=>void dashboard());q('pt-social-consent').addEventListener('change',async e=>{const desired=e.target.checked;try{const x=await request(base+'/social/leaderboard',{enabled:desired});renderRanks(x.leaderboard);info('Leaderboard preference saved.');}catch(err){e.target.checked=!desired;info(err.message);}});
 return {update};
}
