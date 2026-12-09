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
// BG-8.3: dedicated history module and bounded runtime integration.
export const backgammonHistoryCaps=Object.freeze({'core/backgammon-history.js':6*1024,'core/backgammon-runtime.js':1*1024});
export const backgammonHistoryLimit=7*1024;
export const backgammonStatisticsCaps=Object.freeze({'core/backgammon-statistics.js':5*1024,'core/backgammon-runtime.js':1*1024});
export const backgammonStatisticsLimit=6*1024;
export const backgammonFrontendCaps=Object.freeze(Object.fromEntries(Object.entries({...backgammonHistoricalCaps,'core/backgammon-history.js':0,'core/backgammon-statistics.js':0}).map(([name,cap])=>[name,cap+(backgammonLifecycleCaps[name]??0)+(backgammonHistoryCaps[name]??0)+(backgammonStatisticsCaps[name]??0)])));
export const backgammonFrontendLimit=backgammonHistoricalLimit+backgammonLifecycleLimit+backgammonHistoryLimit+backgammonStatisticsLimit;
export function measureBackgammonFrontend(files,normalize){
 let bytes=0,lifecycleBytes=0,historyBytes=0,statisticsBytes=0;
 const paths=new Set(Object.keys(backgammonFrontendCaps));
 for(const [name,cap] of Object.entries(backgammonFrontendCaps)){
  const matches=files.filter(f=>normalize(f.path)===name);
  if(matches.length!==1||!Number.isSafeInteger(matches[0].size)||matches[0].size<1||matches[0].size>cap)throw Error('Backgammon frontend missing, duplicate or oversized: '+name);
  bytes+=matches[0].size;
  const growth=Math.max(0,matches[0].size-(backgammonHistoricalCaps[name]??0));
  lifecycleBytes+=Math.min(growth,backgammonLifecycleCaps[name]??0);
  const remainder=Math.max(0,growth-(backgammonLifecycleCaps[name]??0));
  historyBytes+=Math.min(remainder,backgammonHistoryCaps[name]??0);
  statisticsBytes+=Math.max(0,remainder-(backgammonHistoryCaps[name]??0));
 }
 if(lifecycleBytes>backgammonLifecycleLimit)throw Error('BG-8.1 lifecycle allocation exceeded: '+lifecycleBytes);
 if(historyBytes>backgammonHistoryLimit)throw Error('BG-8.3 history allocation exceeded: '+historyBytes);
 if(statisticsBytes>backgammonStatisticsLimit)throw Error('BG-8.4 statistics allocation exceeded: '+statisticsBytes);
 if(bytes>backgammonFrontendLimit)throw Error('Backgammon frontend aggregate budget exceeded: '+bytes);
 return {bytes,paths};
}

// BG-11: exact bounded release-only growth over qualified BG-10.2 main.
// Deduct before historical accounting; retain original single-file limits.
export const backgammonReleaseCaps=Object.freeze({
  "core/classics.js": {
    "baseline": 4185,
    "cap": 395
  },
  "core/classics-ui.js": {
    "baseline": 14333,
    "cap": 148
  },
  "core/games-ui.js": {
    "baseline": 11715,
    "cap": 223
  },
  "core/app-shell.js": {
    "baseline": 15427,
    "cap": 36
  },
  "core/runtime-config.js": {
    "baseline": 4610,
    "cap": 420
  },
  "core/backgammon-ui.js": {
    "baseline": 1228,
    "cap": 188
  }
});
export const backgammonProductionFixCaps=Object.freeze({"core/app-shell.js":1200});
export const backgammonReleaseLimit=Object.values(backgammonReleaseCaps).reduce((n,x)=>n+x.cap,0)+Object.values(backgammonProductionFixCaps).reduce((a,b)=>a+b,0);
export function measureBackgammonReleaseGrowth(files,normalize){
 let bytes=0;
 for(const [name,{baseline,cap}] of Object.entries(backgammonReleaseCaps)){
  const matches=files.filter(f=>normalize(f.path)===name);
  if(matches.length!==1||!Number.isSafeInteger(matches[0].size)||matches[0].size<1)throw Error('BG-11 invalid release file: '+name);
  const f=matches[0],growth=Math.max(0,f.size-baseline);
  if(growth>cap+(backgammonProductionFixCaps[name]??0))throw Error('BG-11 release growth exceeded: '+name+' '+growth+' > '+cap);
  bytes+=growth;f.size-=growth;
 }
 if(bytes>backgammonReleaseLimit)throw Error('BG-11 aggregate release growth exceeded');
 return bytes;
}
