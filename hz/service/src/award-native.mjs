import {safeFetch420,boundedText420} from "./outbound.mjs";
// Independent native observation; never holds a payer, issuer or governance key.
import {createHash,createPublicKey,createHmac} from "node:crypto";
import {keccak256,registryOptions} from "./registry.mjs";
import {digest420} from "../../generate/src/schema.js";
const fail=()=>{throw Object.assign(Error("AWARD_NATIVE_EVIDENCE_UNVERIFIED"),{code:"DEPENDENCY_MISMATCH",status:503})};
const hex=(v,n)=>typeof v==="string"&&new RegExp("^0x[0-9a-f]{"+n+"}$").test(v)&&!/^0x0+$/.test(v);
const requireThat=x=>{if(!x)fail()};
const hash=s=>keccak256(Buffer.from(s)),word=n=>BigInt(n).toString(16).padStart(64,"0"),zero=word(0);
const id=x=>{requireThat(hex(x,64));return x.slice(2)};
const addr=x=>{requireThat(hex(x,40));return x.slice(2).padStart(64,"0")};
const address=w=>{requireThat(/^0{24}[0-9a-f]{40}$/.test(w)&&w!==zero);return "0x"+w.slice(24)};
const q=x=>{requireThat(typeof x==="string"&&/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(x));return BigInt(x)};
const n=w=>BigInt("0x"+w);
const decode=(s,count)=>{requireThat(typeof s==="string"&&new RegExp("^0x[0-9a-f]{"+count*64+"}$").test(s));return s.slice(2).match(/.{64}/g)};
const keyHash=pem=>createHash("sha256").update(createPublicKey(pem).export({format:"der",type:"spki"})).digest("hex");
const serviceIds={identity:"420/service/identity/v1",treasury:"420/service/treasury/v1",grants:"420/service/grants/v1",pay:"420/service/pay/v1"};
const payIds=Object.fromEntries(["INVOICE_REGISTRY","PAYMENT_REGISTRY","SETTLEMENT_ROUTER","MERCHANT_REGISTRY","PAYMENT_ROUTER","NATIVE_QUOTE_SOURCE"].map(k=>[k,hash("420/APP/420PAY/"+k)]));
const topic=(s)=>hash(s);
const asId=key=>{requireThat(typeof key==="string"&&/^[0-9a-f]{64}$/.test(key));return "0x"+key};
export function readAwardNativeConfig420(config,env,keys){
 const rpc=registryOptions(config,env);
 let b;try{b=JSON.parse(env.HZ_AWARD_NATIVE_BINDINGS_JSON??"null")}catch{fail()}
 requireThat(b&&typeof b==="object"&&keys&&typeof b.unitScale==="string"&&/^[1-9][0-9]{0,18}$/.test(b.unitScale)&&BigInt(b.unitScale)<=10n**18n);
 requireThat(b.services&&Object.keys(b.services).length===4);
 for(const role of Object.keys(serviceIds)){const s=b.services[role];requireThat(s&&hex(s.ref,40)&&hex(s.codeHash,64)&&hex(s.commitment,64)&&Number.isSafeInteger(s.version)&&s.version>0)}
 for(const role of ["identity","pay"]){const s=b.services[role],d=config.dependencies[role];requireThat(d&&s.ref===d.ref&&s.commitment===d.commitment&&s.version===d.version)}
 requireThat(b.issuers&&Object.keys(b.issuers).length===2);
 for(const role of ["identity","jury"]){const i=b.issuers[role];requireThat(i&&hex(i.issuerId,64)&&hex(i.controller,40)&&hex(i.metadataHash,64)&&i.publicKeySha256===keyHash(keys[role])&&Number.isInteger(i.minimumTrust)&&i.minimumTrust>=2&&i.minimumTrust<=4)}
 requireThat(b.executor&&hex(b.executor.ref,40)&&hex(b.executor.codeHash,64));
 requireThat(b.payGuard&&hex(b.payGuard.ref,40)&&hex(b.payGuard.codeHash,64));
 const memberKey=Buffer.from(env.HZ_STATE_KEY??"","hex");requireThat(memberKey.length===32&&memberKey.some(x=>x!==0));
 return Object.freeze({...structuredClone(b),rpc,memberKey});
}
export function createAwardNativeReader420(config,options,{fetcher=safeFetch420,clock=Date.now}={}){
 let serial=0;
 async function rpc(method,params){
  const i=++serial,r=await fetcher(options.rpc.url,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id:i,method,params}),redirect:"error",signal:AbortSignal.timeout(5000)});
  requireThat(r.ok);const raw=await boundedText420(r,4194304);
  const o=JSON.parse(raw);requireThat(o.jsonrpc==="2.0"&&o.id===i&&!o.error&&Object.hasOwn(o,"result"));return o.result;
 }
 const call=async(to,sig,args,block,count)=>decode(await rpc("eth_call",[{to,data:hash(sig).slice(0,10)+args},block]),count);
 async function code(to,block,expected){const v=await rpc("eth_getCode",[to,block]);requireThat(typeof v==="string"&&/^0x(?:[0-9a-f]{2})+$/.test(v));const actual=keccak256(Buffer.from(v.slice(2),"hex"));if(expected)requireThat(actual===expected);return actual}
 async function snapshot(checkpoint){
  requireThat(hex(checkpoint,64));
  const [chain,g,final,latest,claimed]=await Promise.all([rpc("eth_chainId",[]),rpc("eth_getBlockByNumber",["0x0",false]),rpc("eth_getBlockByNumber",["finalized",false]),rpc("eth_getBlockByNumber",["latest",false]),rpc("eth_getBlockByHash",[checkpoint,false])]);
  requireThat(q(chain)===BigInt(config.chainId)&&g?.hash===options.rpc.genesisHash&&claimed?.hash===checkpoint&&hex(final?.hash,64)&&hex(latest?.hash,64)&&q(claimed.number)<=q(final.number)&&q(final.number)<=q(latest.number));
  const canonical=await rpc("eth_getBlockByNumber",[claimed.number,false]);requireThat(canonical?.hash===checkpoint);
  const now=clock(),latestMs=Number(q(latest.timestamp))*1000,claimMs=Number(q(claimed.timestamp))*1000;
  requireThat(Number.isSafeInteger(latestMs)&&Number.isSafeInteger(claimMs)&&latestMs<=now+30000&&now-latestMs<=120000&&now-claimMs<=600000&&claimMs<=latestMs);
  const block={blockHash:checkpoint,requireCanonical:true},current={blockHash:latest.hash,requireCanonical:true};
  await Promise.all([code(config.registry,block,options.rpc.registryCodeHash),code(config.registry,current,options.rpc.registryCodeHash)]);
  return {block,current,final,latest,claimed};
 }
 async function service(role,block){
  const s=options.services[role],key=id(hash(serviceIds[role]));
  const [v,p,a]=await Promise.all([call(config.registry,"getService(bytes32)",key,block,6),call(config.registry,"getRegistrationProfile(bytes32,uint32)",key+word(s.version),block,4),call(config.registry,"isGenesisCanonicalServiceId(bytes32)",key,block,1)]);
  requireThat(v[0]===addr(s.ref)&&"0x"+v[1]===s.codeHash&&v[3]===word(s.version)&&v[4]!==zero&&v[5]===word(1)&&p[1]!==zero&&"0x"+p[3]===s.commitment&&a[0]===word(1));
  await code(s.ref,block,s.codeHash);return s.ref;
 }
 async function component(name,block){
  const key=payIds[name],v=await call(config.registry,"component(bytes32)",id(key),block,7);
  requireThat(v[0]===id(key)&&v[3]===word(1)&&v[6]===word(2)&&v[2]!==zero);
  const a=address(v[1]);await code(a,block,"0x"+v[2]);return a;
 }
 const getAddress=async(to,sig,block)=>{const a=address((await call(to,sig,"",block,1))[0]);await code(a,block);return a};
 async function treasury(block){
  const router=await service("treasury",block),budgets=await getAddress(router,"budgets()",block),disbursements=await getAddress(router,"disbursements()",block);
  requireThat(await getAddress(disbursements,"budgets()",block)===budgets&&address((await call(budgets,"controller()","",block,1))[0])===disbursements);
  return {router,budgets,disbursements};
 }
 async function grants(block){
  const router=await service("grants",block),programs=await getAddress(router,"programs()",block),awards=await getAddress(router,"awards()",block),milestones=await getAddress(router,"milestones()",block);
  requireThat(await getAddress(awards,"programs()",block)===programs&&await getAddress(milestones,"awards()",block)===awards&&await getAddress(milestones,"programs()",block)===programs);
  return {programs,awards,milestones};
 }
 async function pay(block){
  const serviceRef=await service("pay",block);
  const [invoices,payments,settlement,merchants,router,quotes]=await Promise.all(["INVOICE_REGISTRY","PAYMENT_REGISTRY","SETTLEMENT_ROUTER","MERCHANT_REGISTRY","PAYMENT_ROUTER","NATIVE_QUOTE_SOURCE"].map(k=>component(k,block)));
  requireThat(serviceRef===router);
  return {invoices,payments,settlement,merchants,router,quotes};
 }
 function units(c){requireThat(c.currency==="420"&&Number.isSafeInteger(c.amountMinor)&&c.amountMinor>0);const u=BigInt(c.amountMinor)*BigInt(options.unitScale);requireThat(u<2n**128n);return u}
 async function budget(t,b,block){const v=await call(t.budgets,"budget(bytes32)",id(b),block,12);requireThat(v[2]===zero&&v[11]===word(1)&&n(v[5])<=n(v[4])&&n(v[4])<=n(v[3]));return v}
 async function program(g,p,block){const v=await call(g.programs,"program(bytes32)",id(p),block,11);requireThat(v[10]===word(1)&&n(v[5])<=n(v[3]));return v}
 async function capacity(c,block){
  const amount=units(c);
  if(c.sourceKind==="TREASURY"){const t=await treasury(block),b=await budget(t,c.sourceRef,block);requireThat((await call(t.budgets,"isEffective(bytes32)",id(c.sourceRef),block,1))[0]===word(1));return n(b[3])-n(b[4])>=amount}
  if(c.sourceKind==="GRANTS"){const g=await grants(block),p=await program(g,c.sourceRef,block),t=await treasury(block),b=await budget(t,"0x"+p[1],block);requireThat(p[9]===word(1)&&(await call(g.programs,"isOpen(bytes32)",id(c.sourceRef),block,1))[0]===word(1)&&b[8]===p[2]&&(await call(t.budgets,"isEffective(bytes32)",p[1],block,1))[0]===word(1));return n(p[3])-n(p[5])>=amount&&n(b[3])-n(b[4])>=amount}
  if(c.sourceKind==="PAY"){await pay(block);requireThat(hex(c.sourceRef,40));return q(await rpc("eth_getBalance",[c.sourceRef,block]))>=amount}
  fail();
 }
 async function eligibility(c,d,s){
  if(d.eligible!==true){delete d.memberCommitment;delete d.membershipPath;delete d.issuerId;return}
  const role=c.mode==="JURY_ONE_MEMBER_ONE_VOTE"?"jury":"identity",i=options.issuers[role];
  requireThat(d.issuerId===i.issuerId&&d.revoked===false&&d.ballotScoped===true);
  for(const block of [s.block,s.current]){
   const native=await service("identity",block),v=await call(native,"issuers(bytes32)",id(i.issuerId),block,4);
   requireThat(v[0]===addr(i.controller)&&"0x"+v[1]===i.metadataHash&&n(v[2])>=BigInt(i.minimumTrust)&&v[3]===word(1));
  }
  if(role==="jury"){
   requireThat(hex(c.jurySnapshotRef,64)&&d.jurySnapshotRef===c.jurySnapshotRef&&hex(d.memberCommitment,64)&&Array.isArray(d.membershipPath)&&d.membershipPath.length<=32);
   let leaf="0x"+digest420(["420hz-jury-member-v1",d.memberCommitment]);
   for(const sibling of d.membershipPath){requireThat(hex(sibling,64));leaf="0x"+digest420(["420hz-jury-node-v1",...[leaf,sibling].sort()])}
   requireThat(leaf===c.jurySnapshotRef);
   d.voterKey=createHmac("sha256",options.memberKey).update(JSON.stringify([config.chainId,config.networkId,config.serviceId,c.ballotId,c.policyCommitment,d.memberCommitment])).digest("hex");
  }
  // Raw membership material is never returned to the awards lifecycle.
  delete d.memberCommitment;delete d.membershipPath;delete d.issuerId;
 }
 async function transfer(c,b,block){
  requireThat(b&&b.transferKey===c.transferKey&&hex(c.beneficiaryRef,40));
  const amount=units(c),purpose=id(asId(c.transferKey));
  if(["TREASURY","GRANTS"].includes(c.sourceKind)){
   const t=await treasury(block),d=await call(t.disbursements,"disbursement(bytes32)",id(b.disbursementId),block,11);
   requireThat(d[1]===addr(c.beneficiaryRef)&&d[2]===zero&&n(d[3])===amount&&d[7]===purpose&&d[10]===word(1)&&[word(1),word(2)].includes(d[9]));
   requireThat((await call(t.disbursements,"canonicalId(bytes32,address,uint128,uint64,uint64,bytes32,bytes32)",d[0]+d[1]+d[3]+d[4]+d[5]+d[6]+d[7],block,1))[0]===id(b.disbursementId));
   const bu=await budget(t,"0x"+d[0],block);requireThat(bu[8]===d[6]&&n(bu[4])>=amount&&d[4]===bu[6]&&d[5]===bu[7]);
   // Native IDs are uniquely determined by the immutable budget window and
   // exact transfer key. A retry cannot introduce a new scheduling window.
   if(c.sourceKind==="TREASURY")requireThat(d[0]===id(c.sourceRef)&&Object.keys(b).length===2);
   else{
    requireThat(Object.keys(b).length===3);
    const g=await grants(block);requireThat(await getAddress(g.milestones,"treasury()",block)===t.disbursements);
    const m=await call(g.milestones,"milestone(bytes32)",id(b.milestoneId),block,7),a=await call(g.awards,"award(bytes32)",m[0],block,7),p=await program(g,c.sourceRef,block);
    requireThat(a[0]===id(c.sourceRef)&&a[2]===d[1]&&a[6]===word(1)&&n(a[3])>=amount&&m[1]===d[3]&&m[2]===purpose&&m[4]===id(b.disbursementId)&&m[6]===word(1)&&[word(3),word(4)].includes(m[5])&&p[1]===d[0]&&p[2]===d[6]);
    requireThat((await call(g.milestones,"treasuryDisbursementMilestone(bytes32)",id(b.disbursementId),block,1))[0]===id(b.milestoneId));
    if(d[9]===word(2))requireThat(m[5]===word(4));
   }
   return {kind:c.sourceKind,settled:d[9]===word(2),t,d,amount,reference:b.disbursementId};
  }
  requireThat(c.sourceKind==="PAY"&&Object.keys(b).length===2&&b.invoiceId===asId(c.transferKey)&&hex(c.sourceRef,40));
  const p=await pay(block),invoice=await call(p.invoices,"getInvoice(bytes32)",id(b.invoiceId),block,15),guard=await call(p.invoices,"guardedInvoices(bytes32)",id(b.invoiceId),block,6);
  requireThat(guard[0]===addr(options.payGuard.ref)&&"0x"+guard[1]===options.payGuard.codeHash&&guard[2]===invoice[1]&&guard[3]===addr(c.sourceRef)&&guard[4]===zero&&n(guard[5])===amount);
  await code(options.payGuard.ref,block,options.payGuard.codeHash);
  requireThat(address((await call(options.payGuard.ref,"invoices()","",block,1))[0])===p.invoices&&address((await call(options.payGuard.ref,"merchants()","",block,1))[0])===p.merchants);
  requireThat((await call(p.invoices,"approvedInvoiceGuards(address)",addr(options.payGuard.ref),block,1))[0]===id(options.payGuard.codeHash));
  const terms=await call(options.payGuard.ref,"prizes(bytes32)",id(b.invoiceId),block,9);
  requireThat(terms[0]===id(asId(c.resultCommitment))&&terms[1]===id(asId(c.scheduleCommitment))&&terms[2]===invoice[0]&&terms[3]===invoice[1]&&terms[4]===addr(c.sourceRef)&&terms[5]===addr(c.beneficiaryRef)&&n(terms[6])===amount&&terms[7]===word(1)&&terms[8]===zero);
  requireThat(invoice[3]==="343230"+"0".repeat(58)&&n(invoice[4])===amount&&invoice[7]===zero&&invoice[8]!==zero&&invoice[9]===zero&&invoice[12]===zero&&invoice[13]===zero);
  const payment=(await call(p.payments,"checkoutPaymentForInvoice(bytes32)",id(b.invoiceId),block,1))[0],paid=(await call(p.invoices,"paidAmount(bytes32)",id(b.invoiceId),block,1))[0],closed=(await call(p.invoices,"closed(bytes32)",id(b.invoiceId),block,1))[0];
  if(payment===zero){
   const payout=await call(p.merchants,"currentPayout(bytes32)",invoice[0],block,3);
   requireThat(invoice[14]===word(1)&&paid===zero&&closed===zero&&payout[0]===addr(c.beneficiaryRef)&&payout[2]===zero);
   return {kind:"PAY",settled:false,p,amount,reference:null,merchant:address(invoice[1])};
  }
  const v=await call(p.payments,"getPayment(bytes32)",payment,block,13);
  requireThat(v[0]===id(b.invoiceId)&&v[1]===addr(c.sourceRef)&&v[2]===invoice[1]&&v[3]===zero&&n(v[4])===amount&&v[5]===zero&&n(v[6])===amount&&v[8]===id(asId(c.transferKey))&&v[9]!==zero&&v[10]===zero&&v[11]===zero&&v[12]===word(5)&&n(paid)===amount&&closed===word(1));
  requireThat((await call(p.settlement,"consumedSplit(bytes32)",payment,block,1))[0]===word(1));
  return {kind:"PAY",settled:true,p,amount,reference:"0x"+payment};
 }
 async function receipt(tx,s){requireThat(hex(tx,64));const r=await rpc("eth_getTransactionReceipt",[tx]);requireThat(r?.transactionHash===tx&&r.status==="0x1"&&hex(r.blockHash,64)&&q(r.blockNumber)<=q(s.final.number));const b=await rpc("eth_getBlockByNumber",[r.blockNumber,false]);requireThat(b?.hash===r.blockHash&&q(r.blockNumber)<=q((await rpc("eth_getBlockByHash",[s.block.blockHash,false])).number));requireThat(Array.isArray(r.logs));return r}
 function event(r,contract,signature,topics,data){const matches=r.logs.filter(l=>l.address===contract&&l.removed!==true&&l.transactionHash===r.transactionHash&&l.blockHash===r.blockHash&&JSON.stringify(l.topics)===JSON.stringify([topic(signature),...topics])&&(data===undefined||l.data===data));requireThat(matches.length===1);return matches[0]}
 async function confirmed(c,b,x,d,s){
  requireThat(x.settled&&d.paymentRef===x.reference&&hex(d.transactionHash,64));
  const r=await receipt(d.transactionHash,s);
  if(x.kind==="PAY"){
   event(r,x.p.payments,"PaymentSet(bytes32,bytes32,uint8)",[x.reference,b.invoiceId],"0x"+word(5));
   event(r,x.p.settlement,"SplitPaid(bytes32,address,uint256,uint16)",[x.reference,"0x"+addr(c.beneficiaryRef)],"0x"+word(x.amount)+word(10000));
   event(r,x.p.settlement,"NativeSettlement(bytes32,address,uint256)",[x.reference,"0x"+zero],"0x"+word(x.amount));
   return;
  }
  const executor=options.executor.ref;await code(executor,s.block,options.executor.codeHash);
  requireThat(address((await call(executor,"registry()","",s.block,1))[0])===config.registry);
  const op="0x"+(await call(executor,"operationId(address,bytes32)",addr(x.t.disbursements)+id(b.disbursementId),s.block,1))[0],commitment="0x"+x.d[8];
  requireThat(hex(commitment,64)&&(await call(executor,"completedReleaseCommitment(bytes32)",id(op),s.block,1))[0]===id(commitment)&&n((await call(executor,"completedReleaseAmount(bytes32)",id(op),s.block,1))[0])===x.amount);
  event(r,x.t.disbursements,"DisbursementExecuted(bytes32,bytes32,address)",[b.disbursementId,"0x"+addr(executor)],"0x"+id(commitment));
  event(r,executor,"VaultReleaseCommitted(bytes32,bytes32,bytes32,bytes)",[b.disbursementId,op,commitment]);
 }
 return Object.freeze({async verify(method,c,d,checkpoint){
  if(!["eligibility","funding","reserve","observePayment","submitPayment"].includes(method))return;
  const s=await snapshot(checkpoint);
  if(method==="eligibility"){await eligibility(c,d,s);return}
  if(method==="funding"&&c.action!=="SETTLE"){
   if(d.funding?.authorized===true){requireThat(d.funding.kind===c.sourceKind&&d.funding.currency===c.currency&&await capacity(c,s.block)&&await capacity(c,s.current))}
   return;
  }
  if(method==="reserve"){
   requireThat(d.reserved===true&&d.atomicIdempotency===true&&Array.isArray(c.transfers)&&digest420(c.transfers)===c.transfersCommitment&&Array.isArray(d.nativeBindings));
   const ts=c.transfers.filter(t=>t.amountMinor>0),bs=d.nativeBindings;
   requireThat(ts.length===bs.length&&new Set(bs.map(b=>b.transferKey)).size===bs.length&&ts.reduce((a,t)=>a+t.amountMinor,0)===c.amountMinor);
   for(const t of ts){const b=bs.find(v=>v.transferKey===t.transferKey),claim={...c,...t};for(const block of [s.block,s.current]){const x=await transfer(claim,b,block);requireThat(!x.settled)}}
   return;
  }
  if(method==="funding"&&d.allowed!==true)return;
  const b=c.nativeBinding,x=await transfer(c,b,s.block),latest=await transfer(c,b,s.current);
  if(method==="observePayment"){
   if(d.status==="CONFIRMED"){await confirmed(c,b,x,d,s);requireThat(latest.settled&&latest.reference===x.reference)}
   else{requireThat(["ABSENT","PENDING","FAILED"].includes(d.status));if(d.status==="ABSENT")requireThat(!x.settled&&!latest.settled)}
  }else if(method==="funding"){
   requireThat(!x.settled&&!latest.settled);
   if(x.kind==="PAY"){
    for(const [state,block,tip] of [[x,s.block,s.claimed],[latest,s.current,s.latest]]){
     requireThat(q(await rpc("eth_getBalance",[c.sourceRef,block]))>=state.amount);
     const nonce=id(asId(c.transferKey)),at=word(q(tip.timestamp));
     const quote=await call(state.p.quotes,"quoteNative(bytes32,address,uint256,uint64)",id(b.invoiceId)+addr(c.sourceRef)+nonce+at,block,5);
     requireThat(quote[0]!==zero&&quote[1]===addr(state.merchant)&&quote[2]===addr(c.beneficiaryRef)&&n(quote[3])===state.amount);
     const result=await rpc("eth_call",[{from:c.sourceRef,to:state.p.router,value:"0x"+state.amount.toString(16),data:hash("payNativeInvoice(bytes32,uint256,uint64,bytes32)").slice(0,10)+id(b.invoiceId)+nonce+at+quote[0]},block]);
     requireThat(hex(result,64));
     const expected=await call(state.p.payments,"derivePaymentId(bytes32,address,address,address,uint256,address,uint256,bytes32,uint256)",id(b.invoiceId)+addr(c.sourceRef)+addr(state.merchant)+zero+word(state.amount)+zero+word(state.amount)+quote[0]+nonce,block,1);
     requireThat(result==="0x"+expected[0]);
    }
   }
   else{
    for(const [state,block] of [[x,s.block],[latest,s.current]]){
     requireThat((await call(state.t.router,"isExecutable(bytes32)",id(b.disbursementId),block,1))[0]===word(1));
     await code(options.executor.ref,block,options.executor.codeHash);
     requireThat(address((await call(options.executor.ref,"registry()","",block,1))[0])===config.registry);
     const preview=await rpc("eth_call",[{to:options.executor.ref,data:hash("preview(bytes32)").slice(0,10)+id(b.disbursementId)},block]);
     requireThat(typeof preview==="string"&&/^0x[0-9a-f]{192,}$/.test(preview)&&preview.slice(2,66)===word(64));
     const commitment=preview.slice(66,130),operator=address((await call(options.executor.ref,"operator()","",block,1))[0]);
     requireThat(hex("0x"+commitment,64));
     // eth_call simulates the exact current canonical release without sending a
     // transaction or obtaining authority. Preview alone cannot prove capabilities.
     const simulated=await rpc("eth_call",[{from:operator,to:options.executor.ref,data:hash("execute(bytes32,bytes32)").slice(0,10)+id(b.disbursementId)+commitment},block]);
     requireThat(simulated==="0x"+commitment);
    }
   }
  }
  // Submission is not settlement evidence; the next observePayment must verify it.
 }});
}
