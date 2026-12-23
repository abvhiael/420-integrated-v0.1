import {renderMahjongTabletop,bindMahjongTabletop} from './mahjong-tabletop.js';
import {mountMahjongLobby,mjRequest,historyText} from './mahjong-social.js';
const base='/social-api/v1/mahjong-matches',uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export function acceptsMahjongRevision(current,next,id){return next?.id===id&&Number.isSafeInteger(next.revision)&&next.revision>0&&(!current||next.revision>=current.revision);}
export function onlineMahjongView(m,social=null,chat=[],chatEnabled=false){
 const s=m.state,names=m.seats.map(x=>x.seat===s.seat?'You':x.difficulty?'Computer '+(x.seat+1)+' · '+x.difficulty:social?.participants?.find(p=>p.seat===x.seat)?.name||'Player '+(x.seat+1)),wind=i=>s.players[i].wind;
 const legalActions=s.actions.filter(x=>x.kind!=='discard').map(x=>({action:x.kind.includes('kong')?'kong':x.kind,label:[x.kind,...x.faces].join(' '),command:x.command,number:s.handNumber,expectedRevision:m.revision}));
 const ds=s.actions.filter(x=>x.kind==='discard');if(ds.length)legalActions.push({action:'discard',tileIds:ds.map(x=>x.command.id),commands:ds.map(x=>x.command),number:s.handNumber,expectedRevision:m.revision});
 const players=s.players.map(p=>({wind:p.wind,name:names[p.seat],avatar:social?.participants?.find(x=>x.seat===p.seat)?.avatar||p.seat+1,score:p.points,concealedCount:p.concealedCount,discards:s.discards.filter(d=>d.seat===p.seat),melds:p.melds.map(x=>({kind:x.kind,tiles:x.faces.length?x.faces:Array(x.count).fill('back')})),bonuses:p.bonuses}));
 const last=s.discards.at(-1),r=s.phase==='playing'?null:s.history.at(-1),status=s.phase==='complete'?'Match complete.':s.phase==='between-hands'?'Hand complete. Continue to next hand.':s.claim?(legalActions.length?'Choose your response to '+s.claim.face+'.':'Waiting for claim responses.'):names[s.turn]+' — '+(s.handPhase==='draw'?'draw a tile.':'choose a legal action.');
 return {online:true,local:false,preview:false,roomName:'Online Mahjong',roundWind:s.roundWind,roundNumber:s.rotations%4+1,dealer:wind(s.dealer),turn:wind(s.turn),localWind:wind(s.seat),players,hand:s.hand.map(id=>({id,face:id.split('#')[0]})),drawnId:s.drawnId,wall:Object.fromEntries(s.players.map(p=>[p.wind,s.wallCounts[p.seat]])),lastDiscard:last?{wind:wind(last.seat),index:players[last.seat].discards.length-1}:null,legalActions:social?.status==='abandoned'?[]:legalActions,history:social?historyText(social):s.history.map(x=>({text:'Hand '+x.handNumber+' · '+x.explanation.summary})),chat,chatEnabled,status:social?.status==='abandoned'?'Match abandoned by unanimous consent.':status,phase:social?.status==='abandoned'?'abandoned':s.phase,handNumber:s.handNumber,seatName:'You · '+wind(s.seat),notice:social?.status==='abandoned'?'No winner assigned.':m.claimDeadline?'Claim responses close at '+new Date(m.claimDeadline).toLocaleTimeString(): '',result:r?{winner:r.winner===null?'Draw':names[r.winner],winningTiles:s.winningReveal?.tiles??[],melds:(s.winningReveal?.melds??[]).map(m=>({kind:m.kind,tiles:m.faces})),bonuses:s.winningReveal?.bonuses??[],explanation:r.explanation,balances:r.points.map((points,i)=>({name:names[i],points,delta:r.explanation.deltas[i]})),placements:s.placements.map(p=>({name:names[p.seat],place:p.place,points:p.points}))}:null};
}
export function mountMahjongOnline(root,w,params){
 let alive=true,mutating=false,pollWork=null,timer=null,current=null,binding=null,pending=null,controller=null;
 const id=params.get('match');let lobbyDispose=null,social=null,chat=[],chatEnabled=false,chatAfter=0,chatRequest=null,socialAt=0,socialRead=null,socialKey='';
 const route='/games/mahjong/play?mode=online';
 const main=()=>root.querySelector('[data-mj-local-route]');
 root.innerHTML='<main id="main-content" class="mj-fullscreen" data-mj-local-route><section class="mj-rule-content"><h1>Online Mahjong</h1><p data-mj-network-status role="status">Connecting…</p><nav><a href="/games/mahjong">Local Mahjong</a> · <a href="/social-api/auth/start">Sign in with 420ID</a> · <a href="/games/rooms">Rooms</a></nav><div data-mj-network-content></div></section></main>';
 const message=t=>{const el=main()?.querySelector('[data-mj-network-status]')??main()?.querySelector('[data-mj-status]');if(el)el.textContent=t;};
 async function api(path='',data){controller=new AbortController();const res=await w.fetch(base+path,{credentials:'same-origin',cache:'no-store',signal:controller.signal,...(data?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)}:{})});if(!res.ok){const e=Error(res.status===401?'Sign in to recover your match.':res.status===404?'Match unavailable or not authorized.':res.status===409?'Match changed. Refreshing authoritative state.':'Connection unavailable. Retrying safely.');e.status=res.status;throw e;}return res.json();}
 function stop(){alive=false;lobbyDispose?.();controller?.abort();socialRead?.abort();socialRead=null;socialAt=0;if(timer!==null)w.clearTimeout(timer);timer=null;}
 function dispose(){stop();w.removeEventListener('pagehide',hide);w.removeEventListener('pageshow',resume);}
 function hide(e){if(e.persisted)stop();else dispose();}
 function resume(e){if(e.persisted){alive=true;if(id)schedule();else{lobbyDispose?.();lobbyDispose=mountMahjongLobby(root,w,params,message);}}}
 w.addEventListener('pagehide',hide);w.addEventListener('pageshow',resume);
 function lose(e){if(!alive||controller?.signal.aborted)return;if(e.status===401||e.status===403||e.status===404){current=null;pending=null;binding=null;root.innerHTML='<main class="mj-fullscreen" data-mj-local-route><section class="mj-rule-content"><p data-mj-network-status role="status"></p><a href="/social-api/auth/start">Sign in</a> · <a href="/games/mahjong">Local Mahjong</a></section></main>';message(e.message);dispose();return;}message(e.message);}
 function decorated(){return onlineMahjongView(current,social,chat,chatEnabled);}
 function accept(m){if(!alive||!main())return;if(!acceptsMahjongRevision(current,m,id))return;const actorChanged=current&&current.state.seat!==m.state.seat;if(actorChanged){socialRead?.abort();socialRead=null;social=null;chat=[];chatAfter=0;chatEnabled=false;chatRequest=null;socialAt=0;socialKey='';main()?.querySelector('[data-mj-social-panel]')?.remove();}const changed=!current||actorChanged||current.revision!==m.revision;current=m;const v=decorated();
  if(!binding){main().innerHTML=renderMahjongTabletop();binding=bindMahjongTabletop(root,{initialView:v,onAction:choice=>mutate(choice),onChat:sendChat,onAvatar:async avatar=>{await mjRequest(w,'/v1/mahjong-matches/rooms/'+current.roomId+'/people',{avatar});socialAt=0;await syncSocial();},onNext:n=>mutate({number:n,expectedRevision:current.revision,next:true}),onLeave:()=>{dispose();w.location.assign('/games/mahjong/play?mode=online');}});}else if(changed)binding.update(v);else message(v.status);
 }
 async function mutate(choice){if(mutating||pending||!current||!alive)throw Error('Please wait for synchronization.');mutating=true;try{
  // Reserve the user action before awaiting an already-running read. Polling cannot
  // discard a valid click or start a competing action; the server checks its revision.
  if(pollWork)await pollWork;
  if(!alive||!current)throw Error('Match unavailable.');
  const c=choice.action==='discard'?choice.commands.find(x=>x.id===choice.tileId):choice.command;if(!choice.next&&!c)throw Error('Invalid command.');
  const a={requestId:w.crypto.randomUUID(),expectedRevision:choice.expectedRevision,handNumber:choice.number,action:choice.next?'next':'move',...(c?{command:c}:{})};pending=a;
  const m=(await api('/'+id+'/action',a)).match;pending=null;accept(m);if(!alive||!current)throw Error('Match unavailable.');return decorated();
 }catch(e){if(e.status){pending=null;lose(e);}throw e;}finally{mutating=false;}}
 function schedule(){if(alive&&timer===null)timer=w.setTimeout(()=>{timer=null;void poll();},1000);}
 async function poll(){if(!alive||!main())return;if(!mutating&&!pollWork){pollWork=(async()=>{try{
  if(pending){try{accept((await api('/'+id+'/action',pending)).match);pending=null;}catch(e){if(!e.status)throw e;pending=null;if(e.status!==409)throw e;}}
  accept((await api('/'+id)).match);if(alive&&!controller?.signal.aborted)await syncSocial();
 }catch(e){lose(e);}})();try{await pollWork;}finally{pollWork=null;}}schedule();}
 function socialPanel(){
  if(!current||!social||!main())return;let panel=main().querySelector('[data-mj-social-panel]');const doc=root.ownerDocument;
  if(!panel){panel=doc.createElement('section');panel.dataset.mjSocialPanel='';panel.className='mj-panel';const table=main().querySelector('[data-mj-tabletop]');(table||main()).append(panel);}
  panel.replaceChildren();const p=doc.createElement('p');p.textContent='Match status: '+social.status+' · Duration '+Math.floor(social.durationSeconds/60)+' min · '+social.abandonVotes+' abandonment votes';panel.append(p);
  const link=doc.createElement('a');link.href=route+'&room='+current.roomId;link.textContent='Room details and chat';panel.append(link);
  const button=(text,fn)=>{const b=doc.createElement('button');b.type='button';b.textContent=text;b.addEventListener('click',async()=>{b.disabled=true;try{await fn();}catch(e){p.textContent=e.message;}finally{b.disabled=false;}});panel.append(b);};
  if(['complete','abandoned'].includes(social.status)){if(social.rematchRoom){const a=doc.createElement('a');a.href=route+'&room='+social.rematchRoom;a.textContent='Open rematch invitation';panel.append(a);}else button('Invite original players to rematch',async()=>{const {room}=await mjRequest(w,'/v1/mahjong-matches/'+id+'/rematch',{requestId:w.crypto.randomUUID()});w.location.assign(route+'&room='+room.id);});}
  else if(!social.voted)button('Vote to abandon match',async()=>{if(!w.confirm('End this match only if all original human players agree? This vote is permanent.'))return;await mjRequest(w,'/v1/mahjong-matches/'+id+'/abandon',{});socialAt=0;await syncSocial();});
 }
 async function syncSocial(){
  if(!alive||!current||socialRead||Date.now()-socialAt<4000)return;const read=socialRead=new AbortController(),actor=current.state.seat,room=current.roomId;socialAt=Date.now();
  const valid=()=>alive&&socialRead===read&&!read.signal.aborted&&current?.state.seat===actor&&current.roomId===room;
  try{const {history}=await mjRequest(w,'/v1/mahjong-matches/'+id+'/history',undefined,read.signal);if(!valid()||history.id!==id)return;social=history;
   try{const page=(await mjRequest(w,'/v1/classic-rooms/'+room+'/chat?after='+chatAfter,undefined,read.signal)).chat;if(!valid())return;if(page.roomId!==room)throw Error('Room mismatch');for(const m of page.messages){if(m.sequence<=chatAfter)continue;const person=social.participants.find(p=>p.subject===m.sender);chat.push({name:m.displayName,time:m.createdAt,avatar:person?.avatar,text:m.body});chatAfter=m.sequence;}chat=chat.slice(-200);chatEnabled=true;}catch(e){if(!valid())return;chatEnabled=false;chat=[];chatAfter=0;if([401,403,404].includes(e.status))chatRequest=null;}
   if(!valid()||!binding)return;const key=JSON.stringify([social.status,social.participants,social.hands,social.scores,social.abandonVotes,social.voted,social.rematchRoom,chat,chatEnabled]);if(key!==socialKey){socialKey=key;binding.update(decorated());socialPanel();}
  }catch(e){if(!valid())return;if([401,403,404].includes(e.status)){social=null;chat=[];chatAfter=0;chatEnabled=false;chatRequest=null;main()?.querySelector('[data-mj-social-panel]')?.remove();if(binding&&current)binding.update(decorated());}}finally{if(socialRead===read)socialRead=null;}
 }
 async function sendChat(body){if(!chatEnabled||!current)throw Error('Chat unavailable.');if(!chatRequest||chatRequest.body!==body)chatRequest={requestId:w.crypto.randomUUID(),body};await mjRequest(w,'/v1/classic-rooms/'+current.roomId+'/chat?after='+chatAfter,chatRequest);chatRequest=null;socialAt=0;await syncSocial();}
 if(id&&uuid.test(id))poll();else if(id)message('Invalid match ID.');else lobbyDispose=mountMahjongLobby(root,w,params,message);return dispose;
}
