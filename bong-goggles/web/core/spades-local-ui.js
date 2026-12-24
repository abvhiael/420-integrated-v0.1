import {openSpadesLocal,readSpadesPreferences,saveSpadesPreferences,localSpadesView,spadesPracticeCommand,SAVE_KEY} from './spades-local.js';
import {renderSpadesTabletop,bindSpadesTabletop} from './spades-tabletop.js';
export function mountSpadesLocal(root,w=window){
 let session,prefs,binding,timer=null,alive=true,storage;
 root.innerHTML='<main id="main-content" data-sp-route class="sp-fullscreen"><div class="sp-mode"><p data-sp-save-status role="status"></p><button type="button" data-sp-restart>Start new match</button></div><div data-sp-local-host></div><p class="sp-mode" data-sp-offline-status role="status">Preparing offline assets…</p></main>';
 const host=root.querySelector('[data-sp-local-host]'),notice=root.querySelector('[data-sp-save-status]'),offline=root.querySelector('[data-sp-offline-status]');
 const cancel=()=>{if(timer!==null){w.clearTimeout(timer);timer=null;}};
 const stop=msg=>{cancel();notice.textContent=msg;};
 const refresh=(event='none')=>binding.update(localSpadesView(session,prefs,event));
 function schedule(){
  cancel();if(!alive||!session)return;
  const v=session.project(0),turn=v.active?.turn;
  if(turn==null||turn===0)return;
  timer=w.setTimeout(()=>{timer=null;if(!alive)return;
   try{session.assertCurrent();const before=session.project(0),seat=before.active?.turn;if(seat==null||seat===0)return;const c=spadesPracticeCommand(session.project(seat),seat);session.act(c);refresh(c.type==='play'?'place':'none');notice.textContent='Match saved locally.';schedule();}
   catch(e){stop('Local match paused: '+e.message);}
  },prefs.reduced?0:280);
 }
 function start(replace=false){
  cancel();binding?.dispose();
  try{
   storage=w.localStorage;prefs=readSpadesPreferences(storage);session=openSpadesLocal(storage,{replace});
   const v=localSpadesView(session,prefs,'deal');host.innerHTML=renderSpadesTabletop(v);
   binding=bindSpadesTabletop(host,{initialView:v,onPreferences:p=>{prefs=saveSpadesPreferences(storage,p);return prefs;},onLeave:()=>{dispose();w.location.assign('/games/spades');},onCommand:async c=>{
    cancel();try{
     const state=session.project(0);
     if(c.type==='rematch'){if(!state.canRematch)throw Error('Match not complete');session.assertCurrent();session=openSpadesLocal(storage,{replace:true});}
     else if(c.type==='advance'){if(!state.canAdvance)throw Error('Hand not complete');session.act({type:'advance'});}
     else if(c.type==='bid'||c.type==='play'){if(state.active?.turn!==0)throw Error('Not your turn');session.act(c.type==='bid'?{type:'bid',seat:0,bid:c.bid}:{type:'play',seat:0,card:c.cardId});}
     else throw Error('Local command unavailable');
     notice.textContent='Match saved locally.';schedule();return localSpadesView(session,prefs,c.type==='advance'||c.type==='rematch'?'deal':c.type==='play'?'place':'none');
    }catch(e){stop('Local match paused: '+e.message);throw e;}
   }});
   notice.textContent='Match saved locally.';schedule();
  }catch(e){
   session=null;notice.textContent='Saved game could not be opened: '+e.message;
   host.innerHTML='<section class="sp-landing"><h1>Local Spades</h1><p>Your existing save has not been overwritten. Try reloading or explicitly replace it with a new match.</p><button type="button" data-sp-replace>Replace saved match</button> <a href="/games/spades">Return to overview</a></section>';
   host.querySelector('[data-sp-replace]').onclick=()=>{if(w.confirm('Discard the existing local save and start a new match?'))start(true);};
  }
 }
 function dispose(){alive=false;cancel();binding?.dispose();w.removeEventListener('storage',changed);}
 function changed(e){if(e.key===SAVE_KEY){stop('Saved match changed in another tab. Reload to resume.');}}
 root.querySelector('[data-sp-restart]').onclick=()=>{if(w.confirm('Discard the current saved match and start a new match?')){if(session){try{session.assertCurrent();}catch(e){stop(e.message);return;}}start(true);}};
 w.addEventListener('storage',changed);start();
 // Scoped offline cache; the local controller itself never requests a backend.
 if(w.location.pathname.startsWith('/games/spades/play/')&&w.navigator.serviceWorker){
  w.navigator.serviceWorker.register('/games/spades/play/sw.js',{scope:'/games/spades/play/'}).then(reg=>{const worker=reg.installing;if(worker)worker.addEventListener('statechange',()=>{if(worker.state==='redundant'&&!reg.active&&alive)offline.textContent='Offline cache unavailable. Play can continue while this page is loaded.';});return w.navigator.serviceWorker.ready;}).then(()=>{if(alive)offline.textContent='Offline assets ready — this page can be reopened without a connection.';}).catch(()=>{if(alive)offline.textContent='Offline cache unavailable. Play can continue while this page is loaded.';});
 }else offline.textContent='Local gameplay needs no backend. Open the local play link to prepare offline reloads.';
 return {dispose};
}
