import {mountBoard} from './potopoly-board.js';
import {initialBoardPreview,stageBoardPreview} from './potopoly-board-preview.js';
import {mountJackpot} from './potopoly-currency.js';
import {PREVIEW_CASH_KEY,initialCashPreview,previewCashCommand} from './potopoly-currency-preview.js';
import {createDicePresenter,createDiceSound} from './potopoly-dice.js';
import {newGame,applyCommand} from './potopoly-engine.js';
import {PT_BOARD,PT_LOGO,PT_TOKENS,potopolyAsset,potopolyDeckBack} from './potopoly-art.js';
// This presentation-only shell owns no match, account, money, network or rules state.
export const previewActions=Object.freeze([['roll-dice','Roll dice'],['buy-property','Buy property'],['pay-rent','Pay rent'],['draw-good-karma','Draw Good Karma'],['draw-high-risk','Draw High Risk'],['trade','Trade'],['mortgage','Mortgage'],['unmortgage','Unmortgage'],['collect-money','Collect money'],['end-turn','End turn']]);
export function createPreviewSeats(count=4){
 if(!Number.isInteger(count)||count<2||count>6)throw RangeError('Preview seat count must be 2–6');
 return Array.from({length:count},(_,i)=>({name:'Player '+(i+1),token:i}));
}
const tokenName=i=>PT_TOKENS[i].split('/').at(-1).replace(/^token-|\.png$/g,'').replaceAll('-',' ');
export function mountPotopoly(root){
 const q=id=>root.querySelector('#'+id),doc=root.ownerDocument;
 for(const [id,src] of Object.entries({'pt-logo':PT_LOGO,'pt-board':PT_BOARD,'pt-karma':potopolyDeckBack('good-karma'),'pt-risk':potopolyDeckBack('high-risk'),'pt-bank':potopolyAsset('ui/play-aids/bank-cash-tray.png'),'pt-chill':potopolyAsset('markers/marker-chill-zone.png')}))q(id).src=src;
 const all=createPreviewSeats(6),count=q('pt-count'),host=q('pt-players');
 const make=(tag,props={},text)=>{const el=doc.createElement(tag);Object.assign(el,props);if(text!==undefined)el.textContent=text;return el;};
 const selects=[];let boardPresenter;const activeChoices=()=>all.slice(0,Number(count.value)).map(x=>({...x}));
 function syncTokens(){
  const active=all.slice(0,Number(count.value));
  for(const [i,s] of selects.entries())for(const opt of s.options)opt.disabled=active.some((x,j)=>j!==i&&x.token===Number(opt.value));
 }
 function renderSeats(){
  host.replaceChildren();selects.length=0;const active=all.slice(0,Number(count.value)),used=new Set();
  for(const [i,s] of active.entries()){if(used.has(s.token))s.token=PT_TOKENS.findIndex((_,j)=>!used.has(j));used.add(s.token);}
  active.forEach((s,i)=>{
   const panel=make('section',{className:'pt-player'});panel.dataset.seat=String(i+1);panel.dataset.color=String(i);panel.setAttribute('aria-label','Preview player '+(i+1));
   const head=make('div',{className:'pt-player-head'}),img=make('img',{className:'pt-token',src:PT_TOKENS[s.token],alt:''}),name=make('strong',{},s.name||'Player '+(i+1));head.append(img,name);
   const nameLabel=make('label',{},'Preview name'),input=make('input',{type:'text',maxLength:24,value:s.name,autocomplete:'off'});input.setAttribute('aria-label','Player '+(i+1)+' name');nameLabel.append(input);
   input.addEventListener('input',()=>{s.name=input.value.slice(0,24);name.textContent=s.name||'Player '+(i+1);boardPresenter?.choose(activeChoices());const opt=q('pt-board-seat').options[i];if(opt)opt.textContent='P'+(i+1)+' · '+(s.name||'Player '+(i+1));});
   const tokenLabel=make('label',{},'Token'),select=make('select');select.setAttribute('aria-label','Player '+(i+1)+' token');
   PT_TOKENS.forEach((_,j)=>select.append(make('option',{value:String(j)},tokenName(j))));
   select.value=String(s.token);selects.push(select);tokenLabel.append(select);
   select.addEventListener('change',()=>{const n=Number(select.value);if(!Number.isInteger(n)||!PT_TOKENS[n]||active.some((x,j)=>j!==i&&x.token===n)){select.value=String(s.token);return;}s.token=n;img.src=PT_TOKENS[n];syncTokens();boardPresenter?.choose(activeChoices());});
   const stats=make('dl');for(const [label,value] of [['Cash','—'],['Turn','Inactive']])stats.append(make('dt',{},label),make('dd',{},value));
   panel.append(head,nameLabel,tokenLabel,stats);host.append(panel);
  });syncTokens();
 }
 count.addEventListener('change',()=>{if(!['2','3','4','5','6'].includes(count.value))count.value='4';renderSeats();if(boardPresenter)resetBoard();});renderSeats();
 for(const [id,label] of previewActions){const button=make('button',{type:'button',disabled:true});button.dataset.gameAction=id;button.append(make('img',{src:potopolyAsset('ui/buttons/button-'+id+'.png'),alt:''}),make('span',{},label));q('pt-actions').append(button);}
 // Separate visual demonstration: no active match, account or economy is created.
 const win=doc.defaultView,media=win.matchMedia('(prefers-reduced-motion: reduce)'),audio=createDiceSound(win);
 let audible=false,serial=0;const soundButton=q('pt-dice-sound'),demo=q('pt-dice-demo');
 const presenter=createDicePresenter(q('pt-dice-canvas'),q('pt-dice-result'),{window:win,motion:()=>media.matches,sound:()=>{if(audible)audio.hit();}});
 const random32=()=>win.crypto.getRandomValues(new Uint32Array(1))[0];
 const fairDie=()=>{let n;do{n=random32();}while(n>=4294967292);return n%6+1;};
 demo.addEventListener('click',()=>{const initial=newGame(2,random32(),'dice-preview-'+(++serial));const committed=applyCommand(initial,{kind:'roll',actor:0,matchId:initial.matchId,seq:initial.seq,d1:fairDie(),d2:fairDie()});presenter.play(committed,random32());});
 soundButton.addEventListener('click',()=>{audible=!audible&&audio.enable();soundButton.setAttribute('aria-pressed',String(audible));soundButton.textContent='Dice sound: '+(audible?'on':'off');});
 media.addEventListener('change',()=>{if(media.matches)presenter.finish();});doc.addEventListener('visibilitychange',()=>{if(doc.hidden)presenter.finish();});
 win.addEventListener('pagehide',()=>{presenter.finish();audio.close();audible=false;soundButton.setAttribute('aria-pressed','false');soundButton.textContent='Dice sound: off';});
 // PT-07: only committed sandbox snapshots feed the reusable jackpot presentation.
 const cashReady=mountJackpot({canvas:q('pt-cash-canvas'),total:q('pt-cash-total'),inventory:q('pt-cash-inventory'),status:q('pt-cash-status'),window:win,motion:()=>media.matches}).then(jackpot=>{
  let state=initialCashPreview();try{const saved=win.sessionStorage.getItem(PREVIEW_CASH_KEY);if(saved){const restored=JSON.parse(saved);if(restored.matchId==='cash-preview')state=jackpot.restore(restored)&&jackpot.snapshot;}}catch{state=initialCashPreview();}
  jackpot.restore(state);
  const persist=()=>{try{win.sessionStorage.setItem(PREVIEW_CASH_KEY,JSON.stringify(jackpot.snapshot));}catch{}};
  for(const [id,kind] of [['pt-cash-pay','payment'],['pt-cash-collect','collection']]){const b=q(id);b.disabled=false;b.addEventListener('click',()=>{try{const next=previewCashCommand(jackpot.snapshot,kind);jackpot.update(next);persist();}catch{q('pt-cash-status').textContent='Preview unavailable; reset to continue.';}});}
  const reset=q('pt-cash-reset');reset.disabled=false;reset.addEventListener('click',()=>{jackpot.restore(initialCashPreview());persist();});
  media.addEventListener('change',()=>{if(media.matches)jackpot.finish();});doc.addEventListener('visibilitychange',()=>{if(doc.hidden)jackpot.finish();});win.addEventListener('pagehide',()=>jackpot.finish());
  return jackpot;
 }).catch(()=>{q('pt-cash-status').textContent='Currency artwork unavailable; preview disabled.';return null;});
 // PT-08: independent local board demonstration; live controls remain gated.
 function resetBoard(){const active=activeChoices(),seat=q('pt-board-seat');seat.replaceChildren(...active.map((s,i)=>make('option',{value:String(i)},'P'+(i+1)+' · '+s.name)));boardPresenter.restore(initialBoardPreview(active.length),active);}
 const boardReady=mountBoard({canvas:q('pt-token-canvas'),seatList:q('pt-board-seats'),propertySelect:q('pt-property-select'),propertyInfo:q('pt-property-info'),status:q('pt-board-result'),window:win,motion:()=>media.matches}).then(p=>{
  boardPresenter=p;resetBoard();q('pt-board-demo').disabled=false;q('pt-board-reset').disabled=false;
  q('pt-board-reset').addEventListener('click',resetBoard);
  q('pt-board-demo').addEventListener('click',()=>{try{const {previous,command,committed}=stageBoardPreview(p.snapshot,Number(q('pt-board-seat').value),q('pt-board-kind').value);p.restore(previous,activeChoices());p.present(previous,command,committed);if(command.space!==undefined)q('pt-property-select').value=String(command.space);else if(committed.players[command.actor].position&&committed.assets[committed.players[command.actor].position].owner>=0)q('pt-property-select').value=String(committed.players[command.actor].position);q('pt-property-select').dispatchEvent(new win.Event('change'));}catch{q('pt-board-result').textContent='Preview unavailable; reset to continue.';}});
  media.addEventListener('change',()=>{if(media.matches)p.finish();});doc.addEventListener('visibilitychange',()=>{if(doc.hidden)p.finish();});win.addEventListener('pagehide',()=>p.finish());return p;
 }).catch(()=>{q('pt-board-result').textContent='Board artwork unavailable; preview disabled.';return null;});
 const dialog=q('pt-rule-dialog'),rules=q('pt-rules'),full=q('pt-fullscreen');
 const openRules=()=>{if(!dialog.open)dialog.showModal();};
 rules.addEventListener('click',openRules);q('pt-close').addEventListener('click',()=>dialog.close());dialog.addEventListener('close',()=>rules.focus());q('pt-print').addEventListener('click',()=>doc.defaultView.print());
 if(doc.defaultView.location.hash==='#rules')openRules();
 function syncFull(){const active=doc.fullscreenElement===root||root.classList.contains('pt-expanded');full.setAttribute('aria-pressed',String(active));full.textContent=active?'Exit full screen':'Full screen';}
 full.addEventListener('click',async()=>{try{if(doc.fullscreenElement===root)await doc.exitFullscreen();else if(root.classList.contains('pt-expanded'))root.classList.remove('pt-expanded');else if(root.requestFullscreen)await root.requestFullscreen();else root.classList.add('pt-expanded');}catch{root.classList.toggle('pt-expanded');}syncFull();});
 doc.addEventListener('fullscreenchange',syncFull);doc.addEventListener('keydown',e=>{if(e.key==='Escape'&&root.classList.contains('pt-expanded')&&!dialog.open){root.classList.remove('pt-expanded');syncFull();}});
 return {previewOnly:true,cashReady,boardReady};
}
if(typeof document!=='undefined'){const root=document.querySelector('#pt-shell');if(root)mountPotopoly(root);}
