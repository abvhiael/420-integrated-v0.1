import {BOARD,POINTS,REGIONS,boardOverlay,orientRect,pointPolygon} from './backgammon-board.js';

// UI boundary only. The caller supplies the authenticated/local canonical
// projection, sequence and exact legal actions; this module never rolls dice,
// simulates a move, or treats a submitted action as accepted.
const phases=new Set(['move','roll','cube_response','next_game','finished','terminal']);
const commands={roll:'Roll dice',pass:'Pass — no legal move',double:'Offer double',take:'Accept double',drop:'Decline double','next-game':'Next game'};
const allowed={move:['move','pass'],roll:['roll','double'],cube_response:['take','drop'],next_game:['next-game'],finished:[],terminal:[]};
const integer=(x,min,max)=>Number.isSafeInteger(x)&&x>=min&&x<=max;
const assert=(ok)=>{if(!ok)throw new TypeError('Invalid Backgammon projection or actions');};
const label=(i)=>i===-1?'Bar':i===-2?'Bear off':'Point '+(i+1);
export function validateBackgammonBoard(view,legal,seat,sequence){
 assert(view&&[0,1].includes(seat)&&integer(sequence,1,Number.MAX_SAFE_INTEGER)&&phases.has(view.phase)&&integer(view.turn,-1,1));
 const p=view.position;assert(p&&Array.isArray(p.points)&&p.points.length===24&&p.points.every(n=>integer(n,-15,15)));
 for(const k of ['bar','off'])assert(Array.isArray(p[k])&&p[k].length===2&&p[k].every(n=>integer(n,0,15)));
 for(const s of [0,1])assert(p.points.reduce((sum,n)=>sum+Math.max(0,n*(s===0?1:-1)),0)+p.bar[s]+p.off[s]===15);
 assert(!(p.off[0]===15&&p.off[1]===15));
 assert(Array.isArray(view.dice)&&view.dice.length===2&&view.dice.every(n=>integer(n,0,6))&&(view.dice[0]===0)===(view.dice[1]===0));
 assert(view.phase!=='move'||view.dice[0]>0);
 assert(view.cube&&[1,2,4,8,16,32,64].includes(view.cube.value)&&integer(view.cube.owner,-1,1)&&integer(view.cube.offer,-1,1)&&typeof view.crawford==='boolean');
 assert(Array.isArray(legal)&&legal.length<=128);
 assert(view.turn===seat||legal.length===0);
 const keys=new Set();
 for(const a of legal){
  assert(a&&allowed[view.phase].includes(a.type));
  if(a.type==='move'){
   const m=a.move;assert(Object.keys(a).length===2&&m&&Object.keys(m).length===3&&(m.from===-1||integer(m.from,0,23))&&(m.to===-2||integer(m.to,0,23))&&integer(m.die,1,6)&&view.dice.includes(m.die));
   const sign=seat===0?1:-1;
   assert(m.from===-1?p.bar[seat]>0:p.bar[seat]===0&&p.points[m.from]*sign>0);
   assert(m.to===-2||p.points[m.to]*sign>=-1);
  }else{
   assert(Object.keys(a).length===1);
   if(a.type==='double')assert(!view.crawford&&view.cube.offer===-1&&view.cube.value<64&&(view.cube.owner===-1||view.cube.owner===seat));
   if(a.type==='take'||a.type==='drop')assert(view.cube.offer===1-seat);
  }
  const key=a.type==='move'?['move',a.move.from,a.move.to,a.move.die].join(':'):a.type;
  assert(!keys.has(key));keys.add(key);
 }
 assert(!legal.some(a=>a.type==='pass')||legal.length===1);
 return structuredClone({view,legal,seat,sequence});
}
export function mountBackgammonBoard(root,{view,legal=[],seat=0,sequence,submitAction}){
 assert(root&&typeof root.replaceChildren==='function'&&typeof submitAction==='function');
 let state=validateBackgammonBoard(view,legal,seat,sequence),selected=null,pending=false,destroyed=false,epoch=0,message='';
 const element=(tag,attrs={},content='')=>{const el=document.createElement(tag);for(const [k,v] of Object.entries(attrs))el.setAttribute(k,String(v));el.textContent=content;return el;};
 const moves=()=>state.legal.filter(a=>a.type==='move');
 const sources=()=>new Set(moves().map(a=>a.move.from));
 const destinations=()=>new Set(moves().filter(a=>a.move.from===selected).map(a=>a.move.to));
 const svgNS='http://www.w3.org/2000/svg';
 function send(action){
  if(destroyed||pending||!state.legal.includes(action))return;
  pending=true;message=action.type==='roll'?'Rolling dice…':'Submitting action…';const generation=epoch;const seq=state.sequence;render();
  Promise.resolve().then(()=>submitAction(structuredClone(action),seq)).then(()=>{
   // Remain locked until an authoritative newer sequence is supplied.
   if(!destroyed&&generation===epoch){message='Waiting for authoritative board update';render();}
  },()=>{
   if(!destroyed&&generation===epoch){pending=false;message='Action was not confirmed. Refresh the board before retrying.';render();}
  });
 }
 function choose(i){
  if(pending||destroyed)return;
  if(i===selected){selected=null;message='';render();return;}
  const choices=moves().filter(a=>a.move.from===selected&&a.move.to===i);
  if(choices.length===1){send(choices[0]);return;}
  if(choices.length>1){message='Choose the die for this destination';render(i);return;}
  if(sources().has(i)){selected=i;message='Choose a highlighted destination';render();}
 }
 function render(ambiguous=null){
  if(destroyed)return;
  const {view:v,seat:s}=state,src=sources(),dest=destinations();
  const panel=element('section',{'aria-label':'Interactive Backgammon board','data-bg-interactive':''});
  const status=element('p',{'role':'status','aria-live':'polite'},message||(v.turn===s?'Your turn':'Opponent turn')+' · '+v.phase.replaceAll('_',' ')+' · Cube '+v.cube.value+(v.crawford?' · Crawford game':''));
  panel.append(status);
  const graphic=element('div');
  graphic.innerHTML=boardOverlay({...v.position,dice:v.dice.filter(Boolean),cube:v.cube},s,[]);
  const svg=graphic.firstElementChild;svg.setAttribute('aria-label','Backgammon playing board');
  // Artwork and checker layers never intercept point/bar/tray hit targets.
  for(const child of svg.children)child.setAttribute('pointer-events','none');
  function hit(i,shape,attrs){
   const active=src.has(i)||dest.has(i);
   if(!active)return;
   const el=document.createElementNS(svgNS,shape);
   for(const [k,val] of Object.entries(attrs))el.setAttribute(k,String(val));
   el.setAttribute('data-bg-hit',String(i));el.setAttribute('data-bg-target',dest.has(i)?'destination':'source');el.setAttribute('fill',i===selected?'#f5c84b':dest.has(i)?'#7edc78':'#ffffff');
   el.setAttribute('fill-opacity',i===selected?'.36':dest.has(i)?'.28':'.10');
   el.setAttribute('stroke',dest.has(i)?'#7edc78':'#f5c84b');el.setAttribute('stroke-width','4');
   el.setAttribute('pointer-events',pending?'none':'all');
   el.addEventListener('click',()=>choose(i));svg.append(el);
  }
  for(const q of POINTS)hit(q.index,'polygon',{points:pointPolygon(q.index,s).map(p=>p.x+','+p.y).join(' ')});
  hit(-1,'rect',orientRect(REGIONS.barSlots[s],s));hit(-2,'rect',orientRect(REGIONS.off[s],s));
  // Actual checker artwork has priority over triangular hit areas. A
  // checker can extend beyond its point polygon, particularly in deep stacks.
  for(const g of svg.querySelectorAll('g[data-point],g[data-bar]')){
   const i=g.hasAttribute('data-point')?Number(g.getAttribute('data-point')):-1;
   if(i===-1&&Number(g.getAttribute('data-bar'))!==s)continue;
   if(!src.has(i)&&!dest.has(i))continue;
   const image=g.querySelector('image'),size=Number(image.getAttribute('width'));
   const ring=document.createElementNS(svgNS,'circle');
   ring.setAttribute('r',String(size/2+3));ring.setAttribute('fill',i===selected?'#ffd84d':'transparent');
   ring.setAttribute('fill-opacity',i===selected?'.32':'1');ring.setAttribute('stroke',i===selected?'#ffe05b':dest.has(i)?'#79ec75':'#e9cd80');
   ring.setAttribute('stroke-width',i===selected?'9':'4');ring.setAttribute('data-bg-checker-hit',String(i));
   ring.setAttribute('data-bg-selected',String(i===selected));ring.setAttribute('aria-label',label(i));ring.setAttribute('pointer-events',pending?'none':'all');
   ring.addEventListener('click',()=>choose(i));g.append(ring);svg.append(g);
  }
  panel.append(graphic);
  const controls=element('div',{'aria-label':'Board actions'});
  const button=(name,fn,attrs={})=>{const b=element('button',{type:'button',...attrs},name);b.disabled=pending;b.addEventListener('click',fn);controls.append(b);};
  // Native buttons mirror board targets for keyboard and touch users.
  for(const i of [...new Set([...src,...dest])])button(label(i),()=>choose(i),{'data-bg-control':i,'aria-pressed':String(i===selected)});
  if(ambiguous!==null)for(const a of moves().filter(a=>a.move.from===selected&&a.move.to===ambiguous))button('Use die '+a.move.die,()=>send(a),{'data-bg-die':a.move.die});
  for(const a of state.legal.filter(a=>a.type!=='move'))button(pending&&a.type==='roll'?'Rolling…':commands[a.type],()=>send(a),{'data-bg-command':a.type,'aria-busy':String(pending)});
  if(selected!==null)button('Cancel selection',()=>{selected=null;message='';render();});
  panel.append(controls,element('p',{},'Green: '+v.position.off[0]+' borne off, '+v.position.bar[0]+' on bar · Ivory: '+v.position.off[1]+' borne off, '+v.position.bar[1]+' on bar'));
  const focused=root.contains(document.activeElement)?document.activeElement.getAttribute('data-bg-control'):null;
  root.replaceChildren(panel);
  if(focused!==null)root.querySelector('[data-bg-control="'+focused+'"]')?.focus();
 }
 render();
 return Object.freeze({
  update(next){
   if(destroyed)return false;
   const candidate=validateBackgammonBoard(next.view,next.legal??[],next.seat??state.seat,next.sequence);
   if(candidate.sequence<=state.sequence)return false;
   state=candidate;epoch++;selected=null;pending=false;message='';render();return true;
  },
  destroy(){destroyed=true;epoch++;root.replaceChildren();}
 });
}
