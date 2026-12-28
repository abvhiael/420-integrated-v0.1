import {readFileSync} from "node:fs";
import assert from "node:assert/strict";
import * as E from "../engine.mjs";
const trace=JSON.parse(readFileSync(process.argv[2],"utf8"));
const canonical=x=>Array.isArray(x)?x.map(canonical):x&&typeof x==="object"?Object.fromEntries(Object.keys(x).sort().map(k=>[k,canonical(x[k])])):x;
let state=E.newMatch(trace.profile,trace.dealer,trace.deck,trace.matchId),count=0;
for(const step of trace.steps){
 const r=E.apply(state,step.command,step.actor);
 assert.equal(r.accepted,true,"server command "+count);
 state=r.state;state.history=[];
 assert.deepEqual(canonical(state),canonical(step.state),"state "+count);
 for(let seat=0;seat<4;seat++)assert.deepEqual(canonical(E.project(state,seat)),canonical(step.views[seat]),"projection "+count+":"+seat);
 count++;
}
assert.equal(state.phase,"match_complete");
console.log(JSON.stringify({status:"PASS",commands:count,projections:count*4,scores:state.scores}));
