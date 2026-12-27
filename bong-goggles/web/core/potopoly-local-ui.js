import {mountDisplay} from './potopoly-display.js';
import {createWorkerPolicy} from './potopoly-worker-client.js';
import {BOARD,RULES,CARDS} from './potopoly-engine.js';
import {actingSeat,DIFFICULTIES} from './potopoly-bot.js';
import {mountBoard} from './potopoly-board.js';
import {mountJackpot} from './potopoly-currency.js';
import {createDicePresenter,createDiceSound} from './potopoly-dice.js';
import {PT_BOARD,PT_LOGO,PT_TOKENS,potopolyAsset,potopolyDeckBack,potopolyDeed} from './potopoly-art.js';
import {LOCAL_KEY,QUICK_ROUNDS,DEFAULT_SETTINGS,newEnvelope,readLocal,createLocalSession,availableActions,managementOptions,tradeOptions,netWorth,cardDescription} from './potopoly-local.js';
export const CARD_ACKNOWLEDGEMENT='manual';
// Presentation only. Legal commands come from the existing managementOptions;
// the canonical engine still validates every purchase, build and sale.
export function developmentMenu(s,seat){
 if(!s.players[seat]||s.players[seat].bankrupt)return [];
 const groups=new Map();
 for(const b of BOARD)if(b.kind==='property'){if(!groups.has(b.group))groups.set(b.group,[]);groups.get(b.group).push(b);}
 const options=managementOptions(s,seat);
 const active=actingSeat(s)===seat,phaseOK=['roll','end','debt'].includes(s.phase),trade=s.trade.from>=0;
 return [...groups].flatMap(([group,properties])=>{
  const owned=properties.filter(b=>s.assets[b.index].owner===seat);
  if(!owned.length)return [];
  const full=owned.length===properties.length,mortgaged=properties.filter(b=>s.assets[b.index].mortgaged),minimum=Math.min(...properties.map(b=>s.assets[b.index].level)),maximum=Math.max(...properties.map(b=>s.assets[b.index].level));
  const missing=properties.filter(b=>s.assets[b.index].owner!==seat).map(b=>b.name);
  const baseReason=!full?'Own the complete colour set first.':mortgaged.length?'Redeem all mortgages in this colour set.':!active?'Available on your turn.':trade?'Resolve the pending trade first.':!phaseOK?'Available before rolling or before ending your turn.':'';
  return [{group,owned:owned.length,total:properties.length,full,missing,mortgaged:mortgaged.map(b=>b.name),properties:owned.map(b=>{
   const level=s.assets[b.index].level,cost=b.development;
   const build=active&&options.some(o=>o.kind==='develop'&&o.space===b.index),sell=active&&options.some(o=>o.kind==='sell-development'&&o.space===b.index);
   const buildReason=baseReason|| (level===RULES.maxDevelopment?'Cannabis Complex already built.':s.phase==='debt'?'Settle your debt first.':level!==minimum?'Build evenly: upgrade the least-developed properties first.':s.players[seat].cash<cost?'Insufficient cash.':'');
   const sellReason=baseReason||(level===0?'No improvements to sell.':level!==maximum?'Sell evenly: reduce the most-developed properties first.':'');
   return {space:b.index,name:b.name,level,cost,sellValue:Math.floor(cost/2),build,sell,buildReason,sellReason};
  })}];
 });
}
export async function mountLocalPotopoly(root){
 const doc=root.ownerDocument,win=doc.defaultView,q=id=>root.querySelector('#'+id),make=(tag,props={},text)=>{const e=doc.createElement(tag);Object.assign(e,props);if(text!==undefined)e.textContent=text;return e;};
 const money=n=>'$'+n.toLocaleString('en-CA'),media=win.matchMedia('(prefers-reduced-motion: reduce)');
 const storage={getItem:k=>win.localStorage.getItem(k),setItem:(k,v)=>win.localStorage.setItem(k,v)};
 let stored=readLocal(storage),conflicted=false,session=null,preferences=stored.value?.preferences??{...DEFAULT_SETTINGS},paused=false,busy=false,timer=0,generation=0,cardActor=null,board,jackpot,ready=false,worker=null,thinking=false;
 const display=mountDisplay(root,low=>{if(low)finish();board?.setQuality(low);jackpot?.setQuality(low);});
 function closeWorker(){worker?.close();worker=null;root.dataset.aiWorker='idle';}
 const motion=()=>media.matches||preferences.motion==='reduce'||preferences.speed==='fast';
 const audio=createDiceSound(win),dice=createDicePresenter(q('pt-dice-canvas'),q('pt-dice-result'),{window:win,motion:()=>display.low||motion(),sound:()=>{if(preferences.sound)audio.hit();}});
 const random32=()=>win.crypto.getRandomValues(new Uint32Array(1))[0];
 const die=()=>{let n;do{n=random32();}while(n>=4294967292);return n%6+1;};
 const rollDice=()=>[die(),die()];
 for(const [id,src] of Object.entries({'pt-logo':PT_LOGO,'pt-board':PT_BOARD,'pt-karma':potopolyDeckBack('good-karma'),'pt-risk':potopolyDeckBack('high-risk'),'pt-bank':potopolyAsset('ui/play-aids/bank-cash-tray.png'),'pt-chill':potopolyAsset('markers/marker-chill-zone.png')}))q(id).src=src;
 function status(s){q('pt-status').textContent=s;}
 const options=(el,items)=>{el.replaceChildren(...items.map(([value,label])=>make('option',{value:String(value)},label)));};
 const seatLabel=(seat,i)=>seat.name+' · '+(seat.level??'Human');
 let draft=Array.from({length:6},(_,i)=>({name:'Player '+(i+1),token:i,level:i?'Medium':null}));
 function setupSeats(){
  const count=Number(q('pt-count').value),host=q('pt-setup-seats'),used=new Set();host.replaceChildren();
  for(let i=0;i<count;i++){const s=draft[i];if(used.has(s.token))s.token=PT_TOKENS.findIndex((_,j)=>!used.has(j));used.add(s.token);
   const field=make('fieldset'),legend=make('legend',{},'Player '+(i+1)),name=make('input',{maxLength:24,value:s.name}),token=make('select'),level=make('select'),image=make('img',{className:'pt-token',src:PT_TOKENS[s.token],alt:''});
   name.setAttribute('aria-label','Player '+(i+1)+' name');token.setAttribute('aria-label','Player '+(i+1)+' token');level.setAttribute('aria-label','Player '+(i+1)+' controller');
   options(token,PT_TOKENS.map((p,j)=>[j,p.split('/').at(-1).replace(/^token-|\.png$/g,'').replaceAll('-',' ')]));token.value=String(s.token);
   options(level,[['Human','Human'],...DIFFICULTIES.map(x=>[x,x])]);level.value=s.level??'Human';name.addEventListener('input',()=>s.name=name.value);
   token.addEventListener('change',()=>{const n=Number(token.value);if(draft.slice(0,count).some((x,j)=>j!==i&&x.token===n)){token.value=String(s.token);return;}s.token=n;image.src=PT_TOKENS[n];syncTokens();});
   level.addEventListener('change',()=>s.level=level.value==='Human'?null:level.value);
   const label=(text,control)=>{const l=make('label',{},text);l.append(control);return l;};field.append(legend,image,label('Name',name),label('Token',token),label('Controller',level));host.append(field);
  }
  function syncTokens(){for(const [i,field] of [...host.children].entries()){const select=field.querySelectorAll('select')[0];for(const o of select.options)o.disabled=draft.slice(0,count).some((x,j)=>i!==j&&x.token===Number(o.value));}}
  syncTokens();
 }
 q('pt-count').addEventListener('change',setupSeats);setupSeats();
 function syncSettings(){q('pt-sound').checked=preferences.sound;q('pt-motion').value=preferences.motion;q('pt-speed').value=preferences.speed;}
 syncSettings();
 function finish(){dice.finish();board?.finish();jackpot?.finish();}
 function stop(){win.clearTimeout(timer);timer=0;}
 function waitUntil(done,ms,token){return new Promise(resolve=>{const start=Date.now();function poll(){if(token!==generation||done()||Date.now()-start>=ms){resolve();return;}win.setTimeout(poll,25);}poll();});}
 function resumeButton(){q('pt-resume').disabled=!ready||!stored.value;q('pt-start').disabled=!ready;q('pt-save-note').textContent=stored.error|| (stored.value?'Saved '+stored.value.mode+' match · '+stored.value.state.seq+' commands'+(stored.value.result?' · completed':''):'No saved match.');}
 function statText(stats){return stats.completed+' completed · '+stats.classic+' Classic · '+stats.quick+' Quick Hit · '+stats.commands+' commands · '+stats.humanWins+' human wins · '+stats.computerWins+' computer wins';}
 function renderStats(){q('pt-stats').textContent=statText(session?.value.stats??stored.value?.stats??{completed:0,classic:0,quick:0,commands:0,humanWins:0,computerWins:0});}
 function button(label,kind,fields={}){const b=make('button',{type:'button'},label);b.dataset.kind=kind;b.addEventListener('click',()=>act(kind,fields));return b;}
 function render(){
  renderStats();if(!session)return;
  const e=session.value,s=e.state,actor=actingSeat(s),human=!e.result&&!e.reveal&&actor>=0&&e.seats[actor].level===null&&!busy&&!paused;
  root.dataset.seq=String(s.seq);root.dataset.phase=e.result?'complete':s.phase;root.dataset.actor=String(actor);root.dataset.mode=e.mode;
  q('pt-round').textContent=e.mode+' · completed circuits: '+e.rounds+(e.mode==='Quick Hit'?' / '+QUICK_ROUNDS:'');
  q('pt-save-note').textContent=session.saved?'Saved in this browser · command '+s.seq:'Browser storage unavailable; this match is not safely saved.';
  q('pt-players').replaceChildren(...e.seats.map((seat,i)=>{const p=s.players[i],el=make('section',{className:'pt-player'});el.dataset.color=String(i);el.dataset.seat=String(i);const head=make('div',{className:'pt-player-head'});head.append(make('img',{className:'pt-token',src:PT_TOKENS[seat.token],alt:''}),make('strong',{},seatLabel(seat,i)));el.append(head,make('p',{},money(p.cash)+' cash · '+money(netWorth(s,i))+' net worth'),make('p',{},p.bankrupt?'Bankrupt':BOARD[p.position].name+(p.locked?' · Lockup':'')),make('p',{},i===actor&&!e.result?'Acting now':''));return el;}));
  const label=actor>=0?e.seats[actor].name:'Match';
  q('pt-current').textContent=e.result?'Match complete':label+' · '+s.phase+(s.phase==='debt'?' · debt '+money(s.debt.amount):s.phase==='auction'?' · '+BOARD[s.auction.space].name+' · high bid '+money(s.auction.bid):s.trade.from>=0?' · trade response':'');
  q('pt-pause').textContent=paused?'Continue':'Pause';q('pt-pause').disabled=!!e.result||conflicted;q('pt-step').disabled=busy||paused||conflicted||!!e.result||!!e.reveal||actor<0||e.seats[actor].level===null;
  const actions=q('pt-actions');actions.replaceChildren();q('pt-management').replaceChildren();q('pt-bid-tools').hidden=true;q('pt-trade-tools').hidden=true;q('pt-trade-summary').textContent='';
  if(e.result){if(!thinking)closeWorker();if(!busy&&!e.reveal&&!conflicted)showVictory(e);return;}
  if(s.trade.from>=0){const t=s.trade,describe=(cash,spaces,cards)=>[money(cash),...spaces.map(k=>BOARD[k].name),...cards.map(k=>CARDS[k-1].title)].join(' + ');q('pt-trade-summary').textContent=e.seats[t.from].name+' offers '+describe(t.giveCash,t.give,t.giveCards)+' for '+describe(t.takeCash,t.take,t.takeCards)+' from '+e.seats[t.to].name;}
  for(const x of availableActions(s)){if(x.kind==='bid'){q('pt-bid-tools').hidden=false;const b=q('pt-bid');b.min=String(x.amount);b.max=String(s.players[actor].cash);b.value=String(x.amount);b.disabled=!human;q('pt-bid-submit').disabled=!human;continue;}const b=button(x.label,x.kind,x);b.disabled=!human;actions.append(b);}
  renderDevelopment(e,actor,human);
  for(const x of managementOptions(s,actor)){if(['develop','sell-development'].includes(x.kind))continue;const b=button(x.label,x.kind,{space:x.space});b.disabled=!human;q('pt-management').append(b);}
  if(human&&['roll','end','debt'].includes(s.phase)&&s.trade.from<0){q('pt-trade-tools').hidden=false;const others=e.seats.map((x,i)=>[i,x.name]).filter(([i])=>i!==actor&&!s.players[i].bankrupt);const current=q('pt-other').value;options(q('pt-other'),others);if(others.some(([i])=>String(i)===current))q('pt-other').value=current;tradeFields();}
  if(!busy&&!paused&&!e.reveal&&!e.result&&e.seats[actor].level!==null&&preferences.speed!=='step')schedule();
 }
 function renderDevelopment(e,actor,human){
  const host=q('pt-management'),s=e.state,panel=make('section',{id:'pt-development',className:'pt-development'}),heading=make('h4',{},'Build Grow Rooms & Cannabis Complexes');
  panel.setAttribute('aria-labelledby','pt-development-title');heading.id='pt-development-title';panel.append(heading,make('p',{className:'pt-development-help'},'Own a complete colour set, then build evenly across its properties. Three Grow Rooms upgrade to one Cannabis Complex.'));
  const seats=e.seats.flatMap((seat,i)=>seat.level===null&&!s.players[i].bankrupt?[i]:[]);
  const visible=seats.includes(actor)?[actor]:seats;
  let groups=0;
  const groupColors={'brown':'#b98960','light-blue':'#83d5f7','pink':'#e58abc','orange':'#ffac58','red':'#e87570','yellow':'#eedc70','green':'#80ca7e','dark-blue':'#7c9cef'};
  const groupTitle=g=>g.split('-').map(x=>x[0].toUpperCase()+x.slice(1)).join(' ');
  for(const seat of visible){
   const models=developmentMenu(s,seat);
   if(!models.length)continue;
   if(visible.length>1||seat!==actor)panel.append(make('p',{className:'pt-development-owner'},e.seats[seat].name+' · '+money(s.players[seat].cash)));
   for(const g of models){groups++;const block=make('section',{className:'pt-development-group'});block.dataset.group=g.group;block.dataset.seat=String(seat);block.dataset.complete=String(g.full);block.style.setProperty('--pt-group-color',groupColors[g.group]||'#b5b68d');
    const title=make('h5',{},groupTitle(g.group)+' · '+g.owned+'/'+g.total+(g.full?' · Complete set':''));block.append(title);
    if(!g.full)block.append(make('p',{className:'pt-development-reason'},'Missing: '+g.missing.join(', ')));
    else if(g.mortgaged.length)block.append(make('p',{className:'pt-development-reason'},'Redeem: '+g.mortgaged.join(', ')));
    for(const p of g.properties){
     const row=make('div',{className:'pt-development-property'});row.dataset.space=String(p.space);row.dataset.level=String(p.level);
     const level=p.level===RULES.maxDevelopment?'Cannabis Complex':p.level===0?'No Grow Rooms':p.level+' Grow Room'+(p.level===1?'':'s');
     row.append(make('strong',{},p.name),make('span',{className:'pt-development-level'},level));
     const controls=make('div',{className:'pt-development-controls'});
     const buildLabel=p.level===RULES.maxDevelopment?'Cannabis Complex built':p.level===RULES.maxDevelopment-1?'Upgrade to Cannabis Complex — '+money(p.cost):'Build Grow Room '+(p.level+1)+' — '+money(p.cost);
     const b=button(buildLabel,'develop',{space:p.space});b.dataset.space=String(p.space);b.disabled=!(human&&seat===actor&&p.build&&!conflicted);b.setAttribute('aria-label',buildLabel+' at '+p.name);
     const sellLabel='Sell '+(p.level===RULES.maxDevelopment?'Cannabis Complex upgrade':'Grow Room')+' — '+money(p.sellValue);
     controls.append(b);
     if(p.level>0){const sale=button(sellLabel,'sell-development',{space:p.space});sale.dataset.space=String(p.space);sale.disabled=!(human&&seat===actor&&p.sell&&!conflicted);sale.setAttribute('aria-label',sellLabel+' at '+p.name);controls.append(sale);if(sale.disabled&&p.sellReason)sale.title=p.sellReason;}
     row.append(controls);
     if(b.disabled){const why=p.buildReason|| (conflicted?'Reload the saved match.':e.reveal?'Acknowledge the card first.':paused?'Resume play first.':busy?'Wait for the current action to finish.':'Available on your turn.');row.append(make('p',{className:'pt-development-reason'},why));b.title=why;}
     block.append(row);
    }
    panel.append(block);
   }
  }
  if(!groups)panel.append(make('p',{className:'pt-development-reason'},'No colour-set properties owned yet. Buy properties to unlock development.'));
  host.append(panel);
 }
 function tradeFields(){
  if(!session)return;const s=session.value.state,i=actingSeat(s),other=Number(q('pt-other').value);
  options(q('pt-give'),tradeOptions(s,i).map(k=>[k,BOARD[k].name]));options(q('pt-take'),tradeOptions(s,other).map(k=>[k,BOARD[k].name]));
  options(q('pt-give-cards'),[5,22].filter((_,j)=>s.releaseOwners[j]===i).map(k=>[k,CARDS[k-1].title]));
  options(q('pt-take-cards'),[5,22].filter((_,j)=>s.releaseOwners[j]===other).map(k=>[k,CARDS[k-1].title]));
  q('pt-give-cash').max=String(s.players[i].cash);q('pt-take-cash').max=String(s.players[other].cash);q('pt-give-cash').value='0';q('pt-take-cash').value='0';
 }
 q('pt-other').addEventListener('change',tradeFields);const selected=id=>[...q(id).selectedOptions].map(x=>Number(x.value));
 q('pt-offer').addEventListener('click',()=>act('offer-trade',{other:Number(q('pt-other').value),give:selected('pt-give'),take:selected('pt-take'),giveCards:selected('pt-give-cards'),takeCards:selected('pt-take-cards'),giveCash:Number(q('pt-give-cash').value),takeCash:Number(q('pt-take-cash').value)}));
 q('pt-bid-submit').addEventListener('click',()=>act('bid',{amount:Number(q('pt-bid').value)}));
 function showVictory(e){const d=q('pt-victory');q('pt-victory-title').textContent=e.result.winners.map(i=>e.seats[i].name).join(' & ')+' win'+(e.result.winners.length===1?'s':'')+'!';q('pt-victory-reason').textContent=e.result.reason==='last-solvent'?'Last solvent player.':'Quick Hit: highest net worth after 20 circuits.';q('pt-final-scores').replaceChildren(...e.seats.map((s,i)=>make('li',{},s.name+' · '+money(e.result.worth[i])+(e.result.winners.includes(i)?' · Winner':''))));if(!d.open&&!q('pt-card-dialog').open)d.showModal();}
 function showCard(id,actor=cardActor??session?.value.state.turn){
  if(conflicted||!session||session.value.reveal!==id)return;
  // The committed reveal is a durable gameplay gate. Neither speed, timers,
  // Escape nor tab visibility may clear it. Only explicit OK acknowledges it.
  stop();cardActor=actor;
  const e=session.value,c=CARDS[id-1],d=q('pt-card-dialog'),art=q('pt-card-art'),button=q('pt-card-continue'),computer=e.seats[actor]?.level!=null;
  q('pt-card-title').textContent=c.title;art.src=potopolyAsset(c.asset);art.alt=c.title;q('pt-card-effect').textContent=cardDescription(id);
  button.textContent='OK';button.disabled=false;d.dataset.controller=computer?'computer':'human';d.dataset.cardId=String(id);d.dataset.acknowledgement=CARD_ACKNOWLEDGEMENT;
  if(!d.open){d.showModal();button.focus();}
 }
 function acknowledge(){
  if(!session||conflicted||busy||!session.value.reveal||!q('pt-card-dialog').open)return;
  cardActor=null;session.acknowledge();q('pt-card-dialog').close();render();
 }
 q('pt-card-continue').addEventListener('click',acknowledge);
 q('pt-card-dialog').addEventListener('cancel',e=>e.preventDefault());
 function ensureBoardVisible(){const viewport=root.querySelector('.pt-board-viewport'),rect=viewport.getBoundingClientRect();if(rect.top<0||rect.bottom>win.innerHeight)viewport.scrollIntoView({block:'center',inline:'nearest',behavior:'instant'});}
 async function present(x){
  const token=generation;try{
   if(!motion()&&x.before.players[x.command.actor].position!==x.state.players[x.command.actor].position)ensureBoardVisible();
   if(x.command.kind==='roll'){dice.play(x.state,random32());await waitUntil(()=>!dice.rolling,2500,token);if(token!==generation)return;dice.finish();}
   if(token!==generation)return;
   board.present(x.before,x.command,x.state);await waitUntil(()=>q('pt-token-canvas').dataset.moving!=='true',5500,token);if(token!==generation)return;board.finish();
   if(token!==generation)return;
   const paid=x.state.ledger.slice(x.before.ledger.length).filter(e=>e.amount>0);
   if(paid.length&&!motion()){
    ensureBoardVisible();
    if(paid.some(e=>e.reason==='high-risk'))status(session.value.seats[x.command.actor].name+' · High Risk · '+money(paid.filter(e=>e.reason==='high-risk').reduce((n,e)=>n+e.amount,0))+' to Chill Zone jackpot');
   }
   jackpot.update(x.state);await waitUntil(()=>q('pt-cash-canvas').dataset.animating!=='true',2600,token);if(token!==generation)return;jackpot.finish();
  }catch(err){if(token!==generation)return;board.restore(x.state,session.value.seats);jackpot.restore(x.state);status('Committed match saved; presentation recovered: '+String(err.message).slice(0,100));}
  if(token!==generation)return;busy=false;if(x.reveal&&!conflicted){showCard(x.reveal,x.command.actor);}render();
 }
 function act(kind,fields){if(!session||busy||paused||conflicted)return;stop();try{const x=session.human(kind,fields);busy=true;status(session.value.seats[x.command.actor].name+' · '+kind.replaceAll('-',' '));render();void present(x);}catch(e){status('Action rejected: '+e.message);render();}}
 async function computer(){
  if(!session||busy||paused||conflicted||session.value.result||session.value.reveal)return;stop();const token=generation,current=session;
  try{const observation=current.computerObservation();busy=true;thinking=true;root.dataset.aiWorker='pending';render();
   worker??=createWorkerPolicy(win);const intent=await worker.decide(observation.view,observation.level);
   if(token!==generation||current!==session)return;thinking=false;root.dataset.aiWorker='ready';
   if(paused||conflicted){busy=false;closeWorker();render();return;}
   const x=current.computerFromIntent(observation,intent);status(current.value.seats[x.command.actor].name+' · '+x.command.kind.replaceAll('-',' '));render();void present(x);
  }catch(e){if(token!==generation||current!==session)return;thinking=false;busy=false;closeWorker();if(!paused&&!conflicted){paused=true;status('Computer stopped: '+e.message);}render();}
 }
 function schedule(){if(!timer)timer=win.setTimeout(()=>{timer=0;computer();},preferences.speed==='fast'?0:250);}
 q('pt-step').addEventListener('click',computer);
 q('pt-pause').addEventListener('click',()=>{if(conflicted)return;paused=!paused;stop();if(paused){if(thinking)closeWorker();finish();}render();if(!paused&&session.value.reveal)showCard(session.value.reveal);});
 function activate(e){stop();cardActor=null;generation++;closeWorker();thinking=false;busy=false;paused=false;conflicted=false;session=createLocalSession(e,{rollDice,storage});preferences=session.value.preferences;syncSettings();session.save();stored={value:session.value,error:null};q('pt-setup').hidden=true;q('pt-game').hidden=false;finish();dice.restore(e.state);board.restore(e.state,e.seats);jackpot.restore(e.state);status('Local '+e.mode+' match — no account or wallet required.');if(e.reveal)showCard(e.reveal);render();}
 q('pt-start').addEventListener('click',()=>{if(!ready)return;try{if(stored.value&&!stored.value.result&&!win.confirm('Replace the saved match?'))return;const config={mode:q('pt-mode').value,seats:draft.slice(0,Number(q('pt-count').value)).map((s,i)=>({...s,name:s.name.trim()||'Player '+(i+1)}))};activate(newEnvelope(config,{seed:random32()||1,matchId:'local-'+win.crypto.randomUUID(),priorStats:stored.value?.stats,preferences}));}catch(e){status('Cannot start: '+e.message);}});
 q('pt-resume').addEventListener('click',()=>{if(stored.value)activate(stored.value);});
 function back(){stop();cardActor=null;generation++;closeWorker();thinking=false;finish();if(q('pt-card-dialog').open)q('pt-card-dialog').close();if(q('pt-victory').open)q('pt-victory').close();if(conflicted){stored=readLocal(storage);}else if(session){stored={value:session.value,error:session.saved?null:'Browser storage unavailable.'};}session=null;busy=false;q('pt-game').hidden=true;q('pt-setup').hidden=false;resumeButton();renderStats();status('Start or resume a local match.');}
 q('pt-back').addEventListener('click',back);q('pt-victory-close').addEventListener('click',back);q('pt-victory').addEventListener('cancel',e=>{e.preventDefault();back();});
 function changeSettings(){preferences={sound:q('pt-sound').checked,motion:q('pt-motion').value,speed:q('pt-speed').value};if(preferences.sound)audio.enable();stop();if(motion())finish();if(session&&!conflicted){session.setPreferences(preferences);render();if(session.value.reveal)showCard(session.value.reveal);}else if(!session&&stored.value){stored.value={...stored.value,preferences};try{storage.setItem(LOCAL_KEY,JSON.stringify(stored.value));}catch{stored.error='Browser storage unavailable.';}resumeButton();}}
 for(const id of ['pt-sound','pt-motion','pt-speed'])q(id).addEventListener('change',changeSettings);
 media.addEventListener('change',()=>{if(motion())finish();});doc.addEventListener('visibilitychange',()=>{if(doc.hidden){stop();paused=true;if(thinking)closeWorker();finish();if(session)render();}else if(session?.value.reveal&&!conflicted){showCard(session.value.reveal);}});win.addEventListener('pagehide',()=>{stop();generation++;closeWorker();thinking=false;busy=false;paused=true;finish();audio.close();});win.addEventListener('pageshow',e=>{if(e.persisted&&session)render();});
 win.addEventListener('storage',e=>{if(e.key===LOCAL_KEY&&session){conflicted=true;paused=true;stop();if(thinking)closeWorker();finish();if(q('pt-card-dialog').open)q('pt-card-dialog').close();if(q('pt-victory').open)q('pt-victory').close();render();status('Another tab updated the save. Return to setup and reload before continuing.');q('pt-pause').disabled=true;q('pt-step').disabled=true;}});
 q('pt-property-select').addEventListener('change',()=>{const b=BOARD[Number(q('pt-property-select').value)];if(b?.id){q('pt-deed').src=potopolyDeed(b.id);q('pt-deed').alt=b.name+' deed';}});
 const rules=q('pt-rule-dialog');q('pt-rules').addEventListener('click',()=>rules.showModal());q('pt-close').addEventListener('click',()=>rules.close());q('pt-print').addEventListener('click',()=>win.print());if(win.location.hash==='#rules')rules.showModal();
 q('pt-fullscreen').addEventListener('click',async()=>{try{if(doc.fullscreenElement===root)await doc.exitFullscreen();else if(root.classList.contains('pt-expanded'))root.classList.remove('pt-expanded');else if(root.requestFullscreen)await root.requestFullscreen();else root.classList.add('pt-expanded');}catch{root.classList.toggle('pt-expanded');}});
 doc.addEventListener('fullscreenchange',()=>q('pt-fullscreen').setAttribute('aria-pressed',String(doc.fullscreenElement===root)));
 try{[board,jackpot]=await Promise.all([mountBoard({canvas:q('pt-token-canvas'),seatList:q('pt-board-seats'),propertySelect:q('pt-property-select'),propertyInfo:q('pt-property-info'),status:q('pt-board-result'),window:win,motion,low:display.low}),mountJackpot({canvas:q('pt-cash-canvas'),flightCanvas:q('pt-flight-canvas'),total:q('pt-cash-total'),inventory:q('pt-cash-inventory'),status:q('pt-cash-status'),window:win,motion,low:display.low})]);q('pt-property-select').dispatchEvent(new win.Event('change'));ready=true;resumeButton();renderStats();status('Ready — choose a local match.');}catch(e){status('Cannot load approved game artwork: '+e.message);}
 return {get ready(){return ready;}};
}
