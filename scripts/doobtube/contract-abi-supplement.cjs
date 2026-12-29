// Compare the retained compiler ABI against concrete owners, then compile only
// descriptor roots not present in the original evidence. No runtime suite here.
const fs=require('node:fs'), crypto=require('node:crypto');
const solc=require(process.argv[2]),{keccak_256}=require(process.argv[3]);
const original=JSON.parse(fs.readFileSync(process.argv[4]));
const output=process.argv[5];
const sha=v=>crypto.createHash('sha256').update(v).digest('hex');
const type=p=>p.type.startsWith('tuple')?'('+p.components.map(type).join(',')+')'+p.type.slice(5):p.type;
const sig=f=>f.name+'('+f.inputs.map(type).join(',')+')';
const old=new Map(original.contracts.map(c=>[c.name,c]));
const mapping={
 IMediaOperatorJobs420:'MediaOperatorRegistry420',IMediaSLAJobs420:'MediaSLA420',IMediaSettlementJobs420:'MediaSettlement420',
 IMediaCapabilityRegistry420:'MediaCapabilityRegistry420',IMediaSettlementCanonical420:'MediaSettlement420',
 IMediaJobPayCompute420:'MediaJobMarket420',IMediaOperatorPayCompute420:'MediaOperatorRegistry420',
 IMediaPayRegistry420:'PaymentRegistry420',IMediaComputeJob420:'ComputeJobRegistry420',
 IMediaComputeFunding420:'ComputeEscrowFunding420',IMediaComputeMatch420:'ComputeAcceptedPriceMatch420',
 IMediaComputeProvider420:'ComputeProviderRegistry420',IMediaComputeEntitlement420:'ComputeVerifiedEntitlement420',
 IMediaJobSettlement420:'MediaJobMarket420',ICompute420:'ComputeRouter420'
};
const matches=[];
for(const [iface,target] of Object.entries(mapping)){
 const i=old.get(iface),t=old.get(target);if(!i||!t)throw Error(iface+' '+target);
 const fns=new Map(t.abi.filter(x=>x.type==='function').map(x=>[sig(x),x]));
 const checks=i.abi.filter(x=>x.type==='function').map(x=>{
  const y=fns.get(sig(x));if(!y||JSON.stringify(x.outputs.map(type))!==JSON.stringify(y.outputs.map(type)))throw Error(iface+' '+sig(x)+' ABI mismatch');
  if(['view','pure'].includes(x.stateMutability)&&!['view','pure'].includes(y.stateMutability))throw Error('mutability mismatch '+sig(x));
  return {signature:sig(x),selector:'0x'+keccak_256(sig(x)).slice(0,8),outputs:x.outputs.map(type)};
 });
 matches.push({interface:iface,implementation:target,functions:checks});
}
const descriptors=[
 'contracts/config/resource/resource-audit-8-deployment-package.json',
 'contracts/config/rights/rights-audit-4-release-materialization.json',
 'contracts/config/pay/pay-audit-6-deployment-package.json',
 'contracts/config/compute-market/cmp-1.2.9-testnet-deployment-evidence.json',
 'contracts/config/compute-market/cmp-1.3.15-worker-release-candidate.json',
 'contracts/config/compute-market/cmp-1.4.11-verifier-release-candidate.json',
 'contracts/config/compute-market/cmp-1.5.12-release-candidate.json',
 'wallet/deployment-inventory.json',
 'contracts/config/accounts/genesis-account-decision-1.json',
 'contracts/config/genesis-dapp-contract-map.json',
 'docs/420-MEDIA-PAY-COMPUTE.md'
];
const oldPaths=new Set(original.inputs.map(x=>x.path)), extra=new Set(), records=[];
function collect(v,out){if(!v||typeof v!=='object')return;if(typeof v.source==='string'&&v.source.startsWith('contracts/src/')&&v.source.endsWith('.sol'))out.add(v.source);for(const x of Object.values(v))collect(x,out)}
for(const p of descriptors){
 const raw=fs.readFileSync(p),j=p.endsWith('.json')?JSON.parse(raw):null, paths=new Set();
 if(j)collect(j,paths);
 for(const x of paths)if(!oldPaths.has(x))extra.add(x);
 records.push({path:p,sha256:sha(raw),status:j?.status||null,liveQualified:j?.live_qualified??j?.readyForLiveTestnet??null,contractSources:[...paths].sort()});
}
// Explicit canonical external dependencies of Resource and Wallet, not owned by DoobTube.
for(const p of ['contracts/src/apps/Names420.sol','contracts/src/vault/AssetVault420.sol','contracts/src/vault/VaultRegistry420.sol','contracts/src/vault/VaultAccounting420.sol','contracts/src/vault/VaultPolicyRegistry420.sol'])if(!oldPaths.has(p))extra.add(p);
const sources=Object.fromEntries([...extra].map(p=>[p,{content:fs.readFileSync(p,'utf8')}]));
const read=p=>p.startsWith('contracts/src/')&&fs.existsSync(p)?{contents:fs.readFileSync(p,'utf8')}:{error:'unresolved '+p};
if(!solc.version().startsWith('0.8.24+'))throw Error(solc.version());
const comp=JSON.parse(solc.compile(JSON.stringify({language:'Solidity',sources,settings:{evmVersion:'cancun',optimizer:{enabled:true,runs:200},viaIR:true,outputSelection:{'*':{'*':['abi','evm.methodIdentifiers'],'':['ast']}}}}),{import:read}));
for(const e of comp.errors||[])if(e.severity==='error')throw Error(e.formattedMessage);
const additional=[], inputs=[];
for(const [p,s] of Object.entries(comp.sources)){
 if(oldPaths.has(p))continue;
 inputs.push({path:p,sha256:sha(fs.readFileSync(p)),imports:s.ast.nodes.filter(n=>n.nodeType==='ImportDirective').map(n=>n.absolutePath)});
 for(const n of s.ast.nodes.filter(n=>n.nodeType==='ContractDefinition')){
  const c=comp.contracts[p]?.[n.name];if(!c)continue;
  const methods=c.abi.filter(x=>x.type==='function').map(x=>({signature:sig(x),selector:'0x'+keccak_256(sig(x)).slice(0,8)}));
  for(const m of methods)if(c.evm.methodIdentifiers[m.signature]!==m.selector.slice(2))throw Error('selector mismatch '+m.signature);
  additional.push({path:p,name:n.name,kind:n.contractKind,abi_sha256:sha(JSON.stringify(c.abi)),abi:c.abi,methods,events:c.abi.filter(x=>x.type==='event').map(x=>({signature:sig(x),topic:'0x'+keccak_256(sig(x))})),surface:n.nodes.filter(x=>x.nodeType==='FunctionDefinition'||x.nodeType==='ModifierDefinition'||x.nodeType==='VariableDeclaration'&&x.stateVariable&&(x.mutability==='immutable'||x.constant)).map(x=>({kind:x.kind||x.nodeType,name:x.name,visibility:x.visibility,mutability:x.stateMutability||x.mutability,modifiers:(x.modifiers||[]).map(m=>m.modifierName.name||m.modifierName.namePath)}))});
 }
}
for(const p of extra)if(!inputs.some(x=>x.path===p))throw Error('missing descriptor root '+p);
const report={source_sha:process.env.EXPECTED_SHA,original_source_sha:original.source_sha,compiler:solc.version(),interfaceMatches:matches,descriptors:records,additionalRoots:[...extra].sort(),additionalInputs:inputs,additionalContracts:additional,scope:'Static ABI shape, constructor and event reconciliation; owner-side descriptor candidates not assumed live or directly called by DoobTube'};
fs.writeFileSync(output,JSON.stringify(report,null,2)+'\n');
console.log(JSON.stringify({interfacePairs:matches.length,matchedFunctions:matches.reduce((a,x)=>a+x.functions.length,0),additionalRoots:extra.size,additionalSources:inputs.length,additionalContracts:additional.length,additionalFunctions:additional.reduce((a,x)=>a+x.methods.length,0),additionalEvents:additional.reduce((a,x)=>a+x.events.length,0)}));
