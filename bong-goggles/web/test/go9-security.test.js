import test from 'node:test';
import assert from 'node:assert/strict';
import {create,apply,validate,replay} from '../core/go-engine.js';
import {chooseGoMove} from '../core/go-bot.js';
import {GO_BOT_LEVELS} from '../core/go-bot-config.js';
import {decodeGoReviewJournal,goReviewFrame} from '../core/go-review.js';
test('GO9 local fabricated snapshot and action authority',()=>{const s=create();for(const a of [{type:'place',actor:2,point:180},{type:'place',actor:1,point:361},{type:'place',actor:1,point:180,score:900},{type:'pass',actor:1,elapsed:1}])assert.throws(()=>apply(s,a));const forged=structuredClone(s);forged.board[180]=1;assert.throws(()=>validate(forged));const final=replay({},[{type:'resign',actor:1}]);assert.throws(()=>apply(final,{type:'pass',actor:2}));});
test('GO9 bounded three-level decisions preserve input',()=>{const s=create(),original=JSON.stringify(s);for(const level of Object.keys(GO_BOT_LEVELS)){const d=chooseGoMove(s,level,321);assert.ok(d.work<=GO_BOT_LEVELS[level].work);assert.doesNotThrow(()=>apply(s,d.action));assert.equal(JSON.stringify(s),original)}});
test('GO9 reject oversize and malformed review journal',()=>{assert.throws(()=>decodeGoReviewJournal('A'.repeat(10928),4096));assert.throws(()=>goReviewFrame({config:{},history:Array(4097).fill({type:'pass',actor:1})},0));assert.throws(()=>decodeGoReviewJournal('AAAA',1));});
