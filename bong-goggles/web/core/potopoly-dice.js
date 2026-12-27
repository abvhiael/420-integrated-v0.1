// PT-06: presentation physics only. A committed rules snapshot supplies the result.
export const WIDTH=320, HEIGHT=240, HALF=13, RADIUS=24, STEPS=204, STEP_MS=1000/120;
const TAU=2*Math.PI, clamp=(x,a,b)=>Math.max(a,Math.min(b,x));
const add=(a,b)=>a.map((x,i)=>x+b[i]), scale=(a,s)=>a.map(x=>x*s), dot=(a,b)=>a.reduce((s,x,i)=>s+x*b[i],0);
const cross=(a,b)=>[a[1]*b[2]-a[2]*b[1],a[2]*b[0]-a[0]*b[2],a[0]*b[1]-a[1]*b[0]];
const unit=a=>scale(a,1/Math.hypot(...a));
const mul=(a,b)=>[a[0]*b[0]-dot(a.slice(1),b.slice(1)),...add(add(scale(b.slice(1),a[0]),scale(a.slice(1),b[0])),cross(a.slice(1),b.slice(1)))];
const axis=(v,t)=>[Math.cos(t/2),...scale(unit(v),Math.sin(t/2))];
const rotate=(q,v)=>{const u=q.slice(1),t=scale(cross(u,v),2);return add(v,add(scale(t,q[0]),cross(u,t)));};
const slerp=(a,b,t)=>{let d=dot(a,b);if(d<0){b=scale(b,-1);d=-d;}if(d>.9995)return unit(add(scale(a,1-t),scale(b,t)));const h=Math.acos(clamp(d,-1,1));return add(scale(a,Math.sin((1-t)*h)/Math.sin(h)),scale(b,Math.sin(t*h)/Math.sin(h)));};
export const FACES=Object.freeze([[0,0,1],[0,1,0],[1,0,0],[-1,0,0],[0,-1,0],[0,0,-1]].map(Object.freeze));
export const PIPS=Object.freeze([[[0,0]],[[-1,-1],[1,1]],[[-1,-1],[0,0],[1,1]],[[-1,-1],[-1,1],[1,-1],[1,1]],[[-1,-1],[-1,1],[0,0],[1,-1],[1,1]],[[-1,-1],[-1,0],[-1,1],[1,-1],[1,0],[1,1]]].map(a=>Object.freeze(a.map(Object.freeze))));
export function topFace(q){return 1+FACES.map(n=>rotate(q,n)[2]).reduce((best,z,i,a)=>z>a[best]?i:best,0);}
export function settledOrientation(value,yaw=0){
 const n=FACES[value-1];if(!n)throw RangeError('Invalid die face');
 const q=n[2]===1?[1,0,0,0]:n[2]===-1?axis([1,0,0],Math.PI):axis(cross(n,[0,0,1]),Math.PI/2);
 return unit(mul(axis([0,0,1],yaw),q));
}
export function committedDice(state){
 if(!state||typeof state.matchId!=='string'||!state.matchId||!Number.isSafeInteger(state.seq)||state.seq<1||!Array.isArray(state.dice)||state.dice.length!==2||!state.dice.every(v=>Number.isInteger(v)&&v>=1&&v<=6))throw RangeError('Committed dice snapshot required');
 return Object.freeze({matchId:state.matchId,seq:state.seq,values:Object.freeze([...state.dice])});
}
function rng(seed){let s=(seed>>>0)||1;return()=>{s^=s<<13;s^=s>>>17;s^=s<<5;return(s>>>0)/4294967296;};}
function bound(d){for(const [k,v,min,max] of [['x','vx',RADIUS,WIDTH-RADIUS],['y','vy',70,HEIGHT-RADIUS]]){if(d[k]<min){d[k]=min;d[v]=Math.abs(d[v])*.68;d.hit=true;}if(d[k]>max){d[k]=max;d[v]=-Math.abs(d[v])*.68;d.hit=true;}}}
function collide(a,b){
 const dx=b.x-a.x,dy=b.y-a.y,dist=Math.hypot(dx,dy),diam=2*RADIUS;
 if(dist>=diam)return false;
 const nx=dist>1e-9?dx/dist:1,ny=dist>1e-9?dy/dist:0;
 const overlap=(diam-dist+.0001)/2;
 a.x-=nx*overlap;a.y-=ny*overlap;b.x+=nx*overlap;b.y+=ny*overlap;
 const closing=(b.vx-a.vx)*nx+(b.vy-a.vy)*ny;
 if(closing<0){const j=-(1+.66)*closing/2;a.vx-=j*nx;a.vy-=j*ny;b.vx+=j*nx;b.vy+=j*ny;
 const tangent=(b.vx-a.vx)*(-ny)+(b.vy-a.vy)*nx;a.spin+=tangent*.0004;b.spin-=tangent*.0004;a.hit=b.hit=true;}
 return true;
}
function snapshot(ds){return ds.map(d=>({x:d.x,y:d.y,z:d.z,q:[...d.q],hit:d.hit}));}
export function makeTrajectory(committed,seed){
 const {values}=committedDice(committed), random=rng(seed), between=(a,b)=>a+(b-a)*random();
 const ds=values.map((v,i)=>({x:i?between(220,280):between(40,100),y:between(100,185),z:between(16,31),vx:(i?-1:1)*between(85,260),vy:between(-110,110),vz:between(110,225),q:axis([between(.1,1),between(.1,1),between(.1,1)],between(0,TAU)),spin:between(7,18)*(i?-1:1),spinAxis:unit([between(.2,1),between(.2,1),between(-1,1)]),target:settledOrientation(v,between(-Math.PI,Math.PI)),hit:false}));
 const frames=[snapshot(ds)],dt=1/120,free=144;
 for(let k=1;k<=free;k++){
  for(const d of ds){d.hit=false;d.x+=d.vx*dt;d.y+=d.vy*dt;d.z+=d.vz*dt;d.vz-=610*dt;
   // Contact with the tabletop uses the rotating cube's support height.
   const support=HALF*([0,1,2].reduce((s,i)=>s+Math.abs(rotate(d.q,[+(i===0),+(i===1),+(i===2)])[2]),0));
   if(d.z<support){d.z=support;if(d.vz<0){d.hit=Math.abs(d.vz)>40;d.vz=Math.abs(d.vz)*.46;}d.vx*=.984;d.vy*=.984;d.spin*=.984;}
   d.vx*=.994;d.vy*=.994;d.spin*=.993;d.z=Math.min(d.z,53);if(d.z===53&&d.vz>0)d.vz=-d.vz*.45;
   d.q=unit(mul(axis(d.spinAxis,d.spin*dt),d.q));bound(d);
  }
  for(let n=0;n<16;n++){if(!collide(...ds))break;ds.forEach(bound);}
  // A bounded conservative solver fallback separates pathological corner contacts.
  if(Math.hypot(ds[0].x-ds[1].x,ds[0].y-ds[1].y)<2*RADIUS-.001){const a=ds[0],b=ds[1],mid=clamp((a.x+b.x)/2,2*RADIUS,WIDTH-2*RADIUS),sign=a.x<=b.x?1:-1;a.x=mid-sign*RADIUS;b.x=mid+sign*RADIUS;a.vx=b.vx=0;}
  frames.push(snapshot(ds));
 }
 const start=snapshot(ds);
 for(let k=free+1;k<=STEPS;k++){const t=(k-free)/(STEPS-free),e=t*t*(3-2*t);
  ds.forEach((d,i)=>{d.hit=false;d.q=slerp(start[i].q,d.target,e);const support=HALF*[0,1,2].reduce((s,j)=>s+Math.abs(rotate(d.q,[+(j===0),+(j===1),+(j===2)])[2]),0);d.z=Math.max(support,start[i].z*(1-e)+HALF*e);if(k===STEPS){d.q=[...d.target];d.z=HALF;}});
  frames.push(snapshot(ds));
 }
 return frames;
}
const project=(d,v)=>{const p=rotate(d.q,v);return [d.x+p[0],d.y+.90*p[1]-.43*(p[2]+d.z-HALF)];};
const camera=[0,.43,.90];
function poly(ctx,points){ctx.beginPath();points.forEach(([x,y],i)=>i?ctx.lineTo(x,y):ctx.moveTo(x,y));ctx.closePath();}
export function drawDice(ctx,frame){
 ctx.clearRect(0,0,WIDTH,HEIGHT);
 for(const d of frame){ctx.beginPath();ctx.ellipse(d.x+4,d.y+5,21+(d.z-HALF)*.13,12+(d.z-HALF)*.08,0,0,TAU);ctx.fillStyle='rgba(0,0,0,'+clamp(.44-(d.z-HALF)*.005,.15,.44)+')';ctx.fill();}
 for(const d of [...frame].sort((a,b)=>a.y-b.y)){
  for(const [i,n] of FACES.entries()){
   const light=dot(rotate(d.q,n),camera);if(light<=0)continue;
   const u=Math.abs(n[2])===1?[1,0,0]:[0,0,1],v=cross(n,u);
   const face=(x,y)=>project(d,add(scale(n,HALF),add(scale(u,x),scale(v,y))));
   poly(ctx,[face(-HALF,-HALF),face(HALF,-HALF),face(HALF,HALF),face(-HALF,HALF)]);
   const shade=Math.round(169+76*light);ctx.fillStyle='rgb('+shade+','+(shade-9)+','+(shade-29)+')';ctx.fill();ctx.strokeStyle='#675634';ctx.lineWidth=.75;ctx.stroke();
   for(const [x,y] of PIPS[i]){
    const ring=Array.from({length:16},(_,k)=>face(x*7+2*Math.cos(k*TAU/16),y*7+2*Math.sin(k*TAU/16)));
    poly(ctx,ring);ctx.fillStyle='#263c28';ctx.fill();
   }
  }
 }
}
const restingFrame=values=>values.map((value,i)=>({x:i?208:112,y:128,z:HALF,q:settledOrientation(value),hit:false}));
export function createDicePresenter(canvas,status,{sound=()=>{},motion=()=>false,window=globalThis}={}){
 const ctx=canvas.getContext('2d');let raf=0,active=null,last=null,lastFrame=0;
 function finish(){if(!active)return;window.cancelAnimationFrame(raf);const {frames,roll}=active;const frame=frames.at(-1);drawDice(ctx,frame);canvas.dataset.faces=frame.map(d=>topFace(d.q)).join(',');canvas.dataset.idle='false';canvas.dataset.rolling='false';status.textContent='Dice: '+roll.values.join(' + ')+' = '+roll.values.reduce((a,b)=>a+b,0);active=null;}
 function reset(){
  finish();last=null;if(ctx)drawDice(ctx,restingFrame([1,1]));
  // Ready dice are only a visual placeholder, never a committed result.
  delete canvas.dataset.faces;canvas.dataset.idle='true';canvas.dataset.rolling='false';status.textContent='Ready to roll';
 }
 function restore(state){
  reset();
  if(state?.seq>0&&Array.isArray(state.dice)&&state.dice.length===2&&state.dice.every(v=>Number.isInteger(v)&&v>=1&&v<=6)){
   const roll=committedDice(state);last=roll;if(ctx)drawDice(ctx,restingFrame(roll.values));
   canvas.dataset.faces=roll.values.join(',');canvas.dataset.idle='false';status.textContent='Dice: '+roll.values.join(' + ')+' = '+roll.values.reduce((a,b)=>a+b,0);
  }
 }
 function play(state,seed){
  const roll=committedDice(state);if(last&&last.matchId===roll.matchId&&roll.seq<=last.seq)return false;
  if(!ctx)return false;
  finish();last=roll;const frames=motion()?[restingFrame(roll.values)]:makeTrajectory(state,seed);active={frames,roll,start:null};lastFrame=0;canvas.dataset.rolling='true';canvas.dataset.idle='false';delete canvas.dataset.faces;status.textContent='Dice rolling';drawDice(ctx,frames[0]);
  if(motion()){finish();return true;}
  function tick(now){if(!active)return;if(active.start===null)active.start=now;const i=Math.min(STEPS,Math.floor((now-active.start)/STEP_MS));if(motion()||i===STEPS){finish();return;}drawDice(ctx,frames[i]);if(i!==lastFrame&&frames[i].some(d=>d.hit)){try{sound();}catch{}}lastFrame=i;raf=window.requestAnimationFrame(tick);}
  raf=window.requestAnimationFrame(tick);return true;
 }
 reset();return {play,finish,restore,reset,destroy(){finish();last=null;},get rolling(){return active!==null;}};
}
export function createDiceSound(win){
 let audio=null,last=0;
 return {enable(){try{const AC=win.AudioContext||win.webkitAudioContext;if(!AC)return false;audio??=new AC();audio.resume().catch(()=>{});return true;}catch{return false;}},
 hit(){if(!audio||audio.state!=='running'||audio.currentTime-last<.055)return;last=audio.currentTime;const o=audio.createOscillator(),g=audio.createGain();o.type='triangle';o.frequency.setValueAtTime(180,last);o.frequency.exponentialRampToValueAtTime(65,last+.045);g.gain.setValueAtTime(.055,last);g.gain.exponentialRampToValueAtTime(.001,last+.065);o.connect(g);g.connect(audio.destination);o.start(last);o.stop(last+.07);},
 close(){if(audio){audio.close().catch(()=>{});audio=null;}}};
}
