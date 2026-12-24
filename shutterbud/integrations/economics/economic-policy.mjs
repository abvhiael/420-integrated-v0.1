// Inspection-only SB-09 reference model. Never an authority, signer or runtime activation path.
import {keccak256Hex} from "../../../wallet/web/core/keccak.js";
import {createHmac} from "node:crypto";
const fail=m=>{throw new Error(m)};
const must=(v,m)=>{if(!v)fail(m)};
const U=(v)=>{must(typeof v==="string"&&/^(0|[1-9][0-9]{0,77})$/.test(v),"integer kief");const n=BigInt(v);must(n<2n**256n,"uint256");return n};
const T=v=>{must(Number.isSafeInteger(v)&&v>=0,"timestamp or count");return v};
const keys=(o,k)=>{must(o&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).sort().join("|")===[...k].sort().join("|"),"unexpected/missing fields")};
const positive=(v)=>{const n=U(v);must(n>0n,"positive amount");return n};
const exact=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
const classes=["PHOTO","CAROUSEL","REEL"];
export const identifier=s=>keccak256Hex(new TextEncoder().encode(s));
export function validateSpecification(s){
 must(s.schema==="shutterbud-economic-specification-v1"&&s.status==="REPOSITORY_SPECIFICATION_ONLY"&&s.financialActivation===false,"spec disabled");
 const r=s.registration;must(r.slug==="shutterbud"&&r.classification==="post-genesis"&&r.componentType==="APPLICATION"&&r.registered===false&&r.activationAllowed===false&&r.canonicalServiceId===null&&r.canonicalRewardAppId===null,"registration disabled");
 must(r.serviceIdPreimage==="420/service/shutterbud/v1"&&r.rewardAppIdPreimage==="420/APP/SHUTTERBUD/V1"&&r.hashAlgorithm==="EVM_KECCAK256_UTF8","identity domain");
 keys(r.contributionTypes,classes);for(const k of classes)must(r.contributionTypes[k]==="420/SHUTTERBUD/REWARD/"+k+"/V1","type domain");
 const ids=[r.serviceIdPreimage,r.rewardAppIdPreimage,...Object.values(r.contributionTypes)].map(identifier);
 must(new Set(ids).size===5,"distinct IDs");for(const other of ["420/APP/BONG_GOGGLES/V1","420/APP/SMOKE_SIGNALS/V1","420Town"])must(!ids.includes(identifier(other)),"cross-app ID collision");
 const c=s.creator,a=s.attention,p=s.privacy,u=s.uniqueness;
 must(exact(c.requiredFacts,["activePublicDiscoverableProfile","publicPublishedRoot","canonicalMediaReady","originalMediaProvenance","rightsVerified","moderationClear","verifiedCurrentWallet","independentReview","creatorAppConsent","canonicalWalletConsent","sourceCurrent","historicalCoverageComplete","globalAdmissionReady","singleApprovedCampaign","currentAuthorization","fundingVerified"])&&exact(a.requiredFacts,["verifiedCurrentWallet","lawfulAdultAdmission","jurisdictionApproved","creativeRightsApproved","creativeDigestMatched","sponsoredDisclosure","appOptIn","globalWalletOptIn","explicitCampaignOptIn","currentConsentRevisions","currentEligibility","independentHumanReview","approvedVerifier","approvedOperator","relatedPartyExcluded","crossPlacementAuthorityReady","fundingVerified","explicitRewardAction"])&&exact(c.excluded,["exposure","highlight","gallery","collection","comment","reply","repost","duplicate","quote","sponsored","private","followers","draft","scheduled","deleted","hidden","rights-disputed","unresolved-collaborator-rights","unverified-provenance","derivative-only","synthetic-engagement"])&&exact(a.excluded,["background","autoplay-only","bot","self-attention","related-party","forced-click","purchase-required","duplicate","expired","revoked","underage","unknown-age","prohibited-jurisdiction","unapproved-creative"]),"frozen facts and exclusions");
 must(exact(c.eligible,{"PHOTO":{"kind":"post","minPrimary":1,"maxPrimary":1,"mime":"image"},"CAROUSEL":{"kind":"post","minPrimary":2,"maxPrimary":10,"mime":"image"},"REEL":{"kind":"reel","minPrimary":1,"maxPrimary":1,"mime":"video"}})&&c.authority==="shared-rewards"&&a.authority==="cannaseur-attention","frozen classification and authority");
 must(c.accountMinAgeSeconds===604800&&c.sourceMinAgeSeconds===86400&&c.sourceMaxAgeSeconds===604800&&c.reviewMaxLifetimeSeconds===120&&c.rootsPerRollingDay===3&&c.rootsPerRollingWeek===10&&c.requiredPolicy===true,"creator policy");
 must(c.funding.prefundExact===true&&c.funding.refundSupported===false&&c.funding.allocationEntitlement===false,"creator funding");
 must(a.unitsPerProof===1&&a.minForegroundSeconds===15&&a.maxObservationAgeSeconds===900&&a.perCampaignRollingDay===1&&a.allCampaignsRollingDay===3&&a.refundOnlyClosedAndZeroReserved===true,"attention policy");
 must(c.window==="[startsAt,endsAt)"&&a.window===c.window,"half-open windows");
 must(p.defaultOptOut===true&&p.ordinarySocialWalletFree===true&&p.rawIdentityOnChain===false&&p.rawContentOnChain===false&&p.rawTelemetryOnChain===false&&p.sponsorIdentityAccess===false&&p.rawAttentionMaxSeconds===86400&&p.disputeEvidenceMaxSeconds===2592000&&p.earnedClaimsPreserved===true,"privacy");
 must(u.requireCanonicalAdmissionAtomic===true&&u.unknownHistoryFailsClosed===true&&u.rotationPreservesSpentKeys===true&&u.localDedupSufficient===false&&u.independentVerifierCountersSufficient===false&&u.stableAcrossAppAndCampaign===true,"global uniqueness");
 must(s.accounting.decimals===18&&s.accounting.creatorCommissionBps===0&&s.accounting.sponsoredCommissionBps===0&&s.accounting.escrowIsRevenue===false&&s.accounting.gasSeparate===true&&exact(s.accounting.applicationNetRevenueBps,[3000,2500,2000,1500,1000])&&exact(s.accounting.developerCompensationSplitBps,[5000,2500,2500]),"accounting");
 return Object.freeze({serviceId:ids[0],rewardAppId:ids[1],types:Object.fromEntries(classes.map((k,i)=>[k,ids[i+2]])),authoritative:false,activationAllowed:false});
}
export function validateProfile(p){
 keys(p,["schema","environment","status","enabled","approved","chainId","genesisHash","registryRelease","approvalReceipt","canonicalContracts","canonicalCampaignIds","currency","creator","attention","commissionBps"]);
 must(p.schema==="shutterbud-economic-profile-v1"&&["testnet","production"].includes(p.environment),"profile environment");
 must(p.status===(p.environment==="testnet"?"LOCAL_FIXTURE_LIMITS_ONLY":"PROPOSED_LAUNCH_CEILINGS_UNAPPROVED"),"profile status");
 must(p.enabled===false&&p.approved===false&&p.chainId===null&&p.genesisHash===null&&p.registryRelease===null&&p.approvalReceipt===null&&p.canonicalContracts===null&&Array.isArray(p.canonicalCampaignIds)&&!p.canonicalCampaignIds.length,"no activation");
 must(p.currency==="native-420-kief"&&p.commissionBps===0,"currency");
 const c=p.creator,a=p.attention;
 keys(c,["fixedKief","maxRewardPerContribution","maxRewardPerAccount","maxCampaignBudget","maxAccountAcrossCampaignsRolling30d","durationMinSeconds","durationMaxSeconds","startsAt","endsAt"]);
 keys(a,["rewardPerUnit","maxUnitsPerProof","maxRewardPerAccount","maxCampaignBudget","durationMinSeconds","durationMaxSeconds","startsAt","endsAt"]);
 keys(c.fixedKief,classes);
 const scale=p.environment==="testnet"?1n:100n;
 const fixed={PHOTO:1000000000000000n,CAROUSEL:2000000000000000n,REEL:2500000000000000n};
 for(const k of classes)must(positive(c.fixedKief[k])===fixed[k]*scale,"frozen reference rate");
 for(const [v,n] of [[c.maxRewardPerContribution,5000000000000000n],[c.maxRewardPerAccount,50000000000000000n],[c.maxCampaignBudget,4200000000000000000n],[c.maxAccountAcrossCampaignsRolling30d,100000000000000000n],[a.rewardPerUnit,100000000000000n],[a.maxRewardPerAccount,1000000000000000n],[a.maxCampaignBudget,4200000000000000000n]])must(positive(v)===n*scale,"frozen ceiling");
 for(const x of [c,a])must(x.durationMinSeconds===604800&&x.durationMaxSeconds===2592000&&x.startsAt===null&&x.endsAt===null,"inactive window");
 must(a.maxUnitsPerProof===1,"one attention unit");
 return Object.freeze({environment:p.environment,authoritative:false,activationAllowed:false});
}
export function classify(root){
 if(root?.kind==="post"&&Array.isArray(root.primaryMimes)&&root.primaryMimes.every(x=>x==="image/png"||x==="image/jpeg")){
  if(root.primaryMimes.length===1)return "PHOTO";
  if(root.primaryMimes.length>=2&&root.primaryMimes.length<=10)return "CAROUSEL";
 }
 if(root?.kind==="reel"&&Array.isArray(root.primaryMimes)&&root.primaryMimes.length===1&&root.primaryMimes[0]==="video/webm")return "REEL";
 return null;
}
const fact=(required,facts)=>must(required.every(k=>facts?.[k]===true),"missing verified reference fact");
function window(now,c,range){T(now);T(c.startsAt);T(c.endsAt);must(c.endsAt-c.startsAt>=range.durationMinSeconds&&c.endsAt-c.startsAt<=range.durationMaxSeconds&&now>=c.startsAt&&now<c.endsAt,"campaign window")}
const count=(xs,now,age)=>{must(Array.isArray(xs)&&xs.length<=10000,"bounded usage");return xs.filter(x=>{T(x.at);must(x.at<=now,"future usage");return now-x.at<age})};
function result(amount,kind){return Object.freeze({kind,referenceKief:amount.toString(),authoritative:false,activationAllowed:false})}
export function creatorReference(s,p,x){
 validateSpecification(s);validateProfile(p);const c=s.creator,r=p.creator,now=T(x.now);
 fact(c.requiredFacts,x.facts);const kind=classify(x.root);must(kind!==null&&kind===x.campaign.kind,"one original class");
 must(Array.isArray(x.flags)&&x.flags.length===0,"excluded source");
 for(const v of [x.accountCreatedAt,x.publishedAt,x.reviewIssuedAt,x.reviewExpiresAt])T(v);
 window(now,x.campaign,r);must(now-x.accountCreatedAt>=c.accountMinAgeSeconds&&x.publishedAt>=x.campaign.startsAt&&now-x.publishedAt>=c.sourceMinAgeSeconds&&now-x.publishedAt<=c.sourceMaxAgeSeconds,"source age");
 must(x.reviewIssuedAt<=now&&now<x.reviewExpiresAt&&x.reviewExpiresAt-x.reviewIssuedAt<=c.reviewMaxLifetimeSeconds,"review age");
 must(x.sourceSpent===false&&x.fingerprintSpent===false&&x.designatedCampaign===x.campaign.id&&x.beneficiary===x.canonicalBeneficiary&&typeof x.beneficiary==="string"&&/^0x[0-9a-fA-F]{40}$/.test(x.beneficiary)&&!/^0x0{40}$/i.test(x.beneficiary),"binding or replay");
 const amount=U(r.fixedKief[kind]),cap=positive(x.campaign.contributionCap),account=positive(x.campaign.accountCap),budget=positive(x.campaign.budget);
 must(amount<=cap&&cap<=U(r.maxRewardPerContribution)&&cap<=account&&account<=U(r.maxRewardPerAccount)&&account<=budget&&budget<=U(r.maxCampaignBudget),"creator caps");
 const accrued=U(x.accrued),paid=U(x.paid),reserved=U(x.reserved),remaining=U(x.fundedRemaining);
 must(U(x.deposits)===budget&&remaining+paid===budget&&accrued===paid+reserved&&reserved<=remaining&&accrued+amount<=budget&&remaining-reserved>=amount&&U(x.accountEarned)+amount<=account,"creator funds");
 for(const usage of [x.subjectUsage,x.walletUsage]){
  must(count(usage,now,86400).length<c.rootsPerRollingDay&&count(usage,now,604800).length<c.rootsPerRollingWeek,"creator frequency");
  must(count(usage,now,2592000).reduce((a,b)=>a+U(b.amount),0n)+amount<=U(r.maxAccountAcrossCampaignsRolling30d),"rolling money cap");
 }
 return result(amount,kind);
}
export function attentionReference(s,p,x){
 validateSpecification(s);validateProfile(p);const a=s.attention,r=p.attention,now=T(x.now);
 fact(a.requiredFacts,x.facts);must(Array.isArray(x.flags)&&x.flags.length===0,"excluded attention");window(now,x.campaign,r);
 for(const v of [x.observedAt,x.appChangedAt,x.globalChangedAt,x.campaignChangedAt,x.eligibleAt,x.foregroundSeconds])T(v);
 must(x.observedAt>=x.campaign.startsAt&&x.observedAt<x.campaign.endsAt&&x.observedAt<=now&&now-x.observedAt<=a.maxObservationAgeSeconds&&x.observedAt>Math.max(x.appChangedAt,x.globalChangedAt,x.campaignChangedAt,x.eligibleAt)&&x.foregroundSeconds>=a.minForegroundSeconds,"observation");
 must(x.units===1&&x.engagementSpent===false&&x.account===x.canonicalAccount&&typeof x.account==="string"&&/^0x[0-9a-fA-F]{40}$/.test(x.account)&&!/^0x0{40}$/i.test(x.account),"proof binding");
 for(const usage of [x.subjectUsage,x.walletUsage]){const recent=count(usage,now,86400);must(recent.length<a.allCampaignsRollingDay&&recent.filter(v=>v.campaign===x.campaign.id).length<a.perCampaignRollingDay,"attention frequency")}
 const amount=positive(x.campaign.rate),account=positive(x.campaign.accountCap),budget=positive(x.campaign.budget);
 must(amount<=U(r.rewardPerUnit)&&amount<=account&&account<=U(r.maxRewardPerAccount)&&account<=budget&&budget<=U(r.maxCampaignBudget),"attention caps");
 const funded=U(x.funded),paid=U(x.paid),reserved=U(x.reserved),refunded=U(x.refunded);
 must(x.closed===false&&funded===budget&&refunded===0n&&paid+reserved+amount<=funded&&U(x.accountEarned)+amount<=account,"attention funding");
 return result(amount,"SPONSORED_ATTENTION");
}
export function unusedAttention(x){
 const funded=U(x.funded),paid=U(x.paid),reserved=U(x.reserved),refunded=U(x.refunded);
 must(x.closed===true&&typeof x.sponsor==="string"&&/^0x[0-9a-fA-F]{40}$/.test(x.sponsor)&&!/^0x0{40}$/i.test(x.sponsor)&&x.caller===x.sponsor&&reserved===0n&&paid+refunded<=funded,"refund boundary");
 return result(funded-paid-refunded,"SPONSOR_REFUND");
}
// Test-only derivation; governed reviewer key never shipped to browsers.
export function privateFingerprint(key,domain,bytes){
 must(Buffer.isBuffer(key)&&key.length===32&&Buffer.isBuffer(bytes),"fingerprint input");
 must(["420/ORIGINAL_WORK/UNIQUENESS/V1/media-sha256","420/ORIGINAL_WORK/UNIQUENESS/V1/text","420/ORIGINAL_WORK/SUBJECT/V1","420/ATTENTION/SUBJECT/V1","420/ATTENTION/ENGAGEMENT/V1","420/SHUTTERBUD/REWARD_SOURCE/V1"].includes(domain),"fingerprint domain");
 return "0x"+createHmac("sha256",key).update(domain).update("\0").update(bytes).digest("hex");
}
