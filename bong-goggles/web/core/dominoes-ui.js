import {mountRoomChat} from './classic-room-chat.js';
const art='/assets/games/dominoes/';
const avatars=['01-bearded-beanie','02-sunglasses-woman','03-striped-beanie','04-blonde-woman'];
const tileName=t=>'dominoes-tile-'+t.low+'-'+t.high+'.png';
const tileKey=t=>t.low+':'+t.high;
const tileValid=t=>Number.isInteger(t?.low)&&Number.isInteger(t?.high)&&t.low>=0&&t.low<=t.high&&t.high<=6;
const rank=t=>t.low===t.high?100+t.high:(t.low+t.high)*7+t.high;
export function dominoesLegalView(v,seat){
 if(v?.turn!==seat||!Array.isArray(v.hand)||!v.hand.every(tileValid))return [];
 if(v.phase==='round-over')return [{kind:'next-round'}];
 if(v.phase!=='playing')return [];
 let hand=v.hand;
 if(!v.board.length&&v.round===1)hand=[...hand].sort((a,b)=>rank(b)-rank(a)).slice(0,1);
 const moves=hand.flatMap(tile=>(v.board.length?v.endpoints.filter(e=>e.pip===tile.low||e.pip===tile.high):[{id:'opening'}]).map(e=>({kind:'place',tile,endpoint:e.id})));
 return moves.length?moves:[{kind:v.config.variant!=='block'&&v.boneyardCount>0?'draw':'pass'}];
}
// The journal is a tree. Render the branches in depth-first order with
// explicit attachment labels; CSS wraps the ordered branch strips.
export function dominoesBranches(board){
 const nodes=new Map(board.map(p=>[p.id,{...p,children:[]}]));
 const roots=[];
 for(const p of board){const n=nodes.get(p.id),parent=nodes.get(p.endpoint.split(':')[0]);if(parent&&parent!==n)parent.children.push(n);else roots.push(n);}
 const branches=[];
 function walk(n,line){line.push(n);if(!n.children.length){branches.push(line);return;}
  walk(n.children[0],line);for(const child of n.children.slice(1))walk(child,[{connector:n.id,endpoint:child.endpoint}]);}
 for(const n of roots)walk(n,[]);
 return branches;
}
// Each unit is half a tile face. Ports point outward from the matching half.
// Replay derives the same physical layout on every client without changing rules.
const directions=[[1,0],[0,1],[-1,0],[0,-1]];
const angle=d=>[270,0,90,180][d];
const offset=(p,d,n)=>({x:p.x+directions[d][0]*n,y:p.y+directions[d][1]*n});
export function dominoesGeometry(board,variant){
 const pieces=[],ports=new Map();
 let spinner=false;
 function put(id,p,d,dist,pip){ports.set(id,{...offset(p,d,dist),d,pip});}
 function placement(tile,port,reversed=false){
  const double=tile.low===tile.high,d=port?.d??0;
  const center=port?offset(port,d,double?1:2):{x:0,y:0};
  return {...center,rotation:angle((d+(double?1:reversed?2:0))%4),d,double};
 }
 for(const p of board){
  const parent=ports.get(p.endpoint),g=placement(p.tile,parent,p.reversed);
  const a=p.reversed?p.tile.high:p.tile.low,b=p.reversed?p.tile.low:p.tile.high;
  pieces.push({...p,...g});ports.delete(p.endpoint);
  if(variant==='all-fives'&&g.double&&!spinner){
   spinner=true;
   const dirs=parent?[g.d,(g.d+1)%4,(g.d+3)%4]:[2,0,3,1];
   dirs.forEach((d,i)=>put(p.id+':s'+i,g,d,d%2===g.d%2?1:2,a));
  }else{
   const dist=g.double?1:2;
   if(!parent)put(p.id+':a',g,(g.d+2)%4,dist,a);
   put(p.id+':b',g,g.d,dist,b);
  }
 }
 if(!board.length)ports.set('opening',{x:0,y:0,d:0,pip:null});
 return {pieces,ports,preview:(tile,id)=>{const port=ports.get(id);return placement(tile,id==='opening'?null:port,!!port&&port.pip!==null&&port.pip!==tile.low);}};
}
export function mountDominoesTable(root,{view,seat,players=[],submit,roomChat=null,localChat=false}){
 if(typeof submit!=='function')throw Error('Dominoes action adapter required');
 const doc=root.ownerDocument;
 const svg=(tag,attrs={})=>{const n=doc.createElementNS('http://www.w3.org/2000/svg',tag);for(const [k,v] of Object.entries(attrs))n.setAttribute(k,String(v));return n;};
 let geometry,previews=new Map();
 function artwork(tile,g,cls){return svg('image',{href:art+tileName(tile),x:-1,y:-2,width:2,height:4,transform:'translate('+g.x+' '+g.y+') rotate('+g.rotation+')',class:cls});}
 const el=(tag,cls,text)=>{const n=doc.createElement(tag);if(cls)n.className=cls;if(text!==undefined)n.textContent=text;return n;};
 const button=(text,fn)=>{const b=el('button','',text);b.type='button';b.addEventListener('click',fn);return b;};
 const image=(name,alt,cls)=>{const n=el('img',cls);n.src=art+name;n.alt=alt;n.draggable=false;return n;};
 let current=view,selected=null,busy=false,disposed=false,chatDispose=null,revision=0;
 const shell=el('section','dm-game'),top=el('header','dm-top'),logo=image('dominoes-logo-primary.png','BongGoggles Dominoes','dm-logo');
 const status=el('p','dm-status');status.setAttribute('role','status');status.setAttribute('aria-live','polite');
 top.append(logo,status);
 const layout=el('div','dm-layout'),stage=el('main','dm-stage'),people=el('div','dm-players'),board=el('section','dm-board'),rack=el('section','dm-rack'),controls=el('div','dm-controls'),chat=el('aside','dm-chat');
 board.setAttribute('aria-label','Domino chain and legal placements');rack.setAttribute('aria-label','Your tiles');chat.setAttribute('aria-label','Room chat');
 stage.append(people,board,rack,controls);layout.append(stage,chat);shell.append(top,layout);root.replaceChildren(shell);
 if(roomChat)chatDispose=mountRoomChat(chat,roomChat);
 else{
  chat.append(el('h3','','Room chat'));
  if(localChat){
   const list=el('ol','dm-chat-list'),form=el('form'),input=el('input');input.maxLength=500;input.required=true;input.setAttribute('aria-label','Local message');
   const send=el('button','','Send');send.type='submit';form.append(input,send);chat.append(list,form);
   form.addEventListener('submit',e=>{e.preventDefault();const msg=input.value.trim();if(!msg)return;list.append(el('li','',msg));while(list.children.length>100)list.firstChild.remove();input.value='';list.scrollTop=list.scrollHeight;});
  }else chat.append(el('p','','Chat is available in an authenticated room.'));
 }
 async function action(move){
  if(busy||disposed)return;
  const legal=dominoesLegalView(current,seat);
  if(!legal.some(m=>m.kind===move.kind&&m.endpoint===move.endpoint&&(!m.tile||tileKey(m.tile)===tileKey(move.tile))))return;
  busy=true;const rev=revision;render();
  let failure=false;try{const next=await submit(move);if(disposed)return;if(next&&revision===rev){update(next);}selected=null;}
  catch(e){failure=true;}
  finally{busy=false;if(!disposed){render();if(failure)status.textContent='Action rejected. Please try again.';}}
 }
 function update(next){if(disposed)return;const old=current;if(JSON.stringify(old)===JSON.stringify(next))return;current=next;revision++;if(old.turn!==next.turn||!next.hand?.some(t=>selected===tileKey(t)))selected=null;render();if(old.round!==next.round||old.scores.some((n,i)=>n!==next.scores[i])){shell.classList.remove('dm-score-flash');void shell.offsetWidth;shell.classList.add('dm-score-flash');}}
 function renderSelection(){
  const legal=dominoesLegalView(current,seat).filter(m=>m.kind==='place');
  for(const b of rack.querySelectorAll('[data-tile]'))b.setAttribute('aria-pressed',String(b.dataset.tile===selected));
  for(const b of board.querySelectorAll('[data-endpoint]')){const m=legal.find(m=>m.endpoint===b.dataset.endpoint&&tileKey(m.tile)===selected);b.disabled=!m||busy;b.dataset.legal=String(!!m);
   const preview=previews.get(b.dataset.endpoint);
   preview.replaceChildren(...(m?[artwork(m.tile,geometry.preview(m.tile,m.endpoint),'dm-preview')]:[]));
  }
 }
 function render(){
  const v=current,moves=dominoesLegalView(v,seat),legal=moves.filter(m=>m.kind==='place');
  status.textContent=busy?'Applying move…':v.phase==='finished'?'Match complete · team '+(v.winnerTeam+1)+' wins':v.phase==='round-over'?'Round complete':v.turn===seat?'Your turn · select a tile':'Player '+(v.turn+1)+' to play';
  people.replaceChildren(...v.handCounts.map((count,i)=>{
   const p=el('article','dm-player');p.dataset.active=String(v.turn===i);
   const info=el('div');info.append(el('strong','',players[i]?.name??('Player '+(i+1))),el('span','',count+' tiles · '+v.scores[v.config.partnerships?i%2:i]+' pts'));
   p.append(image('dominoes-avatar-'+avatars[i]+'.png','', 'dm-avatar'),info);return p;
  }));
  board.replaceChildren();
  geometry=dominoesGeometry(v.board,v.config.variant);previews=new Map();
  const chain=svg('svg',{class:'dm-chain',role:'group','aria-label':'Connected domino chain'});
  const positions=[...geometry.pieces,...geometry.ports.values(),{x:0,y:0}];
  const left=Math.min(...positions.map(p=>p.x))-5,top=Math.min(...positions.map(p=>p.y))-5;
  const width=Math.max(...positions.map(p=>p.x))+5-left,height=Math.max(...positions.map(p=>p.y))+5-top;
  chain.setAttribute('viewBox',[left,top,width,height].join(' '));
  chain.setAttribute('width',width*16);chain.setAttribute('height',height*16);
  for(const p of geometry.pieces){
   const group=svg('g',{'data-placement':p.id,'data-rotation':p.rotation,class:'dm-piece'});
   group.append(artwork(p.tile,p,'dm-board-tile'),svg('title'));
   group.lastChild.textContent=p.tile.low+'–'+p.tile.high;
   chain.append(group);
  }
  const ends=v.board.length?v.endpoints:[{id:'opening',pip:null}];
  for(const e of ends){
   const port=geometry.ports.get(e.id);if(!port)continue;
   const preview=svg('g',{'aria-hidden':'true'});previews.set(e.id,preview);chain.append(preview);
   const p=e.id==='opening'?port:offset(port,port.d,1.5);
   const holder=svg('foreignObject',{x:p.x-1,y:p.y-1,width:2,height:2});
   const b=button(e.pip===null?'Open':String(e.pip),()=>{const move=dominoesLegalView(current,seat).find(m=>m.kind==='place'&&m.endpoint===e.id&&tileKey(m.tile)===selected);if(move)void action(move);});
   b.className='dm-end';b.dataset.endpoint=e.id;b.setAttribute('aria-label','Placement '+e.id+(e.pip===null?'':' matching '+e.pip));
   holder.append(b);chain.append(holder);
  }
  board.append(chain);
  rack.replaceChildren();
  for(const t of v.hand??[]){
   const b=button('',()=>{selected=selected===tileKey(t)?null:tileKey(t);renderSelection();});
   b.dataset.tile=tileKey(t);b.setAttribute('aria-label','Tile '+t.low+'–'+t.high);b.setAttribute('aria-pressed',String(selected===tileKey(t)));b.disabled=busy||!legal.some(m=>tileKey(m.tile)===tileKey(t));b.append(image(tileName(t),'','dm-hand-tile'));rack.append(b);
  }
  renderSelection();
  controls.replaceChildren(el('span','','Round '+v.round+' · Target '+v.config.target+' · Stock '+v.boneyardCount));
  for(const [kind,label] of [['draw','Draw'],['pass','Pass'],['next-round','Next round']]){const b=button(label,()=>action({kind}));b.dataset.action=kind;b.disabled=busy||!moves.some(m=>m.kind===kind);if(kind!=='next-round'||v.phase==='round-over')controls.append(b);}
 }
 render();
 return {update,dispose(){disposed=true;if(typeof chatDispose==='function')chatDispose();else chatDispose?.destroy?.();root.replaceChildren();}};
}
