import * as E from "../engine.mjs";
import * as A from "../ai.mjs";
import {tarabishArt,TB_CARD_BACK} from "./art.mjs";
const suitName={C:"Clubs",D:"Diamonds",H:"Hearts",S:"Spades"};
const suitGlyph={C:"♣",D:"♦",H:"♥",S:"♠"};
const rankName={A:"Ace",K:"King",Q:"Queen",J:"Jack"};
const avatars=[["racket-raccoon","Racket Raccoon"],["buddy-badger","Buddy Badger"],["fox-mulderp","Fox Mulderp"],["benny-beaver","Benny Beaver"],["molasses-mortimer","Molasses Mortimer"],["possum-malone","Possum Malone"],["skunky-brewster","Skunky Brewster"]];
const side=i=>i%2===0?"Our partnership":"Opponents";
const human=0;
const clone=x=>JSON.parse(JSON.stringify(x));
const label=c=>(rankName[c.slice(1)]??c.slice(1))+" of "+suitName[c[0]];
const cardUrl=c=>tarabishArt("cards/"+suitName[c[0]].toLowerCase()+"-"+c.slice(1).toLowerCase()+".png");
const image=(src,alt,cls="")=>{let n=document.createElement("img");n.src=src;n.alt=alt;n.className=cls;n.draggable=false;return n};
const el=(tag,text="",cls="")=>{let n=document.createElement(tag);n.textContent=text;n.className=cls;return n};
const btn=(text,fn,cls="")=>{let b=el("button",text,cls);b.type="button";b.addEventListener("click",fn);return b};
const AV=id=>tarabishArt("avatars/"+id+".png");
const cardImage=c=>image(cardUrl(c),label(c));
const rankSort=(a,b)=>E.RANKS.indexOf(a.slice(1))-E.RANKS.indexOf(b.slice(1))||E.SUITS.indexOf(a[0])-E.SUITS.indexOf(b[0]);
const suitSort=(a,b)=>E.DECK.indexOf(a)-E.DECK.indexOf(b);
const outcomes={made:"Successful call",bate:"Bate", "half-bate":"Half-bate",redeal:"All passed — redeal"};
const banner={made:"call-successful.png",bate:"bate-banner.png","half-bate":"half-bate-banner.png"};
function breakdown(h){
 const card=[0,0],bonus=[0,0];for(const t of h.tricks){const last=t.number===9?10:0;card[t.winner%2]+=t.points-last;bonus[t.winner%2]+=last;}
 const raw=card.map((n,i)=>n+bonus[i]+h.runAward[i]+h.bellaAward[i]);
 const award=h.outcome==="redeal"?[0,0]:E.settle(raw,h.callerSeat%2).award;
 return {handNumber:h.handNumber,dealer:h.dealer,callerSeat:h.callerSeat,trump:h.trump,card,bonus,run:h.runAward,bella:h.bellaAward,raw,award,outcome:h.outcome,scores:h.scores,tricks:h.tricks};
}
// Local preview adapter. Private state and bot observations never enter the DOM.
// The live room adapter, persistence, reconnection and catalogue remain later milestones.
export function createPreviewHost({deal=E.secureDeal,choose=A.chooseAction,connections=()=>["local","computer","computer","computer"],onCommand=()=>{}}={}){
 let state=null,config=null,memories=[],serial=0,match=0,completed=[];
 const history=()=>state.history.map(breakdown);
 return {
  start(p){config=clone(p);const d=deal();state=E.newMatch(config.profile,d.dealer,d.deck,"tavern-"+(++match));memories=Array.from({length:4},A.newMemory);serial=0;return this.read()},
  read(){return state?{view:E.project(state,human),history:clone(history()),completed:clone(completed),connections:connections().slice()}:null},
  command(type,payload,actor){if(!state)throw Error("No active match");const r=E.apply(state,{rulesVersion:E.RULES_VERSION,matchId:state.matchId,commandId:"ui-"+serial++,expectedVersion:state.version,type,payload},actor);if(!r.accepted)return {accepted:false,error:r.error,snapshot:this.read()};state=r.state;if(r.events.includes("match_complete"))completed.push({matchId:state.matchId,scores:state.scores.slice(),winner:state.winnerTeam,hands:history()});onCommand({type,actor,events:r.events.slice(),version:state.version,phase:state.phase,at:performance.now()});return {accepted:true,events:r.events.slice(),snapshot:this.read()}},
  bot(){const a=state.activeSeat;if(a===human||a===null)throw Error("No computer turn");const d=choose(E.project(state,a),a,config.difficulty,memories[a]);memories[a]=d.memory;return this.command(d.action.type,d.action.payload,a)},
  next(){return this.command("advance_hand",{deck:deal().deck},-1)},
  archive(){return clone(completed)}
 };
}
export function mountTable(root,options={}){
 const $=id=>root.querySelector("#"+id);
 const host=options.host??createPreviewHost(options);
 const persistent=host.persistent===true;
 const clock=options.clock??{now:()=>performance.now(),set:(f,n)=>setTimeout(f,n),clear:id=>clearTimeout(id)};
 const modal=$("modal"),body=$("modal-body"),actions=$("modal-actions");
 const listeners=[];const bind=(node,type,fn)=>{node.addEventListener(type,fn);listeners.push(()=>node.removeEventListener(type,fn));};
 let snapshot=null,v=null,selected=null,declare=false,claimRuns=[],bella=false,notes=[],timer=null,notBefore=0,modalKind=null,dead=false,kittyVersion=null,settings=null,modalOrigin=null,leaving=false;
 const stop=()=>{if(timer!==null){clock.clear(timer);timer=null}};
 function prefs(){return {mode:$("mode")?.value??"match",name:$("name").value.trim()||"You",avatar:$("avatar").value,difficulty:$("difficulty").value,profile:{...E.DEFAULT_PROFILE,forcedDealer:$("force-dealer").checked,forceAbove400:$("force-400").checked,allowFirstBella:$("first-bella").checked}}}
 function names(){return [settings?.name??"You","Benny Beaver","Buddy Badger","Skunky Brewster"]}
 function avatarsNow(){return [settings?.avatar??avatars[0][0],"benny-beaver","buddy-badger","skunky-brewster"]}
 function note(t){notes.unshift(t);notes=notes.slice(0,12);}
 function storePrefs(){if(persistent)host.savePreferences({...prefs(),sort:$("sort").value});}
 function restorePrefs(p){if(!p)return;for(const [id,value] of [["name",p.name],["avatar",p.avatar],["difficulty",p.difficulty],["mode",p.mode],["sort",p.sort]])if($(id)&&typeof value==="string")$(id).value=value;for(const [id,key] of [["force-dealer","forcedDealer"],["force-400","forceAbove400"],["first-bella","allowFirstBella"]])if(typeof p.profile?.[key]==="boolean")$(id).checked=p.profile[key];avatarPreview();}
 function refreshResume(){if(!persistent)return;const saved=host.saveInfo();$("resume").hidden=!saved||saved.phase==="abandoned";$("save-status").textContent=host.warning()|| (saved?"A saved "+saved.config.mode+" is available on this device.":"Matches are saved on this device after each accepted action.");}
 function resume(){if(!persistent||!host.saveInfo())return;stop();if(modal.open)modal.close();modalKind=null;settings=host.saveInfo().config;snapshot=host.read();v=snapshot.view;resetSelection();notes=[];kittyVersion=null;notBefore=clock.now()+(v.phase==="trick_complete"?1000:v.activeSeat!==human?500:0);note("Saved match resumed");render();
 if(["hand_complete","match_complete","redeal_pending"].includes(v.phase)){endDialog();return;}
 const last=host.saveInfo().events;if(last.includes("call")){kittyVersion=v.version;notBefore=Math.max(notBefore,clock.now()+650);render();}
 if(last.includes("bella")||last.includes("run_resolved")&&v.runWinner!==null){const content=[];if(last.includes("run_resolved")&&v.runWinner!==null){content.push(el("p",names()[v.runWinner]+" wins the run contest"));for(const r of v.winningRuns)content.push(el("p",r.points+" points"),cards(r.cards));}if(last.includes("bella")){content.push(el("p","Bella — 20 points"));for(const x of v.bellaExposed.filter(x=>x.seat===host.saveInfo().lastActor))content.push(el("p",names()[x.seat]+" shows Bella"),cards(x.cards));}openDialog("reveal","Saved declarations",content,[btn("OK",closeDialog,"primary")]);return;}
 schedule();}
 function newMatch(){if(persistent&&host.saveInfo()&&!["match_complete","abandoned"].includes(host.saveInfo().phase)){openDialog("tool","Start a new match?",[el("p","This replaces the saved unfinished match.")],[btn("Start new match",start,"primary"),btn("Cancel",closeDialog)]);return;}start();}
 function restart(){if(!v)return;openDialog("tool","Restart match?",[el("p","Start a fresh deal with the current match settings. Existing points will be discarded.")],[btn("Restart",()=>{restorePrefs(settings);start()},"primary"),btn("Cancel",closeDialog)]);}
 function hint(){if(!v||v.activeSeat!==human||!["bidding","playing"].includes(v.phase))return;let message;if(v.phase==="bidding"){const d=A.chooseAction(v,human,"medium",A.newMemory());message=d.action.type==="pass"?"Consider passing.":("Consider calling "+suitName[d.action.payload.suit]+".");if(!v.legal.pass)message+=" You must call trump.";}else{message="Legal cards: "+v.legal.cards.map(label).join(", ")+". ";const d=A.chooseAction(v,human,"easy",A.newMemory());message+="Consider "+label(d.action.payload.card)+".";if(v.legal.announceRun)message+=" Announce a run before your first play.";if(v.legal.runClaims.length)message+=" Show your eligible run on this turn.";if(v.legal.bellaCards.length||v.legal.bellaRunClaims.length)message+=" Bella may be declared on an eligible play.";}openDialog("tool","Practice hint",[el("p",message)],[closeButton()]);}
 function resetSelection(){selected=null;declare=false;claimRuns=[];bella=false;}
 function allowedBella(){return !!selected&&(v.legal.bellaCards.includes(selected)||v.legal.bellaRunClaims.some(r=>claimRuns.some(c=>JSON.stringify(c)===JSON.stringify(r.cards))))}
 function seatCard(i){const node=$("seat-"+i),nm=names()[i],av=avatarsNow()[i];node.classList.toggle("opponent",i%2===1);node.classList.toggle("active",v.activeSeat===i);node.setAttribute("aria-label",nm+", "+side(i));node.replaceChildren(image(AV(av),"","avatar"),el("span",nm,"name"));
  const meta=el("div","","meta");meta.append(el("span",i===0?"You":i===2?"Partner":"Opponent","badge"));if(v.dealer===i)meta.append(el("span","Dealer","badge"));if(v.callerSeat===i)meta.append(el("span","Caller","badge"));if(v.activeSeat===i)meta.append(el("span","Active","badge"));if(v.announced[i])meta.append(el("span","Run called","badge"));node.append(meta);
  const connection=snapshot.connections[i],conn=el("span",({local:"Local player",computer:"Computer",connected:"Online",disconnected:"Disconnected"})[connection]??"Status unavailable","connection"+(connection==="disconnected"?" off":""));node.append(conn);
  if(i!==human){const backs=el("div","","backs");backs.setAttribute("aria-label",v.handCounts[i]+" concealed cards");for(let n=0;n<v.handCounts[i];n++)backs.append(image(TB_CARD_BACK,""));node.append(backs);}
 }
 function scoreTable(rows){const table=el("table","","result-table"),tr=el("tr");for(const t of ["Points","Us","Them"])tr.append(el("th",t));table.append(tr);for(const [name,nums] of rows){const r=el("tr");r.append(el("th",name),el("td",String(nums[0])),el("td",String(nums[1])));table.append(r)}return table;}
 function renderScore(){const score=$("scorecard");const totals=v.trickPoints.map((x,i)=>x+v.runAward[i]+v.bellaAward[i]);score.replaceChildren(scoreTable([["Match",v.scores],["Hand tricks",v.trickPoints],["Runs",v.runAward],["Bella",v.bellaAward],["Hand earned",totals]]));let dl=el("dl");for(const [k,val] of [["Hand",v.handNumber],["Trick",v.trickNumber+" / 9"],["Dealer",names()[v.dealer]],["Trump",v.trump?suitGlyph[v.trump]+" "+suitName[v.trump]:"Not called"],["Calling side",v.callerTeam===null?"—":side(v.callerTeam)],["Target",v.profile.target]])dl.append(el("dt",k),el("dd",String(val)));score.append(dl);}
 function render(){if(!v)return;$("setup").hidden=true;$("game").hidden=false;for(let i=0;i<4;i++)seatCard(i);renderScore();
  const trick=$("trick");trick.replaceChildren();for(const p of v.currentTrick){const w=el("div","","trick-card");w.dataset.seat=p.seat;w.classList.toggle("winner",v.phase==="trick_complete"&&v.lastTrick?.winner===p.seat);w.append(cardImage(p.card),el("span",names()[p.seat]));trick.append(w);}
  const kitty=$("kitty");kitty.replaceChildren();if(v.phase==="bidding"){for(let i=0;i<3;i++)kitty.append(image(TB_CARD_BACK,""));kitty.append(el("span","3-card kitty concealed"));}else if(kittyVersion===v.version)kitty.append(el("span","Kitty revealed"));
  $("announcement").textContent=v.phase==="trick_complete"?names()[v.lastTrick.winner]+" wins the trick · "+v.lastTrick.points+" points":v.phase==="bidding"?"Choose trump from six visible cards":v.phase==="hand_complete"?"Hand complete":v.phase==="match_complete"?"Match complete":v.phase==="redeal_pending"?"All passed — redeal":v.trump?suitGlyph[v.trump]+" "+suitName[v.trump]+" trump":"";
  $("status").textContent=v.phase==="bidding"?names()[v.activeSeat]+" to call trump"+(v.activeSeat===human&&!v.legal.pass?" — you must call":""):v.phase==="playing"?names()[v.activeSeat]+" to play":v.phase==="trick_complete"?names()[v.lastTrick.winner]+" wins":v.phase==="match_complete"?side(v.winnerTeam)+" wins the match":v.phase==="hand_complete"?"Review hand scoring and continue":v.phase==="redeal_pending"?"All passed. Continue to redeal.":"Match abandoned";
  $("notices").replaceChildren(...notes.map(x=>el("li",x)));
  const hand=$("hand"),active=v.activeSeat===human&&v.phase==="playing"&&!modalKind&&clock.now()>=notBefore;
  if(!v.ownCards.includes(selected))selected=null;if(!allowedBella())bella=false;
  $("hand-count").textContent="("+v.ownCards.length+")";const sorted=v.ownCards.slice().sort($("sort").value==="rank"?rankSort:suitSort);
  const focused=document.activeElement?.dataset?.card;hand.replaceChildren();for(const c of sorted){let b=btn("",()=>{selected=selected===c?null:c;if(!allowedBella())bella=false;render()},"card-btn");b.dataset.card=c;b.setAttribute("aria-label",label(c));b.setAttribute("aria-pressed",String(selected===c));b.disabled=!active||!v.legal.cards.includes(c);b.append(cardImage(c));if(kittyVersion===v.version&&v.ownKitty.includes(c))b.classList.add("kitty-reveal");hand.append(b);if(focused===c&&!b.disabled)b.focus({preventScroll:true});}
  const set=(id,visible,enabled)=>{const b=$(id);b.hidden=!visible;b.disabled=!enabled};const bidding=v.phase==="bidding"&&v.activeSeat===human&&!modalKind&&clock.now()>=notBefore;
  set("call",v.phase==="bidding",bidding&&v.legal.call.length>0);set("pass",v.phase==="bidding",bidding&&v.legal.pass);
  set("play",v.phase==="playing",active&&v.legal.cards.includes(selected));set("announce",active&&v.legal.announceRun,active);set("show",active&&v.legal.runClaims.length>0,active);set("bella",active&&(v.legal.bellaCards.length>0||v.legal.bellaRunClaims.length>0),active&&allowedBella());
  set("continue",v.phase==="hand_complete"||v.phase==="redeal_pending",!modalKind);set("rematch",v.phase==="match_complete",!modalKind);$("last-trick").disabled=!v.lastTrick;
  for(const [id,b] of [["announce",declare],["show",claimRuns.length>0],["bella",bella]])$(id).setAttribute("aria-pressed",String(b));
  if(persistent){$("hint").hidden=settings?.mode!=="practice";$("hint").disabled=!(active||bidding);$("restart").hidden=false;$("save-indicator").textContent=host.warning()||(settings?.mode==="practice"?"Practice · saved locally":"Match · saved locally");}
  $("declaration-note").textContent=[declare?"Run announcement staged":null,claimRuns.length?claimRuns.length+" run(s) staged":null,bella?"Bella staged":null].filter(Boolean).join(" · ");
 }
 function schedule(){stop();if(dead||leaving||!v||modalKind)return;const wait=Math.max(0,notBefore-clock.now());
  if(v.phase==="trick_complete"){timer=clock.set(()=>{timer=null;submit("advance_trick",{},-1)},wait);return;}
  if((v.phase==="bidding"||v.phase==="playing")&&v.activeSeat!==human){timer=clock.set(()=>{timer=null;accept(host.bot())},wait);return;}
  if(wait>0&&(v.phase==="playing"||v.phase==="bidding"))timer=clock.set(()=>{timer=null;render()},wait);
 }
 function closeDialog(){if(!modalKind)return;if(persistent&&modalKind==="reveal")host.acknowledgeReveal();modalKind=null;modal.close();render();schedule();if(modalOrigin?.isConnected&&!modalOrigin.disabled)modalOrigin.focus({preventScroll:true});}
 function openDialog(kind,title,content,buttons){stop();modalOrigin=document.activeElement;modalKind=kind;$("modal-title").textContent=title;body.replaceChildren(...content);actions.replaceChildren(...buttons);if(!modal.open)modal.showModal();render();}
 const closeButton=()=>btn("Close",closeDialog);
 function cards(cs){const row=el("div","","dialog-cards");row.append(...cs.map(cardImage));return row;}
 function handResult(h){return [image(tarabishArt("banners/"+(banner[h.outcome]??"hand-complete.png")),outcomes[h.outcome]??h.outcome,"banner"),el("p",outcomes[h.outcome]??h.outcome),scoreTable([["Captured card points",h.card],["Last-trick bonus",h.bonus],["Run points",h.run],["Bella points",h.bella],["Earned totals",h.raw],["Awarded totals",h.award],["Match scores",h.scores]])]}
 function nextHand(){modalKind=null;if(modal.open)modal.close();accept(host.next());}
 function endDialog(){const h=snapshot.history.at(-1);if(v.phase==="redeal_pending"){openDialog("result","All players passed",[el("p","No points awarded. The dealer rotates for a fresh deal.")],[btn("Continue",nextHand,"primary")]);return;}
  const content=handResult(h);if(v.phase==="match_complete"){content.unshift(el("p",side(v.winnerTeam)+" wins the match.","team"+v.winnerTeam));openDialog("result","Match results",content,[btn("Rematch",start,"primary"),btn("Leave Table",exitNow),closeButton()]);}else openDialog("result","Hand results",content,[btn("Continue",nextHand,"primary")]);
 }
 function accept(r){if(!r.accepted){note("Action rejected: "+r.error);render();schedule();return;}const prior=v;resetSelection();snapshot=r.snapshot;v=snapshot.view;const events=r.events;const now=clock.now();notBefore=now;
  if(events.includes("call")){kittyVersion=v.version;note(names()[v.callerSeat]+" calls "+suitName[v.trump]+" — kitty revealed");notBefore=Math.max(notBefore,now+650);}
  if(events.includes("pass"))note(names()[v.bids.at(-1).seat]+" passes");
  if(events.includes("run_announced"))note(names()[v.currentTrick.at(-1).seat]+" calls a run");
  if(events.includes("bella"))note(names()[v.currentTrick.at(-1).seat]+" declares Bella (+20)");
  if(events.includes("trick_complete"))notBefore=Math.max(notBefore,now+1000);
  if((v.phase==="playing"||v.phase==="bidding")&&v.activeSeat!==human)notBefore=Math.max(notBefore,now+500);
  if(events.includes("bella"))notBefore=Math.max(notBefore,now+1000);
  render();
  if(v.phase==="hand_complete"||v.phase==="match_complete"||v.phase==="redeal_pending"){endDialog();return;}
  const publicBella=v.bellaExposed.slice(prior?.bellaExposed.length??0),runReveal=events.includes("run_resolved")&&v.runWinner!==null;
  if(publicBella.length||runReveal||events.includes("bella")){
    const content=[];if(runReveal){note(names()[v.runWinner]+" wins the run contest");content.push(el("p",names()[v.runWinner]+" wins the run contest"));for(const r of v.winningRuns){content.push(el("p",r.points+" points"),cards(r.cards));}}
    if(events.includes("bella"))content.push(image(tarabishArt("banners/bella-bells.png"),"Bella — 20 points","banner"));
    for(const x of publicBella)content.push(el("p",names()[x.seat]+" shows Bella"),cards(x.cards));
    if(content.length){openDialog("reveal","Declarations",content,[btn("OK",closeDialog,"primary")]);return;}
  }
  schedule();
 }
 function submit(type,payload,a=human){stop();accept(host.command(type,payload,a));}
 function start(){stop();if(modal.open)modal.close();modalKind=null;settings=prefs();storePrefs();snapshot=host.start(settings);v=snapshot.view;resetSelection();notes=[];kittyVersion=null;notBefore=clock.now()+(v.activeSeat===human?0:500);note(settings.mode==="practice"?"Practice match begins — use Hint on your turn.":"A new match begins");render();schedule();}
 function exitNow(){stop();leaving=true;if(!persistent&&v&&!["match_complete","abandoned"].includes(v.phase))host.command("abandon",{reason:"Player left table"},-1);modalKind=null;if(modal.open)modal.close();v=null;snapshot=null;resetSelection();$("game").hidden=true;$("setup").hidden=false;$("status").textContent=persistent?"Match paused. Resume from this device.":"You left the table.";refreshResume();leaving=false;$("start").focus();}
 function leave(){if(!v){$("status").textContent="Choose Start match to take your seat.";return;}openDialog("leave","Leave table?",[el("p","Leave this table? An unfinished local match is paused and can be resumed.")],[btn("Leave Table",exitNow),btn("Stay",closeDialog)]);}
 function tools(name){
  if(name==="rules"){const paragraphs=["Four seats form two partnerships. Each receives six visible cards and a concealed three-card kitty. The first call fixes trump; the dealer may be required to call.","Follow the led suit. If void, trump; if a higher trump can beat a trump already played, it must be played. There is no partner exception. Highest trump wins, otherwise highest led-suit card.","Trump order: J, 9, A, 10, K, Q, 8, 7, 6. Plain order: A, 10, K, Q, J, 9, 8, 7, 6. The last trick earns 10 extra points.","Call a run on your first play, show maximal runs on your second. Three consecutive cards score 20; four or more score 50. Highest class, top rank, then trump wins. Equal highest keys cancel all runs.","Bella is 20 for the trump King and Queen held by one player: declare when playing the second Bell or showing an eligible run. An optional first-Bell rule can be selected before a match.","Calling side must earn more than defenders. A bate awards all points to defenders; a half-bate awards only defenders’ own points. Match target 500; an exact tie continues.","Deal three packets of three clockwise beginning after the dealer. First two packets are visible before the call; the third is revealed privately after trump. The player after dealer leads; the winner of each trick leads the next. Rotate dealer each completed deal or redeal.","Trump points: J 20, 9 14, A 11, 10 10, K 4, Q 3; other trumps zero. Plain points: A 11, 10 10, K 4, Q 3, J 2; others zero. Nine tricks give 162 base points including the final trick bonus.","Optional forced-above-400: the leading team strictly above 400 must call at its last opportunity if no one has called. Four passes without a forced call produce a zero-point redeal.","Runs use rank order 6–7–8–9–10–J–Q–K–A, not trick strength. Show the complete maximal segment; disjoint segments may score independently. Only the unique winning player receives their claimed run points; equal best keys cancel even between partners.","Bella is awarded once and independently of runs and tricks. A second-turn run containing both bells may reveal Bella before both bells have been played. Omitted or late claims do not score.","Successful call: both teams keep their own raw points. Bate: callers get zero and defenders get all raw points. Half-bate: callers get zero and defenders keep their own raw points. Complete the whole hand before determining the winner; if either side reaches 500, the higher score wins unless tied."];
   openDialog("tool","Tarabish rules",paragraphs.map(x=>el("p",x)),[btn("Printable rules",()=>window.open("./rules.html","_blank","noopener")),closeButton()]);return;}
  if(name==="scores"){const hs=snapshot?.history??[];openDialog("tool","Score history",hs.length?hs.flatMap(h=>[el("h3","Hand "+h.handNumber),...handResult(h)]):[el("p","No settled hands yet.")],[closeButton()]);return;}
  if(name==="history"){const hs=host.archive();openDialog("tool","Completed match history",hs.length?hs.flatMap(h=>[el("h3",h.matchId+" · "+side(h.winner)),scoreTable([["Final scores",h.scores]]),el("p",h.hands.length+" completed deals")]):[el("p","No completed matches on this device.")],[closeButton()]);return;}
  if(name==="settings"){const nm=el("input");nm.maxLength=32;nm.value=$("name").value;nm.setAttribute("aria-label","Player name");const av=el("select");av.setAttribute("aria-label","Avatar");for(const [id,name] of avatars){let opt=el("option",name);opt.value=id;av.append(opt)}av.value=$("avatar").value;const sort=el("select");sort.setAttribute("aria-label","Hand sorting");for(const [id,name] of [["suit","Suit"],["rank","Rank"]]){let opt=el("option",name);opt.value=id;sort.append(opt)}sort.value=$("sort").value;
   const wrap=(name,input)=>{let l=el("label",name+" ","dialog-label");l.append(input);return l};const diff=el("select");diff.setAttribute("aria-label","Next match difficulty");for(const level of A.DIFFICULTIES){let opt=el("option",level[0].toUpperCase()+level.slice(1));opt.value=level;diff.append(opt)}diff.value=$("difficulty").value;
   openDialog("tool","Table settings",[wrap("Name",nm),wrap("Little Critters avatar",av),wrap("Sort hand",sort),wrap("Next match difficulty",diff),el("p","House rules and difficulty remain fixed during the current match.")],[btn("Apply",()=>{$("name").value=nm.value;$("avatar").value=av.value;$("sort").value=sort.value;$("difficulty").value=diff.value;if(settings){settings.name=nm.value.trim()||"You";settings.avatar=av.value;if(persistent)host.updateIdentity(settings);}avatarPreview();storePrefs();closeDialog()},"primary"),btn("Cancel",closeDialog)]);return;}
 }
 function avatarPreview(){$("avatar-preview").replaceChildren(image(AV($("avatar").value),"Selected Little Critters avatar"))}
 for(const [id,n] of avatars){let o=el("option",n);o.value=id;$("avatar").append(o);}avatarPreview();
 bind($("avatar"),"change",avatarPreview);bind($("start"),"click",newMatch);bind($("sort"),"change",()=>{storePrefs();render()});
 if(persistent){restorePrefs(host.preferences());refreshResume();for(const id of ["name","avatar","difficulty","mode","force-dealer","force-400","first-bella"])bind($(id),"change",storePrefs);bind($("resume"),"click",resume);bind($("restart"),"click",restart);bind($("hint"),"click",hint);}
 bind($("call"),"click",()=>{openDialog("call","Call Trump",[el("p","Select a suit from your six visible cards.")],v.legal.call.map(s=>btn(suitGlyph[s]+" "+suitName[s],()=>{closeDialog();submit("call",{suit:s})},"suit-choice")).concat(btn("Cancel",closeDialog)))});
 bind($("pass"),"click",()=>submit("pass",{}));bind($("play"),"click",()=>{if(!selected)return;const payload={card:selected};if(declare)payload.announceRun=true;if(claimRuns.length)payload.runs=clone(claimRuns);if(bella&&allowedBella())payload.bella=true;submit("play",payload)});
 bind($("announce"),"click",()=>{declare=!declare;render()});
 bind($("show"),"click",()=>{let list=v.legal.runClaims.map(r=>{let item=el("label","","dialog-label"),input=el("input");input.type="checkbox";input.checked=claimRuns.some(c=>JSON.stringify(c)===JSON.stringify(r.cards));item.append(input,document.createTextNode(" "+r.points+" points"),cards(r.cards));return{item,input,r};});openDialog("show","Show Run",list.map(x=>x.item),[btn("Stage selected runs",()=>{claimRuns=list.filter(x=>x.input.checked).map(x=>x.r.cards.slice());if(!allowedBella())bella=false;closeDialog()},"primary"),btn("Cancel",closeDialog)])});
 bind($("bella"),"click",()=>{if(allowedBella()){bella=!bella;render()}});
 bind($("last-trick"),"click",()=>{const t=v.lastTrick;if(t)openDialog("tool","Last Trick",[el("p",names()[t.winner]+" won "+t.points+" points"),...t.plays.map(p=>{let n=el("div","","dialog-cards");n.append(el("span",names()[p.seat]),cardImage(p.card));return n})],[closeButton()])});
 bind($("continue"),"click",nextHand);bind($("rematch"),"click",start);bind($("leave"),"click",leave);bind($("exit-link"),"click",e=>{if(v){e.preventDefault();leave()}});
 for(const b of root.querySelectorAll("[data-tool]"))bind(b,"click",()=>tools(b.dataset.tool));
 bind($("fullscreen"),"click",async()=>{try{if(document.fullscreenElement)await document.exitFullscreen();else if(root.requestFullscreen)await root.requestFullscreen();else throw Error("Fullscreen unavailable");}catch{$("status").textContent="Fullscreen is unavailable on this device."}});
 bind(document,"fullscreenchange",()=>{$("fullscreen").setAttribute("aria-pressed",String(!!document.fullscreenElement))});
 bind(modal,"cancel",e=>{e.preventDefault();if(modalKind==="result"&&v?.phase!=="match_complete")return;closeDialog()});
 return {destroy(){dead=true;stop();if(modal.open)modal.close();for(const f of listeners)f()},refresh(){if(v){snapshot=host.read();v=snapshot.view;render();schedule()}}};
}
