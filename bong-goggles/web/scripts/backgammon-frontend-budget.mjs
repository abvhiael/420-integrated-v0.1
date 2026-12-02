// Explicit published Backgammon frontend allocation (BG-1 through BG-5).
// Art has its own pinned inventory; no shared files or arbitrary prefixes
// qualify for this allocation. Preserve all existing historical ceilings.
export const backgammonFrontendCaps=Object.freeze({
 'core/backgammon-ui.js':2*1024,
 'core/backgammon-board.js':6*1024,
 'core/backgammon-interactive.js':10*1024,
 'core/backgammon-gameplay.js':12*1024,
 'core/backgammon-session.js':8*1024,
 'core/backgammon-runtime.js':6*1024,
 'core/classic-room-chat.js':6*1024,
});
export const backgammonFrontendLimit=50*1024;
export function measureBackgammonFrontend(files,normalize){
 let bytes=0;
 const paths=new Set(Object.keys(backgammonFrontendCaps));
 for(const [name,cap] of Object.entries(backgammonFrontendCaps)){
  const matches=files.filter(f=>normalize(f.path)===name);
  if(matches.length!==1||!Number.isSafeInteger(matches[0].size)||matches[0].size<1||matches[0].size>cap)throw Error('Backgammon frontend missing, duplicate or oversized: '+name);
  bytes+=matches[0].size;
 }
 if(bytes>backgammonFrontendLimit)throw Error('Backgammon frontend aggregate budget exceeded: '+bytes);
 return {bytes,paths};
}
