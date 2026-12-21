import {bindGoTabletop,goPoint} from './go-tabletop.js';
import {openGoReview} from './go-review.js';
import {GO_LOCAL_KEY,validateGoSetup,newGoSeries,recordGoView,nextGoRound,seriesScore,clockRemaining,readGoStore,saveGoStore} from './go-session.js';
import {GO_BOT_LEVELS,GO_BOT_PACE} from './go-bot-config.js';
let mounted=null,dispose=null;
const route=win=>{const p=win.location.pathname.replace(/\/+$/,'');return !new URLSearchParams(win.location.search).has('session')&&(p==='/games/go/play'||p==='/games/go/table'&&new URLSearchParams(win.location.search).get('practice')==='1')};
export function preserveGoPractice(root,win=window){return route(win)&&!!mounted?.isConnected&&root.contains(mounted)}
export function bindGoPractice(root,win=window){
 const host=route(win)?root.querySelector('[data-go-tabletop]'):null;if(host===mounted)return !!host;
 dispose?.();dispose=null;mounted=host;if(!host)return false;
 dispose=mountGoPractice(root,host,win);return true;
}
export function mountGoPractice(root,host,win=window){
 const doc=host.ownerDocument,header=host.querySelector('.go-header'),setup=doc.createElement('section');
 setup.className='go-practice-setup';setup.innerHTML='<label>Opponent <select data-go-level><option value="easy">Easy — Apprentice</option><option value="medium">Medium — Adept</option><option value="hard">Hard — Master</option></select></label> <label>Your colour <select data-go-human><option value="1">Black</option><option value="2">White</option><option value="random">Random</option></select></label> <label>Handicap <select data-go-handicap><option value="0">Standard</option><option value="2">2 stones</option><option value="3">3 stones</option><option value="4">4 stones</option><option value="5">5 stones</option><option value="6">6 stones</option><option value="7">7 stones</option><option value="8">8 stones</option><option value="9">9 stones</option></select></label> <label>Clock per colour <select data-go-time><option value="0">Untimed</option><option value="60000">1 minute</option><option value="300000">5 minutes</option><option value="600000">10 minutes</option><option value="1200000">20 minutes</option><option value="1800000">30 minutes</option></select></label> <label>Match <select data-go-best><option value="1">Best of 1</option><option value="3">Best of 3</option><option value="5">Best of 5</option></select></label> <button type="button" data-go-start>New game</button> <button type="button" data-go-next hidden>Next game</button> <button type="button" data-go-rematch hidden>Rematch</button> <button type="button" data-go-history>Local history</button> <p>Black receives handicap stones; White plays first in handicap games. Clocks continue during refresh or absence.</p> <p data-go-series>Browser-local match</p> <button type="button" data-go-retry hidden>Retry</button> <p role="status" data-go-practice-status>Choose a computer opponent. No wallet needed.</p>';
 header.querySelector('span').textContent='Browser-local Go · No wallet or 420ID';header.after(setup);host.querySelector('.go-chat-log').textContent='Computer practice is offline. Room chat is visible but not connected; no messages are sent.';host.querySelector('.go-chat input').placeholder='Online chat requires a room';
 const status=setup.querySelector('[data-go-practice-status]'),retry=setup.querySelector('[data-go-retry]'),feedback=host.querySelector('[data-go-feedback]');
 feedback.textContent='Select a difficulty and colour to begin.';
 const controls=doc.createElement('div');controls.className='go-actions';controls.hidden=true;
 controls.innerHTML='<label>Mark group <select data-go-mark><option value="dead">Dead / living toggle</option><option value="seki">Seki toggle</option></select></label> <button type="button" data-go-phase="accept">Accept score</button> <button type="button" data-go-phase="confirm-start">Confirm dispute</button> <button type="button" data-go-phase="confirm-end">End confirmation</button> <button type="button" data-go-phase="resume">Resume play</button> <button type="button" data-go-phase="noresult">Agree no result</button> <button type="button" data-go-phase="confirm-ko-pass">Pass specific ko</button>';
 host.querySelector('.go-actions').after(controls);
 let worker=null,timer=null,watchdog=null,generation=0,seq=0,busy=false,view=null,config=null,dead=false,pendingType=null,committedHistory=null,store={version:2,current:null,past:[]},storageOK=true;
 try{store=readGoStore(win.localStorage)}catch{storageOK=false}
 const save=()=>{if(!storageOK)return;try{saveGoStore(win.localStorage,store)}catch{storageOK=false}};
 const localNotice=()=>storageOK?'':' · Local storage unavailable; this match may not survive refresh.';
 const selectConfig=c=>{for(const [key,val] of Object.entries({level:c.level,human:c.human,handicap:c.handicap,time:c.clock,best:c.bestOf}))setup.querySelector('[data-go-'+key+']').value=String(val)};
 const seriesLabel=setup.querySelector('[data-go-series]'),next=setup.querySelector('[data-go-next]'),rematch=setup.querySelector('[data-go-rematch]');
 const archive=()=>{if(store.current&&store.current.results.length)store.past=[store.current,...store.past.filter(s=>s.id!==store.current.id)].slice(0,10)};
 function showHistory(all=false){const dialog=host.querySelector('[data-go-dialog]'),body=host.querySelector('[data-go-dialog-body]');host.querySelector('[data-go-dialog-title]').textContent=all?'Browser-local history (not authenticated online history)':'Current game move history';body.replaceChildren();const add=t=>{const p=doc.createElement('p');p.textContent=t;body.append(p)};const list=all?[store.current,...store.past].filter(Boolean):[store.current].filter(Boolean);if(!list.length)add('No local games recorded.');for(const s of list){const sc=seriesScore(s);add('Best of '+s.config.bestOf+' · '+s.config.level+' · '+sc.human+'–'+sc.computer+' ('+sc.draws+' draws)');for(const r of s.results)add('Game '+r.round+': '+(r.winner===0?'Draw':r.winner===s.config.human?'You won':'Computer won')+' · '+r.reason);const rounds=all?[...s.results,...(s.results.length<s.round?[{round:s.round,history:s.history}]:[])]:[{round:s.round,history:s.history}];for(const r of rounds){const details=doc.createElement('details'),label=doc.createElement('summary'),ol=doc.createElement('ol');details.open=!all;label.textContent='Game '+r.round+' · '+r.history.length+' journal actions';for(const a of r.history){const li=doc.createElement('li');li.textContent=(a.actor===1?'Black':'White')+' '+a.type+(a.point===undefined?'':' '+goPoint(a.point).label);ol.append(li)}const review=doc.createElement('button');review.type='button';review.textContent='Review game '+r.round;review.onclick=()=>{const result=s.results.find(x=>x.round===r.round);const record={config:{handicap:s.config.handicap,clock:s.config.clock},history:r.history,terminal:result?{winner:result.winner,reason:result.reason,scores:result.scores}:null};dialog.close();win.setTimeout(()=>openGoReview(host,record,win),0)};details.append(label,ol,review);body.append(details)}}dialog.showModal()}
 function displayClocks(){if(!view||!view.clock)return;const r=clockRemaining(view.remaining,view.activeColor,view.phase,view.anchor,Date.now());for(const [i,c] of ['Black','White'].entries()){const seconds=Math.ceil(r[i]/1000);host.querySelector('[data-go-clock="'+c+'"]').textContent=Math.floor(seconds/60)+':'+String(seconds%60).padStart(2,'0')}if(view.phase==='active'&&r[view.activeColor-1]===0&&!busy){if(timer!==null){win.clearTimeout(timer);timer=null}send('tick')}}
 const clockTimer=win.setInterval(displayClocks,200);
 const empty={stones:Array(361).fill(null),turn:'Black',captures:{Black:0,White:0},move:0,last:null,legal:[],clocks:{Black:'Untimed',White:'Untimed'},komi:'6.5',phase:'setup',status:'Choose your opponent'};
 const table=bindGoTabletop(root,{initialView:empty,onAction:a=>humanAction(a)});
 function stop(){generation++;if(timer!==null)win.clearTimeout(timer);if(watchdog!==null)win.clearTimeout(watchdog);timer=watchdog=null;worker?.terminate();worker=null;busy=false}
 function report(t){status.textContent=t+localNotice();feedback.textContent=t}
 function fail(t){stop();retry.hidden=!config;report(t+' — retry from last confirmed position or start a new match.')}
 function send(type,extra={}){
  if(dead||!host.isConnected||!worker||busy)return;busy=true;pendingType=type;const id=++seq,epoch=generation;const active=view?.phase==='active';
  // Active AI has a per-level wall cap. Canonical GO-3 scoring/replay
  // can take longer; it still runs off-thread and has a finite watchdog.
  const ms=type==='computer'&&active?GO_BOT_LEVELS[config.level].ms:180000;
  watchdog=win.setTimeout(()=>{if(epoch===generation&&busy)fail('Decision time limit reached')},ms);
  worker.postMessage({id,type,...extra});
 }
 function update(v){if(timer!==null){win.clearTimeout(timer);timer=null}view=v;committedHistory=v.history;store.current=recordGoView(store.current,v);save();table.update(v);displayClocks();const sc=seriesScore(store.current);seriesLabel.textContent='Browser-local · Game '+store.current.round+' of '+config.bestOf+' · You '+sc.human+' / Computer '+sc.computer+' · Draws '+sc.draws+(sc.over?' · Match: '+sc.winner:'');next.hidden=v.phase!=='finished'||sc.over;rematch.hidden=v.phase!=='finished';controls.hidden=!['scoring','confirmation','cycle'].includes(v.phase);
  for(const b of controls.querySelectorAll('[data-go-phase]')){const a=b.dataset.goPhase;b.hidden=v.phase==='scoring'?!['accept','confirm-start','resume'].includes(a):v.phase==='confirmation'?!['confirm-end','confirm-ko-pass'].includes(a):!['noresult','resume'].includes(a);b.disabled=(a==='accept'&&v.accepted[config.human-1])||(!v.humanCanAct&&a!=='resume'&&a!=='confirm-end')}
  controls.querySelector('[data-go-mark]').disabled=v.phase!=='scoring';
  report(v.phase==='finished'?v.status+' · Black '+v.scores[0]/2+' / White '+v.scores[1]/2:v.botDue?'Computer '+config.level+' is thinking…':v.phase==='scoring'?v.status+' · Black '+v.scores[0]/2+' / White '+v.scores[1]/2:v.status);
  if(v.botDue&&!busy){const epoch=generation;timer=win.setTimeout(()=>{timer=null;if(epoch===generation&&host.isConnected)send('computer')},GO_BOT_PACE)}
 }
 function start(history=null){stop();committedHistory=history;retry.hidden=true;next.hidden=true;rematch.hidden=true;view=null;table.update(empty);for(const [i,c] of ['Black','White'].entries())host.querySelector('.go-seat[aria-label="'+c+' player"] strong').textContent=c+' · '+(i+1===config.human?'You':'Computer');try{worker=new win.Worker(new URL('./go-bot-worker.js',import.meta.url),{type:'module'})}catch{fail('Computer worker unavailable');return}
  const epoch=generation;worker.onmessage=e=>{if(epoch!==generation||e.data?.id!==seq)return;if(!host.isConnected){stop();return}win.clearTimeout(watchdog);watchdog=null;busy=false;if(e.data.error){if(pendingType==='human'){const old=view;if(old)update(old);report(e.data.error);return}fail(e.data.error);return}update(e.data.view)};
  worker.onerror=()=>{if(epoch===generation)fail('Computer worker failed')};send('start',{...config,seed:(config.seed+store.current.round-1)>>>0,history,anchor:store.current.anchor,priorResults:store.current.results.slice(0,store.current.round-1)});
 }
 function humanAction(a){
  if(a.type==='options'){setup.querySelector('[data-go-level]').focus();return}
  if(a.type==='review'){if(!view||!config){report('Start a match first.');return}openGoReview(host,{config:{handicap:config.handicap,clock:config.clock},history:view.history,terminal:view.phase==='finished'?{winner:view.winner,reason:view.reason,scores:view.scores}:null},win);return}
  if(!view||view.phase==='finished'||busy||((view.botDue||timer!==null)&&view.phase!=='scoring'&&a.type!=='resign')){report(view?'Wait for the computer or start a new game.':'Start a match first.');return}
  let type=a.type,point=a.index;if(type==='score'){if(view.phase!=='scoring'){report('Pass consecutively to enter scoring.');return}type='accept'}
  if(type==='place'&&view.phase==='confirmation')type='confirm-place';
  if(type==='pass'&&view.phase==='confirmation')type='confirm-pass';
  if(type==='dead')type=controls.querySelector('[data-go-mark]').value;
  if(type==='resign'&&!win.confirm('Resign this local game?'))return;if(type==='resign'&&timer!==null){win.clearTimeout(timer);timer=null}
  if(type==='confirm-ko-pass'){const bans=view.confirmationBans;if(!bans.length){report('No specific ko pass is required.');return}point=bans[0]}
  if(view.phase==='scoring'&&timer!==null){win.clearTimeout(timer);timer=null}const action={type,actor:config.human};if(point!==undefined)action.point=point;send('human',{action});
 }
 function begin(c){archive();config=validateGoSetup(c);store.current=newGoSeries(config,win.crypto.randomUUID());save();selectConfig(config);start()}
 setup.querySelector('[data-go-start]').onclick=()=>{if(view&&view.phase!=='finished'&&!win.confirm('Start a new local match?'))return;const seed=win.crypto.getRandomValues(new Uint32Array(1))[0],h=setup.querySelector('[data-go-human]').value;begin({level:setup.querySelector('[data-go-level]').value,human:h==='random'?1+(seed%2):Number(h),seed,handicap:Number(setup.querySelector('[data-go-handicap]').value),clock:Number(setup.querySelector('[data-go-time]').value),bestOf:Number(setup.querySelector('[data-go-best]').value)})};
 next.onclick=()=>{store.current=nextGoRound(store.current);save();start()};rematch.onclick=()=>{if(!seriesScore(store.current).over&&!win.confirm('End this series and start a rematch?'))return;begin({...config,seed:win.crypto.getRandomValues(new Uint32Array(1))[0]})};setup.querySelector('[data-go-history]').onclick=()=>showHistory(true);
 retry.onclick=()=>start(committedHistory);
 for(const b of controls.querySelectorAll('[data-go-phase]'))b.onclick=()=>humanAction({type:b.dataset.goPhase});
 const conflict=e=>{if(e.key===GO_LOCAL_KEY){stop();dead=true;report('Local match changed in another tab. Reload to resume.')}};win.addEventListener('storage',conflict);
 const leave=()=>{dead=true;win.clearInterval(clockTimer);stop()};win.addEventListener('pagehide',leave,{once:true});
 if(store.current){config=store.current.config;selectConfig(config);start(store.current.history)}else if(!storageOK)report('Saved local record unavailable. A new match can still be played.');
 return ()=>{leave();win.removeEventListener('pagehide',leave);win.removeEventListener('storage',conflict)};
}
