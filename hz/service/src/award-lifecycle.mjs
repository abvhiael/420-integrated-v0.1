// Repository-owned awards orchestration. Authority methods are supplied only by
// the hash-pinned production binding; every answer is bound to its exact claim.
import {digest420} from "../../generate/src/schema.js";
const fail=(code,status=409)=>{throw Object.assign(Error(code),{code,status})};
const ref=x=>typeof x==="string"&&/^[A-Za-z0-9][A-Za-z0-9:_-]{0,127}$/.test(x);
const hash=x=>typeof x==="string"&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const clone=x=>structuredClone(x);
export function createAwardLifecycle420({awards,prizes,authority,clock=Date.now,request}){
 const d=awards.domain;
 // Only request-scoped, validated receipts may produce positive decisions.
 awards.verifyJury=()=>({eligible:false});awards.verifyIdentity=()=>({eligible:false});awards.resultVersion=2;
 const now=()=>{const n=clock();if(!Number.isSafeInteger(n)||n<0)fail("INVALID_CLOCK",503);return n};
 async function decision(method,claim){
  const issued=now(),material={audience:"420hz-awards",...claim,at:issued,requestCommitment:request.materialDigest};
  const receipt=await authority[method](Object.freeze(clone(material)));
  if(!receipt||receipt.claimCommitment!==digest420(material)||receipt.finality!=="FINALIZED"||!hash(receipt.sourceCheckpoint)||!Number.isSafeInteger(receipt.expiresAt)||receipt.expiresAt<=now()||receipt.expiresAt>issued+120000||receipt.verified!==true)fail("AWARD_AUTHORITY_UNVERIFIED",503);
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
   const time={NOMINATIONS_OPEN:at>=s.nominationStart&&at<=s.nominationEnd,NOMINATIONS_CLOSED:at>s.nominationEnd,BALLOT_FROZEN:at>s.nominationEnd&&cats.length>0&&cats.every(c=>bs.filter(b=>b.categoryId===c.id&&b.state==="FROZEN").length===1),VOTING_OPEN:at>=s.votingStart&&at<=s.votingEnd&&bs.length>0&&bs.every(b=>b.state==="OPEN"),VOTING_CLOSED:at>s.votingEnd&&bs.length>0&&bs.every(b=>b.state==="CLOSED"),FINALIZED:bs.length>0&&bs.every(b=>b.state==="FINALIZED")&&[...d.results.values()].filter(r=>r.seasonId===id&&r.tally?.outcome==="RUNOFF_REQUIRED").every(r=>bs.some(b=>b.runoffOf===r.id))};
   if(Object.hasOwn(time,to)&&!time[to])fail("AWARD_TRANSITION_NOT_READY");
  }
  if(type==="ballot"){const b=ballot(id),s=season(b.seasonId);if(to==="OPEN"&&(at<(b.votingStart??s.votingStart)||at>(b.votingEnd??s.votingEnd))||to==="CLOSED"&&at<=(b.votingEnd??s.votingEnd)||["FINALIZED","FROZEN"].includes(to))fail("AWARD_TRANSITION_NOT_READY")}
  if(type==="nomination"&&["ACCEPTED"].includes(to))fail("USE_CURATE");
  if(type==="nomination"){const n=d.get(d.nominations,id);if(!["NOMINATIONS_OPEN","NOMINATIONS_CLOSED"].includes(season(n.seasonId).state))fail("NOMINATIONS_LOCKED")}
  if(type==="category"&&season(category(id).seasonId).state!=="DRAFT")fail("CATEGORY_FROZEN");
 }
 function publicBallot(b){const rules=d.get(d.policies,category(b.categoryId).policyId).rules;return {voterEligibility:rules.voterEligibility,allowAbstain:rules.allowAbstain,id:b.id,seasonId:b.seasonId,categoryId:b.categoryId,state:b.state,policyCommitment:b.policyCommitment,candidateSetCommitment:b.candidateSetCommitment,...(b.runoffOf?{runoffOf:b.runoffOf,votingStart:b.votingStart,votingEnd:b.votingEnd}:{}),targets:b.candidateIds.map(id=>d.get(d.nominations,id).targetId)}}
 function publicResult(r){return clone(r)}
 return Object.freeze({
  async nominate(context,args){
   return scoped(context,"nominate",args.categoryId,args,async permission=>{
    const c=category(args.categoryId),rules=d.get(d.policies,c.policyId).rules,source=await sources(c,[args.targetId]);
    if(now()>season(c.seasonId).nominationEnd)fail("NOMINATIONS_CLOSED");
    const abuse=await decision("abuse",{action:"NOMINATE",actor:context.account,categoryId:c.id,targetId:args.targetId,policyCommitment:c.policyCommitment});
    let support=null;
    if(rules.nominationMode==="COMMUNITY_THRESHOLD"){
     const r=await decision("support",{categoryId:c.id,targetId:args.targetId,thresholdType:rules.thresholdType,policyCommitment:c.policyCommitment});
     if(!Number.isSafeInteger(r.count)||r.count<0||r.publicOnly!==true||r.distinct!==true)fail("THRESHOLD_UNVERIFIED",503);support=r.count;
    }
    const cur=Object.freeze({...context,curatorAuthorized:permission.curatorAuthorized===true});
    const at=now();if(at>season(c.seasonId).nominationEnd)fail("NOMINATIONS_CLOSED");
    return withAdapters({source,authorize:(x,a)=>x===cur&&a==="nominate",verifyAbuse:()=>abuse.allowed===true,publicSupport:()=>support},()=>awards.nominate(cur,{...args,at}));
   });
  },
  async vote(context,args){
   return scoped(context,"vote",args.ballotId,args,async()=>{
    const b=ballot(args.ballotId),c=category(b.categoryId),rules=d.get(d.policies,c.policyId).rules;
    const abuse=await decision("abuse",{action:"VOTE",actor:context.account,ballotId:b.id,targetId:args.targetId,policyCommitment:b.policyCommitment});
    let proof=null;
    if(rules.voterEligibility!=="WALLET_ONE_ACCOUNT_ONE_VOTE"){
     if(!ref(args.proof))fail("ELIGIBILITY_PROOF_REFERENCE_REQUIRED",400);
     const r=await decision("eligibility",{mode:rules.voterEligibility,actor:context.account,ballotId:b.id,policyCommitment:b.policyCommitment,proofRef:args.proof,...(rules.voterEligibility==="JURY_ONE_MEMBER_ONE_VOTE"?{jurySnapshotRef:rules.jurySnapshotRef}:{})});
     if(r.eligible!==true||r.revoked!==false||r.ballotScoped!==true||!ref(r.voterKey)||rules.voterEligibility==="JURY_ONE_MEMBER_ONE_VOTE"&&r.jurySnapshotRef!==rules.jurySnapshotRef)fail("ELIGIBILITY_INVALID",403);
     proof={eligible:true,ballotId:b.id,policyCommitment:b.policyCommitment,audience:"420hz-awards",expiresAt:r.expiresAt,revoked:false,nullifier:r.voterKey,memberKey:r.voterKey};
    }
    const at=now();if(at>(b.votingEnd??season(b.seasonId).votingEnd))fail("VOTE_CLOSED");
    return withAdapters({verifyAbuse:()=>abuse.allowed===true,verifyIdentity:()=>proof,verifyJury:()=>proof},()=>awards.vote(context,{...args,at}));
   });
  },
  async manage(context,{command,resourceRef,args}){
   if(!args||typeof args!=="object"||Array.isArray(args))fail("INVALID_ARGUMENT",400);
   const action=({curate:"curate",freeze:"freeze",finalize:"finalize"})[command]??"manage";
   return scoped(context,action,resourceRef,{command,args},async()=>{
    const at=now();
    const keys={program:["name"],policy:["version","rules"],season:["programId","policyId","nominationStart","nominationEnd","votingStart","votingEnd"],category:["seasonId","policyId","key","targetType","definitionCommitment","version"],change:["type","to","reasonCommitment"],curate:[],freeze:["categoryId"],finalize:["resultId"],runoff:["resultId","votingStart"],invalidateVote:["reasonCommitment"],badge:["resultId","targetId"],schedule:["seasonId","categoryId","sourceKind","sourceRef","currency","amountMinor"],plan:["scheduleId","resultId"]};
    if(!Object.hasOwn(keys,command)||Object.keys(args).some(k=>!keys[command].includes(k)))fail("INVALID_ARGUMENT",400);
    if(["program","policy","season","category"].includes(command)){
     if(command==="season"&&(!Number.isSafeInteger(args.nominationStart)||args.nominationStart<at))fail("INVALID_WINDOWS");
     if(command==="policy"){const r=args.rules;if(!r||typeof r!=="object"||Array.isArray(r)||Object.keys(r).some(k=>!["nominationMode","selfNomination","maxNominationsPerNominator","voterEligibility","quorumMode","quorumValue","winnerMode","winnerValue","tieMode","allowAbstain","releaseStart","releaseEnd","aiClasses","thresholdValue","thresholdType","eligibleElectorate","electorateSnapshotRef","jurySnapshotRef","runoffDurationMs"].includes(k)))fail("INVALID_POLICY",400);if(r.releaseStart!==undefined||r.releaseEnd!==undefined){if(!Number.isSafeInteger(r.releaseStart)||!Number.isSafeInteger(r.releaseEnd)||r.releaseStart<0||r.releaseStart>r.releaseEnd)fail("INVALID_POLICY",400)}if(r.quorumMode==="MIN_PARTICIPATION_BPS"&&(!Number.isSafeInteger(r.eligibleElectorate)||r.eligibleElectorate<1||!ref(r.electorateSnapshotRef)))fail("INVALID_POLICY",400);if(r.voterEligibility==="JURY_ONE_MEMBER_ONE_VOTE"&&!ref(r.jurySnapshotRef))fail("INVALID_POLICY",400);if(r.tieMode==="RUNOFF_REQUIRED"&&(!Number.isSafeInteger(r.runoffDurationMs)||r.runoffDurationMs<1||r.runoffDurationMs>2592000000))fail("INVALID_POLICY",400);if(r.aiClasses!==undefined&&(!Array.isArray(r.aiClasses)||!r.aiClasses.length||r.aiClasses.some(x=>!ref(x))))fail("INVALID_POLICY",400)}
     const x=d[command]("admin",{...args,id:resourceRef});
     if(command==="category"){const duplicate=[...d.categories.values()].filter(c=>c.seasonId===x.seasonId&&c.key===x.key);if(duplicate.length!==1)fail("CATEGORY_EXISTS");awards.policy(x.id)}
     return x;
    }
    if(command==="change"){
     validateChange(args.type,resourceRef,args.to,at);
     if(args.to==="DISQUALIFIED"&&(!ref(args.reasonCommitment)||args.type!=="nomination"))fail("REASON_REQUIRED",400);
     if(args.reasonCommitment!==undefined&&args.to!=="DISQUALIFIED")fail("INVALID_ARGUMENT",400);
     return d.change("admin",args.type,resourceRef,args.to,args.reasonCommitment);
    }
    if(command==="invalidateVote"){
     const v=d.get(d.votes,resourceRef),b=ballot(v.ballotId);
     if(!["OPEN","CLOSED"].includes(b.state)||v.state!=="ACCEPTED"||!ref(args.reasonCommitment))fail("INVALID_VOTE_INVALIDATION");
     const evidence=await decision("abuse",{action:"INVALIDATE_VOTE",voteId:v.id,ballotId:b.id,reasonCommitment:args.reasonCommitment,policyCommitment:b.policyCommitment});
     if(evidence.invalidate!==true)fail("FORBIDDEN",403);
     d.votes.set(v.id,{...v,state:"INVALIDATED",reasonCommitment:args.reasonCommitment});
     return {id:v.id,state:"INVALIDATED"};
    }
    if(command==="runoff"){
     const r=d.get(d.results,args.resultId),old=ballot(r.ballotId),s=season(r.seasonId),c=category(r.categoryId),rules=d.get(d.policies,c.policyId).rules;
     if(s.state!=="VOTING_CLOSED"||old.state!=="FINALIZED"||r.tally?.outcome!=="RUNOFF_REQUIRED"||rules.tieMode!=="RUNOFF_REQUIRED"||!Number.isSafeInteger(args.votingStart)||args.votingStart<at||[...d.ballots.values()].some(b=>b.runoffOf===r.id))fail("INVALID_RUNOFF");
     const end=args.votingStart+rules.runoffDurationMs;if(!Number.isSafeInteger(end))fail("INVALID_WINDOWS");
     const candidates=old.candidateIds.filter(id=>r.tally.runoffTargets.includes(d.get(d.nominations,id).targetId)).sort();
     if(candidates.length!==r.tally.runoffTargets.length||candidates.length<2)fail("INVALID_RUNOFF");
     const source=await sources(c,r.tally.runoffTargets);
     withAdapters({source},()=>r.tally.runoffTargets.forEach(id=>awards.eligible(c,id,now())));
     return d.put(d.ballots,{id:resourceRef,seasonId:s.id,categoryId:c.id,candidateIds:candidates,candidateSetCommitment:digest420(candidates),policyCommitment:c.policyCommitment,state:"FROZEN",revision:1,runoffOf:r.id,votingStart:args.votingStart,votingEnd:end});
    }
    if(command==="curate"){const n=d.get(d.nominations,resourceRef),source=await sources(category(n.categoryId),[n.targetId]);return withAdapters({source},()=>awards.accept(context,resourceRef))}
    if(command==="freeze"){const c=category(args.categoryId),source=await sources(c,[...d.nominations.values()].filter(n=>n.categoryId===c.id&&n.state==="ACCEPTED").map(n=>n.targetId));return withAdapters({source},()=>awards.freeze(context,{id:resourceRef,categoryId:c.id}))}
    if(command==="finalize"){const b=ballot(resourceRef),c=category(b.categoryId),source=await sources(c,b.candidateIds.map(n=>d.get(d.nominations,n).targetId));return withAdapters({source},()=>awards.finalize(context,{ballotId:b.id,resultId:args.resultId,at:now()}))}
    if(command==="badge"){if([...d.badges.values()].some(b=>b.resultId===args.resultId&&b.targetId===args.targetId))fail("BADGE_EXISTS");return d.badge("admin",{id:resourceRef,...args})}
    if(!prizes)fail("PRIZE_AUTHORITY_REQUIRED",503);
    if(command==="schedule"){
     let funding=null;if(args.amountMinor>0){if(!["TREASURY","GRANTS","PAY"].includes(args.sourceKind))fail("UNAUTHORIZED_FUNDING_SOURCE",400);const r=await decision("funding",{sourceKind:args.sourceKind,sourceRef:args.sourceRef,currency:args.currency,amountMinor:args.amountMinor,seasonId:args.seasonId,categoryId:args.categoryId});funding=r.funding;if(!funding||funding.kind!==args.sourceKind||funding.authorized!==true||funding.availableMinor<args.amountMinor||!Number.isSafeInteger(funding.availableMinor))fail("UNAUTHORIZED_FUNDING_SOURCE",403)}
     const old=prizes.source;prizes.source=()=>funding;try{return prizes.schedule("admin",{...args,id:resourceRef})}finally{prizes.source=old}
    }
    if(command==="plan"){
     const result=d.get(d.results,args.resultId),schedule=prizes.schedules.get(args.scheduleId);if(!schedule)fail("NOT_FOUND",404);
     const plan=prizes.plan("admin",{id:resourceRef,...args,recipients:[...result.winnerTargetIds].sort()});
     // The plan is committed before any external reservation or transfer. Each
     // canonical beneficiary is independently resolved against the frozen result.
     if(plan.totalMinor>0){
      const c=category(result.categoryId),source=await sources(c,result.winnerTargetIds);
      const stored=prizes.records.get(plan.id);
      for(const t of stored.transfers){const item=source(c.targetType,t.recipient);if(!ref(item?.beneficiaryRef)||item.rightsBlocked||item.deleted||item.visibility!=="PUBLIC")fail("PRIZE_BENEFICIARY_UNVERIFIED",503);t.beneficiaryRef=item.beneficiaryRef}
      stored.status="AWAITING_RESERVATION";
      return {id:stored.id,resultId:stored.resultId,currency:stored.currency,totalMinor:stored.totalMinor,status:stored.status};
     }
     return {id:plan.id,resultId:plan.resultId,currency:plan.currency,totalMinor:plan.totalMinor,status:plan.status};
    }
    fail("INVALID_ARGUMENT",400);
   });
  },
  async settle(context,id){
   await authorize(context,"settlePrize",id,{});
   if(!prizes)fail("PRIZE_AUTHORITY_REQUIRED",503);
   const r=prizes.records.get(id);if(!r)fail("NOT_FOUND",404);if(["ZERO_PRIZE","NO_WINNER","SETTLED"].includes(r.status))return prizes.publicAccounting(id);
   let reservation=prizes.reserve.get(id);const schedule=prizes.schedules.get(r.scheduleId),result=d.get(d.results,r.resultId);
   if(!schedule||schedule.commitment!==r.scheduleCommitment||result.resultCommitment!==r.resultCommitment||r.transfers.some(t=>!ref(t.beneficiaryRef)))fail("COMMITMENT_DRIFT",503);
   if(!reservation){
    const claim={reservationKey:digest420([schedule.commitment,result.resultCommitment]),sourceKind:r.sourceKind,sourceRef:r.sourceRef,currency:r.currency,amountMinor:r.totalMinor,scheduleCommitment:schedule.commitment,resultCommitment:result.resultCommitment,transfersCommitment:digest420(r.transfers),transfers:clone(r.transfers)};
    const verified=await decision("reserve",claim);
    if(verified.reserved!==true||verified.atomicIdempotency!==true||!ref(verified.reservationRef))fail("FUNDING_NOT_RESERVED",503);
    reservation={...claim,reservationRef:verified.reservationRef,...(verified.nativeBindings?{nativeBindings:clone(verified.nativeBindings)}:{})};prizes.reserve.set(id,reservation);
    // Persist the canonical reservation before initiating any Pay effect.
    r.status="RESERVED";return prizes.publicAccounting(id);
   }
   if(reservation.amountMinor!==r.totalMinor||reservation.transfersCommitment!==digest420(r.transfers))fail("FUNDING_NOT_RESERVED",503);
   const done=new Map((r.outcomes??[]).map(x=>[x.transferKey,x]));
   for(const t of r.transfers){
    if(done.get(t.transferKey)?.status==="SETTLED")continue;
    if(t.amountMinor===0){done.set(t.transferKey,{transferKey:t.transferKey,amountMinor:0,status:"SETTLED"});continue}
    const claim={transferKey:t.transferKey,recipient:t.recipient,beneficiaryRef:t.beneficiaryRef,amountMinor:t.amountMinor,currency:r.currency,purpose:t.purpose,sourceKind:r.sourceKind,sourceRef:r.sourceRef,reservationRef:reservation.reservationRef,resultCommitment:r.resultCommitment,scheduleCommitment:r.scheduleCommitment,...(reservation.nativeBindings?{nativeBinding:clone(reservation.nativeBindings.find(x=>x.transferKey===t.transferKey))}:{})};
    let receipt=await decision("observePayment",claim);
    if(receipt.transferCommitment!==digest420(claim))fail("PAYMENT_UNVERIFIED",503);
    if(receipt.status==="ABSENT"){
     const permission=await decision("funding",{...claim,action:"SETTLE"});
     if(permission.allowed!==true){done.set(t.transferKey,{transferKey:t.transferKey,amountMinor:t.amountMinor,status:"BLOCKED"});continue}
     // The canonical Pay adapter must make the exact stable transferKey
     // idempotent. Never retry an ambiguous or pending observation as absent.
     const submitted=await decision("submitPayment",claim);
     if(submitted.atomicIdempotency!==true||submitted.transferCommitment!==digest420(claim)||!["ACCEPTED","PENDING","CONFIRMED"].includes(submitted.status))fail("PAYMENT_UNVERIFIED",503);
     receipt=await decision("observePayment",claim);
     if(receipt.transferCommitment!==digest420(claim))fail("PAYMENT_UNVERIFIED",503);
    }
    if(receipt.status==="CONFIRMED"&&ref(receipt.paymentRef)&&receipt.transferCommitment===digest420(claim))done.set(t.transferKey,{transferKey:t.transferKey,amountMinor:t.amountMinor,status:"SETTLED",confirmationRef:receipt.paymentRef,...(reservation.nativeBindings?{nativeReceipt:{transactionHash:receipt.transactionHash,sourceCheckpoint:receipt.sourceCheckpoint}}:{})});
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
   if(kind==="catalog"){if(id!=="catalog")fail("NOT_FOUND",404);return {programs:[...d.programs.values()].filter(p=>p.state!=="DRAFT").map(clone).sort((a,b)=>a.id.localeCompare(b.id)),seasons:[...d.seasons.values()].filter(s=>!["DRAFT","CANCELLED"].includes(s.state)).map(clone).sort((a,b)=>a.id.localeCompare(b.id))}}
   if(kind==="archive"){if(id!=="catalog")fail("NOT_FOUND",404);return [...d.seasons.values()].filter(s=>["FINALIZED","ARCHIVED"].includes(s.state)).map(s=>({id:s.id,programId:s.programId,state:s.state,results:[...d.results.values()].filter(r=>r.seasonId===s.id).map(publicResult),badges:[...d.badges.values()].filter(b=>b.seasonId===s.id).map(clone)})).sort((a,b)=>a.id.localeCompare(b.id))}
   fail("NOT_FOUND",404);
  }
 });
}
