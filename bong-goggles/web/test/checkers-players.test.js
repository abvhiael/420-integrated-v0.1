import {test} from 'node:test';
import assert from 'node:assert/strict';
import {checkersPreviewState} from '../core/checkers-board.js';
import {checkersPlayerSummary,renderCheckersPlayers} from '../core/checkers-players.js';
test('player counters follow confirmed board and promotion',()=>{
 const s=checkersPreviewState();
 assert.deepEqual(checkersPlayerSummary(s,'black'),{color:'black',men:11,kings:1,remaining:12,capturedByOpponent:0,status:'active',continuation:false});
 s.board[1]='';s.board[40]='';
 assert.equal(checkersPlayerSummary(s,'black').capturedByOpponent,1);
 assert.equal(checkersPlayerSummary(s,'red').remaining,11);
 s.board[3]='B';
 assert.equal(checkersPlayerSummary(s,'black').kings,1);
});
test('terminal and continuation states are explicit',()=>{
 const s=checkersPreviewState();s.continuation=1;
 assert.equal(checkersPlayerSummary(s,'black').continuation,true);
 Object.assign(s,{phase:'finished',turn:null,continuation:null,winner:'red'});
 assert.equal(checkersPlayerSummary(s,'red').status,'winner');
 assert.equal(checkersPlayerSummary(s,'black').status,'defeated');
 s.winner=null;assert.equal(checkersPlayerSummary(s,'black').status,'draw');
});
test('identity is escaped and preview does not claim connectivity',()=>{
 const html=renderCheckersPlayers(checkersPreviewState(),{preview:true,players:{black:{name:'<script>',connection:'connected'}}});
 assert.ok(!html.includes('<script>'));assert.match(html,/Artwork preview/);assert.doesNotMatch(html,/Connected/);
 assert.throws(()=>checkersPlayerSummary({},'red'));
});
