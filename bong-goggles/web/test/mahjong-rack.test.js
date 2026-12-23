import test from 'node:test';
import assert from 'node:assert/strict';
import {createMahjongRackOrder} from '../core/mahjong-rack.js';
import {createLocalMahjong} from '../core/mahjong-local.js';
const a={id:'bamboo-2#1',face:'bamboo-2'},b={id:'wan-7#1',face:'wan-7'},c={id:'wan-7#2',face:'wan-7'},d={id:'dragon-red#1',face:'dragon-red'},n={id:'circle-1#1',face:'circle-1'};
const view=(hand,extra={})=>({handNumber:1,seatName:'Player 1',hand,...extra});
test('manual moves, duplicate faces, automatic sort, new draws and discarded IDs',()=>{
 const r=createMahjongRackOrder(),v=view([a,b,c,d]),before=JSON.stringify(v);
 assert.deepEqual(r.sync(v,true),[a.id,b.id,c.id,d.id]);
 assert.equal(r.move(d.id,b.id),true);assert.deepEqual(r.current(),[a.id,d.id,b.id,c.id]);
 assert.equal(r.shift(a.id,1),true);assert.deepEqual(r.current(),[d.id,a.id,b.id,c.id]);
 assert.equal(r.move('not-owned',a.id),false);
 assert.equal(r.shift(d.id,-1),false);
 assert.deepEqual(r.sync(view([c,b,d,n]),true),[d.id,b.id,c.id,n.id]);
 r.sort();assert.deepEqual(r.current(),[b.id,c.id,n.id,d.id]);
 assert.equal(JSON.stringify(v),before);
});
test('hot-seat handoff and per-seat order; reset on new hand or online actor change',()=>{
 const r=createMahjongRackOrder();r.sync(view([a,b,c]),true);r.move(c.id,a.id);
 assert.deepEqual(r.sync(view([d,n],{seatName:'Player 2'}),false),[]);assert.equal(r.move(c.id,d.id),false);
 assert.deepEqual(r.sync(view([d,n],{seatName:'Player 2'}),true),[d.id,n.id]);r.move(n.id,d.id);
 assert.deepEqual(r.sync(view([a,b,c]),true),[c.id,a.id,b.id]);
 assert.deepEqual(r.sync(view([a,b,c],{handNumber:2}),true),[a.id,b.id,c.id]);
 r.sync(view([a,b],{online:true,seatName:'You · east'}),true);r.move(b.id,a.id);
 assert.deepEqual(r.sync(view([a,b],{online:true,seatName:'You · west'}),true),[a.id,b.id]);
});
test('computer actor labels do not reset human rack and order never mutates engine journal',()=>{
 const r=createMahjongRackOrder(),s=createLocalMahjong(),v=s.view(),before=JSON.stringify(s.journal());
 r.sync({...v,computerMode:true,seatName:'You'},true);const ids=r.current();r.move(ids.at(-1),ids[0]);const rearranged=r.current();
 assert.deepEqual(r.sync({...v,computerMode:true,seatName:'Computer 2'},true),rearranged);
 assert.equal(JSON.stringify(s.journal()),before);assert.deepEqual(s.view().hand,v.hand);
 r.reset();assert.deepEqual(r.current(),[]);
});
