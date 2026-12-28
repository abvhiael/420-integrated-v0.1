import assert from "node:assert/strict";
import {readFileSync,readdirSync,writeFileSync,createReadStream} from "node:fs";
import {join} from "node:path";
import {createGunzip} from "node:zlib";
import {createInterface} from "node:readline";
const root=process.argv[2],output=process.argv[3];
const dirs=readdirSync(root).filter(x=>/^tb10-endurance-[0-9]$/.test(x)).sort();
assert.equal(dirs.length,10);
const totals={hands:0,matches:0,plays:0,commands:0,projections:0,fixtures:0,counters:{},failures:{},shards:[]};
const seen=new Set();
for(const name of dirs){
 const dir=join(root,name),g=JSON.parse(readFileSync(join(dir,"go-endurance.json"))),j=JSON.parse(readFileSync(join(dir,"js-parity.json")));
 const source=readFileSync(join(dir,"SOURCE"),"utf8").trim();assert.equal(source,process.env.GITHUB_SHA);
 for(const k of ["hands","matches","plays","commands","projections","fixtures"]){assert.equal(g[k],j[k],name+":"+k);totals[k]+=g[k];}
 assert.equal(g.hands,10000);assert.equal(g.matches,1000);assert.equal(g.plays,360000);
 assert.equal(j.parityFailures,0);assert.equal(j.unauthorizedDisclosures,0);
 for(const [k,v] of Object.entries(g.failures)){assert.equal(v,0,k);totals.failures[k]=(totals.failures[k]||0)+v;}
 for(const [group,values] of Object.entries(g.counters)){
  const target=totals.counters[group]??=( {});
  for(const [key,v] of Object.entries(values))target[key]=(target[key]||0)+v;
 }
 let n=0,hands=0,matches=0;
 const lines=createInterface({input:createReadStream(join(dir,"fixtures.jsonl.gz")).pipe(createGunzip()),crlfDelay:Infinity});
 for await(const line of lines){const f=JSON.parse(line);assert(!seen.has(f.id),"duplicate fixture");seen.add(f.id);n++;hands+=f.hands;if(f.match)matches++;}
 assert.equal(n,g.fixtures);assert.equal(hands,g.hands);assert.equal(matches,g.matches);
 totals.shards.push({name,source,goElapsedMs:g.elapsedMs,jsElapsedMs:j.elapsedMs});
}
assert.equal(totals.hands,100000);assert.equal(totals.matches,10000);assert.equal(totals.plays,3600000);
assert.equal(Object.values(totals.counters.outcome).reduce((a,b)=>a+b,0),100000);
assert.equal(Object.values(totals.counters.trump).reduce((a,b)=>a+b,0),100000);
assert.equal(Object.values(totals.counters.matchHands).reduce((a,b)=>a+b,0),10000);
for(const l of ["easy","medium","hard"])assert(totals.counters.difficulty[l]>0,l);
totals.source=process.env.GITHUB_SHA;totals.status="PASS";
writeFileSync(output,JSON.stringify(totals,null,2)+"\n");
console.log("TB10 AGGREGATE PASS",JSON.stringify({hands:totals.hands,matches:totals.matches,plays:totals.plays,commands:totals.commands,projections:totals.projections,fixtures:totals.fixtures,failures:totals.failures,outcomes:totals.counters.outcome,difficulty:totals.counters.difficulty}));
