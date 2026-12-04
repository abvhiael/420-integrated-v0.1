import {mountBackgammonBoard,validateBackgammonBoard} from './backgammon-interactive.js';
const asset='/assets/games/backgammon/';
const targets=[0,1,3,5,7,9,11,15],cubes=[1,2,4,8,16,32,64];
const int=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
const require=(ok)=>{if(!ok)throw new TypeError('Invalid Backgammon gameplay presentation');};
const colors=['Green','Ivory'];
export function backgammonMatchSummary(v){
 require(v&&targets.includes(v.target)&&int(v.game,1,30)&&int(v.rollNumber,1,8192)&&Array.isArray(v.scores)&&v.scores.length===2&&v.scores.every(n=>int(n,0,5760))&&Array.isArray(v.results));
 const done=v.phase==='finished'||v.phase==='next_game';
 require(v.results.length===v.game-1+Number(done));
 const totals=[0,0];
 for(const r of v.results){
  require(r&&int(r.winner,0,1)&&cubes.includes(r.cube)&&int(r.base,1,3)&&r.points===r.base*r.cube&&((r.kind==='drop'&&r.base===1)||r.kind===['normal','gammon','backgammon'][r.base-1]));
  totals[r.winner]+=r.points;
 }
 require(totals.every((n,i)=>n===v.scores[i]));
 const last=done?v.results.at(-1):null;
 require(!done||last);
 const pip=s=>v.position.points.reduce((sum,n,i)=>sum+Math.max(0,n*(s? -1:1))*(s?24-i:i+1),25*v.position.bar[s]);
 return {game:v.game,target:v.target,roll:v.rollNumber,scores:[...v.scores],results:structuredClone(v.results),last:structuredClone(last),players:colors.map((color,s)=>({color,pips:pip(s),bar:v.position.bar[s],off:v.position.off[s],remaining:15-v.position.off[s],active:!done&&v.turn===s,winner:v.phase==='finished'&&last?.winner===s}))};
}
export function mountBackgammonGameplay(root,initial){
 require(root&&typeof root.replaceChildren==='function'&&typeof initial.submitAction==='function');
 function validate(next){
  const s=validateBackgammonBoard(next.view,next.legal??[],next.seat,next.sequence);
  const summary=backgammonMatchSummary(s.view);
  const players=next.players??[];
  require(Array.isArray(players)&&players.length<=2);
  return {...s,summary,sessionStatus:next.sessionStatus??'active',winnerSeat:next.winnerSeat??null,players:[0,1].map(i=>{
   const p=players[i]??{};
   return {name:typeof p.name==='string'&&p.name.trim()?p.name.trim().slice(0,80):colors[i],
    avatar:int(p.avatar,1,25)?p.avatar:i+1,
    computer:p.kind==='computer',difficulty:['easy','medium','hard'].includes(p.difficulty)?p.difficulty:null,
    connection:['connected','disconnected'].includes(p.connection)?p.connection:'unknown'};
  })};
 }
 let state=validate(initial),destroyed=false;
 const doc=root.ownerDocument;
 const node=(tag,cls='',text='')=>{const e=doc.createElement(tag);if(cls)e.className=cls;e.textContent=text;return e;};
 const shell=node('section','bg-gameplay');shell.setAttribute('aria-label','Backgammon gameplay');
 const style=node('style','','.bg-gameplay{box-sizing:border-box;background:#24271f url('+asset+'bonggoggles-backgammon-wallpaper.png) center/cover;color:#fff;padding:clamp(8px,2vw,24px);border-radius:14px;max-width:100%;overflow:hidden}.bg-gameplay *{box-sizing:border-box}.bg-gameplay h2,.bg-gameplay h3,.bg-gameplay p{margin:0 0 6px}.bg-gameplay__match,.bg-gameplay__player,.bg-gameplay__board,.bg-gameplay__history{background:rgba(19,24,19,.92);padding:10px;border-radius:10px;min-width:0}.bg-gameplay__players{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin:8px 0}.bg-gameplay__player[data-active=true]{outline:2px solid #eac65a}.bg-gameplay__player h3{overflow-wrap:anywhere}.bg-gameplay__player img{width:44px;height:44px;object-fit:cover;border-radius:50%;float:left;margin-right:8px}.bg-gameplay__board svg{max-height:64vh;width:100%;height:auto}.bg-gameplay button{min-height:44px;margin:3px;padding:6px 10px;white-space:normal;color:#171a12;background:#e9e8d8;border:1px solid #87956c;border-radius:5px}.bg-gameplay button:focus-visible{outline:3px solid #ffe56a;outline-offset:2px}.bg-gameplay button[aria-pressed=true]{background:#eac65a}.bg-gameplay button:disabled{opacity:.55}.bg-gameplay__history{margin-top:8px}.bg-gameplay__history ol{padding-left:24px;margin:6px 0}.bg-gameplay__stats{display:flex;flex-wrap:wrap;gap:6px 12px;clear:both}.bg-gameplay__stats span{font-variant-numeric:tabular-nums}.bg-gameplay__notice{font-weight:700;color:#ffe18b}@media(max-width:480px){.bg-gameplay{padding:6px}.bg-gameplay__player{padding:6px}.bg-gameplay__player img{width:32px;height:32px}.bg-gameplay__board{padding:4px}}@media(forced-colors:active){.bg-gameplay__player[data-active=true]{outline:3px solid Highlight}.bg-gameplay button[aria-pressed=true]{border:3px solid Highlight}}');
 style.textContent+=' [data-bg-live] .bg-gameplay{background:#14221999;padding:4px;display:grid;grid-template-columns:minmax(0,1fr);gap:4px}[data-bg-live] .bg-gameplay__match{display:flex;align-items:center;flex-wrap:wrap;gap:4px 14px;padding:4px 8px}[data-bg-live] .bg-gameplay__match h2{display:none}[data-bg-live] .bg-gameplay__match p{margin:0}[data-bg-live] .bg-gameplay__players{margin:0;gap:6px}[data-bg-live] .bg-gameplay__player{padding:4px 8px;font-size:.8rem}[data-bg-live] .bg-gameplay__player img{width:40px!important;height:40px!important;max-width:40px!important;max-height:40px!important;object-fit:cover}[data-bg-live] .bg-gameplay__player h3{font-size:1rem;margin:0}[data-bg-live] .bg-gameplay__player p{margin:0}[data-bg-live] .bg-gameplay__stats{clear:none;gap:2px 8px}[data-bg-live] .bg-gameplay__board{padding:2px;background:transparent}[data-bg-live] .bg-gameplay__board svg{max-height:clamp(220px,calc(100dvh - 275px),700px);width:100%;height:auto}[data-bg-live] .bg-gameplay button{min-height:32px;margin:2px;padding:4px 8px}[data-bg-live] .bg-gameplay__history{max-height:70px;overflow:auto;margin:0;padding:4px 8px;font-size:.8rem}';
 const match=node('header','bg-gameplay__match'),panels=node('div','bg-gameplay__players'),board=node('div','bg-gameplay__board'),history=node('section','bg-gameplay__history');
 shell.append(style,match,panels,board,history);
 const avatarFiles=['01-mascot','02-bearded-beanie','03-bucket-hat','04-peace-sign-elder','05-purple-punk','06-locs-headband','07-cowboy','08-redhead-headphones','09-bearded-cap','10-silver-haired','11-rocker-headphones','12-goth-beanie','13-striped-beanie','14-hooded-woman','15-striped-beanie','16-silver-beard','17-purple-headphones','18-alien','19-bulldog','20-cat','21-bear','22-raven','23-skeleton','24-snowman','25-leprechaun'];
 avatarFiles[12]='13-wide-brim-elder';
 function render(){
  const {view:v,summary:s,seat,players}=state;
  const closed=['resigned','timed_out'].includes(state.sessionStatus);
  const status=closed?(state.winnerSeat===null?'Match closed':players[state.winnerSeat].name+' wins')+' · '+(state.sessionStatus==='resigned'?'resignation':'timeout'):v.phase==='finished'?players[s.last.winner].name+' wins '+(s.target?'the match':'the game'):v.phase==='next_game'?players[s.last.winner].name+' wins game '+s.game:v.phase==='cube_response'?players[v.cube.offer]?.name+' offers '+v.cube.value*2:players[v.turn]?.name+' to '+(v.phase==='roll'?'roll':'move');
  match.replaceChildren(node('h2','','Backgammon'),node('p','','Game '+s.game+' · '+(s.target?'Match to '+s.target:'Single game')+' · Roll '+s.roll),node('p','bg-gameplay__notice',status),node('p','','Cube '+v.cube.value+' · '+(v.cube.owner===-1?'Centered':players[v.cube.owner].name+' owns cube')+(v.crawford?' · Crawford — doubling disabled':'')));
  panels.replaceChildren();
  for(const i of [1-seat,seat]){
   const p=players[i],stats=s.players[i],card=node('article','bg-gameplay__player');card.dataset.active=String(!closed&&stats.active);card.dataset.seat=String(i);
   const image=node('img');image.src=asset+'backgammon-avatar-'+avatarFiles[p.avatar-1]+'.png';image.alt='';
   const name=node('h3','',p.name),role=node('p','',(i===seat?'You':'Opponent')+' · '+stats.color+(p.computer?' · Computer'+(p.difficulty?' ('+p.difficulty+')':''):' · '+(p.connection==='unknown'?'Connection unknown':p.connection)));
   const details=node('div','bg-gameplay__stats');
   for(const [label,value] of [['Score',s.scores[i]],['Pips',stats.pips],['On board/bar',stats.remaining],['Bar',stats.bar],['Off',stats.off]])details.append(node('span','',label+': '+value));
   card.append(image,name,role,node('p','',(closed?state.winnerSeat===i:stats.winner)?'Winner':closed?'Match ended':stats.active?'To move':'Waiting'),details);panels.append(card);
  }
  history.replaceChildren(node('h3','','Game results'));
  if(!s.results.length)history.append(node('p','','No completed games.'));
  else{const list=node('ol');for(const r of s.results)list.append(node('li','',players[r.winner].name+' — '+r.kind+' · '+r.points+' point'+(r.points===1?'':'s')+' (cube '+r.cube+')'));history.append(list);}
 }
 const controller=mountBackgammonBoard(board,{...state,submitAction:initial.submitAction});
 render();root.replaceChildren(shell);
 return Object.freeze({update(next){if(destroyed)return false;const candidate=validate({...next,seat:next.seat??state.seat,players:next.players??state.players.map(p=>({...p,kind:p.computer?'computer':'human'}))});if(candidate.sequence<state.sequence)return false;if(candidate.sequence===state.sequence){if(JSON.stringify(candidate.view)!==JSON.stringify(state.view)||candidate.seat!==state.seat||JSON.stringify(candidate.legal)!==JSON.stringify(state.legal)||JSON.stringify(candidate.players)===JSON.stringify(state.players))return false;state={...state,players:candidate.players};render();return true;}if(!controller.update(candidate))return false;state=candidate;render();return true;},destroy(){if(destroyed)return;destroyed=true;controller.destroy();root.replaceChildren();}});
}
