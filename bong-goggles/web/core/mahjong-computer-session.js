// MJ-5 adapter: a fixed human seat, three computer seats, one authoritative local match.
import {createLocalMahjong} from './mahjong-local.js';
import {computerObservation} from './mahjong-computer-view.js';
import {DIFFICULTIES,fallbackAction} from './mahjong-computer.js';
import {WINDS,tile} from './mahjong-wall.js';
import {canonicalEngineJSON} from './mahjong-parity.js';
export const computerSaveKey=d=>'bonggoggles.mahjong.computer.v1.'+d;
const names=['You','Computer 1','Computer 2','Computer 3'];
export function createComputerMahjong(difficulty='medium',options={}){
 if(!DIFFICULTIES.includes(difficulty))throw Error('Unknown difficulty');
 const s=createLocalMahjong({...options,storageKey:computerSaveKey(difficulty)});
 function active(){const snap=s.snapshot();if(!snap||snap.phase!=='playing')return null;const h=snap.hand;if(!h.window)return h.turn;for(let n=1;n<4;n++){const i=(h.window.from+n)%4;if(h.window.responses[i]===null)return i;}return null;}
 function view(){
  const v=s.view(),snap=s.snapshot(),seat=active(),computer=seat!==null&&seat!==0;
  v.computerMode=true;v.computerTurn=computer;v.difficulty=difficulty;v.roomName='Local Mahjong · '+difficulty+' opponents';
  v.seatName=seat===null?'You':names[seat];v.status=computer?names[seat]+' is thinking…':seat===0?v.status.replace('Player 1','You'):v.status;
  if(snap){const h=snap.hand;v.localWind=WINDS[(4-h.dealer)%4];v.players=v.players.map((p,i)=>({...p,name:names[i]}));v.hand=h.players[0].hand.map(id=>({id,face:tile(id).face}));v.drawnId=h.lastDraw?.seat===0?h.lastDraw.id:null;}
  if(computer)v.legalActions=[];
  v.history=v.history.map(e=>({text:e.text.replace(/Player ([1-4])/g,(_,n)=>names[+n-1])}));
  if(v.result){v.result.winner=v.result.winner.replace(/Player ([1-4])/g,(_,n)=>names[+n-1]);v.result.balances=v.result.balances.map((b,i)=>({...b,name:names[i]}));v.result.placements=v.result.placements.map(b=>({...b,name:b.name.replace(/Player ([1-4])/g,(_,n)=>names[+n-1])}));}
  return v;
 }
 function request(){const seat=active(),snap=s.snapshot();if(seat===null||seat===0)return null;return {observation:computerObservation(snap,seat),number:snap.handNumber,revision:snap.hand.rev,seed:((snap.handNumber*2654435761)^(snap.hand.rev*2246822519)^seat)>>>0};}
 function applyComputer(req,command){
  const now=request();if(!now||now.number!==req.number||now.revision!==req.revision||now.observation.seat!==req.observation.seat)return false;
  let legal=false;try{legal=now.observation.actions.some(a=>canonicalEngineJSON(a.command)===canonicalEngineJSON(command));}catch{}
  const c=legal?command:fallbackAction(now.observation);if(!c)throw Error('Computer has no legal action');
  s.apply(c.type==='discard'?{action:'discard',number:now.number,rev:c.rev,seat:c.seat,tileId:c.id}:{number:now.number,command:c});return true;
 }
 return {view,request,applyComputer,active,snapshot:s.snapshot,journal:s.journal,
 apply(c){if(active()!==0)throw Error('Wait for the computer turn.');s.apply(c);return view();},next(n){s.next(n);return view();},restart(){s.restart();return view();}};
}
