import {DECK,SUITS,legalCards} from './crazy-eights-engine.js';
import {CE_AVATARS,ceArtUrl} from './crazy-eights-art.js';
import {escapeHtml} from './design-system.js';
const image=(name,cls,alt='')=>'<img class="'+cls+'" src="'+ceArtUrl(name)+'" alt="'+escapeHtml(alt)+'" draggable="false">';
const symbols={hearts:'♥',diamonds:'♦',clubs:'♣',spades:'♠'};
export function renderCrazyEightsCard(card){
 if(!DECK.includes(card))throw Error('Invalid card identity');
 const [rank,suit]=card.split(':');
 const corner='<span class="ce-corner">'+rank+'<span>'+symbols[suit]+'</span></span>';
 return '<span class="ce-card" data-card="'+card+'" data-suit="'+suit+'" aria-label="'+rank+' of '+suit+'">'+corner+image('suits/suit-'+suit+'.png','ce-pip')+corner+'</span>';
}
export function crazyEightsView(state,seat){
 return {direction:state.direction??1,pendingDraw:state.pendingDraw??0,announcement:state.announcement??'',hand:[...state.hands[seat]],handCounts:state.hands.map(h=>h.length),turn:state.turn,seat,topDiscard:state.discard.at(-1),activeSuit:state.activeSuit,stockCount:state.stock.length,recyclable:state.discard.length>1,phase:state.phase,outcome:state.outcome,legal:legalCards(state,seat)};
}
export function renderCrazyEightsTable({hand,handCounts,turn,seat,topDiscard,activeSuit,stockCount,recyclable,phase,outcome,legal=[],players=[],local=false,online=false,direction=1,pendingDraw=0,announcement=''}){
 const canAct=turn===seat&&phase==='play';
 const button=(label,action,disabled=false,extra='')=>'<button type="button" data-ce-action="'+action+'" '+extra+(disabled?' disabled':'')+'>'+label+'</button>';
 const people=handCounts.map((count,i)=>'<article class="ce-player" data-active="'+(turn===i)+'">'+image(CE_AVATARS.includes(players[i]?.avatar)?players[i].avatar:CE_AVATARS[i],'ce-avatar')+'<div><strong>'+escapeHtml(players[i]?.name??'Player '+(i+1))+'</strong><span>'+count+' cards</span></div></article>').join('');
 const status=phase==='handoff'?'Pass the device to Player '+(turn+1):phase==='preview'?'Tabletop preview — gameplay not released':phase==='complete'?(outcome?.type==='win'?'Player '+(outcome.seat+1)+' wins':'Round drawn'):phase==='choose-suit'?'Player '+(turn+1)+' — choose a suit':'Player '+(turn+1)+' to play';
 return '<section class="ce-game"><header class="ce-top">'+image('logos/crazy-eights-wordmark-primary.png','ce-logo','BongGoggles Crazy Eights')+'<p role="status">'+status+' · '+(direction===-1?'↺ Counterclockwise':'↻ Clockwise')+'</p><p class="ce-announcement" aria-live="polite">'+escapeHtml(announcement)+'</p></header><div class="ce-layout"><section class="ce-stage" aria-label="Crazy Eights tabletop"><div class="ce-players">'+people+'</div><div class="ce-piles"><div class="ce-pile">'+image('table/draw-stack.png','ce-tray')+image('cards/card-back.png','ce-back')+'<span>Draw pile · '+stockCount+'</span></div><div class="ce-pile">'+image('table/discard-tray.png','ce-tray')+renderCrazyEightsCard(topDiscard)+'<span>Discard pile</span></div><div class="ce-active">'+image('ui/badge-active-suit.png','ce-badge')+'<span>Active suit: '+(activeSuit?symbols[activeSuit]+' '+activeSuit:'Choose suit')+'</span></div></div><div class="ce-suits" aria-label="Choose suit">'+SUITS.map(s=>button(image('suits/suit-'+s+'.png','ce-suit-icon',s),'choose-suit',phase!=='choose-suit'||turn!==seat,'data-suit="'+s+'" aria-label="Choose '+s+'"')).join('')+'</div><div class="ce-hand" aria-label="Your hand">'+(phase==='handoff'?button('Reveal my hand','reveal'):hand.map(c=>button(renderCrazyEightsCard(c),'play',!canAct||!legal.includes(c),'data-card="'+c+'"')).join(''))+'</div><div class="ce-controls">'+button(pendingDraw?'Draw '+pendingDraw+' cards':'Draw','draw',!canAct||(!pendingDraw&&(legal.length>0||(!stockCount&&!recyclable))))+button('Pass','pass',!canAct||pendingDraw>0||legal.length>0||stockCount>0||recyclable)+button('Rematch','rematch',phase!=='complete')+'</div></section><aside class="ce-chat" aria-label="Room chat">'+(online?'':'<h3>Room chat</h3>')+'<div data-ce-room-chat></div><p>'+(online?'Authenticated room participants only.':local?'Local game — no online chat or account required.':'Room chat connects when multiplayer is available.')+'</p></aside></div></section>';
}
// Stable mounted shell; replace only view-dependent regions, never navigate.
export function mountCrazyEightsTable(root,{view,submit}){
 if(typeof submit!=='function')throw Error('Action adapter required');
 let current=view,busy=false,disposed=false;
 function paint(){
  const template=root.ownerDocument.createElement('template');template.innerHTML=renderCrazyEightsTable(current);
  const shell=root.querySelector('.ce-game');
  if(!shell){root.replaceChildren(template.content);return;}
  for(const selector of ['.ce-top [role=status]','.ce-announcement','.ce-players','.ce-piles','.ce-suits','.ce-hand','.ce-controls']){
   const target=shell.querySelector(selector),next=template.content.querySelector(selector);
   target.replaceChildren(...next.childNodes);
  }
  if(current.phase==='handoff')shell.querySelector('[data-ce-action=reveal]')?.focus();
 }
 async function click(e){
  const b=e.target.closest('[data-ce-action]');
  if(!b||!root.contains(b)||b.disabled||busy||disposed)return;
  busy=true;const a={type:b.dataset.ceAction};
  if(a.type==='play')a.card=b.dataset.card;
  if(a.type==='choose-suit')a.suit=b.dataset.suit;
  try{const next=submit(a);if(next&&typeof next.then==='function'){const resolved=await next;if(!disposed&&resolved)current=resolved;}else if(!disposed&&next)current=next;}
  catch{if(!disposed){paint();root.querySelector('[role=status]').textContent='Action rejected. Try again.';busy=false;return;}}
  finally{busy=false;}
  if(!disposed)paint();
 }
 root.addEventListener('click',click);paint();
 return {update(view){current=view;if(!disposed)paint();},dispose(){disposed=true;root.removeEventListener('click',click);root.replaceChildren();}};
}
