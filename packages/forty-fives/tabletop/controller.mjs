import * as E from '../engine.mjs';
import {playBotTurn} from '../bot.mjs';
export const timing=Object.freeze({bot:500,trick:1000,deal:650});
export function createTable({config,difficulty,botSeed=0,notify,clock={set:(f,t)=>setTimeout(f,t),clear:id=>clearTimeout(id)}}){
 let state=E.createGame(config),stage='idle',paused=false,disposed=false,timer=null,epoch=0,visible=[],announcement='',history=[],handEvents=[],summary=null;
 function cancel(){epoch++;if(timer!==null)clock.clear(timer);timer=null;}
 function view(){
  const legal=stage==='human'?E.legalActions(state):[];
  return {stage,paused,seatCount:state.config.seats,teams:[...state.teams],scores:[...state.scores],dealer:state.dealer,active:state.active,handNo:state.handNo,trump:state.trump,turned:state.turned,own:[...state.hands[0]],counts:state.hands.map(h=>h.length),trick:visible.map(p=>({...p})),tricks:state.tricks.length,legal,options:state.config.options,announcement,history:[...history],summary,winners:[...state.winners]};
 }
 const emit=()=>{if(!disposed)notify(view());};
 function later(ms,fn){cancel();if(paused||disposed)return;const id=epoch;timer=clock.set(()=>{if(disposed||paused||id!==epoch)return;timer=null;fn();},ms);}
 function deal(){state=E.dispatch(state,E.legalActions(state)[0]);visible=[];handEvents=[];summary=null;stage='dealing';announcement='Dealing five cards to each player';emit();schedule();}
 function transition(next){
  state=next;handEvents.push(...state.events);
  const tr=state.events.find(e=>e.type==='trick'),bonus=state.events.find(e=>e.type==='highest-trump');
  if(tr){
   visible=state.tricks.at(-1).plays.map(p=>({...p}));stage='hold';
   announcement=(tr.winner===0?'You win':'Computer '+tr.winner+' wins')+' trick '+tr.number+(bonus?' • Highest trump: '+bonus.card+' — side '+(bonus.side+1):'');emit();schedule();return;
  }
  visible=state.current.map(p=>({...p}));route();
 }
 function route(){
  cancel();
  if(state.phase==='hand-settlement'||state.phase==='complete'){
   const counts=state.scores.map(()=>0);state.tricks.forEach(t=>counts[state.teams[t.winner]]++);
   const credits=state.scores.map(()=>0),awards=state.scores.map(()=>0);
   for(const e of state.ledger.filter(e=>e.hand===state.handNo))e.credited.forEach((v,i)=>{credits[i]+=v;awards[i]+=e.award[i]});
   const bonus=handEvents.find(e=>e.type==='highest-trump')??null;
   summary={hand:state.handNo,counts,credits,awards,bonus:bonus?{card:bonus.card,side:bonus.side}:null,scores:[...state.scores],winners:[...state.winners]};
   history.push(summary);stage=state.phase==='complete'?'game-summary':'hand-summary';
   announcement=stage==='game-summary'?'Match complete':'Hand complete';emit();return;
  }
  stage=state.active===0?'human':'bot';
  announcement=state.phase==='rob'?(state.active===0?'You may exchange one card for the revealed trump.':'Computer '+state.active+' is considering the exchange.'):(state.active===0?'Your turn':'Computer '+state.active+' to play');
  emit();schedule();
 }
 function schedule(){
  if(paused||disposed)return;
  if(stage==='dealing')later(timing.deal,route);
  if(stage==='hold')later(timing.trick,()=>{visible=[];route();});
  if(stage==='bot')later(timing.bot,()=>transition(playBotTurn(state,difficulty,botSeed)));
 }
 function human(type,card){
  if(disposed||paused||stage!=='human')return false;
  const a=E.legalActions(state).find(x=>x.type===type&&x.card===card);
  if(!a)return false;transition(E.dispatch(state,a));return true;
 }
 function acknowledge(){
  if(disposed||paused)return false;
  if(stage==='hand-summary'){state=E.dispatch(state,E.legalActions(state)[0]);deal();return true;}
  if(stage==='game-summary'){stage='finished';emit();return true;}return false;
 }
 return Object.freeze({start(){if(stage!=='idle'||disposed)return;deal();},view,human,acknowledge,pause(){if(disposed||paused)return;paused=true;cancel();},resume(){if(disposed||!paused)return;paused=false;schedule();},dispose(){disposed=true;cancel();}});
}
