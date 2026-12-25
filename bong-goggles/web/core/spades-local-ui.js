import {openSpadesLocal,readSpadesPreferences,saveSpadesPreferences,localSpadesView,SAVE_KEY} from './spades-local.js';
import {createSpadesAIWorker} from './spades-ai-runtime.js';
import {renderSpadesTabletop,bindSpadesTabletop} from './spades-tabletop.js';
const COMPUTER_PLAY_MS=500,TRICK_HOLD_MS=1000;
const face=id=>{const [suit,rank]=id.split('-');return {id,suit,rank};};
export function mountSpadesLocal(root,w=window){
 let session,prefs,binding,timer=null,alive=true,storage,epoch=0,hold=null;
 const ai=createSpadesAIWorker(w);
 root.innerHTML='<main id="main-content" data-sp-route class="sp-fullscreen"><div class="sp-mode"><p data-sp-save-status role="status"></p><button type="button" data-sp-restart>Start new match</button></div><div data-sp-local-host></div><p class="sp-mode" data-sp-offline-status role="status">Preparing offline assets…</p></main>';
 const host=root.querySelector('[data-sp-local-host]'),notice=root.querySelector('[data-sp-save-status]'),offline=root.querySelector('[data-sp-offline-status]');
 const cancel=()=>{epoch++;if(timer!==null){w.clearTimeout(timer);timer=null;}ai.cancel();};
 const stop=msg=>{cancel();notice.textContent=msg;};
 // A completed trick is persisted immediately; the hold is presentation-only.
 const view=(event='none')=>{
  const v=localSpadesView(session,prefs,event);
  if(!hold)return v;
  return {...v,phase:'playing',turn:null,legalCards:[],legalBids:[],capabilities:[],review:null,retainedReview:null,trick:hold.trick,winner:hold.winner,trickHold:true,event:'winner'};
 };
 const refresh=(event='none')=>binding.update(view(event));
 function play(command){
  if(command.type!=='play'){session.act(command);return;}
  const before=session.project(0),count=before.active.tricks.length;
  session.act(command);
  const after=session.project(0),tricks=after.active?.tricks??after.lastReview?.tricks??[];
  if(tricks.length!==count+1)return;
  const t=tricks.at(-1);
  hold={winner:t.winner,trick:t.plays.map(p=>({seat:p.seat,card:face(p.card)})),until:null};
 }
 function schedule(){
  cancel();if(!alive||!session)return;
  if(hold){
   const generation=epoch;
   // Start the hold clock after the completed-trick view has been rendered.
   if(hold.until===null){timer=w.setTimeout(()=>{timer=null;if(!alive||generation!==epoch)return;hold.until=w.performance.now()+TRICK_HOLD_MS;schedule();},0);return;}
   timer=w.setTimeout(()=>{timer=null;if(!alive||generation!==epoch)return;hold=null;refresh();schedule();},Math.max(0,Math.ceil(hold.until-w.performance.now())));
   return;
  }
  const v=session.project(0),turn=v.active?.turn;
  if(turn==null||turn===0)return;
  const generation=epoch;
  timer=w.setTimeout(async()=>{timer=null;if(!alive||generation!==epoch)return;
   try{
    session.assertCurrent();const current=session,seat=current.project(0).active?.turn;if(seat==null||seat===0)return;
    const projection=current.project(seat),level=prefs.difficulty;
    notice.textContent='Computer thinking ('+level+')…';
    const {command,diagnostics}=await ai.decide(projection,seat,level);
    if(!alive||generation!==epoch||session!==current)return;
    current.assertCurrent();const latest=current.project(seat);
    if(latest.matchId!==projection.matchId||latest.version!==projection.version||latest.active?.turn!==seat)throw Error('Computer decision became stale');
    play(command);host.dataset.spAiLevel=diagnostics.level;host.dataset.spAiWorlds=String(diagnostics.worlds);host.dataset.spAiRollouts=String(diagnostics.rolloutPlays);
    refresh(command.type==='play'?'place':'none');notice.textContent='Match saved locally.';schedule();
   }catch(e){if(alive&&generation===epoch)stop('Local match paused: '+e.message);}
  },v.phase==='playing'?COMPUTER_PLAY_MS:(prefs.reduced?0:280));
 }
 function start(replace=false){
  cancel();hold=null;binding?.dispose();
  try{
   storage=w.localStorage;prefs=readSpadesPreferences(storage);session=openSpadesLocal(storage,{replace});
   const v=localSpadesView(session,prefs,'deal');host.innerHTML=renderSpadesTabletop(v);
   binding=bindSpadesTabletop(host,{initialView:v,onPreferences:p=>{const previous=prefs.difficulty;prefs=saveSpadesPreferences(storage,p);if(previous!==prefs.difficulty)schedule();return prefs;},onLeave:()=>{dispose();w.location.assign('/games/spades');},onCommand:async c=>{
    if(hold)throw Error('Wait for the completed trick');
    cancel();try{
     const state=session.project(0);
     if(c.type==='rematch'){if(!state.canRematch)throw Error('Match not complete');session.assertCurrent();session=openSpadesLocal(storage,{replace:true});}
     else if(c.type==='advance'){if(!state.canAdvance)throw Error('Hand not complete');session.act({type:'advance'});}
     else if(c.type==='bid'||c.type==='play'){if(state.active?.turn!==0)throw Error('Not your turn');play(c.type==='bid'?{type:'bid',seat:0,bid:c.bid}:{type:'play',seat:0,card:c.cardId});}
     else throw Error('Local command unavailable');
     notice.textContent='Match saved locally.';schedule();return view(c.type==='advance'||c.type==='rematch'?'deal':c.type==='play'?'place':'none');
    }catch(e){stop('Local match paused: '+e.message);throw e;}
   }});
   notice.textContent='Match saved locally.';schedule();
  }catch(e){
   session=null;notice.textContent='Saved game could not be opened: '+e.message;
   host.innerHTML='<section class="sp-landing"><h1>Local Spades</h1><p>Your existing save has not been overwritten. Try reloading or explicitly replace it with a new match.</p><button type="button" data-sp-replace>Replace saved match</button> <a href="/games/spades">Return to overview</a></section>';
   host.querySelector('[data-sp-replace]').onclick=()=>{if(w.confirm('Discard the existing local save and start a new match?'))start(true);};
  }
 }
 function dispose(){alive=false;cancel();hold=null;ai.dispose();binding?.dispose();w.removeEventListener('storage',changed);}
 function changed(e){if(e.key===SAVE_KEY){stop('Saved match changed in another tab. Reload to resume.');}}
 root.querySelector('[data-sp-restart]').onclick=()=>{if(w.confirm('Discard the current saved match and start a new match?')){if(session){try{session.assertCurrent();}catch(e){stop(e.message);return;}}start(true);}};
 w.addEventListener('storage',changed);start();
 // Scoped offline cache; the local controller itself never requests a backend.
 if(w.location.pathname.startsWith('/games/spades/play/')&&w.navigator.serviceWorker){
  w.navigator.serviceWorker.register('/games/spades/play/sw.js',{scope:'/games/spades/play/'}).then(reg=>{const worker=reg.installing;if(worker)worker.addEventListener('statechange',()=>{if(worker.state==='redundant'&&!reg.active&&alive)offline.textContent='Offline cache unavailable. Play can continue while this page is loaded.';});return w.navigator.serviceWorker.ready;}).then(()=>{if(alive)offline.textContent='Offline assets ready — this page can be reopened without a connection.';}).catch(()=>{if(alive)offline.textContent='Offline cache unavailable. Play can continue while this page is loaded.';});
 }else offline.textContent='Local gameplay needs no backend. Open the local play link to prepare offline reloads.';
 return {dispose};
}
