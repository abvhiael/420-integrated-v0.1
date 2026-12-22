import test from "node:test";
import assert from "node:assert/strict";
import {amount,from420,show420,planCampaign,planFund,planActivation,planClaim,planConsent,APP,TYPES} from "./rewards.mjs";
const addr=n=>"0x"+n.repeat(40),id="0x"+"a".repeat(64),account=addr("4");
const cfg={available:true,campaignRegistry:addr("1"),pool:addr("2"),distributor:addr("3"),admission:addr("5")};
const limits={Paused:false,Rates:{POST:"1000000000000000"},MaxContribution:"5000000000000000",MaxAccount:"50000000000000000",MaxBudget:"4200000000000000000"};
const view={Campaign:id,Sponsor:account,Type:"POST",Approved:true,Active:false,CanActivate:true,CanFund:true,Funded:"0",Accrued:"0",Budget:"50000000000000000"};
test("exact kief and deterministic approved campaign intent",()=>{
 assert.equal(from420("0.001"),1000000000000000n);assert.equal(show420("1000000000000000"),"0.001 $420");
 const intent=planCampaign(cfg,limits,{type:"POST",account:"0.05",budget:"4.2",startsAt:1000000,endsAt:1604800});
 assert.equal(intent.data.length,10+8*64);assert.ok(intent.data.startsWith("0x7cf74791"+APP.slice(2)+TYPES.POST.slice(2)));assert.equal(intent.value,"0x0");
 for(const v of ["1e-3","-1","0.0000000000000000001","01"])assert.throws(()=>from420(v));
 assert.throws(()=>planCampaign(cfg,limits,{type:"POST",account:"0.0001",budget:"4.2",startsAt:1000000,endsAt:1604800}));
});
test("sponsor binding, full funding and canonical activation",()=>{
 assert.equal(planFund(cfg,view,account).value,"0x"+BigInt(view.Budget).toString(16));
 assert.throws(()=>planFund(cfg,{...view,CanFund:false},account));assert.throws(()=>planFund(cfg,view,addr("6")));assert.throws(()=>planFund(cfg,{...view,Funded:"1"},account));
 assert.throws(()=>planActivation(cfg,{...view,CanActivate:false},account,true));assert.ok(planActivation(cfg,view,account,true).data.endsWith("1"));
});
test("claim fixed beneficiary and wallet consent",()=>{
 const reward={state:"reserved",rewardId:id,beneficiary:account,amountKief:"1"};
 assert.ok(planClaim(cfg,reward,account).data.startsWith("0x96c144f0"+id.slice(2)));assert.throws(()=>planClaim(cfg,reward,addr("6")));assert.throws(()=>planClaim(cfg,{...reward,state:"paid"},account));
 assert.ok(planConsent(cfg,false).data.endsWith("0".repeat(64)));assert.throws(()=>amount("1.5"));
});
