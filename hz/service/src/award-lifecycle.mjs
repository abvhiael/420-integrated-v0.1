// Repository-owned awards orchestration. Authority methods are supplied only by
// the hash-pinned production binding; every answer is bound to its exact claim.
import {digest420} from "../../generate/src/schema.js";
import {AwardPrizes420} from "../../generate/src/award-prizes.js";
const fail=(code,status=409)=>{throw Object.assign(Error(code),{code,status})};
const ref=x=>typeof x==="string"&&/^[A-Za-z0-9][A-Za-z0-9:_-]{0,127}$/.test(x);
const hash=x=>typeof x==="string"&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const clone=structuredClone;
const exact=(o,keys)=>o&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.hasOwn(o,k));
export function createAwardLifecycle420({awards,prizes,authority,clock=Date.now,request}){
 const d=awards.domain;
 const now=()=>{const n=clock();if(!Number.isSafeInteger(n)||n<0)fail("INVALID_CLOCK",503);return n};
 async function decision(method,claim){
  const issued=now(),material={audience:"420hz-awards",...claim,at:issued,requestCommitment:request.materialDigest};
  const receipt=await authority[method](Object.freeze(clone(material)));
  if(!receipt||receipt.claimCommitment!==digest420(material)||receipt.finality!=="FINALIZED"||!hash(receipt.sourceCheckpoint)||!Number.isSafeInteger(receipt.expiresAt)||receipt.expiresAt<=now()||receipt.verified!==true)fail("AWARD_AUTHORITY_UNVERIFIED",503);
  return receipt;
 }
 async function authorize(context,action,resource,args){
  if(!context||context.account!==request.actorRef||!ref(context.account))fail("FORBIDDEN",403);
  const r=await decision("authorize",{actor:context.account,action,resource,argsCommitment:digest420(args)});
  if(r.allowed!==true)fail("FORBIDDEN",403);
  return r;
 }
 async function sources(category,ids){
  const map=new Map();
  for(const targetId of [...new Set(ids)]){
   const r=await decision("source",{categoryId:category.id,targetType:category.targetType,targetId,policyCommitment:category.policyCommitment});
   if(!r.item||r.item.id!==targetId||!ref(r.item.owner))fail("SOURCE_NOT_ELIGIBLE",403);
   map.set(targetId,clone(r.item));
  }
  return (type,id)=>type===category.targetType?map.get(id):null;
 }
 async function scoped(context,action,resource,args,work){
  const permission=await authorize(context,action,resource,args);
  const previous=awards.authorize;awards.authorize=(c,a)=>c===context&&a===action;
  try{return await work(permission)}finally{awards.authorize=previous}
 }
 function withAdapters(adapters,work){
  const prior=Object.fromEntries(Object.keys(adapters).map(k=>[k,awards[k]]));
  Object.assign(awards,adapters);try{return work()}finally{Object.assign(awards,prior)}
 }
 const category=id=>d.get(d.categories,id),season=id=>d.get(d.seasons,id),ballot=id=>d.get(d.ballots,id);
 function validateChange(type,id,to,at){
  if(type==="season"){
   const s=season(id),cats=[...d.categories.values()].filter(c=>c.seasonId===id&&c.state==="ACTIVE"),bs=[...d.ballots.values()].filter(b=>b.seasonId===id&&b.state!=="VOID");
   const time={NOMINATIONS_OPEN:at>=s.nominationStart&&at<s.nominationEnd,NOMINATIONS_CLOSED:at>=s.nominationEnd,BALLOT_FROZEN:at>=s.nominationEnd&&cats.length>0&&cats.every(c=>bs.filter(b=>b.categoryId===c.id&&b.state==="FROZEN").length===1),VOTING_OPEN:at>=s.votingStart&&at<s.votingEnd&&bs.length>0&&bs.every(b=>b.state==="OPEN"),VOTING_CLOSED:at>=s.votingEnd&&bs.length>0&&bs.every(b=>b.state==="CLOSED"),FINALIZED:bs.length>0&&bs.every(b=>b.state==="FINALIZED")};
   if(Object.hasOwn(time,to)&&!time[to])fail("AWARD_TRANSITION_NOT_READY");
  }
  if(type==="ballot"){const b=ballot(id),s=season(b.seasonId);if(to==="OPEN"&&(at<s.votingStart||at>=s.votingEnd)||to==="CLOSED"&&at<s.votingEnd||["FINALIZED","FROZEN"].includes(to))fail("AWARD_TRANSITION_NOT_READY")}
  if(type==="nomination"&&["ACCEPTED"].includes(to))fail("USE_CURATE");
  if(type==="nomination"){const n=d.get(d.nominations,id);if(!["NOMINATIONS_OPEN","NOMINATIONS_CLOSED"].includes(season(n.seasonId).state))fail("NOMINATIONS_LOCKED")}
  if(type==="category"&&season(category(id).seasonId).state!=="DRAFT")fail("CATEGORY_FROZEN");
 }
 function publicBallot(b){return {id:b.id,seasonId:b.seasonId,categoryId:b.categoryId,state:b.state,policyCommitment:b.policyCommitment,candidateSetCommitment:b.candidateSetCommitment,targets:b.candidateIds.map(id=>d.get(d.nominations,id).targetId)}}
 function publicResult(r){return clone(r)}
 return Object.freeze({
  async nominate(context,args){
   return scoped(context,"nominate",args.categoryId,args,async permission=>{
    const c=category(args.categoryId),rules=d.get(d.policies,c.policyId).rules,source=await sources(c,[args.targetId]);
    const abuse=await decision("abuse",{action:"NOMINATE",actor:context.account,categoryId:c.id,targetId:args.targetId,policyCommitment:c.policyCommitment});
    let support=null;
    if(rules.nominationMode==="COMMUNITY_THRESHOLD"){
     const r=await decision("support",{categoryId:c.id,targetId:args.targetId,thresholdType:rules.thresholdType,policyCommitment:c.policyCommitment});
     if(!Number.isSafeInteger(r.count)||r.count<0||r.publicOnly!==true)fail("THRESHOLD_UNVERIFIED",503);support=r.count;
    }
    const cur=Object.freeze({...context,curatorAuthorized:permission.curatorAuthorized===true});
    return withAdapters({source,authorize:(x,a)=>x===cur&&a==="nominate",verifyAbuse:()=>abuse.allowed===true,publicSupport:()=>support},()=>awards.nominate(cur,{...args,at:now()}));
   });
  },
  async vote(context,args){
   return scoped(context,"vote",args.ballotId,args,async()=>{
    const b=ballot(args.ballotId),c=category(b.categoryId),rules=d.get(d.policies,c.policyId).rules;
    const abuse=await decision("abuse",{action:"VOTE",actor:context.account,ballotId:b.id,targetId:args.targetId,policyCommitment:b.policyCommitment});
    let proof=null;
    if(rules.voterEligibility!=="WALLET_ONE_ACCOUNT_ONE_VOTE"){
     if(!ref(args.proof))fail("ELIGIBILITY_PROOF_REFERENCE_REQUIRED",400);
     const r=await decision("eligibility",{mode:rules.voterEligibility,actor:context.account,ballotId:b.id,policyCommitment:b.policyCommitment,proofRef:args.proof});
     if(r.eligible!==true||r.revoked!==false||r.ballotScoped!==true||!ref(r.voterKey))fail("ELIGIBILITY_INVALID",403);
     proof={eligible:true,ballotId:b.id,policyCommitment:b.policyCommitment,audience:"420hz-awards",expiresAt:r.expiresAt,revoked:false,nullifier:r.voterKey,memberKey:r.voterKey};
    }
    return withAdapters({verifyAbuse:()=>abuse.allowed===true,verifyIdentity:()=>proof,verifyJury:()=>proof},()=>awards.vote(context,{...args,at:now()}));
   });
  },
  async manage(context,{command,resourceRef,args}){
   if(!args||typeof args!=="object"||Array.isArray(args))fail("INVALID_ARGUMENT",400);
   const action=({curate:"curate",freeze:"freeze",finalize:"finalize"})[command]??"manage";
   return scoped(context,action,resourceRef,{command,args},async()=>{
    const at=now();
    const keys={program:["name"],policy:["version","rules"],season:["programId","policyId","nominationStart","nominationEnd","votingStart","votingEnd"],category:["seasonId","policyId","key","targetType","definitionCommitment","version"],change:["type","to"],curate:[],freeze:["categoryId"],finalize:["resultId"],badge:["resultId","targetId"],schedule:["seasonId","categoryId","sourceRef","currency","amountMinor"],plan:["scheduleId","resultId"]};
    if(!Object.hasOwn(keys,command)||Object.keys(args).some(k=>!keys[command].includes(k)))fail("INVALID_ARGUMENT",400);
    if(["program","policy","season","category"].includes(command)){
     if(command==="season"&&(!Number.isSafeInteger(args.nominationStart)||args.nominationStart<at))fail("INVALID_WINDOWS");
     const x=d[command]("admin",{...args,id:resourceRef});
     if(command==="category"){const duplicate=[...d.categories.values()].filter(c=>c.seasonId===x.seasonId&&c.key===x.key);if(duplicate.length!==1)fail("CATEGORY_EXISTS");awards.policy(x.id)}
     return x;
    }
    if(command==="change"){validateChange(args.type,resourceRef,args.to,at);return d.change("admin",args.type,resourceRef,args.to)}
    if(command==="curate"){const n=d.get(d.nominations,resourceRef),source=await sources(category(n.categoryId),[n.targetId]);return withAdapters({source},()=>awards.accept(context,resourceRef))}
    if(command==="freeze"){const c=category(args.categoryId),source=await sources(c,[...d.nominations.values()].filter(n=>n.categoryId===c.id&&n.state==="ACCEPTED").map(n=>n.targetId));return withAdapters({source},()=>awards.freeze(context,{id:resourceRef,categoryId:c.id}))}
    if(command==="finalize"){const b=ballot(resourceRef),c=category(b.categoryId),source=await sources(c,b.candidateIds.map(n=>d.get(d.nominations,n).targetId));return withAdapters({source},()=>awards.finalize(context,{ballotId:b.id,resultId:args.resultId,at:now()}))}
    if(command==="badge"){if([...d.badges.values()].some(b=>b.resultId===args.resultId&&b.targetId===args.targetId))fail("BADGE_EXISTS");return d.badge("admin",{id:resourceRef,...args})}
    if(!prizes)fail("PRIZE_AUTHORITY_REQUIRED",503);
    if(command==="schedule"){
     let funding=null;if(args.amountMinor>0){const r=await decision("funding",{sourceRef:args.sourceRef,currency:args.currency,amountMinor:args.amountMinor,seasonId:args.seasonId,categoryId:args.categoryId});funding=r.funding;if(!funding||funding.authorized!==true||funding.availableMinor<args.amountMinor||!Number.isSafeInteger(funding.availableMinor))fail("UNAUTHORIZED_FUNDING_SOURCE",403)}
     const old=prizes.source;prizes.source=()=>funding;try{return prizes.schedule("admin",{...args,id:resourceRef})}finally{prizes.source=old}
    }
    if(command==="plan"){
     const result=d.get(d.results,args.resultId),schedule=prizes.schedules.get(args.scheduleId);if(!schedule)fail("NOT_FOUND",404);
     const plan=prizes.plan("admin",{id:resourceRef,...args,recipients:[...result.winnerTargetIds].sort()});
     // Stable reservation key is independent of request and plan IDs. The
     // approved canonical funding authority must atomically deduplicate it.
     if(plan.totalMinor>0){
      const claim={reservationKey:digest420([schedule.commitment,result.resultCommitment]),sourceRef:plan.sourceRef,currency:plan.currency,amountMinor:plan.totalMinor,scheduleCommitment:schedule.commitment,resultCommitment:result.resultCommitment};
      const r=await decision("reserve",claim);
      if(r.reserved!==true||!ref(r.reservationRef))fail("FUNDING_NOT_RESERVED",503);
      prizes.reserve.set(plan.id,{...claim,reservationRef:r.reservationRef});
     }
     return plan;
    }
    fail("INVALID_ARGUMENT",400);
   });
  },
  async settle(context,id){
   await authorize(context,"settlePrize",id,{});
   if(!prizes)fail("PRIZE_AUTHORITY_REQUIRED",503);
   const r=prizes.records.get(id);if(!r)fail("NOT_FOUND",404);if(r.status==="ZERO_PRIZE"||r.status==="SETTLED")return prizes.publicAccounting(id);
   const reservation=prizes.reserve.get(id),schedule=prizes.schedules.get(r.scheduleId),result=d.get(d.results,r.resultId);
   if(!reservation||schedule.commitment!==r.scheduleCommitment||result.resultCommitment!==r.resultCommitment||reservation.amountMinor!==r.totalMinor)fail("FUNDING_NOT_RESERVED",503);
   const done=new Map((r.outcomes??[]).map(x=>[x.transferKey,x]));
   for(const t of r.transfers){
    if(done.get(t.transferKey)?.status==="SETTLED")continue;
    if(t.amountMinor===0){done.set(t.transferKey,{transferKey:t.transferKey,amountMinor:0,status:"SETTLED"});continue}
    const claim={transferKey:t.transferKey,recipient:t.recipient,amountMinor:t.amountMinor,currency:r.currency,purpose:t.purpose,sourceRef:r.sourceRef,reservationRef:reservation.reservationRef,resultCommitment:r.resultCommitment};
    let receipt=await decision("observePayment",claim);
    if(receipt.status==="ABSENT"){
     const permission=await decision("funding",{...claim,action:"SETTLE"});
     if(permission.allowed!==true){done.set(t.transferKey,{transferKey:t.transferKey,amountMinor:t.amountMinor,status:"BLOCKED"});continue}
     // The canonical Pay adapter must make the exact stable transferKey
     // idempotent. Never retry an ambiguous or pending observation as absent.
     await decision("submitPayment",claim);
     receipt=await decision("observePayment",claim);
    }
    if(receipt.status==="CONFIRMED"&&ref(receipt.paymentRef)&&receipt.transferCommitment===digest420(claim))done.set(t.transferKey,{transferKey:t.transferKey,amountMinor:t.amountMinor,status:"SETTLED",confirmationRef:receipt.paymentRef});
    else if(["PENDING","ABSENT","FAILED"].includes(receipt.status))done.set(t.transferKey,{transferKey:t.transferKey,amountMinor:t.amountMinor,status:receipt.status});
    else fail("PAYMENT_UNVERIFIED",503);
   }
   r.outcomes=[...done.values()].sort((a,b)=>a.transferKey.localeCompare(b.transferKey));r.settledMinor=r.outcomes.filter(x=>x.status==="SETTLED").reduce((n,x)=>n+x.amountMinor,0);r.failedMinor=r.totalMinor-r.settledMinor;r.status=r.failedMinor===0?"SETTLED":"PARTIAL_OR_FAILED";
   return prizes.publicAccounting(id);
  },
  read(kind,id){
   if(kind==="season"){const s=season(id);if(["DRAFT","CANCELLED"].includes(s.state))fail("NOT_FOUND",404);return {season:s,categories:[...d.categories.values()].filter(c=>c.seasonId===id&&c.state!=="DRAFT").map(clone),ballots:[...d.ballots.values()].filter(b=>b.seasonId===id&&!["DRAFT","VOID"].includes(b.state)).map(publicBallot),results:[...d.results.values()].filter(r=>r.seasonId===id).map(publicResult),badges:[...d.badges.values()].filter(b=>b.seasonId===id).map(clone)}}
   if(kind==="ballot"){const b=ballot(id);if(["DRAFT","VOID"].includes(b.state))fail("NOT_FOUND",404);return publicBallot(b)}
   if(kind==="result")return publicResult(d.get(d.results,id));
   if(kind==="prize"&&prizes)return prizes.publicAccounting(id);
   if(kind==="archive"){if(id!=="catalog")fail("NOT_FOUND",404);return [...d.seasons.values()].filter(s=>["FINALIZED","ARCHIVED"].includes(s.state)).map(s=>({id:s.id,programId:s.programId,state:s.state,results:[...d.results.values()].filter(r=>r.seasonId===s.id).map(publicResult),badges:[...d.badges.values()].filter(b=>b.seasonId===s.id).map(clone)})).sort((a,b)=>a.id.localeCompare(b.id))}
   fail("NOT_FOUND",404);
  }
 });
}
