// PT-08: snapshot-driven tabletop presentation, not a second game authority.
import {setCanvasResolution,boundedTexture} from './potopoly-display.js';
import {BOARD,RULES,CARDS,restoreGame,applyCommand} from './potopoly-engine.js';
import {PT_TOKENS,potopolyAsset} from './potopoly-art.js';
export const COLORS=Object.freeze(['#ffde59','#53d9f4','#ed86ef','#85ed73','#ff925c','#c1b0ff']);
export const SIZE=RULES.boardSize;
const N=BOARD.length,mod=n=>(n%N+N)%N;
const validIndex=i=>Number.isInteger(i)&&i>=0&&i<N;
export function squarePath(from,steps){
 if(!validIndex(from)||!Number.isInteger(steps)||Math.abs(steps)>N)throw RangeError('BOARD_PATH');
 return Array.from({length:Math.abs(steps)},(_,i)=>mod(from+Math.sign(steps)*(i+1)));
}
export function movementPath(previous,command,committed){
 const before=restoreGame(previous),after=restoreGame(committed);
 const expected=applyCommand(before,command);
 if(JSON.stringify(expected)!==JSON.stringify(after))throw Error('UNCOMMITTED_MOVEMENT');
 const actor=command.actor,from=before.players[actor].position,to=after.players[actor].position;
 let path=[],steps=0,direct=false;
 if(command.kind==='roll'){
  const p=before.players[actor],sum=command.d1+command.d2,doubles=command.d1===command.d2;
  if(!p.locked&&doubles&&before.streak+1>=RULES.maxDoubles)direct=true;
  else if(!p.locked||doubles||(!after.players[actor].locked&&p.attempts+1>=RULES.maxLockupAttempts))steps=sum;
 }else if(command.kind==='settle'&&before.debt.move)steps=before.debt.move;
 else if(command.kind==='draw-card'){
  const card=CARDS[after.lastCard-1];
  if(card.effect==='forward')steps=card.amount;
  if(card.effect==='backward')steps=-card.amount;
  if(card.effect==='advance-to')steps=mod(card.amount-from)||N;
  if(card.effect==='next-network')for(let n=1;n<=N;n++){if(BOARD[mod(from+n)].kind==='network'){steps=n;break;}}
  if(['harvest','lock'].includes(card.effect))direct=true;
 }
 if(steps)path=squarePath(from,steps).map(space=>({space,kind:'step'}));
 const last=path.at(-1)?.space??from;
 if(last!==to||direct){
  if(!direct&&!(BOARD[last].kind==='busted'&&to===RULES.lockup&&after.players[actor].locked))throw Error('PATH_MISMATCH');
  if(last!==to||after.players[actor].locked!==before.players[actor].locked)path.push({space:to,kind:'transfer'});
 }
 return {actor,from,to,path,locked:after.players[actor].locked};
}
// Board-space units: a full-width illustrated piece, not a miniature counter.
export const TOKEN_SIZE=96;
export function tokenSlot(space,seat,occupants=[seat]){
 if(!validIndex(space)||!Number.isInteger(seat)||seat<0||seat>7||!Array.isArray(occupants)||!occupants.includes(seat)||occupants.length>8)throw RangeError('TOKEN_SLOT');
 const b=BOARD[space],i=occupants.indexOf(seat),count=occupants.length;
 if(count===1)return {x:b.x,y:b.y};
 // A crowded tile fans toward the interior, never outside the board. Every piece
 // retains its full size and seat ring; offsets are only for actual co-location.
 const col=i%Math.min(count,3),row=Math.floor(i/3),cols=Math.min(3,count-row*3),t=(col-(cols-1)/2)*64,depth=row*64;
 if(space%10===0){const sx=space===0||space===30?-1:1,sy=space===0||space===10?-1:1;return {x:b.x+sx*(col*64),y:b.y+sy*depth};}
 if(space<10)return {x:b.x+t,y:b.y-depth};
 if(space<20)return {x:b.x+depth,y:b.y+t};
 if(space<30)return {x:b.x+t,y:b.y+depth};
 return {x:b.x-depth,y:b.y+t};
}
export function propertySlot(space){
 if(!validIndex(space)||!BOARD[space].id)throw RangeError('PROPERTY_SLOT');
 const {x,y}=BOARD[space],inner=SIZE-161;
 if(space<10)return {x,y:inner,vertical:false};
 if(space<20)return {x:161,y,vertical:true};
 if(space<30)return {x,y:161,vertical:false};
 return {x:inner,y,vertical:true};
}
export function boardView(snapshot,choices){
 const s=restoreGame(snapshot);
 if(!Array.isArray(choices)||choices.length!==s.players.length||new Set(choices.map(x=>x.token)).size!==choices.length||choices.some(x=>!Number.isInteger(x.token)||!PT_TOKENS[x.token]))throw Error('TOKEN_CHOICES');
 const occupants=new Map();for(const [i,p] of s.players.entries())if(!p.bankrupt){if(!occupants.has(p.position))occupants.set(p.position,[]);occupants.get(p.position).push(i);}
 return {matchId:s.matchId,seq:s.seq,players:s.players.map((p,i)=>({seat:i,name:String(choices[i].name||'Player '+(i+1)).slice(0,24),token:choices[i].token,color:COLORS[i],space:p.position,locked:p.locked,bankrupt:p.bankrupt,...tokenSlot(p.position,i,p.bankrupt?[i]:occupants.get(p.position))})),properties:BOARD.filter(b=>b.id).map(b=>({space:b.index,name:b.name,price:b.price,kind:b.kind,...s.assets[b.index],...propertySlot(b.index)}))};
}
const load=(win,src)=>new Promise((resolve,reject)=>{const i=new win.Image();i.onload=()=>{try{resolve(boundedTexture(win,i));}catch(e){reject(e);}};i.onerror=()=>reject(Error('BOARD_ART '+src));i.src=src;});
export async function mountBoard({canvas,seatList,propertySelect,propertyInfo,status,window:win,motion,low=false}){
 const ctx=setCanvasResolution(canvas,SIZE,SIZE,low);if(!ctx)throw Error('BOARD_CANVAS');
 const [tokens,grow,complex]=await Promise.all([Promise.all(PT_TOKENS.map(src=>load(win,src))),load(win,potopolyAsset('buildings/grow-room.png')),load(win,potopolyAsset('buildings/cannabis-complex.png'))]);
 canvas.dataset.texturePixels=String([...tokens,grow,complex].reduce((n,i)=>n+i.width*i.height,0));
 let state,choices,view,frame=0,playing=false,trace=[],lastTime=0,move;
 const label=(text,x,y,color='#fff',size=13)=>{ctx.font='bold '+size+'px system-ui';ctx.textAlign='center';ctx.textBaseline='middle';ctx.lineWidth=3;ctx.strokeStyle='#10150d';ctx.strokeText(text,x,y);ctx.fillStyle=color;ctx.fillText(text,x,y);};
 function draw(override){
  ctx.clearRect(0,0,SIZE,SIZE);
  for(const p of view.properties){if(p.owner<0)continue;const {x,y,vertical:v}=p;
   ctx.save();ctx.translate(x,y);if(v)ctx.rotate(Math.PI/2);
   ctx.fillStyle='#172117';ctx.fillRect(-34,-10,68,20);ctx.strokeStyle=COLORS[p.owner];ctx.lineWidth=3;ctx.strokeRect(-34,-10,68,20);
   label('P'+(p.owner+1),-23,0,COLORS[p.owner],12);
   if(p.mortgaged)label('M',6,0,'#ffcc99',14);
   else if(p.level===4)ctx.drawImage(complex,-4,-9,22,18);
   else for(let n=0;n<p.level;n++)ctx.drawImage(grow,-10+n*14,-9,14,18);
   ctx.restore();
  }
  const active=override?.seat??state.turn;
  for(const p of [...view.players].sort((a,b)=>Number(a.seat===active)-Number(b.seat===active))){if(p.bankrupt)continue;const pos=override?.seat===p.seat?override:p;
   ctx.beginPath();ctx.arc(pos.x,pos.y,TOKEN_SIZE/2,0,Math.PI*2);ctx.fillStyle='#121912cc';ctx.fill();ctx.strokeStyle=p.color;ctx.lineWidth=5;ctx.stroke();
   ctx.drawImage(tokens[p.token],pos.x-TOKEN_SIZE/2,pos.y-TOKEN_SIZE/2,TOKEN_SIZE,TOKEN_SIZE);
   label('P'+(p.seat+1),pos.x,pos.y+TOKEN_SIZE/2-4,p.color,19);
   if(pos.locked){ctx.fillStyle='#161b15';ctx.fillRect(pos.x+24,pos.y-45,22,22);label('L',pos.x+35,pos.y-34,'#fff',16);}
  }
 }
 function details(){
  seatList.replaceChildren(...view.players.map(p=>{const e=seatList.ownerDocument.createElement('li');e.dataset.seat=String(p.seat);e.dataset.space=String(p.space);e.textContent='P'+(p.seat+1)+' · '+p.name+' · '+(p.bankrupt?'Bankrupt':BOARD[p.space].name+(p.locked?' (in Lockup)':p.space===RULES.lockup?' (visiting)':''));return e;}));
  const p=view.properties.find(p=>p.space===Number(propertySelect.value));if(p){propertyInfo.textContent=p.name+' · $'+p.price+' · '+(p.owner<0?'Unowned':'P'+(p.owner+1)+' '+view.players[p.owner].name)+(p.mortgaged?' · Mortgaged':p.level===4?' · Cannabis Complex':p.level?' · '+p.level+' Grow Room'+(p.level===1?'':'s'):'');}
  canvas.dataset.tokenSize=String(TOKEN_SIZE);canvas.dataset.tokenLayout=JSON.stringify(view.players.filter(p=>!p.bankrupt).map(({seat,token,x,y,space})=>({seat,token,x,y,space,size:TOKEN_SIZE})));canvas.dataset.positions=view.players.map(p=>p.space).join(',');canvas.dataset.locked=view.players.map(p=>Number(p.locked)).join(',');canvas.dataset.properties=JSON.stringify(view.properties.filter(p=>p.owner>=0).map(({space,owner,level,mortgaged})=>({space,owner,level,mortgaged})));
 }
 for(const b of BOARD.filter(b=>b.id)){const o=propertySelect.ownerDocument.createElement('option');o.value=String(b.index);o.textContent=b.name;propertySelect.append(o);}
 propertySelect.addEventListener('change',()=>{if(view)details();});
 function finish(){if(frame)win.cancelAnimationFrame(frame);frame=0;playing=false;canvas.dataset.moving='false';if(view){draw();details();}if(move){status.textContent='P'+(move.actor+1)+' · '+BOARD[move.to].name+(move.locked?' · in Lockup':'');move=null;}}
 function restore(snapshot,selected){finish();state=restoreGame(snapshot);choices=structuredClone(selected);view=boardView(state,choices);trace=[];canvas.dataset.trace='';draw();details();status.textContent='Board preview ready';}
 function choose(selected){if(!state)return;finish();choices=structuredClone(selected);view=boardView(state,choices);draw();details();}
 function present(previous,command,committed){
  const m=movementPath(previous,command,committed);
  if(!state||state.matchId!==previous.matchId||state.seq!==previous.seq||JSON.stringify(state)!==JSON.stringify(previous))throw Error('STALE_BOARD');
  finish();const prior=view.players[m.actor];state=restoreGame(committed);view=boardView(state,choices);move=m;trace=[];canvas.dataset.trace='';details();
  if(!m.path.length||motion()){finish();return;}
  const destination=space=>space===m.to?view.players[m.actor]:tokenSlot(space,m.actor);let index=0,start=prior,target=m.path[0],end=destination(target.space);lastTime=0;playing=true;canvas.dataset.moving='true';
  function tick(now){if(!playing)return;if(!lastTime)lastTime=now;const duration=target.kind==='transfer'?180:110,t=Math.min(1,(now-lastTime)/duration);
   // A rules-directed transfer is not falsely presented as traversing intervening spaces.
   const pos=target.kind==='transfer'?(t<.5?start:end):{x:start.x+(end.x-start.x)*t,y:start.y+(end.y-start.y)*t};
   draw({seat:m.actor,...pos,locked:false});
   if(t===1){trace.push(target.space);canvas.dataset.trace=trace.join(',');index++;if(index===m.path.length){finish();return;}start=end;target=m.path[index];end=destination(target.space);lastTime=now;}
   frame=win.requestAnimationFrame(tick);
  }
  frame=win.requestAnimationFrame(tick);
 }
 return {restore,choose,present,finish,setQuality(low){setCanvasResolution(canvas,SIZE,SIZE,low);finish();},get snapshot(){return structuredClone(state);}};
}
