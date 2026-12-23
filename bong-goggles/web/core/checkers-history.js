import {renderAchievements,loadDeviceAchievements,achievementIDs} from './checkers-achievements.js';
import {createPracticeStore} from './checkers-persistence.js';
import {normalizeClassicRoom} from './classic-rooms.js';
import {isSubjectID} from './account-social.js';
import {normalizeCheckersState} from './checkers-protocol.js';
import {mountCheckersBoard} from './checkers-board.js';
const safe=r=>r?.status===200&&r.data?.onChain===false&&r.data?.wager===false&&r.data?.rewards===false;
export function verifiedHistory(r){
 const h=r?.data?.history;
 if(!safe(r)||!Array.isArray(h?.matches)||h.matches.length>30||!Array.isArray(h.invitations)||h.invitations.length>20)return null;
 const stats={completed:0,sampleSize:0,wins:0,losses:0,draws:0};
 for(const m of h.matches){
  if(!isSubjectID(m.id)||m.gameId!=='checkers'||![0,1].includes(m.viewerSeat)||!Number.isSafeInteger(m.durationSeconds)||m.durationSeconds<0||!['active','win','loss','draw','expired'].includes(m.result)||typeof m.opponent?.name!=='string'||m.opponent.seat!==1-m.viewerSeat)return null;
  if(m.opponent.kind==='bot'){if(!['easy','medium','hard'].includes(m.opponent.difficulty))return null;}else if(m.opponent.kind!=='human')return null;
  const result=m.status==='active'?'active':m.status==='timed_out'?'expired':m.winnerSeat===null?'draw':m.winnerSeat===m.viewerSeat?'win':'loss';
  if(result!==m.result)return null;
  if(['win','loss','draw'].includes(result)){stats.completed++;stats.sampleSize++;stats[result==='win'?'wins':result==='loss'?'losses':'draws']++;}
 }
 if(new Set(h.matches.map(m=>m.id)).size!==h.matches.length||Object.keys(stats).some(k=>stats[k]!==h.stats?.[k]))return null;
 if(h.invitations.some(i=>!isSubjectID(i.roomId)||!isSubjectID(i.inviter)||i.seat!==1||!Number.isSafeInteger(i.revision)||i.revision<1||!Number.isFinite(Date.parse(i.expiresAt))||(i.sourceSessionId!==undefined&&!isSubjectID(i.sourceSessionId)))||new Set(h.invitations.map(i=>i.roomId)).size!==h.invitations.length)return null;
 return h;
}
export function practiceSummary(win){
 const {game,config}=createPracticeStore(win).load();
 if(game?.state.phase!=='active')return null;
 return {mode:config.mode,difficulty:config.difficulty,turn:game.state.turn,revision:game.state.revision};
}
export async function showCheckersHistory(panel,c,doc,win=window){
 const generation=Symbol();panel.ckHistoryGeneration=generation;
 const live=()=>panel.isConnected&&panel.ckHistoryGeneration===generation;
 panel.textContent='Checkers · My Games';
 const heading=(parent,label)=>{const h=doc.createElement('h4');h.textContent=label;parent.append(h);};
 const link=(parent,href,label)=>{const p=doc.createElement('p'),a=doc.createElement('a');a.href=href;a.textContent=label;p.append(a);parent.append(p);return p;};
 heading(panel,'Unfinished practice games');
 const practice=practiceSummary(win);
 if(practice)link(panel,'/games/checkers/play','Resume '+(practice.mode==='local'?'local two-player':'computer · '+practice.difficulty)+' · '+practice.turn+' to move');
 else{const p=doc.createElement('p');p.textContent='No unfinished practice game on this device.';panel.append(p);}
 renderAchievements(panel,doc,loadDeviceAchievements(win),'Device-only practice achievements');
 const account=doc.createElement('section');panel.append(account);
 if(!c.client.enabled){account.textContent='Account multiplayer unavailable.';return;}
 account.textContent='Loading account games…';
 try{
  const me=await c.principal();if(!live())return;
  if(!me){account.textContent='Sign in with 420ID to view account matches and invitations.';return;}
  const h=verifiedHistory(await c.client.request('/v1/classic-sessions/history-checkers'));
  if(!h||(await c.principal())?.subject!==me.subject)throw Error('History unavailable');
  if(!live())return;
  account.replaceChildren();
  renderAchievements(account,doc,h.achievements||[],'Verified account achievements (recent completed matches)');
  const policy=doc.createElement('p');policy.textContent='Ranked multiplayer and public leaderboards are not enabled.';account.append(policy);
  const stats=doc.createElement('p');stats.textContent='Recent matches: '+h.stats.completed+' completed · '+h.stats.wins+' wins · '+h.stats.losses+' losses · '+h.stats.draws+' draws';account.append(stats);
  const button=(p,label,fn)=>{const b=doc.createElement('button');b.type='button';b.textContent=label;b.addEventListener('click',async()=>{if(b.disabled||!live())return;const group=p.querySelectorAll('button');for(const x of group)x.disabled=true;try{if((await c.principal())?.subject!==me.subject||!live())throw Error('Account changed');await fn();}catch{if(live()){const n=doc.createElement('span');n.textContent=' Request not confirmed. Refresh My Games before retrying.';p.append(n);}}finally{for(const x of group)x.disabled=false;}});p.append(b);};
  // Only server-verified account achievements can be explicitly shared.
  // The source token expires with the issuing session and can be revoked.
  const sharing=doc.createElement('section');account.append(sharing);heading(sharing,'Share achievements to SmokeSignals');
  const info=doc.createElement('p');info.textContent='Sharing publishes only the badge name, not your identity or match history. It expires after 24 hours or when you sign out.';sharing.append(info);
  const listShares=async()=>{const r=await c.client.request('/v1/ecosystem-shares');if((await c.principal())?.subject!==me.subject||!live())throw Error('Account changed');if(r.status!==200||!Array.isArray(r.data?.shares)||r.data.shares.length>100)throw Error('Sharing unavailable');return r.data.shares.filter(x=>isSubjectID(x.ID)&&achievementIDs([x.Achievement]).length===1&&Number.isFinite(Date.parse(x.ExpiresAt)));};
  try{
   const shares=await listShares();if(!live())return;
   for(const id of achievementIDs(h.achievements)){const p=doc.createElement('p');p.textContent=id.replaceAll('-',' ');sharing.append(p);button(p,'Create public share ID',async()=>{const r=await c.client.request('/v1/ecosystem-shares',{method:'POST',body:{Action:'create',Achievement:id}});if(r.status!==201||!isSubjectID(r.data?.id)||(await c.principal())?.subject!==me.subject||!live())throw Error('Share not confirmed');await showCheckersHistory(panel,c,doc,win);});}
   for(const share of shares){const p=doc.createElement('p');const label=doc.createElement('span');label.textContent=share.Achievement+' · source ID '+share.ID+' · expires '+new Date(share.ExpiresAt).toLocaleString();p.append(label);sharing.append(p);
    button(p,'Copy share ID',async()=>{if(!win.navigator.clipboard)throw Error('Clipboard unavailable');await win.navigator.clipboard.writeText(share.ID);});
    button(p,'Revoke share',async()=>{const r=await c.client.request('/v1/ecosystem-shares',{method:'POST',body:{Action:'revoke',ID:share.ID}});if(r.status!==200||r.data?.revoked!==true||(await c.principal())?.subject!==me.subject||!live())throw Error('Revocation not confirmed');await showCheckersHistory(panel,c,doc,win);});
   }
   const link=doc.createElement('a');link.href='https://smokesignals.420integrated.org/#/communities';link.textContent='Open SmokeSignals Communities';sharing.append(link);
  }catch{if(live()){sharing.replaceChildren();const p=doc.createElement('p');p.textContent='Achievement sharing is currently unavailable.';sharing.append(p);}}
  heading(account,'Pending invitations');
  for(const i of h.invitations){
   const p=link(account,'/games/rooms/'+i.roomId,i.sourceSessionId?'Checkers rematch invitation':'Checkers invitation');
   for(const action of ['accept','decline'])button(p,action==='accept'?'Accept':'Reject',async()=>{
    const r=await c.client.request('/v1/classic-rooms/'+i.roomId+'/change',{method:'POST',body:{action,seat:i.seat,expectedRevision:i.revision}});
    if(r.status!==200||r.data?.onChain!==false||r.data?.wager!==false||r.data?.rewards!==false||(await c.principal())?.subject!==me.subject||!live())throw Error('Invitation not confirmed');
    if(action==='accept'){const room=normalizeClassicRoom(r.data.room,true);if(!room||room.id!==i.roomId||room.gameId!=='checkers'||room.seats[i.seat]?.subject!==me.subject||room.seats[i.seat]?.controller!=='human')throw Error('Acceptance not confirmed');win.location.assign('/games/rooms/'+room.id);}
    else await showCheckersHistory(panel,c,doc,win);
   });
  }
  if(!h.invitations.length){const p=doc.createElement('p');p.textContent='No pending invitations.';account.append(p);}
  for(const active of [true,false]){
   heading(account,active?'Active Checkers matches':'Completed Checkers games');
   for(const m of h.matches.filter(m=>(m.result==='active')===active)){
    const p=link(account,'/games/checkers/play?session='+m.id,(active?'Resume':'Review / replay')+' · '+m.opponent.name+(m.opponent.difficulty?' ('+m.opponent.difficulty+')':'')+' · '+m.result+' · '+Math.floor(m.durationSeconds/60)+'m '+m.durationSeconds%60+'s');
    if(!active)button(p,'Invite rematch',async()=>{
     const requestId=win.crypto.randomUUID();
     const r=await c.client.request('/v1/classic-sessions/'+m.id+'/rematch',{method:'POST',body:{requestId}});
     const room=normalizeClassicRoom(r.data?.room,true);
     if(r.status!==201||r.data?.onChain!==false||r.data?.wager!==false||r.data?.rewards!==false||!room||room.gameId!=='checkers'||room.host!==me.subject||room.id===m.roomId||(await c.principal())?.subject!==me.subject||!live())throw Error('Rematch not confirmed');
     win.location.assign('/games/rooms/'+room.id);
    });
   }
   if(!h.matches.some(m=>(m.result==='active')===active)){const p=doc.createElement('p');p.textContent=active?'No active matches.':'No completed games.';account.append(p);}
  }
 }catch{if(live())account.textContent='Checkers account history unavailable';}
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
