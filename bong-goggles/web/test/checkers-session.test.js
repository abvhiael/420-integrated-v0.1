import {test} from 'node:test';
import assert from 'node:assert/strict';
import {normalizeCheckersSession,normalizeCheckersPlayers,normalizeCheckersActions,normalizeCheckersHistory} from '../core/checkers-session.js';
import {checkersPreviewState} from '../core/checkers-board.js';
const id='40000000-4444-4444-8444-444444444444',roomId='50000000-5555-4555-8555-555555555555';
const env=data=>({status:200,data:{onChain:false,wager:false,rewards:false,...data}});
const session={id,roomId,gameId:'checkers',seatCount:2,viewerSeat:0,sequence:1,status:'active',turnSeat:0,winnerSeat:null,privateView:checkersPreviewState()};
test('authenticated projections reject wrong session and revision',()=>{
 const s=normalizeCheckersSession(env({session}),id);assert.ok(s);
 assert.equal(normalizeCheckersSession(env({session}),roomId),null);
 const players=[{seat:0,kind:'human',name:'Player'},{seat:1,kind:'bot',name:'Computer',difficulty:'hard'}];
 assert.equal(normalizeCheckersPlayers(env({sequence:1,players}),s).red.difficulty,'Hard');
 assert.equal(normalizeCheckersPlayers(env({sequence:2,players}),s),null);
 assert.equal(normalizeCheckersPlayers(env({sequence:1,players:[players[1],players[0]]}),s),null);
 assert.deepEqual(normalizeCheckersActions(env({sequence:1,actions:[{type:'resign'}]}),s),[{type:'resign'}]);
 assert.equal(normalizeCheckersActions(env({sequence:2,actions:[]}),s),null);
 assert.deepEqual(normalizeCheckersHistory(env({sequence:1,moves:[],reason:''}),s),{moves:[],reason:''});
 assert.equal(normalizeCheckersHistory(env({sequence:1,moves:[{sequence:2,seat:0,type:'move',from:17,to:24}],reason:''}),s),null);
});
