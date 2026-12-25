// FH-06: UI consumes only authenticated, public match summaries and room chat.
const esc=x=>String(x??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const link=(route,key,id,label)=>'<a href="'+route+'?'+key+'='+encodeURIComponent(id)+'">'+esc(label)+'</a>';
const record=r=>esc(r.wins)+' wins · '+esc(r.losses)+' losses · '+esc(r.abandoned)+' abandoned';
export function renderFHHistory(h,error,route){
 const heading='<h2>My 500 history &amp; statistics</h2><button type="button" data-action="refresh-history">Refresh history</button>';
 if(!h)return heading+'<p role="status">'+esc(error||'Loading verified history…')+'</p>';
 const who=p=>p?.controller==='bot'?'Computer ('+p.difficulty+')':p?.subject||'Player';
 const rows=(xs,fn)=>Object.entries(xs||{}).map(([k,v])=>'<li>'+esc(k)+' — '+fn(v)+'</li>').join('');
 return heading+(error?'<p role="status">'+esc(error)+'</p>':'')+'<p>Recent '+h.limit+' authorized matches, not lifetime totals. '+record(h.stats)+'</p><h3>Invitations</h3>'+
 (h.invitations.map(i=>'<p>'+link(route,'room',i.roomId,'Accept or decline invitation · seat '+(i.seat+1))+'</p>').join('')||'<p>No pending invitations.</p>')+
 '<h3>Partnership performance</h3><ul>'+rows(h.partnerships,record)+'</ul><h3>Opposing computer difficulty</h3><p>Mixed difficulty matches count once per opposing difficulty; human-only means no opposing computers.</p><ul>'+rows(h.difficulties,record)+'</ul><h3>Partnership contracts</h3><ul>'+rows(h.contracts,v=>esc(v.attempted)+' attempted · '+esc(v.made)+' made · '+esc(v.failed)+' failed · '+esc(v.points)+' points')+'</ul><h3>Recent matches</h3>'+
 (h.matches.map(m=>'<details><summary>'+esc(m.status)+' · '+esc(m.scores.join('–'))+' · '+link(route,'match',m.id,'Open match')+'</summary><p>Partner: '+esc(who(m.participants[(m.viewerSeat+2)%4]))+'</p><p>'+esc(m.finishedReason||m.status)+' · '+m.settlements.length+' completed hands</p><ol>'+m.settlements.map(s=>'<li>'+esc(s.contract)+' · '+(s.success?'made':'failed')+' · Team '+(s.awarded+1)+' +'+s.points+'</li>').join('')+'</ol></details>').join('')||'<p>No matches.</p>');
}
// Preserve the same DOM panel, input draft and immutable request on rerender.
// Chat uses existing participant-only, block-filtered, rate-limited API.
export function createFHSocial(room,request){
 const el=document.createElement('section');el.className='fh-chat fh-panel';
 el.innerHTML='<h2>Room chat</h2><div data-fh-messages role="log" aria-live="polite"></div><p data-fh-chat-status role="status"></p><form><label>Message <input aria-label="Room message" maxlength="500" required></label><button type="submit">Send</button></form>';
 const log=el.querySelector('[data-fh-messages]'),status=el.querySelector('[data-fh-chat-status]'),input=el.querySelector('input'),button=el.querySelector('button'),form=el.querySelector('form');
 let live=true,busy=false,timer=null,cursor=0,pending=null;
 const path='/v1/classic-rooms/'+room+'/chat';
 const controller=new AbortController();
 function show(page){for(const m of page.messages){if(!Number.isSafeInteger(m.sequence)||m.sequence<=cursor)continue;cursor=m.sequence;const p=document.createElement('p'),b=document.createElement('strong');b.textContent=m.displayName+': ';p.append(b,document.createTextNode(m.body));log.append(p);while(log.children.length>100)log.firstChild.remove();}log.scrollTop=log.scrollHeight;}
 async function tick(){if(!live)return;if(!busy){busy=true;try{if(pending){show((await request(path,pending,controller.signal)).chat);if(input.value===pending.body)input.value='';pending=null;button.disabled=false;}const page=(await request(path+'?after='+cursor,undefined,controller.signal)).chat;show(page);status.textContent='';}catch(e){if(live){status.textContent=e.message;if([401,403,404].includes(e.status)){pending=null;input.value='';log.replaceChildren();cursor=0;input.disabled=true;button.disabled=true;}else if([400,409].includes(e.status)){pending=null;button.disabled=false;}}}finally{busy=false;}}if(live)timer=setTimeout(tick,3000);}
 form.addEventListener('submit',e=>{e.preventDefault();if(!live||pending||input.disabled||!input.value.trim())return;pending={requestId:crypto.randomUUID(),body:input.value.trim()};button.disabled=true;clearTimeout(timer);if(!busy)void tick();});
 void tick();
 return {room,mount(target){if(el.parentNode!==target)target.append(el)},dispose(){live=false;clearTimeout(timer);controller.abort();el.remove();}};
}
