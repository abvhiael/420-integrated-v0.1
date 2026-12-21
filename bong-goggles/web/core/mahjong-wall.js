// MJ-3.2: pure wall/inventory transitions for hong-kong-mahjong-bonggoggles-v1.
export const RULESET='hong-kong-mahjong-bonggoggles-v1';
export const RULESET_REVISION='1.0.0';
export const RULESET_BLOB='d93a159a74e08ced2f2595b3838f1f449df022a3';
export const SUITS=Object.freeze(['wan','bamboo','circle']);
export const WINDS=Object.freeze(['east','south','west','north']);
export const FLOWERS=Object.freeze(['flower-plum','flower-orchid','flower-chrysanthemum','flower-bamboo']);
export const SEASONS=Object.freeze(['season-spring','season-summer','season-autumn','season-winter']);
export const CANNABIS=Object.freeze(['special-leaf','special-bong','special-jar','special-bud']);
const ordinary=[...SUITS.flatMap(s=>Array.from({length:9},(_,i)=>s+'-'+(i+1))),...WINDS.map(w=>'wind-'+w),...['red','green','white'].map(d=>'dragon-'+d)];
export const FACES=Object.freeze([...ordinary,...FLOWERS,...SEASONS,...CANNABIS]);
export const INVENTORY=Object.freeze(FACES.flatMap((face,i)=>Array.from({length:i<34?4:1},(_,j)=>Object.freeze({id:face+'#'+(j+1),face,bonus:i>=34}))));
const byId=new Map(INVENTORY.map(t=>[t.id,t]));
const traditional=new Set([...FLOWERS,...SEASONS]);
const need=(ok,msg)=>{if(!ok)throw new Error('Mahjong wall: '+msg);};
const seatOK=n=>Number.isInteger(n)&&n>=0&&n<4;
const copy=s=>JSON.parse(JSON.stringify(s));
export const tile=id=>{const t=byId.get(id);need(t,'unknown physical tile');return t;};
function permutation(w){need(Array.isArray(w)&&w.length===148&&new Set(w).size===148&&w.every(id=>byId.has(id)),'wall must be exact physical inventory');}
function uniform(next,n){
 need(Number.isInteger(n)&&n>=1&&n<=148,'random bound');
 const limit=4294967296-(4294967296%n);
 for(;;){const x=next();need(Number.isInteger(x)&&x>=0&&x<4294967296,'random word');if(x<limit)return x%n;}
}
function secureWord(){need(globalThis.crypto&&typeof globalThis.crypto.getRandomValues==='function','cryptographic randomness unavailable');return globalThis.crypto.getRandomValues(new Uint32Array(1))[0];}
function fixtureWord(seed){need(Number.isInteger(seed)&&seed>=0&&seed<=0xffffffff,'fixture seed must be uint32');let x=(seed>>>0)||0x6d2b79f5;return()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return x>>>0;};}
function shuffled(next){const wall=INVENTORY.map(t=>t.id);for(let i=wall.length-1;i>0;i--){const j=uniform(next,i+1);[wall[i],wall[j]]=[wall[j],wall[i]];}return wall;}
export function seededWall(seed){return shuffled(fixtureWord(seed));}
export function secureWall(){return shuffled(secureWord);}
function order(dealer){return Array.from({length:4},(_,i)=>(dealer+i)%4);}
function great(p){return p.bonuses.filter(id=>traditional.has(tile(id).face)).length===8;}
function terminal(s,reason,winner=null){s.phase='terminal';s.reason=reason;s.winner=winner;}
function take(s,source){if(s.head===s.tail)return null;return source==='live'?s.wall[s.head++]:s.wall[--s.tail];}
function acquire(s,seat,id,source){
 const p=s.players[seat];
 while(id!==null){
  if(!tile(id).bonus){p.hand.push(id);s.lastDraw={seat,id,source,exhausted:s.head===s.tail};return;}
  p.bonuses.push(id);
  if(great(p)){terminal(s,'great-flowers',seat);return;}
  source='replacement';id=take(s,source);
 }
 terminal(s,'wall-exhausted');
}
function deal(wall,dealer){
 permutation(wall);need(seatOK(dealer),'dealer seat');
 const s={ruleset:RULESET,revision:RULESET_REVISION,wall:wall.slice(),head:0,tail:148,dealer,turn:dealer,phase:'discard',reason:null,winner:null,players:Array.from({length:4},()=>({hand:[],bonuses:[],pending:[]})),discards:[],lastDraw:null};
 const seats=order(dealer);
 for(let batch=0;batch<3;batch++)for(const seat of seats)for(let j=0;j<4;j++)s.players[seat].pending.push(take(s,'live'));
 for(const seat of seats)s.players[seat].pending.push(take(s,'live'));
 s.players[dealer].pending.push(take(s,'live'));
 for(const seat of seats){
  const p=s.players[seat];
  while(p.pending.length&&s.phase!=='terminal')acquire(s,seat,p.pending.shift(),'deal');
  if(s.phase==='terminal')break;
 }
 // A deal is not a normal turn draw. Opening qualification is adjudicated separately.
 s.lastDraw=null;
 validateWallState(s);return s;
}
export function newSecureGame(){return deal(secureWall(),uniform(secureWord,4));}
export function newSeededFixture(seed){const next=fixtureWord(seed);return deal(shuffled(next),uniform(next,4));}
export function gameFromFixtureWall(wall,dealer){return deal(wall,dealer);}
export function wallRemaining(s){return s.tail-s.head;}
export function wallLayout(s){
 validateWallState(s);
 return Array.from({length:4},(_,side)=>({seat:(s.dealer+side)%4,stacks:Array.from({length:19},(_,stack)=>{
 const start=side*37+stack*2,end=Math.min(start+2,(side+1)*37);
 return {stack,capacity:end-start,remaining:Array.from({length:end-start},(_,j)=>start+j).filter(i=>i>=s.head&&i<s.tail).length};
 })}));
}
export function validateWallState(s){
 need(s&&s.ruleset===RULESET&&s.revision===RULESET_REVISION,'ruleset');
 permutation(s.wall);
 need(Number.isInteger(s.head)&&Number.isInteger(s.tail)&&s.head>=53&&s.head<=s.tail&&s.tail<=148,'wall boundaries');
 need(seatOK(s.dealer)&&seatOK(s.turn)&&Array.isArray(s.players)&&s.players.length===4&&Array.isArray(s.discards),'seat inventory');
 need(['discard','claims','draw','terminal'].includes(s.phase),'phase');
 need(s.phase==='terminal'?(s.reason==='great-flowers'?seatOK(s.winner):s.reason==='wall-exhausted'&&s.winner===null):s.reason===null&&s.winner===null,'terminal result');
 const seen=new Set(),index=new Map(s.wall.map((id,i)=>[id,i]));
 function own(id,bonus){
  const t=tile(id),i=index.get(id);
  need(!seen.has(id)&&(i<s.head||i>=s.tail),'duplicated or unconsumed physical tile');
  if(bonus!==null)need(t.bonus===bonus,'tile in wrong zone');
  seen.add(id);
 }
 for(let seat=0;seat<4;seat++){
  const p=s.players[seat];need(p&&Array.isArray(p.hand)&&Array.isArray(p.bonuses)&&Array.isArray(p.pending),'player zones');
  for(const id of p.hand)own(id,false);for(const id of p.bonuses)own(id,true);for(const id of p.pending)own(id,null);
  if(s.phase!=='terminal'){need(!p.pending.length&&!great(p),'unfinished bonus exposure');need(p.hand.length===13+(s.phase==='discard'&&seat===s.turn?1:0),'playable hand count');}
 }
 for(let i=0;i<s.discards.length;i++){const d=s.discards[i];need(d&&seatOK(d.seat)&&d.seat===(s.dealer+i)%4,'discard owner/order');own(d.id,false);}
 need(seen.size===148-wallRemaining(s),'missing physical tile');
 if(s.phase==='terminal'&&s.reason==='great-flowers')need(great(s.players[s.winner]),'unqualified flower win');
 if(s.phase==='terminal'&&s.reason==='wall-exhausted')need(wallRemaining(s)===0,'premature exhaustion');
 const expectedTurn=(s.dealer+s.discards.length-(s.phase==='claims'?1:0)+4)%4;
 if(s.phase!=='terminal')need(s.turn===expectedTurn,'turn order');
 if(s.phase==='claims')need(s.discards.length>0,'claim window without discard');
 if(s.phase==='draw')need(wallRemaining(s)>0,'draw from exhausted wall');
 if(s.lastDraw!==null){const d=s.lastDraw;need(d&&seatOK(d.seat)&&['live','replacement'].includes(d.source)&&typeof d.exhausted==='boolean'&&s.players[d.seat].hand.includes(d.id)&&d.seat===s.turn&&s.phase==='discard'&&d.exhausted===(wallRemaining(s)===0),'last draw');}
 return true;
}
// These are trusted engine transitions, not an authenticated network API. Claim
// adjudication is not implemented here; the caller must resolve the window first.
export function discard(s,seat,id){
 validateWallState(s);need(s.phase==='discard'&&seat===s.turn,'out-of-turn discard');const n=copy(s),p=n.players[seat],i=p.hand.indexOf(id);need(i>=0,'tile not held');p.hand.splice(i,1);n.discards.push({seat,id});n.lastDraw=null;n.phase='claims';validateWallState(n);return n;
}
export function resolveUnclaimed(s){
 validateWallState(s);need(s.phase==='claims','no discard claim window');const n=copy(s);
 if(wallRemaining(n)===0)terminal(n,'wall-exhausted');else{n.turn=(n.turn+1)%4;n.phase='draw';}
 validateWallState(n);return n;
}
export function drawLive(s,seat){
 validateWallState(s);need(s.phase==='draw'&&seat===s.turn,'out-of-turn draw');const n=copy(s);n.phase='discard';acquire(n,seat,take(n,'live'),'live');validateWallState(n);return n;
}
