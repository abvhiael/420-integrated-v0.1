// Deterministic JSON-RPC witness fixtures: never represent a deployed chain.
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
import {createCanonicalFinancialOwner} from '../src/canonical-financial-owner.mjs';
import {PROTOCOL_REGISTRY} from '../src/contract-discovery.mjs';
import {digest} from '../src/payment-protocol.mjs';
export const address=n=>'0x'+BigInt(n).toString(16).padStart(40,'0');
export const word=n=>BigInt(n).toString(16).padStart(64,'0');
export const h=n=>'0x'+word(n);
export const aw=a=>a.slice(2).padStart(64,'0');
export const bw=a=>a.slice(2);
export const hash=s=>keccak256Hex(new TextEncoder().encode(s));
export const raw=s=>keccak256Hex(Buffer.from(s,'hex'));
const sel=s=>hash(s).slice(0,10);
const z=word(0),cad='434144'+'0'.repeat(58);
const keys=['invoiceRegistry','merchantRegistry','quoteSource','assetRegistry','paymentRegistry','payRouter','settlementRouter','settlementAdapter','refundManager','developmentVault','disbursementRegistry','treasuryRouter','budgetRegistry','releaseExecutor'];
const names={invoiceRegistry:'420/APP/420PAY/INVOICE_REGISTRY',merchantRegistry:'420/APP/420PAY/MERCHANT_REGISTRY',quoteSource:'420/APP/420PAY/NATIVE_QUOTE_SOURCE',assetRegistry:'420/APP/CANONICAL_ASSET_REGISTRY',paymentRegistry:'420/APP/420PAY/PAYMENT_REGISTRY',payRouter:'420/APP/420PAY/PAYMENT_ROUTER',settlementRouter:'420/APP/420PAY/SETTLEMENT_ROUTER',settlementAdapter:'420/APP/420PAY/SETTLEMENT_ADAPTER',refundManager:'420/APP/420PAY/REFUND_MANAGER',treasuryRouter:'420/APP/420TREASURY/TREASURY_ROUTER'};
export function canonicalFixture({pay:override,clock=()=>100}={}){
 const pay=override??{chainId:420,merchant:address(5),asset:address(6),payRouter:address(7),paymentRegistry:address(8),refundManager:address(9),settlementRouter:address(10),developmentVault:address(11),platformController:address(12),passThroughController:address(13),disbursementRegistry:address(14)};
 const code='0x6001600055',codeHash=raw(code.slice(2));
 const contracts=Object.fromEntries(keys.map((k,j)=>[k,{address:pay[k]??address(100+j),codeHash}]));
 const config={rpcEndpoint:'https://fixture.invalid/rpc',assetDecimals:4,refundSeconds:600,registryCodeHash:codeHash,merchantId:h(31),sourceApplicationId:h(32),developmentBeneficiary:address(33),contracts};
 const selection={payer:address(423),controller:address(1),payerNonce:'7',marketId:h(21),inputAsset:address(22),maxInput:'200000'};
 const b={intentId:'intent',tripId:'trip',quoteHash:'a'.repeat(64),accountId:'rider_account',totalCents:1000,tipCents:100,currency:'CAD'};
 let state={chain:'0x1a4',blockHash:h(100),blockNumber:100,timestamp:100,invoice:true,paid:false,decimals:4,output:null,nonceUsed:false,merchantActive:true,receiptStatus:'0x1',registryActive:true,fee:10,slippage:3,paymentStatus:5,refundedUnits:'0',consumed:false,receipts:new Map(),disbursements:new Map(),refunds:new Map(),intents:new Map()};
 const byComponent=Object.fromEntries(Object.entries(names).map(([k,v])=>[hash(v),contracts[k].address]));
 const target=k=>contracts[k].address;
 const block=()=>({number:'0x'+state.blockNumber.toString(16),hash:state.blockHash,timestamp:'0x'+state.timestamp.toString(16)});
 const value=words=>'0x'+words.join('');
 let owner;
 function bindingFor(id){return state.intents.get(id)??b}
 function invoiceWords(binding){
  const req=owner.invoiceRequest(binding),policy=raw(bw(hash('420/PAY/CONVERSION_ASSETS/V1'))+bw(selection.marketId)+aw(selection.inputAsset)+aw(pay.asset));
  return [bw(config.merchantId),aw(pay.merchant),z,cad,word(req.amountUnits),word(600),word(1200),z,word(1),z,word(42),bw(policy),z,z,word(1)];
 }
 function rpc(method,params){
  if(method==='eth_chainId')return state.chain;
  if(method==='eth_getCode')return state.badCode?'0x6000':code;
  if(method==='eth_getBlockByNumber'){if(params[0]==='finalized'&&state.notFinalized)return {...block(),number:'0x63'};return block()}
  if(method==='eth_getTransactionReceipt')return state.receipts.get(params[0])??null;
  if(method!=='eth_call')throw Error(method);
  const {to,data}=params[0],s=data.slice(0,10),arg='0x'+data.slice(10,74),eq=x=>s===sel(x);
  if(to===PROTOCOL_REGISTRY){
   if(eq('resolve(bytes32)'))return value([aw(byComponent[arg])]);
   if(eq('isActive(bytes32)'))return value([word(state.registryActive?1:0)]);
   if(eq('runtimeCodeHash(bytes32)'))return codeHash;
  }
  if(to===target('assetRegistry')){
   if(eq('assetIdOf(address)'))return h(41);
   if(eq('asset(bytes32)'))return value([bw(h(41)),aw(pay.asset),word(state.decimals),cad,word(1)]);
   if(eq('isCanonical(bytes32)')||eq('isUsable(bytes32)'))return h(1);
  }
  if(to===target('invoiceRegistry')){
   if(eq('getInvoice(bytes32)'))return value(state.invoice?invoiceWords(bindingFor(arg)):Array(15).fill(z));
   if(eq('isClosed(bytes32)'))return h(state.paid?1:0);
   if(eq('paidAmount(bytes32)'))return h(state.paid?state.currentIntent.amountUnits:0);
  }
  if(to===target('merchantRegistry')){
   if(eq('merchants(bytes32)'))return value([aw(pay.merchant),z,z,word(1),word(state.merchantActive?1:0),word(1)]);
   if(eq('currentPayout(bytes32)'))return value([aw(pay.merchant),word(1),z]);
  }
  if(to===target('quoteSource')&&eq('quoteConversion((bytes32,address,uint256,uint64,bytes32,address,address,uint256,uint256))')){
   const a=data.slice(10).match(/.{64}/g),amount=BigInt('0x'+a[8]),quotedAt=BigInt('0x'+a[3]);
   return value([bw(h(23)),a[4],a[5],a[6],a[7],a[8],word(state.output??amount),word(state.fee),word(state.slippage),word(quotedAt),aw(pay.merchant),aw(pay.merchant),word(amount),word(quotedAt+42n)]);
  }
  if(to===target('payRouter')&&eq('usedCheckoutNonces(address,uint256)'))return h(state.nonceUsed?1:0);
  if(to===target('paymentRegistry')){
   const i=state.currentIntent;
   if(eq('getPayment(bytes32)'))return value(!state.paid?Array(13).fill(z):[bw(i.invoiceId),aw(i.payer),aw(i.merchant),aw(i.conversion.inputAsset),word(i.conversion.maxInput),aw(i.asset),word(i.amountUnits),bw(i.payQuoteId),word(i.payerNonce),bw(raw(word(pay.chainId)+aw(target('paymentRegistry'))+bw(i.paymentId))),z,word(state.refundedUnits),word(state.paymentStatus)]);
   if(eq('checkoutPaymentForInvoice(bytes32)'))return state.paid?i.paymentId:h(0);
  }
  if(to===target('treasuryRouter')){
   if(eq('budgets()'))return value([aw(target('budgetRegistry'))]);
   if(eq('disbursements()'))return value([aw(target('disbursementRegistry'))]);
  }
  if(to===target('disbursementRegistry')){
   if(eq('budgets()'))return value([aw(target('budgetRegistry'))]);
   if(eq('disbursement(bytes32)'))return value(state.disbursements.get(arg).words);
  }
  if(to===target('budgetRegistry')&&eq('budget(bytes32)')){
   const d=[...state.disbursements.values()].find(x=>x.budgetId===arg);
   return value([bw(h(46)),bw(h(47)),aw(pay.asset),word(1000000000),word(d.amount),word(d.executed?d.amount:0),word(1),word(10000),bw(h(48)),z,word(1),word(1)]);
  }
  if(to===target('refundManager')){
   if(eq('refunds(bytes32)'))return value(state.refunds.get(arg));
   if(eq('fundedRefundExecuted(bytes32)'))return h(state.refunds.has(arg)?1:0);
  }
  if(to===target('developmentVault')){
   if(eq('beneficiary()'))return value([aw(config.developmentBeneficiary)]);
   if(eq('consumedRevenueContribution(bytes32)'))return h(state.consumed?1:0);
  }
  throw Error('unexpected RPC call '+to+' '+s);
 }
 const transport=async(_url,{body})=>{const q=JSON.parse(body);let result;try{result=rpc(q.method,q.params)}catch(e){return new Response(JSON.stringify({jsonrpc:'2.0',id:q.id,error:{message:e.message}}),{headers:{'content-type':'application/json'}})}return new Response(JSON.stringify({jsonrpc:'2.0',id:q.id,result}),{headers:{'content-type':'application/json'}})};
 owner=createCanonicalFinancialOwner(config,pay,{clock,transport});
 const prepare=async(binding=b)=>{state.intents.set(owner.invoiceRequest(binding).invoiceId,binding);const i=await owner.prepareQuote(binding,selection);state.currentIntent=i;return i};
 const log=(contract,topic,indexed,data)=>({address:contract,topics:[hash(topic),...indexed],data});
 const transfer=(from,to,amount)=>log(pay.asset,'Transfer(address,address,uint256)',['0x'+aw(from),'0x'+aw(to)],value([word(amount)]));
 function receipt(tx,logs){const r={transactionHash:tx,status:state.receiptStatus,blockNumber:'0x'+state.blockNumber.toString(16),blockHash:state.blockHash,logs:logs.map(l=>({...l,transactionHash:tx,blockHash:state.blockHash,removed:false}))};state.receipts.set(tx,r);return r}
 function capture(i,tx=h(25)){
  state.currentIntent=i;state.paid=true;
  receipt(tx,[log(target('paymentRegistry'),'PaymentSet(bytes32,bytes32,uint8)',[i.paymentId,i.invoiceId],value([word(5)])),transfer(address(71),i.merchant,i.amountUnits)]);
  return {type:'CAPTURE',receiptHash:tx,blockHash:state.blockHash,blockNumber:state.blockNumber,submittedAt:state.timestamp,refundedUnits:'0',paymentStatus:5};
 }
 function schedule(binding,recipient,amount,executed=false){
  const budgetId=h(70+state.disbursements.size),purpose=owner.purpose(binding),fields=[bw(budgetId),aw(recipient),word(amount),word(1),word(10000),bw(h(48)),bw(purpose)],id=raw(bw(hash('420/TREASURY/DISBURSEMENT/V1'))+fields.join(''));
  const d={budgetId,id,amount,executed,words:[fields[0],fields[1],aw(pay.asset),...fields.slice(2),executed?bw(h(49)):z,word(executed?2:1),word(1)]};state.disbursements.set(id,d);return d;
 }
 function release(d,recipient,tx=h(51)){d.executed=true;d.words[8]=bw(h(49));d.words[9]=word(2);receipt(tx,[log(target('disbursementRegistry'),'DisbursementExecuted(bytes32,bytes32,address)',[d.id,'0x'+aw(target('releaseExecutor'))],h(49)),transfer(address(72),recipient,d.amount)]);return tx}
 return {owner,config,pay,selection,b,state,transport,prepare,capture,receipt,log,transfer,schedule,release,target};
}
