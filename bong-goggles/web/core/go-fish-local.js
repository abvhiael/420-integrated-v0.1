import {goFishAsset} from './go-fish-art.js';
import {createMatch,applyAction,legalRequests} from './go-fish-engine.js';
import {observe,publicRequest,remember,planBot,DIFFICULTIES} from './go-fish-bot.js';
import {renderGoFishTabletop} from './go-fish-tabletop.js';
import {mountGoFishNetwork} from './go-fish-network.js';
import {mountGoFishMyGames} from './go-fish-history.js';
import {createAccountSocialClient,isSubjectID} from './account-social.js';
export const BOT_DELAY=1500;
const KEY='bonggoggles.go-fish.local.v1',MAX_JOURNAL=20000;
const seed=win=>win.crypto.getRandomValues(new Uint32Array(1))[0];
const validLevels=a=>Array.isArray(a)&&a.length>=2&&a.length<=4&&a[0]==='human'&&a.every(x=>x==='human'||DIFFICULTIES.includes(x));
const label=(levels,i)=>'Player '+(i+1)+' · '+levels[i];
export function restoreLocal(record){
 if(!record||record.version!==1||!validLevels(record.levels)||record.config?.players!==record.levels.length||!Array.isArray(record.journal)||record.journal.length>MAX_JOURNAL)throw Error('Invalid saved match');
 let state=createMatch(record.config),history=[];
 for(const e of record.journal){
  const next=applyAction(state,e.seat,e.action);
  if(e.action.type==='ask')history=remember(history,publicRequest(state,next,e.seat,e.action));
  else if(['next-game','rematch'].includes(e.action.type))history=[];
  state=next;
 }
 return {state,history};
}
let mounted=null,cleanup=null,sessionKey=null;
export function preserveGoFishLocal(root,win=window){return win.location.pathname.replace(/\/+$/,'')==='/games/go-fish/play'&&sessionKey===new URLSearchParams(win.location.search).get('session')&&!!mounted?.isConnected&&root.contains(mounted)}
export function bindGoFishLocal(root,win=window,{enabled=false}={}){
 const host=root.querySelector('[data-gf-local]'),key=new URLSearchParams(win.location.search).get('session');
 if(host!==mounted||key!==sessionKey){cleanup?.();mounted=host;sessionKey=key;cleanup=null;if(host){if(key!==null){if(!enabled||!isSubjectID(key))host.textContent='Online Go Fish match unavailable.';else{const net=mountGoFishNetwork(host,key,{win});cleanup=()=>net.dispose();}}else cleanup=mountGoFishLocal(host,win);}}
 const listing=root.querySelector('[data-gf-my-games]');if(enabled&&listing&&!listing.dataset.bound){listing.dataset.bound='true';void mountGoFishMyGames(listing,win);}
 const form=root.querySelector('[data-gf-room-start]');if(enabled&&form&&!form.dataset.bound){form.dataset.bound='true';form.addEventListener('submit',async e=>{e.preventDefault();const roomId=win.location.pathname.split('/').at(-1);if(!isSubjectID(roomId))return;const button=form.querySelector('button');button.disabled=true;try{const r=await createAccountSocialClient({enabled:true}).request('/v1/classic-sessions',{method:'POST',body:{roomId}}),s=r.data?.session;if(r.status!==201||r.data.onChain!==false||r.data.wager!==false||r.data.rewards!==false||s?.gameId!=='go-fish'||s.roomId!==roomId||!isSubjectID(s.id))throw Error();win.location.assign('/games/go-fish/play?session='+s.id);}catch{form.querySelector('[role=status]').textContent='Start not confirmed. Refresh room before retrying.';}finally{button.disabled=false;}});}
}
export function mountGoFishLocal(host,win=window){
 const doc=host.ownerDocument;
 let record=null,state=null,history=[],timer=null,epoch=0,dead=false,viewer=0,locked=true,rank=null,target=null,notice='',effect='',messages=[],storageError=false;
 const alive=()=>!dead&&host.isConnected;
 const cancel=()=>{epoch++;win.clearTimeout(timer);timer=null};
 const el=(tag,text,cls)=>{const x=doc.createElement(tag);if(text!=null)x.textContent=text;if(cls)x.className=cls;return x};
 const btn=(text,fn,disabled=false)=>{const b=el('button',text,'gf-button');b.type='button';b.disabled=disabled;b.addEventListener('click',fn);return b};
 const save=()=>{try{win.localStorage.setItem(KEY,JSON.stringify(record));storageError=false}catch{storageError=true}};
 const clear=()=>{try{win.localStorage.removeItem(KEY)}catch{}};
 const levels=()=>record.levels;
 const human=i=>levels()[i]==='human';
 const select=(name,values,initial)=>{const x=el('select');x.name=name;x.setAttribute('aria-label',name);for(const v of values){const o=el('option',String(v));o.value=String(v);o.selected=v===initial;x.append(o)}return x};
 function setup(){
  cancel();record=null;state=null;history=[];messages=[];locked=true;rank=null;target=null;
  const panel=el('section',null,'gf-local-panel');const logo=el('img',null,'gf-catalogue-logo');logo.src=goFishAsset('go-fish-logo.png');logo.alt='';logo.width=1774;logo.height=887;panel.append(logo,el('h1','Start Go Fish'),el('p','Local play · no wallet or account required'));
  const form=el('form'),count=select('Players',[2,3,4],2),format=select('Best of',[1,3,5],1),seats=el('div');
  const field=(text,input)=>{const l=el('label',text+' ');l.append(input);return l};
  function seatFields(){seats.replaceChildren();for(let i=1;i<Number(count.value);i++)seats.append(field('Player '+(i+1),select('Seat '+(i+1),['human',...DIFFICULTIES],'medium')))}
  count.addEventListener('change',seatFields);seatFields();form.append(field('Players',count),field('Best of',format),seats);
  const start=el('button','Start local match','gf-button');start.type='submit';form.append(start);
  form.addEventListener('submit',e=>{e.preventDefault();if(!alive()||state)return;
   const chosen=['human',...Array.from(seats.querySelectorAll('select'),x=>x.value)];if(!validLevels(chosen))return;
   const config={players:chosen.length,bestOf:Number(format.value),seed:seed(win),dealer:chosen.length-1};
   record={version:1,levels:chosen,config,journal:[]};state=createMatch(config);history=[];viewer=0;locked=chosen.filter(x=>x==='human').length>1;notice='Match started';save();render();schedule();
  });panel.append(form);try{if(win.localStorage.getItem(KEY))panel.append(btn('Resume saved match',()=>{try{record=JSON.parse(win.localStorage.getItem(KEY));({state,history}=restoreLocal(record));viewer=state.phase==='active'&&human(state.turn)?state.turn:0;locked=levels().filter(x=>x==='human').length>1;notice='Saved match restored';render();schedule()}catch{clear();setup()}}))}catch{}host.replaceChildren(panel);
 }
 function transition(seat,action){
  if(!alive()||!state||record.journal.length>=MAX_JOURNAL)return;
  cancel();const prior=state;
  try{const next=applyAction(prior,seat,action);let event=null;if(action.type==='ask'){event=publicRequest(prior,next,seat,action);history=remember(history,event)}
   else if(['next-game','rematch'].includes(action.type))history=[];
   state=next;record.journal.push({seat,action});rank=null;target=null;effect='';
   if(event){notice=label(levels(),seat)+' asked for '+event.rank+' — '+(event.count?event.count+' transferred':event.matchedDraw?'Go Fish! Matching draw':'Go Fish!');effect=event.count?'transfer':'draw';if(next.books[seat].length>prior.books[seat].length){notice+=' · Book completed!';effect='book'}}
   else notice=action.type==='resign'?'Player '+(seat+1)+' resigned':'New game';
   if(state.phase==='active'&&human(state.turn)){if(viewer!==state.turn||action.type==='next-game'||action.type==='rematch')locked=levels().filter(x=>x==='human').length>1;viewer=state.turn;}
   else if(levels().filter(x=>x==='human').length>1)locked=true;
   save();render();schedule();
  }catch(e){notice='Action rejected: '+e.message;render();schedule()}
 }
 function schedule(){
  if(!alive()||!state||state.phase!=='active'||human(state.turn))return;
  const token=epoch,revision=state.revision;
  timer=win.setTimeout(()=>{timer=null;if(!alive()||epoch!==token||state.revision!==revision)return;
   try{transition(state.turn,planBot(observe(state,state.turn),levels()[state.turn],history,seed(win)))}catch{notice='Computer action unavailable. Return to lobby or resume.';render()}
  },BOT_DELAY);
 }
 function render(){
  if(!alive()||!state)return;
  const active=state.phase==='active',turn=state.turn,humanTurn=active&&human(turn),can=humanTurn&&!locked&&viewer===turn;
  const frame=el('div',null,'gf-local-frame');frame.dataset.revision=String(state.revision);frame.dataset.phase=state.phase;frame.dataset.turn=String(turn);
  const bar=el('div',null,'gf-local-bar');bar.append(el('span','Game '+state.game+' / '+state.bestOf+' · '+(active?label(levels(),turn):'Game complete')),btn('Return to lobby',()=>{cancel();save();setup()}));
  if(storageError)bar.append(el('span','Storage unavailable — match may not survive reload'));
  frame.append(bar);
  if(!active){
   const panel=el('section',null,'gf-local-panel');const result=state.matchOutcome||state.outcome;panel.append(el('h1',result.winners.length>1?'Tie':'Player '+(result.winners[0]+1)+' wins'),el('p','Final standings'));
   for(const x of state.outcome.standings)panel.append(el('p','Player '+(x.seat+1)+' · '+x.books+' books · rank '+x.rank+' · '+state.wins[x.seat]+' match wins'));
   const type=state.phase==='between-games'?'next-game':'rematch';const seat=levels().findIndex((x,i)=>!state.withdrawn[i]);panel.append(btn(type==='next-game'?'Next game':'Rematch',()=>transition(seat<0?0:seat,{type,revision:state.revision,seed:seed(win)}),type==='next-game'&&seat<0),btn('New match',()=>{clear();setup()}));frame.append(panel);host.replaceChildren(frame);return;
  }
  if(humanTurn&&locked){
   const panel=el('section',null,'gf-local-panel gf-handoff');panel.append(el('h1','Private handoff'),el('p','Pass the device to Player '+(turn+1)+'. No cards are visible.'),btn('Reveal hand',()=>{viewer=turn;locked=false;render()}));frame.append(panel);host.replaceChildren(frame);return;
  }
  const choices=can?legalRequests(state,viewer):[];
  const table=el('div',null,'gf-local-table');frame.append(table);
  const selected=rank&&target!==null&&choices.some(x=>x.rank===rank&&x.target===target);
  const view={localPlayerId:String(viewer),turnPlayerId:String(turn),pondCount:state.pond.length,banner:notice+(humanTurn?'':' · Computer thinking…'),messages,players:levels().map((_,i)=>({id:String(i),name:label(levels(),i),connected:!state.withdrawn[i],cardCount:state.hands[i].length,books:state.books[i],...(i===viewer?{hand:locked?[]:state.hands[i].map(c=>{const [rank,suit]=c.split(':');return {rank,suit}})}:{})}))};
  const actions={sendMessage:text=>{messages=[...messages,{author:'Local',text}].slice(-100);render()}};
  if(can){actions.selectCard=c=>{rank=c.rank;notice='Selected '+rank;render()};actions.selectPlayer=id=>{if(!choices.some(x=>x.target===Number(id)))return;target=Number(id);notice='Target Player '+(target+1);render()};actions.cancel=()=>{rank=null;target=null;notice='Selection cleared';render()};if(selected)actions.ask=()=>transition(viewer,{type:'ask',revision:state.revision,target,rank})}
  const shell=renderGoFishTabletop(table,view,actions);for(const b of table.querySelectorAll('.gf-seat:not(.gf-south) .gf-button')){const id=levels().findIndex((_,i)=>b.textContent==='Ask '+label(levels(),i));if(!choices.some(x=>x.target===id))b.disabled=true;}if(effect)shell.classList.add('gf-fx-'+effect);effect='';
  for(const b of table.querySelectorAll('.gf-card-button'))b.setAttribute('aria-pressed',String(!!rank&&b.getAttribute('aria-label').startsWith('Select '+rank+' of ')));
  const status=el('span',can?'Rank: '+(rank||'choose a card')+' · Target: '+(target===null?'choose opponent':'Player '+(target+1)):'', 'gf-selection');status.setAttribute('role','status');bar.append(status);
  if(can)bar.append(btn('Resign',()=>{if(win.confirm('Resign this match?'))transition(viewer,{type:'resign',revision:state.revision})}));
  host.replaceChildren(frame);
 }
 try{const raw=win.localStorage.getItem(KEY);if(raw){record=JSON.parse(raw);({state,history}=restoreLocal(record));viewer=state.phase==='active'&&human(state.turn)?state.turn:0;locked=levels().filter(x=>x==='human').length>1;notice='Saved match restored';render();schedule()}else setup()}catch{clear();setup()}
 return ()=>{dead=true;cancel()};
}
