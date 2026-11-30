import {BOARD_SIZE,BOARD_ART,SQUARES,checkerArtwork,checkerPlacement} from './checkers-art.js';
import {normalizeCheckersState} from './checkers-protocol.js';
const NS='http://www.w3.org/2000/svg';
const owner=p=>p? p.toLowerCase()==='b'?'black':'red':null;
const square=i=>Number.isInteger(i)&&i>=0&&i<64&&SQUARES[i].dark;
const colorName=p=>owner(p)+' '+(p===p.toUpperCase()?'king':'man');
export function checkersBoardGeometry(i,orientation='red'){
 if(!Number.isInteger(i)||i<0||i>63||!['red','black'].includes(orientation))throw Error('Invalid board geometry');
 const s=SQUARES[i],p=checkerPlacement(s.id),[w,h]=BOARD_SIZE;
 return {x:orientation==='black'?w-s.x:s.x,y:orientation==='black'?h-s.y:s.y,width:s.width,height:s.height,pieceWidth:p.width*w/100,pieceHeight:p.height*h/100};
}
// Presentation hints only. Server-supplied legal actions are required for
// interactive match mode; no browser-generated move is authoritative.
export function checkersVisualActions(state){
 const s=normalizeCheckersState(state);if(!s||s.phase!=='active')return [];
 const jumps=[],steps=[];
 for(let from=0;from<64;from++){
  const p=s.board[from];if(owner(p)!==s.turn||(s.continuation!==null&&s.continuation!==from))continue;
  const r=from>>3,c=from%8;
  for(const dr of p===p.toUpperCase()?[-1,1]:[s.turn==='black'?1:-1])for(const dc of [-1,1]){
   const y=r+dr,x=c+dc;if(y<0||y>7||x<0||x>7)continue;
   const mid=y*8+x;
   if(!s.board[mid]){steps.push({type:'move',from,to:mid});continue;}
   const yy=y+dr,xx=x+dc;if(owner(s.board[mid])===s.turn||yy<0||yy>7||xx<0||xx>7||s.board[yy*8+xx])continue;
   jumps.push({type:'move',from,to:yy*8+xx});
  }
 }
 return jumps.length||s.continuation!==null?jumps:steps;
}
const capture=m=>Math.abs((m.from>>3)-(m.to>>3))===2;
export function checkersTransition(previous,next){
 const a=normalizeCheckersState(previous),b=normalizeCheckersState(next);
 if(!a||!b||a.phase!=='active'||b.revision!==a.revision+1)return null;
 for(const m of checkersVisualActions(a)){
  const board=[...a.board],p=board[m.from],removed=capture(m)?((m.from>>3)+(m.to>>3))/2*8+(m.from%8+m.to%8)/2:null;
  board[m.from]='';if(removed!==null)board[removed]='';
  const promoted=p===p.toLowerCase()&&((p==='b'&&m.to>=56)||(p==='r'&&m.to<8));
  board[m.to]=promoted?p.toUpperCase():p;
  if(board.every((p,i)=>p===b.board[i]))return {...m,removed,promoted};
 }
 return null;
}
function el(doc,tag,attrs={}){const n=doc.createElementNS(NS,tag);for(const [k,v] of Object.entries(attrs))n.setAttribute(k,String(v));return n;}
function rect(doc,g,attrs={}){return el(doc,'rect',{x:g.x-g.width/2,y:g.y-g.height/2,width:g.width,height:g.height,...attrs});}
function image(doc,g,src,attrs={}){return el(doc,'image',{x:g.x-g.pieceWidth/2,y:g.y-g.pieceHeight/2,width:g.pieceWidth,height:g.pieceHeight,href:src,...attrs});}
function piece(doc,g,p,selected=false){return image(doc,g,checkerArtwork(owner(p),p===p.toUpperCase(),selected),{'class':'ck-piece','data-piece':p});}
export function mountCheckersBoard(root,{state,actions=[],viewer='red',orientation=viewer,onMove=null,preview=false,localHotseat=false}={}){
 const doc=root.ownerDocument;
 if(!['red','black'].includes(viewer)||!['red','black'].includes(orientation))throw Error('Invalid Checkers orientation');
 const reduced=()=>doc.documentElement.dataset.motion==='reduce'||doc.defaultView.matchMedia('(prefers-reduced-motion: reduce)').matches;
 let current=null,selected=null,last=null,legal=[],busy=false,disposed=false,generation=0;
 let view=orientation,focusSquare=null,drag=null,suppressClick=false;
 const cancelDrag=()=>{drag=null;svg.classList.remove('ck-dragging');};
 const svg=el(doc,'svg',{viewBox:'0 0 '+BOARD_SIZE.join(' '),class:'ck-board-svg',role:'group','aria-label':'Checkers board'});
 const status=doc.createElement('p');status.className='ck-board-status';status.setAttribute('role','status');
 const flip=doc.createElement('button');flip.type='button';flip.className='ck-flip';flip.textContent='Rotate board';
 const help=doc.createElement('p');help.className='ck-input-help';help.textContent='Select a checker, then its destination. Use arrow keys to navigate, Enter or Space to select, Escape to cancel. Optional: drag a checker with a mouse.';
 const helpId='ck-help-'+Math.random().toString(36).slice(2);help.id=helpId;svg.setAttribute('aria-describedby',helpId);
 root.replaceChildren(svg,status,flip,help);
 function draw(transition=null,previous=null){
  if(disposed||!current)return;
  const focus=doc.activeElement?.getAttribute('data-ck-square');
  svg.replaceChildren();
  const bg=el(doc,'image',{href:BOARD_ART,x:0,y:0,width:BOARD_SIZE[0],height:BOARD_SIZE[1],class:'ck-board-art'});
  if(view==='black')bg.setAttribute('transform','rotate(180 1024 946)');
  svg.append(bg);
  if(view==='black'){
   for(let i=0;i<8;i++){
    const file=el(doc,'text',{x:checkersBoardGeometry(63-i,view).x,y:1810,class:'ck-coordinate','text-anchor':'middle'});file.textContent='HGFEDCBA'[i];svg.append(file);
    const rank=el(doc,'text',{x:100,y:checkersBoardGeometry(i*8,view).y,class:'ck-coordinate','text-anchor':'middle','dominant-baseline':'middle'});rank.textContent=String(8-i);svg.append(rank);
   }
  }
  const targets=new Set(legal.filter(m=>m.from===selected).map(m=>m.to));
  const forced=new Set(legal.filter(capture).map(m=>m.from));
  const sources=new Set(legal.map(m=>m.from));
  const order=Array.from({length:64},(_,i)=>view==='black'?63-i:i);
  if(!square(focusSquare))focusSquare=order.find(i=>sources.has(i))??order.find(square);
  for(const i of order){
   const g=checkersBoardGeometry(i,view),p=current.board[i];
   if(last&&(last.from===i||last.to===i))svg.append(rect(doc,g,{class:'ck-last','data-ck-last':i}));
   if(targets.has(i))svg.append(el(doc,'circle',{cx:g.x,cy:g.y,r:Math.min(g.width,g.height)*.22,class:'ck-target','data-ck-target':i}));
   if(p){
    const node=piece(doc,g,p,selected===i);node.setAttribute('data-ck-piece-square',i);node.setAttribute('aria-hidden','true');svg.append(node);
    if(p===p.toUpperCase()){const badge=el(doc,'text',{x:g.x,y:g.y+g.pieceHeight*.17,class:'ck-king-mark','text-anchor':'middle','aria-hidden':'true'});badge.textContent='K';svg.append(badge);}
    if(transition?.to===i&&previous){
     const from=checkersBoardGeometry(transition.from,view);
     if(typeof node.animate==='function'&&!reduced()){
      node.animate([{transform:'translate('+ (from.x-g.x)+'px,'+(from.y-g.y)+'px)'},{transform:'translate(0px,0px)'}],{duration:240,easing:'ease-out'});
      if(transition.promoted){const crown=el(doc,'text',{x:g.x,y:g.y-g.pieceHeight*.36,class:'ck-promotion','text-anchor':'middle','data-ck-promotion':i});crown.textContent='♛';svg.append(crown);const a=crown.animate([{opacity:0,transform:'translateY(-50px)'},{opacity:1,transform:'translateY(0px)'},{opacity:0}],{duration:650});a.onfinish=()=>crown.remove();}
     }
    }
    if(selected===i){svg.append(el(doc,'circle',{cx:g.x,cy:g.y,r:g.pieceWidth*.48,class:'ck-selection','data-ck-selected':i}));const mark=el(doc,'text',{x:g.x-g.width*.32,y:g.y-g.height*.22,class:'ck-selected-mark','aria-hidden':'true'});mark.textContent='✓';svg.append(mark);}
    if(forced.has(i))svg.append(el(doc,'circle',{cx:g.x+g.width*.33,cy:g.y-g.height*.33,r:13,class:'ck-capture','data-ck-capture':i}));
   }
  }
  if(transition?.removed!==null&&transition?.removed!==undefined&&previous){
   const i=transition.removed,p=previous.board[i];if(p&&!reduced()){
    const ghost=piece(doc,checkersBoardGeometry(i,view),p);ghost.setAttribute('data-ck-removed',i);svg.append(ghost);
    if(typeof ghost.animate==='function'){const a=ghost.animate([{opacity:1},{opacity:0}],{duration:220});a.onfinish=()=>ghost.remove();}else ghost.remove();
   }
  }
  for(const i of order.filter(square)){
   const g=checkersBoardGeometry(i,view),p=current.board[i];
   const hit=rect(doc,g,{class:'ck-hit','data-ck-square':i,role:'button',tabindex:i===focusSquare?0:-1,'aria-label':SQUARES[i].id+(p?' '+colorName(p):' empty')+(forced.has(i)?', mandatory capture':'')+(targets.has(i)?', legal destination':'')+(selected===i?', selected':''),'aria-pressed':selected===i,'aria-disabled':busy||(!sources.has(i)&&!targets.has(i))});
   hit.addEventListener('focus',()=>{focusSquare=i;for(const n of svg.querySelectorAll('[data-ck-square]'))n.setAttribute('tabindex',n===hit?'0':'-1');});
   hit.addEventListener('click',()=>{if(suppressClick){suppressClick=false;return;}focusSquare=i;void choose(i);});hit.addEventListener('keydown',e=>{
    if(e.key==='Enter'||e.key===' '){e.preventDefault();choose(i);}
    if(e.key==='Escape'){e.preventDefault();if(current.continuation===null){selected=null;draw();}return;}
    if(['ArrowUp','ArrowDown','ArrowLeft','ArrowRight','Home','End'].includes(e.key)){
     e.preventDefault();const visual=view==='black'?63-i:i,r=visual>>3,c=visual%8;
     let n=visual;
     if(e.key==='Home'||e.key==='End'){const row=Array.from({length:8},(_,j)=>r*8+j).filter(square);n=e.key==='Home'?row[0]:row.at(-1);}
     else if(e.key==='ArrowLeft'||e.key==='ArrowRight'){const col=c+(e.key==='ArrowLeft'?-2:2);if(col>=0&&col<8)n=r*8+col;}
     else {const row=r+(e.key==='ArrowUp'?-1:1);if(row>=0&&row<8)n=row*8+(c===7?6:c===0?1:c+(r%2===0?-1:1));}
     const k=view==='black'?63-n:n;if(square(k))svg.querySelector('[data-ck-square="'+k+'"]')?.focus();
    }
   });svg.append(hit);
  }
  status.textContent=current.phase==='finished'?(current.winner?current.winner+' wins':'Draw'):busy?'Submitting move…':current.turn+' to move'+(forced.size?' · Capture required':'')+(current.continuation!==null?' · Continue jumping':'')+(preview?' · Artwork preview':'');
  if(focus!==null&&focus!==undefined)svg.querySelector('[data-ck-square="'+focus+'"]')?.focus();
 }
 function setState(raw,provided=[]){
  const n=normalizeCheckersState(raw);if(!n||disposed||current&&n.revision<current.revision)return false;
  if(current&&n.revision===current.revision&&!(current.phase==='active'&&n.phase==='finished'&&n.board.every((p,i)=>p===current.board[i])&&n.winner===null)&&Object.keys(n).some(k=>k==='board'?n.board.some((p,i)=>p!==current.board[i]):n[k]!==current[k]))return false;
  const previous=current,changed=!previous||n.revision!==previous.revision;
  const transition=changed&&previous?checkersTransition(previous,n):null;
  if(changed){cancelDrag();last=transition;selected=null;busy=false;generation++;}
  current=n;
  const hints=checkersVisualActions(n);
  legal=n.phase==='active'&&!preview&&!localHotseat&&n.turn!==viewer?[]:hints.filter(m=>preview||Array.isArray(provided)&&provided.some(a=>a?.type==='move'&&a.from===m.from&&a.to===m.to));
  if(n.continuation!==null&&legal.some(m=>m.from===n.continuation))selected=n.continuation;
  if(selected!==null&&!legal.some(m=>m.from===selected))selected=null;
  if(drag&&!legal.some(m=>m.from===drag.from))cancelDrag();
  draw(transition,previous);return true;
 }
 async function choose(i){
  if(busy||disposed)return;
  const move=legal.find(m=>m.from===selected&&m.to===i);
  if(move){
   if(preview){selected=null;draw();return;}
   if(typeof onMove!=='function')return;
   busy=true;const token=++generation;draw();
   try{await onMove({...move},current.revision);}catch{if(token===generation){busy=false;draw();status.textContent='Move not confirmed. Try again.';}return;}if(token===generation){busy=false;draw();}
  }else if(legal.some(m=>m.from===i)){selected=selected===i&&current.continuation===null?null:i;draw();}
 }
 // Optional mouse drag: delegate to the stable SVG, never submit on pointerdown.
 svg.addEventListener('pointerdown',e=>{
  if(e.pointerType!=='mouse'||e.button!==0||busy||disposed)return;
  suppressClick=false;const hit=e.target.closest?.('[data-ck-square]');const from=Number(hit?.getAttribute('data-ck-square'));
  if(!hit||!legal.some(m=>m.from===from))return;
  drag={from,x:e.clientX,y:e.clientY,id:e.pointerId,revision:current.revision,moved:false};
 });
 svg.addEventListener('pointermove',e=>{
  if(!drag||e.pointerId!==drag.id)return;
  if(!drag.moved&&Math.hypot(e.clientX-drag.x,e.clientY-drag.y)>=8){drag.moved=true;svg.setPointerCapture(e.pointerId);svg.classList.add('ck-dragging');selected=drag.from;draw();}
 });
 svg.addEventListener('pointerup',e=>{
  if(!drag||e.pointerId!==drag.id)return;
  const d=drag;cancelDrag();if(!d.moved)return;
  suppressClick=true;const hit=doc.elementFromPoint(e.clientX,e.clientY)?.closest?.('[data-ck-square]');
  const to=Number(hit?.getAttribute('data-ck-square'));
  if(hit&&svg.contains(hit)&&d.revision===current.revision&&legal.some(m=>m.from===d.from&&m.to===to))void choose(to);
  else if(current.continuation===null){selected=null;draw();}
 });
 svg.addEventListener('pointercancel',()=>{cancelDrag();if(current?.continuation===null){selected=null;draw();}});
 svg.addEventListener('lostpointercapture',()=>{if(drag)cancelDrag();});
 flip.addEventListener('click',()=>{cancelDrag();view=view==='red'?'black':'red';draw();});
 if(!setState(state,actions)){root.replaceChildren();throw Error('Invalid Checkers board state');}
 return {setState,rotate(){view=view==='red'?'black':'red';draw();},dispose(){disposed=true;cancelDrag();generation++;root.replaceChildren();}};
}
export function checkersPreviewState(){
 return {schema:'bg-checkers-state-v1',gameId:'checkers',rulesVersion:'v1',variant:'english-draughts',revision:0,phase:'active',turn:'black',winner:null,continuation:null,board:Array.from({length:64},(_,i)=>!square(i)?'':i<24?(i===1?'B':'b'):i>=40?(i===62?'R':'r'):'')};
}
