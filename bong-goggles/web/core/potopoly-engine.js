// PT-03 deterministic, wallet-free rules authority. Dice are supplied by a trusted caller.
import definitions from './potopoly-rules.json' with {type:'json'};
import cards from './potopoly-cards.json' with {type:'json'};
const freeze=x=>{if(x&&typeof x==='object'){for(const v of Object.values(x))freeze(v);Object.freeze(x);}return x;};
export const RULES=freeze(definitions),BOARD=RULES.board,CARDS=freeze(cards);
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
const emptyDebt=()=>({amount:0,from:-1,to:BANK,resume:'',move:0,origin:0,reason:'',source:0});
const emptyTrade=()=>({from:-1,to:-1,giveCash:0,takeCash:0,give:[],take:[],giveCards:[],takeCards:[]});
export function newGame(count,seed=0x4202026,matchId=`local-${seed}-${count}`){
 require(integer(count,RULES.minPlayers,RULES.maxPlayers),'PLAYER_COUNT');require(integer(seed,1,0xffffffff),'SEED');require(validMatchId(matchId),'MATCH');
 return {matchId,ledger:[],potBills:[0,0,0,0,0,0],version:RULES.version,seq:0,turn:0,round:1,phase:'roll',winner:-1,pot:0,players:Array.from({length:count},()=>({cash:RULES.startingCash,position:RULES.start,locked:false,attempts:0,bankrupt:false,skip:0})),assets:BOARD.map(()=>({owner:BANK,mortgaged:false,level:0})),dice:[0,0],streak:0,extra:false,auction:emptyAuction(count),debt:emptyDebt(),trade:emptyTrade(),deck:'',draws:[0,0],decks:shuffleDecks(seed),releaseOwners:[-1,-1],lastCard:0,cardExtra:0,payments:[]};
}
function next(s,i,allowed=()=>true){for(let d=1;d<=s.players.length;d++){let j=(i+d)%s.players.length;if(seat(s,j)&&allowed(j))return j;}return -1;}
function credit(s,to,amount){require(to!==POT,'LEDGER');if(to>=0)s.players[to].cash+=amount;}
function charge(s,to,amount,resume='end',move=0){
 require(integer(amount,1,1000000)&&to!==s.turn,'AMOUNT');
 const p=s.players[s.turn],d=makeDebt(s,s.turn,to,amount,resume,move);
 if(p.cash>=amount){settleTransfer(s,d,amount);if(move>0)advance(s,move);else s.phase=resume;}
 else{s.debt=d;s.phase='debt';}
}
function lock(s){const p=s.players[s.turn];p.position=RULES.lockup;p.locked=true;p.attempts=0;s.streak=0;s.extra=false;s.cardExtra=0;s.phase='end';}
export function rentDue(s,k,dice){
 require(integer(k,0,N-1)&&integer(dice,2,12),'RENT_INPUT');
 const b=BOARD[k],a=s.assets[k];if(b.id===0||a.owner<0||a.mortgaged)return 0;
 if(b.kind==='property')return b.rent[a.level]*(a.level===0&&ownGroup(s,a.owner,k)?RULES.completeGroupMultiplier:1);
 const count=BOARD.filter(x=>x.kind===b.kind&&s.assets[x.index].owner===a.owner).length;
 return b.kind==='network'?RULES.networkRent[count-1]:RULES.utilityMultiplier[count-1]*dice;
}
function land(s){const p=s.players[s.turn],b=BOARD[p.position],a=s.assets[b.index];s.phase='end';
 if(b.kind==='busted'){lock(s);return;}
 if(b.kind==='chill'){collectJackpot(s);return;}
 if(b.kind==='tax'){charge(s,POT,b.fee);return;}
 if(b.kind==='good-karma'||b.kind==='high-risk'){s.deck=b.kind;s.phase='card';return;}
 if(b.id>0){if(a.owner===BANK){s.phase='buy';return;}if(a.owner!==s.turn){const n=rentDue(s,b.index,s.dice[0]+s.dice[1]);if(n>0)charge(s,a.owner,n);}}
}
function advance(s,steps){const p=s.players[s.turn],old=p.position;for(let i=1;i<=steps;i++)if((old+i)%N===RULES.harvest)p.cash+=RULES.harvestBonus;p.position=(old+steps)%N;land(s);}
function complete(s){const alive=active(s);if(alive.length!==1)return false;s.winner=alive[0];s.turn=alive[0];s.phase='complete';s.extra=false;s.cardExtra=0;s.streak=0;s.debt=emptyDebt();s.payments=[];s.deck='';return true;}
function end(s){if(complete(s))return;const p=s.players[s.turn];
 if(!p.bankrupt&&!p.locked&&s.extra){s.extra=false;s.phase='roll';return;}
 while(!p.bankrupt&&!p.locked&&s.cardExtra>0){s.cardExtra--;s.extra=false;s.streak=0;s.dice=[0,0];s.round++;if(p.skip>0){p.skip--;continue;}s.phase='roll';return;}
 s.cardExtra=0;do{s.turn=next(s,s.turn);s.round++;const n=s.players[s.turn];if(!n.skip)break;n.skip--;}while(true);
 s.phase='roll';s.extra=false;s.streak=0;s.dice=[0,0];}
function auctionStep(s){const a=s.auction,candidates=active(s).filter(i=>!a.passed[i]&&i!==a.high);
 if(candidates.length===0){if(a.high>=0){s.players[a.high].cash-=a.bid;s.assets[a.space].owner=a.high;}s.auction=emptyAuction(s.players.length);s.phase='end';return;}
 a.actor=next(s,a.actor,i=>!a.passed[i]&&i!==a.high);}
function startAuction(s){const a=emptyAuction(s.players.length);a.space=s.players[s.turn].position;a.actor=s.turn;s.auction=a;s.phase='auction';}
function cash(s,i,n){require(s.players[i].cash>=n,'FUNDS');s.players[i].cash-=n;}
function management(s){return ['roll','end','debt'].includes(s.phase);}
function liquidatable(s,i){return BOARD.some(b=>owns(s,i,b.index)&&(!s.assets[b.index].mortgaged&&cleanGroup(s,b.index)||s.assets[b.index].level>0));}
function finishDebt(s){const d=s.debt;settleTransfer(s,d,d.amount);s.debt=emptyDebt();if(d.resume==='cards'){resolvePayments(s);return;}if(d.move){const p=s.players[s.turn];p.locked=false;p.attempts=0;advance(s,d.move);}else s.phase=d.resume;}
function validTrade(s,i,other,giveCash,takeCash,give,take,giveCards,takeCards){
 require(seat(s,other)&&other!==i&&integer(giveCash,0,1000000)&&integer(takeCash,0,1000000)&&Array.isArray(give)&&Array.isArray(take)&&give.length<=29&&take.length<=29,'TRADE');
 require(Array.isArray(giveCards)&&Array.isArray(takeCards)&&giveCards.length<=2&&takeCards.length<=2&&new Set([...giveCards,...takeCards]).size===giveCards.length+takeCards.length&&giveCards.every(id=>releaseSlot(id)>=0&&s.releaseOwners[releaseSlot(id)]===i)&&takeCards.every(id=>releaseSlot(id)>=0&&s.releaseOwners[releaseSlot(id)]===other),'TRADE_CARD');
 require(give.length+take.length+giveCards.length+takeCards.length+giveCash+takeCash>0&&new Set([...give,...take]).size===give.length+take.length,'TRADE');
 require(s.players[i].cash>=giveCash&&s.players[other].cash>=takeCash,'FUNDS');
 require(give.every(k=>owns(s,i,k)&&cleanGroup(s,k))&&take.every(k=>owns(s,other,k)&&cleanGroup(s,k)),'TRADE_ASSET');
}
function bankrupt(s){const d=s.debt,i=d.from,p=s.players[i];require(p.cash<d.amount&&!liquidatable(s,i),'LIQUIDATE_FIRST');settleTransfer(s,d,p.cash,true);p.bankrupt=true;p.locked=false;p.attempts=0;p.skip=0;
 for(let k=0;k<N;k++)if(owns(s,i,k)){const a=s.assets[k];a.owner=d.to>=0?d.to:BANK;a.level=0;if(a.owner===BANK)a.mortgaged=false;}
 for(const id of [5,22])if(s.releaseOwners[releaseSlot(id)]===i){s.releaseOwners[releaseSlot(id)]=d.to>=0?d.to:-1;if(d.to<0)s.decks[0].push(id);}
 s.debt=emptyDebt();s.payments=s.payments.filter(x=>x.from!==i&&x.to!==i);if(complete(s))return;
 if(i===s.turn){s.extra=false;s.cardExtra=0;s.streak=0;s.payments=[];end(s);}else resolvePayments(s);
}
export function applyCommand(previous,c){
 require(previous&&previous.version===RULES.version&&c&&typeof c==='object'&&!Array.isArray(c),'COMMAND');validateCardState(previous);validateLedger(previous);
 require(c.matchId===previous.matchId,'MATCH');require(c.seq===previous.seq,'STALE');require(previous.phase!=='complete','COMPLETE');
 require(seat(previous,c.actor),'ACTOR');const s=structuredClone(previous),i=c.actor,p=s.players[i],k=c.space;
 if(s.trade.from>=0){
  const t=s.trade;
  if(c.kind==='accept-trade'){require(i===t.to,'ACTOR');validTrade(s,t.from,t.to,t.giveCash,t.takeCash,t.give,t.take,t.giveCards,t.takeCards);s.players[t.from].cash+=t.takeCash-t.giveCash;s.players[t.to].cash+=t.giveCash-t.takeCash;for(const k of t.give)s.assets[k].owner=t.to;for(const k of t.take)s.assets[k].owner=t.from;for(const id of t.giveCards)s.releaseOwners[releaseSlot(id)]=t.to;for(const id of t.takeCards)s.releaseOwners[releaseSlot(id)]=t.from;}
  else{require(c.kind==='cancel-trade'&&(i===t.from||i===t.to),'TRADE_PENDING');}
  s.trade=emptyTrade();return finalize(s);
 }
 if(s.phase==='auction'){
  const a=s.auction;require(i===a.actor,'ACTOR');
  if(c.kind==='bid'){require(integer(c.amount,a.bid+RULES.auctionIncrement,p.cash),'BID');a.high=i;a.bid=c.amount;}
  else{require(c.kind==='pass','AUCTION');a.passed[i]=true;}
  auctionStep(s);return finalize(s);
 }
 require(i===(s.phase==='debt'?s.debt.from:s.turn),'ACTOR');
 switch(c.kind){
 case 'roll':{
  require(s.phase==='roll','PHASE');require(integer(c.d1,1,6)&&integer(c.d2,1,6),'DICE');s.dice=[c.d1,c.d2];const steps=c.d1+c.d2,doubles=c.d1===c.d2;
  if(p.locked){s.extra=false;s.streak=0;if(doubles){p.locked=false;p.attempts=0;advance(s,steps);}else{p.attempts++;if(p.attempts>=RULES.maxLockupAttempts){if(p.cash>=RULES.bail){p.locked=false;p.attempts=0;charge(s,POT,RULES.bail,'end',steps);}else charge(s,POT,RULES.bail,'end',steps);}else s.phase='end';}}
  else{s.streak=doubles?s.streak+1:0;s.extra=doubles;if(s.streak>=RULES.maxDoubles)lock(s);else advance(s,steps);}break;}
 case 'bail':require(s.phase==='roll'&&p.locked,'PHASE');settleTransfer(s,makeDebt(s,i,POT,RULES.bail,'end',0,'bail'),RULES.bail);p.locked=false;p.attempts=0;break;
 case 'buy':{require(s.phase==='buy','PHASE');const b=BOARD[p.position];require(b.id>0&&s.assets[b.index].owner===BANK,'ASSET');cash(s,i,b.price);s.assets[b.index].owner=i;s.phase='end';break;}
 case 'auction':require(s.phase==='buy','PHASE');startAuction(s);break;
 case 'draw-card':require(s.phase==='card','PHASE');require((c.card??0)===0,'CARD_SELECTION');drawCard(s);break;
 case 'use-release':require(s.phase==='roll'&&p.locked,'PHASE');{const slot=releaseSlot(c.card);require(slot>=0&&s.releaseOwners[slot]===i,'CARD_OWNER');s.releaseOwners[slot]=-1;s.decks[0].push(c.card);p.locked=false;p.attempts=0;}break;
 case 'end':require(s.phase==='end','PHASE');end(s);break;
 case 'settle':require(s.phase==='debt','PHASE');finishDebt(s);break;
 case 'bankrupt':require(s.phase==='debt','PHASE');bankrupt(s);break;
 case 'mortgage':{require(management(s)&&owns(s,i,k),'ASSET');const b=BOARD[k],a=s.assets[k];require(!a.mortgaged&&cleanGroup(s,k),'MORTGAGE');a.mortgaged=true;p.cash+=Math.floor(b.price/2);break;}
 case 'unmortgage':{require(management(s)&&owns(s,i,k),'ASSET');const b=BOARD[k],a=s.assets[k];require(a.mortgaged,'MORTGAGE');cash(s,i,Math.ceil(Math.floor(b.price/2)*(100+RULES.mortgageInterestPercent)/100));a.mortgaged=false;break;}
 case 'develop':case 'sell-development':{require(management(s)&&owns(s,i,k)&&ownGroup(s,i,k),'GROUP');const b=BOARD[k],a=s.assets[k],levels=group(b).map(j=>s.assets[j].level);
  if(c.kind==='develop'){require(a.level<RULES.maxDevelopment&&a.level===Math.min(...levels),'EVEN_BUILD');cash(s,i,b.development);a.level++;}
  else{require(a.level>0&&a.level===Math.max(...levels),'EVEN_BUILD');a.level--;p.cash+=Math.floor(b.development/2);}break;}
 case 'offer-trade':{require(management(s),'PHASE');const give=c.give??[],take=c.take??[],giveCash=c.giveCash??0,takeCash=c.takeCash??0;const giveCards=c.giveCards??[],takeCards=c.takeCards??[];validTrade(s,i,c.other,giveCash,takeCash,give,take,giveCards,takeCards);s.trade={from:i,to:c.other,giveCash,takeCash,give:[...give],take:[...take],giveCards:[...giveCards],takeCards:[...takeCards]};break;}
 default:fail('COMMAND');
 }
 return finalize(s);
}

const releaseSlot=id=>id===5?0:id===22?1:-1;
export function shuffleDecks(seed){
 require(integer(seed,1,0xffffffff),'SEED');let x=seed>>>0;const decks=[Array.from({length:32},(_,i)=>i+1),Array.from({length:32},(_,i)=>i+33)];
 for(const d of decks)for(let i=d.length-1;i>0;i--){x^=x<<13;x^=x>>>17;x^=x<<5;const j=(x>>>0)%(i+1);[d[i],d[j]]=[d[j],d[i]];}return decks;
}
function resolvePayments(s){s.phase='end';while(s.payments.length){const p=s.payments.shift();if(!seat(s,p.from)||(p.to>=0&&!seat(s,p.to)))continue;
 const d=makeDebt(s,p.from,p.to,p.amount,'cards',0);if(s.players[p.from].cash>=p.amount){settleTransfer(s,d,p.amount);}else{s.debt=d;s.phase='debt';return;}}}
function drawCard(s){
 const d=s.deck==='good-karma'?0:1;require(s.deck==='good-karma'||s.deck==='high-risk','DECK');require(s.decks[d].length>0,'DECK');
 const id=s.decks[d].shift(),card=CARDS[id-1],p=s.players[s.turn],i=s.turn;require(card&&card.deck===s.deck,'DECK');
 s.draws[d]++;s.lastCard=id;s.deck='';s.phase='end';
 if(card.effect==='release'){const slot=releaseSlot(id);require(s.releaseOwners[slot]===-1,'DECK');s.releaseOwners[slot]=i;return;}s.decks[d].push(id);
 const propertyCount=BOARD.filter(b=>b.kind==='property'&&owns(s,i,b.index)).length;
 let grow=0,complex=0;for(const b of BOARD)if(owns(s,i,b.index)){let n=s.assets[b.index].level;if(n===4)complex++;else grow+=n;}
 const amount=card.amount,development=grow*amount+complex*card.complex;
 const payment=(from,to,n)=>{if(n>0)s.payments.push({from,to,amount:n});};
 const moveTo=k=>advance(s,(k-p.position+N)%N||N);
 switch(card.effect){
 case 'collect':p.cash+=amount;break;
 case 'collect-property':p.cash+=propertyCount*amount;break;
 case 'collect-development':p.cash+=development;break;
 case 'pay':payment(i,POT,amount);resolvePayments(s);break;
 case 'pay-property':payment(i,POT,propertyCount*amount);resolvePayments(s);break;
 case 'pay-development':payment(i,POT,development);resolvePayments(s);break;
 case 'collect-each':case 'pay-each':for(let step=1;step<s.players.length;step++){const j=(i+step)%s.players.length;if(seat(s,j))payment(card.effect==='collect-each'?j:i,card.effect==='collect-each'?i:j,amount);}resolvePayments(s);break;
 case 'forward':advance(s,amount);break;
 case 'backward':p.position=(p.position-amount+N)%N;land(s);break;
 case 'advance-to':moveTo(amount);break;
 case 'next-network':for(let n=1;n<=N;n++)if(BOARD[(p.position+n)%N].kind==='network'){advance(s,n);break;}break;
 case 'harvest':p.position=RULES.harvest;p.cash+=RULES.harvestBonus;land(s);break;
 case 'lock':lock(s);break;
 case 'skip':p.skip++;break;
 case 'extra-turn':s.cardExtra++;break;
 default:fail('CARD_EFFECT');
 }
}
// Only authoritative persisted snapshots may be restored; this validates card/debt invariants,
// not identity or authorization. The exact deck order, held cards and unpaid queue are durable.
export function validateCardState(s){
 require(s&&s.version===RULES.version&&Array.isArray(s.players)&&integer(s.players.length,RULES.minPlayers,RULES.maxPlayers)&&seat(s,s.turn)&&Array.isArray(s.decks)&&s.decks.length===2&&Array.isArray(s.releaseOwners)&&s.releaseOwners.length===2&&Array.isArray(s.payments)&&s.payments.length<=s.players.length-1,'CARD_STATE');
 const seen=new Set();for(let d=0;d<2;d++){require(Array.isArray(s.decks[d]),'CARD_STATE');for(const id of s.decks[d]){require(integer(id,d*32+1,d*32+32)&&!seen.has(id),'CARD_STATE');seen.add(id);}}
 for(const id of [5,22]){const owner=s.releaseOwners[releaseSlot(id)];require(owner===-1||seat(s,owner),'CARD_STATE');if(owner>=0){require(!seen.has(id),'CARD_STATE');seen.add(id);}}require(seen.size===64,'CARD_STATE');
 require(integer(s.lastCard,0,64)&&integer(s.cardExtra,0,1000000)&&Array.isArray(s.draws)&&s.draws.length===2&&s.draws.every(n=>integer(n,0,Number.MAX_SAFE_INTEGER))&&s.players.every(p=>integer(p.skip,0,1000000)&&(!p.bankrupt||p.skip===0)),'CARD_STATE');
 require(s.phase==='card'?(s.deck==='good-karma'||s.deck==='high-risk')&&BOARD[s.players[s.turn].position].kind===s.deck:s.deck==='','CARD_STATE');
 const obligation=p=>seat(s,p.from)&&(p.to===POT||p.to===BANK||seat(s,p.to))&&p.from!==p.to&&integer(p.amount,1,1000000);
 require(s.phase==='debt'?obligation(s.debt)&&['end','cards'].includes(s.debt.resume)&&integer(s.debt.move,0,12)&&(s.debt.resume==='cards'?s.debt.move===0:s.debt.from===s.turn):s.debt.amount===0&&s.debt.from===-1,'CARD_STATE');
 require((!s.payments.length||s.phase==='debt'&&s.debt.resume==='cards')&&s.payments.every(obligation),'CARD_STATE');
 // Queued payments are tied to the resolved card and its original turn. A saved
 // queue cannot impersonate another debtor, duplicate a creditor, or repeat a payment.
 if(s.phase==='debt'&&s.debt.resume==='cards'){
  const c=CARDS[s.lastCard-1],queue=[s.debt,...s.payments];require(c,'CARD_STATE');
  if(c.effect==='collect-each'||c.effect==='pay-each'){
   const collect=c.effect==='collect-each';let prev=0;
   for(const q of queue){const other=collect?q.from:q.to;const distance=(other-s.turn+s.players.length)%s.players.length;
    require((collect?q.to===s.turn:q.from===s.turn)&&seat(s,other)&&distance>prev&&q.amount===c.amount,'CARD_STATE');prev=distance;}
  }else require(['pay','pay-development','pay-property'].includes(c.effect)&&queue.length===1&&s.debt.from===s.turn&&s.debt.to===POT&&(c.effect!=='pay'||s.debt.amount===c.amount),'CARD_STATE');
 }
 return true;
}
export function restoreGame(snapshot){
 const s=structuredClone(snapshot);validateCardState(s);validateLedger(s);
 require(Array.isArray(s.assets)&&s.assets.length===N&&integer(s.seq,0,Number.MAX_SAFE_INTEGER)&&integer(s.round,1,Number.MAX_SAFE_INTEGER)&&integer(s.pot,0,Number.MAX_SAFE_INTEGER)&&['roll','end','buy','auction','card','debt','complete'].includes(s.phase),'STATE');
 require(s.players.every(p=>integer(p.cash,0,Number.MAX_SAFE_INTEGER)&&integer(p.position,0,N-1)&&integer(p.attempts,0,RULES.maxLockupAttempts)&&typeof p.locked==='boolean'&&typeof p.bankrupt==='boolean'&&(!p.locked||p.position===RULES.lockup)&&(!p.bankrupt||(p.cash===0&&!p.locked))),'STATE');
 for(let k=0;k<N;k++){const a=s.assets[k];require(a&&integer(a.owner,-1,s.players.length-1)&&typeof a.mortgaged==='boolean'&&integer(a.level,0,RULES.maxDevelopment)&&(a.owner===BANK?!a.mortgaged&&a.level===0:seat(s,a.owner)&&BOARD[k].id>0)&&(!a.level||ownGroup(s,a.owner,k)),'STATE');}
 require(s.phase==='complete'?active(s).length===1&&s.winner===s.turn:active(s).length>=2&&s.winner===-1,'STATE');
 require(s.trade&&Array.isArray(s.trade.giveCards)&&Array.isArray(s.trade.takeCards),'STATE');if(s.trade.from>=0)validTrade(s,s.trade.from,s.trade.to,s.trade.giveCash,s.trade.takeCash,s.trade.give,s.trade.take,s.trade.giveCards,s.trade.takeCards);
 return s;
}

// PT-05: immutable-by-transition jackpot journal, using the approved physical bill values.
// All balances are integer game currency; the journal is part of authoritative state.
export const DENOMINATIONS=Object.freeze([500,100,25,10,5,1]);
const MAX_MONEY=Number.MAX_SAFE_INTEGER;
const validMatchId=id=>typeof id==='string'&&/^[A-Za-z0-9_-]{1,64}$/.test(id);
export function denominations(amount){
 require(integer(amount,0,MAX_MONEY),'AMOUNT');
 return DENOMINATIONS.map(n=>{const count=Math.floor(amount/n);amount-=count*n;return count;});
}
const billValue=b=>Array.isArray(b)&&b.length===6&&b.every(n=>integer(n,0,MAX_MONEY))?b.reduce((sum,n,i)=>sum+n*DENOMINATIONS[i],0):-1;
const sameBills=(a,b)=>Array.isArray(a)&&a.length===6&&a.every((n,i)=>n===b[i]);
const entryId=(s,origin,reason,source)=>s.matchId+':'+origin+':'+reason+':'+source;
function makeDebt(s,from,to,amount,resume,move,override=''){
 let reason='',source=0,origin=0;
 if(to===POT){origin=s.seq+1;
  if(override==='bail'||move>0){reason='bail';source=RULES.lockup;}
  else if(resume==='cards'){reason='high-risk';source=s.lastCard;}
  else{source=s.players[from].position;reason=source===2?'licensing':'tax';}
 }
 return {amount,from,to,resume,move,origin,reason,source};
}
function validCause(reason,source,due){
 if(!integer(due,1,1000000)||!integer(source,0,64))return false;
 if(reason==='bail')return source===RULES.lockup&&due===RULES.bail;
 if(reason==='licensing'||reason==='tax')return BOARD[source]?.kind==='tax'&&((source===2)===(reason==='licensing'))&&BOARD[source].fee===due;
 if(reason!=='high-risk'||source<33)return false;
 const c=CARDS[source-1];if(c.effect==='pay')return due===c.amount;
 if(c.effect==='pay-property')return due%c.amount===0&&due<=23*c.amount;
 if(c.effect==='pay-development'){for(let complexes=0;complexes<=23;complexes++){const rest=due-complexes*c.complex;if(rest>=0&&rest%c.amount===0&&rest/c.amount<=3*(23-complexes))return true;}}
 return false;
}
function settleTransfer(s,d,paid,insolvent=false){
 require(integer(paid,0,d.amount)&&((paid<d.amount)===insolvent),'LEDGER');
 cash(s,d.from,paid);
 if(d.to!==POT){credit(s,d.to,paid);return;}
 require(validCause(d.reason,d.source,d.amount)&&integer(d.origin,1,s.seq+1)&&integer(s.pot+paid,0,MAX_MONEY),'LEDGER');
 const bills=denominations(paid),id=entryId(s,d.origin,d.reason,d.source);
 require(!s.ledger.some(e=>e.id===id),'LEDGER');
 s.pot+=paid;s.potBills=s.potBills.map((n,i)=>n+bills[i]);
 s.ledger.push({id,seq:s.seq+1,origin:d.origin,actor:d.from,reason:d.reason,source:d.source,amount:paid,due:d.amount,writeOff:d.amount-paid,balance:s.pot,bills,status:insolvent?'bankrupt':'paid'});
}
function collectJackpot(s){
 const i=s.turn,p=s.players[i],amount=s.pot,origin=s.seq+1,id=entryId(s,origin,'chill',RULES.chill);
 require(p.position===RULES.chill&&integer(p.cash+amount,0,MAX_MONEY)&&!s.ledger.some(e=>e.id===id),'LEDGER');
 p.cash+=amount;s.ledger.push({id,seq:origin,origin,actor:i,reason:'chill',source:RULES.chill,amount,due:amount,writeOff:0,balance:0,bills:[...s.potBills],status:'collected'});
 s.pot=0;s.potBills=[0,0,0,0,0,0];
}
// Reconciliation derives balance and bill inventory from the full append-only journal.
// It also rejects already-posted debts and invalid source/obligation identities.
export function validateLedger(s){
 require(s&&validMatchId(s.matchId)&&integer(s.seq,0,MAX_MONEY)&&integer(s.pot,0,MAX_MONEY)&&Array.isArray(s.ledger)&&s.ledger.length<=2*s.seq,'LEDGER');
 let balance=0,bills=[0,0,0,0,0,0],last=0,perSeq=0;const ids=new Set();
 for(const e of s.ledger){
  require(e&&integer(e.seq,1,s.seq)&&e.seq>=last&&integer(e.origin,1,e.seq)&&integer(e.actor,0,s.players.length-1)&&integer(e.amount,0,MAX_MONEY)&&integer(e.due,0,MAX_MONEY)&&e.amount<=e.due&&e.writeOff===e.due-e.amount&&e.id===entryId(s,e.origin,e.reason,e.source)&&!ids.has(e.id),'LEDGER');
  perSeq=e.seq===last?perSeq+1:1;require(perSeq<=2,'LEDGER');last=e.seq;ids.add(e.id);
  if(e.reason==='chill'){
   require(e.source===RULES.chill&&e.seq===e.origin&&e.status==='collected'&&e.amount===balance&&e.due===balance&&sameBills(e.bills,bills),'LEDGER');balance=0;bills=[0,0,0,0,0,0];
  }else{
   require(validCause(e.reason,e.source,e.due)&&e.status===(e.amount===e.due?'paid':'bankrupt')&&sameBills(e.bills,denominations(e.amount))&&integer(balance+e.amount,0,MAX_MONEY),'LEDGER');balance+=e.amount;bills=bills.map((n,i)=>n+e.bills[i]);
  }
  require(e.balance===balance&&billValue(bills)===balance,'LEDGER');
 }
 require(s.pot===balance&&sameBills(s.potBills,bills),'LEDGER');
 const d=s.debt;require(d,'LEDGER');
 if(s.phase==='debt'&&d.to===POT){
  require(integer(d.origin,1,s.seq)&&validCause(d.reason,d.source,d.amount)&&!ids.has(entryId(s,d.origin,d.reason,d.source)),'LEDGER');
  if(d.resume==='cards')require(d.reason==='high-risk'&&d.source===s.lastCard,'LEDGER');
  else if(d.move>0)require(d.reason==='bail'&&s.players[d.from].locked,'LEDGER');
  else require((d.reason==='tax'||d.reason==='licensing')&&d.source===s.players[d.from].position,'LEDGER');
 }else require(d.origin===0&&d.reason===''&&d.source===0,'LEDGER');
 return true;
}
function finalize(s){s.seq++;validateLedger(s);return s;}
