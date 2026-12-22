// MJ-3.9: canonical private engine JSON and complete legal-command enumeration.
// This is not a network projection. Never expose another seat's private state.
import {tile,WINDS} from './mahjong-wall.js';
import {validateHandState} from './mahjong-hand.js';
import {scoreHand} from './mahjong-score.js';
const need=(x,m)=>{if(!x)throw Error('Mahjong parity: '+m);};
const ascii=s=>/^[\x20-\x7e]*$/.test(s);
// Frozen state vocabulary is printable ASCII; integers must be JS-safe.
// Array order is semantic. Object keys are sorted, with no whitespace.
export function canonicalEngineJSON(v){
 if(v===null||typeof v==='boolean')return JSON.stringify(v);
 if(typeof v==='number'){need(Number.isSafeInteger(v),'integer');return JSON.stringify(v);}
 if(typeof v==='string'){need(ascii(v),'state string');return JSON.stringify(v);}
 if(Array.isArray(v)){need(Object.keys(v).length===v.length,'array');return '['+v.map(canonicalEngineJSON).join(',')+']';}
 need(v&&Object.getPrototypeOf(v)===Object.prototype,'object');
 return '{'+Object.keys(v).sort().map(k=>{need(ascii(k),'key');return JSON.stringify(k)+':'+canonicalEngineJSON(v[k]);}).join(',')+'}';
}
const face=id=>tile(id).face;
export function legalHandActions(s,seat){
 validateHandState(s);need(Number.isInteger(seat)&&seat>=0&&seat<4,'seat');
 const out=[],add=(type,extra={})=>out.push({type,seat,rev:s.rev,...extra});
 if(s.phase==='terminal'||s.rev===Number.MAX_SAFE_INTEGER)return out;
 if(s.window){
  const w=s.window;if(seat!==w.from&&w.responses[seat]===null)for(let choice=0;choice<w.choices[seat].length;choice++)out.push({type:'claim',seat,window:w.token,choice});
 }else if(seat===s.turn){
  const p=s.players[seat];if(s.phase==='draw')add('draw');
  if(s.phase==='discard'||s.phase==='called-discard')for(const id of p.hand)add('discard',{id});
  if(s.phase==='discard'){
   const winningId=s.lastDraw?.id??(s.opening?p.hand.at(-1):null);
   if(winningId&&scoreHand({hand:p.hand,melds:p.melds,bonuses:p.bonuses,winningId,mode:'self',seatWind:WINDS[(seat-s.dealer+4)%4],roundWind:s.roundWind,opening:s.opening&&seat===s.dealer,last:s.head===s.tail,kongChain:s.kongChain}))add('mahjong');
   if(s.head<s.tail){
    const groups=new Map();for(const id of p.hand){const f=face(id),a=groups.get(f)||[];a.push(id);groups.set(f,a);}
    for(const ids of groups.values())if(ids.length===4)add('concealed-kong',{ids:ids.slice().sort()});
    p.melds.forEach((m,meldIndex)=>{if(m.kind==='pung')for(const id of p.hand)if(face(id)===face(m.ids[0]))add('added-kong',{id,meldIndex});});
   }
  }
 }
 return out.sort((a,b)=>{const x=canonicalEngineJSON(a),y=canonicalEngineJSON(b);return x<y?-1:x>y?1:0;});
}
// Match hand numbers remain separately required by the authoritative command ingress.
export function legalMatchActions(snapshot,seat){need(Number.isInteger(seat)&&seat>=0&&seat<4,'seat');need(snapshot&&['playing','between-hands','complete'].includes(snapshot.phase),'match phase');return snapshot.phase==='playing'?legalHandActions(snapshot.hand,seat):[];}
