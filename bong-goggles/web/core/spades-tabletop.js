import {validateHandReview,settlementPreview} from './spades-settlement.js';
import {SPADES_ART_ROOT as ART,SPADES_SUITS as SUITS,SPADES_RANKS as RANKS,SPADES_LOGO,SPADES_BACK,spadesCardPath} from './spades-art.js';
const esc=v=>String(v??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const arr=v=>Array.isArray(v)?v:[];
const n=(v,max=13)=>Number.isInteger(v)&&v>=0&&v<=max?v:0;
const score=v=>Number.isSafeInteger(v)?v:0;
const seat=v=>Number.isInteger(v)&&v>=0&&v<4?v:0;
const avatars=['player-default','greenbuddy','cannaqueen','dankdoc'];
const avatar=a=>avatars.includes(a)?a:avatars[0];
const art=(f,cls='',alt='')=>'<img class="'+cls+'" src="'+ART+'ui/'+f+'.png" alt="'+esc(alt)+'" draggable="false">';
const face=c=>SUITS.includes(c?.suit)&&RANKS.includes(c?.rank);
const label=c=>face(c)?({a:'Ace',j:'Jack',q:'Queen',k:'King'}[c.rank]??c.rank)+' of '+c.suit:'Concealed card';
const card=c=>'<img class="sp-card" src="'+(face(c)?spadesCardPath(c.suit,c.rank):SPADES_BACK)+'" alt="'+esc(face(c)?label(c):'')+'" draggable="false">';
const suitIndex={clubs:'♣',diamonds:'♦',hearts:'♥',spades:'♠'};
const cardIndex=c=>'<span class="sp-card-index'+(['hearts','diamonds'].includes(c.suit)?' sp-red-index':'')+'" aria-hidden="true">'+esc(c.rank.toUpperCase()+suitIndex[c.suit])+'</span>';
const hand=v=>arr(v.hand).filter(c=>face(c)&&typeof c.id==='string').slice(0,13);
const player=(v,i)=>arr(v.players).find(p=>p.seat===i)??{};
const pname=(v,i)=>player(v,i).name??'Seat '+(i+1);
const statusMessage=v=>v.trickHold?(v.winner===v.localSeat?'You take the trick!':pname(v,v.winner)+' takes the trick!'):v.phase==='match-complete'?'Match complete · '+v.teams.map(t=>t.score).join(' – '):v.phase==='hand-complete'?'Hand complete · '+v.handNumber:v.turn===v.localSeat?'Your turn to '+(v.phase==='bidding'?'bid':'play'):v.turn==null?'Waiting for match update':pname(v,seat(v.turn))+' · '+v.phase;
const phases=['bidding','playing','hand-complete','match-complete'];
export function spadesPreviewView(step=0){
 step=((step%5)+5)%5;
 const deck=SUITS.flatMap(suit=>RANKS.map(rank=>({id:suit+'-'+rank,suit,rank})));
 const h=['clubs-a','clubs-3','clubs-8','diamonds-2','diamonds-6','diamonds-q','hearts-5','hearts-9','hearts-k','spades-3','spades-7','spades-j','spades-a'].map(id=>deck.find(c=>c.id===id));
 const played=[{seat:1,card:deck.find(c=>c.id==='clubs-2')},{seat:2,card:deck.find(c=>c.id==='clubs-k')},{seat:3,card:deck.find(c=>c.id==='spades-2')},{seat:0,card:h[0]}];
 const view={preview:true,phase:step===0?'bidding':step===4?'hand-complete':'playing',roomName:'Vintage Lounge',localSeat:0,turn:step<2?0:3,dealer:1,handNumber:2,target:500,trumpBroken:step>=1,event:['deal','place','winner','collect','settle'][step],players:[
 {seat:0,name:'You',avatar:'player-default',status:'online',bid:step===0?null:4,tricks:step===4?3:0,count:step===4?0:step>=2?12:13},
 {seat:1,name:'DankDoc',avatar:'dankdoc',status:'computer',bid:3,tricks:step===4?4:0,count:step===4?0:step===0?13:12},
 {seat:2,name:'GreenBuddy',avatar:'greenbuddy',status:'online',bid:0,tricks:step===4?1:0,count:step===4?0:step===0?13:12},
 {seat:3,name:'CannaQueen',avatar:'cannaqueen',status:'disconnected',bid:3,tricks:step===4?5:step===3?1:0,count:step===4?0:step===0?13:12}],
 hand:step===4?[]:step>=2?h.slice(1):h,trick:step===1?played.slice(0,3):step===2?played:[],winner:step===2?3:null,
 teams:[{score:step===4?0:120,bags:step===4?3:2},{score:step===4?202:140,bags:step===4?4:1}],history:step>=3?[{text:'CannaQueen collected the example trick.'}]:[],chat:[],legalCards:step===1?h.filter(c=>c.suit==='clubs').map(c=>c.id):[],legalBids:[],capabilities:[]};
 return step===4?settlementPreview(view):view;
}
export function spadesActionAllowed(v,c,authority=false){
 if(!authority||v.preview||v.trickHold||!phases.includes(v.phase))return false;
 const mine=seat(v.localSeat)===v.turn;
 if(c?.type==='bid')return mine&&v.phase==='bidding'&&Number.isInteger(c.bid)&&c.bid>=0&&c.bid<=13&&arr(v.legalBids).includes(c.bid);
 if(c?.type==='play')return mine&&v.phase==='playing'&&hand(v).some(x=>x.id===c.cardId)&&arr(v.legalCards).includes(c.cardId);
 if(c?.type==='advance')return (v.local===true||v.online===true)&&v.phase==='hand-complete'&&arr(v.capabilities).includes('advance');
 if(c?.type==='rematch')return v.phase==='match-complete'&&arr(v.capabilities).includes('rematch');
 if(c?.type==='invite')return typeof c.username==='string'&&c.username.trim().length>0&&c.username.length<=80&&arr(v.capabilities).includes('invite');
 return c?.type==='chat'&&typeof c.text==='string'&&c.text.trim().length>0&&c.text.length<=500&&arr(v.capabilities).includes('chat');
}
export function sortSpadesHand(h,mode='suit'){
 const rank=c=>c.rank==='a'?14:RANKS.indexOf(c.rank)+1;
 return [...h].sort((a,b)=>mode==='rank'?rank(a)-rank(b)||SUITS.indexOf(a.suit)-SUITS.indexOf(b.suit):SUITS.indexOf(a.suit)-SUITS.indexOf(b.suit)||rank(a)-rank(b));
}
const btn=(a,t,skin='blank',disabled=false)=>'<button type="button" class="sp-button sp-skin-'+skin+'" data-sp-action="'+a+'"'+(disabled?' disabled':'')+'>'+esc(t)+'</button>';
function renderSeat(v,i,pos,localAvatar){
 const p=player(v,i),local=i===seat(v.localSeat),partner=i===(seat(v.localSeat)+2)%4;
 const status=['online','disconnected','computer','away'].includes(p.status)?p.status:'unknown';
 const frame=v.turn===i?'active-green':status==='disconnected'?'offline-silver':local||partner?'gold':'opponent-red';
 const tags=[local?'You':partner?'Partner':'Opponent',status,v.dealer===i?'Dealer':'',p.bid===0?'Nil':''].filter(Boolean);
 return '<section class="sp-seat sp-seat-'+pos+(v.turn===i?' sp-active':'')+'" data-sp-seat="'+i+'"><div class="sp-player"><span class="sp-portrait">'+art('avatar-'+avatar(local?localAvatar??p.avatar:p.avatar),'sp-avatar')+art('avatar-frame-'+frame,'sp-frame')+'</span><div class="sp-player-data"><strong>'+esc(pname(v,i))+'</strong><span>Bid: '+(p.bid==null?'—':n(p.bid))+' · Tricks: '+n(p.tricks)+'</span><small>'+esc(tags.join(' · '))+'</small></div></div>'+(!local?'<div class="sp-backs" role="img" aria-label="'+n(p.count)+' concealed cards">'+Array.from({length:n(p.count)},()=>card(null)).join('')+'</div>':'')+'</section>';
}
export function renderSpadesBoard(v,{selected=null,localAvatar=null,order=null,authority=false,pending=false,animation='',collection=null,hasReview=false}={}){
 const map=['bottom','left','top','right'].map((p,j)=>[(seat(v.localSeat)+j)%4,p]);
 const can=c=>!pending&&spadesActionAllowed(v,c,authority);
 const trick=map.map(([i,pos])=>{const t=arr(v.trick).find(t=>t.seat===i);return '<div class="sp-trick sp-trick-'+pos+(t&&v.winner===i?' sp-winner':'')+'" data-sp-trick="'+i+'" role="group" aria-label="'+esc(pname(v,i)+(t&&v.winner===i?' winning card':''))+'">'+(t&&face(t.card)?card(t.card)+cardIndex(t.card):'<span aria-hidden="true">♠</span>')+'</div>';}).join('');
 const collecting=animation==='collect'&&collection&&arr(collection.trick).length?'<div class="sp-collection sp-collector-'+(map.find(([i])=>i===collection.winner)?.[1]??'top')+'" aria-hidden="true">'+map.map(([i,pos])=>{const t=arr(collection.trick).find(x=>x.seat===i);return t&&face(t.card)?'<div class="sp-collect-card sp-trick-'+pos+'">'+card(t.card)+'</div>':'';}).join('')+'</div>':'';
 const h=order??hand(v),event=['deal','place','winner','collect','settle'].includes(animation)?animation:'none';
 return '<div class="sp-board" data-sp-animation="'+event+'" role="region" aria-label="Four-player Spades table"><div class="sp-mat" aria-hidden="true"></div>'+map.map(([i,p])=>renderSeat(v,i,p,localAvatar)).join('')+'<div class="sp-center" role="group" aria-label="Current trick">'+trick+collecting+'<div class="sp-trump">'+art('icon-spade')+'<span>Spades '+(v.trumpBroken?'broken':'unbroken')+'</span></div></div><div class="sp-hand" role="group" aria-label="Your hand">'+h.map(c=>'<button type="button" class="sp-hand-card'+(arr(v.legalCards).includes(c.id)?' sp-legal':'')+'" data-sp-card="'+esc(c.id)+'" aria-label="'+esc(label(c))+'" aria-description="'+(arr(v.legalCards).includes(c.id)?'Legal play':v.phase==='playing'?'Not currently a legal play':'Select to arrange or inspect')+'" aria-pressed="'+(selected===c.id)+'"'+(pending?' disabled':'')+'>'+card(c)+cardIndex(c)+'</button>').join('')+'</div></div><div class="sp-actions">'+btn('bid','Bid','bid',!v.preview&&(pending||!arr(v.legalBids).some(b=>can({type:'bid',bid:b}))))+btn('play','Play card','play',!can({type:'play',cardId:selected}))+btn('sort','Sort hand')+(v.local?btn('move-left','Move selected left','blank',!selected)+btn('move-right','Move selected right','blank',!selected)+btn('advance','Next hand','blank',!can({type:'advance'})):v.online?btn('advance','Next hand','blank',!can({type:'advance'})):'')+btn('hint','Hint','hint')+btn('history','Trick history','history')+btn('hand-results','Hand results','blank',!hasReview)+(v.local||v.online?'':btn('invite','Invite','invite'))+(v.online?'':btn('rematch','Rematch','rematch',v.local&&!can({type:'rematch'})))+'</div>';
}
const panel=(title,skin,body)=>'<details open data-sp-panel="'+skin+'" class="sp-panel sp-panel-'+skin+'"><summary><h2>'+title+'</h2></summary>'+body+'</details>';
const history=v=>arr(v.history).slice(-100).map(m=>'<li>'+esc(m.text)+'</li>').join('')||'<li>No completed tricks.</li>';
export function renderSpadesSidebar(v,authority=false,pending=false){
 const mine=seat(v.localSeat)%2,teams=arr(v.teams),indices=[mine,1-mine];
 const rows=indices.map((i,j)=>'<tr><th scope="row">'+(j?'Opponents':'Your team')+'</th><td>'+score(teams[i]?.score)+'</td><td>'+n(teams[i]?.bags,999)+'</td></tr>').join('');
 const bids=indices.map(i=>arr(v.players).filter(p=>p.seat%2===i).map(p=>p.bid==null?'—':n(p.bid)).join(' + '));
 const tricks=indices.map(i=>arr(v.players).filter(p=>p.seat%2===i).reduce((a,p)=>a+n(p.tricks),0));
 const chat=authority&&!v.preview&&!pending&&arr(v.capabilities).includes('chat');
 return panel('Scoreboard','scoreboard','<table><thead><tr><th>Team</th><th>Score</th><th>Bags</th></tr></thead><tbody>'+rows+'</tbody></table>')+panel('Current hand','current-hand','<dl><dt>Our bids</dt><dd>'+bids[0]+'</dd><dt>Their bids</dt><dd>'+bids[1]+'</dd><dt>Our tricks</dt><dd>'+tricks[0]+'</dd><dt>Their tricks</dt><dd>'+tricks[1]+'</dd></dl>')+panel('Game details','game-details','<dl><dt>Room</dt><dd>'+esc(v.roomName)+'</dd><dt>Hand</dt><dd>'+n(v.handNumber,9999)+'</dd><dt>Target</dt><dd>'+n(v.target,9999)+'</dd><dt>Dealer</dt><dd>'+esc(pname(v,seat(v.dealer)))+'</dd><dt>Turn</dt><dd>'+esc(v.turn==null?'—':pname(v,seat(v.turn)))+'</dd></dl>')+panel('Trick history','history','<ol class="sp-history">'+history(v)+'</ol>')+ (v.local?panel('Local game','chat','<p>Saved on this browser. No account, wallet, blockchain or room connection required.</p>'):v.online?'':panel('Room chat','chat','<div class="sp-chat-log" role="log">'+(arr(v.chat).slice(-100).map(m=>'<p><strong>'+esc(m.name)+'</strong>: '+esc(m.text)+'</p>').join('')||'<p>No room messages.</p>')+'</div><form data-sp-chat><label for="sp-message">Message the room</label><div class="sp-chat-entry"><input id="sp-message" name="message" maxlength="500" '+(chat?'':'disabled')+'><button aria-label="Send message" '+(chat?'':'disabled')+'>Send</button></div></form>'+(chat?'':'<small>Chat requires a qualified room connection.</small>')));
}
// Review is only accepted from a completed tabletop projection, never from an active hand.
function reviewForView(v){
 if(!v||!['hand-complete','match-complete'].includes(v.phase)||v.review?.handNumber!==v.handNumber)return null;
 try{validateHandReview(v.review);return v.review;}catch{return null;}
}
const signed=x=>x>0?'+'+x:String(x).replace(/^-/,'−');
const reviewedCard=id=>{const [suit,rank]=id.split('-'),c={suit,rank};return '<span class="sp-review-card">'+card(c)+cardIndex(c)+'</span>';};
const reviewRows=(v,r,t)=>{
 const b=r.breakdown[t],name=i=>pname(v,i),teamName=name(t)+' & '+name(t+2),sum=r.taken[t]+r.taken[t+2];
 const lines=[['Partnership bid',b.bid],['Tricks won',sum],['Tricks satisfying contract',b.positiveTricks],['Contract points',signed(b.contract)],['Overtricks',signed(b.overtricks)],...b.nilOutcomes.map(o=>[name(t+o.partner*2)+' · Nil ('+o.tricks+' tricks)',signed(o.points)]),['Failed-Nil bag points',signed(b.nilTricks)],['Previous bags',b.priorBags],['Bag penalty',signed(b.penalty)],['Hand score',signed(b.delta)],['Previous score',r.previousScores[t]],['New match score',r.scores[t]],['Bags remaining',b.newBags]];
 return '<section class="sp-settlement-team" data-sp-score-team="'+t+'"><h3>'+esc(teamName)+'</h3><p>'+esc(b.bid===0?'Double Nil — no ordinary contract':b.made?'Contract successful':'Contract failed')+'</p><dl>'+lines.map(([k,x])=>'<dt>'+esc(k)+'</dt><dd>'+esc(x)+'</dd>').join('')+'</dl></section>';
};
export function renderSpadesSettlement(v,tab='scores'){
 const r=reviewForView(v);if(!r)return '<p>No verified completed hand is available.</p>';
 const mine=seat(v.localSeat)%2,tabs=[['scores','Scoring'],['tricks','Completed tricks'],['hands','Original hands']];if(!tabs.some(([id])=>id===tab))tab='scores';
 let content='';
 if(tab==='scores')content='<div class="sp-settlement-scores">'+reviewRows(v,r,mine)+reviewRows(v,r,1-mine)+'</div><p class="sp-settlement-note">Failed-Nil tricks add one point and one bag each but never satisfy the partner’s contract. Each ten bags incurs a 100-point penalty.</p>';
 if(tab==='tricks')content='<ol class="sp-settlement-tricks">'+r.tricks.map((tr,i)=>'<li data-sp-review-trick="'+(i+1)+'"><h3>Trick '+(i+1)+' — '+esc(pname(v,tr.winner))+' won</h3><div class="sp-review-plays">'+tr.plays.map(p=>'<figure class="'+(p.seat===tr.winner?'sp-review-winning':'')+'">'+reviewedCard(p.card)+'<figcaption>'+esc(pname(v,p.seat))+(p.seat===tr.winner?' · Winner':'')+'</figcaption></figure>').join('')+'</div></li>').join('')+'</ol>';
 if(tab==='hands')content='<div class="sp-settlement-hands">'+r.originalHands.map((h,i)=>'<section data-sp-review-hand="'+i+'"><h3>'+esc(pname(v,i))+' · 13 cards · Bid '+(r.bids[i]===0?'Nil':r.bids[i])+'</h3><div class="sp-review-cards">'+h.map(reviewedCard).join('')+'</div></section>').join('')+'</div>';
 return '<section class="sp-settlement" data-sp-review-tab="'+tab+'"><p class="sp-settlement-note">'+(v.preview?'Preview — deterministic completed hand. ':'')+'Hand '+r.handNumber+' · 13 completed tricks</p><nav aria-label="Completed hand review">'+tabs.map(([id,title])=>'<button type="button" class="sp-button sp-skin-blank" data-sp-review-tab-button="'+id+'" aria-pressed="'+(id===tab)+'">'+esc(title)+'</button>').join('')+'</nav>'+content+'</section>';
}
export function renderSpadesRules(canonical=false){if(canonical)return '<section class="sp-rules"><h3>Partnership Spades — canonical rules</h3><p>Four seats form opposite-seat partnerships. Each player receives 13 cards. Bid 0 (Nil) to 13 tricks. Follow the lead suit when possible; otherwise discard or trump. Spades cannot be led until broken unless only spades remain. Highest trump, or highest card of the lead suit, wins the trick.</p><p>Successful ordinary contracts earn 10 points per bid trick; failed contracts lose 10 per bid trick. Extra tricks earn a point and a bag. Each ten bags incurs a 100-point penalty. Successful Nil earns 100; failed Nil loses 100, and each failed-Nil trick earns one point and bag but does not count toward the partner’s contract. No Blind Nil or passing. A unique higher score of at least 500 after a complete hand wins; ties continue.</p>'+btn('print','Print rules')+'</section>';return '<section class="sp-rules"><h3>Partnership Spades — proposed launch rules</h3><p>Four players form opposite-seat partnerships. Deal 13 cards each; spades are trump. Bid expected tricks, or zero (Nil). Follow the lead suit if possible; otherwise discard or trump. Spades cannot be led until broken unless only spades remain.</p><p>Proposed scoring: successful bid × 10; overtricks add one point and one bag; failed contract loses 10 per bid trick. Ten bags incur −100. Nil is ±100. Target 500. No Blind Nil or card passing. Final edge cases are subject to SP-3.</p>'+btn('print','Print rules')+'</section>';}
export function renderSpadesTabletop(v=spadesPreviewView()){
 return '<section class="sp-tabletop" data-sp-tabletop data-game-screen="table"><header class="sp-header"><img class="sp-logo" src="'+SPADES_LOGO+'" alt="BongGoggles Spades"><nav aria-label="Table controls">'+btn('rules','Rules','rules')+btn('settings','Settings','settings')+btn('fullscreen','Full screen')+btn('leave','Leave table','leave-table')+'</nav></header><div class="sp-mode" data-sp-mode>'+(v.preview?'Tabletop preview — not a live match. Rules engine pending.':v.local?'Local practice · '+esc(v.difficulty??'medium')+' · automatically saved':'Match view')+'</div><div class="sp-preview-tools" data-sp-preview-tools '+(v.preview?'':'hidden')+'>'+btn('next-example','Next display example')+'<span>Explore deal, trick, winner and collection states.</span></div><p class="sp-status" role="status" aria-live="polite" aria-atomic="true" tabindex="-1" data-sp-status>'+esc(statusMessage(v))+'</p><div class="sp-layout"><div data-sp-stage class="sp-stage">'+renderSpadesBoard(v,{animation:v.event})+'</div><div class="sp-information"><button type="button" class="sp-info-toggle" data-sp-info-toggle aria-controls="sp-information-panels" aria-expanded="true">Hide information panels</button>'+(v.online?'<aside id="sp-information-panels" class="sp-sidebar" aria-label="Room information"><div class="sp-online-score" data-sp-sidebar>'+renderSpadesSidebar(v)+'</div><details open class="sp-panel sp-panel-chat"><summary><h2>Social and match information</h2></summary><div data-sp-online-social></div></details></aside>':'<aside id="sp-information-panels" data-sp-sidebar class="sp-sidebar" aria-label="Room information">'+renderSpadesSidebar(v)+'</aside>')+'</div>'+'</div><dialog class="sp-dialog" data-sp-dialog aria-labelledby="sp-dialog-title"><h2 id="sp-dialog-title"></h2><div data-sp-dialog-body></div><form method="dialog"><button type="submit" class="sp-button sp-skin-blank">Close</button></form></dialog></section>';
}
export function bindSpadesTabletop(root,{initialView=null,onCommand=null,onAvatar=null,onLeave=null,onPreferences=null}={}){
 const host=root.querySelector('[data-sp-tabletop]');if(!host||host.dataset.bound)return null;host.dataset.bound='true';
 let v=initialView??spadesPreviewView(),selected=null,localAvatar=initialView?.preferences?.avatar??null,mode=initialView?.preferences?.sort??'original',preferences=initialView?.preferences??null,step=0,pending=false,epoch=0,alive=true,bid=null,kind='',reviewView=null,reviewKey='',opener=null;
 const auth=typeof onCommand==='function',doc=host.ownerDocument,w=doc.defaultView;
 const stage=host.querySelector('[data-sp-stage]'),side=host.querySelector('[data-sp-sidebar]'),status=host.querySelector('[data-sp-status]'),dialog=host.querySelector('[data-sp-dialog]'),body=host.querySelector('[data-sp-dialog-body]');
 const say=s=>{if(v.trickHold)s=statusMessage(v);if(status.textContent!==s)status.textContent=s;},can=c=>!pending&&spadesActionAllowed(v,c,auth);
 function orderedHand(){const h=hand(v);if(mode==='original')return h;if(mode!=='manual')return sortSpadesHand(h,mode);const m=preferences?.manual;if(m?.matchId!==v.matchId||m?.handNumber!==v.handNumber)return sortSpadesHand(h,'suit');const by=new Map(h.map(c=>[c.id,c])),ordered=[];for(const id of m.cards){if(by.has(id)){ordered.push(by.get(id));by.delete(id);}}return [...ordered,...by.values()];}
 function savePrefs(p){if(!onPreferences)return false;try{preferences=onPreferences(p);mode=preferences.sort;localAvatar=preferences.avatar;host.classList.toggle('sp-reduced',preferences.reduced);return true;}catch{say('Preferences could not be saved.');return false;}}
 function moveSelected(delta){if(!v.local||!preferences||!selected)return;const h=orderedHand().map(c=>c.id),i=h.indexOf(selected),j=i+delta;if(i<0||j<0||j>=h.length)return;[h[i],h[j]]=[h[j],h[i]];if(savePrefs({...preferences,sort:'manual',manual:{matchId:v.matchId,handNumber:v.handNumber,cards:h}})){refresh();say('Card moved. Game state unchanged.');}}
 function refresh(animation='',collection=null){
  host.dataset.spTrickHold=v.trickHold?'true':'false';host.dataset.spPhase=v.phase;host.dataset.spHandNumber=String(v.handNumber);host.dataset.spTurn=v.turn==null?'':String(v.turn);
  const h=hand(v);if(!h.some(c=>c.id===selected))selected=null;
  const active=doc.activeElement,focus=active?.dataset?.spCard,action=active?.dataset?.spAction,stageFocused=stage.contains(active),sideFocused=side.contains(active),panelFocus=active?.closest('details[data-sp-panel]')?.dataset.spPanel,draft=side.querySelector('input')?.value;
  const closed=new Set(Array.from(side.querySelectorAll('details[data-sp-panel]:not([open])'),d=>d.dataset.spPanel));
  stage.innerHTML=renderSpadesBoard(v,{selected,localAvatar,order:orderedHand(),authority:auth,pending,animation,collection,hasReview:!!reviewView});
  side.innerHTML=renderSpadesSidebar(v,auth,pending);
  for(const d of side.querySelectorAll('details[data-sp-panel]'))if(closed.has(d.dataset.spPanel))d.open=false;
  if(draft!==undefined&&side.querySelector('input'))side.querySelector('input').value=draft;
  if(stageFocused){const target=Array.from(stage.querySelectorAll('button:not(:disabled)')).find(b=>focus?b.dataset.spCard===focus:action&&b.dataset.spAction===action);(target??stage.querySelector('[data-sp-card].sp-legal:not(:disabled)')??stage.querySelector('[data-sp-card]:not(:disabled)')??status).focus({preventScroll:true});}
  else if(sideFocused){const target=active.matches('input')?side.querySelector('input:not(:disabled)'):Array.from(side.querySelectorAll('details[data-sp-panel]')).find(d=>d.dataset.spPanel===panelFocus)?.querySelector('summary');(target??host.querySelector('[data-sp-info-toggle]')).focus({preventScroll:true});}
  host.querySelector('[data-sp-mode]').textContent=v.preview?'Tabletop preview — not a live match. Rules engine pending.':v.local?'Local practice · '+esc(v.difficulty??'medium')+' · automatically saved':'Match view';
  host.querySelector('[data-sp-preview-tools]').hidden=!v.preview;
 }
 function clearReview(){reviewView=null;reviewKey='';if(kind==='settlement'){body.replaceChildren();if(dialog.open)dialog.close();kind='';}}
 function show(k,t,h){const active=doc.activeElement,tab=active?.dataset?.spReviewTabButton,avatarChoice=active?.dataset?.spAvatar,wasOpen=dialog.open;if(!wasOpen)opener={action:active?.dataset?.spAction,element:active};kind=k;dialog.querySelector('h2').textContent=t;body.innerHTML=h;dialog.scrollTop=0;if(!wasOpen)dialog.showModal();const controls=Array.from(body.querySelectorAll('button:not(:disabled),input:not(:disabled),select:not(:disabled)'));const target=controls.find(b=>tab!==undefined&&b.dataset.spReviewTabButton===tab||avatarChoice!==undefined&&b.dataset.spAvatar===avatarChoice)??(!wasOpen?controls[0]:null);target?.focus({preventScroll:true});}
 function restoreDialogFocus(){if(dialog.open||!alive)return;const old=opener;opener=null;const target=old?.element?.isConnected&&!old.element.disabled?old.element:Array.from(host.querySelectorAll('[data-sp-action]:not(:disabled)')).find(b=>b.dataset.spAction===old?.action);if(!host.contains(doc.activeElement)||dialog.contains(doc.activeElement)||doc.activeElement===doc.body)(target??stage.querySelector('[data-sp-card].sp-legal:not(:disabled)')??host.querySelector('[data-sp-info-toggle]')).focus({preventScroll:true});}
 function keydown(e){const b=e.target.closest('[data-sp-card]');if(!b||!['ArrowLeft','ArrowRight','ArrowUp','ArrowDown','Home','End'].includes(e.key)||e.altKey||e.ctrlKey||e.metaKey)return;const cards=Array.from(stage.querySelectorAll('[data-sp-card]:not(:disabled)')),i=cards.indexOf(b);if(i<0)return;e.preventDefault();let next=i;const r=b.getBoundingClientRect(),x=r.x+r.width/2,y=r.y+r.height/2;if(e.key==='Home')next=0;else if(e.key==='End')next=cards.length-1;else if(e.key==='ArrowLeft')next=Math.max(0,i-1);else if(e.key==='ArrowRight')next=Math.min(cards.length-1,i+1);else{let best=Infinity;cards.forEach((c,j)=>{const q=c.getBoundingClientRect(),dx=q.x+q.width/2-x,dy=q.y+q.height/2-y;if((e.key==='ArrowUp'?dy< -5:dy>5)&&Math.abs(dy)*3+Math.abs(dx)<best){best=Math.abs(dy)*3+Math.abs(dx);next=j;}});}cards[next]?.focus();}
 function showReview(tab='scores'){if(reviewView){const current=reviewView.handNumber===v.handNumber,finished=current&&v.phase==='match-complete'&&(v.local||v.online);const outcome=finished?'<p class="sp-settlement-note" data-sp-match-result>'+esc(v.summary?.winnerTeam===v.localSeat%2?'Your partnership wins!':'Opposing partnership wins.')+' · '+esc(v.teams.map(t=>t.score).join(' – '))+'</p>':current&&(v.local||v.online)&&v.tiedAtTarget?'<p>Scores tied at target — another hand is required.</p>':'';show('settlement',finished?'♠ Match Complete ♠':'♠ Hand Complete ♠',outcome+renderSpadesSettlement(reviewView,tab));}}
 function captureReview(){
  const r=reviewForView(v)??((v.local||v.online)&&v.retainedReview?(()=>{try{validateHandReview(v.retainedReview);return v.retainedReview;}catch{return null;}})():null);if(!r)return false;
  const key=JSON.stringify([v.matchId??v.roomName,v.preview,r]);
  if(key===reviewKey)return false;
  reviewKey=key;reviewView={phase:['hand-complete','match-complete'].includes(v.phase)?v.phase:'hand-complete',handNumber:r.handNumber,localSeat:v.localSeat,preview:v.preview,players:[0,1,2,3].map(i=>({seat:i,name:pname(v,i)})),review:structuredClone(r)};
  return r.handNumber===v.handNumber&&['hand-complete','match-complete'].includes(v.phase);
 }
 function update(next){if(!alive||!next||!phases.includes(next.phase))return false;const previous=v;epoch++;pending=false;
  if(next.preview!==previous.preview||next.roomName!==previous.roomName||next.matchId!==previous.matchId||next.handNumber<previous.handNumber||(previous.phase==='match-complete'&&next.phase==='bidding')||(previous.preview&&next.preview&&previous.phase==='hand-complete'&&next.phase==='bidding'))clearReview();
  v=next;if(v.local&&v.preferences){preferences=v.preferences;mode=preferences.sort;localAvatar=preferences.avatar;host.classList.toggle('sp-reduced',preferences.reduced);}const completed=captureReview();refresh(v.event,previous);say(statusMessage(v));
  if(completed)showReview();return true;
 }
 async function send(c){if(!can(c))return false;const rev=++epoch;pending=true;refresh();say('Submitting '+c.type+'…');try{const next=await onCommand(c);if(!alive||rev!==epoch)return false;if(next&&phases.includes(next.phase))update(next);else{pending=false;refresh();say('Command submitted; awaiting match update.');}return true;}catch{if(alive&&rev===epoch){pending=false;refresh();say('Command not confirmed. Try again.');}return false;}}
 function settings(){show('settings','Table settings','<p>Choose your avatar.</p><div class="sp-avatar-choices">'+avatars.map(a=>'<button type="button" data-sp-avatar="'+a+'" aria-label="'+a+'" aria-pressed="'+(avatar(localAvatar??player(v,seat(v.localSeat)).avatar)===a)+'">'+art('avatar-'+a)+'</button>').join('')+'</div><label><input type="checkbox" data-sp-motion '+(host.classList.contains('sp-reduced')?'checked':'')+'> Reduce motion</label>'+(v.local?'<p>Computer difficulty: <select data-sp-difficulty aria-label="Computer difficulty">'+['easy','medium','hard'].map(level=>'<option value="'+level+'" '+((preferences?.difficulty??'medium')===level?'selected':'')+'>'+level[0].toUpperCase()+level.slice(1)+'</option>').join('')+'</select></p><p>Applies to all three computer seats, including your partner.</p><p>Hand order: <select data-sp-sort aria-label="Hand order"><option value="suit" '+(mode==='suit'?'selected':'')+'>Suit</option><option value="rank" '+(mode==='rank'?'selected':'')+'>Rank</option><option value="manual" '+(mode==='manual'?'selected':'')+'>Manual</option></select></p><p>To arrange cards, select one and use Move selected left/right.</p>':''));}
 function bidding(){bid=null;show('bid','Choose your bid','<p>'+(v.preview?'Preview only — bids are not submitted.':'Select an authorized bid.')+'</p><div class="sp-bid-grid">'+Array.from({length:14},(_,b)=>'<button type="button" data-sp-bid="'+b+'" aria-pressed="false" aria-label="'+(b===0?'Nil bid':'Bid '+b)+'" '+(!v.preview&&!can({type:'bid',bid:b})?'disabled':'')+'>'+art('button-bid-'+b)+'<span>'+(b===0?'Nil':b)+'</span></button>').join('')+'</div><p data-sp-bid-choice role="status"></p>'+btn('confirm-bid','Confirm bid','blank',true));}
 const click=async e=>{const b=e.target.closest('button');if(!b||b.disabled||!host.contains(b))return;
  if(b.dataset.spReviewTabButton!==undefined){if(kind==='settlement'&&reviewView)showReview(b.dataset.spReviewTabButton);return;}
  if(b.hasAttribute('data-sp-info-toggle')){const panel=host.querySelector('#sp-information-panels'),expanded=panel.hidden;panel.hidden=!expanded;b.setAttribute('aria-expanded',String(expanded));b.textContent=expanded?'Hide information panels':'Show information panels';return;}
  if(b.dataset.spCard!==undefined){selected=b.dataset.spCard;refresh();Array.from(stage.querySelectorAll('[data-sp-card]')).find(c=>c.dataset.spCard===selected)?.focus({preventScroll:true});say(label(hand(v).find(c=>c.id===selected))+' selected'+(arr(v.legalCards).includes(selected)?' · legal play':''));return;}
  if(b.dataset.spAvatar!==undefined){if(v.local&&preferences){if(!savePrefs({...preferences,avatar:avatar(b.dataset.spAvatar)}))return;}else{localAvatar=avatar(b.dataset.spAvatar);try{onAvatar?.(localAvatar);}catch{say('Avatar preference not saved.');}}refresh();settings();return;}
  if(b.dataset.spBid!==undefined){bid=Number(b.dataset.spBid);body.querySelector('[data-sp-bid-choice]').textContent=bid===0?'Nil selected':'Bid '+bid+' selected';for(const x of body.querySelectorAll('[data-sp-bid]'))x.setAttribute('aria-pressed',String(x===b));body.querySelector('[data-sp-action=confirm-bid]').disabled=false;return;}
  switch(b.dataset.spAction){
   case 'next-example':if(v.preview){step=(step+1)%5;update(spadesPreviewView(step));}break;
   case 'sort':{const next=mode==='suit'?'rank':'suit';if(v.local&&preferences){if(!savePrefs({...preferences,sort:next,manual:null}))break;}else mode=next;refresh();say('Hand sorted by '+mode);break;}
   case 'move-left':moveSelected(-1);break;
   case 'move-right':moveSelected(1);break;
   case 'advance':await send({type:'advance'});break;
   case 'bid':bidding();break;
   case 'confirm-bid':if(kind==='bid'&&bid!==null){if(v.preview){dialog.close();say('Preview bid '+bid+' selected; no game state changed.');}else if(can({type:'bid',bid})){dialog.close();await send({type:'bid',bid});}}break;
   case 'play':await send({type:'play',cardId:selected});break;
   case 'hint':{const legal=hand(v).filter(c=>arr(v.legalCards).includes(c.id));show('hint','Hint','<p>'+esc(v.hint??(legal.length?'Highlighted legal cards: '+legal.map(label).join(', '):'No authorized hint is available in this state.'))+'</p>');break;}
   case 'settings':settings();break;
   case 'rules':show('rules','Spades rules',renderSpadesRules(v.local===true||v.online===true));break;
   case 'print':w.print();break;
   case 'history':if(reviewView&&reviewView.handNumber===v.handNumber&&['hand-complete','match-complete'].includes(v.phase))showReview('tricks');else show('history','Trick history','<ol>'+history(v)+'</ol>');break;
   case 'hand-results':showReview();break;
   case 'invite':show('invite','Invite a player',auth&&!v.preview&&arr(v.capabilities).includes('invite')?'<form data-sp-invite><label>Username <input name="username" maxlength="80" required></label><button class="sp-button sp-skin-blank">Send invitation</button></form>':'<p>Invitations require an authenticated multiplayer room.</p>');break;
   case 'rematch':show('rematch','Rematch',can({type:'rematch'})?(v.local?'<p>Start a new match? The completed match will be replaced on this browser.</p>'+btn('confirm-rematch','Start new match','blank'):'<p>Request another match?</p>'+btn('confirm-rematch','Request rematch','blank')):'<p>Rematch becomes available after a qualified match has finished.</p>');break;
   case 'confirm-rematch':dialog.close();await send({type:'rematch'});break;
   case 'fullscreen':try{if(doc.fullscreenElement)await doc.exitFullscreen();else if(host.requestFullscreen)await host.requestFullscreen();else say('Full screen is not supported.');}catch{say('Full screen was not available.');}break;
   case 'leave':show('leave','Leave the table?',(v.local?'<p>Your match is saved. Return to the Spades overview?</p>':'<p>Return to the Spades overview.</p>')+btn('confirm-leave','Leave table','leave-table'));break;
   case 'confirm-leave':dialog.close();if(onLeave)onLeave();else w.location.assign('/games/spades');break;
  }
 };
 const submit=async e=>{const f=e.target;if(f.matches('[data-sp-chat],[data-sp-invite]')){e.preventDefault();const d=new w.FormData(f),chat=f.matches('[data-sp-chat]');if(await send(chat?{type:'chat',text:String(d.get('message')??'').trim()}:{type:'invite',username:String(d.get('username')??'').trim()})){if(chat)side.querySelector('input').value='';else dialog.close();}}};
 const change=e=>{if(e.target.matches('[data-sp-difficulty]')&&v.local&&preferences){const difficulty=e.target.value;if(savePrefs({...preferences,difficulty})){v={...v,difficulty,preferences};refresh();}else e.target.value=preferences.difficulty;return;}if(e.target.matches('[data-sp-motion]')){if(v.local&&preferences){if(!savePrefs({...preferences,reduced:e.target.checked}))e.target.checked=preferences.reduced;}else host.classList.toggle('sp-reduced',e.target.checked);}if(e.target.matches('[data-sp-sort]')&&v.local&&preferences){const sort=e.target.value;if(savePrefs({...preferences,sort,manual:sort==='manual'?{matchId:v.matchId,handNumber:v.handNumber,cards:orderedHand().map(c=>c.id)}:null}))refresh();}};
 host.addEventListener('click',click);host.addEventListener('keydown',keydown);dialog.addEventListener('close',restoreDialogFocus);host.addEventListener('submit',submit);host.addEventListener('change',change);if(preferences)host.classList.toggle('sp-reduced',preferences.reduced);const completed=captureReview();refresh(v.event);say(statusMessage(v));if(completed)showReview();
 return {update,dispose(){alive=false;epoch++;clearReview();host.removeEventListener('click',click);host.removeEventListener('keydown',keydown);dialog.removeEventListener('close',restoreDialogFocus);host.removeEventListener('submit',submit);host.removeEventListener('change',change);delete host.dataset.bound;}};
}
const mountedRoutes=new WeakMap();
export const SPADES_RELEASE_EVIDENCE='sp10:5c21c7ecc8738808b5b3fe37e59bfcf100af3e8f:814c7c1c80f743038bfb60098b5812cf951613d4:e845b791937c69aca42bb1a358f186f6b01b2b29';
export const SPADES_RULESET_BLOB='e845b791937c69aca42bb1a358f186f6b01b2b29';
export function qualifiedSpadesReadiness(r){return r?.ready===true&&r.spadesProduction===true&&r.workerReady===true&&r.rulesetBlob===SPADES_RULESET_BLOB&&r.releaseAuthorization===SPADES_RELEASE_EVIDENCE&&r.toolchain==='go1.26.12';}
const loopback=w=>['localhost','127.0.0.1','[::1]'].includes(w.location.hostname);
export function openQualifiedSpadesOnline(root,w,mount){
 if(loopback(w))return mount();
 let alive=true,binding=null;const abort=new AbortController();
 const show=message=>{root.innerHTML='<main id="main-content" class="sp-fullscreen sp-landing" data-sp-route><h1>Online Spades</h1><p role="status" data-sp-online-readiness></p><a href="/games/spades/play/">Play local Spades</a></main>';root.querySelector('[data-sp-online-readiness]').textContent=message;};
 const fail=()=>{if(alive)show('Online Spades is not available yet. Wallet-free local gameplay remains available.');};
 show('Checking authenticated multiplayer readiness…');
 if(w.location.hostname!=='bonggoggles.420integrated.org'){fail();return {dispose(){alive=false;abort.abort();}};}
 const timer=w.setTimeout(()=>abort.abort(),6000);
 w.fetch('/social-api/spades-readiness',{cache:'no-store',credentials:'same-origin',signal:abort.signal}).then(r=>r.ok?r.json():null).then(r=>{if(!alive)return;if(!qualifiedSpadesReadiness(r)){fail();return;}binding=mount();}).catch(fail).finally(()=>w.clearTimeout(timer));
 return {dispose(){alive=false;abort.abort();w.clearTimeout(timer);binding?.dispose();}};
}
export function renderSpadesRoute(root,w){
 const path=w.location.pathname.replace(/\/+$/,'');
 const old=mountedRoutes.get(root);if(old&&old.path!==path){old.binding?.dispose();mountedRoutes.delete(root);delete root.dataset.spRoute;}
 if(!/^\/games\/spades(?:\/(?:table|rules|play|online))?$/.test(path))return false;
 if(root.dataset.spRoute===path&&root.querySelector('[data-sp-route]'))return true;
 root.dataset.spRoute=path;root.dataset.state='ready';
 if(path.endsWith('/online')){root.innerHTML='<main id="main-content" data-sp-route><p>Connecting to online Spades…</p></main>';const record={path,binding:null};mountedRoutes.set(root,record);import('./spades-network.js').then(m=>{if(mountedRoutes.get(root)===record)record.binding=openQualifiedSpadesOnline(root,w,()=>m.mountSpadesOnline(root,w));}).catch(()=>{if(mountedRoutes.get(root)===record)root.textContent='Online Spades could not load.';});}
 else if(path.endsWith('/play')){root.innerHTML='<main id="main-content" data-sp-route><p>Opening saved local Spades match…</p></main>';const record={path,binding:null};mountedRoutes.set(root,record);import('./spades-local-ui.js').then(m=>{if(mountedRoutes.get(root)===record)record.binding=m.mountSpadesLocal(root,w);}).catch(()=>{if(mountedRoutes.get(root)===record)root.textContent='Local Spades could not load. Reload to retry.';});}
 else if(path.endsWith('/table')&&!loopback(w)){mountedRoutes.set(root,{path,binding:null});root.innerHTML='<main id="main-content" class="sp-fullscreen sp-landing" data-sp-route><h1>Spades</h1><p>The full local game is available.</p><a href="/games/spades/play/">Play local Spades</a></main>';}
 else if(path.endsWith('/table')){root.innerHTML='<main id="main-content" class="sp-fullscreen" data-sp-route>'+renderSpadesTabletop()+'</main>';mountedRoutes.set(root,{path,binding:bindSpadesTabletop(root)});}
 else{mountedRoutes.set(root,{path,binding:null});root.innerHTML='<main id="main-content" class="sp-fullscreen sp-landing" data-sp-route><img class="sp-logo" src="'+SPADES_LOGO+'" alt="BongGoggles Spades"><h1>Four-player partnership Spades</h1><nav><a href="/games">All games</a> · <a href="/games/spades">Overview</a> · <a href="/games/spades/play/">Play local Spades</a> · <a href="/games/spades/online">Online rooms (420ID)</a>'+(loopback(w)?' · <a href="/games/spades/table">Tabletop preview</a>':'')+' · <a href="/games/spades/rules">Rules</a></nav>'+(path.endsWith('/rules')?renderSpadesRules(true):'<p>Play a complete local match with three computer seats. Choose Easy, Medium or Hard in Settings. Your game and settings are saved in this browser. No account, wallet or blockchain connection required. Online rooms require 420ID and an enabled server.</p>')+'</main>';root.querySelector('[data-sp-action=print]')?.addEventListener('click',()=>w.print());}
 return true;
}
