// Presentation-only rack order. Never mutate the canonical hand, wall, or legal action list.
const faces=['wan','bamboo','circle'].flatMap(s=>Array.from({length:9},(_,i)=>s+'-'+(i+1))).concat(['wind-east','wind-south','wind-west','wind-north','dragon-red','dragon-green','dragon-white']);
const faceRank=f=>{const n=faces.indexOf(f);return n<0?faces.length:n;};
export function createMahjongRackOrder(){
 let handNumber=null,scope=null,key=null,orders=new Map(),tiles=[];
 const reset=()=>{orders.clear();handNumber=null;scope=null;key=null;tiles=[];};
 function sync(v,visible){
  const nextScope=v.online?'online:'+v.seatName:v.computerMode?'computer':'local';
  if(handNumber!==v.handNumber||scope!==nextScope){reset();handNumber=v.handNumber;scope=nextScope;}
  key=visible?(v.computerMode?'human':v.seatName??v.localWind):null;
  tiles=key===null?[]:v.hand.slice();
  if(key!==null){const ids=new Set(tiles.map(t=>t.id)),previous=orders.get(key)??[],next=previous.filter(id=>ids.has(id));for(const t of tiles)if(!next.includes(t.id))next.push(t.id);orders.set(key,next);}
  return current();
 }
 function current(){return key===null?[]:(orders.get(key)??[]).slice();}
 function move(from,to){
  const order=current(),a=order.indexOf(from),b=order.indexOf(to);
  if(a<0||b<0||a===b)return false;
  order.splice(a,1);order.splice(b,0,from);orders.set(key,order);return true;
 }
 function shift(id,delta){const order=current(),i=order.indexOf(id);return i>=0&&i+delta>=0&&i+delta<order.length&&move(id,order[i+delta]);}
 function sort(){if(key===null)return false;const byId=new Map(tiles.map(t=>[t.id,t]));orders.set(key,current().sort((a,b)=>faceRank(byId.get(a).face)-faceRank(byId.get(b).face)||byId.get(a).face.localeCompare(byId.get(b).face)));return true;}
 return {sync,current,move,shift,sort,reset};
}
export function bindMahjongRack(stage){
 const order=createMahjongRackOrder();let active=false,dragged=null,rack=null,tools=null;
 const selected=()=>rack?.querySelector('[data-mj-tile][aria-pressed="true"]')?.dataset.mjTile;
 const tile=id=>Array.from(rack?.querySelectorAll('[data-mj-tile]')??[]).find(b=>b.dataset.mjTile===id);
 function arrange(focusId){
  if(!active||!rack)return;
  for(const id of order.current()){const b=tile(id);if(b)rack.appendChild(b);}
  const ids=order.current(),i=ids.indexOf(selected());
  tools.querySelector('[data-mj-rack-left]').disabled=i<=0;
  tools.querySelector('[data-mj-rack-right]').disabled=i<0||i===ids.length-1;
  if(focusId)tile(focusId)?.focus({preventScroll:true});
 }
 function render(v,enabled){
  dragged=null;rack=stage.querySelector('.mj-rack');tools=null;
  active=Boolean(enabled&&rack&&v.hand?.length);
  order.sync(v,active);
  if(!active)return;
  for(const b of rack.querySelectorAll('[data-mj-tile]'))b.draggable=true;
  const actions=stage.querySelector('.mj-actions');
  actions.insertAdjacentHTML('beforebegin','<div class="mj-rack-tools" aria-label="Arrange your tiles"><small>Drag tiles or select one to move.</small><button type="button" data-mj-rack-sort>Sort tiles</button><button type="button" data-mj-rack-left aria-label="Move selected tile left">←</button><button type="button" data-mj-rack-right aria-label="Move selected tile right">→</button></div>');
  tools=stage.querySelector('.mj-rack-tools');arrange();
 }
 const target=e=>{const b=e.target.closest?.('[data-mj-tile]');return active&&b&&rack?.contains(b)?b:null;};
 const clear=()=>{dragged=null;rack?.querySelectorAll('.mj-drag-over').forEach(b=>b.classList.remove('mj-drag-over'));};
 stage.addEventListener('click',e=>{
  const b=e.target.closest?.('button');if(!active||!b||b.disabled||!tools?.contains(b))return;
  const id=selected();if(b.hasAttribute('data-mj-rack-sort'))order.sort();else if(b.hasAttribute('data-mj-rack-left'))order.shift(id,-1);else if(b.hasAttribute('data-mj-rack-right'))order.shift(id,1);else return;
  e.stopPropagation();arrange(id);
 });
 stage.addEventListener('keydown',e=>{const b=target(e);if(!b||!e.altKey||!['ArrowLeft','ArrowRight'].includes(e.key))return;e.preventDefault();if(order.shift(b.dataset.mjTile,e.key==='ArrowLeft'?-1:1))arrange(b.dataset.mjTile);});
 stage.addEventListener('dragstart',e=>{const b=target(e);if(!b||!e.dataTransfer)return;dragged=b.dataset.mjTile;e.dataTransfer.effectAllowed='move';e.dataTransfer.setData('text/plain','Mahjong rack tile');});
 stage.addEventListener('dragover',e=>{const b=target(e);if(!b||!dragged)return;e.preventDefault();if(e.dataTransfer)e.dataTransfer.dropEffect='move';rack.querySelectorAll('.mj-drag-over').forEach(x=>x.classList.remove('mj-drag-over'));b.classList.add('mj-drag-over');});
 stage.addEventListener('dragleave',e=>target(e)?.classList.remove('mj-drag-over'));
 stage.addEventListener('drop',e=>{const b=target(e),id=dragged;if(!b||!id)return;e.preventDefault();clear();if(order.move(id,b.dataset.mjTile))arrange(id);});
 stage.addEventListener('dragend',clear);
 return {render,enabled:()=>active,reset:()=>{clear();order.reset();active=false;}};
}
