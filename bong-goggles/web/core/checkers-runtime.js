import {CheckersController} from './checkers-session.js';
import {mountCheckersBoard} from './checkers-board.js';
import {renderCheckersPlayers} from './checkers-players.js';
import {isSubjectID} from './account-social.js';
export function createCheckersRuntime({enabled=false,win=window,doc=document,fetchImpl=fetch}={}){
 const active=()=>/^\/games\/checkers(?:\/|$)/.test(win.location.pathname);
 const id=()=>active()?new URLSearchParams(win.location.search).get('session'):null;
 let target=id(),host=null,board=null,boardKey=null,disposed=false;
 const c=new CheckersController({enabled,fetchImpl,onChange:()=>paint()});
 function clear(){board?.dispose();board=null;boardKey=null;}
 function paint(){
  if(!host||!host.isConnected||!active()||!isSubjectID(id()))return;
  const state=c.state,s=state.session;
  const status=host.querySelector('[data-ck-match-status]');
  status.textContent=state.status==='guest'?'Sign in with 420ID to view this match.':state.status==='ready'?'Authenticated match':state.status==='submitting'?'Submitting move…':'Verifying match — controls disabled';
  const panels=host.querySelector('[data-ck-live-players]');
  const table=host.querySelector('[data-ck-live-board]');
  if(!s||s.id!==id()){clear();panels.replaceChildren();table.replaceChildren();return;}
  const viewer=['black','red'][s.seat];
  panels.innerHTML=renderCheckersPlayers(s.view,{players:state.players,viewer});
  const key=s.id+':'+viewer;
  const actions=state.status==='ready'?state.actions:[];
  if(boardKey!==key){clear();board=mountCheckersBoard(table,{state:s.view,actions,viewer,onMove:a=>c.act(a)});boardKey=key;}
  else board.setState(s.view,actions);
 }
 function refresh(){if(!disposed&&enabled&&isSubjectID(id())&&!doc.hidden)void c.refresh(id());}
 function invalidate(){const next=id();if(next!==target){target=next;clear();c.reset();}}
 function bind(root){
  const preview=root.querySelector('[data-ck-preview]');
  if(!enabled||!active()||!isSubjectID(id())||!preview)return false;
  clear();host=doc.createElement('div');host.className='ck-live-match';
  host.innerHTML='<p role="status" data-ck-match-status></p><div data-ck-live-board></div><div data-ck-live-players></div><p><a href="/games/rooms">Return to multiplayer rooms</a></p>';
  const container=preview.closest('.ck-art-preview');if(!container)return false;
  container.replaceChildren(host);paint();return true;
 }
 const timer=win.setInterval(refresh,6000);
 win.addEventListener('online',refresh);doc.addEventListener('visibilitychange',refresh);
 return {bind,refresh,invalidate,destroy(){disposed=true;clear();c.reset();win.clearInterval(timer);win.removeEventListener('online',refresh);doc.removeEventListener('visibilitychange',refresh);}};
}
