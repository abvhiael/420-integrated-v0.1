// GO-3 v1 deterministic, transport-independent rules.
export const SPEC="1989 Japanese rules foundation; 19x19; integer half points; fixed handicap 2-9; simple ko; repeated whole-board positions require bilateral no-result agreement; two passes stop play; separate hypothetical confirmation board with ko-specific passes; bilateral dead and seki agreement; clocks supplied by trusted authority; disconnected sessions retain state.";
export const VERSION='v1', SIZE=19, BLACK=1, WHITE=2;
const fail=m=>{throw Error(m)}, need=(v,m)=>{if(!v)fail(m)}, other=c=>3-c;
const int=(v,a,b)=>Number.isSafeInteger(v)&&v>=a&&v<=b;
const point=p=>int(p,0,360);
const adj=p=>[p%19?p-1:-1,p%19<18?p+1:-1,p>=19?p-19:-1,p<342?p+19:-1].filter(x=>x>=0);
export function group(b,p){need(point(p)&&b[p]!==0,'empty group');const c=b[p],seen=new Set([p]),lib=new Set(),q=[p];for(const x of q)for(const n of adj(x)){if(!b[n])lib.add(n);else if(b[n]===c&&!seen.has(n)){seen.add(n);q.push(n)}}return {stones:[...seen].sort((a,b)=>a-b),liberties:[...lib].sort((a,b)=>a-b)}}
const key=b=>b.join('');
const stars=[60,300,72,288,180,174,186,66,294];
export function handicapPoints(n){need(n===0||int(n,2,9),'handicap');if(!n)return [];const p=stars.slice(0,Math.min(n,4));if(n===5||n===7||n===9)p.push(180);if(n>=6)p.push(174,186);if(n>=8)p.push(66,294);return p.sort((a,b)=>a-b)}
export function create({handicap=0,komi=handicap?1:13,clock=0}={}){need(int(komi,-100,100)&&int(clock,0,86400000),'config');const board=Array(361).fill(0);for(const p of handicapPoints(handicap))board[p]=1;return {confirmation:[],confirmationTurn:0,confirmationBans:[[],[]],version:VERSION,handicap,komi,clock,board,turn:handicap?2:1,phase:'active',captures:[0,0],remaining:[clock,clock],ko:-1,passes:0,positions:[key(board)],dead:[],seki:[],accepted:[false,false],cycle:false,winner:0,reason:'',scores:[0,0],history:[]}}
export function placement(s,p){need(point(p)&&!s.board[p],'occupied or invalid');need(p!==s.ko,'ko');const b=s.board.slice(),c=s.turn;b[p]=c;const removed=[];for(const n of adj(p))if(b[n]===other(c)){const g=group(b,n);if(!g.liberties.length){for(const x of g.stones)b[x]=0;removed.push(...g.stones)}}const g=group(b,p);need(g.liberties.length,'suicide');return {board:b,removed,ko:removed.length===1&&g.stones.length===1&&g.liberties.length===1?removed[0]:-1}}
// Article 8 and Article 10, conditional on agreed Article 7 status marks.
// Cell codes match the Go implementation.
export function classifyTerritory(s){
 const dead=new Set(s.dead),removed=new Set(s.dead);
 for(;;){
  const b=s.board.slice();for(const p of removed)b[p]=0;
  const groups=Array(361);for(let p=0;p<361;p++)if(b[p]&&!groups[p]){const g=group(b,p).stones;for(const x of g)groups[x]=g}
  const seki=new Set(),mark=p=>{if(b[p]&&!dead.has(p))for(const x of groups[p])if(!dead.has(x))seki.add(x)};
  // Article 8: seki is derived from dame adjoining living groups.
  // A proposed seki mark cannot manufacture dame or remove territory.
  const seen=new Set(),regions=[];
  for(let p=0;p<361;p++){if(b[p]||seen.has(p))continue;const points=[p],border=new Set(),colors=new Set();let invalid=false;seen.add(p);
   for(const x of points)for(const n of adj(x)){if(!b[n]){if(!seen.has(n)){seen.add(n);points.push(n)}}else if(!border.has(n)){border.add(n);if(dead.has(n))invalid=true;else colors.add(b[n])}}
   const owner=!invalid&&colors.size===1?[...colors][0]:0;
   if(!owner)for(const n of border)mark(n);
   regions.push({points,border,owner});
  }
  let changed=false;
  for(const reg of regions){const territorial=reg.owner!==0&&![...reg.border].some(n=>seki.has(n));
   for(const p of reg.points)if(removed.has(p)&&(!territorial||reg.owner!==other(s.board[p]))){for(const x of group(s.board,p).stones)if(removed.delete(x))changed=true}
  }
  if(changed)continue;
  const cells=Array(361).fill(0),scores=[s.captures[0]*2,s.captures[1]*2+s.komi];
  for(let p=0;p<361;p++){if(removed.has(p))scores[other(s.board[p])-1]+=2;if(b[p])cells[p]=dead.has(p)?9+b[p]:seki.has(p)?2+b[p]:b[p]}
  for(const reg of regions){let kind=7;if(reg.owner){kind=[...reg.border].some(n=>seki.has(n))?7+reg.owner:4+reg.owner;if(kind===4+reg.owner)scores[reg.owner-1]+=2*reg.points.length}for(const p of reg.points)cells[p]=kind}
  return {cells,removed:[...removed].sort((a,b)=>a-b),scores};
 }
}
export function score(s){return classifyTerritory(s).scores}
const reset=s=>{s.confirmation=[];s.confirmationTurn=0;s.confirmationBans=[[],[]];s.dead=[];s.seki=[];s.accepted=[false,false]};
const end=(s,w,r)=>{s.phase='finished';s.winner=w;s.reason=r;s.turn=0};
const freeze=o=>{if(o&&typeof o==='object'&&!Object.isFrozen(o)){Object.values(o).forEach(freeze);Object.freeze(o)}return o};
// Conservative two-vital-region proof, matching the Go fixed point.
export function unconditionalAlive(board){
 const alive=Array(361).fill(false);
 for(const color of [1,2]){
  const block=Array(361).fill(-1),groups=[];
  for(let p=0;p<361;p++)if(board[p]===color&&block[p]<0){const g=group(board,p).stones,id=groups.length;groups.push(g);for(const x of g)block[x]=id}
  const regions=[],seen=new Set();
  for(let p=0;p<361;p++){if(board[p]||seen.has(p))continue;const points=[p],boundary=new Set();let valid=true;seen.add(p);
   for(const x of points)for(const n of adj(x)){if(!board[n]){if(!seen.has(n)){seen.add(n);points.push(n)}}else if(board[n]!==color)valid=false;else boundary.add(block[n])}
   if(!valid||!boundary.size)continue;
   const vital=[...boundary].filter(id=>points.every(x=>adj(x).some(n=>block[n]===id)));
   regions.push({boundary,vital});
  }
  const active=groups.map(()=>true);
  for(;;){const counts=groups.map(()=>0);for(const reg of regions)if([...reg.boundary].every(id=>active[id]))for(const id of reg.vital)counts[id]++;
   let changed=false;for(let id=0;id<groups.length;id++)if(active[id]&&counts[id]<2){active[id]=false;changed=true}if(!changed)break;
  }
  for(let id=0;id<groups.length;id++)if(active[id])for(const p of groups[id])alive[p]=true;
 }
 return alive;
}

function transition(state,a){const s=structuredClone(state);need(s.phase!=='finished','finished');need(a&&int(a.actor,1,2)&&typeof a.type==='string','action');const c=a.actor,t=a.type;const allowed={place:['type','actor','point','elapsed'],pass:['type','actor','elapsed'],resign:['type','actor'],timeout:['type','actor','elapsed'],dead:['type','actor','point'],seki:['type','actor','point'],accept:['type','actor'],resume:['type','actor'],noresult:['type','actor'],'confirm-start':['type','actor'],'confirm-end':['type','actor'],'confirm-place':['type','actor','point'],'confirm-pass':['type','actor'],'confirm-ko-pass':['type','actor','point']}[t];need(allowed&&Object.keys(a).every(k=>allowed.includes(k))&&(!Object.hasOwn(a,'point')||point(a.point))&&(!Object.hasOwn(a,'elapsed')||int(a.elapsed,0,86400000)),'action fields');
 if(t==='resign')end(s,other(c),'resign');
 else if(t==='timeout'){need(s.phase==='active'&&c===s.turn&&s.clock>0&&int(a.elapsed,s.remaining[c-1],86400000),'timeout');s.remaining[c-1]=0;end(s,other(c),'timeout')}
 else if(s.phase==='active'){need(c===s.turn&&['place','pass'].includes(t),'turn');const elapsed=a.elapsed??0;need(int(elapsed,0,86400000)&&(!s.clock?elapsed===0:elapsed<s.remaining[c-1]),'elapsed');if(s.clock)s.remaining[c-1]-=elapsed;
 if(t==='pass'){s.ko=-1;s.passes++;s.turn=other(c);if(s.passes===2){s.phase='scoring';reset(s)}}else{const p=placement(s,a.point);s.board=p.board;s.captures[c-1]+=p.removed.length;s.ko=p.ko;s.passes=0;s.turn=other(c);const k=key(s.board);if(s.positions.includes(k)){s.phase='cycle';s.cycle=true;reset(s)}s.positions.push(k)}}
 else if(s.phase==='cycle'){need(t==='noresult'||t==='resume','cycle decision');if(t==='resume'){s.phase='active';s.cycle=false;reset(s)}else{s.accepted[c-1]=true;if(s.accepted.every(Boolean))end(s,0,'no-result')}}
 else if(s.phase==='confirmation'){if(t==='confirm-end'){s.phase='scoring';reset(s)}else confirm(s,a)}
 else{need(s.phase==='scoring','phase');if(t==='confirm-start'){s.phase='confirmation';s.confirmation=s.board.slice();s.confirmationTurn=other(c);s.confirmationBans=[[],[]];s.accepted=[false,false]}else if(t==='resume'){s.phase='active';s.turn=other(c);s.passes=0;s.ko=-1;reset(s)}
 else if(t==='accept'){need(!article7ScoringReview(s).some(g=>g.conflict),'article 7 scoring contradiction');s.accepted[c-1]=true;if(s.accepted.every(Boolean)){s.scores=score(s);end(s,s.scores[0]===s.scores[1]?0:s.scores[0]>s.scores[1]?1:2,'score')}}
 else{need(['dead','seki'].includes(t)&&point(a.point)&&s.board[a.point],'mark group');const g=group(s.board,a.point).stones,status=article7Proof(s.board,g[0]);need(t!=='dead'||status!=='alive','article 7 living group');need(t!=='seki'||status!=='dead','article 7 dead group');const field=t==='dead'?'dead':'seki',opposite=t==='dead'?'seki':'dead';const on=g.every(p=>s[field].includes(p));s[field]=[...s[field].filter(p=>!g.includes(p)),...on?[]:g].sort((a,b)=>a-b);s[opposite]=s[opposite].filter(p=>!g.includes(p));s.accepted=[false,false]}}
 s.history.push({...a});need(s.history.length<=4096,'history limit');if(s.history.length===4096&&s.phase!=='finished')end(s,0,'journal-capacity');return s}
export function replay(config,actions){need(Array.isArray(actions)&&actions.length<=4096,'history');let s=create(config);for(const a of actions)s=transition(s,a);return freeze(s)}
export const canonical=s=>JSON.stringify(s,(_,v)=>v&&typeof v==='object'&&!Array.isArray(v)?Object.fromEntries(Object.keys(v).sort().map(k=>[k,v[k]])):v);
export function validate(s){const rebuilt=replay({handicap:s.handicap,komi:s.komi,clock:s.clock},s.history);need(canonical(rebuilt)===canonical(s),'invalid saved state');return true}
export function apply(s,a){validate(s);return freeze(transition(s,a))}
export async function rulesHash(){const bytes=new TextEncoder().encode('go\nv1\n'+SPEC);return [...new Uint8Array(await crypto.subtle.digest('SHA-256',bytes))].map(x=>x.toString(16).padStart(2,'0')).join('')}

function confirm(s,a){const c=a.actor,t=a.type;need(c===s.confirmationTurn,'confirmation turn');if(t==='confirm-ko-pass'){need(s.confirmationBans[c-1].includes(a.point),'specific ko pass');s.confirmationBans[c-1]=s.confirmationBans[c-1].filter(p=>p!==a.point)}else if(t==='confirm-place'){const p=confirmationPlacement(s.confirmation,c,a.point,s.confirmationBans[c-1]);s.confirmationBans[c-1]=s.confirmationBans[c-1].filter(q=>q!==a.point);s.confirmation=p.board;if(p.ko>=0&&!s.confirmationBans[other(c)-1].includes(p.ko)){s.confirmationBans[other(c)-1].push(p.ko);s.confirmationBans[other(c)-1].sort((a,b)=>a-b)}}else need(t==='confirm-pass','confirmation action');s.confirmationTurn=other(c)}

// Article 7 proof in a region enclosed by independently living stones.
// Ordinary passes never clear a ko ban. A capture is not a death proof:
// a newly legal replacement is evaluated by the same life predicate.
function article7GraphProof(board,p,established=unconditionalAlive(board)){
 if(!point(p)||!board[p])return 'unknown';
 if(established[p])return 'alive';
 const color=board[p],region=[p],seen=new Set(region);
 for(const x of region){for(const n of adj(x))if(!established[n]&&!seen.has(n)){seen.add(n);region.push(n);if(region.length>10)return 'unknown'}}
 region.sort((a,b)=>a-b);
 const index=new Map(region.map((x,i)=>[x,i])),nodes=[],ids=new Map();
 const add=(b,turn,bans)=>{const k=region.map(x=>b[x]).join('')+':'+turn+':'+bans.join(':');if(ids.has(k))return ids.get(k);if(nodes.length>=8192)throw Error('article7 state bound');const id=nodes.length;ids.set(k,id);nodes.push({b,turn,bans,edges:[]});return id};
 try{
 add(board.slice(),3-color,[0,0]);
 for(const n of nodes){
  const move=(p)=>{try{const a=placement({board:n.b,turn:n.turn,ko:-1},p);if(a.removed.some(x=>established[x])||a.ko>=0&&!index.has(a.ko))return null;return a}catch{return null}};
  n.edges.push({to:add(n.b,3-n.turn,n.bans.slice()),p:-1});
  for(let i=0;i<region.length;i++){
   const bit=1<<i,p=region[i];
   if(n.bans[n.turn-1]&bit){const bans=n.bans.slice();bans[n.turn-1]&=~bit;n.edges.push({to:add(n.b,3-n.turn,bans),p:-1})}
   const a=move(p);if(!a||((n.bans[n.turn-1]&bit)&&a.ko>=0))continue;
   const bans=n.bans.slice();bans[n.turn-1]&=~bit;if(a.ko>=0)bans[2-n.turn]|=1<<index.get(a.ko);
   n.edges.push({to:add(a.board,3-n.turn,bans),p:i});
  }
 }
 }catch{return 'unknown'}
 // The target is not dead merely because a first replacement can be
 // captured. After the capture, the defender can force a sequence
 // ending in a newly enabled, recursively living placement.
 const N=nodes.length,L=region.length;
 let alive=Array.from({length:L},()=>new Uint8Array(N));
 const incoming=Array.from({length:N},()=>[]);
 let work=0;
 const charge=n=>{work+=n;if(work>3000000)throw Error('article7 proof work bound')};
 for(let i=0;i<N;i++){
  const n=nodes[i];for(const e of n.edges)incoming[e.to].push(i);
  n.mask=region.reduce((m,q,i)=>{let unavailable=!!n.b[q];if(!unavailable)try{placement({board:n.b,turn:color,ko:-1},q)}catch{unavailable=true}return m|(unavailable?1<<i:0)},0);
 }
 function replacementWin(mask,prior){
  const win=new Uint8Array(N),counts=new Uint16Array(N),q=[];
  const mark=id=>{if(!win[id]){win[id]=1;q.push(id)}};
  for(let id=0;id<N;id++){const n=nodes[id];charge(n.edges.length);if(n.turn===color&&n.edges.some(e=>e.p>=0&&(mask&(1<<e.p))&&prior[e.p][e.to]))mark(id)}
  for(let k=0;k<q.length;k++){charge(incoming[q[k]].length);for(const id of incoming[q[k]]){const n=nodes[id];if(n.turn===color||++counts[id]===n.edges.length)mark(id)}}
  return win;
 }
 function attack(i,prior,cache){
  const p=region[i],bad=new Uint8Array(N),unsafe=new Uint16Array(N),q=[];
  const check=id=>{const n=nodes[id];if(!bad[id]&&n.b[p]===color&&(n.turn!==color?unsafe[id]>0:unsafe[id]===n.edges.length)){bad[id]=1;q.push(id)}};
  const replacement=(before,id)=>{if(!cache.has(before.mask))cache.set(before.mask,replacementWin(before.mask,prior));return cache.get(before.mask)[id]};
  for(let id=0;id<N;id++){const n=nodes[id];if(n.b[p]!==color)continue;charge(n.edges.length);for(const e of n.edges)if(nodes[e.to].b[p]!==color&&!replacement(n,e.to))unsafe[id]++;check(id)}
  for(let k=0;k<q.length;k++){charge(incoming[q[k]].length);for(const id of incoming[q[k]])if(nodes[id].b[p]===color){unsafe[id]++;check(id)}}
  return bad;
 }
 // The least fixed point is a constructive proof of life. An upper
 // fixed-point approximation is deliberately conservative about death:
 // recursive loops without a constructive proof remain unresolved.
 try{
  for(let round=0;round<12;round++){
   const next=alive.map(a=>a.slice()),cache=new Map();let changed=false;
   for(let i=0;i<L;i++){const bad=attack(i,alive,cache);for(let id=0;id<N;id++)if(nodes[id].b[region[i]]===color&&!bad[id]&&!next[i][id]){next[i][id]=1;changed=true}}
   alive=next;if(alive[index.get(p)][0])return 'alive';if(!changed)break;
  }
  let upper=region.map(p=>Uint8Array.from(nodes,n=>n.b[p]===color?1:0));
  for(let round=0;round<12;round++){
   const next=upper.map(a=>a.slice()),cache=new Map();let changed=false;
   for(let i=0;i<L;i++){const bad=attack(i,upper,cache);for(let id=0;id<N;id++)if(bad[id]&&next[i][id]){next[i][id]=0;changed=true}}
   upper=next;if(!upper[index.get(p)][0])return 'dead';if(!changed)break;
  }
 }catch{return 'unknown'}
 return 'unknown';
}

// A second, bounded AND/OR reading path finds finite tactical proofs in
// regions too large for complete graph enumeration. Unproved branches,
// repeated states and exhausted work are unknown, never decisive verdicts.
export function article7Proof(board,p,established=unconditionalAlive(board)){
 const graph=article7GraphProof(board,p,established);
 if(graph!=='unknown')return graph;
 const tactical=article7TacticalProof(board,p,established);
 if(tactical!=='unknown')return tactical;
 if(article7NoncaptureProof(board,p,established))return 'alive';
 const recursive=article7RecursiveLocalProof(board,p,established);
 if(recursive!=='unknown')return recursive;
 const best=article7BestFirstProof(board,p,established);
 if(best!=='unknown')return best;
 if(article7PermanentOccupationProof(board,p,established))return 'dead';
 if(article7SekiCollapseProof(board,p,established))return 'dead';
 return article7BestFirstProof(board,p,established,true);
}
function article7TacticalProof(board,p,fixed){
 if(!point(p)||!board[p])return 'unknown';
 const color=board[p],region=[p],seen=new Set(region);
 for(const x of region)for(const n of adj(x))if(!fixed[n]&&!seen.has(n)){seen.add(n);region.push(n);if(region.length>60)return 'unknown'}
 region.sort((a,b)=>a-b);
 const stable=(b,p)=>{
  if(b[p]!==color)return false;
  const g=group(b,p);
  if(g.stones.some(x=>fixed[x]))return true;
  const stones=new Set(g.stones);let eyes=0;
  for(const x of g.liberties)if(adj(x).every(n=>stones.has(n))&&++eyes>=2)return true;
  return false;
 };
 const tryPlace=(b,c,p)=>{try{return placement({board:b,turn:c,ko:-1},p)}catch{return null}};
 let work=0;const limit=2048,memo=new Map(),stack=new Set();
 const stateKey=s=>region.map(x=>s.b[x]).join('')+':'+s.turn+':'+s.bans.map(x=>x.join(',')).join(';');
 function moves(s,target,goal){
  const out=[],lib=new Set(target>=0&&s.b[target]===color?group(s.b,target).liberties:[]);
  for(const p of region){
   if(s.bans[s.turn-1].includes(p)){
    const bans=s.bans.map(x=>x.slice());bans[s.turn-1]=bans[s.turn-1].filter(x=>x!==p);
    out.push({s:{b:s.b,turn:3-s.turn,bans},p:-1,priority:lib.has(p)?4:0});
   }
   const a=tryPlace(s.b,s.turn,p);if(!a||a.removed.some(x=>fixed[x])||(s.bans[s.turn-1].includes(p)&&a.ko>=0))continue;
   const bans=s.bans.map(x=>x.slice());bans[s.turn-1]=bans[s.turn-1].filter(x=>x!==p);
   if(a.ko>=0&&!bans[2-s.turn].includes(a.ko)){bans[2-s.turn].push(a.ko);bans[2-s.turn].sort((x,y)=>x-y)}
   const priority=(a.removed.includes(target)?100:0)+a.removed.length*10+(lib.has(p)?8:0)+(goal?.has(p)?5:0)+(s.turn===color&&stable(a.board,p)?50:0);
   out.push({s:{b:a.board,turn:3-s.turn,bans},p,priority});
  }
  out.push({s:{b:s.b,turn:3-s.turn,bans:s.bans},p:-1,priority:-1});
  return out.sort((a,b)=>b.priority-a.priority||a.p-b.p);
 }
 function read(s,target,goal,depth){
  if(++work>limit)return 0;
  if(target>=0&&stable(s.b,target))return 1;
  if(depth===0)return 0;
  const k=stateKey(s)+':'+target+':'+(goal?[...goal].join(','):'');
  const mk=k+':'+depth;
  if(memo.has(mk))return memo.get(mk);if(stack.has(k))return 0;
  stack.add(k);
  const defender=s.turn===color;let result=defender?-1:1;
  const next=moves(s,target,goal);
  if(target<0&&!region.some(p=>{const a=tryPlace(s.b,color,p);return a&&!a.removed.some(x=>fixed[x])})){
   stack.delete(k);memo.set(mk,-1);return -1;
  }
  for(const e of next){
   let v;
   if(target>=0){
    if(e.s.b[target]===color)v=read(e.s,target,null,depth-1);
    else{const mask=new Set(region.filter(x=>s.b[x]||!tryPlace(s.b,color,x)));v=read(e.s,-1,mask,depth-1)}
   }else if(defender&&e.p>=0&&goal.has(e.p)){
    v=stable(e.s.b,e.p)?1:read(e.s,e.p,null,depth-1);
    if(v!==1)v=Math.max(v,read(e.s,-1,goal,depth-1));
   }else v=read(e.s,-1,goal,depth-1);
   if((defender&&v===1)||(!defender&&v===-1)){result=v;break}
   if(v===0)result=0;
   if(work>limit){result=0;break}
  }
  stack.delete(k);memo.set(mk,result);return result;
 }
 for(let depth=1;depth<=8&&work<limit;depth++){
  const v=read({b:board,turn:3-color,bans:[[],[]]},p,null,depth);
  if(v===1)return 'alive';if(v===-1)return 'dead';
 }
 return 'unknown';
}

// Prove the stronger, noncapture branch of Article 7 by a finite
// coinductive safety strategy. Local stones occupy at most 60 bits;
// fixed boundary strings must have a liberty outside the closed region.
// A back edge discharges a safety obligation only within the current
// proof tree. Every attack response must succeed; failed capture-only
// searches do not prove death, because replacement may establish life.
export function article7LocalModel(board,p,fixed,allowExactBoundary=false){return article7LocalModelSupported(board,p,fixed,allowExactBoundary,null)}
function article7LocalModelSupported(board,p,fixed,allowExactBoundary,supported){
 if(!point(p)||!board[p]||fixed[p])return null;
 const color=board[p]-1,reg=[p],seen=new Set(reg);
 for(const x of reg)for(const y of adj(x))if(!fixed[y]&&!seen.has(y)){seen.add(y);reg.push(y);if(reg.length>60)return null}
 reg.sort((a,b)=>a-b);
 const checked=new Set();let exactBoundary=false;
 for(const x of reg)for(const q of adj(x))if(fixed[q]&&!checked.has(q)){
  if(!board[q])return null;
  const g=group(board,q);
  for(const n of g.stones){if(!fixed[n])return null;checked.add(n)}
  if(!g.liberties.some(n=>!seen.has(n))&&!supported?.[q]){if(!allowExactBoundary)return null;exactBoundary=true;}
 }
 const ix=new Map(reg.map((p,i)=>[p,i])),bits=reg.map((_,i)=>1n<<BigInt(i));
 const bitIndex=new Map(bits.map((b,i)=>[b,i]));
 const adjm=reg.map(p=>adj(p).reduce((a,q)=>a|(ix.has(q)?bits[ix.get(q)]:0n),0n));
 const bound=[0n,0n],start=[0n,0n];
 for(let i=0;i<reg.length;i++){
  if(board[reg[i]])start[board[reg[i]]-1]|=bits[i];
  for(const q of adj(reg[i]))if(fixed[q])bound[board[q]-1]|=bits[i];
 }
 const target=bits[ix.get(p)],base=exactBoundary?board.slice():null;
 function spread(m){let n=0n;while(m){const bit=m&-m;n|=adjm[bitIndex.get(bit)];m-=bit}return n}
 function chain(s,p){let g=p;for(;;){const n=g|(spread(g)&s);if(n===g)return g;g=n}}
 function count(m){let n=0;while(m){m&=m-1n;n++}return n}
 function move(s,t,i){
  // No imaginary liberties for an established boundary whose liberties
  // all lie in the region. Use exact canonical physical placement.
  if(exactBoundary){
   const b=base.slice();for(let j=0;j<reg.length;j++)b[reg[j]]=s[0]&bits[j]?1:s[1]&bits[j]?2:0;
   let a;try{a=placement({board:b,turn:t+1,ko:-1},reg[i])}catch{return null}
   if(a.removed.some(q=>!ix.has(q))||(a.ko>=0&&!ix.has(a.ko)))return null;
   const out=[0n,0n];for(let j=0;j<reg.length;j++)if(a.board[reg[j]])out[a.board[reg[j]]-1]|=bits[j];
   return {b:out,removed:a.removed.reduce((mask,q)=>mask|bits[ix.get(q)],0n),ko:a.ko<0?0n:bits[ix.get(a.ko)]};
  }
  const bit=bits[i];if((s[0]|s[1])&bit)return null;
  let a=s[t]|bit,b=s[1-t],removed=0n;
  for(let m=adjm[i]&b;m;m&=m-1n){const bit=m&-m;if(!(b&bit))continue;
   const g=chain(b,bit);if(!(g&bound[1-t])&&!(spread(g)&~(a|b))){b&=~g;removed|=g}
  }
  const g=chain(a,bit),lib=spread(g)&~(a|b);
  if(!(g&bound[t])&&!lib)return null;
  const out=[];out[t]=a;out[1-t]=b;
  const ko=!(g&bound[t])&&count(removed)===1&&count(g)===1&&count(lib)===1?removed:0n;
  return {b:out,removed,ko};
 }
 function stable(b,target){
  if(!(b[color]&target))return false;
  const g=chain(b[color],target);if(g&bound[color])return true;
  let eyes=0;
  for(let i=0;i<bits.length;i++)if(!((b[0]|b[1])&bits[i])&&!(adjm[i]&~g)&&!(bits[i]&bound[1-color])&&(adjm[i]&g)&&++eyes>=2)return true;
  return false;
 }
 return {color,reg,bits,start,target,spread,chain,count,move,stable,bound,exactBoundary};
}
export function article7NoncaptureProof(board,p,fixed){
 const model=article7LocalModel(board,p,fixed);if(!model)return false;
 const {color,bits,start,target,spread,chain,count,move,stable,bound}=model;
 const all=(1n<<BigInt(bits.length))-1n,stack=new Set(),memo=new Set(),failed=new Set();
 let work=0;const budget=bits.length<=30?60000:25000;
 function read(b,t,k,depth){
  if(++work>budget)return null;
  if(!(b[color]&target))return null;if(stable(b,target))return [];
  if(!depth)return null;
  // Only strings attached to externally immutable boundaries are
  // permanent separators. Two-eye strings are not used as separators
  // because their owner could voluntarily fill an eye.
  const solid=chain(b[0],b[0]&bound[0])|chain(b[1],b[1]&bound[1]);
  const area=chain(all&~solid,target);
  // Outside actions cannot affect the component through a permanent
  // wall. They are equivalent to an ordinary pass; they do not clear
  // an Article 7 ko-specific ban inside the component.
  const key=(b[0]&area)+','+(b[1]&area)+','+(solid&b[0])+','+(solid&b[1])+','+t+','+(k[0]&area)+','+(k[1]&area),mk=key+','+depth;
  if(memo.has(key))return [];if(stack.has(key))return [key];if(failed.has(mk))return null;
  stack.add(key);const defender=t===color,lib=spread(chain(b[color],target))&~(b[0]|b[1]),out=[];
  for(let i=0;i<bits.length;i++){
   const bit=bits[i];if(!(area&bit))continue;
   if(k[t]&bit){const bans=k.slice();bans[t]&=~bit;out.push({b,k:bans,rank:0});}
   const a=move(b,t,i);if(!a||((k[t]&bit)&&a.ko))continue;const bans=k.slice();bans[t]&=~bit;bans[1-t]|=a.ko;
   const rank=(a.removed&target?1000:0)+count(a.removed)*10+(lib&bit?5:0)+(defender&&stable(a.b,target)?200:0);
   out.push({b:a.b,k:bans,rank});
  }
  out.push({b,k,rank:defender?1:-1});out.sort((a,b)=>b.rank-a.rank);
  let ok=!defender,deps=new Set();
  for(const e of out){
   const res=read(e.b,1-t,e.k,depth-1);
   if(defender&&res!==null){ok=true;deps=new Set(res);break}
   if(!defender&&res===null){ok=false;break}
   if(res!==null)for(const d of res)deps.add(d);
   if(work>budget){ok=false;break}
  }
  stack.delete(key);if(!ok){failed.add(mk);return null}deps.delete(key);if(!deps.size)memo.add(key);return [...deps];
 }
 for(let d=4;d<=(bits.length<=30?52:36)&&work<budget;d+=4){const x=read(start,1-color,[0n,0n],d);if(x!==null&&!x.length)return true}
 return false;
}
// Prove either side independently. Survival is a safety obligation;
// replacement is a constructive reachability obligation. Back edges
// that cross the two obligations remain unresolved, never guessed.
// A cached certificate must have discharged every ancestor dependency.
export function article7RecursiveLocalProof(board,p,fixed){
 const model=article7LocalModel(board,p,fixed,true);if(!model)return 'unknown';
 const {color,bits,start,target:root,spread,chain,count,move,stable}=model;
 const moveCache=new Map();
 function moves(b,t,k){
  const key=b[0]+','+b[1]+','+t+','+k.join(',');
  if(moveCache.has(key))return moveCache.get(key);
  const out=[];
  for(let i=0;i<bits.length;i++){
   const bit=bits[i];if(k[t]&bit){const bans=k.slice();bans[t]&=~bit;out.push({b,k:bans,bit:0n,removed:0n});}
   const m=move(b,t,i);if(!m||((k[t]&bit)&&m.ko))continue;const bans=k.slice();bans[t]&=~bit;bans[1-t]|=m.ko;out.push({b:m.b,k:bans,bit,removed:m.removed});
  }
  out.push({b,k,bit:0n,removed:0n});
  if(moveCache.size<5000)moveCache.set(key,out);return out;
 }
 function prove(want){
  const stack=new Map(),phases=[],memo=new Set(),failed=new Set();let work=0;const budget=bits.length<=30?40000:15000;
  function read(b,t,k,target,goal,depth){
   if(++work>budget)return null;
   const survival=target!==0n;
   if(survival&&stable(b,target))return want===1?[]:null;
   if(!survival&&(!goal||!bits.some((bit,i)=>!((b[0]|b[1])&bit)&&move(b,color,i))))return want===-1?[]:null;
   if(depth===0)return null;
   const key=b[0]+','+b[1]+','+t+','+k.join(',')+','+target+','+goal,mk=key+','+depth;
   if(memo.has(key))return [];
   if(stack.has(key)){
    const j=stack.get(key);
    // Never discharge a mixed cycle without a constructive certificate.
    return phases.slice(j).every(x=>x===survival)&&(survival?1:-1)===want?[key]:null;
   }
   if(failed.has(mk))return null;
   stack.set(key,phases.length);phases.push(survival);
   const defender=t===color,existential=(defender?1:-1)===want,lib=survival?spread(chain(b[color],target))&~(b[0]|b[1]):0n;
   const out=moves(b,t,k).map(e=>({...e,rank:(e.removed&target?1000:0)+count(e.removed)*10+(lib&e.bit?5:0)+(defender&&survival&&stable(e.b,target)?200:0)+(!survival&&defender&&(goal&e.bit)?200:0)+(!e.bit?(defender?1:-1):0)})).sort((a,b)=>b.rank-a.rank);
   let success=!existential,dependencies=new Set();
   for(const e of out){
    let res;
    if(survival){
     if(e.b[color]&target)res=read(e.b,1-t,e.k,target,0n,depth-1);
     else{let mask=b[0]|b[1];for(let i=0;i<bits.length;i++)if(!(mask&bits[i])&&!move(b,color,i))mask|=bits[i];res=read(e.b,1-t,e.k,0n,mask,depth-1)}
    }else if(defender&&e.bit&&(e.bit&goal)){
     const a=read(e.b,1-t,e.k,e.bit,0n,depth-1);
     if(want===1)res=a??read(e.b,1-t,e.k,0n,goal,depth-1);
     else if(a===null)res=null;
     else{const z=read(e.b,1-t,e.k,0n,goal,depth-1);res=z===null?null:[...a,...z]}
    }else res=read(e.b,1-t,e.k,0n,goal,depth-1);
    if(existential&&res!==null){success=true;dependencies=new Set(res);break}
    if(!existential&&res===null){success=false;break}
    if(res!==null)for(const d of res)dependencies.add(d);
    if(work>budget){success=false;break}
   }
   phases.pop();stack.delete(key);
   if(!success){failed.add(mk);return null}
   dependencies.delete(key);const ret=[...dependencies];if(!ret.length)memo.add(key);return ret;
  }
  for(let depth=6;depth<=(bits.length<=30?60:42)&&work<budget;depth+=6){const result=read(start,1-color,[0n,0n],root,0n,depth);if(result!==null&&!result.length)return true}
  return false;
 }
 return prove(1)?'alive':prove(-1)?'dead':'unknown';
}

// Bounded best-first proof-number search. Unknown leaves carry positive
// proof/disproof numbers, and a mixed cycle is blocked, not adjudicated.
// The tree retains ancestor identity rather than merging histories;
// therefore a discharged cycle refers to a concrete ancestor obligation.
export function article7BestFirstProof(board,p,fixed,strictReplacement=false,obligationLimit=1024,stats=null){
 const m=article7LocalModel(board,p,fixed,true);if(!m||(strictReplacement&&m.bits.length>30))return 'unknown';
 const {color,bits,start,target:root,spread,chain,count,move,stable,bound}=m;
 // Separate each committed replacement into a finite capture proof.
 // Capturing it creates a recursive continuation obligation, which
 // must be discharged before the outer solver can certify death.
 const committedReplacement=-1n;
 const certified=new Map();if(stats)Object.assign(stats,{nodes:0,expanded:0,reused:0,closedCycles:0,deferred:0});
 const INF=1000000000,maxNodes=strictReplacement?140000:bits.length<=30?100000:50000,maxDepth=bits.length<=30?120:100,maxExpanded=strictReplacement?28000:bits.length<=30?20000:10000;
 function solve(initial){
 let nodes=0,expanded=0;const cache=new Map();
 function key(b,t,k,target,goal){return b[0]+','+b[1]+','+t+','+k.join(',')+','+target+','+goal}
 function node(b,t,k,target,goal,parent,choice=false){
  nodes++;if(stats)stats.nodes++;
  if(target&&!choice){const g=chain(b[color],target);if(g)target=g&-g;}
  if(strictReplacement&&!choice&&!target)goal&=~(chain(b[0],b[0]&bound[0])|chain(b[1],b[1]&bound[1]));
  const n={b,t,k,target,goal,parent,choice,pn:1,dn:1,children:null,depth:parent?parent.depth+1:0,terminal:false,or:choice||t===color};
  n.key=key(b,t,k,target,goal);n.proof=n.key+','+(choice?1:0);n.cycles=new Set();n.external=false;
  const survival=target!==0n;const finish=v=>{n.pn=v===1?0:INF;n.dn=v===-1?0:INF;n.terminal=true;return n};
  if(certified.has(n.proof)){if(stats)stats.reused++;return finish(certified.get(n.proof))}
  if(n.depth>=maxDepth)return finish(0);
  if(choice)return n;
  if(survival&&stable(b,target)){certified.set(n.proof,1);return finish(1)}
  if(!survival&&(!goal||!bits.some((bit,i)=>!((b[0]|b[1])&bit)&&move(b,color,i)))){if(!strictReplacement||goal)certified.set(n.proof,-1);return finish(-1)}
  let same=true;for(let a=parent;a;a=a.parent){if(!a.choice){if((a.target!==0n)!==survival)same=false;if(a.key===n.key){if(same)n.cycles.add(a.proof);return finish(same?(survival?1:-1):0)}}}
  if(survival){const g=chain(b[color],target),libs=count(spread(g)&~(b[0]|b[1]));n.pn=Math.max(1,4-libs);n.dn=Math.max(1,libs)}
  else{n.pn=2;n.dn=1}
  return n;
 }
 const rootNode=initial?node(initial.b,initial.t,initial.k,0n,initial.g,null):node(start,1-color,[0n,0n],root,0n,null);
 function update(n){
  if(!n.children)return;let pn=n.or?INF:0,dn=n.or?0:INF;
  for(const c of n.children){if(n.or){pn=Math.min(pn,c.pn);dn=Math.min(INF,dn+c.dn)}else{pn=Math.min(INF,pn+c.pn);dn=Math.min(dn,c.dn)}}
  n.pn=pn;n.dn=dn;if(pn&&dn)return;
  // Only independently closed proof certificates can be shared across
  // transpositions or recursive replacement obligations.
  const want=dn===0?-1:1,cycles=new Set(),existential=n.or===(want===1);let external=false;
  for(const c of n.children){if((want===1&&c.pn)||(want===-1&&c.dn))continue;for(const d of c.cycles)cycles.add(d);if(c.external||c.dep?.g)external=true;if(existential)break}
  if(cycles.has(n.proof)&&stats)stats.closedCycles++;cycles.delete(n.proof);n.cycles=cycles;n.external=external;if(!external&&!cycles.size)certified.set(n.proof,want);
 }
 function moves(b,t,k){
  const s=key(b,t,k,0n,0n);if(cache.has(s))return cache.get(s);const out=[];
  for(let i=0;i<bits.length;i++){const bit=bits[i];if(k[t]&bit){const bans=k.slice();bans[t]&=~bit;out.push({b,k:bans,bit:0n,removed:0n});}
   const a=move(b,t,i);if(!a||((k[t]&bit)&&a.ko))continue;const bans=k.slice();bans[t]&=~bit;bans[1-t]|=a.ko;out.push({b:a.b,k:bans,bit,removed:a.removed})}
  out.push({b,k,bit:0n,removed:0n});if(cache.size<5000)cache.set(s,out);return out;
 }
 function expand(n){
  expanded++;if(stats)stats.expanded++;
  const {b,t,k,target,goal}=n,survival=target!==0n,defender=t===color;
  if(n.choice){n.children=[node(b,t,k,target,strictReplacement?committedReplacement:0n,n),node(b,t,k,0n,goal,n)];update(n);return}
  const lib=survival?spread(chain(b[color],target))&~(b[0]|b[1]):0n;
  const out=moves(b,t,k).map(e=>({...e,rank:(e.removed&target?1000:0)+count(e.removed)*10+(lib&e.bit?5:0)+(defender&&survival&&stable(e.b,target)?200:0)+(!survival&&defender&&(goal&e.bit)?200:0)+(!e.bit?(defender?1:-1):0)})).sort((a,b)=>b.rank-a.rank);
  let mask=null;n.children=[];
  for(const e of out){
   let child;
   if(survival){
    if(e.b[color]&target)child=node(e.b,1-t,e.k,target,goal,n);
    else if(strictReplacement&&goal===committedReplacement){
     child=node(e.b,1-t,e.k,0n,0n,n);
     let next=b[0]|b[1];for(let i=0;i<bits.length;i++)if(!(next&bits[i])&&!move(b,color,i))next|=bits[i];
     child.dep={b:e.b,t:1-t,k:e.k,g:next&~(chain(e.b[0],e.b[0]&bound[0])|chain(e.b[1],e.b[1]&bound[1]))};child.external=!!child.dep.g;if(child.external&&stats)stats.deferred++;
    }
    else{if(mask===null){mask=b[0]|b[1];for(let i=0;i<bits.length;i++)if(!(mask&bits[i])&&!move(b,color,i))mask|=bits[i]}child=node(e.b,1-t,e.k,0n,mask,n)}
   }else if(defender&&e.bit&&(e.bit&goal))child=node(e.b,1-t,e.k,e.bit,goal,n,true);
   else child=node(e.b,1-t,e.k,0n,goal,n);
   n.children.push(child);
   // Only short-circuit on a logically decisive existential child.
   if((n.or&&child.pn===0)||(!n.or&&child.dn===0))break;
  }
  update(n);
 }
 while(rootNode.pn&&rootNode.dn&&nodes<maxNodes&&expanded<maxExpanded){
  let n=rootNode,refreshed=false;
  while(n.children){
   for(const c of n.children){if(c.terminal||!c.pn||!c.dn)continue;if(certified.has(c.proof)){if(stats)stats.reused++;const v=certified.get(c.proof);c.pn=v===1?0:INF;c.dn=v===-1?0:INF;c.terminal=true;c.children=null;c.cycles=new Set();c.external=false}}
   update(n);if(!n.pn||!n.dn){for(let a=n.parent;a;a=a.parent)update(a);refreshed=true;break}
   let best=null;for(const c of n.children){if(c.pn===INF&&c.dn===INF)continue;if(!best||(n.or?c.pn<best.pn:c.dn<best.dn))best=c}
   if(!best)break;n=best;
  }
  if(refreshed)continue;if(n.children||n.terminal)break;
  expand(n);for(let a=n.parent;a;a=a.parent)update(a);
 }
 const status=rootNode.pn===0?'alive':rootNode.dn===0?'dead':'unknown';
 if(!strictReplacement||status!=='dead')return {status,deps:[],nodes};
 const deps=[],walk=[rootNode];
 // A disproof must cover every defender choice and at least one
 // attacker choice. Retain continuation obligations only from that
 // actual disproof strategy, not from abandoned search branches.
 for(const n of walk){
  if(n.dep){if(n.dep.g)deps.push(n.dep);continue}
  if(!n.children)continue;
  if(n.or)walk.push(...n.children);else walk.push(n.children.find(c=>c.dn===0));
 }
 return {status,deps,nodes};
 }
 const first=solve(null);
 if(!strictReplacement||first.status!=='dead')return first.status;
 // Close the recursive dependency graph. Each edge follows a real
 // capture of a committed replacement. Repeated obligations therefore
 // cannot certify an uncapturable replacement. A larger goal offers
 // more defender choices, so its closed disproof covers a subset.
 const pending=first.deps.slice(),seen=new Map();let work=first.nodes,checked=0;
 const occupation={work:0,limit:300000,good:new Set()};
 for(const a of pending){
  const k=a.b.join(',')+','+a.t+','+a.k.join(','),old=seen.get(k)||[];
  if(old.some(g=>(g&a.g)===a.g))continue;
  if(++checked>obligationLimit||work>600000)return 'unknown';
  seen.set(k,[...old.filter(g=>(g&a.g)!==g),a.g]);
  const result=solve(a);work+=result.nodes;
  if(work>600000)return 'unknown';
  if(result.status!=='dead'){
   // No defender stones remain. Prove that every invasion/replacement
   // can be eliminated by finite occupation. Failure is still unknown.
   if(!a.b[color]&&result.status==='unknown'&&article7OccupationFrom(m,a.b,a.t,a.k,occupation))continue;
   return 'unknown';
  }
  pending.push(...result.deps);
 }
 return 'dead';
}

// A prior ko ban forbids a ko recapture, not a later non-ko capture at the intersection.
export function confirmationPlacement(board,actor,p,bans){const a=placement({board,turn:actor,ko:-1},p);need(!bans.includes(p)||a.ko<0,'confirmation ko');return a}

// Sufficient death proof: force irreversible occupation of a closed region.
// No replacement stone there can survive. Search exhaustion is not a verdict.
// Certify independent exterior support in a region enclosed by this
// exact established string, with no cyclic boundary dependency.
function article7ExteriorSupport(m,boundary){
 if(!m||m.exactBoundary||m.reg.length>18)return false;
 const attacker=1-m.color,walls=new Set(boundary),ix=new Map(m.reg.map((p,i)=>[p,i])),adjm=m.bits.map(()=>0n);let touch=0n;
 for(let i=0;i<m.reg.length;i++)for(const q of adj(m.reg[i])){if(walls.has(q))touch|=m.bits[i];else if(ix.has(q))adjm[i]|=m.bits[ix.get(q)];else return false}
 if(!touch)return false;
 const good=new Set(),stack=new Set(),bad=new Set();let work=0;const limit=800000;
 function secure(b){const solid=m.chain(b[attacker],b[attacker]&touch);let eyes=0;for(let i=0;i<m.bits.length;i++){const bit=m.bits[i];if(!((b[0]|b[1])&bit)&&!(adjm[i]&~solid)&&((adjm[i]&solid)||(touch&bit)))eyes++}return [eyes,solid]}
 function read(b,k,t,d){
  if(++work>limit)return false;const [eyes,solid]=secure(b);if(eyes>=2)return true;
  const key=b[0]+','+b[1]+','+k[0]+','+k[1]+','+t,dk=key+','+d;
  if(!d||stack.has(key)||bad.has(dk))return false;if(good.has(key))return true;stack.add(key);
  const attack=t===attacker,out=[];
  for(let i=0;i<m.bits.length;i++){const bit=m.bits[i];if(k[t]&bit){const next=k.slice();next[t]&=~bit;out.push({b,k:next,t:1-t,rank:0})}
   const a=m.move(b,t,i);if(!a||((k[t]&bit)&&a.ko))continue;const [e,n]=secure(a.b);
   // Do not spend the final internal liberty using disputed exterior support.
   if(attack){const before=(m.spread(solid)|touch)&~(b[0]|b[1]),after=(m.spread(n)|touch)&~(a.b[0]|a.b[1]);if(before&&!after)continue}
   const next=k.slice();next[t]&=~bit;next[1-t]|=a.ko;let rank=e*500+m.count(a.removed)*50+m.count(n)*10-m.count(a.b[m.color]);if(!attack)rank=-rank;
   out.push({b:a.b,k:next,t:1-t,rank});
  }
  out.push({b,k,t:1-t,rank:-1});out.sort((a,b)=>b.rank-a.rank);let ok=!attack;
  for(const e of out){const v=read(e.b,e.k,e.t,d-1);if(attack&&v){ok=true;break}if(!attack&&!v){ok=false;break}if(work>limit){ok=false;break}}
  stack.delete(key);if(ok)good.add(key);else bad.add(dk);return ok;
 }
 for(let d=4;d<=80&&work<limit;d+=4)if(read(m.start,[0n,0n],attacker,d))return true;return false;
}

// Separate Article 7 confirmations: first independently prove death and
// exterior two-eye support, then adjudicate the dependent seki component.
// Never remove stones from the actual board or promote an unknown group.
export function article7SekiCollapseProof(board,p,fixed){
 const m=article7LocalModel(board,p,fixed,true);if(!m||!m.exactBoundary||m.reg.length>30)return false;
 const inside=new Set(m.reg),checked=new Set(),supported=Array(361).fill(false);let attempts=0,blocked=0;
 for(const x of m.reg)for(const q of adj(x)){if(!fixed[q]||checked.has(q))continue;const g=group(board,q);for(const n of g.stones)checked.add(n);if(g.liberties.some(n=>!inside.has(n)))continue;if(board[q]!==3-board[p])return false;blocked++;
  const candidates=Array(361).fill(false);for(const n of g.stones)for(const y of adj(n))if(!inside.has(y)&&!fixed[y]&&board[y]===board[p])candidates[y]=true;
  const seen=new Set();let proved=false;
  for(let y=0;y<361;y++){if(!candidates[y]||seen.has(y))continue;const other=article7LocalModel(board,y,fixed);if(!other)continue;for(const n of other.reg){seen.add(n);if(inside.has(n))return false}if(++attempts>8)return false;
   if(!article7OccupationFrom(other,other.start,1-other.color,[0n,0n]))continue;if(!article7ExteriorSupport(other,g.stones))continue;proved=true;break;
  }
  if(!proved)return false;for(const n of g.stones)supported[n]=true;
 }
 if(!blocked)return false;const dependent=article7LocalModelSupported(board,p,fixed,false,supported);
 if(!dependent||dependent.reg.length!==m.reg.length||dependent.reg.some((q,i)=>q!==m.reg[i]))return false;
 return article7OccupationFrom(dependent,dependent.start,1-dependent.color,[0n,0n]);
}

export function article7PermanentOccupationProof(board,p,fixed){
 const m=article7LocalModel(board,p,fixed);
 return m?article7OccupationFrom(m,m.start,1-m.color,[0n,0n]):false;
}
// A finite permanent-occupation certificate can discharge a replacement
// continuation independently of the recursive proof-number search.
// The optional shared budget belongs to one compact model/query only.
export function article7OccupationFrom(m,initial,actor,bans,shared=null){
 if(!m||m.exactBoundary||m.bits.length>30)return false;
 const {color,bits,start,spread,chain,count,move,bound}=m,attacker=1-color,all=(1n<<BigInt(bits.length))-1n;
 if(!bound[attacker])return false;
 const target=start[color]&-start[color];
 // Partition only through strings permanently attached to the fixed attacker boundary.
 function activeArea(b){
  const solid=chain(b[attacker],b[attacker]&bound[attacker]);
  let remaining=all&~solid,active=0n;const adjacent=spread(solid)|bound[attacker];
  while(remaining){const component=chain(remaining,remaining&-remaining);remaining&=~component;
   if((component&~adjacent)||(component&bound[color]))active|=component;
  }
  return active;
 }
 function prove(style,limit){
  let work=0;const good=shared?.good??new Set(),bad=new Set(),stack=new Set(),cache=new Map();
  function read(b,t,k,depth){
   if(++work>limit||(shared&&++shared.work>shared.limit))return false;
   const solid=chain(b[attacker],b[attacker]&bound[attacker]);
   if(solid===all)return true;
   if(b[color]&bound[color])return false;
   // If every remaining point touches the permanent attacker network
   // and none touches the defender boundary, each attacker placement
   // permanently fills a liberty until all defender stones are captured.
   const remaining=all&~solid;
   if(!(remaining&~(spread(solid)|bound[attacker]))&&!(remaining&bound[color]))return true;
   const active=style===2?activeArea(b):all;
   if(!active)return true;
   if(depth===0)return false;
   const key=b[0]+','+b[1]+','+t+','+k.join(','),dk=key+','+depth;
   if(good.has(key))return true;if(bad.has(dk)||stack.has(key))return false;stack.add(key);
   const attack=t===attacker;let out=cache.get(key);
   if(!out){
    out=[];
    for(let i=0;i<bits.length;i++){
     const bit=bits[i];if(!(active&bit))continue;
     if(k[t]&bit){const bans=k.slice();bans[t]&=~bit;out.push({b,k:bans,rank:0})}
     const a=move(b,t,i);if(!a||((k[t]&bit)&&a.ko))continue;
     const bans=k.slice();bans[t]&=~bit;bans[1-t]|=a.ko;
     const nextSolid=chain(a.b[attacker],a.b[attacker]&bound[attacker]);
     let rank=attack?count(nextSolid)*100+count(a.removed)*15-count(a.b[color])*2:count(a.removed)*100+(a.b[color]&bound[color]?10000:0)+count(a.b[color])*2;
     if(style===2){
      const next=activeArea(a.b);
      rank=attack?count(active&~next)*100+count(a.removed)*15-count(a.b[color]&next)*2:count(a.removed)*100+(a.b[color]&bound[color]?10000:0)+count(a.b[color]&next)*2;
     }else if(style===1){
      const occupied=a.b[0]|a.b[1];let libs=0;
      for(let stones=a.b[color];stones;){const g=chain(stones,stones&-stones);stones&=~g;libs+=count(spread(g)&~occupied)}
      const targetLib=a.b[color]&target?count(spread(chain(a.b[color],target))&~occupied):0;
      rank+=attack?-libs*30-targetLib*100:libs*30+targetLib*100;
     }
     out.push({b:a.b,k:bans,rank});
    }
    out.push({b,k,rank:-1});out.sort((a,b)=>b.rank-a.rank);
    if(cache.size<10000)cache.set(key,out);
   }
   let ok=!attack;
   for(const e of out){
    const v=read(e.b,1-t,e.k,depth-1);
    if(attack&&v){ok=true;break}if(!attack&&!v){ok=false;break}if(work>limit){ok=false;break}
   }
   stack.delete(key);if(ok)good.add(key);else bad.add(dk);return ok;
  }
  for(let d=8;d<=100&&work<limit&&(!shared||shared.work<shared.limit);d+=8)if(read(initial,actor,bans,d))return true;
  return false;
 }
 return shared?prove(2,300000):prove(0,75000)||prove(1,100000)||prove(2,100000);
}

// A known Article 7 verdict must agree with the proposal before either
// player can accept it. Unknown groups remain subject to bilateral
// agreement and hypothetical confirmation under Article 9.
// GO-4: exact board-keyed memoization only, with four bounded entries.
const scoringProofCache=new Map();
function scoringStatuses(board){
 const k=board.join('');if(scoringProofCache.has(k))return scoringProofCache.get(k);
 const fixed=unconditionalAlive(board),statuses=Array(361).fill(null);for(let p=0;p<361;p++)if(board[p]&&group(board,p).stones[0]===p)statuses[p]=article7Proof(board,p,fixed);
 if(scoringProofCache.size>=4)scoringProofCache.delete(scoringProofCache.keys().next().value);scoringProofCache.set(k,statuses);return statuses;
}
export function article7ScoringReview(s){
 const statuses=scoringStatuses(s.board),dead=new Set(s.dead),seki=new Set(s.seki),out=[];
 const cells=seki.size?classifyTerritory(s).cells:null;
 for(let p=0;p<361;p++){
  if(!s.board[p])continue;
  const g=group(s.board,p).stones;if(g[0]!==p)continue;
  const status=statuses[p];
  const statusConflict=status==='dead'?g.some(x=>!dead.has(x)||seki.has(x)):status==='alive'&&g.some(x=>dead.has(x));
  const sekiConflict=cells!==null&&g.some(x=>seki.has(x)&&cells[x]!==2+s.board[x]);
  const conflict=statusConflict||sekiConflict;
  out.push({point:p,status,conflict});
 }
 return out;
}
