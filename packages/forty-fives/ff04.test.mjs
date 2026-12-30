import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {test} from 'node:test';
import * as E from './engine.mjs';
import {runMatrix,runStateScenarios} from './ff04-matrix.mjs';
const F=JSON.parse(readFileSync(new URL('./ff04-scenarios.json',import.meta.url),'utf8'));
test('independent exhaustive FF-04 rule matrix',()=>{
  const actual=runMatrix(E);assert.deepEqual(actual,F.matrix);
  console.log(JSON.stringify({matrix:actual,total:Object.values(actual).reduce((s,x)=>s+x.count,0)}));
});
test('actual state transitions, robbing, house-rule interactions and bonus exclusions',()=>{
  const actual=runStateScenarios(E);
  assert.deepEqual(actual,{robCases:F.robCases,bonusCases:F.bonusCases,interactions:F.interactions,actionChecks:F.actionChecks});
  for(const f of F.bonusCases){const s=E.replay(f.record);assert.deepEqual(s.scores,f.expected.scores);assert.deepEqual(s.ledger[0].award,f.expected.award);assert.deepEqual(E.highestTrump(s.tricks,s.trump,s.teams),f.expected.highest);}
  console.log(JSON.stringify({robCases:actual.robCases.length,exchanges:actual.robCases.reduce((s,x)=>s+(x.exchanges?.length??0),0),bonusCases:actual.bonusCases.length,interactions:actual.interactions,illegalActionRejections:actual.actionChecks}));
});
