import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {parseAppStoreLaunch,resolveAppStoreLaunch} from '../../wallet/web/core/appstore-launch.js';

const rpcURL=process.env.SS15_ANVIL_RPC;
assert.equal(rpcURL,'http://127.0.0.1:8545');
const deployment=JSON.parse(readFileSync(process.env.SS15_DEPLOYMENT,'utf8'));
assert.equal(deployment.ChainID,'0x1a4');
assert.equal(deployment.Registry,'0x0000000000000000000000000000000000000434');
let id=0;
async function rpc(method,params){const res=await fetch(rpcURL,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({jsonrpc:'2.0',id:++id,method,params})});assert.equal(res.ok,true);const v=await res.json();assert.ok(!v.error,JSON.stringify(v.error));return v.result;}
const app=deployment.Application,checkpoint=await rpc('eth_getBlockByNumber',['finalized',false]);
const release={serviceId:app.ServiceID,version:1,origin:'https://smokesignals.420integrated.org',url:'https://smokesignals.420integrated.org/'};
const config={network:{chainId:420},appstoreLaunch:{schema:'420-appstore-launch-v1',chainId:420,registryAddress:deployment.Registry,genesisHash:deployment.GenesisHash,registryRuntimeHash:deployment.RegistryRuntimeHash,releases:[release]}};
const fragment='#'+new URLSearchParams({chainId:'420',serviceId:release.serviceId,version:'1',destination:release.url,checkpoint:BigInt(checkpoint.number).toString(),blockHash:checkpoint.hash});
const context=parseAppStoreLaunch(fragment);
assert.deepEqual(await resolveAppStoreLaunch(context,config,rpc),{url:release.url,origin:release.origin,version:1});
await assert.rejects(()=>resolveAppStoreLaunch(context,{...config,appstoreLaunch:{...config.appstoreLaunch,releases:[]}},rpc),/unavailable/);
await assert.rejects(()=>resolveAppStoreLaunch({...context,destination:'https://evil.example.org/'},config,rpc),/destination differs/);
await assert.rejects(()=>resolveAppStoreLaunch({...context,version:2},config,rpc),/superseded/);
assert.throws(()=>parseAppStoreLaunch(fragment+'&action=sign'));
console.log('PASS: actual Wallet resolver accepted only the approved canonical SmokeSignals release; rejected unapproved, wrong destination, superseded and signing context.');
