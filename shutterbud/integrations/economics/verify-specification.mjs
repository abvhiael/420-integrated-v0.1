import {execFileSync} from "node:child_process";
import {readFileSync,writeFileSync} from "node:fs";
import assert from "node:assert/strict";
import {validateSpecification,validateProfile} from "./economic-policy.mjs";
const load=n=>JSON.parse(readFileSync(new URL(n,import.meta.url)));
const audit=load("audit.json"),spec=load("economic-specification.json"),ids=validateSpecification(spec);
assert.equal(audit.auditedCommit,spec.auditedCommit);
assert.equal(audit.sources.length,50);
assert.equal(new Set(audit.sources.map(x=>x.path)).size,50);
const git=(...args)=>execFileSync("git",args,{encoding:"utf8"}).trim();
for(const p of audit.sources){assert.match(p.gitBlob,/^[0-9a-f]{40}$/);assert.equal(git("rev-parse",audit.auditedCommit+":"+p.path),p.gitBlob);assert.equal(git("hash-object",p.path),p.gitBlob);}
const manifest=JSON.parse(readFileSync("shutterbud/manifest.json","utf8"));
assert.equal(manifest.registered,false);assert.equal(manifest.registryId,null);assert.equal(manifest.launchEnabled,false);assert.equal(manifest.walletRequiredForSocial,false);assert.equal(manifest.settlementRequiresCanonicalWallet,true);
for(const k of ["creatorRewards","sponsoredAttention","payments","subscriptions","tips","commerce","chainWrites","settlement"])assert.equal(manifest.capabilities[k],false);
assert.equal(manifest.economicPolicy.creatorRewards,"disabled");assert.equal(manifest.economicPolicy.sponsoredAttention,"disabled");assert.equal(manifest.economicPolicy.commercialPayments,"disabled");assert.equal(manifest.economicPolicy.rates,null);assert.equal(manifest.economicPolicy.budget,null);
validateProfile(load("economic-testnet.json"));validateProfile(load("economic-production.json"));
const report={head:git("rev-parse","HEAD"),auditedCommit:audit.auditedCommit,verifiedSourcePins:audit.sources.length,ids,manifestFinancialCapabilitiesDisabled:true,referenceOnly:true,contractsDeployed:false,financialActivation:false};console.log(JSON.stringify(report,null,2));if(process.argv[2])writeFileSync(process.argv[2],JSON.stringify(report,null,2)+"\n");
