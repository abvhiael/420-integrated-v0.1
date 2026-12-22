// SS-09 non-authoritative design validator and reference calculations. No network, wallet, persistence or write calls.
function requireEconomic(ok,reason){if(!ok)throw new Error(reason);}

function kief(s){requireEconomic(typeof s==="string"&&/^(0|[1-9][0-9]*)$/.test(s)&&s.length<=78,"canonical unsigned kief");const n=BigInt(s);requireEconomic(n<2n**256n,"uint256 overflow");return n;}

function exactKeys(obj,keys){return !!obj&&typeof obj==="object"&&!Array.isArray(obj)&&Object.keys(obj).sort().join("|")===[...keys].sort().join("|");}

function validateSpecification(s,profiles){
 const check=requireEconomic;const types=["POST","THREAD","ARTICLE","MEDIA"];
 check(s.schema==="smoke-signals-economic-specification-v1"&&s.status==="REPOSITORY_DESIGN_ONLY"&&s.financialActivation===false,"design only");
 const r=s.registration;
 check(r.slug==="smoke-signals"&&r.classification==="post-genesis"&&r.serviceIdPreimage==="420/service/smoke-signals/v1"&&r.rewardAppIdPreimage==="420/APP/SMOKE_SIGNALS/V1"&&r.canonicalServiceId===null&&r.canonicalRewardAppId===null&&r.registered===false&&r.activationAllowed===false&&r.hashAlgorithm==="EVM_KECCAK256_UTF8"&&r.publisherCapability==="420/REWARDS/ACTION/PUBLISH_CONTRIBUTION/V1"&&r.publisherScope==="420/REWARDS/SCOPE/APP/V1","unregistered scoped IDs");
 check(exactKeys(r.contributionTypes,types)&&types.every(t=>r.contributionTypes[t]==="420/SMOKE_SIGNALS/REWARD/"+t+"/V1")&&r.exclusiveTypePrecedence.join(",")==="ARTICLE,MEDIA,THREAD,POST","exclusive type IDs");
 const c=s.creator,a=s.sponsored,e=c.eligibility,z=a.eligibility,p=s.privacy,u=s.uniqueness,b=s.accounting;
 check(c.authority==="shared-rewards"&&c.scorer==="SS_ORIGINAL_FIXED_V1"&&c.policy==="SS_ORIGINAL_ELIGIBILITY_V1"&&c.requiredPolicy===true&&a.authority==="cannaseur-attention"&&a.scorer==="SS_ATTENTION_SINGLE_UNIT_V1","separate authorities");
 for(const x of ["publicRoot","publicActiveProfile","originalWork","rightsVerified","moderationClear","verifiedIdentityWallet","explicitOptIn","sourceCurrentAtAccrual","globalUniquenessRequired"])check(e[x]===true,"creator "+x);
 check(e.accountAgeSeconds===604800&&e.maturitySeconds===86400&&e.maxSourceAgeSeconds===604800&&e.maxRootsPerRollingDay===3&&e.maxRootsPerRollingWeek===10,"creator windows");
 for(const x of ["reply","repost","quote","poll-only","sponsored","private","followers","draft","scheduled","deleted","hidden","plagiarized","unverified-rights","synthetic-engagement","duplicate","unresolved-provenance"])check(e.exclude.includes(x),"creator exclude "+x);
 check(c.funding.prefundFullBudget===true&&c.funding.refundSupported===false&&c.funding.communityReserveEntitlement===false&&c.funding.allocationChanged===false&&c.funding.approvedSources.join(",")==="voluntary-sponsor-wallet,approved-community-reward-disbursement,approved-earned-revenue-disbursement","creator funds");
 check(a.unitsPerProof===1&&a.maxObservationAgeSeconds===900&&a.minimumForegroundSeconds===15&&a.maxPerCampaignRollingDay===1&&a.maxAllCampaignsRollingDay===3,"attention window");
 for(const x of ["verifiedIdentityWallet","adultLegalEligibility","independentSponsorAdmission","excludeSponsorAndRelatedOperators","campaignSpecificConsent","globalAppOptIn","currentConsentRevision","campaignBoundVerifier","staticCreativeIntegrity","clearlyLabeled"])check(z[x]===true,"attention "+x);
 check(z.rawTelemetryOnChain===false&&a.funding.sponsorOnly===true&&a.funding.prefundFullBudget===true&&a.funding.refundOnlyAfterClosedAndReservedZero===true,"attention funds");
 for(const x of ["background","autoplay-only","bot","self-attention","forced-click","duplicate","expired","revoked","underage","prohibited-jurisdiction","unapproved-creative"])check(z.exclude.includes(x),"attention exclude "+x);
 check(b.unit==="kief"&&b.decimals===18&&b.creatorCommissionBps===0&&b.sponsoredCommissionBps===0&&b.networkGasSeparate===true&&b.rewardEscrowIsRevenue===false&&b.developerCapBps===1000&&b.commercialPaymentsAuthority==="420Pay","revenue exclusion");
 check(b.netRevenuePolicy==="420/REVENUE/POLICY/APPLICATION_REVENUE/V1"&&exactKeys(b.netRevenueSplitBps,["protocolTreasury","developmentFund","communityFund","applicationGrowthAndLiquidity","leadDeveloperCompensation"])&&b.netRevenueSplitBps.protocolTreasury===3000&&b.netRevenueSplitBps.developmentFund===2500&&b.netRevenueSplitBps.communityFund===2000&&b.netRevenueSplitBps.applicationGrowthAndLiquidity===1500&&b.netRevenueSplitBps.leadDeveloperCompensation===1000,"frozen net revenue");
 check(exactKeys(b.founderCompensationBps,["administrator","andrew","janet"])&&b.founderCompensationBps.administrator===5000&&b.founderCompensationBps.andrew===2500&&b.founderCompensationBps.janet===2500&&b.founderSplitBasis==="authenticated-developer-compensation-only","founder split");
 for(const x of ["defaultOptOut","ordinarySocialWalletFree","consentIndependentOfSocialAccess","creatorPublicChainDisclosure","sponsoredPublicChainDisclosure","privateFingerprintAuthority","retainMinimalReplayTombstones","revocationStopsNewAccrual","earnedClaimsPreserved"])check(p[x]===true,"privacy "+x);
 for(const x of ["rawIdentityOnChain","rawContentOnChain","rawTelemetryOnChain","publicAudienceDossiers","sponsorDirectIdentityAccess"])check(p[x]===false,"privacy "+x);
 check(p.rawAttentionRetentionMaxSeconds===86400&&p.restrictedDisputeEvidenceMaxSeconds===2592000,"retention");
 for(const x of ["requiredAtAllParticipatingPublishers","authoritativeAtomicAdmission","singleCampaignBinding","preExistingRewardsReconciled","unknownHistoryFailsClosed","rotationRetainsSpentKeys","attentionGlobalEngagementBinding"])check(u[x]===true,"uniqueness "+x);
 check(u.perAppNullifierSufficient===false&&u.localDedupSufficient===false&&u.sourceKeyDomain==="420/SMOKE_SIGNALS/REWARD_SOURCE/V1"&&u.globalKeyDomain==="420/ORIGINAL_WORK/UNIQUENESS/V1"&&u.attentionSeparateDomain==="420/SMOKE_SIGNALS/ATTENTION_ENGAGEMENT/V1","unique domains");
 check(Array.isArray(profiles)&&profiles.length===2&&profiles[0].environment==="testnet"&&profiles[1].environment==="production","isolated environment profiles");
 for(const profile of profiles)validateProfile(profile);
 check(kief(profiles[0].creator.maxCampaignBudget)<kief(profiles[1].creator.maxCampaignBudget)&&kief(profiles[0].sponsored.rewardPerUnit)<kief(profiles[1].sponsored.rewardPerUnit),"no testnet profile promotion");
 return Object.freeze({valid:true,financialActivation:false,registered:false,createsCampaigns:false,fundsCampaigns:false,authoritative:false});
}

function validateProfile(p){
 const check=requireEconomic;const test=p.environment==="testnet";
 check(p.schema==="smoke-signals-economic-profile-v1"&&(test||p.environment==="production")&&p.status===(test?"LOCAL_FIXTURE_LIMITS_ONLY":"PROPOSED_LAUNCH_CEILINGS_UNAPPROVED")&&p.enabled===false&&p.approved===false,"inactive environment");
 for(const k of ["chainId","genesisHash","registryRelease","approvalReceipt","canonicalContracts"])check(p[k]===null,"unapproved network binding "+k);
 check(Array.isArray(p.canonicalCampaignIds)&&p.canonicalCampaignIds.length===0&&p.currency==="native-420-kief"&&p.commissionBps===0,"no activation or commission");
 const c=p.creator,a=p.sponsored,types=["POST","THREAD","ARTICLE","MEDIA"];
 check(exactKeys(c.fixedKief,types),"fixed scorer catalogue");
 const expected=test?["1000000000000000","2000000000000000","5000000000000000","2500000000000000"]:["100000000000000000","200000000000000000","500000000000000000","250000000000000000"];
 check(types.every((t,i)=>c.fixedKief[t]===expected[i]),"exact reference valuation");
 const max=kief(c.maxRewardPerContribution),account=kief(c.maxRewardPerAccount),budget=kief(c.maxCampaignBudget),aggregate=kief(c.maxAccountAcrossCampaignsRolling30d);
 check(max===kief(expected[2])&&account===max*10n&&aggregate===account*2n&&budget===kief(test?"4200000000000000000":"420000000000000000000")&&max<=account&&account<=budget&&types.every(t=>kief(c.fixedKief[t])>0n&&kief(c.fixedKief[t])<=max),"creator caps");
 const rate=kief(a.rewardPerUnit),acap=kief(a.maxRewardPerAccount),abudget=kief(a.maxCampaignBudget);
 check(a.maxUnitsPerProof===1&&rate===kief(test?"100000000000000":"10000000000000000")&&acap===rate*10n&&abudget===budget&&rate<=acap&&acap<=abudget,"attention caps");
 for(const v of [c,a])check(v.durationMinSeconds===604800&&v.durationMaxSeconds===2592000&&v.startsAt===null&&v.endsAt===null,"inactive campaign time");
 return true;
}

function preflightCreator(profile,x){
 validateProfile(profile); const c=profile.creator;
 requireEconomic(Object.hasOwn(c.fixedKief,x.type),"unknown type");
 for(const k of ["publicRoot","publicActiveProfile","originalWork","rightsVerified","moderationClear","verifiedIdentityWallet","explicitOptIn","sourceCurrentAtAccrual","globalUniquenessRequired","singleCampaignBound","historyComplete","canonicalBeneficiary"])requireEconomic(x[k]===true,"eligibility "+k);
 requireEconomic(x.campaignActive===true&&Number.isSafeInteger(x.now)&&Number.isSafeInteger(x.startsAt)&&Number.isSafeInteger(x.endsAt)&&Number.isSafeInteger(x.publishedAt)&&Number.isSafeInteger(x.accountCreatedAt),"canonical time inputs");
 requireEconomic(x.endsAt-x.startsAt>=c.durationMinSeconds&&x.endsAt-x.startsAt<=c.durationMaxSeconds&&x.now>=x.startsAt&&x.now<x.endsAt&&x.publishedAt>=x.startsAt&&x.publishedAt<=x.now&&x.now-x.publishedAt>=86400&&x.now-x.publishedAt<=604800&&x.accountCreatedAt<=x.now-604800,"creator eligibility window");
 requireEconomic(Number.isSafeInteger(x.countDay)&&x.countDay>=0&&x.countDay<3&&Number.isSafeInteger(x.countWeek)&&x.countWeek>=0&&x.countWeek<10,"creator frequency");
 requireEconomic(x.previouslyRewarded===false,"global duplicate");
 const amount=kief(c.fixedKief[x.type]),max=kief(c.maxRewardPerContribution),accountCap=kief(x.accountCap),budget=kief(x.budget),funded=kief(x.funded),reserved=kief(x.reserved),accrued=kief(x.accrued),paid=kief(x.paid),earned=kief(x.earned),aggregate=kief(x.aggregateEarned);
 requireEconomic(amount<=max&&accountCap>=amount&&accountCap<=kief(c.maxRewardPerAccount)&&budget>=accountCap&&budget<=kief(c.maxCampaignBudget)&&funded>=reserved&&accrued===paid+reserved&&funded+paid===budget&&earned<=accrued&&aggregate>=earned,"creator accounting");
 requireEconomic(earned+amount<=accountCap&&aggregate+amount<=kief(c.maxAccountAcrossCampaignsRolling30d)&&accrued+amount<=budget&&funded-reserved>=amount,"creator cap or funding exhausted");
 return Object.freeze({eligibleInReferenceModel:true,amountKief:String(amount),authoritative:false,canAccrue:false,canPublish:false});
}

function preflightAttention(profile,x){
 validateProfile(profile);const a=profile.sponsored;
 for(const k of ["verifiedIdentityWallet","adultLegalEligibility","independentSponsorAdmission","excludeSponsorAndRelatedOperators","campaignSpecificConsent","globalAppOptIn","currentConsentRevision","campaignBoundVerifier","staticCreativeIntegrity","clearlyLabeled","explicitAction","foregroundVerified","canonicalBeneficiary","uniqueEngagement"])requireEconomic(x[k]===true,"attention eligibility "+k);
 for(const k of ["now","startsAt","endsAt","observedAt","consentChangedAt","eligibilityChangedAt","foregroundSeconds","campaignDayCount","allCampaignDayCount","units"])requireEconomic(Number.isSafeInteger(x[k])&&x[k]>=0,"attention integer "+k);
 requireEconomic(x.campaignActive===true&&x.endsAt-x.startsAt>=a.durationMinSeconds&&x.endsAt-x.startsAt<=a.durationMaxSeconds&&x.now>=x.startsAt&&x.now<x.endsAt&&x.observedAt>=x.startsAt&&x.observedAt<x.endsAt&&x.observedAt<=x.now&&x.now-x.observedAt<=900&&x.observedAt>x.consentChangedAt&&x.observedAt>x.eligibilityChangedAt&&x.foregroundSeconds>=15&&x.units===1&&x.campaignDayCount<1&&x.allCampaignDayCount<3,"attention window or frequency");
 const rate=kief(x.rate),budget=kief(x.budget),cap=kief(x.accountCap),funded=kief(x.funded),paid=kief(x.paid),reserved=kief(x.reserved),refunded=kief(x.refunded),earned=kief(x.earned);
 requireEconomic(rate>0n&&rate<=kief(a.rewardPerUnit)&&cap>=rate&&cap<=kief(a.maxRewardPerAccount)&&budget>=cap&&budget<=kief(a.maxCampaignBudget)&&funded===budget&&refunded===0n&&paid+reserved<=funded&&earned<=paid+reserved&&x.closed===false,"attention accounting");
 requireEconomic(earned+rate<=cap&&paid+reserved+rate<=budget,"attention cap or funding exhausted");
 return Object.freeze({eligibleInReferenceModel:true,amountKief:String(rate),authoritative:false,canCommitProof:false,canAccrue:false});
}

function reconcileAccounting(path,x){
 const b=kief(x.budget),f=kief(x.funded),r=kief(x.reserved),p=kief(x.paid),a=kief(x.accrued);
 requireEconomic(a===r+p&&a<=b,"accrual equals paid plus reserved");
 if(path==="creator"){requireEconomic(f>=r&&f+p===b,"creator pool remaining funding");return {availableKief:String(f-r),remainingBudgetKief:String(b-a)};}
 requireEconomic(path==="sponsored","path");const refund=kief(x.refunded);requireEconomic(f===b&&p+r+refund<=f&&(!refund||x.closed===true&&r===0n),"attention liability and refund");
 return {availableKief:String(f-p-r-refund),remainingBudgetKief:String(b-a),liabilityKief:String(f-p-refund)};
}
export {kief,validateSpecification,validateProfile,preflightCreator,preflightAttention,reconcileAccounting};
