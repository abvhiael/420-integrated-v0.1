import {mountDisplay,setCanvasResolution} from './potopoly-display.js';
import {BOARD} from './potopoly-engine.js';
import {PT_BOARD,PT_TOKENS,PT_LOGO} from './potopoly-art.js';
import {createPotopolySocial} from './potopoly-social.js';
const base='/social-api/v1/potopoly-rooms',q=id=>document.getElementById(id);
const el=(tag,text)=>{const n=document.createElement(tag);if(text!==undefined)n.textContent=text;return n;};
const label=(text,control,id)=>{const n=el('label',text+' ');control.id=id;control.setAttribute('aria-label',text);n.htmlFor=id;n.append(control);return n;};
const select=(opts,multiple=false)=>{const n=el('select');if(multiple){n.multiple=true;n.size=3;}for(const [v,t] of opts){const o=el('option',t);o.value=String(v);n.append(o);}return n;};
const button=(text,fn)=>{const n=el('button',text);n.type='button';n.addEventListener('click',fn);return n;};
const status=s=>q('pt-online-status').textContent=s;
let room=null,viewer=null,busy=false,active=true,timer=null,pending=null,signature='';
const display=mountDisplay(document.getElementById('pt-shell'),()=>{if(room?.state)drawBoard(room.state,room.seats);});
const social=createPotopolySocial({request,base,getViewer:()=>viewer});
async function request(path,data){
 const r=await fetch(path,{credentials:'same-origin',cache:'no-store',signal:AbortSignal.timeout(10000),...(data===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)})});
 if(!r.ok){const e=Error(r.status===401?'Sign in with 420ID.':r.status===404?'Online Potopoly is unavailable or not authorized.':r.status===409?'Room changed; refreshing.':r.status===403?'Action not authorized.':r.status===429?'Rate limit reached.':'Request failed.');e.status=r.status;throw e;}return r.json();
}
const roomID=()=>new URL(location.href).searchParams.get('room');
// Account- and room-scoped tab outbox; no private state or session credentials.
const outboxKey=(subject,id)=>'potopoly:pending:v1:'+subject+':'+id;
function loadPending(subject,id){try{const raw=sessionStorage.getItem(outboxKey(subject,id));if(!raw)return null;const x=JSON.parse(raw);if(x.expectedSubject!==subject||typeof x.requestId!=='string'||!Number.isSafeInteger(x.expectedRevision)||typeof x.action!=='string')return null;return x;}catch{return null;}}
function savePending(subject,id,x){try{sessionStorage.setItem(outboxKey(subject,id),JSON.stringify(x));}catch{/* committed state remains server-authoritative */}}
function clearPending(subject,id){try{sessionStorage.removeItem(outboxKey(subject,id));}catch{}pending=null;}
const terminal=e=>[400,403,404,409].includes(e.status);
function clearSession(){viewer=null;room=null;signature='';pending=null;q('pt-online-table').hidden=true;q('pt-room-content').replaceChildren();social.update(null);}
function navigate(id){const url=new URL(location.href);if(id)url.searchParams.set('room',id);else url.searchParams.delete('room');history.replaceState(null,'',url);room=null;signature='';pending=null;social.update(null);void refresh();}
function install(next){if(!next||next.id!==roomID()||!Number.isSafeInteger(next.revision)||room&&next.revision<room.revision)return;room=next;if(signature!==String(next.revision)){signature=String(next.revision);renderRoom();social.update(next);}}
async function change(action,extra={}){
 if(busy||pending||!room)return;
 busy=true;const id=room.id,subject=viewer,data={requestId:crypto.randomUUID(),expectedRevision:room.revision,expectedSubject:subject,action,...extra};pending=data;savePending(subject,id,data);
 try{const res=await request(base+'/'+id+'/change',data);clearPending(subject,id);install(res.room);status('Updated.');}catch(e){status(e.message);if(terminal(e))clearPending(subject,id);if(e.status===401)clearSession();}finally{busy=false;void refresh();}
}
function drawBoard(s,seats){
 const c=q('pt-online-canvas'),ctx=setCanvasResolution(c,1254,1254,display.low);ctx.clearRect(0,0,1254,1254);
 for(const b of BOARD){const a=s.assets[b.index];if(a.owner>=0){ctx.fillStyle='#152519';ctx.fillRect(b.x-19,b.y-10,38,20);ctx.fillStyle='#fff';ctx.font='bold 13px system-ui';ctx.textAlign='center';ctx.fillText('P'+(a.owner+1)+(a.mortgaged?' M':a.level?' '+a.level:''),b.x,b.y+5);}}
 for(const [i,p] of s.players.entries()){if(p.bankrupt)continue;const b=BOARD[p.position],x=b.x+(i%4-1.5)*15,y=b.y+(Math.floor(i/4)-.5)*24;
 ctx.beginPath();ctx.arc(x,y,7,0,2*Math.PI);ctx.fillStyle=['#ffde59','#53d9f4','#ed86ef','#85ed73','#ff925c','#c1b0ff','#ff6565','#ffffff'][i];ctx.fill();ctx.strokeStyle='#111';ctx.stroke();ctx.fillStyle='#111';ctx.font='bold 10px system-ui';ctx.textAlign='center';ctx.fillText(String(i+1),x,y+3);}
}
function renderRoom(){
 const r=room,host=r.host===viewer,content=q('pt-room-content');content.replaceChildren(el('h2',r.mode+' · '+r.visibility+' · '+r.status),el('p','Room '+r.id+' · revision '+r.revision));
 const roster=el('ol');for(const [i,s] of r.seats.entries()){
  const row=el('li','P'+(i+1)+' · '+(s.subject===viewer?'You':s.subject?'Human':s.level?'Computer '+s.level:s.invite?'Invited':'Open')+(s.ready?' · Ready':''));
  const img=el('img');img.src=PT_TOKENS[s.token];img.alt='Token '+(s.token+1);img.className='pt-token';row.prepend(img);
  if(r.status==='open'){
   if(!s.subject&&!s.level&&(!s.invite||s.invite===viewer))row.append(button('Join',()=>change('join',{seat:i})));
   if(s.subject===viewer||host&&s.level){const t=select(PT_TOKENS.map((_,j)=>[j,'Token '+(j+1)]));t.value=String(s.token);for(const o of t.options)o.disabled=r.seats.some((v,j)=>j!==i&&v.token===Number(o.value));t.addEventListener('change',()=>change('token',{seat:i,token:Number(t.value)}));row.append(label('Token',t,'pt-seat-token-'+i));}
   if(host&&i>0&&!s.subject&&!s.level&&!s.invite){const difficulty=select(['Easy','Medium','Hard'].map(x=>[x,x]));row.append(label('Computer difficulty',difficulty,'pt-seat-difficulty-'+i),button('Add computer',()=>change('bot',{seat:i,level:difficulty.value})));const target=el('input');target.placeholder='Friend subject ID';row.append(label('Friend subject ID',target,'pt-seat-invite-'+i),button('Invite friend',()=>change('invite',{seat:i,target:target.value.trim()})));}
   if(i>0&&(host||s.subject===viewer||s.invite===viewer))row.append(button('Clear / leave seat',()=>change('clear',{seat:i})));
  }
  roster.append(row);
 }content.append(roster);
 if(['open','complete'].includes(r.status)&&r.seat>=0){content.append(button('Ready',()=>change('ready',{seat:r.seat})));if(host)content.append(button(r.status==='complete'?'Rematch':'Start match',()=>change(r.status==='complete'?'rematch':'start')));}
 if(r.status==='open'&&host)content.append(button('Cancel room',()=>change('cancel')));
 if(!r.state){q('pt-online-table').hidden=true;return;}
 q('pt-online-table').hidden=false;const s=r.state;drawBoard(s,r.seats);q('pt-online-pot').textContent='Chill Zone: $'+s.pot+' · notes '+s.potBills.join(' / ');q('pt-online-dice').textContent='Dice: '+s.dice.join(' + ')+' · round '+r.rounds;
 q('pt-online-turn').textContent=r.result?'Winner(s): '+r.result.winners.map(i=>'P'+(i+1)).join(', ')+' · '+r.result.reason:'Acting: P'+(r.actor+1)+' · '+s.phase+' · '+(r.deadline?'deadline '+new Date(r.deadline).toLocaleTimeString():'');
 const ps=q('pt-online-players');ps.replaceChildren(...s.players.map((p,i)=>el('li','P'+(i+1)+' · $'+p.cash+' · '+BOARD[p.position].name+(p.locked?' · Lockup':'')+(p.bankrupt?' · Bankrupt':''))));
 const actions=q('pt-online-actions');actions.replaceChildren();
 if(s.trade.from>=0){const t=s.trade;actions.append(el('p','Trade P'+(t.from+1)+' → P'+(t.to+1)+': $'+t.giveCash+' + '+t.give.map(k=>BOARD[k].name).join(', ')+' for $'+t.takeCash+' + '+t.take.map(k=>BOARD[k].name).join(', ')));}
 if(r.seat!==r.actor||r.result)return;
 const act=(kind,fields={})=>change('act',{intent:{kind,...fields}});
 for(const a of [...r.actions,...r.management]){
  if(a.kind==='bid'){const n=el('input');n.type='number';n.min=String(a.amount);n.max=String(s.players[r.seat].cash);n.value=String(a.amount);actions.append(label('Bid',n,'pt-online-bid'),button('Place bid',()=>act('bid',{amount:Number(n.value)})));continue;}
  const fields={};for(const k of ['space','card','amount'])if(Object.hasOwn(a,k))fields[k]=a[k];actions.append(button(a.label,()=>act(a.kind,fields)));
 }
 if(['roll','end','debt'].includes(s.phase)&&s.trade.from<0){
  const other=select(s.players.map((p,i)=>[i,'Player '+(i+1)]).filter(([i])=>i!==r.seat&&!s.players[i].bankrupt)),give=select([],true),take=select([],true),giveCash=el('input'),takeCash=el('input'),giveCards=select((r.releaseCards??[]).map(k=>[k,'Release card '+k]),true),takeCards=select([[5,'Request release card 5'],[22,'Request release card 22']],true);
  for(const n of [give,take,giveCards,takeCards]){n.multiple=true;n.size=3;n.selectedIndex=-1;}for(const n of [giveCash,takeCash]){n.type='number';n.min='0';n.value='0';}
  const fill=()=>{give.replaceChildren(...r.tradeOptions[r.seat].map(k=>{const o=el('option',BOARD[k].name);o.value=k;return o;}));take.replaceChildren(...r.tradeOptions[Number(other.value)].map(k=>{const o=el('option',BOARD[k].name);o.value=k;return o;}));give.selectedIndex=-1;take.selectedIndex=-1;takeCards.selectedIndex=-1;};other.addEventListener('change',fill);fill();
  const picked=n=>[...n.selectedOptions].map(o=>Number(o.value));
  actions.append(el('h3','Trade'),label('Opponent',other,'pt-trade-opponent'),label('Offer cash',giveCash,'pt-trade-offer-cash'),label('Request cash',takeCash,'pt-trade-request-cash'),label('Offer properties',give,'pt-trade-offer-properties'),label('Request properties',take,'pt-trade-request-properties'),label('Offer release cards',giveCards,'pt-trade-offer-cards'),label('Request release cards (if held)',takeCards,'pt-trade-request-cards'),button('Propose trade',()=>act('offer-trade',{other:Number(other.value),giveCash:Number(giveCash.value),takeCash:Number(takeCash.value),give:picked(give),take:picked(take),giveCards:picked(giveCards),takeCards:picked(takeCards)})));
 }
}
async function refresh(){
 if(!active||busy)return;busy=true;try{
  if(!viewer){const x=await request('/social-api/v1/me');viewer=x.profile.subject;}
  const id=roomID();if(id){
   pending=pending??loadPending(viewer,id);if(pending){const subject=viewer;try{const res=await request(base+'/'+id+'/change',pending);clearPending(subject,id);install(res.room);}catch(e){if(terminal(e))clearPending(subject,id);else throw e;}}
   install((await request(base+'/'+id)).room);
  }else{const x=await request(base);q('pt-room-content').replaceChildren(...x.rooms.map(r=>button(r.mode+' · '+r.visibility+' · '+r.status+' · '+r.seats.length+' seats',()=>navigate(r.id))));q('pt-online-table').hidden=true;}
  status('Connected · authenticated · no wallet required.');
 }catch(e){status(e.message);if(e.status===401)clearSession();}finally{busy=false;}
}
q('pt-online-logo').src=PT_LOGO;q('pt-online-board').src=PT_BOARD;
q('pt-online-create').addEventListener('click',async()=>{if(busy)return;busy=true;try{const x=await request(base,{visibility:q('pt-online-visibility').value,mode:q('pt-online-mode').value,count:Number(q('pt-online-count').value)});navigate(x.room.id);}catch(e){status(e.message);}finally{busy=false;void refresh();}});
q('pt-online-lobby').addEventListener('click',()=>navigate(null));
q('pt-online-open').addEventListener('click',()=>{const id=q('pt-online-room-id').value.trim();if(/^[0-9a-f-]{36}$/.test(id))navigate(id);});
timer=setInterval(()=>void refresh(),1500);addEventListener('pagehide',()=>{active=false;clearInterval(timer);});addEventListener('pageshow',e=>{if(e.persisted){active=true;clearInterval(timer);timer=setInterval(()=>void refresh(),1500);clearSession();void refresh();}});void refresh();
