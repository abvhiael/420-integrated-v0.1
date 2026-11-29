import {checkersPreviewState,checkersVisualActions} from './checkers-board.js';
const other=c=>c==='black'?'red':'black';
const key=s=>s.board.map(p=>p||'.').join('')+s.turn;
export function newLocalCheckers(){
 const state={...checkersPreviewState(),board:checkersPreviewState().board.map(p=>p.toLowerCase())};
 return {state,quiet:0,history:[key(state)],reason:null,offer:null};
}
export function localActions(game){return checkersVisualActions(game.state);}
export function localMove(game,move){
 const s=game.state;
 if(!move||move.type!=='move'||!localActions(game).some(m=>m.from===move.from&&m.to===move.to))throw Error('Illegal local Checkers move');
 const {from,to}=move,board=[...s.board],piece=board[from],man=piece===piece.toLowerCase(),capture=Math.abs((from>>3)-(to>>3))===2;
 board[from]='';board[to]=piece;
 if(capture)board[((from>>3)+(to>>3))/2*8+(from%8+to%8)/2]='';
 const crown=man&&(s.turn==='black'?to>=56:to<8);
 if(crown)board[to]=piece.toUpperCase();
 const next={...s,board,revision:s.revision+1,continuation:null};
 const reset=man||capture;
 let quiet=reset?0:game.quiet,history=reset?[]:[...game.history];
 if(capture&&!crown){
  next.continuation=to;
  if(checkersVisualActions(next).length)return {state:next,quiet:0,history:[],reason:null,offer:null};
 }
 next.continuation=null;next.turn=other(s.turn);
 if(!reset)quiet++;
 const k=key(next);history.push(k);
 let reason=null,winner=null;
 if(!checkersVisualActions(next).length){reason='no-legal-moves';winner=s.turn;}
 else if(history.filter(x=>x===k).length>=3)reason='threefold';
 else if(quiet>=80)reason='quiet-limit';
 if(reason)Object.assign(next,{phase:'finished',turn:null,winner});
 return {state:next,quiet,history,reason,offer:null};
}
export function localResign(game,color){
 if(game.state.phase!=='active'||!['black','red'].includes(color))throw Error('Invalid resignation');
 return {...game,offer:null,reason:'resignation',state:{...game.state,revision:game.state.revision+1,phase:'finished',turn:null,continuation:null,winner:other(color)}};
}
export function localAgreeDraw(game){
 if(game.state.phase!=='active'||game.state.continuation!==null)throw Error('Draw unavailable');
 return {...game,offer:null,reason:'agreement',state:{...game.state,revision:game.state.revision+1,phase:'finished',turn:null,continuation:null,winner:null}};
}
export function chooseLocalColor(color,random=Math.random){
 if(!['black','red','random'].includes(color))throw Error('Invalid player colour');
 return color==='random'?(random()<.5?'black':'red'):color;
}
function evaluate(game,color){
 const s=game.state;if(s.phase==='finished')return s.winner===null?0:s.winner===color?10000:-10000;
 let score=0;
 for(let i=0;i<64;i++){
  const p=s.board[i];if(!p)continue;
  const side=p.toLowerCase()==='b'?'black':'red',king=p===p.toUpperCase();
  const center=3.5-Math.abs(i%8-3.5),advance=side==='black'?i>>3:7-(i>>3);
  score+=(side===color?1:-1)*(king?175+center*2:100+advance*3+center*2);
 }
 return score;
}
export function chooseLocalComputer(game,difficulty,random=Math.random){
 if(!['easy','medium','hard'].includes(difficulty))throw Error('Invalid difficulty');
 const moves=localActions(game);if(!moves.length)return null;
 if(difficulty==='easy')return moves[Math.min(moves.length-1,Math.floor(random()*moves.length))];
 const color=game.state.turn;
 let nodes=0;const limit=difficulty==='hard'?12000:1500,depth=difficulty==='hard'?4:2;
 function search(g,d,alpha,beta){
  if(++nodes>limit||g.state.phase==='finished'||(d<=0&&g.state.continuation===null))return evaluate(g,color);
  const max=g.state.turn===color;let best=max?-Infinity:Infinity;
  for(const m of localActions(g)){
   const n=localMove(g,m),v=search(n,d-(n.state.turn===g.state.turn?0:1),alpha,beta);
   if(max){best=Math.max(best,v);alpha=Math.max(alpha,best);}else{best=Math.min(best,v);beta=Math.min(beta,best);}
   if(beta<=alpha||nodes>limit)break;
  }
  return Number.isFinite(best)?best:evaluate(g,color);
 }
 let best=moves[0],score=-Infinity;
 for(const m of moves){const n=localMove(game,m),v=search(n,depth-(n.state.turn===color?0:1),score,Infinity);if(v>score){score=v;best=m;}if(nodes>limit)break;}
 return best;
}
