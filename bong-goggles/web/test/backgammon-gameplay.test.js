import test from 'node:test';import assert from 'node:assert/strict';import {backgammonMatchSummary} from '../core/backgammon-gameplay.js';
const points=Array(24).fill(0);points[5]=15;points[18]=-15;
const v={position:{points,bar:[0,0],off:[0,0]},game:1,target:5,rollNumber:1,scores:[0,0],results:[],phase:'move',turn:0};
test('canonical pip counts, turn and match score',()=>{const s=backgammonMatchSummary(v);assert.deepEqual(s.players.map(p=>p.pips),[90,90]);assert.equal(s.players[0].active,true);assert.equal(s.players[1].active,false);});
test('match result and score reconciliation',()=>{const end={...v,phase:'finished',scores:[6,0],results:[{winner:0,kind:'gammon',base:2,cube: 2,points:4}]};assert.throws(()=>backgammonMatchSummary(end));end.results=[{winner:0,kind:'backgammon',base:3,cube:2,points:6}];assert.equal(backgammonMatchSummary(end).players[0].winner,true);});
