import test from "node:test";
import assert from "node:assert/strict";
import {consentIntent,sponsorIntent,claimSponsored} from "./sponsored.mjs";
const a=n=>"0x"+n.repeat(40),h=n=>"0x"+n.repeat(64);
const c={wallet:a("1"),verifier:a("2"),consent:a("3"),campaigns:a("4"),treasury:a("5"),rewards:a("6")};
const v={creative:{id:h("a"),policy:h("b")},Sponsor:c.wallet,Approved:true,State:"1",Closed:false,Budget:"100",Funded:"0",Reserved:"0",Paid:"0",Refunded:"0"};
test("separate wallet consent scopes",()=>{assert.equal(consentIntent(c,v,"app",true).data,"0x27378e2e"+"0".repeat(63)+"1");assert.ok(consentIntent(c,v,"global",false).data.startsWith("0x7eb1f864"));assert.ok(consentIntent(c,v,"campaign",false).data.startsWith("0x0047a39b"));assert.throws(()=>consentIntent(c,v,"other",true));});
test("canonical sponsor funding and lifecycle",()=>{assert.equal(sponsorIntent(c,v,"fund").value,"0x64");assert.throws(()=>sponsorIntent(c,v,"activate"));assert.ok(sponsorIntent(c,{...v,Funded:"100"},"activate").data.startsWith("0x59db6e85"));assert.throws(()=>sponsorIntent(c,{...v,Sponsor:a("9")},"fund"));assert.throws(()=>sponsorIntent(c,{...v,Closed:true,Funded:"100",Reserved:"1"},"refund"));assert.ok(sponsorIntent(c,{...v,Closed:true,Funded:"100",Paid:"20"},"refund").data.startsWith("0xf4dab2f5"));});
test("claims preserve beneficiary and reserve state",()=>{const r={ID:h("c"),Account:c.wallet,Amount:"1",State:"reserved"};assert.ok(claimSponsored(c,r).data.startsWith("0x96c144f0"));assert.throws(()=>claimSponsored(c,{...r,Account:a("9")}));assert.throws(()=>claimSponsored(c,{...r,State:"paid"}));});
