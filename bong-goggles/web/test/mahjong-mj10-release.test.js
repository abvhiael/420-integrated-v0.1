import test from 'node:test';
import assert from 'node:assert/strict';
import {qualifiedMahjongReadiness,MAHJONG_RELEASE_EVIDENCE,MAHJONG_RULESET_BLOB,openQualifiedMahjongOnline} from '../core/mahjong-release.js';
import {classicGameById} from '../core/classics.js';
import {renderGameCatalogue} from '../core/games-ui.js';
const ready={ready:true,mahjongProduction:true,workerReady:true,rulesetBlob:MAHJONG_RULESET_BLOB,releaseAuthorization:MAHJONG_RELEASE_EVIDENCE,toolchain:'go1.26.12'};
test('MJ10 requires exact production release, rules, patched runtime and worker readiness',()=>{
 assert.equal(qualifiedMahjongReadiness(ready),true);
 for(const [k,v] of Object.entries({ready:false,mahjongProduction:false,workerReady:false,rulesetBlob:'wrong',releaseAuthorization:'wrong',toolchain:'go1.26.11'}))assert.equal(qualifiedMahjongReadiness({...ready,[k]:v}),false,k);
 assert.equal(qualifiedMahjongReadiness(null),false);
});
test('MJ10 failed live readiness cannot mount online and guest catalogue remains playable',async()=>{
 const node={textContent:''},root={innerHTML:'',querySelector:()=>node};let mounts=0;
 const w={location:{hostname:'bonggoggles.420integrated.org'},setTimeout,clearTimeout,fetch:async()=>({ok:false,status:503})};
 const dispose=openQualifiedMahjongOnline(root,w,new URLSearchParams(),()=>{mounts++;return ()=>{}});
 await new Promise(r=>setImmediate(r));assert.equal(mounts,0);assert.match(node.textContent,/not available yet/);dispose();
 assert.equal(classicGameById('mahjong').status,'playable');assert.match(renderGameCatalogue(),/Play local Mahjong/);
});
test('MJ10 valid live readiness mounts online and disposed navigation does not mount stale response',async()=>{
 const node={textContent:''},root={innerHTML:'',querySelector:()=>node};let mounts=0,unmounts=0;
 const w={location:{hostname:'bonggoggles.420integrated.org'},setTimeout,clearTimeout,fetch:async()=>({ok:true,json:async()=>ready})};
 const mount=()=>{mounts++;return ()=>{unmounts++;}};
 let dispose=openQualifiedMahjongOnline(root,w,new URLSearchParams(),mount);await new Promise(r=>setImmediate(r));assert.equal(mounts,1);dispose();assert.equal(unmounts,1);
 dispose=openQualifiedMahjongOnline(root,w,new URLSearchParams(),mount);dispose();await new Promise(r=>setImmediate(r));assert.equal(mounts,1);
});
