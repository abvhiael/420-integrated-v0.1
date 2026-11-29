import test from 'node:test';
import assert from 'node:assert/strict';
import {createPracticeStore,decodePractice,rematchConfig,PRACTICE_KEY} from '../core/checkers-persistence.js';
import {newLocalCheckers,localMove,localResign} from '../core/checkers-local.js';
const config={mode:'computer',difficulty:'hard',selection:'random',color:'red'};
const raw=(game=newLocalCheckers())=>JSON.stringify({version:1,config,sound:true,game});
test('round trip persists exact revision, board, history, pending computer turn and settings',()=>{
 let g=localMove(newLocalCheckers(),{type:'move',from:17,to:24});
 assert.deepEqual(decodePractice(raw(g)),{config,sound:true,game:g});
 assert.deepEqual(decodePractice(raw(localResign(g,'red'))).game,localResign(g,'red'));
 assert.equal(decodePractice(raw(null)).game,null);
 const map=new Map();const win={localStorage:{getItem:k=>map.get(k),setItem:(k,v)=>map.set(k,v)}};
 const a=createPracticeStore(win);assert.equal(a.save({config,sound:true,game:g}),true);assert.deepEqual(createPracticeStore(win).load().game,g);assert.equal(map.size,1);assert.ok(map.has(PRACTICE_KEY));
});
test('corrupt, oversized and invalid state fail safely; denied storage keeps defaults',()=>{
 for(const x of ['{','x'.repeat(20001),raw().replace('"version":1','"version":2'),raw().replace('"hard"','"fake"'),raw().replace('"quiet":0','"quiet":81'),raw().replace('"revision":0','"revision":-1')])assert.equal(decodePractice(x),null);
 const a=createPracticeStore({get localStorage(){throw Error('denied');}});assert.equal(a.load().game,null);assert.equal(a.save({config,sound:false,game:null}),false);
});
test('rematch reverses resolved color only when requested and retains difficulty',()=>{
 assert.deepEqual(rematchConfig(config),config);assert.deepEqual(rematchConfig(config,true),{...config,color:'black'});
 assert.deepEqual(rematchConfig({...config,selection:'red'},true),{...config,selection:'black',color:'black'});
});
