// PT-07: presentation of committed PT-05 currency, never a second accounting authority.
import {setCanvasResolution,boundedTexture} from './potopoly-display.js';
import {BOARD,RULES,DENOMINATIONS,restoreGame} from './potopoly-engine.js';
import {potopolyMoney} from './potopoly-art.js';
export const CASH_WIDTH=640,CASH_HEIGHT=180,STACKS_PER_VALUE=8,MAX_STACKS=48,MAX_FLIGHTS=12;
const sum=b=>b.reduce((s,n,i)=>s+n*DENOMINATIONS[i],0);
const equal=(a,b)=>a.length===b.length&&a.every((n,i)=>n===b[i]);
function seed(text){let h=2166136261;for(const c of text){h^=c.charCodeAt(0);h=Math.imul(h,16777619);}return h>>>0||1;}
function random(s){return()=>{s^=s<<13;s^=s>>>17;s^=s<<5;return(s>>>0)/4294967296;};}
export function layoutCash(matchId,bills){
 if(typeof matchId!=='string'||!Array.isArray(bills)||bills.length!==6||!bills.every(n=>Number.isSafeInteger(n)&&n>=0)||!Number.isSafeInteger(sum(bills)))throw RangeError('CASH_INVENTORY');
 // A stable shuffled grid supplies scatter, rotation and z-order. Each sprite represents
 // a labeled denomination stack, not a rounded amount. Work is bounded independently of money.
 const rand=random(seed(matchId)),slots=Array.from({length:MAX_STACKS},(_,i)=>i);
 for(let i=slots.length-1;i>0;i--){const j=Math.floor(rand()*(i+1));[slots[i],slots[j]]=[slots[j],slots[i]];}
 const positions=slots.map((slot,z)=>({x:42+(slot%8)*79+(rand()-.5)*10,y:18+Math.floor(slot/8)*28+(rand()-.5)*5,angle:(rand()-.5)*.48,z}));
 const stacks=[];
 bills.forEach((count,i)=>{const n=Math.min(count,STACKS_PER_VALUE);if(!n)return;const q=Math.floor(count/n),rem=count%n;
  for(let j=0;j<n;j++)stacks.push({value:DENOMINATIONS[i],count:q+(j<rem?1:0),...positions[i*STACKS_PER_VALUE+j]});
 });
 return stacks.sort((a,b)=>a.z-b.z);
}
export function cashView(snapshot){
 const s=restoreGame(snapshot),bills=[...s.potBills],stacks=layoutCash(s.matchId,bills);
 const counted=DENOMINATIONS.map(d=>stacks.filter(x=>x.value===d).reduce((n,x)=>n+x.count,0));
 if(!equal(counted,bills)||sum(counted)!==s.pot)throw Error('CASH_RECONCILIATION');
 return {state:s,view:{matchId:s.matchId,seq:s.seq,total:s.pot,bills,notes:bills.reduce((a,b)=>a+b,0),stacks}};
}
const keys=['id','seq','origin','actor','reason','source','amount','due','writeOff','balance','status'];
const sameEntry=(a,b)=>keys.every(k=>a[k]===b[k])&&equal(a.bills,b.bills);
export function createJackpotController({render,animate=()=>{},finish=()=>{}}){
 let current=null;
 const install=(next)=>{current=next.state;render(next.view);return next.view;};
 function restore(snapshot){const next=cashView(snapshot);finish();return install(next);}
 function update(snapshot){
  const next=cashView(snapshot),s=next.state;
  if(!current||s.matchId!==current.matchId)return restore(s);
  if(s.seq<current.seq)throw Error('CASH_STALE');
  if(s.ledger.length<current.ledger.length||!current.ledger.every((e,i)=>sameEntry(e,s.ledger[i])))throw Error('CASH_HISTORY');
  if(s.seq===current.seq){if(s.ledger.length!==current.ledger.length||s.pot!==current.pot||!equal(s.potBills,current.potBills))throw Error('CASH_CONFLICT');return null;}
  const events=s.ledger.slice(current.ledger.length),adjacent=s.seq===current.seq+1;
  const previous=current;finish();const view=install(next);
  // Only a newly committed adjacent transition animates. Initial/reconnect/gap states
  // render their final inventory immediately; no historical journal replay.
  if(adjacent){const visible=events.filter(e=>e.amount>0);if(visible.length)animate(visible,view,s,previous);}
  return view;
 }
 return {restore,update,finish,get snapshot(){return current?structuredClone(current):null;}};
}
const fmt=n=>n.toLocaleString('en-CA');
export async function mountJackpot({canvas,total,inventory,status,window:win=globalThis,motion=()=>false,low=false,flightCanvas=null}){
 const ctx=setCanvasResolution(canvas,CASH_WIDTH,CASH_HEIGHT,low);if(!ctx)throw Error('CASH_CANVAS');
 const size=RULES.boardSize,flight=flightCanvas?setCanvasResolution(flightCanvas,size,size,low):null;
 const clearFlights=()=>{if(flight)flight.clearRect(0,0,size,size);if(flightCanvas)flightCanvas.dataset.active='false';};
 const sprites=new Map(await Promise.all(DENOMINATIONS.map(async value=>{const img=new win.Image();img.src=potopolyMoney(value);await img.decode();return [value,boundedTexture(win,img)];})));
 canvas.dataset.texturePixels=String([...sprites.values()].reduce((n,i)=>n+i.width*i.height,0));
 let view=null,raf=0,serial=0,active=false;
 function sprite(s,alpha=1){const img=sprites.get(s.value);ctx.save();ctx.globalAlpha=alpha;ctx.translate(s.x,s.y);ctx.rotate(s.angle);const scale=Math.min(68/img.width,23/img.height),w=img.width*scale,h=img.height*scale;
  for(let i=Math.min(3,s.count-1);i>=0;i--)ctx.drawImage(img,-w/2+i*1.5,-h/2-i*1.5,w,h);
  if(s.count>1){const label='×'+fmt(s.count);ctx.font='bold 10px system-ui';const tw=ctx.measureText(label).width;ctx.fillStyle='#172117';ctx.fillRect(-tw/2-2,h/2-4,tw+4,13);ctx.fillStyle='#fff5d5';ctx.textAlign='center';ctx.fillText(label,0,h/2+6);}
  ctx.restore();
 }
 function paint(){ctx.clearRect(0,0,CASH_WIDTH,CASH_HEIGHT);if(view)for(const s of view.stacks)sprite(s);}
 function finish(){if(raf)win.cancelAnimationFrame(raf);raf=0;active=false;canvas.dataset.animating='false';clearFlights();paint();}
 function render(v){view=v;paint();total.textContent='$'+fmt(v.total);inventory.replaceChildren(...DENOMINATIONS.map((value,i)=>{const el=inventory.ownerDocument.createElement('span');el.dataset.denomination=String(value);el.dataset.count=String(v.bills[i]);el.textContent='$'+value+' × '+fmt(v.bills[i]);return el;}));canvas.dataset.total=String(v.total);canvas.dataset.notes=String(v.notes);canvas.dataset.stacks=String(v.stacks.length);canvas.dataset.inventory=v.bills.join(',');canvas.dataset.seq=String(v.seq);status.textContent=v.notes?'Chill Zone: '+fmt(v.notes)+' notes':'Chill Zone empty';}
 function animate(events,v,state,previous){
  if(motion())return;
  const flights=events.map(e=>({entry:e,notes:layoutCash(v.matchId,e.bills).slice(0,MAX_FLIGHTS)}));
  if(!flights.some(f=>f.notes.length))return;
  let start=null;active=true;canvas.dataset.animating='true';canvas.dataset.animations=String(++serial);
  const duration=1000;
  function tick(now){if(!active)return;if(start===null)start=now;const elapsed=now-start,i=Math.floor(elapsed/duration);if(motion()||i>=flights.length){finish();return;}
   paint();const f=flights[i],t=Math.min(1,(elapsed-i*duration)/duration),ease=t*t*(3-2*t),out=f.entry.reason==='chill',edge=f.entry.actor%2===0?8:CASH_WIDTH-8;
   if(flight){
    clearFlights();flightCanvas.dataset.active='true';
    const entry=f.entry,space=entry.reason==='bail'?previous.players[entry.actor].position:state.players[entry.actor].position,from=BOARD[space];
    // Tax is assessed on the landed square, including movement-card tax.
    const origin=entry.reason==='tax'||entry.reason==='licensing'?BOARD[entry.source]:from;
    const center={x:size/2,y:size/2};
    flightCanvas.dataset.event=entry.reason;flightCanvas.dataset.amount=String(entry.amount);flightCanvas.dataset.from=String(origin.index);flightCanvas.dataset.target='center';flightCanvas.dataset.progress=String(t);flightCanvas.dataset.direction=out?'out':'in';
    for(const [j,n] of f.notes.entries()){
     const destination={x:center.x+(n.x-CASH_WIDTH/2)*size*.54/CASH_WIDTH,y:center.y+(n.y-CASH_HEIGHT/2)*size*.54/CASH_WIDTH};
     const a=out?destination:origin,b=out?origin:destination,x=a.x+(b.x-a.x)*ease,y=a.y+(b.y-a.y)*ease-Math.sin(t*Math.PI)*(22+j*3);
     const img=sprites.get(n.value),scale=Math.min(112/img.width,48/img.height),w=img.width*scale,h=img.height*scale;
     flight.save();flight.translate(x,y);flight.rotate(n.angle+(1-t)*.8);flight.globalAlpha=Math.min(1,5*(out?1-t:t+.15));flight.shadowColor='#000a';flight.shadowBlur=8;flight.drawImage(img,-w/2,-h/2,w,h);
     if(n.count>1){flight.font='bold 17px system-ui';flight.textAlign='center';flight.fillStyle='#fff5d5';flight.strokeStyle='#172117';flight.lineWidth=3;flight.strokeText('×'+fmt(n.count),0,h/2);flight.fillText('×'+fmt(n.count),0,h/2);}flight.restore();
    }
    // A readable confirmation accompanies the physical notes during the flight.
    const text=(entry.reason==='high-risk'?'HIGH RISK':entry.reason==='chill'?'JACKPOT':entry.reason.toUpperCase())+' · {const a=out?s.x:edge,b=out?edge:s.x;sprite({...s,x:a+(b-a)*ease,y:out?s.y+(CASH_HEIGHT/2-s.y)*ease:CASH_HEIGHT/2+(s.y-CASH_HEIGHT/2)*ease,angle:s.angle+(out?ease:1-ease)*.6},Math.min(1,4*(out?1-t:t+.1)));}
   raf=win.requestAnimationFrame(tick);
  }
  raf=win.requestAnimationFrame(tick);
 }
 canvas.dataset.animations='0';canvas.dataset.animating='false';
 return Object.assign(createJackpotController({render,animate,finish}),{setQuality(low){setCanvasResolution(canvas,CASH_WIDTH,CASH_HEIGHT,low);if(flightCanvas)setCanvasResolution(flightCanvas,size,size,low);finish();}});
}
+fmt(entry.amount)+(out?' FROM CHILL ZONE':' TO CHILL ZONE');
    flight.save();flight.font='bold 24px system-ui';flight.textAlign='center';flight.textBaseline='middle';const tw=flight.measureText(text).width;flight.fillStyle='#172117ee';flight.fillRect(center.x-tw/2-13,center.y-132,tw+26,38);flight.fillStyle='#fff5d5';flight.fillText(text,center.x,center.y-113);flight.restore();
   }else for(const s of f.notes){const a=out?s.x:edge,b=out?edge:s.x;sprite({...s,x:a+(b-a)*ease,y:out?s.y+(CASH_HEIGHT/2-s.y)*ease:CASH_HEIGHT/2+(s.y-CASH_HEIGHT/2)*ease,angle:s.angle+(out?ease:1-ease)*.6},Math.min(1,4*(out?1-t:t+.1)));}
   raf=win.requestAnimationFrame(tick);
  }
  raf=win.requestAnimationFrame(tick);
 }
 canvas.dataset.animations='0';canvas.dataset.animating='false';
 return Object.assign(createJackpotController({render,animate,finish}),{setQuality(low){setCanvasResolution(canvas,CASH_WIDTH,CASH_HEIGHT,low);if(flightCanvas)setCanvasResolution(flightCanvas,size,size,low);finish();}});
}
