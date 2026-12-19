// GO-3 v1 deterministic, transport-independent rules.
export const SPEC="1989 Japanese rules foundation; 19x19; integer half points; fixed handicap 2-9; simple ko; repeated whole-board positions require bilateral no-result agreement; two passes stop play; bilateral dead and seki agreement, disputed life/death requires adjudication or resumed play; clocks supplied by trusted authority; disconnected sessions retain state.";
export const VERSION='v1', SIZE=19, BLACK=1, WHITE=2;
const fail=m=>{throw Error(m)}, need=(v,m)=>{if(!v)fail(m)}, other=c=>3-c;
const int=(v,a,b)=>Number.isSafeInteger(v)&&v>=a&&v<=b;
const point=p=>int(p,0,360);
const adj=p=>[p%19?p-1:-1,p%19<18?p+1:-1,p>=19?p-19:-1,p<342?p+19:-1].filter(x=>x>=0);
export function group(b,p){need(point(p)&&b[p]!==0,'empty group');const c=b[p],seen=new Set([p]),lib=new Set(),q=[p];for(const x of q)for(const n of adj(x)){if(!b[n])lib.add(n);else if(b[n]===c&&!seen.has(n)){seen.add(n);q.push(n)}}return {stones:[...seen].sort((a,b)=>a-b),liberties:[...lib].sort((a,b)=>a-b)}}
const key=b=>b.join('');
const stars=[60,300,72,288,180,174,186,66,294];
export function handicapPoints(n){need(n===0||int(n,2,9),'handicap');if(!n)return [];const p=stars.slice(0,Math.min(n,4));if(n===5||n===7||n===9)p.push(180);if(n>=6)p.push(174,186);if(n>=8)p.push(66,294);return p.sort((a,b)=>a-b)}
export function create({handicap=0,komi=handicap?1:13,clock=0}={}){need(int(komi,-100,100)&&int(clock,0,86400000),'config');const board=Array(361).fill(0);for(const p of handicapPoints(handicap))board[p]=1;return {version:VERSION,handicap,komi,clock,board,turn:handicap?2:1,phase:'active',captures:[0,0],remaining:[clock,clock],ko:-1,passes:0,positions:[key(board)],dead:[],seki:[],accepted:[false,false],cycle:false,winner:0,reason:'',scores:[0,0],history:[]}}
export function placement(s,p){need(point(p)&&!s.board[p],'occupied or invalid');need(p!==s.ko,'ko');const b=s.board.slice(),c=s.turn;b[p]=c;const removed=[];for(const n of adj(p))if(b[n]===other(c)){const g=group(b,n);if(!g.liberties.length){for(const x of g.stones)b[x]=0;removed.push(...g.stones)}}const g=group(b,p);need(g.liberties.length,'suicide');return {board:b,removed,ko:removed.length===1&&g.stones.length===1&&g.liberties.length===1?removed[0]:-1}}
export function score(s){const b=s.board.slice(),scores=s.captures.map(x=>x*2),seki=new Set(s.seki);scores[1]+=s.komi;for(const p of s.dead){scores[other(b[p])-1]+=2;b[p]=0}const seen=new Set();for(let p=0;p<361;p++){if(b[p]||seen.has(p))continue;const q=[p],border=new Set();let neutral=false;seen.add(p);for(const x of q)for(const n of adj(x)){if(b[n]){border.add(b[n]);if(seki.has(n))neutral=true}else if(!seen.has(n)){seen.add(n);q.push(n)}}if(!neutral&&border.size===1)scores[[...border][0]-1]+=2*q.length}return scores}
const reset=s=>{s.dead=[];s.seki=[];s.accepted=[false,false]};
const end=(s,w,r)=>{s.phase='finished';s.winner=w;s.reason=r;s.turn=0};
const freeze=o=>{if(o&&typeof o==='object'&&!Object.isFrozen(o)){Object.values(o).forEach(freeze);Object.freeze(o)}return o};
function transition(state,a){const s=structuredClone(state);need(s.phase!=='finished','finished');need(a&&int(a.actor,1,2)&&typeof a.type==='string','action');const c=a.actor,t=a.type;const allowed={place:['type','actor','point','elapsed'],pass:['type','actor','elapsed'],resign:['type','actor'],timeout:['type','actor','elapsed'],dead:['type','actor','point'],seki:['type','actor','point'],accept:['type','actor'],resume:['type','actor'],noresult:['type','actor']}[t];need(allowed&&Object.keys(a).every(k=>allowed.includes(k))&&(!Object.hasOwn(a,'point')||point(a.point))&&(!Object.hasOwn(a,'elapsed')||int(a.elapsed,0,86400000)),'action fields');
 if(t==='resign')end(s,other(c),'resign');
 else if(t==='timeout'){need(s.phase==='active'&&c===s.turn&&s.clock>0&&int(a.elapsed,s.remaining[c-1],86400000),'timeout');s.remaining[c-1]=0;end(s,other(c),'timeout')}
 else if(s.phase==='active'){need(c===s.turn&&['place','pass'].includes(t),'turn');const elapsed=a.elapsed??0;need(int(elapsed,0,86400000)&&(!s.clock?elapsed===0:elapsed<s.remaining[c-1]),'elapsed');if(s.clock)s.remaining[c-1]-=elapsed;
 if(t==='pass'){s.ko=-1;s.passes++;s.turn=other(c);if(s.passes===2){s.phase='scoring';reset(s)}}else{const p=placement(s,a.point);s.board=p.board;s.captures[c-1]+=p.removed.length;s.ko=p.ko;s.passes=0;s.turn=other(c);const k=key(s.board);if(s.positions.includes(k)){s.phase='cycle';s.cycle=true;reset(s)}s.positions.push(k)}}
 else if(s.phase==='cycle'){need(t==='noresult'||t==='resume','cycle decision');if(t==='resume'){s.phase='active';s.cycle=false;reset(s)}else{s.accepted[c-1]=true;if(s.accepted.every(Boolean))end(s,0,'no-result')}}
 else{need(s.phase==='scoring','phase');if(t==='resume'){s.phase='active';s.turn=other(c);s.passes=0;s.ko=-1;reset(s)}
 else if(t==='accept'){s.accepted[c-1]=true;if(s.accepted.every(Boolean)){s.scores=score(s);end(s,s.scores[0]===s.scores[1]?0:s.scores[0]>s.scores[1]?1:2,'score')}}
 else{need(['dead','seki'].includes(t)&&point(a.point)&&s.board[a.point],'mark group');const g=group(s.board,a.point).stones;const field=t==='dead'?'dead':'seki',opposite=t==='dead'?'seki':'dead';const on=g.every(p=>s[field].includes(p));s[field]=[...s[field].filter(p=>!g.includes(p)),...on?[]:g].sort((a,b)=>a-b);s[opposite]=s[opposite].filter(p=>!g.includes(p));s.accepted=[false,false]}}
 s.history.push({...a});need(s.history.length<=4096,'history limit');return s}
export function replay(config,actions){need(Array.isArray(actions)&&actions.length<=4096,'history');let s=create(config);for(const a of actions)s=transition(s,a);return freeze(s)}
export const canonical=s=>JSON.stringify(s,(_,v)=>v&&typeof v==='object'&&!Array.isArray(v)?Object.fromEntries(Object.keys(v).sort().map(k=>[k,v[k]])):v);
export function validate(s){const rebuilt=replay({handicap:s.handicap,komi:s.komi,clock:s.clock},s.history);need(canonical(rebuilt)===canonical(s),'invalid saved state');return true}
export function apply(s,a){validate(s);return freeze(transition(s,a))}
export async function rulesHash(){const bytes=new TextEncoder().encode('go\nv1\n'+SPEC);return [...new Uint8Array(await crypto.subtle.digest('SHA-256',bytes))].map(x=>x.toString(16).padStart(2,'0')).join('')}
