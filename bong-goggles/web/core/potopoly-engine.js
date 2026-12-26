// PT-03 deterministic, wallet-free rules authority. Dice are supplied by a trusted caller.
import definitions from './potopoly-rules.json' with {type:'json'};
const freeze=x=>{if(x&&typeof x==='object'){for(const v of Object.values(x))freeze(v);Object.freeze(x);}return x;};
export const RULES=freeze(definitions),BOARD=RULES.board;
const N=BOARD.length, BANK=-1,POT=-2;
const fail=code=>{throw Error(code);};
const require=(ok,code='ILLEGAL')=>{if(!ok)fail(code);};
const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
const active=s=>s.players.map((p,i)=>p.bankrupt?-1:i).filter(i=>i>=0);
const seat=(s,i)=>integer(i,0,s.players.length-1)&&!s.players[i].bankrupt;
const group=b=>BOARD.filter(x=>x.group===b.group&&x.kind==='property').map(x=>x.index);
const owns=(s,i,k)=>integer(k,0,N-1)&&BOARD[k].id>0&&s.assets[k].owner===i;
const ownGroup=(s,i,k)=>BOARD[k].kind==='property'&&group(BOARD[k]).every(j=>owns(s,i,j)&&!s.assets[j].mortgaged);
const cleanGroup=(s,k)=>BOARD[k].kind!=='property'||group(BOARD[k]).every(j=>s.assets[j].level===0);
const emptyAuction=n=>({space:-1,actor:-1,high:-1,bid:0,passed:Array(n).fill(false)});
const emptyDebt=()=>({amount:0,to:BANK,resume:'',move:0});
const emptyTrade=()=>({from:-1,to:-1,giveCash:0,takeCash:0,give:[],take:[]});
export function newGame(count){
 require(integer(count,RULES.minPlayers,RULES.maxPlayers),'PLAYER_COUNT');
 return {version:RULES.version,seq:0,turn:0,round:1,phase:'roll',winner:-1,pot:0,players:Array.from({length:count},()=>({cash:RULES.startingCash,position:RULES.start,locked:false,attempts:0,bankrupt:false})),assets:BOARD.map(()=>({owner:BANK,mortgaged:false,level:0})),dice:[0,0],streak:0,extra:false,auction:emptyAuction(count),debt:emptyDebt(),trade:emptyTrade(),deck:'',draws:[0,0]};
}
function next(s,i,allowed=()=>true){for(let d=1;d<=s.players.length;d++){let j=(i+d)%s.players.length;if(seat(s,j)&&allowed(j))return j;}return -1;}
function credit(s,to,amount){if(to===POT)s.pot+=amount;else if(to>=0)s.players[to].cash+=amount;}
function charge(s,to,amount,resume='end',move=0){
 require(integer(amount,1,1000000)&&to!==s.turn,'AMOUNT');
 const p=s.players[s.turn];if(p.cash>=amount){p.cash-=amount;credit(s,to,amount);if(move>0)advance(s,move);else s.phase=resume;}
 else{s.debt={amount,to,resume,move};s.phase='debt';}
}
function lock(s){const p=s.players[s.turn];p.position=RULES.lockup;p.locked=true;p.attempts=0;s.streak=0;s.extra=false;s.phase='end';}
export function rentDue(s,k,dice){
 require(integer(k,0,N-1)&&integer(dice,2,12),'RENT_INPUT');
 const b=BOARD[k],a=s.assets[k];if(b.id===0||a.owner<0||a.mortgaged)return 0;
 if(b.kind==='property')return b.rent[a.level]*(a.level===0&&ownGroup(s,a.owner,k)?RULES.completeGroupMultiplier:1);
 const count=BOARD.filter(x=>x.kind===b.kind&&s.assets[x.index].owner===a.owner).length;
 return b.kind==='network'?RULES.networkRent[count-1]:RULES.utilityMultiplier[count-1]*dice;
}
function land(s){const p=s.players[s.turn],b=BOARD[p.position],a=s.assets[b.index];s.phase='end';
 if(b.kind==='busted'){lock(s);return;}
 if(b.kind==='chill'){p.cash+=s.pot;s.pot=0;return;}
 if(b.kind==='tax'){charge(s,POT,b.fee);return;}
 if(b.kind==='good-karma'||b.kind==='high-risk'){s.deck=b.kind;s.phase='card';return;}
 if(b.id>0){if(a.owner===BANK){s.phase='buy';return;}if(a.owner!==s.turn){const n=rentDue(s,b.index,s.dice[0]+s.dice[1]);if(n>0)charge(s,a.owner,n);}}
}
function advance(s,steps){const p=s.players[s.turn],old=p.position;for(let i=1;i<=steps;i++)if((old+i)%N===RULES.harvest)p.cash+=RULES.harvestBonus;p.position=(old+steps)%N;land(s);}
function end(s){const alive=active(s);if(alive.length===1){s.winner=alive[0];s.turn=alive[0];s.phase='complete';s.extra=false;s.streak=0;return;}
 if(s.extra&&!s.players[s.turn].bankrupt&&!s.players[s.turn].locked){s.extra=false;s.phase='roll';return;}
 s.turn=next(s,s.turn);s.round++;s.phase='roll';s.extra=false;s.streak=0;s.dice=[0,0];}
function auctionStep(s){const a=s.auction,candidates=active(s).filter(i=>!a.passed[i]&&i!==a.high);
 if(candidates.length===0){if(a.high>=0){s.players[a.high].cash-=a.bid;s.assets[a.space].owner=a.high;}s.auction=emptyAuction(s.players.length);s.phase='end';return;}
 a.actor=next(s,a.actor,i=>!a.passed[i]&&i!==a.high);}
function startAuction(s){const a=emptyAuction(s.players.length);a.space=s.players[s.turn].position;a.actor=s.turn;s.auction=a;s.phase='auction';}
function cash(s,i,n){require(s.players[i].cash>=n,'FUNDS');s.players[i].cash-=n;}
function management(s){return ['roll','end','debt'].includes(s.phase);}
function liquidatable(s,i){return BOARD.some(b=>owns(s,i,b.index)&&(!s.assets[b.index].mortgaged&&cleanGroup(s,b.index)||s.assets[b.index].level>0));}
function finishDebt(s){const d=s.debt;require(s.players[s.turn].cash>=d.amount,'FUNDS');cash(s,s.turn,d.amount);credit(s,d.to,d.amount);s.debt=emptyDebt();if(d.move){const p=s.players[s.turn];p.locked=false;p.attempts=0;advance(s,d.move);}else s.phase=d.resume;}
function validTrade(s,i,other,giveCash,takeCash,give,take){
 require(seat(s,other)&&other!==i&&integer(giveCash,0,1000000)&&integer(takeCash,0,1000000)&&Array.isArray(give)&&Array.isArray(take)&&give.length<=29&&take.length<=29,'TRADE');
 require(give.length+take.length+giveCash+takeCash>0&&new Set([...give,...take]).size===give.length+take.length,'TRADE');
 require(s.players[i].cash>=giveCash&&s.players[other].cash>=takeCash,'FUNDS');
 require(give.every(k=>owns(s,i,k)&&cleanGroup(s,k))&&take.every(k=>owns(s,other,k)&&cleanGroup(s,k)),'TRADE_ASSET');
}
function bankrupt(s){const i=s.turn,p=s.players[i],d=s.debt;require(p.cash<d.amount&&!liquidatable(s,i),'LIQUIDATE_FIRST');credit(s,d.to,p.cash);p.cash=0;p.bankrupt=true;p.locked=false;p.attempts=0;
 for(let k=0;k<N;k++)if(owns(s,i,k)){const a=s.assets[k];a.owner=d.to>=0?d.to:BANK;a.level=0;if(a.owner===BANK)a.mortgaged=false;}
 // owns() does not depend on player active status; all collateral is transferred.
 s.debt=emptyDebt();s.extra=false;s.streak=0;end(s);}
export function applyCommand(previous,c){
 require(previous&&previous.version===RULES.version&&c&&typeof c==='object'&&!Array.isArray(c),'COMMAND');
 require(c.seq===previous.seq,'STALE');require(previous.phase!=='complete','COMPLETE');
 require(seat(previous,c.actor),'ACTOR');const s=structuredClone(previous),i=c.actor,p=s.players[i],k=c.space;
 if(s.trade.from>=0){
  const t=s.trade;
  if(c.kind==='accept-trade'){require(i===t.to,'ACTOR');validTrade(s,t.from,t.to,t.giveCash,t.takeCash,t.give,t.take);s.players[t.from].cash+=t.takeCash-t.giveCash;s.players[t.to].cash+=t.giveCash-t.takeCash;for(const k of t.give)s.assets[k].owner=t.to;for(const k of t.take)s.assets[k].owner=t.from;}
  else{require(c.kind==='cancel-trade'&&(i===t.from||i===t.to),'TRADE_PENDING');}
  s.trade=emptyTrade();s.seq++;return s;
 }
 if(s.phase==='auction'){
  const a=s.auction;require(i===a.actor,'ACTOR');
  if(c.kind==='bid'){require(integer(c.amount,a.bid+RULES.auctionIncrement,p.cash),'BID');a.high=i;a.bid=c.amount;}
  else{require(c.kind==='pass','AUCTION');a.passed[i]=true;}
  auctionStep(s);s.seq++;return s;
 }
 require(i===s.turn,'ACTOR');
 switch(c.kind){
 case 'roll':{
  require(s.phase==='roll','PHASE');require(integer(c.d1,1,6)&&integer(c.d2,1,6),'DICE');s.dice=[c.d1,c.d2];const steps=c.d1+c.d2,doubles=c.d1===c.d2;
  if(p.locked){s.extra=false;s.streak=0;if(doubles){p.locked=false;p.attempts=0;advance(s,steps);}else{p.attempts++;if(p.attempts>=RULES.maxLockupAttempts){if(p.cash>=RULES.bail){p.locked=false;p.attempts=0;charge(s,POT,RULES.bail,'end',steps);}else charge(s,POT,RULES.bail,'end',steps);}else s.phase='end';}}
  else{s.streak=doubles?s.streak+1:0;s.extra=doubles;if(s.streak>=RULES.maxDoubles)lock(s);else advance(s,steps);}break;}
 case 'bail':require(s.phase==='roll'&&p.locked,'PHASE');cash(s,i,RULES.bail);credit(s,POT,RULES.bail);p.locked=false;p.attempts=0;break;
 case 'buy':{require(s.phase==='buy','PHASE');const b=BOARD[p.position];require(b.id>0&&s.assets[b.index].owner===BANK,'ASSET');cash(s,i,b.price);s.assets[b.index].owner=i;s.phase='end';break;}
 case 'auction':require(s.phase==='buy','PHASE');startAuction(s);break;
 case 'ack-card':require(s.phase==='card','PHASE');s.draws[s.deck==='good-karma'?0:1]++;s.deck='';s.phase='end';break; // PT-04 supplies actual card effects; core-only harness acknowledgement.
 case 'end':require(s.phase==='end','PHASE');end(s);break;
 case 'settle':require(s.phase==='debt','PHASE');finishDebt(s);break;
 case 'bankrupt':require(s.phase==='debt','PHASE');bankrupt(s);break;
 case 'mortgage':{require(management(s)&&owns(s,i,k),'ASSET');const b=BOARD[k],a=s.assets[k];require(!a.mortgaged&&cleanGroup(s,k),'MORTGAGE');a.mortgaged=true;p.cash+=Math.floor(b.price/2);break;}
 case 'unmortgage':{require(management(s)&&owns(s,i,k),'ASSET');const b=BOARD[k],a=s.assets[k];require(a.mortgaged,'MORTGAGE');cash(s,i,Math.ceil(Math.floor(b.price/2)*(100+RULES.mortgageInterestPercent)/100));a.mortgaged=false;break;}
 case 'develop':case 'sell-development':{require(management(s)&&owns(s,i,k)&&ownGroup(s,i,k),'GROUP');const b=BOARD[k],a=s.assets[k],levels=group(b).map(j=>s.assets[j].level);
  if(c.kind==='develop'){require(a.level<RULES.maxDevelopment&&a.level===Math.min(...levels),'EVEN_BUILD');cash(s,i,b.development);a.level++;}
  else{require(a.level>0&&a.level===Math.max(...levels),'EVEN_BUILD');a.level--;p.cash+=Math.floor(b.development/2);}break;}
 case 'offer-trade':{require(management(s),'PHASE');const give=c.give??[],take=c.take??[],giveCash=c.giveCash??0,takeCash=c.takeCash??0;validTrade(s,i,c.other,giveCash,takeCash,give,take);s.trade={from:i,to:c.other,giveCash,takeCash,give:[...give],take:[...take]};break;}
 default:fail('COMMAND');
 }
 s.seq++;return s;
}
