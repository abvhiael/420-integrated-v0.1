import {isSubjectID} from './account-social.js';
import {normalizeCheckersState} from './checkers-protocol.js';
import {mountCheckersBoard} from './checkers-board.js';
const safe=r=>r?.status===200&&r.data?.onChain===false&&r.data?.wager===false&&r.data?.rewards===false;
export function verifiedHistory(r){
 const h=r?.data?.history;
 if(!safe(r)||!Array.isArray(h?.matches)||h.matches.length>20)return null;
 const stats={completed:0,sampleSize:0,wins:0,losses:0,draws:0};
 for(const m of h.matches){
  if(!isSubjectID(m.id)||m.gameId!=='checkers'||![0,1].includes(m.viewerSeat)||!Number.isSafeInteger(m.durationSeconds)||m.durationSeconds<0||!['active','win','loss','draw','expired'].includes(m.result)||typeof m.opponent?.name!=='string'||m.opponent.seat!==1-m.viewerSeat)return null;
  if(m.opponent.kind==='bot'){if(!['easy','medium','hard'].includes(m.opponent.difficulty))return null;}else if(m.opponent.kind!=='human')return null;
  const result=m.status==='active'?'active':m.status==='timed_out'?'expired':m.winnerSeat===null?'draw':m.winnerSeat===m.viewerSeat?'win':'loss';
  if(result!==m.result)return null;
  if(['win','loss','draw'].includes(result)){stats.completed++;stats.sampleSize++;stats[result==='win'?'wins':result==='loss'?'losses':'draws']++;}
 }
 if(new Set(h.matches.map(m=>m.id)).size!==h.matches.length||Object.keys(stats).some(k=>stats[k]!==h.stats?.[k]))return null;
 return h;
}
export async function showCheckersHistory(panel,c,doc){
 panel.textContent='Loading Checkers history…';
 try{
  const me=await c.principal();if(!me){panel.textContent='Sign in with 420ID to view Checkers history.';return;}
  const h=verifiedHistory(await c.client.request('/v1/classic-sessions/history-checkers'));
  if(!h||(await c.principal())?.subject!==me.subject)throw Error('History unavailable');
  if(!panel.isConnected)return;
  panel.textContent='Checkers · My Games';
  const stats=doc.createElement('p');stats.textContent='Recent 20 matches: '+h.stats.completed+' completed · '+h.stats.wins+' wins · '+h.stats.losses+' losses · '+h.stats.draws+' draws';panel.append(stats);
  for(const m of h.matches){
   const p=doc.createElement('p'),a=doc.createElement('a');a.href='/games/checkers/play?session='+m.id;a.textContent=(m.result==='active'?'Resume':'Review / replay')+' · '+m.opponent.name+(m.opponent.difficulty?' ('+m.opponent.difficulty+')':'')+' · '+m.result+' · '+Math.floor(m.durationSeconds/60)+'m '+m.durationSeconds%60+'s';p.append(a);panel.append(p);
  }
 }catch{if(panel.isConnected)panel.textContent='Checkers history unavailable';}
}
export async function showCheckersReplay(container,c,s,doc){
 const me=await c.principal();if(!me)throw Error('Sign in required');
 let cursor=0,high=null,frames=[];
 do{
  const r=await c.client.request('/v1/classic-sessions/'+s.id+'/checkers-replay?after='+cursor);
  if(!safe(r)||!Array.isArray(r.data.frames)||r.data.frames.length>64||r.data.sequence!==s.sequence||!r.data.frames.length)throw Error('Replay unavailable');
  high=r.data.sequence;
  for(const f of r.data.frames){
   const state=normalizeCheckersState(f.state);
   if(!state||f.sequence!==cursor+1||typeof f.capture!=='boolean'||typeof f.promotion!=='boolean')throw Error('Invalid replay frame');
   cursor=f.sequence;frames.push({...f,state});
  }
 }while(cursor<high&&frames.length<=8194);
 if(cursor!==high||(await c.principal())?.subject!==me.subject||!container.isConnected||c.state.session?.id!==s.id||c.state.status!=='ready')throw Error('Replay access changed');
 container.replaceChildren();
 const table=doc.createElement('div'),label=doc.createElement('p'),prev=doc.createElement('button'),next=doc.createElement('button'),close=doc.createElement('button');
 prev.textContent='Previous';next.textContent='Next';close.textContent='Close replay';container.append(label,table,prev,next,close);
 let i=0;const board=mountCheckersBoard(table,{state:frames[0].state,actions:[],viewer:['black','red'][s.seat],onMove:()=>{}});
 const paint=()=>{const f=frames[i];board.setState(f.state,[]);label.textContent='Position '+i+' / '+(frames.length-1)+(f.capture?' · Capture':'')+(f.promotion?' · Promotion':'')+(f.move?' · '+f.move.type:'');prev.disabled=i===0;next.disabled=i===frames.length-1;};
 prev.onclick=()=>{if(i>0){i--;paint();}};next.onclick=()=>{if(i<frames.length-1){i++;paint();}};close.onclick=()=>{board.dispose();container.replaceChildren();};paint();
}
