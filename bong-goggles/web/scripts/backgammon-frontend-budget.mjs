// Explicit published Backgammon frontend allocation (BG-1 through BG-5).
// Art has its own pinned inventory; no shared files or arbitrary prefixes
// qualify for this allocation. Preserve all existing historical ceilings.
export const backgammonHistoricalCaps=Object.freeze({
 'core/backgammon-ui.js':2*1024,
 'core/backgammon-board.js':6*1024,
 'core/backgammon-interactive.js':10*1024,
 'core/backgammon-gameplay.js':12*1024,
 'core/backgammon-session.js':8*1024,
 'core/backgammon-runtime.js':6*1024,
 'core/classic-room-chat.js':6*1024,
});
export const backgammonHistoricalLimit=50*1024;
// BG-8.1 lifecycle growth is restricted to the three affected modules.
export const backgammonLifecycleCaps=Object.freeze({
 'core/backgammon-runtime.js':2*1024,
 'core/backgammon-session.js':2*1024,
 'core/backgammon-gameplay.js':1*1024,
});
export const backgammonLifecycleLimit=5*1024;
export const backgammonFrontendCaps=Object.freeze(Object.fromEntries(Object.entries(backgammonHistoricalCaps).map(([name,cap])=>[name,cap+(backgammonLifecycleCaps[name]??0)])));
export const backgammonFrontendLimit=backgammonHistoricalLimit+backgammonLifecycleLimit;
export function measureBackgammonFrontend(files,normalize){
 let bytes=0,lifecycleBytes=0;
 const paths=new Set(Object.keys(backgammonFrontendCaps));
 for(const [name,cap] of Object.entries(backgammonFrontendCaps)){
  const matches=files.filter(f=>normalize(f.path)===name);
  if(matches.length!==1||!Number.isSafeInteger(matches[0].size)||matches[0].size<1||matches[0].size>cap)throw Error('Backgammon frontend missing, duplicate or oversized: '+name);
  bytes+=matches[0].size;
  lifecycleBytes+=Math.max(0,matches[0].size-backgammonHistoricalCaps[name]);
 }
 if(lifecycleBytes>backgammonLifecycleLimit)throw Error('BG-8.1 lifecycle allocation exceeded: '+lifecycleBytes);
 if(bytes>backgammonFrontendLimit)throw Error('Backgammon frontend aggregate budget exceeded: '+bytes);
 return {bytes,paths};
}
