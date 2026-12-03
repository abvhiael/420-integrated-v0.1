import test from 'node:test';
import assert from 'node:assert/strict';
import {validateBackgammonHistory,describeBackgammonHistory} from '../core/backgammon-history.js';
const id='11111111-1111-4111-8111-111111111111';
const entry={sequence:1,game:1,kind:'opening-roll',seat:0,dice:[6,2]};
const response=(entries=[entry])=>({status:200,data:{sessionId:id,entries,next:1,sequence:1,onChain:false,wager:false,rewards:false}});
test('verified history rejects foreign, malformed and stale pages',()=>{
 assert.ok(validateBackgammonHistory(response(),id,0));
 assert.equal(validateBackgammonHistory(response(),'other',0),null);
 assert.equal(validateBackgammonHistory(response(),id,1),null);
 assert.equal(validateBackgammonHistory(response([{...entry,dice:[7,2]}]),id,0),null);
 assert.equal(validateBackgammonHistory(response([{...entry,kind:'unknown'}]),id,0),null);
 assert.equal(validateBackgammonHistory(response([{...entry,sequence:2}]),id,0),null);
 const r=response();r.data.wager=true;assert.equal(validateBackgammonHistory(r,id,0),null);
});
test('history labels expose committed outcomes without reconstructing gameplay',()=>{
 assert.match(describeBackgammonHistory(entry),/Opening roll 6–2/);
 assert.match(describeBackgammonHistory({game:1,seat:1,kind:'move',move:{from:-1,to:2,die:3},hit:true,barEntry:true}),/bar → 3.*hit.*bar entry/);
 assert.match(describeBackgammonHistory({game:1,seat:0,kind:'move',move:{from:1,to:-2,die:2},bearingOff:true}),/bear off/);
 assert.match(describeBackgammonHistory({game:2,seat:0,kind:'double',cube:4}),/cube 4/);
 assert.match(describeBackgammonHistory({game:2,seat:1,kind:'game-result',result:{kind:'gammon',points:8}}),/gammon.*8/);
 assert.match(describeBackgammonHistory({game:2,seat:1,kind:'resigned',winner:0}),/Resigned/);
});
