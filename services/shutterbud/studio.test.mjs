import test from "node:test";
import assert from "node:assert/strict";
import {studioIntent} from "./studio.mjs";
const account="0x"+"1".repeat(40),target="0x"+"2".repeat(40);
const config={available:true,chainId:"0x7a69",wallet:account,targets:[target]};
const intent={ChainID:config.chainId,From:account,To:target,Data:"0x12345678"+"0".repeat(64),Value:"0x0",ExpiresAt:Math.floor(Date.now()/1000)+60};
test("verified canonical intent",()=>assert.deepEqual(studioIntent(config,intent),{to:target,data:intent.Data,value:"0x0"}));
test("reject foreign, malformed, stale and disabled plans",()=>{for(const bad of [{ChainID:"0x1"},{From:target},{To:account},{Data:"0x123"},{Value:"0x00"},{ExpiresAt:1}])assert.throws(()=>studioIntent(config,{...intent,...bad}));assert.throws(()=>studioIntent({...config,available:false},intent));});
