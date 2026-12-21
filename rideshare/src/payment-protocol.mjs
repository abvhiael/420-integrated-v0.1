import {createHash} from 'node:crypto';
import {AuthError} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {verifyPayDiscovery} from './contract-discovery.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
const fail=()=>{throw new AuthError('INVALID_PAY_BINDING',403);};
export function address(v){if(typeof v!=='string'||!/^0x[0-9a-f]{40}$/.test(v)||/^0x0+$/.test(v))fail();return v;}
export function bytes32(v){if(typeof v!=='string'||!/^0x[0-9a-f]{64}$/.test(v)||/^0x0+$/.test(v))fail();return v;}
export function uint(v){if(typeof v!=='string'||!/^(0|[1-9][0-9]{0,77})$/.test(v)||BigInt(v)>((1n<<256n)-1n))fail();return BigInt(v);}
export const digest=v=>createHash('sha256').update(canonical(v)).digest('hex');
const word=v=>uint(String(v)).toString(16).padStart(64,'0');
const addr=v=>address(v).slice(2).padStart(64,'0');
const hash=bytes=>keccak256Hex(bytes);
const utf8=s=>new TextEncoder().encode(s);
export const PAYMENT_STATUSES=Object.freeze({NONE:0,SUBMITTED:1,INCLUDED:2,CERTIFIED:3,FINALIZED:4,SETTLED:5,REFUNDED:6,PARTIALLY_REFUNDED:7,FAILED:8});
// Exact PaymentRegistry420.derivePaymentId ABI tuple; no new payment-ID authority.
export function derivePaymentId(p) {
  const domain=hash(utf8('420/APP/420PAY_PAYMENT_ID')).slice(2);
  const encoded=domain+bytes32(p.invoiceId).slice(2)+addr(p.payer)+addr(p.merchant)+addr(p.conversion?.inputAsset??p.asset)+word(p.conversion?.maxInput??p.amountUnits)+addr(p.asset)+word(p.amountUnits)+bytes32(p.payQuoteId).slice(2)+word(p.payerNonce);
  return hash(Buffer.from(encoded,'hex'));
}
// First repository consumer supports direct ERC20 settlement only; no arbitrary approvals/swaps.
export function directSettlementCall(p) {
  const signature='executeDirectTokenSplitSettlement(bytes32,address,address,uint256,address[],uint16[],uint8)';
  const selector=hash(utf8(signature)).slice(2,10);
  const head=bytes32(p.paymentId).slice(2)+addr(p.payer)+addr(p.asset)+word(p.amountUnits)+word(224)+word(288)+word(0);
  return '0x'+selector+head+word(1)+addr(p.merchant)+word(1)+word(10000);
}
export const CONVERSION_SIGNATURE='payConvertedInvoice((bytes32,address,uint256,uint64,bytes32,address,address,uint256,uint256),bytes32)';
export function conversionWords(p){
 const c=p.conversion;
 if(!c||typeof c!=='object'||Object.keys(c).length!==5||!['marketId','inputAsset','maxInput','quotedAt','minOutput'].every(k=>Object.hasOwn(c,k))||
    !Number.isSafeInteger(c.quotedAt)||c.quotedAt<0||uint(p.payerNonce)===0n||address(c.inputAsset)===p.asset||uint(c.maxInput)===0n||uint(c.minOutput)!==uint(p.amountUnits))fail();
 return [bytes32(p.invoiceId).slice(2),addr(p.payer),word(p.payerNonce),word(c.quotedAt),bytes32(c.marketId).slice(2),addr(c.inputAsset),addr(p.asset),word(c.maxInput),word(c.minOutput)];
}
export function convertedInvoiceCall(p){return hash(utf8(CONVERSION_SIGNATURE)).slice(0,10)+conversionWords(p).join('')+bytes32(p.payQuoteId).slice(2)}
export function validateIntent(p,config) {
  for(const field of ['payer','controller','merchant','asset','target'])address(p[field]);
  for(const field of ['invoiceId','paymentId','payQuoteId'])bytes32(p[field]);
  if(p.chainId!==config.chainId||p.merchant!==config.merchant||p.asset!==config.asset||p.target!==config.payRouter||p.value!=='0'||uint(p.amountUnits)<=0n||uint(p.tipUnits)>uint(p.amountUnits)||derivePaymentId(p)!==p.paymentId||(p.conversion?convertedInvoiceCall(p):directSettlementCall(p))!==p.calldata||(config.requireConversion&&!p.conversion))fail();
  return p;
}
export async function prepareWalletPayment({wallet,intent,sessionKey,consent,expectedIntentHash,clock=()=>Math.floor(Date.now()/1000)}) {
 const t=clock();
 if(!Number.isSafeInteger(t)||t<0||!intent||digest(intent)!==expectedIntentHash||
    !Number.isSafeInteger(intent.expiresAt)||intent.expiresAt<=t||!Number.isSafeInteger(intent.chainId)||intent.chainId<=0)fail();
 // Snapshot the immutable signed intent across asynchronous Wallet and RPC calls.
 const bound=Object.freeze({...intent});
 validateIntent(bound,{chainId:bound.chainId,merchant:bound.merchant,asset:bound.asset,payRouter:bound.target});
 address(typeof sessionKey==='string'?sessionKey.toLowerCase():sessionKey);
 if(consent!==true)throw new AuthError('WALLET_CONSENT_REQUIRED',403);
 if(!wallet||typeof wallet.connect!=='function'||typeof wallet.discoverSmartAccount!=='function'||
    typeof wallet.prepareSession!=='function'||typeof wallet.sdk?.contract!=='function')fail();
 const checkTime=()=>{const now=clock();if(!Number.isSafeInteger(now)||now<t||now>=bound.expiresAt||digest(intent)!==expectedIntentHash||digest(bound)!==expectedIntentHash)fail()};
 const checkConnection=connected=>{if(connected?.chainId!==BigInt(bound.chainId)||connected.controller!==bound.controller)fail()};
 const checkAccount=account=>{
  const factory=wallet.sdk.contract('SmartAccountFactory420'),registry=wallet.sdk.contract('CapabilityRegistry420');
  if(account?.deployed!==true||account.controller?.toLowerCase()!==bound.controller||account.smartAccount?.toLowerCase()!==bound.payer||
   factory?.verified!==true||registry?.verified!==true||!account.factoryAddress||!account.capabilityRegistry||
   account.factoryAddress.toLowerCase()!==factory.address?.toLowerCase()||account.capabilityRegistry.toLowerCase()!==registry.address?.toLowerCase())fail();
 };
 const connected=await wallet.connect();checkConnection(connected);
 await verifyPayDiscovery(wallet.sdk,bound);
 const account=await wallet.discoverSmartAccount();checkAccount(account);checkTime();
 const prepared=await wallet.prepareSession(account,sessionKey,{target:bound.target,value:'0',data:bound.calldata});
 checkTime();
 await verifyPayDiscovery(wallet.sdk,bound);
 const fresh=await wallet.connect();checkConnection(fresh);
 const freshAccount=await wallet.discoverSmartAccount();checkAccount(freshAccount);
 if(freshAccount.authorizationEpoch!==account.authorizationEpoch||
    freshAccount.factoryAddress.toLowerCase()!==account.factoryAddress.toLowerCase()||
    freshAccount.capabilityRegistry.toLowerCase()!==account.capabilityRegistry.toLowerCase()||
    wallet.sdk.contract('PaymentRouter420')?.verified!==true||
    wallet.sdk.contract('PaymentRouter420')?.address?.toLowerCase()!==bound.target)fail();
 checkTime();
 // Preparation only: Wallet must independently reauthorize any later submission.
 return prepared;
}
