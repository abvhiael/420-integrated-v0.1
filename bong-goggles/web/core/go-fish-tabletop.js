import {goFishAsset,goFishCard,GF_RANKS,GF_SUITS} from './go-fish-art.js';
const avatars=['blaze','casey','sloth','sparky'];
function el(tag,cls,text){const n=document.createElement(tag);if(cls)n.className=cls;if(text!=null)n.textContent=text;return n;}
function art(name,alt,cls){const img=el('img',cls);img.alt=alt;img.src=goFishAsset(name);img.decoding='async';img.addEventListener('error',()=>{const fallback=el('span','gf-fallback',alt||'Artwork unavailable');fallback.setAttribute('role','img');fallback.setAttribute('aria-label',alt||'Artwork unavailable');img.replaceWith(fallback);},{once:true});return img;}
function card(c){return art(goFishCard(c.suit,c.rank).split('/').pop(),c.rank+' of '+c.suit,'gf-card');}
function button(label,action,disabled=false){const b=el('button','gf-button',label);b.type='button';b.disabled=disabled;if(action)b.addEventListener('click',action);return b;}
export function renderGoFishTabletop(root,state,actions={}){
 if(!Array.isArray(state.players)||state.players.length<2||state.players.length>4)throw new RangeError('Go Fish requires two to four players');
 const table=el('section','gf-shell');table.setAttribute('aria-label','Go Fish tabletop');
 const play=el('div','gf-play'),header=el('header','gf-header');const title=el('h1','gf-brand-title');title.append(art('go-fish-logo.png','Go Fish','gf-table-logo'));header.append(title,el('p','gf-banner',state.banner||'The Pond'));play.append(header);
 const board=el('div','gf-board gf-count-'+state.players.length);
 const local=state.players.findIndex(p=>p.id===state.localPlayerId);if(local<0)throw new Error('Local seat missing');
 const players=[...state.players.slice(local),...state.players.slice(0,local)];
 const seats=['south',...(players.length===2?['north']:players.length===3?['west','east']:['west','north','east'])];
 players.forEach((p,i)=>{
 const seat=el('section','gf-seat gf-'+seats[i]);seat.setAttribute('aria-label',p.name);
 const info=el('div','gf-player');info.append(art('avatar-'+(avatars.includes(p.avatar)?p.avatar:avatars[i])+'.png','', 'gf-avatar'),el('strong','',p.name),art('status-'+(state.turnPlayerId===p.id?'gold':p.connected===false?'red':'green')+'.png',state.turnPlayerId===p.id?'Current turn':p.connected===false?'Disconnected':'Connected','gf-status'));seat.append(info);
 const books=el('div','gf-books');books.append(art('award-leaf-laurel.png','','gf-book-icon'),el('span','',String(p.books?.length??0)+' books'));for(const rank of p.books??[]){if(GF_RANKS.includes(rank))books.append(el('span','gf-book',rank));}seat.append(books);
 const hand=el('div','gf-hand');hand.setAttribute('aria-label',i===0?'Your hand':p.cardCount+' hidden cards');
 if(i===0){for(const c of p.hand??[]){const b=button('',()=>actions.selectCard?.(c),!actions.selectCard);b.className='gf-card-button';b.setAttribute('aria-label','Select '+c.rank+' of '+c.suit);b.append(card(c));hand.append(b);}}
 else{const count=Math.max(0,Math.min(52,Number(p.cardCount)||0));for(let n=0;n<Math.min(count,7);n++)hand.append(art('card-back.png','','gf-card'));hand.append(el('span','gf-count',String(count)));}
 seat.append(hand);if(i!==0)seat.append(button('Ask '+p.name,()=>actions.selectPlayer?.(p.id),!actions.selectPlayer));board.append(seat);
 });
 const pond=el('section','gf-pond');pond.append(el('h2','','The Pond'),art('card-back-fan.png','Draw pile','gf-pond-art'),el('span','',String(state.pondCount)+' cards'),button('Go Fish',actions.draw,!actions.draw));board.append(pond);play.append(board);
 const controls=el('footer','gf-controls');controls.append(button('Ask for rank',actions.ask,!actions.ask),button('Cancel',actions.cancel,!actions.cancel),button('Sound',actions.sound,!actions.sound));play.append(controls);
 const chat=el('aside','gf-chat');chat.setAttribute('aria-label','Room chat');const heading=el('h2','','Room chat');heading.prepend(art('icon-chat.png','','gf-status'));chat.append(heading);const log=el('div','gf-chat-log');log.setAttribute('role','log');for(const m of state.messages??[]){log.append(el('p','',m.author+': '+m.text));}chat.append(log);const form=el('form','gf-chat-form'),input=el('input');input.placeholder='Message room';input.maxLength=500;input.disabled=!actions.sendMessage;input.setAttribute('aria-label','Room message');const send=el('button','gf-button','Send');send.disabled=!actions.sendMessage;form.append(input,send);form.addEventListener('submit',e=>{e.preventDefault();const value=input.value.trim();if(value&&actions.sendMessage){actions.sendMessage(value);input.value='';}});chat.append(form);table.append(play,chat);root.replaceChildren(table);return table;
}
