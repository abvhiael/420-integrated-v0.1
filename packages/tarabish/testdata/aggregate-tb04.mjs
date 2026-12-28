import assert from "node:assert/strict";
import {readFileSync,writeFileSync,readdirSync} from "node:fs";
const dir=process.argv[2],fixed=JSON.parse(readFileSync(dir+"/fixed.json","utf8"));
const reports=readdirSync(dir).filter(x=>/^cohort-\d+-\d+\.json$/.test(x)).map(x=>JSON.parse(readFileSync(dir+"/"+x,"utf8")));
assert.equal(reports.length,12);
let total=0,commands=0,plays=0,rejections=0,forced=0,bella=0,runs=0,reveals=0,comparisons=[];
for(let i=0;i<3;i++){
 const parts=reports.filter(x=>x.index===i),rows=parts.flatMap(x=>x.rows);
 assert.equal(parts.length,4);assert.equal(new Set(rows.map(x=>x.seed)).size,i===2?1666:1667);
 const diffs=rows.flatMap(x=>x.delta),paired=rows.map(x=>(x.delta[0]+x.delta[1])/2),mean=paired.reduce((a,b)=>a+b,0)/paired.length;
 const sd=Math.sqrt(paired.reduce((a,b)=>a+(b-mean)**2,0)/(paired.length-1)),se=sd/Math.sqrt(paired.length);
 const wins=diffs.filter(x=>x>0).length,losses=diffs.filter(x=>x<0).length,ties=diffs.length-wins-losses;
 const stat=parts.map(x=>x.stats);const n=stat.reduce((a,b)=>a+b.hands,0);
 assert.equal(n,diffs.length);total+=n;
 for(const s of stat){commands+=s.commands;plays+=s.plays;rejections+=s.rejections;forced+=s.forcedCalls;bella+=s.bella;runs+=s.announcements;reveals+=s.reveals;}
 comparisons.push({lower:parts[0].low,higher:parts[0].high,pairedDeals:paired.length,hands:n,wins,losses,ties,meanPointAdvantage:mean,ci95:[mean-1.96*se,mean+1.96*se]});
}
assert.equal(total,10000);assert.equal(rejections,0);assert.equal(plays,360000);assert(forced>0&&bella>0&&runs>0&&reveals>0);assert.equal(fixed.matches.stats.matches,36);assert.equal(fixed.matches.stats.rejections,0);
const timing={};for(const level of ["easy","medium","hard"]){let n=0,sum=0,max=0,hist=Array(9).fill(0);for(const r of [...reports.map(x=>x.stats),fixed.matches.stats]){const t=r.timing[level];n+=r.decisions[level];sum+=t.sum;max=Math.max(max,t.max);for(let i=0;i<9;i++)hist[i]+=t.hist[i];}assert(n>0);timing[level]={decisions:n,meanMs:sum/n,maxMs:max,histogram:hist};assert(sum/n<(level==="hard"?30:5),"mean decision time budget");}
const report={hands:total,commands,plays,rejections,forcedCalls:forced,bella,announcements:runs,reveals,comparisons,timing,fixed:{checks:fixed.checks,observations:fixed.observationChecks,samples:fixed.checkedSamples,hardDifferences:fixed.hardDifferences,completeMatches:fixed.matches.stats.matches,additionalHands:fixed.matches.stats.hands},shardWallSeconds:reports.map(x=>x.elapsedSeconds)};
console.log(JSON.stringify(report,null,2));writeFileSync(dir+"/SUMMARY.json",JSON.stringify(report,null,2)+"\n");
// Paired, side-balanced point differential rather than independent-hand
// significance; every stronger tier must show a positive 95% lower bound.
assert(comparisons.every(x=>x.ci95[0]>0),"difficulty ordering not statistically established");
