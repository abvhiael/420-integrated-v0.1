import {mountRoomChat} from './classic-room-chat.js';
import {BackgammonController,normalizeBackgammonSession} from './backgammon-session.js';
import {mountBackgammonGameplay} from './backgammon-gameplay.js';
import {isSubjectID} from './account-social.js';
export function createBackgammonRuntime({enabled=false,win=window,doc=document,fetchImpl=fetch}={}){
 const id=()=>win.location.pathname==='/games/backgammon/play'?new URLSearchParams(win.location.search).get('session'):null;
 let target=id(),host=null,board=null,chat=null,chatKey=null,timer=null,disposed=false;
 const c=new BackgammonController({enabled,fetchImpl,onChange:paint});
 function clear(){board?.destroy();board=null;}
 function clearChat(){chat?.destroy();chat=null;chatKey=null;}
 function paint(){
  if(!host?.isConnected||target!==id())return;
  const s=c.state.session,ready=c.state.status==='ready';
  host.querySelector('[data-bg-status]').textContent=ready?'Authenticated Backgammon match':c.state.status==='guest'?'Sign in with 420ID':c.state.status==='denied'?'Match access denied':c.state.status==='recovering'?'Connection interrupted — recovering existing match':'Verifying match…';
  const table=host.querySelector('[data-bg-table]');
  const chatHost=host.querySelector('[data-bg-chat]');
  if(!s||!c.actor||['guest','denied'].includes(c.state.status))clearChat();
  else if(ready&&chatHost&&chatKey!==s.roomId+':'+c.actor){clearChat();chatKey=s.roomId+':'+c.actor;chat=mountRoomChat(chatHost,{client:c.client,roomId:s.roomId,principal:()=>c.principal(),actor:c.actor,win});}
  if(!ready||!s||s.id!==target){clear();table.replaceChildren();return;}
  const props={view:s.view,seat:s.seat,sequence:s.sequence,legal:c.state.actions,players:c.state.players,submitAction:(a,n)=>c.act(a,n)};
  try{if(!board)board=mountBackgammonGameplay(table,props);else board.update(props);}catch{clear();host.querySelector('[data-bg-status]').textContent='Invalid match projection';}
 }
 async function refresh(){win.clearTimeout(timer);if(disposed||!enabled||!isSubjectID(id()))return;await c.refresh(id());if(!disposed&&isSubjectID(id()))timer=win.setTimeout(refresh,2000);}
 function invalidate(){if(target!==id()){target=id();win.clearTimeout(timer);clear();clearChat();host=null;c.reset();}}
 async function start(form){const room=win.location.pathname.split('/').at(-1);if(!isSubjectID(room)||c.busy)return;const button=form.querySelector('button');button.disabled=true;c.busy=true;try{const actor=await c.principal();const r=await c.client.request('/v1/classic-sessions',{method:'POST',body:{roomId:room}});const s=normalizeBackgammonSession({...r,status:200},r.data?.session?.id);if(r.status!==201||!s||s.roomId!==room||s.seat!==0||await c.principal()!==actor)throw Error('Start not confirmed');win.location.assign('/games/backgammon/play?session='+s.id);}catch{form.querySelector('[role=status]').textContent='Start not confirmed. Refresh room before retrying.';}finally{c.busy=false;button.disabled=false;}}
 function bind(root){if(!enabled)return;invalidate();const f=root.querySelector('[data-bg-room-start]');if(f&&!f.dataset.bound){f.dataset.bound='true';f.addEventListener('submit',e=>{e.preventDefault();void start(f);});}
 const code=root.querySelector('[data-bg-room-code]');if(code&&!code.dataset.bound){code.dataset.bound='true';code.addEventListener('submit',e=>{e.preventDefault();const v=code.elements.code.value.trim().toLowerCase();if(isSubjectID(v))win.location.assign('/games/rooms/'+v);});}
 const next=root.querySelector('[data-bg-live]');if(next&&isSubjectID(id())&&next!==host){clear();clearChat();host=next;paint();void refresh();}
 }
 win.addEventListener('online',refresh);win.addEventListener('offline',refresh);
 return {bind,refresh,invalidate,destroy(){disposed=true;win.clearTimeout(timer);clear();clearChat();c.reset();win.removeEventListener('online',refresh);win.removeEventListener('offline',refresh);}};
}
