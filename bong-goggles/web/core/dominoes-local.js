// Local-only authority; no claims of server verification or account history.
import {dominoesLegalView} from './dominoes-ui.js';
const tiles=()=>Array.from({length:7},(_,low)=>Array.from({length:7-low},(_,i)=>({low,high:low+i}))).flat();
const key=t=>t.low+':'+t.high;
const rank=t=>t.low===t.high?100+t.high:(t.low+t.high)*7+t.high;
const team=(c,s)=>c.partnerships?s%2:s;
const random=n=>{const a=new Uint32Array(1),limit=4294967296-4294967296%n;do{crypto.getRandomValues(a)}while(a[0]>=limit);return a[0]%n;};
function endsFor(c,board){
 let ends=[],spinner='',pip=0,occupied=0;
 for(const [i,p] of board.entries()){
  const a=p.reversed?p.tile.high:p.tile.low,b=p.reversed?p.tile.low:p.tile.high,d=a===b,spin=c.variant==='all-fives'&&d&&!spinner,id=p.id;
  if(i===0){
   if(spin){spinner=id;pip=a;for(let j=0;j<4;j++)ends.push({id:id+':s'+j,pip:a,contribution:0});}
   else ends.push({id:id+':a',pip:a,contribution:d?2*a:a},{id:id+':b',pip:b,contribution:d?0:b});
   continue;
  }
  const at=ends.findIndex(e=>e.id===p.endpoint);if(at<0||ends[at].pip!==a)throw Error('Invalid placement');
  const [old]=ends.splice(at,1);if(spinner&&old.id.startsWith(spinner+':s'))occupied++;
  if(i===1&&board[0].tile.low===board[0].tile.high&&c.variant!=='all-fives')for(const e of ends)if(e.id.startsWith('p1:'))e.contribution=2*e.pip;
  if(spin){spinner=id;pip=a;occupied=1;for(let j=0;j<3;j++)ends.push({id:id+':s'+j,pip:a,contribution:0});}
  else ends.push({id:id+':b',pip:b,contribution:d?2*b:b});
 }
 let assigned=false;for(const e of ends)if(spinner&&e.id.startsWith(spinner+':s')){e.contribution=occupied<2&&!assigned?2*pip:0;assigned=true;}
 return ends;
}
export function createLocalDominoes(config){
 const c={...config};
 if(!['block','draw','all-fives'].includes(c.variant)||![2,3,4].includes(c.seatCount)||typeof c.partnerships!=='boolean'||c.partnerships&&c.seatCount!==4||![50,100,150,200,250].includes(c.target))throw Error('Invalid configuration');
 let hands,stock,board,ends,turn,round=0,phase,winnerTeam=null,roundWinnerTeam=null,passes=0;
 const scores=Array(c.partnerships?2:c.seatCount).fill(0);
 function deal(opener){
  const deck=tiles();for(let i=deck.length-1;i>0;i--){const j=random(i+1);[deck[i],deck[j]]=[deck[j],deck[i]];}
  hands=Array.from({length:c.seatCount},()=>[]);const n=c.seatCount===2?7:5;
  for(let i=0;i<n;i++)for(const h of hands)h.push(deck.shift());
  stock=deck;board=[];ends=[];round++;phase='playing';passes=0;roundWinnerTeam=null;
  turn=opener;if(round===1){let best=-1;for(const [i,h] of hands.entries())for(const t of h)if(rank(t)>best){best=rank(t);turn=i;}}
 }
 function view(seat){return structuredClone({config:c,round,phase,turn,board,endpoints:ends,handCounts:hands.map(h=>h.length),boneyardCount:stock.length,scores,consecutivePasses:passes,winnerTeam,roundWinnerTeam,hand:seat===turn?hands[seat]??[]:[]});}
 function award(t,n){scores[t]+=n;if(scores[t]>=c.target){winnerTeam=t;phase='finished';turn=null;}}
 function settle(t,blocked){
  const totals=scores.map(()=>0);hands.forEach((h,i)=>{totals[team(c,i)]+=h.reduce((n,x)=>n+x.low+x.high,0);});
  let tied=false;if(blocked){t=totals.indexOf(Math.min(...totals));tied=totals.filter(n=>n===totals[t]).length>1;}
  let points=tied?0:totals.reduce((n,x,i)=>n+(i===t?0:x),0);if(blocked&&!tied)points=Math.max(0,points-totals[t]);
  if(c.variant==='all-fives')points=Math.floor((points+2)/5)*5;
  roundWinnerTeam=t;phase='round-over';turn=t;award(t,points);
 }
 function apply(seat,m){
  const legal=dominoesLegalView(view(seat),seat);
  if(!legal.some(x=>x.kind===m.kind&&x.endpoint===m.endpoint&&(!x.tile||m.tile&&key(x.tile)===key(m.tile))))throw Error('Illegal action');
  if(m.kind==='next-round')deal(seat);
  else if(m.kind==='draw'){hands[seat].push(stock.shift());passes=0;}
  else if(m.kind==='pass'){passes++;if(passes===c.seatCount)settle(0,true);else turn=(seat+1)%c.seatCount;}
  else{
   const t=hands[seat].find(x=>key(x)===key(m.tile));const e=ends.find(x=>x.id===m.endpoint);
   board.push({id:'p'+(board.length+1),tile:t,endpoint:m.endpoint,reversed:!!e&&e.pip!==t.low});hands[seat]=hands[seat].filter(x=>x!==t);ends=endsFor(c,board);passes=0;
   const n=ends.reduce((sum,x)=>sum+x.contribution,0);if(c.variant==='all-fives'&&n>0&&n%5===0)award(team(c,seat),n);
   if(phase!=='finished'){if(!hands[seat].length)settle(team(c,seat),false);else turn=(seat+1)%c.seatCount;}
  }
  const all=[...hands.flat(),...stock,...board.map(p=>p.tile)];if(all.length!==28||new Set(all.map(key)).size!==28)throw Error('Tile conservation');
  return view(seat);
 }
 deal(0);return {view,apply,actor:()=>turn};
}

 // Local computer policy consumes only a single seat's projection.
export function chooseLocalDominoes(v,seat,level){
 if(!['easy','medium','hard'].includes(level))throw Error('Invalid difficulty');
 const legal=dominoesLegalView(v,seat);if(!legal.length)throw Error('No legal move');
 if(legal.length===1)return legal[0];
 if(level==='easy')return legal[random(legal.length)];
 const seen=new Set([...v.hand,...v.board.map(p=>p.tile)].map(key));
 const unknown=tiles().filter(t=>!seen.has(key(t)));
 const matches=(t,ends)=>ends.some(e=>t.low===e.pip||t.high===e.pip);
 let best=-Infinity,selected=legal[0];
 for(const m of legal){
  if(m.kind!=='place')continue;
  const t=m.tile,e=v.endpoints.find(x=>x.id===m.endpoint);
  const ends=endsFor(v.config,[...v.board,{id:'p'+(v.board.length+1),tile:t,endpoint:m.endpoint,reversed:!!e&&e.pip!==t.low}]);
  const rest=v.hand.filter(x=>key(x)!==key(t));
  const sum=ends.reduce((n,x)=>n+x.contribution,0);
  const points=v.config.variant==='all-fives'&&sum%5===0?sum:0;
  let score=rest.length===0?10000:(t.low+t.high)*1.5+(t.low===t.high?4:0)+3*points+2.5*rest.filter(x=>matches(x,ends)).length;
  if(v.scores[team(v.config,seat)]+points>=v.config.target)score+=20000;
  const matching=unknown.filter(x=>matches(x,ends)).length;
  score-=matching*.6;
  if(level==='hard'){
   const next=(seat+1)%v.config.seatCount;let blocked=1;
   for(let i=0;i<v.handCounts[next];i++){if(i>=unknown.length-matching){blocked=0;break;}blocked*=(unknown.length-matching-i)/(unknown.length-i);}
   score+=(team(v.config,next)===team(v.config,seat)?-18:38)*blocked+4*rest.filter(x=>matches(x,ends)).length;
   if(rest.length<=2)score-=1.5*rest.reduce((n,x)=>n+x.low+x.high,0);
  }
  if(score>best){best=score;selected=m;}
 }
 return selected;
}
