import assert from 'node:assert/strict';import {test} from 'node:test';import {goPoint,renderGoTabletop} from '../core/go-tabletop.js';
test('all 361 unique board intersections and coordinates',()=>{const p=Array.from({length:361},(_,i)=>goPoint(i));assert.equal(new Set(p.map(x=>x.label)).size,361);assert.deepEqual(p[0],{x:71,y:71,label:'A19'});assert.deepEqual(p[360],{x:953,y:953,label:'T1'});assert.equal(p[180].label,'K10');assert.throws(()=>goPoint(361));assert.equal((renderGoTabletop().match(/data-go-point="/g)||[]).length,361);});

test('Go table navigation and CSP-safe board markup',()=>{const html=renderGoTabletop();assert.match(html,/aria-current="page">Game table<\/a>/);assert.doesNotMatch(html,/style="--x:/);assert.match(html,/aria-label="Room chat"/);});
