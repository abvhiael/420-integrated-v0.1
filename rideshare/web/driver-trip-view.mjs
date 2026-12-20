import {mountTripMessaging} from './trip-messaging.mjs';
import {createDriverTripController} from './driver-trip-controller.mjs';
// Driver-only controls; never render a state change until an authenticated reread.
export function mountDriverTrip(container,session,api,{navigationCapability,openNavigation,sessionProvider}={}){
 let active=true,tripId=null;
 const ctl=createDriverTripController({api,session,navigationCapability});
 const panel=document.createElement('section');panel.className='panel';panel.setAttribute('aria-label','Verified driver trip controls');
 const title=document.createElement('h2');title.textContent='Driver trip controls';
 const input=document.createElement('input');input.setAttribute('aria-label','Assigned trip ID');input.placeholder='Assigned trip ID';
 const load=document.createElement('button');load.type='button';load.textContent='Verify trip';
 const status=document.createElement('p');status.setAttribute('role','status');status.setAttribute('aria-live','polite');
 const details=document.createElement('p');
 const pickup=document.createElement('input');pickup.type='checkbox';pickup.setAttribute('aria-label','I have confirmed the rider pickup in person');
 const pickupLabel=document.createElement('label');pickupLabel.append(pickup,document.createTextNode(' Confirm pickup in person before starting'));
 const arrive=document.createElement('button');arrive.type='button';arrive.textContent='Confirm arrival';
 const start=document.createElement('button');start.type='button';start.textContent='Start confirmed pickup';
 const complete=document.createElement('button');complete.type='button';complete.textContent='Complete trip';
 const nav=document.createElement('button');nav.type='button';nav.textContent='Navigation handoff';
 const incident=document.createElement('select');incident.setAttribute('aria-label','Driver safety incident type');
 for(const c of ['medical','collision','threat','vehicle','other']){const o=document.createElement('option');o.value=c;o.textContent=c;incident.append(o);}
 const report=document.createElement('button');report.type='button';report.textContent='Report safety incident';
 const refresh=document.createElement('button');refresh.type='button';refresh.textContent='Reconcile confirmed trip';
 const offline=document.createElement('p');offline.textContent='Offline actions are disabled and never queued. Reconnect and verify authoritative state before retrying.';
 panel.append(title,input,load,status,details,pickupLabel,arrive,start,complete,nav,incident,report,refresh,offline);container.append(panel);
 const navPanel=document.createElement('section');navPanel.setAttribute('aria-label','Private route navigation');navPanel.hidden=true;panel.append(navPanel);
 let navTimer=null;
 const clearNavigation=()=>{clearTimeout(navTimer);navTimer=null;navPanel.replaceChildren();navPanel.hidden=true;};
 function displayNavigation(target){
  clearNavigation();
  if(typeof target==='string'){if(typeof openNavigation!=='function')throw Error('No approved navigation consumer');openNavigation(target);return}
  const title=document.createElement('h3');title.textContent='Private route handoff';
  const info=document.createElement('p');info.textContent=(target.distanceMeters/1000).toFixed(1)+' km • '+Math.ceil(target.durationSeconds/60)+' minutes. Route schematic, not live turn-by-turn directions.';
  const endpoint=(label,p)=>{const el=document.createElement('p');el.textContent=label+': '+p.latitude+', '+p.longitude+' ('+p.precision+')';return el};
  const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');svg.setAttribute('viewBox','0 0 320 200');svg.setAttribute('role','img');svg.setAttribute('aria-label','Private route from pickup to drop-off');
  const xs=target.points.map(p=>p.longitude*Math.cos(target.pickup.latitude*Math.PI/180)),ys=target.points.map(p=>p.latitude);
  const minX=Math.min(...xs),maxX=Math.max(...xs),minY=Math.min(...ys),maxY=Math.max(...ys),scale=Math.min(280/(maxX-minX||1e-8),160/(maxY-minY||1e-8));
  const pts=xs.map((x,i)=>[20+(x-minX)*scale,180-(ys[i]-minY)*scale]);
  const line=document.createElementNS(svg.namespaceURI,'polyline');line.setAttribute('points',pts.map(p=>p.join(',')).join(' '));line.setAttribute('fill','none');line.setAttribute('stroke','currentColor');line.setAttribute('stroke-width','3');svg.append(line);
  for(const [point,label] of [[pts[0],'Pickup'],[pts.at(-1),'Drop-off']]){const dot=document.createElementNS(svg.namespaceURI,'circle');dot.setAttribute('cx',point[0]);dot.setAttribute('cy',point[1]);dot.setAttribute('r','5');dot.setAttribute('fill','currentColor');const t=document.createElementNS(svg.namespaceURI,'title');t.textContent=label;dot.append(t);svg.append(dot)}
  const close=document.createElement('button');close.type='button';close.textContent='Clear private route';close.addEventListener('click',clearNavigation);
  navPanel.append(title,info,endpoint('Pickup',target.pickup),endpoint('Drop-off',target.dropoff),svg,close);navPanel.hidden=false;
  navTimer=setTimeout(clearNavigation,Math.max(0,target.expiresAt*1000-Date.now()));
 }
 const messaging=mountTripMessaging(container,session,()=>ctl.snapshot().trip,sessionProvider);
 let busy=false,connected=true,verified=false;
 const buttons=[load,arrive,start,complete,nav,report,refresh];
 function render(message){
  const s=ctl.snapshot(),p=s.presentation;details.textContent=s.trip?'Server-confirmed: '+p.state+' / revision '+p.revision:'No verified trip. No action is authorized.';
  status.textContent=message??(connected?'Only server-confirmed transitions are displayed.':'Disconnected — no actions can be submitted.');
  load.disabled=busy||!connected;refresh.disabled=busy||!connected||!tripId;
  arrive.disabled=busy||!connected||!verified||!p.canArrive;start.disabled=busy||!connected||!verified||!p.canStart||!s.pickupConfirmed;
  complete.disabled=busy||!connected||!verified||!p.canComplete;report.disabled=busy||!connected||!verified||!p.canReport;
  nav.disabled=busy||!connected||!verified||!s.trip||(!api?.navigation&&!navigationCapability)||p.terminal;
  pickup.disabled=busy||!connected||!verified||!p.canStart;pickup.checked=s.pickupConfirmed;
 }
 async function execute(fn){
  if(!active||busy||!connected)return;clearNavigation();busy=true;render('Checking authoritative service…');
  try{await fn();verified=true;if(active)render('State confirmed by authenticated service.');}
  catch{verified=false;if(active)render('Operation not confirmed. Reconcile server state before retrying; no event is assumed.');}
  finally{busy=false;if(active)render(verified?undefined:'Operation not confirmed. Reconcile before taking another action.');}
 }
 load.addEventListener('click',()=>{tripId=input.value.trim();void execute(()=>ctl.load(tripId));});
 refresh.addEventListener('click',()=>void execute(()=>ctl.reconcile()));
 pickup.addEventListener('change',()=>{try{ctl.confirmPickup(pickup.checked)}catch{pickup.checked=false}render();});
 arrive.addEventListener('click',()=>void execute(()=>ctl.action('arrive')));
 start.addEventListener('click',()=>void execute(()=>ctl.action('start')));
 complete.addEventListener('click',()=>void execute(()=>ctl.action('complete')));
 report.addEventListener('click',()=>void execute(()=>ctl.report(incident.value)));
 nav.addEventListener('click',()=>void execute(async()=>{const target=await ctl.navigation();if(active&&connected)displayNavigation(target);}));
 const down=()=>{clearNavigation();connected=false;verified=false;ctl.disconnect();if(active)render();};
 const up=()=>{connected=true;verified=false;ctl.reconnect();if(active)render('Reconnected. Verify the trip before any new action.');};
 window.addEventListener('offline',down);window.addEventListener('online',up);
 render();
 return Object.freeze({load:id=>{tripId=id;return execute(()=>ctl.load(id));},destroy(){active=false;clearNavigation();messaging.destroy();ctl.clear();window.removeEventListener('offline',down);window.removeEventListener('online',up);panel.remove();}});
}
