import test from "node:test";
import assert from "node:assert/strict";
import {consentIntent,sponsorIntent,claimSponsored} from "./sponsored.mjs";
const addr=n=>"0x"+n.repeat(40),hash=n=>"0x"+n.repeat(64);
const c={available:true,wallet:addr("1"),verifier:addr("2"),consent:addr("3"),treasury:addr("4"),campaigns:addr("5"),rewards:addr("6")};
const v={creative:{id:hash("a"),policy:hash("b")},Sponsor:c.wallet,Approved:true,Closed:false,State:"1",Budget:"1000000000000000",Funded:"0",Paid:"0",Reserved:"0",Refunded:"0"};
test("SB11 explicit consent intents bind viewer and policy",()=>{assert.equal(consentIntent(c,null,"app",true).to,c.verifier);assert.equal(consentIntent(c,v,"global",false).to,c.consent);assert.equal(consentIntent(c,v,"campaign",true).to,c.consent);assert.throws(()=>consentIntent(c,null,"campaign",true));assert.throws(()=>consentIntent({...c,available:false},v,"campaign",true));});
test("SB11 sponsor controls restrict funding and refund",()=>{assert.equal(BigInt(sponsorIntent(c,v,"fund").value),1000000000000000n);assert.throws(()=>sponsorIntent(c,{...v,Sponsor:addr("7")},"fund"));assert.throws(()=>sponsorIntent(c,v,"activate"));assert.equal(sponsorIntent(c,{...v,Funded:v.Budget},"activate").to,c.campaigns);assert.throws(()=>sponsorIntent(c,{...v,Closed:true,Reserved:"1"},"refund"));assert.equal(sponsorIntent(c,{...v,Closed:true,Funded:v.Budget,Paid:"100000000000000"},"refund").to,c.treasury);});
test("SB11 claims only reserved canonical beneficiary",()=>{const item={State:"reserved",Account:c.wallet,ID:hash("c"),Amount:"100000000000000"};assert.equal(claimSponsored(c,item).to,c.rewards);assert.throws(()=>claimSponsored(c,{...item,Account:addr("7")}));assert.throws(()=>claimSponsored(c,{...item,State:"paid"}));});
