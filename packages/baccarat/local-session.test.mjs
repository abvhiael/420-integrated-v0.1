import test from 'node:test';
import assert from 'node:assert/strict';
import * as S from './shoe.mjs';
import {createTable,STORAGE_KEY,participantDialogue} from './table-controller.mjs';
const memory=()=>{const m=new Map();return {getItem:k=>m.get(k)??null,setItem:(k,v)=>m.set(k,v)};};
const setup=()=>{const storage=memory();return {storage,t:createTable({storage,shoe:S.createSeededFixture('local',123)})};};
test('draft, balance, shoe, and settled receipt survive reload; locked interruptions reconcile once',()=>{
 for(let stop=0;stop<5;stop++){const {storage,t}=setup();t.edit('SELECT',{selection:'BANKER'});t.edit('ADJUST',{direction:1});let x=createTable({storage});assert.deepEqual(x.view(),t.view());x.lock();for(let i=0;i<stop&&x.view().round.phase!=='RESOLVED';i++)x.advance();const before=x.view();x=createTable({storage});assert.deepEqual(x.view(),before);const v=x.recover();assert.equal(v.canNext,true);assert.equal(v.history.length,1);assert.deepEqual(createTable({storage}).recover(),v);assert.throws(()=>x.settle());}
});
test('storage failure and stale writers preserve previous authoritative state',()=>{
 const {storage,t}=setup(),other=createTable({storage});t.edit('SELECT',{selection:'PLAYER'});assert.throws(()=>other.edit('SELECT',{selection:'TIE'}),/SESSION_CHANGED/);const before=t.view(),raw=storage.getItem(STORAGE_KEY);storage.setItem=()=>{throw Error('quota');};assert.throws(()=>t.edit('ADJUST',{direction:1}),/quota/);assert.deepEqual(t.view(),before);assert.equal(storage.getItem(STORAGE_KEY),raw);
});
test('practice, endurance, bounded displayed history and new game',()=>{
 const {storage,t}=setup();let x=t;for(let i=0;i<250;i++){x.lock();const v=x.recover();assert.equal(v.session.balanceMinor,500000);assert.ok(v.history.length<=40);if(i%25===0){x=createTable({storage});assert.deepEqual(x.view(),v);}x.next();}assert.ok(storage.getItem(STORAGE_KEY).length<4_000_000);assert.equal(x.view().history.length,40);assert.equal(x.newGame().history.length,0);assert.equal(x.view().session.balanceMinor,500000);assert.equal(participantDialogue('TIE').length,3);assert.deepEqual(participantDialogue('unknown'),[]);
});
test('corrupt storage is rejected without overwriting',()=>{const {storage}=setup();storage.setItem(STORAGE_KEY,'{');assert.throws(()=>createTable({storage}));assert.equal(storage.getItem(STORAGE_KEY),'{');});
