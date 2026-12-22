import test from "node:test";
import assert from "node:assert/strict";
import {validateStudioIntent,aggregateRewards} from "./studio.mjs";
import {parseRoute,href} from "./routes.mjs";
const wallet="0x"+"a".repeat(40),to="0x"+"b".repeat(40),config={wallet,chainId:"0x7a69"};
test("Creator Studio route",()=>{assert.equal(parseRoute(href("studio")).page,"studio");});
test("Wallet intent binds chain, account, expiry and exact calldata",()=>{
 const v={ChainID:config.chainId,From:wallet,To:to,Value:"0x100",Data:"0xfdec5340"+"1".repeat(64*4),ExpiresAt:Math.floor(Date.now()/1000)+30};
 assert.deepEqual(validateStudioIntent(v,config),{to,data:v.Data,value:v.Value});
 for(const changes of [{From:to},{ChainID:"0x1"},{ExpiresAt:1},{Value:"1"},{Data:"0x123"}])assert.throws(()=>validateStudioIntent({...v,...changes},config));
});
test("integer canonical reserved and paid totals are distinct",()=>{
 assert.deepEqual(aggregateRewards([{state:"paid",amountKief:"1000000000000000001"},{state:"reserved",amountKief:"9"},{state:"requested",amountKief:"8"}]),{paid:"1000000000000000001",reserved:"9"});
});
