import assert from 'node:assert/strict';
import {readFileSync,writeFileSync} from 'node:fs';
import {newSeededFixture,discard,resolveUnclaimed,drawLive,validateWallState} from '../core/mahjong-wall.js';
const states=[];
for(const seed of [0,1,2,42,0xffffffff]){
 let s=newSeededFixture(seed);const trace=[s];
 while(s.phase!=='terminal'){assert.ok(trace.length<400);s=s.phase==='discard'?discard(s,s.turn,s.players[s.turn].hand[0]):s.phase==='claims'?resolveUnclaimed(s):drawLive(s,s.turn);assert.ok(validateWallState(s));trace.push(s);}
 states.push(trace);
}
const [goPath,reportPath]=process.argv.slice(2);assert.ok(goPath&&reportPath);
const go=JSON.parse(readFileSync(goPath,'utf8'));assert.deepEqual(states,go);
const report={ruleset:'hong-kong-mahjong-bonggoggles-v1',revision:'1.0.0',seeds:[0,1,2,42,0xffffffff],identicalStates:states.reduce((n,x)=>n+x.length,0),status:'PASS'};
writeFileSync(reportPath,JSON.stringify(report,null,2)+'\n');console.log(JSON.stringify(report));
