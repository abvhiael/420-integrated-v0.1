import {mountMahjongOnline} from './mahjong-network.js';
import {createLocalMahjong,MJ_LOCAL_KEY} from './mahjong-local.js';
import {createComputerMahjong} from './mahjong-computer-session.js';
import {createComputerWorker} from './mahjong-computer-runtime.js';
import {DIFFICULTIES} from './mahjong-computer.js';
import {openQualifiedMahjongOnline} from './mahjong-release.js';
const mounted=new WeakMap();
import {renderMahjongTabletop,bindMahjongTabletop} from './mahjong-tabletop.js';
import {renderMahjongRules} from './mahjong-rules.js';
import {MAHJONG_LOGO} from './mahjong-art.js';
// Local routes are rendered before canonical service bootstrap, with no wallet dependency.
export function renderMahjongLocalRoute(root,w){
 const path=w.location.pathname.replace(/\/+$/,'');const params=new URLSearchParams(w.location.search),requested=params.get('difficulty'),key=path+w.location.search;const prior=mounted.get(root);if(prior&&prior.key!==key){prior.dispose();mounted.delete(root);}
 if(!/^\/games\/mahjong(?:\/(?:play|table|rules))?$/.test(path)){delete root.dataset.mjRoute;return false;}
 if(root.dataset.mjRoute===key&&root.querySelector('[data-mj-local-route]'))return true;
 root.dataset.mjRoute=key;root.dataset.state='ready';
 if(path.endsWith('/play')&&params.get('mode')==='online'){mounted.set(root,{key,dispose:openQualifiedMahjongOnline(root,w,params,mountMahjongOnline)});return true;}
 if(path.endsWith('/play')||path.endsWith('/table')){
  let storage=null;try{storage=w.localStorage;}catch{}
  let legacy=false;try{legacy=!!storage?.getItem(MJ_LOCAL_KEY);}catch{}const manual=params.get('mode')==='human'||(!requested&&(path.endsWith('/table')||legacy));const difficulty=DIFFICULTIES.includes(requested)?requested:'medium';const session=manual?createLocalMahjong({storage}):createComputerMahjong(difficulty,{storage});
  root.innerHTML='<main id="main-content" class="mj-fullscreen" aria-label="Mahjong" data-mj-local-route>'+renderMahjongTabletop()+'</main>';
  let alive=true,timer=null,epoch=0;const worker=manual?null:createComputerWorker({makeWorker:()=>new w.Worker(new URL('./mahjong-computer-worker.js',import.meta.url),{type:'module'})});
  const stop=()=>{epoch++;if(timer!==null)w.clearTimeout(timer);timer=null;worker?.cancel();};
  const resume=e=>{if(e.persisted){alive=true;schedule();}};const hide=e=>{if(e.persisted){alive=false;stop();}else dispose();};const dispose=()=>{alive=false;stop();w.removeEventListener('pagehide',hide);w.removeEventListener('pageshow',resume);};
  const schedule=()=>{if(!alive||manual||timer!==null||!session.request())return;const generation=epoch;timer=w.setTimeout(async()=>{timer=null;if(!alive||generation!==epoch||!root.querySelector('[data-mj-local-route]'))return;const req=session.request();if(!req)return;const c=await worker.decide(req.observation,difficulty,req.seed);if(!alive||generation!==epoch||!c)return;try{if(session.applyComputer(req,c))binding.update(session.view());}catch{binding.update({...session.view(),status:'Computer turn stopped. Reload to recover the saved match.'});return;}schedule();},80);};
  const transition=fn=>{stop();const v=fn();schedule();return v;};
  const binding=bindMahjongTabletop(root,{initialView:session.view(),onAction:c=>transition(()=>session.apply(c)),onNext:n=>transition(()=>session.next(n)),onRestart:()=>transition(()=>session.restart()),onLeave:()=>{dispose();w.location.assign('/games/mahjong');}});
  mounted.set(root,{key,dispose});w.addEventListener('pagehide',hide);w.addEventListener('pageshow',resume);schedule();
 }else if(path.endsWith('/rules')){
  root.innerHTML='<main id="main-content" class="mj-fullscreen" data-mj-local-route><nav><a href="/games/mahjong">Overview</a> · <a href="/games/mahjong/play">Play local Mahjong</a></nav>'+renderMahjongRules()+'</main>';
  root.querySelector('[data-mj-print]').addEventListener('click',()=>w.print());
 }else root.innerHTML='<main id="main-content" class="mj-fullscreen" data-mj-local-route><section class="mj-rule-content"><img class="mj-logo" src="'+MAHJONG_LOGO+'" alt="Bonggoggles Mahjong"><h1>Four-player Mahjong</h1><p>Hong Kong Mahjong with four exclusive cannabis bonus tiles. Play against three computer opponents or share the device with three other people. No wallet, authentication or backend is required. Your match is saved in this browser.</p><nav><a href="/games/mahjong/play?difficulty=easy">Easy</a> · <a href="/games/mahjong/play?difficulty=medium">Medium</a> · <a href="/games/mahjong/play?difficulty=hard">Hard</a> · <a href="/games/mahjong/play?mode=human">Four human seats</a> · <a href="/games/mahjong/play?mode=online">Online matches (service readiness required)</a> · <a href="/games/mahjong/rules">Illustrated rules</a> · <a href="/games">All games</a></nav><p>Easy: straightforward matching. Medium: hand efficiency and scoring. Hard: tile availability, defensive play and advanced hand evaluation. Each mode saves separately.</p></section></main>';
 return true;
}
