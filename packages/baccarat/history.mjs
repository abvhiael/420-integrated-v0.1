// BAC-10: pure retrospective projections, never a selection or dealing authority.
import {cardValue,bankerDraws} from './engine.mjs';
import {historyReceipts,quote} from './chips.mjs';
const outcomes=['PLAYER','BANKER','TIE'],safe=(n,min=0,max=Number.MAX_SAFE_INTEGER)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
const sum=cs=>cs.reduce((n,c)=>n+cardValue(c.rank),0)%10;
const validCard=c=>c&&Object.keys(c).length===2&&['C','D','H','S'].includes(c.suit)&&['A','2','3','4','5','6','7','8','9','10','J','Q','K'].includes(c.rank);
export function validateHistory(rows){
 if(!Array.isArray(rows))throw Error('Invalid history');
 let last=0,g=0;
 return rows.map(x=>{
  if(!x||!safe(x.roundNo,1)||x.roundNo<=last||!safe(x.generation)||x.generation&&x.generation<g||!Array.isArray(x.player)||!Array.isArray(x.banker)||![x.player,x.banker].every(h=>h.length>=2&&h.length<=3&&h.every(validCard)))throw Error('Invalid historical round');
  last=x.roundNo;g=Math.max(g,x.generation);
  const p=sum(x.player.slice(0,2)),b=sum(x.banker.slice(0,2)),natural=p>=8||b>=8,pdraw=!natural&&p<=5,bdraw=!natural&&bankerDraws(b,pdraw?cardValue(x.player[2]?.rank):null);
  const pt=sum(x.player),bt=sum(x.banker),outcome=pt===bt?'TIE':pt>bt?'PLAYER':'BANKER',r=x.result;
  if(x.player.length!==(pdraw?3:2)||x.banker.length!==(bdraw?3:2)||!r||r.playerTotal!==pt||r.bankerTotal!==bt||r.outcome!==outcome||r.natural!==natural||r.cardsDealt!==x.player.length+x.banker.length)throw Error('Invalid historical result');
  let own;
  if(x.own!==undefined){const o=x.own;if(!o||!safe(o.stakeMinor)||o.stakeMinor%100||!safe(o.balanceMinor)||!Number.isSafeInteger(o.netMinor)||!(o.stakeMinor?outcomes.includes(o.selection):o.selection===''))throw Error('Invalid historical accounting');const net=quote(o.stakeMinor?o.selection:null,outcome,o.stakeMinor).netMinor;if(net!==o.netMinor||!safe(o.balanceMinor-net)||o.balanceMinor-net<o.stakeMinor)throw Error('Invalid historical net');own={selection:o.selection,stakeMinor:o.stakeMinor,netMinor:o.netMinor,balanceMinor:o.balanceMinor};}
  return {roundNo:x.roundNo,generation:x.generation,player:x.player.map(c=>({...c})),banker:x.banker.map(c=>({...c})),result:{playerTotal:pt,bankerTotal:bt,outcome,natural,cardsDealt:r.cardsDealt},...(own?{own}:{}),...(safe(x.settledAtMs,1)?{settledAtMs:x.settledAtMs}:{})};
 });
}
// Six-row road placement. Keep logical streak lengths separate from physical
// dragon tails; a collision or bottom edge turns the streak to the right.
export function placeStreaks(marks){
 const grid=new Set(),cells=[];let head=-1,previous=null,col=0,row=0,tail=false;
 for(const mark of marks){
  if(mark.kind!==previous){head++;while(grid.has(head+':0'))head++;col=head;row=0;tail=false;}
  else if(!tail&&row<5&&!grid.has(col+':'+(row+1))){row++;}
  else{tail=true;col++;while(grid.has(col+':'+row))col++;}
  grid.add(col+':'+row);cells.push({...mark,col,row});previous=mark.kind;
 }
 return cells;
}
export function roads(outcomes){
 if(!Array.isArray(outcomes)||outcomes.some(x=>!['PLAYER','BANKER','TIE'].includes(x)))throw Error('Invalid road outcome');
 const bead=outcomes.map((kind,i)=>({kind,round:i+1,col:Math.floor(i/6),row:i%6}));
 const logical=[],marks=[],derived=[[],[],[]];let leading=0;
 for(let i=0;i<outcomes.length;i++){
  const kind=outcomes[i];if(kind==='TIE'){if(marks.length)marks.at(-1).ties++;else leading++;continue;}
  if(!logical.length||logical.at(-1).kind!==kind)logical.push({kind,length:0});
  const c=logical.length-1,depth=logical[c].length++;
  marks.push({kind,round:i+1,ties:leading,logicalColumn:c,logicalRow:depth});leading=0;
  for(let k=1;k<=3;k++){
   let regular;
   if(depth===0){if(c<=k)continue;regular=logical[c-1].length===logical[c-k-1].length;}
   else{if(c<k)continue;const n=logical[c-k].length;regular=(depth<n)===((depth-1)<n);}
   derived[k-1].push({kind:regular?'RED':'BLUE',round:i+1});
  }
 }
 return {bead,big:marks.length?placeStreaks(marks):leading?[{kind:'TIE',col:0,row:0,ties:leading,round:1}]:[],eye:placeStreaks(derived[0]),small:placeStreaks(derived[1]),cockroach:placeStreaks(derived[2])};
}
export function statistics(rows){
 const out={rounds:0,PLAYER:0,BANKER:0,TIE:0,naturalRounds:0,playerNatural8:0,playerNatural9:0,bankerNatural8:0,bankerNatural9:0,ownRounds:0,selected:0,wins:0,losses:0,pushes:0,abstentions:0,netMinor:0,stakeMinor:0};
 for(const r of rows){out.rounds++;out[r.result.outcome]++;if(r.result.natural){out.naturalRounds++;for(const [h,key] of [[r.player,'player'],[r.banker,'banker']]){const n=sum(h.slice(0,2));if(n>=8)out[key+'Natural'+n]++;}}if(r.own){out.ownRounds++;out.netMinor+=r.own.netMinor;out.stakeMinor+=r.own.stakeMinor;if(!r.own.stakeMinor)out.abstentions++;else{out.selected++;if(r.own.netMinor>0)out.wins++;else if(r.own.netMinor<0)out.losses++;else out.pushes++;}}}
 return out;
}
// Local history is reconstructed from the already-validated ledger, including
// all completed shoes; never persist a second independent round authority.
export function localHistory(ledger){
 const receipts=historyReceipts(ledger),out=[];let i=0;
 for(const a of ledger.events)if(a.type==='SETTLE'){
  const p=a.proof,receipt=receipts[i++];if(receipt.roundId!==p.roundId)throw Error('History receipt mismatch');
  out.push({roundNo:Number(p.roundId.split(':').at(-1)),generation:Number(p.shoeId.split(':').at(-1)),player:p.player.map(({rank,suit})=>({rank,suit})),banker:p.banker.map(({rank,suit})=>({rank,suit})),result:p.result,own:{selection:receipt.selection??'',stakeMinor:receipt.stakeMinor,netMinor:receipt.netMinor,balanceMinor:receipt.balanceMinor}});
 }
 return validateHistory(out);
}
