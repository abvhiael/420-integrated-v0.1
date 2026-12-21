import {escapeHtml as esc} from './design-system.js';
export const GO_SIZE=19,GO_COORDS='ABCDEFGHJKLMNOPQRST';
export const GO_ART='/assets/games/go/';
export const GO_GEOMETRY=Object.freeze({size:1024,first:71,step:49});
export function goPoint(i){
 if(!Number.isInteger(i)||i<0||i>=361)throw RangeError('Go intersection');
 const x=i%19,y=Math.floor(i/19);
 return {x:GO_GEOMETRY.first+x*GO_GEOMETRY.step,y:GO_GEOMETRY.first+y*GO_GEOMETRY.step,label:GO_COORDS[x]+(19-y)};
}
export function renderGoTabletop(){
 const points=Array.from({length:361},(_,i)=>{const p=goPoint(i);return '<button type="button" class="go-point" data-go-point="'+i+'" tabindex="'+(i===180?0:-1)+'" aria-label="'+p.label+', empty"></button>';}).join('');
 const seat=(color)=>'<section class="go-seat" aria-label="'+color+' player"><img src="'+GO_ART+'stone-'+color.toLowerCase()+'.png" alt=""><div><strong>'+color+'</strong><p>Captured: <span data-go-captured="'+color+'">0</span></p><p>Clock: <span data-go-clock="'+color+'">Untimed</span></p></div></section>';
 return '<section class="go-tabletop" data-go-tabletop data-game-screen="table"><header class="go-header"><a href="/games" data-route="games">All Games</a><a href="/games/go" data-route="classic-game">Overview</a><img src="'+GO_ART+'go-logo.png" alt="BongGoggles Go"><a href="/games/go/rules" data-route="classic-game">Rules</a><a href="/games/go/play" aria-current="page">Game table</a><span>Interactive visual preview · no live match</span></header><div class="go-layout"><aside class="go-players" aria-label="Player information">'+seat('Black')+'<p class="go-turn" role="status" data-go-turn>Black to place</p>'+seat('White')+'<dl><dt>Board</dt><dd>19 × 19</dd><dt>Komi</dt><dd data-go-komi>6.5 (preview)</dd><dt>Move</dt><dd data-go-move>0</dd></dl></aside><section class="go-center" aria-label="Go board and controls"><div class="go-board" role="group" aria-label="19 by 19 Go board. Use arrow keys to navigate, Enter to select."><img class="go-board-art" src="'+GO_ART+'board-19x19.png" alt=""><div class="go-points">'+points+'</div></div><div class="go-actions" aria-label="Table controls">'+['Pass','Resign','Score','Review','Options'].map(s=>'<button type="button" data-go-action="'+s.toLowerCase()+'">'+s+'</button>').join('')+'</div><p data-go-feedback aria-live="polite" class="go-feedback">Select any empty intersection to preview placement. Rules enforcement arrives in GO-3.</p></section><aside class="go-chat" aria-label="Room chat"><h2>Room chat</h2><p>Go Lounge</p><div class="go-chat-log"><p>Room chat connects when multiplayer is released.</p></div><label>Message the room<input disabled placeholder="Chat unavailable in preview"></label></aside></div><dialog class="go-dialog" data-go-dialog><h2 data-go-dialog-title></h2><div data-go-dialog-body></div><button type="button" data-go-close>Close</button></dialog></section>';
}
// Presentation adapter: no game authority is inferred from the board projection.
export function bindGoTabletop(root,{onAction=null,initialView=null}={}){
 const host=root.querySelector('[data-go-tabletop]');if(!host||host.dataset.bound)return;
 host.dataset.bound='true';
 const buttons=[...host.querySelectorAll('[data-go-point]')],dialog=host.querySelector('[data-go-dialog]');
 let state=initialView??{stones:Array(361).fill(null),turn:'Black',captures:{Black:0,White:0},move:0,last:null,legal:null,clocks:{Black:'Untimed',White:'Untimed'},komi:'6.5 (preview)'};
 let selected=180,review=null,history=[state],reviewIndex=0,ended=false;
 const scoring=host.ownerDocument.createElement('section');scoring.className='go-scoring-summary';scoring.hidden=true;host.querySelector('.go-center').append(scoring);
 const update=(next)=>{const previous=state;state=next;buttons.forEach((b,i)=>{const color=state.stones[i];b.dataset.stone=color??'';b.dataset.legal=String(!color&&(state.legal==null||state.legal.includes(i))&&!ended);b.dataset.last=String(state.last===i);const kind=state.territory?.[i]??0;b.dataset.territory=String(kind);b.dataset.mark=state.dead?.includes(i)?'dead':state.seki?.includes(i)||kind===3||kind===4?'seki':'';b.setAttribute('aria-label',goPoint(i).label+', '+(color??'empty'));if(color!==previous.stones[i]){b.classList.remove('go-capture','go-placement');if(!color){b.classList.add('go-capture');}else{b.classList.add('go-placement');}}});
 scoring.hidden=!state.territory;if(state.territory){const count=n=>state.territory.filter(x=>x===n).length;const prisoners=[state.captures.Black,state.captures.White];for(const i of state.removed??[]){if(state.stones[i]==='White')prisoners[0]++;if(state.stones[i]==='Black')prisoners[1]++}scoring.textContent=(state.phase==='finished'?'Final score: ':'Provisional score: ')+'Black '+state.scores[0]/2+' / White '+state.scores[1]/2+' · Territory Black '+count(5)+' / White '+count(6)+' · Prisoners Black '+prisoners[0]+' / White '+prisoners[1]+' · Komi '+state.komi+' · Neutral '+count(7)+' · Seki eyes '+(count(8)+count(9))+' · Black '+(state.accepted?.[0]?'accepted':'pending')+' / White '+(state.accepted?.[1]?'accepted':'pending')+' · Blue = Black territory; ivory = White territory; amber = neutral/seki'}
 host.querySelector('[data-go-turn]').textContent=state.phase?state.status:ended?'Preview ended':state.turn+' to place';
 host.querySelector('[data-go-move]').textContent=state.move;host.querySelector('[data-go-komi]').textContent=state.komi;
 for(const color of ['Black','White']){host.querySelector('[data-go-captured="'+color+'"]').textContent=state.captures[color];host.querySelector('[data-go-clock="'+color+'"]').textContent=state.clocks[color];}};
 const feedback=s=>host.querySelector('[data-go-feedback]').textContent=s;
 const select=(i,focus=true)=>{buttons[selected].tabIndex=-1;selected=i;buttons[i].tabIndex=0;buttons.forEach((b,j)=>b.dataset.selected=String(j===i));if(focus)buttons[i].focus({preventScroll:true});};
 const emit=(action)=>{if(onAction){onAction(action);return true;}return false;};
 const record=next=>{history.push(next);update(next);};
 const place=i=>{select(i);if(onAction&&state.phase==='scoring'&&state.stones[i]&&state.humanCanAct){emit({type:'dead',index:i});return;}if(ended||review!==null||state.stones[i]||state.legal&&!state.legal.includes(i)){feedback('Intersection unavailable.');return;}if(emit({type:'place',index:i}))return;const stones=state.stones.slice();stones[i]=state.turn;record({...state,stones,turn:state.turn==='Black'?'White':'Black',move:state.move+1,last:i});feedback('Preview placement at '+goPoint(i).label+'. No rules outcome is calculated.');};
 buttons.forEach((b,i)=>{b.addEventListener('animationend',()=>b.classList.remove('go-capture','go-placement'));b.addEventListener('click',()=>place(i));b.addEventListener('focus',()=>select(i,false));b.addEventListener('keydown',e=>{const x=i%19,y=Math.floor(i/19);const next={ArrowLeft:x?i-1:i,ArrowRight:x<18?i+1:i,ArrowUp:y?i-19:i,ArrowDown:y<18?i+19:i,Home:y*19,End:y*19+18}[e.key];if(next!==undefined){e.preventDefault();select(next);}});});
 const open=(title,body)=>{host.querySelector('[data-go-dialog-title]').textContent=title;host.querySelector('[data-go-dialog-body]').replaceChildren(body);dialog.showModal();};
 const para=text=>{const p=document.createElement('p');p.textContent=text;return p;};
 const restoreReview=()=>{if(review!==null){const live=review;review=null;update(live);}};
 host.querySelector('[data-go-close]').addEventListener('click',()=>{restoreReview();dialog.close();});
 dialog.addEventListener('cancel',restoreReview);
 dialog.addEventListener('close',restoreReview);
 host.querySelectorAll('[data-go-action]').forEach(b=>b.addEventListener('click',()=>{const type=b.dataset.goAction;
 if(emit({type}))return;
 if(type==='pass'&&!ended){record({...state,turn:state.turn==='Black'?'White':'Black',move:state.move+1,last:null});feedback('Preview pass.');}
 if(type==='resign'&&!ended){const wrap=document.createElement('div');wrap.append(para('End this visual preview?'));const confirm=document.createElement('button');confirm.textContent='Confirm resignation';confirm.onclick=()=>{ended=true;update(state);dialog.close();feedback('Preview ended. No match result recorded.');};wrap.append(confirm);open('Resign',wrap);}
 if(type==='score')open('Score',para('Scoring and territory adjudication are not available until the rules engine is qualified. Captures shown are projection values only.'));
 if(type==='review'){review=state;reviewIndex=history.length-1;const wrap=document.createElement('div'),label=para('Move '+reviewIndex);for(const [name,delta] of [['Previous',-1],['Next',1]]){const btn=document.createElement('button');btn.textContent=name;btn.onclick=()=>{reviewIndex=Math.max(0,Math.min(history.length-1,reviewIndex+delta));update(history[reviewIndex]);label.textContent='Move '+reviewIndex;};wrap.append(btn);}wrap.append(label);open('Review preview moves',wrap);}
 if(type==='options'){const wrap=document.createElement('div'),label=document.createElement('label'),input=document.createElement('input');input.type='checkbox';input.checked=host.classList.contains('go-reduced');input.onchange=()=>host.classList.toggle('go-reduced',input.checked);label.append(input,' Reduce motion');const reset=document.createElement('button');reset.textContent='Reset preview';reset.onclick=()=>{ended=false;history=[history[0]];update(history[0]);dialog.close();feedback('Preview reset.');};wrap.append(label,reset);open('Options',wrap);}
 }));
 update(state);select(180,false);return {update};
}
