import {mountDominoesMyGames} from './dominoes-lifecycle.js';
import {mountDominoesNetwork} from './dominoes-network.js';
import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {createLocalDominoes,chooseLocalDominoes} from './dominoes-local.js';
import {mountDominoesTable} from './dominoes-ui.js';

// DM-5 local practice is browser-only. Authenticated room admission and
// server session transport remain separate DM-6 authority boundaries.
let network=null,sessionKey=null;
let host=null,game=null,table=null,activeSeat=null,botLevel='',botTimer=null,epoch=0;
const path='/games/dominoes/play';
function clear(){network?.dispose();network=null;sessionKey=null;epoch++;clearTimeout(botTimer);botLevel='';table?.dispose();table=null;host=null;game=null;activeSeat=null;}
export function preserveDominoes(root,win=window){return win.location.pathname===path&&sessionKey===new URLSearchParams(win.location.search).get('session')&&host?.isConnected&&root.contains(host);}
export function bindDominoes(root,win=window,{enabled=false}={}){
 if(win.location.pathname!==path){clear();
 const listing=enabled&&root.querySelector('[data-dm-my-games]');if(listing&&!listing.dataset.bound){listing.dataset.bound='true';void mountDominoesMyGames(listing,win);}
 const form=enabled&&root.querySelector('[data-dm-room-start]');if(form&&!form.dataset.bound){form.dataset.bound='true';form.addEventListener('submit',async e=>{e.preventDefault();const roomId=win.location.pathname.split('/').at(-1);if(!isSubjectID(roomId))return;const b=form.querySelector('button');b.disabled=true;try{const client=createAccountSocialClient({enabled:true});const r=await client.request('/v1/classic-sessions',{method:'POST',body:{roomId}});const s=r.data?.session;if(r.status!==201||s?.gameId!=='dominoes'||s.roomId!==roomId||!isSubjectID(s.id))throw Error('Start not confirmed');win.location.assign(path+'?session='+s.id);}catch{form.querySelector('[role=status]').textContent='Start not confirmed. Refresh the room before retrying.';}finally{b.disabled=false;}});}
 return;}
 const node=root.querySelector('[data-dm-local]');const key=new URLSearchParams(win.location.search).get('session');if(!node||node===host&&sessionKey===key)return;
 clear();host=node;sessionKey=key;if(key!==null){if(!enabled){node.textContent='Dominoes multiplayer is not activated for this deployment.';return;}if(!isSubjectID(key)){node.textContent='Invalid session';return;}network=mountDominoesNetwork(node,key,{win});return;}
 const doc=node.ownerDocument;
 function el(tag,text){const n=doc.createElement(tag);if(text!==undefined)n.textContent=text;return n;}
 function setup(){
  const form=el('form');form.className='dm-setup';
  form.append(el('h1','Dominoes · local pass-and-play'),el('p','Play on this device without a wallet or account. Private hands are concealed between turns.'));
  const fields={};
  for(const [name,label,values] of [['variant','Variant',['draw','block','all-fives']],['seatCount','Players',['2','3','4']],['target','Match target',['50','100','150','200','250']],['partnerships','Mode',['individual','partnerships']]]){
   const l=el('label',label),s=el('select');s.name=name;for(const value of values){const o=el('option',value);o.value=value;s.append(o);}l.append(s);form.append(l);fields[name]=s;
  }
  fields.target.value='100';
  const opponent=el('select');for(const value of ['human','easy','medium','hard']){const o=el('option',value==='human'?'Local pass-and-play':'Computer · '+value);o.value=value;opponent.append(o);}const opponentLabel=el('label','Opponent');opponentLabel.append(opponent);form.append(opponentLabel);
  function mode(){fields.partnerships.options[1].disabled=fields.seatCount.value!=='4';if(fields.seatCount.value!=='4')fields.partnerships.value='individual';}
  fields.seatCount.addEventListener('change',mode);mode();
  const start=el('button','Start local match');start.type='submit';form.append(start);
  form.addEventListener('submit',e=>{e.preventDefault();game=createLocalDominoes({variant:fields.variant.value,seatCount:Number(fields.seatCount.value),target:Number(fields.target.value),partnerships:fields.partnerships.value==='partnerships'});botLevel=opponent.value==='human'?'':opponent.value;if(botLevel)showComputer();else handoff();});
  node.replaceChildren(form);
 }
 function showComputer(){
  const generation=epoch;
  const humanView=()=>game.view(0);
  const players=[{name:'You'},...Array.from({length:humanView().config.seatCount-1},(_,i)=>({name:'Computer '+(i+1)+' · '+botLevel}))];
  function schedule(){
   clearTimeout(botTimer);
   if(generation!==epoch||!game||game.actor()===null||game.actor()===0)return;
   botTimer=setTimeout(()=>{
    if(generation!==epoch||!game||game.actor()===null||game.actor()===0)return;
    const seat=game.actor();game.apply(seat,chooseLocalDominoes(game.view(seat),seat,botLevel));table?.update(humanView());schedule();
   },180);
  }
  table=mountDominoesTable(node,{seat:0,view:humanView(),players,submit:async move=>{
   if(generation!==epoch||game.actor()!==0)throw Error('Wrong actor');
   game.apply(0,move);schedule();return humanView();
  }});
  schedule();
 }
 function handoff(){
  table?.dispose();table=null;activeSeat=null;
  const seat=game.actor();const panel=el('section');panel.className='dm-setup';
  panel.append(el('h2','Pass the device to Player '+(seat+1)),el('p','Only the next player should reveal their tiles.'));
  const reveal=el('button','Reveal my hand');reveal.type='button';panel.append(reveal);
  node.replaceChildren(panel);reveal.addEventListener('click',()=>show(seat),{once:true});reveal.focus();
 }
 function show(seat){
  activeSeat=seat;
  table=mountDominoesTable(node,{seat,view:game.view(seat),localChat:false,submit:async move=>{
   if(activeSeat!==seat||game.actor()!==seat)throw Error('Wrong actor');
   const next=game.apply(seat,move);
   if(next.turn!==seat&&next.phase!=='finished'){handoff();return null;}
   return next;
  }});
 }
 setup();
}
