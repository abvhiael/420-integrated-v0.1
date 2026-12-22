// MJ-3.8: trusted match controller. Full snapshots are private engine data, not client projections.
import {RULESET,RULESET_REVISION,WINDS,secureWall} from './mahjong-wall.js';
import {newSecureHand,handFromFixtureWall,applyHandCommand,expireClaimWindow} from './mahjong-hand.js';
import {FAAN_POINTS,settleWin} from './mahjong-score.js';
const catalogue=new Map([["all-chows",{"name":"All Chows","faan":1}],["all-pungs",{"name":"All Pungs","faan":3}],["half-flush",{"name":"Half Flush","faan":3}],["full-flush",{"name":"Full Flush","faan":7}],["mixed-terminals",{"name":"Mixed Terminals","faan":1}],["dragon-set",{"name":"Dragon Set","faan":1}],["seat-wind",{"name":"Seat Wind","faan":1}],["prevailing-wind",{"name":"Prevailing Wind","faan":1}],["concealed",{"name":"Concealed","faan":1}],["self-draw",{"name":"Self Draw","faan":1}],["last-wall-tile",{"name":"Last Wall Tile","faan":1}],["kong-replacement",{"name":"Kong Replacement","faan":1}],["double-kong",{"name":"Double Kong","faan":8}],["robbing-added-kong",{"name":"Robbing Added Kong","faan":1}],["own-flower",{"name":"Own Flower","faan":1}],["own-season",{"name":"Own Season","faan":1}],["no-traditional-bonuses",{"name":"No Traditional Bonuses","faan":1}],["all-flowers",{"name":"All Flowers","faan":2}],["all-seasons",{"name":"All Seasons","faan":2}],["cannabis-bonus",{"name":"Cannabis Bonus","faan":1}],["seven-pairs",{"name":"Seven Pairs","faan":4}],["little-three-dragons",{"name":"Little Three Dragons","faan":5}],["three-great-scholars",{"name":"Three Great Scholars","faan":8}],["little-four-winds",{"name":"Little Four Winds","faan":6}],["great-four-winds",{"name":"Great Four Winds","faan":13}],["all-honours",{"name":"All Honours","faan":10}],["all-terminals",{"name":"All Terminals","faan":10}],["jade-dragon",{"name":"Jade Dragon","faan":13}],["ruby-dragon",{"name":"Ruby Dragon","faan":13}],["pearl-dragon",{"name":"Pearl Dragon","faan":13}],["hidden-treasure",{"name":"Hidden Treasure","faan":10}],["nine-gates",{"name":"Nine Gates","faan":10}],["four-kongs",{"name":"Four Kongs","faan":13}],["thirteen-orphans",{"name":"Thirteen Orphans","faan":13}],["heavenly-hand",{"name":"Heavenly Hand","faan":13}],["earthly-hand",{"name":"Earthly Hand","faan":13}],["great-flowers",{"name":"Great Flowers","faan":13}],["green-goddess",{"name":"Green Goddess","faan":13}]]);
const initial=()=>[25000,25000,25000,25000],copy=x=>JSON.parse(JSON.stringify(x));
const need=(ok,msg)=>{if(!ok)throw Error('Mahjong match: '+msg);};
const seatOK=x=>Number.isInteger(x)&&x>=0&&x<4;
const conserved=p=>p.length===4&&p.every(Number.isSafeInteger)&&p.reduce((a,b)=>a+b,0)===100000;
const equal=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const outcome={self:'Self-draw',discard:'Discard win',rob:'Robbed added kong',flowers:'Great Flowers',draw:'Draw'};
function explanation(r){
 const rows=[],matchedLimits=[];let uncappedFaan=0;
 if(r.mode!=='draw'){
  need(r.score&&seatOK(r.winner),'winning result');for(const id of r.score.awards){const a=catalogue.get(id);need(a,'unknown award');rows.push({id,label:a.name,faan:a.faan});uncappedFaan+=a.faan;}
  for(const id of r.score.matchedLimits){const a=catalogue.get(id);need(a,'unknown limit');matchedLimits.push({id,label:a.name});}
  need(Math.min(13,uncappedFaan)===r.score.faan&&FAAN_POINTS[r.score.faan]===r.score.points,'award total');
  need(equal(r.deltas,settleWin(r.score,r.winner,r.payer)),'payment');
 }else need(r.score===null&&r.winner===null&&r.payer===null&&equal(r.deltas,[0,0,0,0]),'draw payment');
 const faan=r.score?.faan??0,points=r.score?.points??0;
 const payment=r.mode==='draw'?'No points exchanged.':r.payer===null?'Each opponent pays '+points/2+'; winner receives '+3*points/2+'.':'Payer transfers '+points+' to the winner; other players pay zero.';
 const summary=r.mode==='draw'?'Draw: no qualifying victory. '+payment:outcome[r.mode]+': '+faan+' faan, '+points+' base virtual points. '+payment+' Dealer multiplier: 1.';
 return {outcome:outcome[r.mode],awards:rows,matchedLimits,uncappedFaan,faan,capReduction:uncappedFaan-faan,points,dealerMultiplier:1,deltas:r.deltas.slice(),summary};
}
function placement(p){return p.map((x,seat)=>({seat,points:x,place:1+p.filter(y=>y>x).length}));}
const commandFields={draw:['type','seat','rev'],discard:['type','seat','rev','id'],mahjong:['type','seat','rev'],'concealed-kong':['type','seat','rev','ids'],'added-kong':['type','seat','rev','id','meldIndex'],claim:['type','seat','window','choice','rev']};
function validateCommand(c){need(c&&Object.getPrototypeOf(c)===Object.prototype&&Object.hasOwn(commandFields,c.type)&&seatOK(c.seat)&&Object.keys(c).every(k=>commandFields[c.type].includes(k)),'command contains unsupported fields');}
const key=Symbol('trusted constructor');
class Match{
 #hand;#initialDealer;#dealer;#rotations=0;#number=1;#phase='playing';#history=[];#points;#nextWall;
 constructor(token,hand,nextWall){need(token===key,'private constructor');this.#hand=hand;this.#initialDealer=this.#dealer=hand.dealer;this.#points=initial();this.#nextWall=nextWall;this.#accept(hand);}
 #accept(hand){
  need(conserved(hand.points)&&equal(hand.initialPoints,this.#points),'point continuity');
  if(hand.phase!=='terminal'){this.#hand=hand;return;}
  const r=hand.result,detail=explanation(r);need(equal(hand.points,this.#points.map((x,i)=>x+r.deltas[i])),'settlement conservation');
  const record={handNumber:this.#number,dealer:hand.dealer,roundWind:hand.roundWind,result:copy(r),points:hand.points.slice(),explanation:detail};
  this.#hand=hand;this.#history.push(record);this.#points=hand.points.slice();
  if(r.winner!==null&&r.winner!==hand.dealer){this.#rotations++;this.#dealer=(hand.dealer+1)%4;}
  this.#phase=this.#rotations===16?'complete':'between-hands';
 }
 snapshot(){return copy({ruleset:RULESET,revision:RULESET_REVISION,initialDealer:this.#initialDealer,dealer:this.#dealer,roundWind:this.#rotations===16?null:WINDS[Math.floor(this.#rotations/4)],rotations:this.#rotations,handNumber:this.#number,phase:this.#phase,points:this.#points,history:this.#history,hand:this.#hand,placements:this.#phase==='complete'?placement(this.#points):[]});}
 apply(handNumber,command){need(this.#phase==='playing'&&handNumber===this.#number,'stale or terminal hand');validateCommand(command);this.#accept(applyHandCommand(this.#hand,copy(command)));return this.snapshot();}
 // Only the trusted deadline scheduler calls expire; no client score or state is accepted.
 expire(handNumber,token){need(this.#phase==='playing'&&handNumber===this.#number,'stale or terminal hand');this.#accept(expireClaimWindow(this.#hand,token));return this.snapshot();}
 next(handNumber){need(this.#phase==='between-hands'&&handNumber===this.#number&&Number.isSafeInteger(this.#number+1),'stale or incomplete hand');
  const n=handFromFixtureWall(this.#nextWall(),this.#dealer,WINDS[Math.floor(this.#rotations/4)],this.#points);
  this.#number++;this.#phase='playing';this.#accept(n);return this.snapshot();
 }
}
export function newSecureMatch(){return new Match(key,newSecureHand('east',initial()),secureWall);}
// Deterministic fixture constructor only; never expose this to untrusted clients.
export function matchFromFixtureWalls(walls,dealer=0){need(Array.isArray(walls)&&walls.length>0,'fixture walls');const queue=copy(walls),first=queue.shift();return new Match(key,handFromFixtureWall(first,dealer,'east',initial()),()=>{need(queue.length>0,'fixture exhausted');return queue.shift();});}
