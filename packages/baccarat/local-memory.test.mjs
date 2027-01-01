import assert from 'node:assert/strict';
import * as S from './shoe.mjs';
import {createTable,STORAGE_KEY} from './table-controller.mjs';
assert.equal(typeof global.gc,'function');
const sample=()=>{global.gc();global.gc();return process.memoryUsage().heapUsed};
const records=[];let raw=null;
const storage={getItem:k=>k===STORAGE_KEY?raw:null,setItem:(k,v)=>{assert.equal(k,STORAGE_KEY);raw=v}};
let t=createTable({storage,shoe:S.createSeededFixture('memory',123)});
const baseline=sample();
for(let cycle=0;cycle<3;cycle++){
 let maxBytes=0,maxHeap=0;
 for(let i=0;i<250;i++){
  t.lock();const v=t.recover();assert.equal(v.session.balanceMinor,500000);assert.ok(v.history.length<=40);
  if(i%25===0){t=createTable({storage});assert.deepEqual(t.view(),v);maxHeap=Math.max(maxHeap,sample())}
  maxBytes=Math.max(maxBytes,Buffer.byteLength(raw));t.next();
 }
 const activeHeap=sample();t.newGame();const resetHeap=sample();records.push({cycle:cycle+1,rounds:250,maxBytes,activeHeap,maxHeap,resetHeap});
 assert.ok(maxBytes<4_000_000,'250-round snapshot exceeds 4 MB budget');
 assert.ok(Math.max(activeHeap,maxHeap)-baseline<32*1024*1024,'active retained heap exceeds 32 MiB budget');
 assert.ok(resetHeap-baseline<8*1024*1024,'retained heap after new game exceeds 8 MiB budget');
 assert.equal(t.view().history.length,0);
}
console.log(JSON.stringify({node:process.version,baseline,records,thresholds:{snapshotBytes:4000000,activeHeapGrowthBytes:33554432,resetHeapGrowthBytes:8388608},passed:true}));
