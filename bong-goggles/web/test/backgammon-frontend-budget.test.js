import test from 'node:test';
import assert from 'node:assert/strict';
import {backgammonFrontendCaps,backgammonFrontendLimit,measureBackgammonFrontend} from '../scripts/backgammon-frontend-budget.mjs';
const normalize=x=>x;
const files=()=>Object.entries(backgammonFrontendCaps).map(([path,size])=>({path,size}));
test('Backgammon frontend allocation is exact, bounded and accounted once',()=>{
 const f=files();f.push({path:'core/backgammon-unapproved.js',size:500},{path:'core/app-shell.js',size:100});
 const {bytes,paths}=measureBackgammonFrontend(f,normalize);
 assert.equal(bytes,backgammonFrontendLimit);
 assert.equal(f.filter(x=>!paths.has(x.path)).reduce((sum,x)=>sum+x.size,0),600);
 assert.equal(bytes+600,f.reduce((sum,x)=>sum+x.size,0));
});
test('missing, duplicated, zero, invalid and oversized modules fail closed',()=>{
 assert.throws(()=>measureBackgammonFrontend(files().slice(1),normalize));
 assert.throws(()=>measureBackgammonFrontend([...files(),files()[0]],normalize));
 for(const size of [0,-1,NaN,1.5,backgammonFrontendCaps['core/backgammon-ui.js']+1]){
  const f=files();f[0].size=size;assert.throws(()=>measureBackgammonFrontend(f,normalize));
 }
});
