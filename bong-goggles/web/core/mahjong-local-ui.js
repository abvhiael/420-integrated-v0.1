import {createLocalMahjong} from './mahjong-local.js';
import {renderMahjongTabletop,bindMahjongTabletop} from './mahjong-tabletop.js';
import {renderMahjongRules} from './mahjong-rules.js';
import {MAHJONG_LOGO} from './mahjong-art.js';
// Local routes are rendered before canonical service bootstrap, with no wallet dependency.
export function renderMahjongLocalRoute(root,w){
 const path=w.location.pathname.replace(/\/+$/,'');
 if(!/^\/games\/mahjong(?:\/(?:play|table|rules))?$/.test(path)){delete root.dataset.mjRoute;return false;}
 if(root.dataset.mjRoute===path&&root.querySelector('[data-mj-local-route]'))return true;
 root.dataset.mjRoute=path;root.dataset.state='ready';
 if(path.endsWith('/play')||path.endsWith('/table')){
  let storage=null;try{storage=w.localStorage;}catch{}
  const session=createLocalMahjong({storage});
  root.innerHTML='<main id="main-content" class="mj-fullscreen" aria-label="Mahjong" data-mj-local-route>'+renderMahjongTabletop()+'</main>';
  bindMahjongTabletop(root,{initialView:session.view(),onAction:c=>session.apply(c),onNext:n=>session.next(n),onRestart:()=>session.restart(),onLeave:()=>w.location.assign('/games/mahjong')});
 }else if(path.endsWith('/rules')){
  root.innerHTML='<main id="main-content" class="mj-fullscreen" data-mj-local-route><nav><a href="/games/mahjong">Overview</a> · <a href="/games/mahjong/play">Play local Mahjong</a></nav>'+renderMahjongRules()+'</main>';
  root.querySelector('[data-mj-print]').addEventListener('click',()=>w.print());
 }else root.innerHTML='<main id="main-content" class="mj-fullscreen" data-mj-local-route><section class="mj-rule-content"><img class="mj-logo" src="'+MAHJONG_LOGO+'" alt="Bonggoggles Mahjong"><h1>Four-player Mahjong</h1><p>Hong Kong Mahjong with four exclusive cannabis bonus tiles. Four human seats share a device. No wallet, authentication or backend is required. Your match is saved in this browser.</p><nav><a href="/games/mahjong/play">Start or resume local match</a> · <a href="/games/mahjong/rules">Illustrated rules</a> · <a href="/games">All games</a></nav><p>Computer opponents are not yet enabled.</p></section></main>';
 return true;
}
