// Trusted local authority adapter. Only its explicit seat observation crosses into strategy.
import {applyCanasta,canastaLegalMoves} from './canasta-engine.js';
import {CANASTA_RULES as R,canastaDeck,canastaOpeningMinimum} from './canasta-rules.js';
import {rankedCanastaActions,normalDifficulty} from './canasta-ai.js';
const C=new Map(canastaDeck().map(c=>[c.id,c])),rank=id=>C.get(id)?.rank,wild=id=>R.meld.wildRanks.includes(rank(id));
const clone=structuredClone;
const seats=s=>Array.from({length:s.players},(_,i)=>i);
const side=(s,i)=>s.players===4?i%2:s.players===3&&s.solo>=0&&i!==s.solo?seats(s).find(j=>j!==s.solo):i;
export function aiActingSeat(s){return s.phase==='permission'?seats(s).find(i=>i!==s.turn&&side(s,i)===side(s,s.turn))??-1:s.turn}
export const publicDiscardHistory=s=>{const rows=[];let start=s.events.length-1;while(start>=0&&!['start','next'].includes(s.events[start].type))start--;let top='';for(const e of s.events.slice(start+1)){if(e.type==='discard'||e.type==='out'&&e.discard){top=e.card??e.discard;rows.push({kind:'discard',seat:e.seat,card:top})}if(e.type==='capture'){rows.push({kind:'capture',seat:e.seat,card:top});top=''}}return rows.slice(-108)};
export function observeCanastaAI(s,seat,witnesses=canastaLegalMoves(s,seat),observed=publicDiscardHistory(s)){if(seat!==aiActingSeat(s))throw Error('ai-seat');const own=new Set(s.hands[seat]);const safe=witnesses.map(c=>{if(c.seat!==seat||c.version!==s.version||[...(c.melds??[]).flatMap(b=>b.cards),...(c.card?[c.card]:[]),...(c.discard?[c.discard]:[])].some(id=>!own.has(id)))throw Error('ai-private-witness');return clone(c)});
 // No raw state, private hand identities, stock sequence, buried pile, or replay events.
 const p={seat,players:s.players,version:s.version,hand:s.hand,turn:s.turn,phase:s.phase,solo:s.solo,scores:[...s.scores],handCards:[...s.hands[seat]],handCounts:s.hands.map(h=>h.length),stockCount:s.stock.length,discardTop:s.discard.at(-1)??'',discardCount:s.discard.length,frozen:!s.melds[side(s,seat)].some(m=>m.rank!=='3')||s.discard.some(c=>wild(c)||rank(c)==='3'&&['diamonds','hearts'].includes(C.get(c).suit)),melds:clone(s.melds),reds:clone(s.reds),permission:s.permission,actions:[...new Set(safe.map(c=>c.type))],witnesses:safe,discardHistory:observed.map(x=>({kind:x.kind,seat:x.seat,card:x.card??''}))};return p}
const compact=s=>({...s,events:[],history:[]});
export function chooseCanastaAI(s,level='Medium',{observed,decider=rankedCanastaActions}={}){const seat=aiActingSeat(s);if(seat<0||s.phase==='match')return null;const state=compact(s),witnesses=canastaLegalMoves(state,seat),p=observeCanastaAI(s,seat,witnesses,observed??publicDiscardHistory(s));let result;try{result=decider(p,normalDifficulty(level))}catch{result={ranked:[],evaluated:0,budget:0}}
 const ranked=Array.isArray(result?.ranked)?result.ranked.slice(0,8):[],legal=new Set(p.actions);let rejected=0;
 for(const c of ranked){if(!c||c.seat!==seat||c.version!==s.version||!legal.has(c.type)){rejected++;continue}const r=c.type==='next'?{ok:true}:applyCanasta(state,c);if(r.ok)return {command:c,evaluated:result.evaluated??0,budget:result.budget??0,rejected,fallback:false};rejected++}
 // Canonical witnesses have already been derived for this exact seat/version. Validate fallback too.
 for(const k of ['out','capture','meld','draw','discard','respond','next']){const c=witnesses.find(x=>x.type===k);if(c&&(c.type==='next'||applyCanasta(state,c).ok))return {command:c,evaluated:result?.evaluated??0,budget:result?.budget??0,rejected,fallback:true}}
 return null}
