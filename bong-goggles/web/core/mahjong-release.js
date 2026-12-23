// The guest table never depends on the account service. Only the canonical
// production site may open authenticated online play after exact live readiness.
export const MAHJONG_RELEASE_EVIDENCE='mj10:a368cc580670a6e07aeea278cd52b435eb09bf9e:f0e6f4625e5c673c17ecd61ddec5e8c9a995ae4c:d93a159a74e08ced2f2595b3838f1f449df022a3';
export const MAHJONG_RULESET_BLOB='d93a159a74e08ced2f2595b3838f1f449df022a3';
export function qualifiedMahjongReadiness(r){return r?.ready===true&&r.mahjongProduction===true&&r.workerReady===true&&r.rulesetBlob===MAHJONG_RULESET_BLOB&&r.releaseAuthorization===MAHJONG_RELEASE_EVIDENCE&&/^go1\.26\.(?:1[2-9]|[2-9]\d|\d{3,})$/.test(r.toolchain??'');}
export function openQualifiedMahjongOnline(root,w,params,mount){
 // Restricted localhost/loopback acceptance retains its existing backend gate.
 if(['localhost','127.0.0.1','[::1]'].includes(w.location.hostname))return mount(root,w,params);
 let alive=true,dispose=null;const controller=new AbortController();
 const show=text=>{root.innerHTML='<main class="mj-fullscreen" data-mj-local-route><section class="mj-rule-content"><h1>Online Mahjong</h1><p data-mj-online-readiness role="status"></p><a href="/games/mahjong">Play local Mahjong</a></section></main>';root.querySelector('[data-mj-online-readiness]').textContent=text;};
 show('Checking authenticated multiplayer readiness…');
 const fail=()=>{if(alive)show('Online Mahjong is not available yet. Wallet-free local gameplay remains available.');};
 if(w.location.hostname!=='bonggoggles.420integrated.org'){fail();return ()=>{alive=false;controller.abort();};}
 const timer=w.setTimeout(()=>controller.abort(),6000);
 w.fetch('/social-api/mahjong-readiness',{cache:'no-store',credentials:'same-origin',signal:controller.signal}).then(r=>r.ok?r.json():null).then(r=>{if(!alive)return;if(!qualifiedMahjongReadiness(r)){fail();return;}dispose=mount(root,w,params);}).catch(fail).finally(()=>w.clearTimeout(timer));
 return ()=>{alive=false;controller.abort();w.clearTimeout(timer);dispose?.();};
}
