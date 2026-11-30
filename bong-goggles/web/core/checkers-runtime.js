import {createCheckersPractice} from './checkers-practice.js';
import {normalizeCheckersSession,CheckersController} from './checkers-session.js';
import {mountCheckersBoard} from './checkers-board.js';
import {renderCheckersPlayers} from './checkers-players.js';
import {SQUARES} from './checkers-art.js';
import {isSubjectID} from './account-social.js';
export function createCheckersRuntime({enabled=false,win=window,doc=document,fetchImpl=fetch}={}){
 const active=()=>/^\/games\/checkers(?:\/|$)/.test(win.location.pathname);
 const id=()=>active()?new URLSearchParams(win.location.search).get('session'):null;
 let target=id(),host=null,board=null,boardKey=null,disposed=false,offer=false,offerRevision=null,timer=null,attempts=0,polling=false;
 const delays=[1000,2000,4000,6000,12000];
 const practice=createCheckersPractice({win});
 const c=new CheckersController({enabled,fetchImpl,onChange:()=>paint()});
 function clear(){board?.dispose();board=null;boardKey=null;}
 function paint(){
  if(!host||!host.isConnected||!active()||!isSubjectID(id()))return;
  const state=c.state,s=state.session;
  const status=host.querySelector('[data-ck-match-status]');
  status.textContent=state.status==='guest'?'Sign in with 420ID to view this match.':state.status==='denied'?'Match access denied or revoked.':state.status==='recovering'?'Connection interrupted — '+(win.navigator.onLine===false?'Offline':state.failure==='503'?'Service temporarily unavailable':state.failure==='timeout'?'Request timed out; reconciling':'recovering your existing match')+'. Controls disabled.':state.status==='ready'?'Authenticated match':state.status==='submitting'?'Submitting move…':'Verifying match — controls disabled';
  const find=k=>host.querySelector('[data-ck-'+k+']');
  const panels=find('live-players'),table=find('live-board'),controls=find('controls'),history=find('history');
  controls.replaceChildren();history.replaceChildren();
  if(!s||s.id!==id()){clear();panels.replaceChildren();table.replaceChildren();return;}
  const viewer=['black','red'][s.seat];
  panels.innerHTML=renderCheckersPlayers(s.view,{players:state.players,viewer});
  const key=s.id+':'+viewer;
  const actions=state.status==='ready'?state.actions:[];
  if(offerRevision!==s.sequence){offer=false;offerRevision=s.sequence;}
  const button=(label,run,disabled=false)=>{const b=doc.createElement('button');b.type='button';b.textContent=label;b.disabled=disabled;b.addEventListener('click',run);controls.append(b);};
  const ready=state.status==='ready';
  if(s.view.phase==='active'){
   const clock=doc.createElement('p');clock.textContent=s.deadline===null?'Untimed casual · expires after 24 hours of inactivity':'Turn deadline: '+new Date(s.deadline).toLocaleTimeString();controls.append(clock);
   const canOffer=actions.some(a=>a.type==='move-offer-draw');
   button(offer?'Cancel draw offer':'Offer draw with next completed move',()=>{offer=!offer;paint();},!canOffer);
   if(actions.some(a=>a.type==='accept-draw')){button('Accept draw',()=>void c.act({type:'accept-draw'}));button('Decline draw — continue playing',()=>{offer=false;const n=doc.createElement('p');n.textContent='Playing your next move declines the offer.';controls.append(n);});}
   const canResign=()=>c.state.status==='ready'&&c.state.session?.id===s.id&&c.state.session.sequence===s.sequence&&c.state.actions.some(a=>a.type==='resign');
   button('Resign',()=>{if(canResign()&&win.confirm('Resign this match? This ends your game and awards victory to your opponent.')&&canResign())void c.act({type:'resign'});},!canResign());
  }else{
   const result=doc.createElement('p');result.textContent=s.reason==='timed_out'?'Match expired without a recorded winner':(s.view.winner?s.view.winner+' wins':'Draw')+' · '+s.reason;controls.append(result);
   button('Request rematch',async()=>{const room=await c.rematch();if(room)win.location.assign('/games/rooms/'+room);else status.textContent='Rematch not confirmed. Check Multiplayer Rooms.';},!ready);
  }
  for(const m of state.history){const li=doc.createElement('li');li.textContent=['Black','Red'][m.seat]+' · '+(m.from===undefined?m.type:SQUARES[m.from].id+' → '+SQUARES[m.to].id+(m.type==='move-offer-draw'?' · offers draw':''));history.append(li);}
  const submit=a=>{const offered={...a,type:'move-offer-draw'};return c.act(offer&&c.state.actions.some(x=>x.type===offered.type&&x.from===a.from&&x.to===a.to)?offered:a);};
  if(boardKey!==key){clear();board=mountCheckersBoard(table,{state:s.view,actions,viewer,onMove:submit});boardKey=key;}
  else board.setState(s.view,actions);
 }
 function schedule(ms){win.clearTimeout(timer);if(!disposed&&enabled&&isSubjectID(id())&&!doc.hidden)timer=win.setTimeout(refresh,ms);}
 async function refresh(){
  if(disposed||!enabled||!isSubjectID(id())||doc.hidden||polling)return;
  const match=id();if(win.navigator.onLine===false){c.recover(match,Error('offline'));schedule(12000);return;}polling=true;win.clearTimeout(timer);
  try{await c.refresh(match);}finally{
   polling=false;
   if(disposed)return;
   if(match!==id()){attempts=0;schedule(0);return;}
   if(c.state.status==='recovering')schedule(delays[Math.min(attempts++,delays.length-1)]);
   else{attempts=0;schedule(6000);}
  }
 }
 function invalidate(){const next=id();if(next!==target){target=next;attempts=0;win.clearTimeout(timer);clear();host=null;c.reset();schedule(0);}}
 async function startRoom(form){
 const room=win.location.pathname.split('/').at(-1);if(c.busy||!isSubjectID(room))return;
 c.busy=true;const gen=++c.generation;const button=form.querySelector('button');button.disabled=true;
 try{const me=await c.principal();if(!me||gen!==c.generation)throw Error('420ID verification required');const r=await c.client.request('/v1/classic-sessions',{method:'POST',body:{roomId:room,clockProfile:form.elements.clockProfile?.value||'untimed'}});const s=normalizeCheckersSession({...r,status:200},r.data?.session?.id);if(r.status!==201||!s||s.roomId!==room||s.seat!==0||(await c.principal())?.subject!==me.subject||gen!==c.generation||!form.isConnected)throw Error('Match start not confirmed; refresh room before retrying');win.location.assign('/games/checkers/play?session='+s.id);}catch(e){const p=doc.createElement('p');p.setAttribute('role','alert');p.textContent='Match start not confirmed. Refresh the room before retrying.';form.append(p);}finally{if(gen===c.generation)c.busy=false;button.disabled=false;}
 }
 async function myGames(panel){try{const me=await c.principal();if(!me)return;const r=await c.client.request('/v1/classic-sessions');if(r.status!==200||r.data?.onChain!==false||r.data?.wager!==false||r.data?.rewards!==false||!Array.isArray(r.data.sessions)||r.data.sessions.length>50||(await c.principal())?.subject!==me.subject||!panel.isConnected)return;panel.textContent='Checkers · My Games';for(const s of r.data.sessions){if(s.gameId!=='checkers'||!isSubjectID(s.id)||!isSubjectID(s.roomId)||s.seatCount!==2)continue;const p=doc.createElement('p'),a=doc.createElement('a');a.href='/games/checkers/play?session='+s.id;a.textContent='Open Checkers · '+(['active','finished','resigned','timed_out'].includes(s.status)?s.status:'match');p.append(a);panel.append(p);}}catch{if(panel.isConnected)panel.textContent='Checkers history unavailable';}}
 function bind(root){
  if(enabled){const form=root.querySelector('[data-ck-room-start]');if(form)form.addEventListener('submit',e=>{e.preventDefault();void startRoom(form);});const code=root.querySelector('[data-ck-room-code]');if(code){code.addEventListener('submit',e=>{e.preventDefault();const v=code.elements.code.value.trim().toLowerCase();if(isSubjectID(v))win.location.assign('/games/rooms/'+v);else{code.elements.code.setCustomValidity('Enter a valid room code');code.elements.code.reportValidity();}});code.elements.code.addEventListener('input',()=>code.elements.code.setCustomValidity(''));}const panel=root.querySelector('[data-ck-my-games]');if(panel)void myGames(panel);}

  if(active()&&host?.isConnected&&target===id()&&root.contains(host))return true;
  const preview=root.querySelector('[data-ck-preview]');
  if(!active()){practice.unbind();return false;}
  if(!id()){clear();if(practice.bind(root)){preview?.closest('.ck-art-preview')?.setAttribute('hidden','');return true;}return false;}
  practice.unbind();if(!enabled||!isSubjectID(id())||!preview)return false;
  root.querySelector('[data-ck-practice]')?.setAttribute('hidden','');
  if(host&&board&&target===id()){preview.closest('.ck-art-preview')?.replaceChildren(host);paint();return true;}
  clear();host=doc.createElement('div');host.className='ck-live-match';
  host.innerHTML='<p role="status" data-ck-match-status></p><div data-ck-live-board></div><div data-ck-live-players></div><div data-ck-controls></div><details><summary>Move history</summary><ol data-ck-history></ol></details><p><a href="/games/rooms">Return to multiplayer rooms</a> · <a href="/account/games">My Games</a></p>';
  const container=preview.closest('.ck-art-preview');if(!container)return false;
  container.replaceChildren(host);paint();return true;
 }
 schedule(6000);
 win.addEventListener('offline',refresh);win.addEventListener('online',refresh);doc.addEventListener('visibilitychange',refresh);
 return {bind,refresh,invalidate,destroy(){disposed=true;practice.destroy();clear();c.reset();win.clearTimeout(timer);win.removeEventListener('offline',refresh);win.removeEventListener('online',refresh);doc.removeEventListener('visibilitychange',refresh);}};
}
