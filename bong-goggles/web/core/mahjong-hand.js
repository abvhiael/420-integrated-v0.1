// MJ-3.3: explicit hand lifecycle, trusted commands and frozen claim windows.
import {INVENTORY,RULESET,RULESET_REVISION,WINDS,FLOWERS,SEASONS,CANNABIS,tile,newSecureGame,newSeededFixture,gameFromFixtureWall,validateWallState} from './mahjong-wall.js';
import {scoreHand,settleWin} from './mahjong-score.js';
const need=(x,m)=>{if(!x)throw Error('Mahjong hand: '+m);};
const cp=s=>JSON.parse(JSON.stringify(s)),face=id=>tile(id).face,seatOK=x=>Number.isInteger(x)&&x>=0&&x<4;
const ord=x=>!tile(x).bonus,sort=x=>x.slice().sort(),equal=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const traditional=new Set([...FLOWERS,...SEASONS]),remaining=s=>s.tail-s.head;
const priority={mahjong:3,pung:2,'exposed-kong':2,chow:1,pass:0};
const ordinaryFace=x=>face(x);
const cannabisFaces=new Set(CANNABIS);
const isCannabis=id=>cannabisFaces.has(face(id));
// The collection is a derived public view, never a second mutable ownership store.
export function cannabisCollection(state,seat){
 need(seatOK(seat),'collection seat');validateHandState(state);
 return state.players[seat].bonuses.filter(isCannabis);
}
// Enforce immutable bonus ownership at every trusted hand transition. Only a
// tile newly consumed from the shared wall may enter a cannabis collection.
export function validateCannabisTransition(before,after){
 need(equal(before.wall,after.wall)&&after.head>=before.head&&after.tail<=before.tail,'cannabis wall continuity');
 for(let seat=0;seat<4;seat++){
  const prev=before.players[seat].bonuses.filter(isCannabis),next=after.players[seat].bonuses.filter(isCannabis);
  need(prev.every(id=>next.includes(id)),'cannabis ownership cannot transfer or disappear');
  for(const id of next)if(!prev.includes(id)){const i=before.wall.indexOf(id);need(i>=before.head&&i<before.tail&&(i<after.head||i>=after.tail),'cannabis must originate from a new wall draw');}
 }
 return true;
}
function chow(ids){const f=ids.map(face).sort();const a=f.map(x=>/^(wan|bamboo|circle)-([1-9])$/.exec(x));return a.every(Boolean)&&a.every(x=>x[1]===a[0][1])&&+a[1][2]===+a[0][2]+1&&+a[2][2]===+a[0][2]+2;}
function same(ids){return ids.every(id=>face(id)===face(ids[0]));}
function combos(a,n){if(!n)return [[]];const out=[];for(let i=0;i<=a.length-n;i++)for(const b of combos(a.slice(i+1),n-1))out.push([a[i],...b]);return out;}
function score(s,seat,mode,id,earthly=false){
 const p=s.players[seat];return scoreHand({hand:mode==='discard'||mode==='rob'?[...p.hand,id]:p.hand,melds:p.melds,bonuses:p.bonuses,winningId:id,mode,seatWind:WINDS[(seat-s.dealer+4)%4],roundWind:s.roundWind,opening:s.opening&&seat===s.dealer,earthly,last:mode==='self'&&remaining(s)===0,kongChain:mode==='self'?s.kongChain:0});
}
function option(kind,ids=[]){return {kind,ids:sort(ids)};}
function opts(s,seat,w){
 const p=s.players[seat],out=[option('pass')],id=w.id;
 if(!p.passed.includes(face(id))&&score(s,seat,w.kind==='rob'?'rob':'discard',id,w.earthly))out.push(option('mahjong'));
 if(w.kind==='rob'||remaining(s)===0)return out;
 const matches=sort(p.hand.filter(x=>face(x)===face(id)));
 for(const a of combos(matches,2))out.push(option('pung',a));
 if(matches.length===3)out.push(option('exposed-kong',matches));
 if(seat===(w.from+1)%4)for(const a of combos(sort(p.hand),2))if(chow([...a,id]))out.push(option('chow',a));
 return out;
}
function windowFor(s,kind,from,id,earthly=false,meldIndex=null){
 const w={kind,from,id,earthly,meldIndex,token:s.rev,choices:[null,null,null,null],responses:[null,null,null,null]};
 for(let i=0;i<4;i++)if(i!==from)w.choices[i]=opts(s,i,w);
 s.window=w;s.phase=kind==='rob'?'rob-claims':'claims';
}
function complete(s,seat,mode,id,payer,sc){
 need(!s.result,'already settled');
 const delta=seat===null?[0,0,0,0]:settleWin(sc,seat,payer);
 s.points=s.points.map((x,i)=>x+delta[i]);s.result={mode,winner:seat,payer,winningId:id,score:sc,deltas:delta};
 s.phase='terminal';s.reason=seat===null?'wall-exhausted':mode==='flowers'?'great-flowers':'mahjong';s.winner=seat;s.window=null;s.lastDraw=null;
}
function take(s,source){if(!remaining(s))return null;return source==='live'?s.wall[s.head++]:s.wall[--s.tail];}
function acquire(s,seat,source,kong=false){
 const p=s.players[seat];p.passed=[];let id=take(s,source);
 while(id!==null){
  if(ord(id)){p.hand.push(id);s.phase='discard';s.lastDraw={seat,id,source,exhausted:remaining(s)===0};return;}
  p.bonuses.push(id);s.kongChain=0;
  if(p.bonuses.filter(x=>traditional.has(face(x))).length===8){complete(s,seat,'flowers',null,null,score(s,seat,'flowers',null));return;}
  source='replacement';id=take(s,source);
 }
 complete(s,null,'draw',null,null,null);
}
function start(base,roundWind='east',points=[25000,25000,25000,25000]){
 validateWallState(base);need(WINDS.includes(roundWind)&&Array.isArray(points)&&points.length===4&&points.every(Number.isSafeInteger)&&points.reduce((a,b)=>a+b,0)===100000,'match context');
 const s={...cp(base),players:base.players.map(p=>({...cp(p),melds:[],passed:[]})),points:points.slice(),initialPoints:points.slice(),roundWind,rev:0,opening:true,kongChain:0,window:null,result:null};
 if(s.phase==='terminal'){const winner=s.winner;if(winner===null)complete(s,null,'draw',null,null,null);else complete(s,winner,'flowers',null,null,score(s,winner,'flowers',null));}
 validateHandState(s);return s;
}
export const newSecureHand=(roundWind,points)=>start(newSecureGame(),roundWind,points);
export const newSeededHand=(seed,roundWind,points)=>start(newSeededFixture(seed),roundWind,points);
export const handFromFixtureWall=(wall,dealer,roundWind,points)=>start(gameFromFixtureWall(wall,dealer),roundWind,points);
export function validateHandState(s){
 need(s&&s.ruleset===RULESET&&s.revision===RULESET_REVISION&&WINDS.includes(s.roundWind)&&seatOK(s.dealer)&&seatOK(s.turn)&&Number.isSafeInteger(s.rev)&&s.rev>=0&&typeof s.opening==='boolean'&&Number.isInteger(s.kongChain)&&s.kongChain>=0&&s.kongChain<=4,'header');
 need(Array.isArray(s.wall)&&s.wall.length===148&&new Set(s.wall).size===148&&s.wall.every(id=>INVENTORY.some(t=>t.id===id))&&Number.isInteger(s.head)&&Number.isInteger(s.tail)&&s.head>=53&&s.head<=s.tail&&s.tail<=148,'wall');
 need(['discard','called-discard','draw','claims','rob-claims','terminal'].includes(s.phase)&&Array.isArray(s.players)&&s.players.length===4&&Array.isArray(s.discards),'phase');
 need([s.points,s.initialPoints].every(a=>Array.isArray(a)&&a.length===4&&a.every(Number.isSafeInteger)&&a.reduce((n,x)=>n+x,0)===100000),'points');
 const indices=new Map(s.wall.map((id,i)=>[id,i])),owners=new Map();
 function own(id,zone,seat){const t=tile(id),i=indices.get(id);need(!owners.has(id)&&(i<s.head||i>=s.tail)&&(zone==='pending'||t.bonus===(zone==='bonus')),'physical ownership');owners.set(id,{zone,seat});}
 for(let i=0;i<4;i++){const p=s.players[i];need(p&&[p.hand,p.bonuses,p.pending,p.melds,p.passed].every(Array.isArray)&&p.melds.length<=4&&new Set(p.passed).size===p.passed.length&&p.passed.every(f=>INVENTORY.some(t=>!t.bonus&&t.face===f)),'player');
 for(const id of p.hand)own(id,'hand',i);for(const id of p.bonuses)own(id,'bonus',i);for(const id of p.pending)own(id,'pending',i);
 for(const m of p.melds){need(m&&Array.isArray(m.ids)&&['chow','pung','exposed-kong','concealed-kong','added-kong'].includes(m.kind)&&m.ids.length===(m.kind.endsWith('kong')?4:3)&&(m.kind==='chow'?chow(m.ids):same(m.ids)),'meld shape');for(const id of m.ids)own(id,'meld',i);
 if(m.kind==='concealed-kong')need(m.from===null&&m.discardIndex===null,'concealed provenance');else{const d=s.discards[m.discardIndex];need(Number.isInteger(m.discardIndex)&&d&&d.seat===m.from&&m.from!==i&&d.claimedBy===i&&m.ids.includes(d.id)&&(m.kind!=='chow'||i===(m.from+1)%4),'meld provenance');}}
 if(s.phase!=='terminal'){need(!p.pending.length&&p.bonuses.filter(x=>traditional.has(face(x))).length<8,'pending bonus');const extra=i===s.turn&&['discard','called-discard','rob-claims'].includes(s.phase)?1:0;need(p.hand.length===13-3*p.melds.length+extra,'hand size');}}
 const histories=new Set();for(const d of s.discards){need(d&&seatOK(d.seat)&&ord(d.id)&&!histories.has(d.id),'discard history');histories.add(d.id);if(d.claimedBy===null)own(d.id,'discard',d.seat);else{need(seatOK(d.claimedBy)&&d.claimedBy!==d.seat,'claim owner');const o=owners.get(d.id);need(o&&o.seat===d.claimedBy&&(o.zone==='meld'||s.phase==='terminal'&&s.result?.winningId===d.id&&o.zone==='hand'),'claimed history');}}
 need(owners.size===148-remaining(s),'conservation');
 const claiming=['claims','rob-claims'].includes(s.phase);need(claiming===(s.window!==null),'window phase');
 if(claiming){const w=s.window;need(w&&seatOK(w.from)&&w.from===s.turn&&Number.isSafeInteger(w.token)&&w.token<=s.rev&&w.token>0&&Array.isArray(w.choices)&&w.choices.length===4&&Array.isArray(w.responses)&&w.responses.length===4&&w.kind===(s.phase==='claims'?'discard':'rob'),'window');
 if(w.kind==='discard'){const d=s.discards.at(-1);need(d&&d.id===w.id&&d.seat===w.from&&d.claimedBy===null&&w.meldIndex===null,'expired discard');}
 else{const p=s.players[w.from],m=p.melds[w.meldIndex];need(m?.kind==='pung'&&p.hand.includes(w.id)&&same([...m.ids,w.id])&&!w.earthly,'rob proposal');}
 for(let i=0;i<4;i++){if(i===w.from){need(w.choices[i]===null&&w.responses[i]===null,'self claim');continue;}need(equal(w.choices[i],opts(s,i,w))&&(w.responses[i]===null||Number.isInteger(w.responses[i])&&w.responses[i]>=0&&w.responses[i]<w.choices[i].length),'claim choices');}}
 if(s.phase==='terminal'){const r=s.result;need(r&&r.winner===s.winner&&Array.isArray(r.deltas)&&r.deltas.length===4&&r.deltas.reduce((a,b)=>a+b,0)===0&&equal(s.points,s.initialPoints.map((x,i)=>x+r.deltas[i])),'settled result');if(r.winner===null)need(r.mode==='draw'&&s.reason==='wall-exhausted'&&remaining(s)===0&&r.score===null&&r.payer===null&&r.winningId===null&&equal(r.deltas,[0,0,0,0]),'draw result');else{need(seatOK(r.winner)&&r.score&&equal(r.deltas,settleWin(r.score,r.winner,r.payer)),'win settlement');need(r.mode==='flowers'?s.reason==='great-flowers'&&s.players[r.winner].bonuses.filter(x=>traditional.has(face(x))).length===8&&r.score.faan===13&&r.payer===null:s.reason==='mahjong'&&s.players[r.winner].hand.includes(r.winningId),'win result');}}
 else need(s.result===null&&s.reason===null&&s.winner===null&&equal(s.points,s.initialPoints),'unsettled points');
 if(s.phase==='draw')need(remaining(s)>0,'draw exhaustion');
 if(s.lastDraw!==null){const d=s.lastDraw;need(s.phase==='discard'&&d.seat===s.turn&&s.players[d.seat].hand.includes(d.id)&&['live','replacement'].includes(d.source)&&d.exhausted===(remaining(s)===0),'draw record');}
 return true;
}
function remove(p,ids){need(new Set(ids).size===ids.length&&ids.every(id=>p.hand.includes(id)),'unheld tile');p.hand=p.hand.filter(id=>!ids.includes(id));}
function kongDraw(s,seat){s.turn=seat;s.opening=false;s.window=null;s.lastDraw=null;s.kongChain++;acquire(s,seat,'replacement',true);}
function resolve(s){
 const w=s.window,claims=[];for(let i=0;i<4;i++)if(i!==w.from){const o=w.choices[i][w.responses[i]];if(o.kind!=='mahjong'&&w.choices[i].some(x=>x.kind==='mahjong')){const a=s.players[i].passed;if(!a.includes(face(w.id)))a.push(face(w.id));}if(o.kind!=='pass')claims.push({seat:i,o});}
 claims.sort((a,b)=>priority[b.o.kind]-priority[a.o.kind]||(a.seat-w.from+4)%4-(b.seat-w.from+4)%4);
 const c=claims[0];s.window=null;s.lastDraw=null;
 if(c?.o.kind==='mahjong'){
  const sc=score(s,c.seat,w.kind==='rob'?'rob':'discard',w.id,w.earthly);need(sc,'invalid winning claim');
  if(w.kind==='rob')remove(s.players[w.from],[w.id]);else s.discards.at(-1).claimedBy=c.seat;
  s.players[c.seat].hand.push(w.id);complete(s,c.seat,w.kind==='rob'?'rob':'discard',w.id,w.from,sc);return;
 }
 if(w.kind==='rob'){const p=s.players[w.from],m=p.melds[w.meldIndex];remove(p,[w.id]);m.ids=sort([...m.ids,w.id]);m.kind='added-kong';kongDraw(s,w.from);return;}
 if(c){const p=s.players[c.seat];remove(p,c.o.ids);const index=s.discards.length-1;s.discards[index].claimedBy=c.seat;p.melds.push({kind:c.o.kind,ids:sort([...c.o.ids,w.id]),from:w.from,discardIndex:index});s.turn=c.seat;s.kongChain=0;if(c.o.kind==='exposed-kong')kongDraw(s,c.seat);else s.phase='called-discard';return;}
 if(remaining(s)===0)complete(s,null,'draw',null,null,null);else{s.turn=(w.from+1)%4;s.phase='draw';s.kongChain=0;}
}
function allResponded(w){return w.responses.every((r,i)=>i===w.from||r!==null);}
export function applyHandCommand(state,cmd){
 validateHandState(state);need(state.phase!=='terminal'&&cmd&&seatOK(cmd.seat),'terminal or actor');const s=cp(state),seat=cmd.seat,p=s.players[seat];s.rev++;
 if(['claims','rob-claims'].includes(s.phase)){
  const w=s.window;need(cmd.type==='claim'&&cmd.window===w.token&&seat!==w.from&&w.responses[seat]===null&&Number.isInteger(cmd.choice)&&cmd.choice>=0&&cmd.choice<w.choices[seat].length,'expired, duplicate or illegal claim');w.responses[seat]=cmd.choice;if(allResponded(w))resolve(s);
 }else{
  need(cmd.rev===state.rev&&seat===s.turn,'stale or out of turn');
  if(cmd.type==='draw'){need(s.phase==='draw','draw phase');s.kongChain=0;acquire(s,seat,'live');}
  else if(cmd.type==='discard'){need(['discard','called-discard'].includes(s.phase)&&p.hand.includes(cmd.id),'discard phase/tile');const earthly=s.opening&&seat===s.dealer&&s.discards.length===0;remove(p,[cmd.id]);s.opening=false;s.kongChain=0;s.lastDraw=null;s.discards.push({seat,id:cmd.id,claimedBy:null});windowFor(s,'discard',seat,cmd.id,earthly);}
  else if(cmd.type==='mahjong'){need(s.phase==='discard','win phase');const id=s.lastDraw?.id??(s.opening?p.hand.at(-1):null);const sc=id&&score(s,seat,'self',id);need(sc,'unqualified Mahjong');complete(s,seat,'self',id,null,sc);}
  else if(cmd.type==='concealed-kong'){need(s.phase==='discard'&&remaining(s)>0&&Array.isArray(cmd.ids)&&cmd.ids.length===4&&same(cmd.ids),'concealed kong');remove(p,cmd.ids);p.melds.push({kind:'concealed-kong',ids:sort(cmd.ids),from:null,discardIndex:null});kongDraw(s,seat);}
  else if(cmd.type==='added-kong'){need(s.phase==='discard'&&remaining(s)>0&&Number.isInteger(cmd.meldIndex)&&p.melds[cmd.meldIndex]?.kind==='pung'&&p.hand.includes(cmd.id)&&same([...p.melds[cmd.meldIndex].ids,cmd.id]),'added kong');s.opening=false;s.lastDraw=null;windowFor(s,'rob',seat,cmd.id,false,cmd.meldIndex);}
  else need(false,'unknown command');
 }
 validateHandState(s);validateCannabisTransition(state,s);return s;
}
// Called only by the trusted authoritative clock/scheduler after its deadline.
export function expireClaimWindow(state,token){
 validateHandState(state);need(state.window&&state.window.token===token,'expired claim deadline');const s=cp(state);s.rev++;for(let i=0;i<4;i++)if(i!==s.window.from&&s.window.responses[i]===null)s.window.responses[i]=0;resolve(s);validateHandState(s);validateCannabisTransition(state,s);return s;
}
