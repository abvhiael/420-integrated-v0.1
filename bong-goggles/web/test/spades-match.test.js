import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {newMatch,newFixtureMatch,matchWinner} from '../core/spades-match.js';
const fixture=JSON.parse(readFileSync(new URL('../../../docs/games/classics/spades/spades-v1-match-vectors.json',import.meta.url)));
const view=m=>m.project(0);
function rejectUnchanged(m,fn){const before=view(m);assert.throws(fn);assert.deepEqual(view(m),before);}
function runHand(m,row){
 for(let i=0;i<4;i++){const v=view(m),s=v.active.turn;m.bid(v.matchId,v.version,s,row.bids[s]);}
 for(let i=0;i<52;i++){const v=view(m),s=v.active.turn,p=m.project(s);assert.ok(p.active.legalPlays.length);m.play(v.matchId,v.version,s,p.active.legalPlays[0]);if(i<51){assert.equal(view(m).completedHands,row.handNumber-1);assert.equal(view(m).phase,'playing');}}
 const v=view(m);for(const k of ['handNumber','dealer','scores','bags','phase','tiedAtTarget','winnerTeam'])assert.deepEqual(v[k],row[k],k);
 assert.deepEqual(v.lastReview.taken,row.taken);assert.equal(v.lastReview.originalHands.flat().length,52);assert.equal(v.lastReview.tricks.length,13);assert.equal(v.active,null);
 return v;
}
test('SP-3.8 canonical victory boundary',()=>{for(const [s,w] of [[[499,498],null],[[500,500],null],[[501,501],null],[[500,499],0],[[500,501],1],[[501,500],0],[[-1,500],1]])assert.equal(matchWinner(s),w);assert.throws(()=>matchWinner([Infinity,0]));});
test('SP-3.8 shared ten-hand legal match, tie and higher-score victory',()=>{
 const m=newFixtureMatch('match-1',fixture.seed);
 for(const row of fixture.rows){const v=runHand(m,row);rejectUnchanged(m,()=>m.play(v.matchId,v.version,0,'clubs-a'));if(v.canAdvance){m.advance(v.matchId,v.version);const n=view(m);assert.equal(n.handNumber,row.handNumber+1);assert.equal(n.dealer,(row.dealer+1)%4);assert.deepEqual(n.scores,row.scores);assert.equal(n.lastReview.handNumber,row.handNumber);rejectUnchanged(m,()=>m.advance(n.matchId,n.version));}}
 const v=view(m);assert.equal(v.summary.completedHands,10);assert.equal(v.summary.entries.length,10);assert.deepEqual(v.summary.scores,[561,571]);assert.equal(v.summary.winnerTeam,1);
 for(const fn of [()=>m.advance(v.matchId,v.version),()=>m.abandon(v.matchId,v.version),()=>m.bid(v.matchId,v.version,0,1),()=>m.play(v.matchId,v.version,0,'clubs-a'),()=>m.rematch(v.matchId,v.version,'match-1')])rejectUnchanged(m,fn);
 const next=m.rematch(v.matchId,v.version,'match-2');assert.deepEqual(view(m).summary,v.summary);assert.equal(view(m).rematchId,'match-2');assert.equal(view(next).rematchOf,'match-1');assert.equal(view(next).handNumber,1);assert.deepEqual(view(next).scores,[0,0]);assert.deepEqual(view(next).bags,[0,0]);assert.equal(view(next).lastReview,null);
 rejectUnchanged(m,()=>m.rematch(v.matchId,view(m).version,'match-3'));rejectUnchanged(next,()=>next.bid('match-1',0,0,1));
 next.abandon('match-2',0);rejectUnchanged(next,()=>next.rematch('match-2',1,'match-1'));
});
test('SP-3.8 abandonment and privacy, command rejection and copy isolation',()=>{
 const m=newFixtureMatch('abandon',42),v=view(m);
 assert.equal(v.target,500);assert.equal(v.active.hand.length,13);assert.equal(v.active.hands,undefined);assert.equal(v.active.deal,undefined);assert.equal(v.lastReview,null);assert.equal(v.summary,null);
 const all=[0,1,2,3].flatMap(s=>m.project(s).active.hand);assert.equal(new Set(all).size,52);
 rejectUnchanged(m,()=>m.advance(v.matchId,0));rejectUnchanged(m,()=>m.rematch(v.matchId,0,'no'));rejectUnchanged(m,()=>m.bid('wrong',0,v.active.turn,1));rejectUnchanged(m,()=>m.bid(v.matchId,0,(v.active.turn+1)%4,1));rejectUnchanged(m,()=>m.bid(v.matchId,0,v.active.turn,14));
 m.bid(v.matchId,0,v.active.turn,1);rejectUnchanged(m,()=>m.bid(v.matchId,0,v.active.turn,1));
 for(let i=0;i<3;i++){const x=view(m);m.bid(x.matchId,x.version,x.active.turn,1);}
 let p=view(m);m.play(p.matchId,p.version,p.active.turn,m.project(p.active.turn).active.legalPlays[0]);p=view(m);m.abandon(p.matchId,p.version);
 const a=view(m);assert.equal(a.phase,'abandoned');assert.equal(a.summary.winnerTeam,null);assert.equal(a.summary.completedHands,0);assert.equal(a.active,null);assert.equal(a.lastReview,null);a.summary.scores[0]=999;assert.deepEqual(view(m).scores,[0,0]);assert.deepEqual(view(m).summary.scores,[0,0]);rejectUnchanged(m,()=>m.play(a.matchId,a.version,0,'clubs-a'));
 const n=newMatch('secure');assert.equal(new Set([0,1,2,3].flatMap(s=>n.project(s).active.hand)).size,52);assert.throws(()=>newMatch('bad id'));assert.throws(()=>n.project(4));
});
test('SP-3.8 abandonment after a settled hand retains only settled history',()=>{const m=newFixtureMatch('partial',42);runHand(m,fixture.rows[0]);const v=view(m);m.advance(v.matchId,v.version);const n=view(m);m.abandon(n.matchId,n.version);const a=view(m);assert.equal(a.handNumber,2);assert.equal(a.summary.completedHands,1);assert.deepEqual(a.summary.scores,[120,110]);assert.equal(a.lastReview.handNumber,1);assert.equal(a.active,null);});
