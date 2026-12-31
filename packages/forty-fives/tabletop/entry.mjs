import * as E from '../engine.mjs';
import {profile} from '../profile.mjs';
import {difficulties} from '../bot.mjs';
import {FF_ART,ffAsset,ffCard,ffArtworkSelection} from './art.mjs';
import {createTable} from './controller.mjs';
import {readSave,writeSave,clearSave,SAVE_KEY} from './persistence.mjs';
const el=id=>document.getElementById(id),form=el('settings'),field=name=>form.elements.namedItem(name);
const symbols={C:'♣',D:'♦',H:'♥',S:'♠'},suitNames={C:'clubs',D:'diamonds',H:'hearts',S:'spades'};
const defaults={seats:4,difficulty:'standard',preset:'atlantic',finish:'hand-threshold',packets:'3,2',back:FF_ART.backs[0].id,table:FF_ART.tables[0].id,avatar:0,frame:0,highlight:true,robbing:true,renege:true,voluntaryTrump:true,aceHigh:false,doubleSweep:false,remember:false};
const key='bonggoggles:45s:preferences:v1';
let session=null,preferences=null,latest=null,discard=null;
function node(tag,cls='',value=''){const e=document.createElement(tag);if(cls)e.className=cls;if(value)e.textContent=value;return e;}
function img(src,alt=''){const i=node('img');i.src=src;i.alt=alt;i.draggable=false;return i;}
function option(name,values){for(const [value,label] of values){const o=node('option','',label);o.value=value;field(name).append(o);}}
function pretty(s){return s.replace(/-/g,' ').replace(/^./,c=>c.toUpperCase());}
const wide=window.matchMedia('(min-width: 1050px) and (min-height: 650px)');
const referenceIds=['info-panel','rank-panel','chat-panel','trick-panel'];
function syncReferencePanels(){for(const id of referenceIds)el(id).open=wide.matches;}
syncReferencePanels();wide.addEventListener('change',syncReferencePanels);
for(const id of referenceIds)el(id).addEventListener('toggle',()=>{if(wide.matches&&!el(id).open)el(id).open=true;});
const cardLabel=c=>c.slice(0,-1)+symbols[c.at(-1)];
const cardImage=c=>img(ffCard(suitNames[c.at(-1)],c.slice(0,-1)),cardLabel(c));
const seatName=i=>i===0?'You':'Computer '+i;
const sideName=(i,teams)=>teams.filter(x=>x===i).length>1?'Team '+(i+1):seatName(teams.indexOf(i));
const randomSeed=()=>crypto.getRandomValues(new Uint32Array(1))[0];
option('seats',profile.configurations.map(x=>[x.seats,String(x.seats)]));
option('difficulty',difficulties.map(x=>[x,pretty(x)]));
option('preset',Object.keys(profile.presets).map(x=>[x,pretty(x)]));
option('finish',profile.options.finish.map(x=>[x,pretty(x)]));
function choices(name,title,items){
 const group=node('fieldset'),legend=node('legend','',title),grid=node('div','choices');group.append(legend,grid);
 for(const {id,label,path} of items){
  const l=node('label','choice'),input=node('input');input.type='radio';input.name=name;input.value=id;
  l.append(img(ffAsset(path)),node('span','',label),input);grid.append(l);
 }el('art-choices').append(group);
}
choices('back','Card back',FF_ART.backs);choices('table','Table colour',FF_ART.tables);
choices('avatar','Avatar',FF_ART.avatars.map((path,id)=>({path,id,label:'Avatar '+(id+1)})));
choices('frame','Avatar frame',FF_ART.frames.map((path,id)=>({path,id,label:pretty(path.split('/').at(-1).replace(/^avatar-frame-\d+-|\.png$/g,''))})));
function read(){
 const p={};
 for(const [k,v] of Object.entries(defaults))p[k]=typeof v==='boolean'?field(k).checked:typeof v==='number'?Number(field(k).value):field(k).value;
 return p;
}
function write(p){
 for(const [k,v] of Object.entries(defaults)){
  const f=field(k);if(typeof v==='boolean')f.checked=typeof p[k]==='boolean'?p[k]:v;
  else{f.value=String(p[k]??v);if(!f.value)f.value=String(v);}
 }
 updateSetup();
}
function updateSetup(){
 const seats=Number(field('seats').value),teams=E.seating(seats),sides=new Set(teams).size;
 el('teams-note').textContent=sides===2&&seats>2?'Two partnerships of '+(seats/2):seats+' individual players';
 for(const o of field('preset').options)o.disabled=sides!==2&&['historic-majority','net-difference'].includes(o.value);
 if(field('preset').selectedOptions[0]?.disabled)field('preset').value='atlantic';
 const plain=field('preset').value==='plain-tricks';
 field('finish').querySelector('[value=immediate]').disabled=!plain||field('doubleSweep').checked;
 if(field('finish').selectedOptions[0]?.disabled)field('finish').value='hand-threshold';
}
let saved={};try{saved=JSON.parse(localStorage.getItem(key)||'{}')||{};}catch{}
write({...defaults,...saved});
form.addEventListener('change',updateSetup);
el('brand').src=ffAsset(FF_ART.logo);
function portrait(i){
 const p=node('div','portrait'),a=i===0?preferences.avatar:(preferences.avatar+i)%FF_ART.avatars.length;
 p.append(img(ffAsset(FF_ART.avatars[a])),img(ffAsset(FF_ART.frames[preferences.frame])));return p;
}
function seat(v,i){
 const s=node('div','seat'+(v.active===i&&['human','bot'].includes(v.stage)?' active':''));s.dataset.seat=i;
 s.append(portrait(i),node('strong','',seatName(i)),node('span','',sideName(v.teams[i],v.teams)+(v.dealer===i?' • Dealer':'')));
 if(i!==0){const backs=node('div','backs');backs.setAttribute('aria-label',v.counts[i]+' concealed cards');for(let j=0;j<v.counts[i];j++){const b=img(ffAsset(FF_ART.backs.find(x=>x.id===preferences.back).path),'Card back');b.style.setProperty('--i',j);backs.append(b);}s.append(backs);}
 if(v.active===i&&['human','bot'].includes(v.stage))s.setAttribute('aria-current','true');
 return s;
}
function ranking(trump,aceHigh){
 const wrap=node('div');
 for(const s of [trump,...Object.keys(symbols).filter(x=>x!==trump)]){
  wrap.append(node('strong','',pretty(suitNames[s])+(s===trump?' • Trump':' • Plain')));
  const row=node('div','ranking');for(const c of E.rankOrder(s,trump,aceHigh))row.append(node('span',['D','H'].includes(c.at(-1))?'red':'',cardLabel(c)));wrap.append(row);
 }return wrap;
}
function summaryContent(s,teams){
 const wrap=node('div'),list=node('ul','summary-list');
 s.scores.forEach((v,i)=>list.append(node('li','',sideName(i,teams)+': '+s.counts[i]+' tricks · '+s.credits[i]+' points credited'+(s.awards[i]!==s.credits[i]?' ('+s.awards[i]+' awarded; exact-score overshoot forfeited)':'')+' · total '+v)));
 wrap.append(list);if(s.bonus)wrap.append(node('p','', 'Highest trump '+cardLabel(s.bonus.card)+' — '+sideName(s.bonus.side,teams)+' receives the bonus.'));else if(latest?.options.scoring==='trick-bonus')wrap.append(node('p','','No highest-trump bonus awarded.'));
 if(s.winners.length)wrap.append(node('strong','',s.winners.map(i=>sideName(i,teams)).join(' & ')+' win'+(s.winners.length===1?'s':'')+' the match.'));
 return wrap;
}
let chatEvent='',chatHand=0,chatLines=0;
function chatLine(who,message,system=false){
 const log=el('chat-log'),nearBottom=log.scrollHeight-log.scrollTop-log.clientHeight<35;
 const line=node('p','chat-line'+(system?' system':''));line.append(node('strong','',who+': '),document.createTextNode(message));log.append(line);
 while(log.children.length>80)log.firstElementChild.remove();
 if(nearBottom||who==='You')log.scrollTop=log.scrollHeight;
}
function resetChat(){el('chat-log').replaceChildren();chatEvent='';chatHand=0;chatLines=0;chatLine('Table','Welcome to Forty-Fives. Local chat stays on this device.',true);}
function sendChat(message){
 const value=message.trim().slice(0,160);if(!value||!latest)return;
 chatLine('You',value);
 const responses=/good luck/i.test(value)?['Good luck to everyone!','Let’s play.']:/nice trick|well played|good game/i.test(value)?['Thanks!','Well played.']:['Ready for the next trick.','Let’s see who takes this one.'];
 const opponent=1+chatLines%Math.max(1,latest.seatCount-1);chatLine('Computer '+opponent,responses[chatLines++%responses.length]);
}
el('chat-form').addEventListener('submit',e=>{e.preventDefault();const input=el('chat-input');sendChat(input.value);input.value='';});
for(const b of document.querySelectorAll('[data-chat]'))b.addEventListener('click',()=>sendChat(b.dataset.chat));
function updateInfo(v){
 const data=[['Mode','Local / computer'],['Players',String(v.seatCount)],['Difficulty',pretty(preferences.difficulty)],['Rules',pretty(preferences.preset)],['Hand',String(v.handNo)],['Tricks',v.tricks+' / 5'],['Dealer',seatName(v.dealer)],['Trump',v.trump?symbols[v.trump]+' '+pretty(suitNames[v.trump]):'Dealing'],['Turn',v.stage==='human'?'You':v.stage==='bot'?seatName(v.active):pretty(v.stage)],['Target','45 points']];
 el('game-info').replaceChildren(...data.flatMap(([k,value])=>[node('dt','',k),node('dd','',value)]));
 if(chatHand!==v.handNo){chatHand=v.handNo;chatEvent='';chatLine('Table','Hand '+v.handNo+(v.trump?' · '+pretty(suitNames[v.trump])+' are trump.':'.'),true);}
 if(['hold','hand-summary','game-summary','finished'].includes(v.stage)){const signature=v.handNo+':'+v.tricks+':'+v.stage;if(signature!==chatEvent){chatEvent=signature;chatLine('Table',v.announcement,true);}}
}
function render(v){
 latest=v;updateInfo(v);const rob=v.stage==='human'&&v.legal.some(a=>a.type==='rob');
 if(!rob)discard=null;
 el('stage').dataset.stage=v.stage;el('stage').dataset.table=preferences.table;
 el('score').replaceChildren(...v.scores.map((score,i)=>node('span','',sideName(i,v.teams)+': '+score+' / 45')));
 const opponents=el('opponents');opponents.style.setProperty('--cols',Math.min(v.seatCount-1,5));opponents.replaceChildren(...Array.from({length:v.seatCount-1},(_,i)=>seat(v,i+1)));
 el('human-seat').replaceChildren(seat(v,0));
 const trump=el('trump');trump.replaceChildren();
 if(v.trump){trump.append(cardImage(v.turned),node('strong','', 'Revealed • Trump '+symbols[v.trump]+' '+pretty(suitNames[v.trump])+' • Hand '+v.handNo+' • '+v.tricks+'/5 tricks'));el('rank-content').replaceChildren(ranking(v.trump,v.options.aceHigh));}
 if(!v.trump)el('rank-content').replaceChildren(node('p','','Rank order appears when trump is revealed.'));
 const tc=el('trick-content');tc.replaceChildren();
 if(!v.completedTricks.length)tc.append(node('p','','No completed tricks this hand.'));
 else{const list=node('ol','trick-records');for(const t of v.completedTricks){const li=node('li');li.append(node('strong','',seatName(t.winner)+' wins'),node('p','',t.plays.map(p=>seatName(p.seat)+' '+cardLabel(p.card)).join(' · ')));list.append(li);}tc.append(list);}
 el('trick').replaceChildren(...v.trick.map(p=>{const d=node('div','played');d.dataset.playSeat=p.seat;d.append(cardImage(p.card),node('span','',seatName(p.seat)));return d;}));
 el('announcement').textContent=v.announcement;
 const hand=el('hand'),focus=document.activeElement?.dataset?.card;
 hand.replaceChildren(...v.own.map((c,i)=>{
  const legal=v.legal.some(a=>a.card===c),b=node('button','card'+(legal&&preferences.highlight?' legal':'')+(discard===c?' selected':''));b.type='button';b.dataset.card=c;b.style.setProperty('--i',i);b.disabled=!legal||v.paused;b.setAttribute('aria-label',(rob?'Select discard ':'Play ')+cardLabel(c)+(legal?'':' (not available)'));if(rob)b.setAttribute('aria-pressed',String(discard===c));b.append(cardImage(c));
  b.addEventListener('click',()=>{if(rob){discard=c;render(latest);}else session.human('play',c);});return b;
 }));
 if(focus)hand.querySelector('[data-card="'+focus+'"]:enabled')?.focus({preventScroll:true});
 el('rob').hidden=!rob;el('confirm-rob').disabled=!discard;el('discard-label').textContent=discard?'Selected discard: '+cardLabel(discard):'No card selected.';
 const reneging=v.stage==='human'&&!rob&&v.trick.length>0&&E.effectiveSuit(v.trick[0].card,v.trump)===v.trump&&v.own.some(c=>E.effectiveSuit(c,v.trump)===v.trump)&&v.legal.some(a=>a.card&&E.effectiveSuit(a.card,v.trump)!==v.trump);
 el('assistance').textContent=reneging?'Traditional reneging is available: all your held trumps are protected and outrank the led trump. You may discard a plain card.':v.stage==='human'&&!rob?'Choose a legal card from your hand.':'';
 const panel=el('summary');panel.hidden=!['hand-summary','game-summary','finished'].includes(v.stage);panel.replaceChildren();
 if(!panel.hidden){panel.append(node('h2','',v.stage==='hand-summary'?'Hand '+v.handNo+' complete':'Match complete'),summaryContent(v.summary,v.teams));
  const b=node('button','primary',v.stage==='hand-summary'?'Next hand':v.stage==='game-summary'?'Acknowledge result':'Rematch');b.id='summary-action';b.addEventListener('click',()=>{if(v.stage==='finished')start(preferences);else session.acknowledge();});panel.append(b);}
}
function start(p,restored=null){
 try{
  const art=ffArtworkSelection(p);preferences={...p,...art};
  const options={finish:p.finish,dealPackets:p.packets.split(',').map(Number),robbing:p.robbing,renege:p.renege,voluntaryTrump:p.voluntaryTrump,aceHigh:p.aceHigh,doubleSweep:p.doubleSweep};
  const config={seed:randomSeed(),seats:p.seats,preset:p.preset,options};E.optionsFor(p.seats,options,p.preset);
  if(p.remember)try{localStorage.setItem(key,JSON.stringify(preferences));}catch{}else try{localStorage.removeItem(key);}catch{}
  session?.dispose();discard=null;resetChat();el('setup').hidden=true;el('game').hidden=false;document.body.classList.add('in-game');el('setup-error').textContent='';el('game-error').textContent='';
  session=createTable({config,difficulty:restored?.difficulty??p.difficulty,botSeed:restored?.botSeed??randomSeed(),restored,notify:render,checkpoint:v=>{try{writeSave(localStorage,{...v,preferences});}catch(e){el('game-error').textContent='Match could not be saved: '+e.message;}}});session.start();
 }catch(e){el('setup-error').textContent=e.message;el('game-error').textContent=e.message;}
}
form.addEventListener('submit',e=>{e.preventDefault();start(read());});
el('confirm-rob').addEventListener('click',()=>{if(discard)session.human('rob',discard);});
el('decline-rob').addEventListener('click',()=>session.human('decline'));
el('setup-return').addEventListener('click',()=>{if(!['finished','game-summary'].includes(latest?.stage)&&!confirm('End this match and return to setup?'))return;session?.dispose();session=null;latest=null;try{clearSave(localStorage);}catch(e){el('setup-error').textContent=e.message;}el('game').hidden=true;el('setup').hidden=false;document.body.classList.remove('in-game');write(preferences??defaults);});
function openDialog(dialog){session?.pause();dialog.showModal();}
for(const id of ['rules','history'])el(id).addEventListener('close',()=>session?.resume());
el('info-rules').addEventListener('click',()=>el('rules-open').click());
el('rules-open').addEventListener('click',()=>{
 const p=latest?latest.options:E.optionsFor(Number(field('seats').value),{finish:field('finish').value,doubleSweep:field('doubleSweep').checked,robbing:field('robbing').checked,renege:field('renege').checked,voluntaryTrump:field('voluntaryTrump').checked,aceHigh:field('aceHigh').checked,dealPackets:field('packets').value.split(',').map(Number)},field('preset').value);
 const content=el('rules-content');content.replaceChildren(node('p','','Forty-Fives uses a standard 52-card deck. Each player receives five cards; the next card establishes trump. The player clockwise after the dealer leads; each trick winner leads next. The Ace of Hearts is always an effective trump, even when hearts are not trump.'));
 content.append(node('p','','Robbing is '+(p.robbing?'enabled: the natural trump ace holder, or dealer when that ace is revealed, may exchange exactly one held card before the opening lead.':'disabled.')+' On a plain lead, follow effective suit if held'+(p.voluntaryTrump?' or voluntarily trump.':'.')+' When void, any card is legal. On a trump lead follow trump if held. '+(p.renege?'You may discard off-suit if every held trump is 5-trump, J-trump or AH and each outranks the led trump.':'Reneging is disabled.')+' Highest trump wins; otherwise highest led-suit card wins.'));
 const scoring={'trick-bonus':'Five per trick plus five to the side winning the trick containing the highest trump actually played. No played trump means no bonus.',tricks:'Five per trick.',majority:'Three or four tricks earn five; a sweep earns ten.',difference:'Positive net trick advantage times five.'}[p.scoring];
 content.append(node('p','',scoring+(p.doubleSweep?' A sweep doubles the entire award.':'')),node('p','',p.finish==='exact'?'Exactly 45 wins. Overshooting forfeits that side’s entire hand award.':p.finish==='immediate'?'Five points are credited each trick; the first side reaching 45 wins immediately.':'At hand end, the highest side reaching at least 45 wins; tied leaders co-win.'));
 if(latest?.trump)content.append(ranking(latest.trump,p.aceHigh));else for(const t of Object.keys(symbols)){content.append(node('h3','','If '+pretty(suitNames[t])+' are trump'),ranking(t,p.aceHigh));}
 openDialog(el('rules'));
});
el('history-open').addEventListener('click',()=>{const content=el('history-content');content.replaceChildren();if(!latest.history.length)content.append(node('p','','No completed hands yet.'));for(const s of latest.history){content.append(node('h3','','Hand '+s.hand),summaryContent(s,latest.teams));}openDialog(el('history'));});
window.addEventListener('pagehide',()=>session?.dispose());
window.addEventListener('pageshow',e=>{if(e.persisted)location.reload();});
window.addEventListener('storage',e=>{if(e.key===SAVE_KEY&&session){session.dispose();el('game-error').textContent='This match was changed in another tab. Reload to recover the latest save.';}});
try{
 const restored=readSave(localStorage);
 if(restored){
  const p={...defaults,...restored.preferences,seats:restored.state.config.seats,preset:restored.state.config.preset,difficulty:restored.difficulty,...restored.state.config.options,packets:restored.state.config.options.dealPackets.join(',')};
  write(p);start(p,restored);
 }
}catch(e){
 const error=el('setup-error');error.textContent='Saved match could not be recovered: '+e.message+'. Your save is retained.';
 const discardButton=node('button','','Discard invalid save');discardButton.type='button';discardButton.addEventListener('click',()=>{try{clearSave(localStorage);error.textContent='';discardButton.remove();form.querySelector('[type=submit]').disabled=false;}catch(err){error.textContent=err.message;}});error.after(discardButton);form.querySelector('[type=submit]').disabled=true;
}
