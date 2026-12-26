// Staged demonstrations use legal committed commands in a disposable local preview.
import {BOARD,RULES,newGame,restoreGame,applyCommand} from './potopoly-engine.js';
export function initialBoardPreview(count){return newGame(count,420,'board-preview-'+count);}
export function stageBoardPreview(snapshot,actor,kind){
 let s=restoreGame(snapshot);if(!Number.isInteger(actor)||!s.players[actor]||s.players[actor].bankrupt)throw Error('PREVIEW_SEAT');
 // Explicit fixture setup, not gameplay or an authoritative match mutation.
 s.turn=actor;s.phase='roll';s.extra=false;s.streak=0;s.cardExtra=0;s.dice=[0,0];s.deck='';
 const p=s.players[actor];p.locked=false;p.attempts=0;p.skip=0;
 let c={kind:'roll',d1:1,d2:2};
 if(kind==='move'){p.position=0;}
 else if(kind==='wrap'){p.position=38;}
 else if(kind==='lock'){p.position=7;}
 else if(kind==='release'){p.position=RULES.lockup;p.locked=true;c={kind:'roll',d1:1,d2:1};}
 else if(kind==='own'||kind==='mortgage'||kind==='unmortgage'){const k=1;p.position=k;p.cash=Math.max(p.cash,500);s.assets[k]={owner:kind==='own'?-1:actor,level:0,mortgaged:kind==='unmortgage'};if(kind==='own'){s.phase='buy';c={kind:'buy'};}else c={kind,space:k};}
 else if(kind==='grow'||kind==='complex'){const group=BOARD.filter(b=>b.group==='brown');p.cash=Math.max(p.cash,1000);for(const b of group)s.assets[b.index]={owner:actor,level:kind==='grow'?0:3,mortgaged:false};c={kind:'develop',space:group[0].index};}
 else throw Error('PREVIEW_KIND');
 s=restoreGame(s);c={...c,actor,matchId:s.matchId,seq:s.seq};return {previous:s,command:c,committed:applyCommand(s,c)};
}
