import {normalizeBackgammonStatistics,renderBackgammonStatistics} from './backgammon-statistics.js';
import {mountBackgammonHistory} from './backgammon-history.js';
import {mountRoomChat} from './classic-room-chat.js';
import {BackgammonController,normalizeBackgammonSession} from './backgammon-session.js';
import {mountBackgammonGameplay} from './backgammon-gameplay.js';
import {isSubjectID} from './account-social.js';
export function createBackgammonRuntime({enabled=false,win=window,doc=document,fetchImpl=fetch}={}){
 const id=()=>win.location.pathname==='/games/backgammon/play'?new URLSearchParams(win.location.search).get('session'):null;
 let historyHost=null,historyGeneration=0,lifecycleKey=null;let target=id(),host=null,board=null,chat=null,chatKey=null,moveHistory=null,moveHistoryKey=null,timer=null,disposed=false;
 const c=new BackgammonController({enabled,fetchImpl,onChange:paint});
 function clear(){lifecycleKey=null;board?.destroy();board=null;host?.querySelector('[data-bg-lifecycle]')?.remove();}
 function clearHistory(){moveHistory?.destroy();moveHistory=null;moveHistoryKey=null;host?.querySelector('[data-bg-move-history]')?.remove();}
 function clearChat(){clearHistory();chat?.destroy();chat=null;chatKey=null;}
 function paint(){
  if(!host?.isConnected||target!==id())return;
  const s=c.state.session,ready=c.state.status==='ready';
  host.querySelector('[data-bg-status]').textContent=ready?'Authenticated Backgammon match':c.state.status==='guest'?'Sign in with 420ID':c.state.status==='denied'?'Match access denied':c.state.status==='recovering'?'Connection interrupted — recovering existing match':'Verifying match…';
  const table=host.querySelector('[data-bg-table]');
  const chatHost=host.querySelector('[data-bg-chat]');
  if(!s||!c.actor||['guest','denied'].includes(c.state.status))clearChat();
  else if(ready&&chatHost&&chatKey!==s.roomId+':'+c.actor){clearChat();chatKey=s.roomId+':'+c.actor;chat=mountRoomChat(chatHost,{client:c.client,roomId:s.roomId,principal:()=>c.principal(),actor:c.actor,win});}
  if(!ready&&!['submitting','recovering'].includes(c.state.status))clearHistory();
  if(ready&&s&&c.actor&&moveHistoryKey!==s.id+':'+c.actor){clearHistory();const root=doc.createElement('aside');root.dataset.bgMoveHistory='';(host.querySelector('[data-bg-extras]')??table.parentElement).append(root);moveHistoryKey=s.id+':'+c.actor;moveHistory=mountBackgammonHistory(root,{client:c.client,id:s.id,actor:c.actor,principal:()=>c.principal(),win});}
  if(!s||s.id!==target||['guest','denied','loading','idle'].includes(c.state.status)){clear();table.replaceChildren();return;}
  if(!ready){table.inert=true;return;}table.inert=false;
  let lifecycle=host.querySelector('[data-bg-lifecycle]');
  if(!lifecycle){lifecycle=doc.createElement('section');lifecycle.dataset.bgLifecycle='';(host.querySelector('[data-bg-extras]')??table.parentElement).prepend(lifecycle);}
  const key=s.id+':'+s.sequence+':'+s.status;
  if(lifecycleKey!==key){lifecycleKey=key;lifecycle.replaceChildren();
  const control=doc.createElement('button');control.type='button';
  const message=doc.createElement('p');message.setAttribute('role','status');
  const current=()=>target===id()&&c.state.status==='ready'&&c.state.session?.id===s.id&&c.state.session?.sequence===s.sequence&&(!c.busy||c.reading);
  if(s.status==='active'){
   control.textContent='Resign match';
   control.addEventListener('click',async()=>{if(!current()||!win.confirm('Resign this entire match? Your opponent wins.')||!current())return;control.disabled=true;try{await c.act(null,s.sequence,'resign');}catch{message.textContent='Resignation not confirmed. Refresh to recover.';control.disabled=false;}});
  }else{
   message.textContent=s.status==='finished'?'Match completed':(s.status==='resigned'?'Match ended by resignation':'Match timed out')+(s.winnerSeat===null?'':s.winnerSeat===s.seat?' — you win':' — opponent wins');
   control.textContent='Request rematch';
   control.addEventListener('click',async()=>{if(!current())return;control.disabled=true;const room=await c.rematch();if(room&&target===id())win.location.assign('/games/rooms/'+room);else{message.textContent='Rematch not confirmed. Retry or check Multiplayer Rooms.';control.disabled=false;}});
  }
  lifecycle.append(message,control);}
  const props={view:s.view,seat:s.seat,sequence:s.sequence,legal:c.state.actions,players:c.state.players,submitAction:(a,n)=>c.act(a,n),sessionStatus:s.status,winnerSeat:s.winnerSeat};
  try{if(!board)board=mountBackgammonGameplay(table,props);else board.update(props);}catch{clear();host.querySelector('[data-bg-status]').textContent='Invalid match projection';}
 }
 async function history(){
 const root=historyHost;if(!root?.isConnected||win.location.pathname!=='/account/games')return;
 const gen=++historyGeneration;
 const current=()=>gen===historyGeneration&&root===historyHost&&root.isConnected&&win.location.pathname==='/account/games';
 root.textContent='Checking Backgammon sessions…';
 try{
  const actor=await c.principal(),r=await c.client.request('/v1/classic-sessions');
  if(!current())return;
  if(r.status!==200||r.data?.onChain!==false||r.data?.wager!==false||r.data?.rewards!==false||!Array.isArray(r.data.sessions)||r.data.sessions.length>50)throw Error('Unverified sessions');
  let statistics=null;try{statistics=normalizeBackgammonStatistics(await c.client.request('/v1/classic-sessions/history-backgammon'));}catch{}
  if(await c.principal()!==actor)throw Error('Identity changed');
  if(!current())return;
  const list=r.data.sessions.filter(s=>s.gameId==='backgammon'&&isSubjectID(s.id)&&isSubjectID(s.roomId)&&['active','finished','resigned','timed_out'].includes(s.status));
  const heading=doc.createElement('h2');heading.textContent='Backgammon My Games';root.replaceChildren(heading);
  if(!list.length){const p=doc.createElement('p');p.textContent='No active Backgammon matches.';root.append(p);}
  for(const s of list){const a=doc.createElement('a');a.href='/games/backgammon/play?session='+s.id;a.textContent=(s.status==='active'?'Resume Backgammon':'View Backgammon · '+s.status)+' · '+s.id.slice(0,8);const p=doc.createElement('p');p.append(a);root.append(p);}
  if(statistics)renderBackgammonStatistics(root,statistics);
  else{const p=doc.createElement('p');p.textContent='Verified Backgammon statistics unavailable. Refresh to retry.';root.append(p);}
 }catch(e){if(current())root.textContent=e.status===401?'Sign in with 420ID to recover Backgammon matches.':'Backgammon sessions unavailable. Refresh to retry.';}
 }
 async function refresh(){if(win.location.pathname==='/account/games'){await history();return;}win.clearTimeout(timer);if(disposed||!enabled||!isSubjectID(id()))return;await c.refresh(id());if(!disposed&&isSubjectID(id()))timer=win.setTimeout(refresh,2000);}
 function invalidate(){if(target!==id()){target=id();win.clearTimeout(timer);clear();clearChat();host=null;c.reset();}}
 async function start(form){const room=win.location.pathname.split('/').at(-1);if(!isSubjectID(room)||c.busy)return;const button=form.querySelector('button');button.disabled=true;c.busy=true;try{const actor=await c.principal();const r=await c.client.request('/v1/classic-sessions',{method:'POST',body:{roomId:room}});const s=normalizeBackgammonSession({...r,status:200},r.data?.session?.id);if(r.status!==201||!s||s.roomId!==room||s.seat!==0||await c.principal()!==actor)throw Error('Start not confirmed');win.location.assign('/games/backgammon/play?session='+s.id);}catch{form.querySelector('[role=status]').textContent='Start not confirmed. Refresh room before retrying.';}finally{c.busy=false;button.disabled=false;}}
 function bind(root){if(!enabled)return;invalidate();const listing=root.querySelector('[data-bg-my-games]');if(listing!==historyHost){historyGeneration++;historyHost=listing;if(listing)void history();}const f=root.querySelector('[data-bg-room-start]');if(f&&!f.dataset.bound){f.dataset.bound='true';f.addEventListener('submit',e=>{e.preventDefault();void start(f);});}
 const code=root.querySelector('[data-bg-room-code]');if(code&&!code.dataset.bound){code.dataset.bound='true';code.addEventListener('submit',e=>{e.preventDefault();const v=code.elements.code.value.trim().toLowerCase();if(isSubjectID(v))win.location.assign('/games/rooms/'+v);});}
 const next=root.querySelector('[data-bg-live]');if(next&&isSubjectID(id())&&next!==host){clear();clearChat();host=next;paint();void refresh();}
 }
 win.addEventListener('online',refresh);win.addEventListener('offline',refresh);
 return {bind,refresh,invalidate,preserve(root){return enabled&&isSubjectID(id())&&target===id()&&host?.isConnected&&root.contains(host);},destroy(){disposed=true;historyGeneration++;historyHost=null;win.clearTimeout(timer);clear();clearChat();c.reset();win.removeEventListener('online',refresh);win.removeEventListener('offline',refresh);}};
}
