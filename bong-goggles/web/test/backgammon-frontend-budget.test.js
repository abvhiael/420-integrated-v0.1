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

import {backgammonReleaseCaps,backgammonProductionFixCaps,backgammonReleaseLimit,measureBackgammonReleaseGrowth} from '../scripts/backgammon-frontend-budget.mjs';
test('BG-11 release growth is separately charged exactly once, with unchanged historical sizes',()=>{
 const fixtures=()=>Object.entries(backgammonReleaseCaps).map(([path,{baseline,cap}])=>({path,size:baseline+cap+(backgammonProductionFixCaps[path]??0)}));
 const f=fixtures();f.push({path:'core/chess-ui.js',size:100});
 const total=f.reduce((s,x)=>s+x.size,0);
 assert.equal(measureBackgammonReleaseGrowth(f,normalize),backgammonReleaseLimit);
 for(const x of f.slice(0,-1))assert.equal(x.size,backgammonReleaseCaps[x.path].baseline);
 assert.equal(f.at(-1).size,100);
 assert.equal(f.reduce((s,x)=>s+x.size,0)+backgammonReleaseLimit,total);
 assert.equal(measureBackgammonReleaseGrowth(f,normalize),0);
 const bad=fixtures();bad[0].size++;
 const shell=fixtures();shell.find(x=>x.path==='core/app-shell.js').size++;
 assert.throws(()=>measureBackgammonReleaseGrowth(shell,normalize),/release growth exceeded/);
 assert.throws(()=>measureBackgammonReleaseGrowth(bad,normalize),/release growth exceeded/);
 assert.throws(()=>measureBackgammonReleaseGrowth(fixtures().slice(1),normalize),/invalid release file/);
 assert.throws(()=>measureBackgammonReleaseGrowth([...fixtures(),fixtures()[0]],normalize),/invalid release file/);
});
