// The sandbox preview stages legal rule commands; never used as an actual match authority.
import {newGame,restoreGame,applyCommand} from './potopoly-engine.js';
export const PREVIEW_CASH_KEY='potopoly-pt07-preview-v1';
export function initialCashPreview(){return newGame(3,420,'cash-preview');}
export function previewCashCommand(snapshot,kind){
 const s=restoreGame(snapshot);
 // Explicitly staged preview positions and funding; live games must use their real committed snapshots.
 s.turn=0;s.phase='roll';s.extra=false;s.streak=0;s.cardExtra=0;s.dice=[0,0];
 if(s.players[0].bankrupt)throw Error('PREVIEW_RESET_REQUIRED');
 const p=s.players[0];p.locked=false;p.attempts=0;p.skip=0;
 if(kind==='payment'){p.position=0;p.cash=Math.max(p.cash,150);return applyCommand(s,{kind:'roll',actor:0,matchId:s.matchId,seq:s.seq,d1:1,d2:1});}
 if(kind==='collection'){p.position=37;return applyCommand(s,{kind:'roll',actor:0,matchId:s.matchId,seq:s.seq,d1:1,d2:2});}
 throw Error('PREVIEW_COMMAND');
}
