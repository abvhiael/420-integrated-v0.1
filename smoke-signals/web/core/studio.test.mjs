import test from "node:test";
import assert from "node:assert/strict";
import {validateStudioIntent,validateDisputeIntent,aggregateRewards} from "./studio.mjs";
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

test("Dispute intent is zero-value, exact selector and binds paid order commitments",()=>{
 const payment="0x"+"3".repeat(64),claim="0x"+"4".repeat(64),remedy="0x"+"5".repeat(64);
 const data="0x9a1a3815"+"1".repeat(64)+"0".repeat(24)+"2".repeat(40)+"981d7a5a1f7e2ff23e51aacb28e2009060c7aa65481c3b20be2398ec6577c4e4"+payment.slice(2)+claim.slice(2)+remedy.slice(2);
 const v={ChainID:config.chainId,From:wallet,To:to,Value:"0x0",Data:data,ExpiresAt:Math.floor(Date.now()/1000)+30};
 assert.deepEqual(validateDisputeIntent(v,config,payment,claim,remedy),{to,data,value:"0x0"});
 for(const patch of [{Value:"0x1"},{Data:data.replace("9a1a3815","12345678")},{Data:data.replace(payment.slice(2),"f".repeat(64))},{Data:data+"0".repeat(64)}])assert.throws(()=>validateDisputeIntent({...v,...patch},config,payment,claim,remedy));
});
