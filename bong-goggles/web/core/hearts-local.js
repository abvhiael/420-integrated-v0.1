import {mountHeartsNetwork} from './hearts-network.js';
import {mountHeartsMyGames} from './hearts-history.js';
import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {createMatch,applyAction,projectForSeat,replay,DECK} from './hearts-engine.js';
import {computerDecision,DIFFICULTIES} from './hearts-computer.js';
import {heartsArt} from './hearts-art.js';
import {heartsRulesButton} from './hearts-rules.js';
export const LOCAL_KEY='bonggoggles.hearts.local.v1';
const MAX=100000, HUMAN='human', AVATARS=['benny-beaver','marigold-marten','racket-raccoon','prairie-dawn'];
const validLevels=a=>Array.isArray(a)&&a.length===4&&a[0]===HUMAN&&a.every(x=>x===HUMAN||DIFFICULTIES.includes(x));
const seed=win=>win.crypto.getRandomValues(new Uint32Array(1))[0];
const name=i=>'Player '+(i+1);
const cardName=c=>{const [r,s]=c.split(':');return ({a:'Ace',j:'Jack',q:'Queen',k:'King'}[r]??r)+' of '+s};
const human=(r,i)=>r.levels[i]===HUMAN;
export function restoreHeartsLocal(r){
 if(!r||r.version!==1||!validLevels(r.levels)||!r.config||r.config.players!==4||![50,100,150].includes(r.config.target)||!Array.isArray(r.journal)||r.journal.length>MAX)throw Error('Invalid saved Hearts match');
 return replay(r.config,r.journal);
}
export function pendingSeat(state,levels){
 if(state.phase==='pass')return state.passes.findIndex((p,i)=>p===null&&levels[i]===HUMAN)>=0?state.passes.findIndex((p,i)=>p===null&&levels[i]===HUMAN):state.passes.findIndex(p=>p===null);
 return state.phase==='play'?state.turn:null;
}
let mounted=null,cleanup=null,sessionKey=null;
export function preserveHeartsLocal(root,win=window){return win.location.pathname.replace(/\/+$/,'')==='/games/hearts/play'&&sessionKey===new URLSearchParams(win.location.search).get('session')&&!!mounted?.isConnected&&root.contains(mounted)}
export function bindHeartsLocal(root,win=window,{enabled=false}={}){
 const host=root.querySelector('[data-hr-local]'),key=new URLSearchParams(win.location.search).get('session');
 if(host!==mounted||key!==sessionKey){cleanup?.();mounted=host;sessionKey=key;cleanup=null;if(host){if(key!==null){if(!enabled||!isSubjectID(key))host.textContent='Online Hearts is not available.';else{const net=mountHeartsNetwork(host,key,{win});cleanup=()=>net.dispose();}}else cleanup=mountHeartsLocal(host,win);}}
 const listing=root.querySelector('[data-hr-my-games]');if(enabled&&listing&&!listing.dataset.bound){listing.dataset.bound='true';void mountHeartsMyGames(listing,win);}
 const form=root.querySelector('[data-hr-room-start]');if(enabled&&form&&!form.dataset.bound){form.dataset.bound='true';form.addEventListener('submit',async e=>{e.preventDefault();const roomId=win.location.pathname.split('/').at(-1);if(!isSubjectID(roomId))return;const button=form.querySelector('button');button.disabled=true;try{const r=await createAccountSocialClient({enabled:true}).request('/v1/classic-sessions',{method:'POST',body:{roomId}}),s=r.data?.session;if(r.status!==201||r.data.onChain!==false||r.data.wager!==false||r.data.rewards!==false||s?.gameId!=='hearts'||s.roomId!==roomId||!isSubjectID(s.id))throw Error();win.location.assign('/games/hearts/play?session='+s.id);}catch{form.querySelector('[role=status]').textContent='Start not confirmed. Refresh room before retrying.';}finally{button.disabled=false;}});}
}
export function mountHeartsLocal(host,win=window){
 const doc=host.ownerDocument;
 let record=null,state=null,viewer=0,locked=false,selected=new Set(),timer=null,epoch=0,dead=false,notice='',storageError=false,lastTrick=null;
 const alive=()=>!dead&&host.isConnected;
 const cancel=()=>{epoch++;if(timer!==null)win.clearTimeout(timer);timer=null};
 const el=(tag,text,cls)=>{const e=doc.createElement(tag);if(text!=null)e.textContent=text;if(cls)e.className=cls;return e};
 const button=(text,fn,disabled=false)=>{const b=el('button',text,'hr-button');b.type='button';b.disabled=disabled;b.addEventListener('click',fn);return b};
 const save=()=>{try{win.localStorage.setItem(LOCAL_KEY,JSON.stringify(record));storageError=false}catch{storageError=true}};
 const clear=()=>{try{win.localStorage.removeItem(LOCAL_KEY)}catch{}};
 const multi=()=>record.levels.filter(x=>x===HUMAN).length>1;
 const select=(label,values,initial)=>{const s=el('select');s.setAttribute('aria-label',label);for(const v of values){const o=el('option',String(v));o.value=String(v);o.selected=v===initial;s.append(o)}return s};
 const field=(label,input)=>{const l=el('label',label+' ');l.append(input);return l};
 function start(config,levels){cancel();record={version:1,config,levels:[...levels],journal:[]};state=createMatch(config);viewer=0;locked=multi();selected.clear();lastTrick=null;notice='Match started';save();render();schedule()}
 function setup(){
  cancel();state=null;record=null;selected.clear();lastTrick=null;
  const logo=el('img',null,'hr-lobby-logo');logo.src=heartsArt('hearts-logo.png');logo.alt='Hearts';logo.width=1448;logo.height=1086;
  const panel=el('section',null,'hr-panel');panel.append(logo,el('h1','Start Hearts'),el('p','Four players · wallet-free local play · no account required'));
  const form=el('form'),target=select('Target score',[50,100,150],100);
  const seats=[1,2,3].map(i=>select('Seat '+(i+1),[HUMAN,...DIFFICULTIES],'medium'));
  form.append(field('Target score',target),...seats.map((s,i)=>field('Player '+(i+2),s)));
  const submit=el('button','Start local match','hr-button');submit.type='submit';form.append(submit);
  form.addEventListener('submit',e=>{e.preventDefault();if(!alive()||state)return;const levels=[HUMAN,...seats.map(s=>s.value)];if(!validLevels(levels))return;start({players:4,target:Number(target.value),seed:seed(win),dealer:3},levels)});
  panel.append(form,heartsRulesButton(doc));try{if(win.localStorage.getItem(LOCAL_KEY))panel.append(button('Resume saved match',resume))}catch{}
  if(notice)panel.append(el('p',notice));host.replaceChildren(panel);
 }
 function resume(){
  try{record=JSON.parse(win.localStorage.getItem(LOCAL_KEY));state=restoreHeartsLocal(record);viewer=0;locked=multi();selected.clear();lastTrick=state.completed.at(-1)??null;notice='Saved match restored';orient();render();schedule()}
  catch{clear();notice='Saved match was invalid and has been cleared.';setup()}
 }
 function orient(){
  const i=pendingSeat(state,record.levels);
  if(i!==null&&i>=0&&human(record,i)){if(viewer!==i)locked=multi();viewer=i}
  else if(multi())locked=true;
 }
 function transition(i,a){
  if(!alive()||!state||record.journal.length>=MAX)return;
  cancel();const prior=state;
  try{state=applyAction(prior,i,a);record.journal.push({seat:i,action:a});selected.clear();
   if(a.type==='next-round'){lastTrick=null;notice='Round '+state.round}
   else if(a.type==='pass')notice=name(i)+' submitted three cards';
   else {notice=name(i)+' played '+cardName(a.card);if(state.completed.length>prior.completed.length){lastTrick=state.completed.at(-1);notice=name(lastTrick.winner)+' won the trick'}}
   if(multi()&&a.type==='pass')locked=true;
   orient();save();render();schedule();
  }catch(e){notice='Action rejected: '+e.message;render();schedule()}
 }
 function schedule(){
  if(!alive()||!state)return;const i=pendingSeat(state,record.levels);
  if(i===null||i<0||human(record,i))return;
  const decision=computerDecision({view:projectForSeat(state,i),seat:i,difficulty:record.levels[i],decisionSeed:seed(win)});
  if(!decision)return;const token=epoch,revision=state.revision;
  timer=win.setTimeout(()=>{timer=null;if(!alive()||token!==epoch||state.revision!==revision)return;transition(i,decision.action)},decision.delayMs);
 }
 function picture(c,interactive=false,enabled=false,chosen=false){
  const [r,s]=c.split(':');const figure=el('figure',null,'hr-card');const img=el('img');img.src=heartsArt('card-'+s+'-'+r+'.png');img.alt=cardName(c);
  if(interactive){const b=button('',()=>{if(!state||locked||pendingSeat(state,record.levels)!==viewer)return;if(state.phase==='pass'){if(selected.has(c))selected.delete(c);else if(selected.size<3)selected.add(c);render()}else transition(viewer,{type:'play',revision:state.revision,card:c})},!enabled);b.className='hr-card-button';b.dataset.card=c;b.setAttribute('aria-label',(state.phase==='pass'?'Select ':'Play ')+cardName(c));if(state.phase==='pass')b.setAttribute('aria-pressed',String(chosen));b.append(img);figure.append(b)}else figure.append(img);
  figure.append(el('figcaption',cardName(c)));return figure;
 }
 function render(){
  if(!alive()||!state)return;
  const v=projectForSeat(state,viewer),i=pendingSeat(state,record.levels),humanTurn=i!==null&&i>=0&&human(record,i),active=['pass','play'].includes(v.phase);
  const frame=el('div',null,'hr-preview hr-local-game');frame.dataset.phase=v.phase;frame.dataset.revision=String(v.revision);frame.dataset.turn=String(i);
  const bar=el('div',null,'hr-nav');bar.append(el('strong','Round '+v.round+' · target '+v.target),button('Return to lobby',()=>{cancel();save();setup()}));const logo=el('img',null,'hr-game-logo');logo.src=heartsArt('hearts-logo.png');logo.alt='Hearts';logo.width=1448;logo.height=1086;bar.prepend(logo);bar.append(heartsRulesButton(doc));frame.append(bar);
  const status=el('p',notice+(active&&!humanTurn?' · Computer thinking…':''));status.setAttribute('role','status');frame.append(status);
  if(storageError)frame.append(el('p','Storage unavailable — match may not survive reload'));
  if(!active){
   const panel=el('section',null,'hr-panel');panel.append(el('h1',v.phase==='complete'?(v.winners.length>1?'Tie: '+v.winners.map(name).join(', '):name(v.winners[0])+' wins'):'Round complete'));
   const h=v.history.at(-1);v.scores.forEach((score,j)=>panel.append(el('p',name(j)+' · round '+h.points[j]+' · total '+score)));
   if(h.raw.includes(26))panel.append(el('p',name(h.raw.indexOf(26))+' shot the moon!'));
   panel.append(v.phase==='between-rounds'?button('Next round',()=>transition(0,{type:'next-round',revision:state.revision,seed:seed(win)})):button('Rematch',()=>start({...record.config,seed:seed(win),dealer:(record.config.dealer+1)%4},record.levels)),button('New match',()=>{clear();setup()}));frame.append(panel);host.replaceChildren(frame);return;
  }
  if(locked&&humanTurn){const panel=el('section',null,'hr-panel');panel.append(el('h1','Private handoff'),el('p','Pass the device to '+name(i)+'. No cards are visible.'),button('Reveal hand',()=>{viewer=i;locked=false;render()}));frame.append(panel);host.replaceChildren(frame);return}
  const layout=el('div',null,'hr-layout'),table=el('section',null,'hr-table');table.setAttribute('aria-label','Hearts tabletop');
  const seatView=(j,pos)=>{const section=el('section',null,'hr-seat hr-'+pos);section.setAttribute('aria-label',name(j));const avatar=el('img',null,'hr-avatar');avatar.src=heartsArt('avatar-'+AVATARS[j]+'.png');avatar.alt='';section.append(avatar,el('strong',name(j)),el('span',record.levels[j]),el('span',v.scores[j]+' points'),el('span',v.cardCounts[j]+' cards','hr-hidden'));if(j===i)section.dataset.active='true';return section};
  table.append(seatView((viewer+2)%4,'north'),seatView((viewer+1)%4,'west'));
  const trick=el('section',null,'hr-trick');trick.append(el('h2',v.phase==='pass'?'Pass '+v.direction:'Trick '+Math.min(13,v.completed.length+1)),el('p',v.broken?'Hearts broken':'Hearts not broken'));
  const cards=el('div',null,'hr-trick-cards'),shown=v.trick.length?v.trick:lastTrick?.cards??[];
  for(const x of shown){const c=picture(x.card);c.append(el('span',name(x.seat)));cards.append(c)}trick.append(cards);
  if(!v.trick.length&&lastTrick)trick.append(el('p','Previous trick: '+name(lastTrick.winner)+' won'));
  table.append(trick,seatView((viewer+3)%4,'east'));
  const south=el('section',null,'hr-south');south.append(seatView(viewer,'local'));
  const hand=el('div',null,'hr-hand');hand.setAttribute('aria-label','Your hand');
  const can=humanTurn&&i===viewer&&!locked;
  if(!locked)for(const c of [...v.hand].sort((a,b)=>DECK.indexOf(a)-DECK.indexOf(b)))hand.append(picture(c,true,can&&(v.phase==='pass'||v.legalCards.includes(c)),selected.has(c)));
  south.append(hand);
  if(can&&v.phase==='pass')south.append(el('p','Select three cards to pass '+v.direction+' ('+selected.size+'/3)'),button('Pass selected cards',()=>transition(viewer,{type:'pass',revision:state.revision,cards:[...selected]}),selected.size!==3));
  table.append(south);layout.append(table);
  const side=el('aside',null,'hr-side'),score=el('section');score.setAttribute('aria-label','Scorecard');score.append(el('h2','Scorecard'));for(let j=0;j<4;j++)score.append(el('p',name(j)+' · '+v.scores[j]+' points'));
  const chat=el('section');chat.setAttribute('aria-label','Room chat');chat.append(el('h2','Room chat'),el('p','Online room chat is not available in local play.'));
  side.append(score,chat);layout.append(side);frame.append(layout);host.replaceChildren(frame);
 }
 try{if(win.localStorage.getItem(LOCAL_KEY))resume();else setup()}catch{setup()}
 return ()=>{dead=true;cancel()};
}
