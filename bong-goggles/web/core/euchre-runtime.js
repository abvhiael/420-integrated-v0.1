import {mountEuchreNetwork} from './euchre-network.js';
import {mountEuchreMyGames} from './euchre-history.js';
import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {createEuchreLocal,createEuchrePassAndPlay} from './euchre-local.js';
import {mountEuchreTable} from './euchre-ui.js';
const path='/games/euchre/play';
let network=null,sessionKey=null,host=null,game=null,table=null,timer=null,epoch=0;
export const preserveEuchre=(root,win=window)=>win.location.pathname===path&&sessionKey===new URLSearchParams(win.location.search).get('session')&&!!host?.isConnected&&root.contains(host);
function clear(){network?.dispose();network=null;sessionKey=null;epoch++;clearTimeout(timer);timer=null;table?.dispose();table=null;game=null;host=null;}
export function bindEuchre(root,win=window,{enabled=false}={}){
 if(win.location.pathname!==path){clear();
 const listing=enabled&&root.querySelector('[data-eu-my-games]');if(listing&&!listing.dataset.bound){listing.dataset.bound='true';void mountEuchreMyGames(listing,win);}
 const form=enabled&&root.querySelector('[data-eu-room-start]');if(form&&!form.dataset.bound){form.dataset.bound='true';form.addEventListener('submit',async e=>{e.preventDefault();const roomId=win.location.pathname.split('/').at(-1);if(!isSubjectID(roomId))return;const button=form.querySelector('button');button.disabled=true;try{const client=createAccountSocialClient({enabled:true});const r=await client.request('/v1/classic-sessions',{method:'POST',body:{roomId}});const s=r.data?.session;if(r.status!==201||r.data.onChain!==false||r.data.wager!==false||r.data.rewards!==false||s?.gameId!=='euchre'||s.roomId!==roomId||!isSubjectID(s.id))throw Error();win.location.assign(path+'?session='+s.id);}catch{form.querySelector('[role=status]').textContent='Start not confirmed. Refresh room before retrying.';}finally{button.disabled=false;}});}
 return;}
 const node=root.querySelector('[data-eu-local]');
 const key=new URLSearchParams(win.location.search).get('session');
 if(!node||node===host&&sessionKey===key)return;
 clear();host=node;sessionKey=key;
 if(key!==null){if(!enabled||!isSubjectID(key)){node.textContent='Online Euchre is not available.';return;}network=mountEuchreNetwork(node,key,{win});return;}
 const generation=epoch;const form=node.ownerDocument.createElement('form');form.className='eu-setup';form.innerHTML='<h1>Euchre</h1><p>Four-player wallet-free partnership practice. No wagers or rewards.</p><label>Mode <select name="mode"><option value="computer">Against computers</option><option value="pass-and-play">Four human players — pass and play</option></select></label><label>Computer difficulty <select name="level"><option value="easy">Easy</option><option value="medium" selected>Medium</option><option value="hard">Hard</option></select></label><button type="submit">Start local match</button><a href="/games/euchre" data-route="classic-game">Return to Lobby</a>';if(enabled){const a=node.ownerDocument.createElement('a');a.href='/games/rooms/euchre';a.textContent='Online rooms (420ID)';form.append(a);}node.replaceChildren(form);
 const alive=()=>generation===epoch&&host?.isConnected&&win.location.pathname===path&&!win.location.search;
 function display(v,prior){clearTimeout(timer);const trick=v.round===prior?.round&&v.completed.length>prior.completed.length;const announcement=!!v.announcement;const delay=trick||announcement?1800:1500;table.update(v,trick||announcement);timer=setTimeout(()=>{if(!alive())return;table.update(game.view());if(game.botPending()){const old=game.view();display(game.bot(),old);}},delay);if(!trick&&!announcement&&!game.botPending()){clearTimeout(timer);timer=null;}}
 form.addEventListener('submit',e=>{e.preventDefault();if(game||!alive())return;if(new FormData(form).get('mode')==='pass-and-play'){
 game=createEuchrePassAndPlay();
 const handoff=()=>{table?.dispose();table=null;if(!alive())return;const button=node.ownerDocument.createElement('button');button.type='button';button.dataset.euReveal='true';button.textContent='Pass device to Player '+(game.seat()+1)+' — reveal hand';node.replaceChildren(button);button.addEventListener('click',()=>{if(!alive())return;table=mountEuchreTable(node,{view:game.reveal(),submit:m=>{if(!alive())throw Error('Closed');if(m.type==='rematch'){game.rematch();handoff();return;}const v=game.human(m);if(v)table.update(v);else handoff();}});});};handoff();return;}
 game=createEuchreLocal({level:new FormData(form).get('level')});table=mountEuchreTable(node,{view:game.view(),submit:m=>{if(!alive())throw Error('Closed');const old=game.view();display(game.human(m),old);}});display(game.view());});
}
