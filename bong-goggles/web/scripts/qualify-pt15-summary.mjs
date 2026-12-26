import assert from 'node:assert/strict';
import {readFile,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const root=process.argv[2],out=process.argv[3];
const shards=await Promise.all(Array.from({length:5},(_,i)=>readFile(resolve(root,'shard-'+i,'MATCHES.json'),'utf8').then(JSON.parse)));
const mean=a=>a.length?a.reduce((s,n)=>s+n,0)/a.length:null;
const percentile=(a,p)=>a.length?[...a].sort((a,b)=>a-b)[Math.min(a.length-1,Math.ceil(a.length*p)-1)]:null;
const distribution=a=>({n:a.length,mean:mean(a),p50:percentile(a,.5),p95:percentile(a,.95),max:a.length?Math.max(...a):null});
const levels=['Easy','Medium','Hard'],ids=new Set(),seeds=new Set();
for(const [i,s] of shards.entries()){
 assert.equal(s.shard,i);assert.equal(s.seats,i+2);assert.equal(s.limit,6000);assert.equal(s.rows.length,1000);
 assert.equal(s.sourceSha256,shards[0].sourceSha256);assert.equal(s.counterfactualSha256,shards[0].counterfactualSha256);
 for(const row of s.rows){assert.ok(!ids.has(row[0])&&!seeds.has(row[1]));ids.add(row[0]);seeds.add(row[1]);assert.equal(row[2].length,s.seats);for(const m of row.slice(3)){assert.ok(m[0]<=s.limit&&m[2]>=-1&&m[2]<s.seats);assert.equal(m[13].length,s.seats);assert.ok(m[13].every(n=>Number.isSafeInteger(n)&&n>=0));if(m[2]<0)assert.equal(m[0],s.limit);}}
}
assert.equal(ids.size,5000);
function summarize(rows,mode){
 const games=rows.map(row=>row[3+mode]),done=games.filter(m=>m[2]>=0),seat={},difficulty=Object.fromEntries(levels.map(l=>[l,{exposures:0,completedExposures:0,wins:0,wealth:0}]));let first=0,bankrupt=0,players=0;
 for(const r of rows){const m=r[3+mode],n=r[2].length;players+=n;bankrupt+=m[8];if(m[2]===0)first++;
  for(let i=0;i<n;i++){const level=levels[r[2][i]],d=difficulty[level],v=seat[i]??={exposures:0,completedExposures:0,wins:0};v.exposures++;d.exposures++;d.wealth+=m[13][i];if(m[2]>=0){v.completedExposures++;d.completedExposures++;}if(m[2]===i){v.wins++;d.wins++;}}
 }
 for(const v of Object.values(seat))v.winRateCompleted=v.completedExposures?v.wins/v.completedExposures:null;
 for(const d of Object.values(difficulty)){d.meanFinalWealth=d.wealth/d.exposures;d.winRateCompleted=d.completedExposures?d.wins/d.completedExposures:null;}
 return {matches:games.length,completed:done.length,censored:games.length-done.length,restrictedCommands:distribution(games.map(m=>m[0])),completedCommands:distribution(done.map(m=>m[0])),turns:distribution(games.map(m=>m[1])),firstSeatWins:first,firstSeatWinRateCompleted:done.length?first/done.length:null,seat,difficulty,bankruptcies:bankrupt,bankruptcyRate:bankrupt/players,largestPot:Math.max(...games.map(m=>m[3])),averageMatchPeakPot:mean(games.map(m=>m[3])),positiveCollections:games.reduce((s,m)=>s+m[5],0),contributions:games.reduce((s,m)=>s+m[4],0),actualPayout:games.reduce((s,m)=>s+m[6],0),meanPositiveCollection:games.reduce((s,m)=>s+m[6],0)/(games.reduce((s,m)=>s+m[5],0)||1),acquisitions:distribution(games.map(m=>m[9])),auctionSales:games.reduce((s,m)=>s+m[10],0),averageAuctionPrice:games.reduce((s,m)=>s+m[11],0)/(games.reduce((s,m)=>s+m[10],0)||1),developments:distribution(games.map(m=>m[12])),finalWealth:distribution(games.flatMap(m=>m[13])),winnerWealth:distribution(done.map(m=>m[13][m[2]])),topWealthShare:distribution(games.map(m=>Math.max(...m[13])/(m[13].reduce((s,n)=>s+n,0)||1)))};
}
function compare(rows){const a=summarize(rows,0),b=summarize(rows,1),delta=rows.map(r=>r[3][0]-r[4][0]);return {canonical:a,penaltyRemoval:b,pairedRestrictedCommandDifference:distribution(delta),meanPairedDifference:mean(delta),relativeRestrictedDurationChange:b.restrictedCommands.mean?(a.restrictedCommands.mean/b.restrictedCommands.mean-1):null,bothComplete:rows.filter(r=>r[3][2]>=0&&r[4][2]>=0).length};}
const rows=shards.flatMap(s=>s.rows);
const properties=[{},{}],commandKinds=[{},{}];
for(const s of shards)for(let mode=0;mode<2;mode++){
 const m=s.metrics[mode];
 for(const [k,v] of Object.entries(m.commands))commandKinds[mode][k]=(commandKinds[mode][k]??0)+v;
 for(const [k,v] of Object.entries(m.properties)){const p=properties[mode][k]??={buy:0,auction:0,auctionCash:0,maxBid:0,develop:0};for(const f of ['buy','auction','auctionCash','develop'])p[f]+=v[f];p.maxBid=Math.max(p.maxBid,v.maxBid);}
}
for(const group of properties)for(const p of Object.values(group))p.meanAuctionPrice=p.auction?p.auctionCash/p.auction:null;
const result={status:'PASS',matches:10000,pairs:5000,limitCommands:6000,sourceSha256:shards[0].sourceSha256,counterfactualSha256:shards[0].counterfactualSha256,overall:compare(rows),bySeatCount:shards.map(s=>({seats:s.seats,...compare(s.rows)})),homogeneous:compare(rows.filter(r=>new Set(r[2]).size===1)),mixed:compare(rows.filter(r=>new Set(r[2]).size>1)),properties,commandKinds,notes:['Commands and engine turns are not wall-clock gameplay duration. Censored games contribute the 6000-command cap; no winner assigned.','Counterfactual uses notional escrow but removes actual jackpot cash credit and policy anticipation.','No approved balance parameters changed. Results are descriptive; production balancing requires review.']};
await writeFile(out,JSON.stringify(result,null,2)+'\n');
console.log(JSON.stringify({status:result.status,matches:result.matches,canonical:{completed:result.overall.canonical.completed,censored:result.overall.canonical.censored,meanCommands:result.overall.canonical.restrictedCommands.mean},penaltyRemoval:{completed:result.overall.penaltyRemoval.completed,censored:result.overall.penaltyRemoval.censored,meanCommands:result.overall.penaltyRemoval.restrictedCommands.mean},meanPairedDifference:result.overall.meanPairedDifference,relativeRestrictedDurationChange:result.overall.relativeRestrictedDurationChange}));
