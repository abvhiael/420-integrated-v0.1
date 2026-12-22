// MJ-4: private pass-and-play session. All changes are commands to the frozen engine.
import {RULESET_BLOB,WINDS,secureWall,tile} from './mahjong-wall.js';
import {newSecureMatch,matchFromFixtureWalls} from './mahjong-match.js';
import {legalMatchActions,canonicalEngineJSON} from './mahjong-parity.js';
export const MJ_LOCAL_KEY='bonggoggles.mahjong.local.v1';
const copy=x=>JSON.parse(JSON.stringify(x)),need=(ok,msg)=>{if(!ok)throw Error(msg);};
const label=id=>tile(id).face.split('-').map(x=>x[0].toUpperCase()+x.slice(1)).join(' ');
const names=['Player 1','Player 2','Player 3','Player 4'];
const wind=(s,seat)=>WINDS[(seat-s.hand.dealer+4)%4];
function active(s){const h=s.hand;if(s.phase!=='playing')return h.winner??h.dealer;if(h.window){for(let d=1;d<4;d++){const i=(h.window.from+d)%4;if(h.window.responses[i]===null)return i;}}return h.turn;}
function replay(j){
 need(j&&j.schema===1&&j.ruleset===RULESET_BLOB&&Number.isInteger(j.dealer)&&j.dealer>=0&&j.dealer<4&&Array.isArray(j.walls)&&j.walls.length>0&&Array.isArray(j.ops),'Saved match format is invalid.');
 const m=matchFromFixtureWalls(j.walls,j.dealer);let used=1;
 for(const op of j.ops){const s=m.snapshot();need(op.number===s.handNumber,'Saved hand number is invalid.');if(op.kind==='next'){need(++used<=j.walls.length,'Saved wall is missing.');m.next(op.number);}else if(op.kind==='apply'){need(op.command.seat===active(s)&&legalMatchActions(s,op.command.seat).some(c=>canonicalEngineJSON(c)===canonicalEngineJSON(op.command)),'Saved command is invalid.');m.apply(op.number,op.command);}else throw Error('Saved operation is invalid.');}
 need(used===j.walls.length,'Unexpected saved walls.');return m;
}
function fresh(){const s=newSecureMatch().snapshot();return {schema:1,ruleset:RULESET_BLOB,dealer:s.initialDealer,walls:[s.hand.wall],ops:[]};}
function commandLabel(h,c){if(c.type==='claim'){const a=h.window.choices[c.seat][c.choice];return a.kind==='pass'?'Pass':a.kind==='mahjong'?'Mahjong!':a.kind.replaceAll('-',' ')+' — '+[...a.ids,h.window.id].map(label).join(', ');}if(c.type==='concealed-kong')return 'Concealed kong — '+label(c.ids[0]);if(c.type==='added-kong')return 'Added kong — '+label(c.id);return c.type;}
export function localMahjongView(s,notice=''){
 const h=s.hand,seat=active(s),localWind=wind(s,seat),legal=s.phase==='playing'?legalMatchActions(s,seat):[],wall={},last=h.discards.at(-1);
 for(let side=0;side<4;side++)wall[wind(s,(h.dealer+side)%4)]=Math.max(0,Math.min(h.tail,(side+1)*37)-Math.max(h.head,side*37));
 const actions=legal.filter(c=>c.type!=='discard').map(c=>{const kind=c.type==='claim'?h.window.choices[seat][c.choice].kind:c.type;return {action:kind.includes('kong')?'kong':kind,label:commandLabel(h,c),command:c,number:s.handNumber};});
 const discards=legal.filter(c=>c.type==='discard');if(discards.length)actions.push({action:'discard',tileIds:discards.map(c=>c.id),number:s.handNumber,rev:h.rev,seat});
 const players=h.players.map((p,i)=>({wind:wind(s,i),name:names[i],avatar:i+1,score:s.points[i],concealedCount:p.hand.length+p.pending.length,pendingCount:p.pending.length,discards:h.discards.filter(d=>d.seat===i).map(d=>({face:tile(d.id).face,claimed:d.claimedBy!==null})),melds:p.melds.map(m=>({kind:m.kind,tiles:m.ids.map(id=>tile(id).face)})),bonuses:p.bonuses.map(id=>tile(id).face)}));
 const result=s.phase==='playing'?null:s.history.at(-1);
 const status=s.phase==='complete'?'Match complete.':s.phase==='between-hands'?'Hand complete. Continue to the next hand.':h.window?names[seat]+' — respond to '+label(h.window.id)+' ('+(h.window.kind==='rob'?'rob added kong':'discard claim')+').':names[seat]+' — '+(h.phase==='draw'?'draw a tile.':'select a tile to discard or choose a legal declaration.');
 return {local:true,preview:false,roomName:'Local Mahjong · four human seats',roundWind:h.roundWind,roundNumber:s.phase==='complete'?4:Math.floor((s.rotations-(s.phase==='between-hands'&&result?.result.winner!==null&&result?.result.winner!==h.dealer?1:0)+16)%4)+1,dealer:wind(s,h.dealer),turn:localWind,localWind,players,hand:h.players[seat].hand.map(id=>({id,face:tile(id).face})),drawnId:h.lastDraw?.seat===seat?h.lastDraw.id:null,wall,lastDiscard:last?{wind:wind(s,last.seat),index:h.discards.filter(d=>d.seat===last.seat).length-1}:null,legalActions:actions,history:s.history.map(r=>({text:'Hand '+r.handNumber+' · '+(r.result.winner===null?'Draw':names[r.result.winner])+' · '+r.explanation.summary})),chat:[],status,notice,phase:s.phase,handNumber:s.handNumber,seatName:names[seat],result:result?{winner:result.result.winner===null?'Draw':names[result.result.winner],winningTiles:result.result.winner===null?[]:h.players[result.result.winner].hand.map(id=>({face:tile(id).face,winning:id===result.result.winningId})),melds:result.result.winner===null?[]:h.players[result.result.winner].melds.map(m=>({kind:m.kind,tiles:m.ids.map(id=>tile(id).face)})),bonuses:result.result.winner===null?[]:h.players[result.result.winner].bonuses.map(id=>tile(id).face),explanation:result.explanation,balances:result.points.map((points,i)=>({name:names[i],points,delta:result.result.deltas[i]})),placements:s.placements.map(p=>({name:names[p.seat],place:p.place,points:p.points}))}:null};
}
// Local journals have no financial or server authority. Recovery replays commands, not supplied scores.
export function createLocalMahjong({storage=null,initialJournal=null,wallFactory=secureWall,storageKey=MJ_LOCAL_KEY}={}){
 let journal,match,notice='',badSave=false;
 function persist(){try{need(storage,'Browser storage unavailable.');storage.setItem(storageKey,JSON.stringify(journal));notice='Saved on this device.';}catch{notice='Local save unavailable; this match continues in memory.';}}
 let raw=initialJournal;try{if(raw===null)raw=storage?.getItem(storageKey);}catch{storage=null;}
 try{if(raw!==null&&raw!==undefined){journal=typeof raw==='string'?JSON.parse(raw):copy(raw);match=replay(journal);notice='Local match recovered.';}}
 catch{badSave=true;notice='Saved match is invalid or incompatible. Restart explicitly to replace it.';}
 if(!match&&!badSave){journal=fresh();match=replay(journal);persist();}
 function view(){return match?localMahjongView(match.snapshot(),notice):{local:true,preview:false,roomName:'Local Mahjong',roundWind:'east',roundNumber:1,dealer:'east',turn:'east',localWind:'east',players:WINDS.map((wind,i)=>({wind,name:names[i],avatar:i+1,score:25000,concealedCount:0,discards:[],melds:[],bonuses:[]})),hand:[],wall:{},legalActions:[],history:[],phase:'recovery-error',status:'Recovery failed. Restart to begin a new match.',notice};}
 return {view,snapshot:()=>match?.snapshot()??null,journal:()=>journal?copy(journal):null,
  apply(choice){need(match,'Restart to recover a playable match.');const s=match.snapshot();need(choice.number===s.handNumber,'This action belongs to an earlier hand.');const seat=active(s),legal=legalMatchActions(s,seat);if(choice.action==='discard')need(choice.rev===s.hand.rev&&choice.seat===seat,'This discard belongs to an earlier turn.');const c=choice.action==='discard'?legal.find(c=>c.type==='discard'&&c.id===choice.tileId):legal.find(c=>choice.command&&canonicalEngineJSON(c)===canonicalEngineJSON(choice.command));need(c,'That action is no longer legal for this seat.');match.apply(s.handNumber,c);journal.ops.push({kind:'apply',number:s.handNumber,command:c});persist();return view();},
  next(number){need(match,'No active match.');const s=match.snapshot();need(s.phase==='between-hands'&&number===s.handNumber,'Finish the current hand first.');const next={...journal,walls:[...journal.walls,wallFactory()],ops:[...journal.ops,{kind:'next',number}]};const m=replay(next);journal=next;match=m;persist();return view();},
  restart(){const next=fresh(),m=replay(next);journal=next;match=m;badSave=false;persist();return view();}
 };
}
