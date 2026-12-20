import {bindGoTabletop} from './go-tabletop.js';
import {GO_BOT_LEVELS,GO_BOT_PACE} from './go-bot-config.js';
let mounted=null,dispose=null;
const route=win=>win.location.pathname.replace(/\/+$/,'')==='/games/go/table'&&new URLSearchParams(win.location.search).get('practice')==='1';
export function preserveGoPractice(root,win=window){return route(win)&&!!mounted?.isConnected&&root.contains(mounted)}
export function bindGoPractice(root,win=window){
 const host=route(win)?root.querySelector('[data-go-tabletop]'):null;if(host===mounted)return !!host;
 dispose?.();dispose=null;mounted=host;if(!host)return false;
 dispose=mountGoPractice(root,host,win);return true;
}
export function mountGoPractice(root,host,win=window){
 const doc=host.ownerDocument,header=host.querySelector('.go-header'),setup=doc.createElement('section');
 setup.className='go-practice-setup';setup.innerHTML='<label>Opponent <select data-go-level><option value="easy">Easy — Apprentice</option><option value="medium">Medium — Adept</option><option value="hard">Hard — Master</option></select></label> <label>Your colour <select data-go-human><option value="1">Black (first)</option><option value="2">White (second)</option></select></label> <button type="button" data-go-start>Start / restart</button> <button type="button" data-go-retry hidden>Retry</button> <p role="status" data-go-practice-status>Choose a computer opponent. No wallet needed.</p>';
 header.querySelector('span').textContent='Local computer practice · Japanese rules foundation';header.after(setup);
 const status=setup.querySelector('[data-go-practice-status]'),retry=setup.querySelector('[data-go-retry]'),feedback=host.querySelector('[data-go-feedback]');
 feedback.textContent='Select a difficulty and colour to begin.';
 const controls=doc.createElement('div');controls.className='go-actions';controls.hidden=true;
 controls.innerHTML='<label>Mark group <select data-go-mark><option value="dead">Dead / living toggle</option><option value="seki">Seki toggle</option></select></label> <button type="button" data-go-phase="accept">Accept score</button> <button type="button" data-go-phase="confirm-start">Confirm dispute</button> <button type="button" data-go-phase="confirm-end">End confirmation</button> <button type="button" data-go-phase="resume">Resume play</button> <button type="button" data-go-phase="noresult">Agree no result</button> <button type="button" data-go-phase="confirm-ko-pass">Pass specific ko</button>';
 host.querySelector('.go-actions').after(controls);
 let worker=null,timer=null,watchdog=null,generation=0,seq=0,busy=false,view=null,config=null,dead=false,pendingType=null,committedHistory=null;
 const empty={stones:Array(361).fill(null),turn:'Black',captures:{Black:0,White:0},move:0,last:null,legal:[],clocks:{Black:'Untimed',White:'Untimed'},komi:'6.5',phase:'setup',status:'Choose your opponent'};
 const table=bindGoTabletop(root,{initialView:empty,onAction:a=>humanAction(a)});
 function stop(){generation++;if(timer!==null)win.clearTimeout(timer);if(watchdog!==null)win.clearTimeout(watchdog);timer=watchdog=null;worker?.terminate();worker=null;busy=false}
 function report(t){status.textContent=t;feedback.textContent=t}
 function fail(t){stop();retry.hidden=!config;report(t+' — retry from last confirmed position or start a new match.')}
 function send(type,extra={}){
  if(dead||!host.isConnected||!worker||busy)return;busy=true;pendingType=type;const id=++seq,epoch=generation;const active=view?.phase==='active';
  // Active AI has a per-level wall cap. Canonical GO-3 scoring/replay
  // can take longer; it still runs off-thread and has a finite watchdog.
  const ms=type==='computer'&&active?GO_BOT_LEVELS[config.level].ms:180000;
  watchdog=win.setTimeout(()=>{if(epoch===generation&&busy)fail('Decision time limit reached')},ms);
  worker.postMessage({id,type,...extra});
 }
 function update(v){view=v;committedHistory=v.history;table.update(v);controls.hidden=!['scoring','confirmation','cycle'].includes(v.phase);
  for(const b of controls.querySelectorAll('[data-go-phase]')){const a=b.dataset.goPhase;b.hidden=v.phase==='scoring'?!['accept','confirm-start','resume'].includes(a):v.phase==='confirmation'?!['confirm-end','confirm-ko-pass'].includes(a):!['noresult','resume'].includes(a);b.disabled=!v.humanCanAct&&a!=='resume'&&a!=='confirm-end'}
  controls.querySelector('[data-go-mark]').disabled=v.phase!=='scoring';
  report(v.phase==='finished'?v.status+' · Black '+v.scores[0]/2+' / White '+v.scores[1]/2:v.botDue?'Computer '+config.level+' is thinking…':v.phase==='scoring'?v.status+' · Black '+v.scores[0]/2+' / White '+v.scores[1]/2:v.status);
  if(v.botDue){const epoch=generation;timer=win.setTimeout(()=>{timer=null;if(epoch===generation&&host.isConnected)send('computer')},GO_BOT_PACE)}
 }
 function start(history=null){stop();committedHistory=history;retry.hidden=true;view=null;table.update(empty);try{worker=new win.Worker(new URL('./go-bot-worker.js',import.meta.url),{type:'module'})}catch{fail('Computer worker unavailable');return}
  const epoch=generation;worker.onmessage=e=>{if(epoch!==generation||e.data?.id!==seq)return;if(!host.isConnected){stop();return}win.clearTimeout(watchdog);watchdog=null;busy=false;if(e.data.error){if(pendingType==='human'){report(e.data.error);return}fail(e.data.error);return}update(e.data.view)};
  worker.onerror=()=>{if(epoch===generation)fail('Computer worker failed')};send('start',{...config,history});
 }
 function humanAction(a){
  if(a.type==='options'){setup.querySelector('[data-go-level]').focus();return}
  if(a.type==='review'){report(view?'Move '+view.move+' · '+view.status:'No match started');return}
  if(!view||view.phase==='finished'||busy||view.botDue||timer!==null){report(view?'Wait for the computer or start a new game.':'Start a match first.');return}
  let type=a.type,point=a.index;if(type==='score'){if(view.phase!=='scoring'){report('Pass consecutively to enter scoring.');return}type='accept'}
  if(type==='place'&&view.phase==='confirmation')type='confirm-place';
  if(type==='pass'&&view.phase==='confirmation')type='confirm-pass';
  if(type==='dead')type=controls.querySelector('[data-go-mark]').value;
  if(type==='resign'&&!win.confirm('Resign this local match?'))return;
  if(type==='confirm-ko-pass'){const bans=view.confirmationBans;if(!bans.length){report('No specific ko pass is required.');return}point=bans[0]}
  const action={type,actor:config.human};if(point!==undefined)action.point=point;send('human',{action});
 }
 setup.querySelector('[data-go-start]').onclick=()=>{if(view&&view.phase!=='finished'&&!win.confirm('Start a new local match?'))return;config={level:setup.querySelector('[data-go-level]').value,human:Number(setup.querySelector('[data-go-human]').value),seed:win.crypto.getRandomValues(new Uint32Array(1))[0]};start()};
 retry.onclick=()=>start(committedHistory);
 for(const b of controls.querySelectorAll('[data-go-phase]'))b.onclick=()=>humanAction({type:b.dataset.goPhase});
 const leave=()=>{dead=true;stop()};win.addEventListener('pagehide',leave,{once:true});
 return ()=>{leave();win.removeEventListener('pagehide',leave)};
}
