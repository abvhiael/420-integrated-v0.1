// DT-R02: compile only the selected dependency roots and their import closure.
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto');
const solc=require(process.argv[2]),{keccak_256}=require(process.argv[3]);
const output=process.argv[4], root='contracts/src/';
const spec=JSON.parse(fs.readFileSync('docs/doobtube/DOOBTUBE-CONTRACT-INVENTORY.json'));
const sha=s=>crypto.createHash('sha256').update(s).digest('hex');
const canonical=p=>p.type.startsWith('tuple')?'('+p.components.map(canonical).join(',')+')'+p.type.slice(5):p.type;
const signature=x=>x.name+'('+x.inputs.map(canonical).join(',')+')';
const sources={}, roots=new Map();
for(const [group,files] of Object.entries(spec.groups))for(const f of files){roots.set(root+f,group);sources[root+f]={content:fs.readFileSync(root+f,'utf8')};}
const read=p=>{if(!p.startsWith(root)||!fs.existsSync(p))return {error:'unresolved '+p};const content=fs.readFileSync(p,'utf8');sources[p]={content};return {contents:content};};
if(!solc.version().startsWith('0.8.24+'))throw Error(solc.version());
const compiled=JSON.parse(solc.compile(JSON.stringify({language:'Solidity',sources,settings:{evmVersion:'cancun',optimizer:{enabled:true,runs:200},viaIR:true,outputSelection:{'*':{'*':['abi','evm.methodIdentifiers'],'':['ast']}}}}),{import:read}));
for(const e of compiled.errors||[])if(e.severity==='error')throw Error(e.formattedMessage);
const contracts=[],inputs=[];
for(const [p,s] of Object.entries(compiled.sources)){
 const source=fs.readFileSync(p,'utf8'); inputs.push({path:p,sha256:sha(source),imports:s.ast.nodes.filter(n=>n.nodeType==='ImportDirective').map(n=>n.absolutePath)});
 for(const n of s.ast.nodes.filter(n=>n.nodeType==='ContractDefinition')){
  const c=compiled.contracts[p]?.[n.name]; if(!c)continue;
  const surface=n.nodes.filter(x=>x.nodeType==='FunctionDefinition'||x.nodeType==='ModifierDefinition'||x.nodeType==='VariableDeclaration'&&x.stateVariable&&(x.mutability==='immutable'||x.constant)).map(x=>({kind:x.kind||x.nodeType,name:x.name,visibility:x.visibility,mutability:x.stateMutability||x.mutability,modifiers:(x.modifiers||[]).map(m=>m.modifierName.name||m.modifierName.namePath)}));
  const methods=c.abi.filter(x=>x.type==='function').map(x=>({signature:signature(x),selector:'0x'+keccak_256(signature(x)).slice(0,8)}));
  for(const m of methods)if(c.evm.methodIdentifiers[m.signature]!==m.selector.slice(2))throw Error('selector mismatch '+m.signature);
  contracts.push({path:p,group:roots.get(p)||'solidity_import_closure',name:n.name,kind:n.contractKind,abstract:n.abstract,abi_sha256:sha(JSON.stringify(c.abi)),abi:c.abi,methods,events:c.abi.filter(x=>x.type==='event').map(x=>({signature:signature(x),topic:'0x'+keccak_256(signature(x))})),surface});
 }
}
for(const p of roots.keys())if(!inputs.some(x=>x.path===p))throw Error('missing root '+p);
const market=contracts.find(x=>x.name==='MediaJobMarket420');
const expected=['jobs(bytes32)','acceptJob(bytes32,bytes32)','markRunning(bytes32)','commitResult(bytes32,bytes32)'];
const selectors=expected.map(s=>{const m=market.methods.find(x=>x.signature===s);if(!m)throw Error(s);return m});
const job=market.abi.find(x=>x.type==='function'&&x.name==='jobs');
if(job.outputs.length!==13)throw Error('Media jobs ABI word count changed');
const jobCreated=market.events.find(x=>x.signature.startsWith('JobCreated('));
const descriptor=spec.descriptors.map(p=>({path:p,sha256:sha(fs.readFileSync(p))}));
const serviceIds=fs.readFileSync(root+'libraries/ServiceIds420.sol','utf8');
const deps=JSON.parse(fs.readFileSync('docs/doobtube/DOOBTUBE-DEPENDENCY-INVENTORY.json'));
const serviceBindings=deps.dependencies.map(x=>({name:x.name,id:x.service_id,hash:'0x'+keccak_256(x.service_id),genesisCanonical:serviceIds.includes('"'+x.service_id+'"')}));
if(serviceBindings.filter(x=>!x.genesisCanonical).map(x=>x.name).join(',')!=='420Media')throw Error('unexpected service identity change');
const addr=JSON.parse(fs.readFileSync('contracts/config/system-addresses.json'));
if(/doobtube/i.test(JSON.stringify(addr)))throw Error('unexpected app reservation');
const consumer=JSON.parse(fs.readFileSync('config/genesis-consumer-services.json'));
if(consumer.services.some(x=>/doobtube/i.test(x.id)))throw Error('shadow service');
const entry=JSON.parse(fs.readFileSync('config/genesis-application-decision-2.json')).entries.find(x=>x.name==='DoobTube');
if(!entry||entry.contracts_required||entry.release_enabled||entry.existing_authority!=='420Media')throw Error('catalogue authority mismatch');
const econ=JSON.parse(fs.readFileSync('contracts/config/application-revenue-policy-v1.json'));
if(econ.basis!=='NET_PROTOCOL_REVENUE'||econ.developmentCompensation.maxBpsV1!==1000)throw Error('revenue policy drift');
const evidence={schema:'doobtube-abi-inventory-v1',compiler:solc.version(),source_sha:process.env.EXPECTED_SHA,roots:roots.size,inputs,contracts,descriptors:descriptor,serviceBindings,mediaJobMarket:{selectors,jobCreated,jobOutputTypes:job.outputs.map(canonical)},catalogue:entry,scope:'compiled source ABI and import closure; live runtime addresses/code hashes and dynamically wired graph remain unverified'};
fs.writeFileSync(output,JSON.stringify(evidence,null,2)+'\n');console.log(JSON.stringify({roots:roots.size,sourceFiles:inputs.length,contracts:contracts.length,functions:contracts.reduce((a,c)=>a+c.methods.length,0),events:contracts.reduce((a,c)=>a+c.events.length,0),mediaJobMarket:evidence.mediaJobMarket}));
