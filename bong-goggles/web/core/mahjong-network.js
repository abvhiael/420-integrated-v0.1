import {renderMahjongTabletop,bindMahjongTabletop} from './mahjong-tabletop.js';
const base='/social-api/v1/mahjong-matches',uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
export function onlineMahjongView(m){
 const s=m.state,names=m.seats.map(x=>x.seat===s.seat?'You':x.difficulty?'Computer '+(x.seat+1)+' · '+x.difficulty:'Player '+(x.seat+1)),wind=i=>s.players[i].wind;
 const legalActions=s.actions.filter(x=>x.kind!=='discard').map(x=>({action:x.kind.includes('kong')?'kong':x.kind,label:[x.kind,...x.faces].join(' '),command:x.command,number:s.handNumber,expectedRevision:m.revision}));
 const ds=s.actions.filter(x=>x.kind==='discard');if(ds.length)legalActions.push({action:'discard',tileIds:ds.map(x=>x.command.id),commands:ds.map(x=>x.command),number:s.handNumber,expectedRevision:m.revision});
 const players=s.players.map(p=>({wind:p.wind,name:names[p.seat],avatar:p.seat+1,score:p.points,concealedCount:p.concealedCount,discards:s.discards.filter(d=>d.seat===p.seat),melds:p.melds.map(x=>({kind:x.kind,tiles:x.faces.length?x.faces:Array(x.count).fill('back')})),bonuses:p.bonuses}));
 const last=s.discards.at(-1),r=s.phase==='playing'?null:s.history.at(-1),status=s.phase==='complete'?'Match complete.':s.phase==='between-hands'?'Hand complete. Continue to next hand.':s.claim?(legalActions.length?'Choose your response to '+s.claim.face+'.':'Waiting for claim responses.'):names[s.turn]+' — '+(s.handPhase==='draw'?'draw a tile.':'choose a legal action.');
 return {online:true,local:false,preview:false,roomName:'Online Mahjong',roundWind:s.roundWind,roundNumber:s.rotations%4+1,dealer:wind(s.dealer),turn:wind(s.turn),localWind:wind(s.seat),players,hand:s.hand.map(id=>({id,face:id.split('#')[0]})),drawnId:s.drawnId,wall:Object.fromEntries(s.players.map(p=>[p.wind,s.wallCounts[p.seat]])),lastDiscard:last?{wind:wind(last.seat),index:players[last.seat].discards.length-1}:null,legalActions,history:s.history.map(x=>({text:'Hand '+x.handNumber+' · '+x.explanation.summary})),chat:[],status,phase:s.phase,handNumber:s.handNumber,seatName:'You · '+wind(s.seat),notice:m.claimDeadline?'Claim responses close at '+new Date(m.claimDeadline).toLocaleTimeString(): '',result:r?{winner:r.winner===null?'Draw':names[r.winner],winningTiles:[],melds:[],bonuses:[],explanation:r.explanation,balances:r.points.map((points,i)=>({name:names[i],points,delta:r.explanation.deltas[i]})),placements:s.placements.map(p=>({name:names[p.seat],place:p.place,points:p.points}))}:null};
}
export function mountMahjongOnline(root,w,params){
 let alive=true,busy=false,timer=null,current=null,binding=null,pending=null,controller=null;
 const id=params.get('match');
 const main=()=>root.querySelector('[data-mj-local-route]');
 root.innerHTML='<main id="main-content" class="mj-fullscreen" data-mj-local-route><section class="mj-rule-content"><h1>Online Mahjong</h1><p data-mj-network-status role="status">Connecting…</p><nav><a href="/games/mahjong">Local Mahjong</a> · <a href="/social-api/auth/start">Sign in with 420ID</a> · <a href="/games/rooms">Rooms</a></nav><div data-mj-network-content></div></section></main>';
 const message=t=>{const el=main()?.querySelector('[data-mj-network-status]')??main()?.querySelector('[data-mj-status]');if(el)el.textContent=t;};
 async function api(path='',data){controller=new AbortController();const res=await w.fetch(base+path,{credentials:'same-origin',cache:'no-store',signal:controller.signal,...(data?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)}:{})});if(!res.ok){const e=Error(res.status===401?'Sign in to recover your match.':res.status===404?'Match unavailable or not authorized.':res.status===409?'Match changed. Refreshing authoritative state.':'Connection unavailable. Retrying safely.');e.status=res.status;throw e;}return res.json();}
 function dispose(){alive=false;controller?.abort();if(timer!==null)w.clearTimeout(timer);w.removeEventListener('pagehide',hide);w.removeEventListener('pageshow',resume);}
 function hide(e){if(e.persisted){alive=false;controller?.abort();if(timer!==null)w.clearTimeout(timer);timer=null;}else dispose();}
 function resume(e){if(e.persisted){alive=true;poll();}}
 w.addEventListener('pagehide',hide);w.addEventListener('pageshow',resume);
 function lose(e){if(e.status===401||e.status===403||e.status===404){current=null;pending=null;binding=null;root.innerHTML='<main class="mj-fullscreen" data-mj-local-route><section class="mj-rule-content"><p data-mj-network-status role="status"></p><a href="/social-api/auth/start">Sign in</a> · <a href="/games/mahjong">Local Mahjong</a></section></main>';message(e.message);dispose();return;}message(e.message);}
 function accept(m){if(!alive||!main())return;if(m.id!==id||current&&m.revision<current.revision)return;const changed=!current||current.revision!==m.revision;current=m;const v=onlineMahjongView(m);
  if(!binding){main().innerHTML=renderMahjongTabletop();binding=bindMahjongTabletop(root,{initialView:v,onAction:choice=>mutate(choice),onNext:n=>mutate({number:n,expectedRevision:current.revision,next:true}),onLeave:()=>{dispose();w.location.assign('/games/mahjong/play?mode=online');}});}else if(changed)binding.update(v);else message(v.status);
 }
 async function mutate(choice){if(busy||pending||!current)throw Error('Please wait for synchronization.');busy=true;try{
  const c=choice.action==='discard'?choice.commands.find(x=>x.id===choice.tileId):choice.command;if(!choice.next&&!c)throw Error('Invalid command.');
  const a={requestId:w.crypto.randomUUID(),expectedRevision:choice.expectedRevision,handNumber:choice.number,action:choice.next?'next':'move',...(c?{command:c}:{})};pending=a;
  const m=(await api('/'+id+'/action',a)).match;pending=null;accept(m);return onlineMahjongView(current);
 }catch(e){if(e.status){pending=null;lose(e);}throw e;}finally{busy=false;}}
 async function poll(){if(!alive||!main())return;if(!busy){busy=true;try{
  if(pending){try{accept((await api('/'+id+'/action',pending)).match);pending=null;}catch(e){if(!e.status)throw e;pending=null;if(e.status!==409)throw e;}}
  accept((await api('/'+id)).match);
 }catch(e){lose(e);}finally{busy=false;}}if(alive)timer=w.setTimeout(poll,1000);}
 async function list(){try{const {matches}=await api();if(!alive)return;const content=main().querySelector('[data-mj-network-content]'),doc=root.ownerDocument;message('Choose an existing match or start from a ready four-seat Mahjong room.');
  for(const m of matches){if(!uuid.test(m.id))continue;const a=doc.createElement('a');a.href='/games/mahjong/play?mode=online&match='+m.id;a.textContent='Resume '+m.id+' · '+m.phase;const p=doc.createElement('p');p.append(a);content.append(p);}
  const form=doc.createElement('form');form.innerHTML='<label>Ready room ID <input name="room" required></label><button type="submit">Start match</button>';content.append(form);form.addEventListener('submit',async e=>{e.preventDefault();if(busy)return;const roomId=form.elements.room.value.trim();if(!uuid.test(roomId)){message('Enter a valid room ID.');return;}busy=true;try{const m=(await api('',{roomId})).match;if(uuid.test(m.id))w.location.assign('/games/mahjong/play?mode=online&match='+m.id);}catch(e){lose(e);}finally{busy=false;}});
 }catch(e){lose(e);}}
 if(id&&uuid.test(id))poll();else if(id)message('Invalid match ID.');else list();return dispose;
}
