import {SUITS,DECK,createRound,applyAction,rematch} from './crazy-eights-engine.js';
import {crazyEightsView} from './crazy-eights-ui.js';
export const CE_LEVELS=Object.freeze(['easy','medium','hard']);
const rank=c=>c.split(':')[0],suit=c=>c.split(':')[1];
const seed32=()=>globalThis.crypto.getRandomValues(new Uint32Array(1))[0];
const choose=(xs,random)=>xs[Math.min(xs.length-1,Math.floor(random()*xs.length))];
const count=(cards,s)=>cards.filter(c=>rank(c)!=='8'&&suit(c)===s).length;
export function chooseCrazyEightsComputer(view,level,random=Math.random){
 if(!CE_LEVELS.includes(level)||view.turn!==view.seat||!['play','choose-suit'].includes(view.phase))throw Error('Invalid computer turn');
 const hand=view.hand,legal=view.legal;
 if(view.phase==='choose-suit'){
  const best=[...SUITS].sort((a,b)=>count(hand,b)-count(hand,a))[0];
  return {type:'choose-suit',suit:level==='easy'?choose(SUITS,random):best};
 }
 if(!legal.length)return {type:view.pendingDraw||view.stockCount||view.recyclable?'draw':'pass'};
 if(level==='easy')return {type:'play',card:choose(legal,random)};
 if(hand.length===1)return {type:'play',card:legal[0]};
 const normal=legal.filter(c=>rank(c)!=='8');
 if(level==='medium')return {type:'play',card:normal[0]??legal[0]};
 const next=(view.seat+(view.direction??1)+view.handCounts.length)%view.handCounts.length,urgent=view.handCounts[next]===1;
 const publicCards=new Set([...(view.publicDiscard??[]),...hand]);
 const unseen=s=>DECK.filter(c=>suit(c)===s&&rank(c)!=='8'&&!publicCards.has(c)).length;
 const score=c=>{
  const rest=hand.filter(x=>x!==c);
  const s=rank(c)==='8'?[...SUITS].sort((a,b)=>count(rest,b)-count(rest,a))[0]:suit(c);
  return 3*count(rest,s)+rest.filter(x=>rank(x)===rank(c)&&rank(c)!=='8').length*2-(rank(c)==='8'?5:0)-(urgent?unseen(s)*2:0);
 };
 return {type:'play',card:[...legal].sort((a,b)=>score(b)-score(a))[0]};
}
export function createCrazyEightsLocal({players,mode,seed=seed32(),nextSeed=seed32,random=Math.random}){
 if(mode!=='human'&&!CE_LEVELS.includes(mode))throw Error('Invalid local mode');
 let state=createRound({players,seed}),revealed=mode!=='human'?0:null;
 const names=Array.from({length:players},(_,i)=>({name:mode==='human'?'Player '+(i+1):i===0?'You':'Computer '+i+' · '+mode}));
 function project(){
  const seat=mode==='human'?(revealed??state.turn):0;
  const hidden=mode==='human'&&revealed===null;
  const v=crazyEightsView(state,seat);
  return {...v,players:names,hand:hidden?[]:v.hand,legal:hidden?[]:v.legal,phase:hidden&&state.phase!=='complete'?'handoff':v.phase,local:true};
 }
 function human(action){
  if(action.type==='rematch'){
   if(state.phase!=='complete')throw Error('Round not complete');
   state=rematch(state,nextSeed());revealed=mode==='human'?null:0;return project();
  }
  if(action.type==='reveal'){
   if(mode!=='human'||revealed!==null||state.phase==='complete')throw Error('Cannot reveal');
   revealed=state.turn;return project();
  }
  if(revealed===null||state.turn!==revealed)throw Error('Wrong actor');
  const old=state.turn;state=applyAction(state,revealed,action);
  if(mode==='human'&&(state.turn!==old||state.phase==='complete'))revealed=null;
  return project();
 }
 function botPending(){return mode!=='human'&&state.phase!=='complete'&&state.turn!==0;}
 return Object.freeze({view:project,human,botPending,conceal(){if(mode==='human')revealed=null;return project();},bot(){
  if(!botPending())throw Error('No computer turn');
  const seat=state.turn,v={...crazyEightsView(state,seat),publicDiscard:[...state.discard]};
  state=applyAction(state,seat,chooseCrazyEightsComputer(v,mode,random));return project();
 }});
}
