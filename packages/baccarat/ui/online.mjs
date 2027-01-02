import {mountHistory} from '../history-ui.mjs';
import {createAccountSocialClient,isSubjectID} from './account-social.js';
import {mountRoomChat} from './classic-room-chat.js';
import {baccaratCardPath,baccaratAvatarPath,BAC_AVATARS} from './art.js';
import {normalizeTable,normalizeFriends,chips} from './protocol.mjs';
const $=id=>document.getElementById(id),el=(tag,text)=>{const x=document.createElement(tag);if(text!==undefined)x.textContent=text;return x;};
const api='/v1/baccarat-tables',client=createAccountSocialClient({enabled:true}),delay=ms=>new Promise(r=>setTimeout(r,ms));
let actor=null,table=null,tableID=null,friends=[],online=false,busy=false,polling=false,chat=null,chatKey='',choice='',draftRound=-1,clockAnchor=0,clockSample=0,lastBeat=0,renderKey='',resultKey='',navGeneration=0,needsReconnect=true;
const history=mountHistory($('history-dialog'),{load:async after=>{
 const id=table?.id,who=actor,g=navGeneration;if(!id||!online)throw Error('No table');
 const res=await client.request(api+'/'+id+'/history?after='+after);
 if(g!==navGeneration||id!==table?.id||await principal()!==who||g!==navGeneration||res.status!==200||res.data?.tableId!==id)throw Error('History unavailable');
 return res.data;
}});
$('open-history').onclick=()=>history.open();
$('saved-sessions').onclick=async()=>{
 const who=actor,g=navGeneration,dialog=$('sessions-dialog');$('sessions-list').replaceChildren();$('sessions-status').textContent='Loading saved sessions…';dialog.showModal();
 try{
  const res=await client.request(api+'/history');if(!dialog.open||g!==navGeneration||await principal()!==who||g!==navGeneration||res.status!==200||!Array.isArray(res.data?.sessions)||res.data.sessions.length>100)throw Error('Session list unavailable');
  const rows=[];for(const x of res.data.sessions){if(!isSubjectID(x?.id)||!['private','public'].includes(x.visibility)||!['LOBBY','OPEN','SETTLED','CLOSED'].includes(x.phase)||!Number.isSafeInteger(x.round)||x.round<0||!Number.isInteger(x.tournamentRounds)||x.tournamentRounds<0||x.tournamentRounds>100)throw Error('Invalid session');const row=el('p'),button=el('button','Open '+(x.tournamentRounds?'tournament':'session')+' '+x.id.slice(0,8));button.onclick=()=>{dialog.close();setID(x.id);};row.append(el('span',x.visibility+' · '+x.phase+' · '+x.round+' rounds · '),button);rows.push(row);}
  $('sessions-list').replaceChildren(...rows);$('sessions-status').textContent=rows.length?'Most recent '+rows.length+' accessible sessions.':'No saved sessions.';
 }catch{if(dialog.open&&g===navGeneration){$('sessions-list').replaceChildren();$('sessions-status').textContent='Saved sessions unavailable.';}}
};
function closeHistory(){history.close();if($('sessions-dialog').open)$('sessions-dialog').close();$('sessions-list').replaceChildren();}
const reduce=matchMedia('(prefers-reduced-motion: reduce)');
function notice(t){$('notice').textContent=t;}
function connection(t){$('connection').textContent=t;}
function hidePrivate(){closeHistory();$('standings').replaceChildren();$('tournament').hidden=true;chat?.destroy();chat=null;chatKey='';$('table').hidden=true;$('lobby').hidden=true;table=null;friends=[];renderKey='';resultKey='';$('balance').textContent='—';$('reserved').textContent='—';$('confirmed').textContent='—';$('roster').replaceChildren();$('tables').replaceChildren();}
function route(id){closeHistory();tableID=isSubjectID(id)?id:null;navGeneration++;table=null;renderKey='';resultKey='';draftRound=-1;needsReconnect=true;lastBeat=0;chat?.destroy();chat=null;chatKey='';$('table').hidden=true;$('lobby').hidden=true;const url=new URL(location.href);if(tableID)url.searchParams.set('table',tableID);else url.searchParams.delete('table');history.replaceState({},'',url);void refresh();}
function setID(id){route(id);}
const initial=new URL(location.href).searchParams.get('table');tableID=isSubjectID(initial)?initial:null;
async function principal(){const r=await client.request('/v1/me');return r.status===200&&r.data?.walletRequired===false&&r.data?.baccaratOnline===true&&isSubjectID(r.data.profile?.subject)?r.data.profile.subject:null;}
function setTable(t){if(table&&table.id===t.id&&t.revision<table.revision)return;table=t;clockAnchor=t.serverTimeMs;clockSample=performance.now();if(draftRound!==t.round){draftRound=t.round;choice=t.seat>=0?t.seats[t.seat].selection:'';$('stake').value=t.seat>=0&&t.seats[t.seat].stakeMinor?String(t.seats[t.seat].stakeMinor/100):'1';}render();}
function roster(t){const key=JSON.stringify(t.seats.map(s=>[s.subject,s.displayName,s.ready,s.connected,s.avatar]))+':'+t.capacity;if(key===renderKey)return;renderKey=key;const rows=[];for(let i=0;i<t.capacity;i++){const s=t.seats[i],li=el('li');if(s){const img=el('img');img.src=baccaratAvatarPath(s.avatar);img.alt='';const label=el('span',s.displayName+(s.subject===actor?' (you)':'')+(s.subject===t.host?' · Host':'')+' · '+(s.connected?'Connected':'Disconnected')+' · '+(s.ready?'Ready':'Not ready'));li.append(img,label);}else li.append(el('span','Seat '+(i+1)+' — open'));rows.push(li);}$('roster').replaceChildren(...rows);}
function lobby(list){$('lobby').hidden=false;$('table').hidden=true;const rows=[];for(const t of list){const row=el('div');row.className='lobby-card';const host=t.seats.find(s=>s.subject===t.host);row.append(el('span',host.displayName+' · '+t.visibility+' · '+t.seats.length+'/'+t.capacity+' · '+t.phase+(t.tournament?' · '+t.tournament.roundLimit+'-round tournament':'')+(t.invited?' · Invitation pending':t.seat>=0?' · Your table':'')));const a=el('a',t.seat>=0?'Resume table':t.invited?'Review invitation':t.phase==='LOBBY'?'Open table':'Spectate');a.href='?table='+t.id;a.onclick=e=>{e.preventDefault();setID(t.id);};row.append(a);rows.push(row);}if(!rows.length)rows.push(el('p','No available tables or invitations. Create a table to begin.'));$('tables').replaceChildren(...rows);}
function render(){if(!table||!online)return;const t=table,own=t.seat>=0,me=own?t.seats[t.seat]:null,host=own&&t.host===actor,between=t.phase==='LOBBY'||t.phase==='SETTLED',open=t.phase==='OPEN',closed=t.phase==='CLOSED';
 $('table').hidden=false;$('lobby').hidden=true;$('table-heading').textContent=t.visibility==='private'?'Private table':'Public table';$('role').textContent=own?(host?'Host':'Participant'):t.invited?'Invited — accept to participate':'Spectator — shared results only';roster(t);$('round').textContent='Round '+t.round+' · '+t.phase;$('shoe').textContent='Shoe '+t.generation+' · '+t.remaining+' cards remaining';
 $('account').hidden=!own;$('balance').textContent=own?chips(me.balanceMinor-me.stakeMinor):'—';$('reserved').textContent=own?chips(me.stakeMinor):'—';$('confirmed').textContent=own?(me.selection||'Abstain'):'—';$('avatar-label').hidden=!own;if(own&&document.activeElement!==$('avatar'))$('avatar').value=String(me.avatar);
 $('invite-panel').hidden=!(host&&t.phase==='LOBBY');const target=$('friend').value;const options=friends.filter(f=>!t.seats.some(s=>s.subject===f.subject));if(JSON.stringify(options.map(x=>x.subject))!==JSON.stringify([...$('friend').options].map(x=>x.value))){$('friend').replaceChildren(...options.map(f=>{const x=el('option',f.displayName);x.value=f.subject;return x;}));if(options.some(x=>x.subject===target))$('friend').value=target;}
 const tour=t.tournament,finished=tour?.complete===true,locked=!!tour&&t.round>0; $('tournament').hidden=!tour;if(tour){$('tournament-title').textContent=finished?'Final tournament results':'Tournament standings';$('tournament-progress').textContent=tour.completedRounds+' / '+tour.roundLimit+' completed rounds · '+(finished?'Final — equal balances share rank':locked?'Entrants locked':'Waiting for all seats');$('standings').replaceChildren(...tour.standings.map(s=>el('li','Rank '+s.rank+' · '+t.seats.find(p=>p.subject===s.subject).displayName+(s.subject===actor?' (you)':'')+(s.balanceMinor!==undefined?' · '+chips(s.balanceMinor)+' chips':''))));}
 const visibility={join:!own&&!t.invited&&t.visibility==='public'&&t.phase==='LOBBY'&&t.seats.length<t.capacity,accept:!own&&t.invited&&t.phase==='LOBBY'&&t.seats.length<t.capacity,decline:!own&&t.invited&&!closed,ready:own&&between&&!finished,start:host&&between&&!finished,reset:own&&between&&!tour,disconnect:own&&!closed&&!finished,leave:own&&between&&(!locked||host&&finished),'spectator-back':!own||closed||finished};
 for(const [id,v] of Object.entries(visibility)){$(id).hidden=!v;$(id).disabled=busy||!online;}
 $('ready').textContent=me?.ready?'Not ready':'Ready';$('start').disabled=busy||!online||!t.seats.every(s=>tour&&locked&&!s.connected||s.ready&&s.connected)||!!tour&&(t.seats.length!==t.capacity||!me?.ready||finished);$('leave').textContent=host?'Close table and return to lobby':'Leave table';$('selection').hidden=!(own&&open);$('stake').max=own?String(Math.floor(me.balanceMinor/100)):'0';for(const b of document.querySelectorAll('[data-choice]')){b.setAttribute('aria-pressed',String(choice===b.dataset.choice));b.disabled=busy||!online||!open;}$('selection').querySelector('[type=submit]').disabled=busy||!online||!choice||!open;$('abstain').disabled=busy||!online||!open;$('avatar').disabled=busy||!online;$('invite').querySelector('button').disabled=busy||!options.length;
 const key=own&&!closed?t.id+':'+actor:'';if(key!==chatKey){chat?.destroy();chat=null;chatKey=key;$('chat').hidden=!key;if(key)chat=mountRoomChat($('chat'),{client,roomId:t.id,principal,actor,channel:'baccarat-tables'});}tick();
}
function tick(){if(!table||!online)return;const t=table,now=clockAnchor+performance.now()-clockSample;const seconds=Math.max(0,Math.ceil((t.deadlineMs-now)/1000));$('countdown').textContent=t.phase==='OPEN'?'Selection closes in '+seconds+'s':t.phase==='SETTLED'?'Round settled':t.phase==='CLOSED'?'Table closed':'Awaiting readiness';
 if(t.phase==='OPEN'&&seconds===0){$('selection').querySelector('[type=submit]').disabled=true;$('abstain').disabled=true;}
 const last=t.last,elapsed=t.settledAtMs?Math.max(0,now-t.settledAtMs):10000,order=last?[['player',0],['banker',0],['player',1],['banker',1],...(last.player.length===3?[['player',2]]:[]),...(last.banker.length===3?[['banker',2]]:[])]:[],shown=last?(reduce.matches?order.length:Math.min(order.length,1+Math.floor(elapsed/220))):0,key=t.id+':'+t.round+':'+t.phase+':'+shown;if(key===resultKey)return;resultKey=key;
 for(const side of ['player','banker']){const cs=last?.[side]??[],row=$(side+'-cards');row.replaceChildren(...Array.from({length:3},(_,i)=>{const slot=el('div');slot.className='card-slot'+(i===2?' third':'');if(cs[i]&&order.slice(0,shown).some(x=>x[0]===side&&x[1]===i)){const c=cs[i],img=el('img');img.src=baccaratCardPath(({C:'clubs',D:'diamonds',H:'hearts',S:'spades'})[c.suit],c.rank.toLowerCase());img.alt=c.rank+' of '+({C:'clubs',D:'diamonds',H:'hearts',S:'spades'})[c.suit];slot.append(img);}else slot.setAttribute('aria-hidden','true');return slot;}));$(side+'-total').textContent=last&&shown===order.length?String(last.result[side+'Total']):'–';}
 $('winner').textContent=last&&shown===order.length?({PLAYER:'Player wins',BANKER:'Banker wins',TIE:'Tie'})[last.result.outcome]:last?'Dealing…':'Punto Banco';$('result-summary').textContent=last&&shown===order.length?last.result.playerTotal+'–'+last.result.bankerTotal+(last.result.natural?' · Natural':''):t.phase==='OPEN'?'Selections remain private until settlement.':'Free-play virtual chips';
}
async function refresh(){if(polling||busy)return;polling=true;const g=navGeneration;try{const me=await client.request('/v1/me');if(g!==navGeneration)return;if(me.status===401){actor=null;online=false;hidePrivate();$('guest').hidden=false;connection('Sign in required');return;}if(me.status!==200||me.data?.walletRequired!==false||!isSubjectID(me.data.profile?.subject)||me.data.baccaratOnline!==true){online=false;hidePrivate();$('guest').hidden=true;connection('Online Baccarat unavailable — local gameplay remains available');return;}
 const who=me.data.profile.subject;if(actor&&actor!==who){hidePrivate();tableID=null;const url=new URL(location.href);url.searchParams.delete('table');history.replaceState({},'',url);notice('Account changed; previous table cleared.');}actor=who;online=true;$('guest').hidden=true;
 if(tableID){const id=tableID,res=await client.request(api+'/'+id);if(g!==navGeneration)return;if(res.status===404||res.status===403){notice('Table access unavailable.');route(null);return;}const t=res.status===200?normalizeTable(res.data?.table,actor):null;if(!t||t.id!==id)throw Error('Table connection interrupted');if(await principal()!==actor||g!==navGeneration)throw Error('Account verification changed');if(t.host===actor&&t.phase==='LOBBY'){const f=await client.request(api+'/friends');if(g!==navGeneration)return;friends=f.status===200?normalizeFriends(f.data?.friends):[];}setTable(t);connection('Connected · server authoritative');if(t.seat>=0&&t.phase!=='CLOSED'&&!t.tournament?.complete&&(needsReconnect||performance.now()-lastBeat>25000)){const type=needsReconnect?'reconnect':'heartbeat';needsReconnect=false;lastBeat=performance.now();await command(type,{},true);}}
 else{const res=await client.request(api);if(g!==navGeneration)return;if(res.status!==200||!Array.isArray(res.data?.tables)||res.data.tables.length>100)throw Error('Lobby connection interrupted');const list=res.data.tables.map(t=>normalizeTable(t,actor));if(list.some(x=>!x)||await principal()!==actor||g!==navGeneration)throw Error('Lobby verification failed');lobby(list);connection('Connected · server authoritative');}}
 catch(e){online=false;hidePrivate();needsReconnect=true;connection('Reconnecting — private state hidden');}finally{polling=false;}}
async function command(type,extra={},silent=false){
 if(busy||!online||!table)return false;
 busy=true;const g=navGeneration,id=table.id,who=actor;
 const sameContext=()=>g===navGeneration&&online&&actor===who&&table?.id===id;
 const verify=async()=>{if(!sameContext()||await principal()!==who||!sameContext())throw Error('Session changed');};
 const avatar=type==='avatar'&&Number.isInteger(extra.stakeMinor)&&extra.stakeMinor>=1&&extra.stakeMinor<=25;
 let revision=table.revision;render();
 try{
  // Only an explicitly rejected revision can be rebased automatically, and
  // only for the actor's absolute, non-financial avatar preference. Do not
  // retry uncertain writes, selections, lifecycle or settlement commands.
  for(let attempt=0;attempt<(avatar?3:1);attempt++){
   await verify();
   const c={requestId:crypto.randomUUID(),expectedRevision:revision,type,...extra};
   const res=await client.request(api+'/'+id+'/action',{method:'POST',body:c});
   if(!sameContext())return false;
   if(res.status===409&&avatar){
    const read=await client.request(api+'/'+id);
    await verify();
    const fresh=read.status===200?normalizeTable(read.data?.table,who):null;
    if(!fresh||fresh.id!==id||fresh.seat<0||fresh.phase==='CLOSED'||fresh.revision<revision)throw Error('Avatar context changed');
    setTable(fresh);
    if(fresh.seats[fresh.seat].avatar===extra.stakeMinor){notice('Avatar confirmed.');return true;}
    if(fresh.revision===revision||attempt===2){notice('Table changed before avatar update. Choose your avatar again.');return false;}
    revision=fresh.revision;continue;
   }
   if(res.status===409){if(!silent)notice('Table changed before your action. Review the current state and retry.');return false;}
   if(res.status!==200){if(!silent)notice('Action unavailable ('+res.status+'). Confirmed state will be refreshed.');return false;}
   const t=normalizeTable(res.data?.table,who);
   if(!t||t.id!==id)throw Error('Invalid response');await verify();
   setTable(t);if(!silent)notice(avatar?'Avatar confirmed.':'Action confirmed.');return true;
  }
  return false;
 }catch(e){if(g===navGeneration){online=false;hidePrivate();needsReconnect=true;connection('Reconnecting — action not confirmed');}return false;}
 finally{busy=false;if(table){if(avatar&&table.id===id&&table.seat>=0)$('avatar').value=String(table.seats[table.seat].avatar);render();}if(!silent)void refresh();}
}
$('create').onsubmit=async e=>{e.preventDefault();if(busy||!online)return;busy=true;const g=navGeneration,who=actor,d=new FormData(e.target);try{if(await principal()!==who)throw Error('Session changed');const r=await client.request(api,{method:'POST',body:{visibility:d.get('visibility'),capacity:Number(d.get('capacity')),selectionSeconds:Number(d.get('seconds')),tournamentRounds:Number(d.get('tournamentRounds'))}});if(g!==navGeneration)return;const t=r.status===201?normalizeTable(r.data?.table,who):null;if(!t)throw Error('Create failed');setID(t.id);}catch(e){notice(e.message);}finally{busy=false;void refresh();}};
for(const [id,type] of [['join','join'],['accept','join'],['decline','decline'],['start','start'],['reset','reset']])$(id).onclick=async()=>{if(await command(type)&&type==='decline')setID(null);};
$('ready').onclick=()=>void command(table?.seats[table.seat]?.ready?'unready':'ready');
$('leave').onclick=async()=>{if(await command(table?.host===actor?'close':'leave'))setID(null);};
$('disconnect').onclick=async()=>{if(await command('disconnect'))setID(null);};
$('lobby-nav').onclick=async()=>{if(table?.seat>=0&&table.phase!=='CLOSED'&&!table.tournament?.complete){if(await command('disconnect'))setID(null);}else setID(null);};
$('spectator-back').onclick=()=>setID(null);
for(const b of document.querySelectorAll('[data-choice]'))b.onclick=()=>{choice=b.dataset.choice;render();};
$('selection').onsubmit=e=>{e.preventDefault();const n=Number($('stake').value);if(!choice||!Number.isSafeInteger(n)||n<1||n>Math.floor((table?.seats[table.seat]?.balanceMinor??0)/100)){notice('Choose a valid whole-chip stake.');return;}void command('select',{selection:choice,stakeMinor:n*100});};
$('abstain').onclick=()=>{choice='';void command('select',{selection:'',stakeMinor:0});};
$('invite').onsubmit=e=>{e.preventDefault();const id=$('friend').value;if(isSubjectID(id)&&friends.some(x=>x.subject===id))void command('invite',{target:id});};
for(const [i,p] of BAC_AVATARS.entries()){const o=el('option',p.split('/').at(-1).replace(/^avatar-\d+-|\.png$/g,'').replaceAll('-',' '));o.value=String(i+1);$('avatar').append(o);}
$('avatar').onchange=()=>void command('avatar',{stakeMinor:Number($('avatar').value)});
$('rules').onclick=()=>$('rules-dialog').showModal();$('fullscreen').onclick=async()=>{try{if(document.fullscreenElement)await document.exitFullscreen();else await document.documentElement.requestFullscreen();}catch{notice('Full screen unavailable');}};
window.addEventListener('online',()=>{needsReconnect=true;void refresh();});window.addEventListener('offline',()=>{online=false;hidePrivate();needsReconnect=true;connection('Offline — reconnecting');});
setInterval(refresh,1800);setInterval(tick,100);void refresh();
