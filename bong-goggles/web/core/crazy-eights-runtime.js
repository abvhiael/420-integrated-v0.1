import {mountCrazyEightsNetwork} from './crazy-eights-network.js';
import {mountCrazyEightsMyGames} from './crazy-eights-history.js';
import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {createCrazyEightsLocal} from './crazy-eights-local.js';
import {mountCrazyEightsTable} from './crazy-eights-ui.js';
const path='/games/crazy-eights/play';
let network=null,sessionKey=null,host=null,session=null,table=null,timer=null,epoch=0,cleanup=null;
function clear(){
 network?.dispose();network=null;sessionKey=null;epoch++;clearTimeout(timer);timer=null;cleanup?.();cleanup=null;table?.dispose();table=null;session=null;host=null;
}
export function preserveCrazyEights(root,win=window){
 return win.location.pathname===path&&sessionKey===new URLSearchParams(win.location.search).get('session')&&host?.isConnected&&root.contains(host);
}
export function bindCrazyEights(root,win=window,{enabled=false}={}){
 if(win.location.pathname!==path){clear();
 const listing=enabled&&root.querySelector('[data-ce-my-games]');if(listing&&!listing.dataset.bound){listing.dataset.bound='true';void mountCrazyEightsMyGames(listing,win);}
 const form=enabled&&root.querySelector('[data-ce-room-start]');if(form&&!form.dataset.bound){form.dataset.bound='true';form.addEventListener('submit',async e=>{e.preventDefault();const roomId=win.location.pathname.split('/').at(-1);if(!isSubjectID(roomId))return;const button=form.querySelector('button');button.disabled=true;try{const client=createAccountSocialClient({enabled:true});const r=await client.request('/v1/classic-sessions',{method:'POST',body:{roomId}});const s=r.data?.session;if(r.status!==201||r.data.onChain!==false||r.data.wager!==false||r.data.rewards!==false||s?.gameId!=='crazy-eights'||s.roomId!==roomId||!isSubjectID(s.id))throw Error();win.location.assign(path+'?session='+s.id);}catch{form.querySelector('[role=status]').textContent='Start not confirmed. Refresh room before retrying.';}finally{button.disabled=false;}});}
 return;}
 const node=root.querySelector('[data-ce-local]');
 const key=new URLSearchParams(win.location.search).get('session');
 if(!node||node===host&&sessionKey===key)return;
 clear();host=node;sessionKey=key;
 if(key!==null){if(!enabled||!isSubjectID(key)){node.textContent='Online Crazy Eights is not available.';return;}network=mountCrazyEightsNetwork(node,key,{win});return;}
 const doc=node.ownerDocument,generation=epoch;
 const form=doc.createElement('form');form.className='ce-setup';
 form.innerHTML='<h1>Crazy Eights</h1><p>Wallet-free local practice or pass-and-play. No account, wagers or rewards. Keep the device with the current player.</p><label>Players <select name="players"><option>2</option><option>3</option><option>4</option></select></label><label>Opponents <select name="mode"><option value="human">Local pass-and-play</option><option value="easy">Computer — Easy</option><option value="medium">Computer — Medium</option><option value="hard">Computer — Hard</option></select></label><button type="submit">Start local match</button>';
 if(enabled){const a=doc.createElement('a');a.href='/games/rooms/crazy-eights';a.textContent='Online rooms (420ID)';form.append(a);}
 node.replaceChildren(form);
 function schedule(){
  clearTimeout(timer);
  if(generation!==epoch||!session?.botPending())return;
  timer=setTimeout(()=>{
   if(generation!==epoch||!host?.isConnected||!session?.botPending())return;
   table.update(session.bot());schedule();
  },session.view().announcement?1000:500);
 }
 form.addEventListener('submit',e=>{
  e.preventDefault();if(session||generation!==epoch)return;
  const data=new FormData(form);
  session=createCrazyEightsLocal({players:Number(data.get('players')),mode:data.get('mode')});
  table=mountCrazyEightsTable(node,{view:session.view(),submit:action=>{
   if(generation!==epoch)throw Error('Match closed');
   const view=session.human(action);schedule();return view;
  }});
  schedule();
 });
 const conceal=()=>{if(doc.hidden&&session&&table)table.update(session.conceal());};
 doc.addEventListener('visibilitychange',conceal);
 cleanup=()=>doc.removeEventListener('visibilitychange',conceal);
}
