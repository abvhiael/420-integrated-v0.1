import {createPrivateKey,createPublicKey,randomBytes,sign,createHash,timingSafeEqual} from 'node:crypto';
import {createServer} from 'node:http';
import {AuthError,record,createAuthorityVerifier} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {digest,address,bytes32,uint} from './payment-protocol.mjs';
import {money,lines} from './fare.mjs';
import {authorityDigest,createProviderClient,runInRequest} from './runtime-provider.mjs';
import {createCanonicalFinancialOwner} from './canonical-financial-owner.mjs';
const fail=(code='FINANCIAL_AUTHORITY_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const int=x=>Number.isSafeInteger(x)&&x>=0;
const h=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const b64=x=>Buffer.from(JSON.stringify(x)).toString('base64url');
const hash=x=>createHash('sha256').update(x).digest();
export function createFinancialSigner(config,clock=()=>Math.floor(Date.now()/1000)){
 if(!config||!id(config.kid)||typeof config.issuer!=='string'||!config.issuer||!h(config.publicKeyDigest))fail();
 let key;try{key=createPrivateKey(config.privateKey)}catch{fail()}
 const trust={issuer:config.issuer,audience:'liftd-api',keys:{[config.kid]:createPublicKey(key).export({type:'spki',format:'pem'})}};
 if(authorityDigest(trust)!==config.publicKeyDigest)fail();
 return Object.freeze({trust,issue(subject,purpose,claims,deadline){
  const now=clock(),expiry=Math.min(now+25,deadline??now+25);if(!id(subject)||!int(now)||!int(expiry)||expiry<=now)fail();
  const body={...claims,iss:trust.issuer,aud:trust.audience,sub:subject,iat:now,nbf:now,exp:expiry,jti:randomBytes(24).toString('base64url'),purpose};
  const unsigned=b64({alg:'RS256',typ:'JWT',kid:config.kid})+'.'+b64(body);
  return unsigned+'.'+sign('RSA-SHA256',Buffer.from(unsigned),key).toString('base64url');
 }});
}
// No jurisdiction rates are invented. A separate operator loads an independently
// approved immutable policy and exact digest. Every proof expires at the policy end.
export function createFareAuthority({config,clock=()=>Math.floor(Date.now()/1000)}){
 const signer=createFinancialSigner(config,clock),p=JSON.parse(canonical(config.policy));
 if(digest(p)!==config.policyDigest)fail();
 record(p,['rulesRef','revision','validFrom','validUntil','minimumFareCents','minimumDriverCentsPerHour','minimumAllowanceCentsPerKm','taxes','passThrough']);
 if(!id(p.rulesRef)||!int(p.revision)||!int(p.validFrom)||!int(p.validUntil)||p.validUntil<=p.validFrom||!Array.isArray(p.taxes)||p.taxes.length>8)fail();
 for(const k of ['minimumFareCents','minimumDriverCentsPerHour','minimumAllowanceCentsPerKm'])money(p[k]);
 const codes=new Set();for(const t of p.taxes){record(t,['code','bps']);if(!id(t.code)||codes.has(t.code)||!int(t.bps)||t.bps>10000)fail();codes.add(t.code)}
 const pass=lines(p.passThrough);for(const t of pass)if(codes.has(t.code))fail();
 function active(){const t=clock();if(!int(t)||t<p.validFrom||t>=p.validUntil)fail('FARE_RULES_UNAVAILABLE');}
 const scope={country:'CA',region:'BC',municipality:'Vancouver',service:'liftd-passenger',currency:'CAD'};
 const floors={minimumFareCents:p.minimumFareCents,minimumDriverCentsPerHour:p.minimumDriverCentsPerHour,minimumAllowanceCentsPerKm:p.minimumAllowanceCentsPerKm};
 return Object.freeze({trust:signer.trust,async ready(){try{active();return true}catch{return false}},
  async fare(r){active();record(r,['nonce','riderId','routeRef','provenanceRef','routeRevision','tariffFareCents','policyVersion']);
   if(![r.nonce,r.riderId,r.routeRef,r.provenanceRef].every(id)||!int(r.routeRevision)||r.policyVersion!=='v1')fail('INVALID_FARE_REQUEST',400);
   money(r.tariffFareCents);const base=BigInt(Math.max(p.minimumFareCents,r.tariffFareCents));
   const taxes=p.taxes.map(t=>({code:t.code,amountCents:money((base*BigInt(t.bps)+5000n)/10000n)}));
   const {riderId,...binding}=r;
   return signer.issue(riderId,'liftd_fare_rules',{...binding,...scope,...floors,rulesRef:p.rulesRef,revision:p.revision,taxes,passThrough:pass},p.validUntil);
  },
  async compensation(r){active();record(r,['nonce','subject','binding']);if(!id(r.nonce)||!id(r.subject))fail('INVALID_FARE_REQUEST',400);
   const b=r.binding;record(b,['tripId','quoteHash','periodId','assignedAt','endedAt']);if(!id(b.tripId)||!h(b.quoteHash)||!id(b.periodId)||!int(b.endedAt)||b.assignedAt!==null&&(!int(b.assignedAt)||b.endedAt<b.assignedAt)||b.endedAt<p.validFrom||b.endedAt>=p.validUntil)fail('INVALID_FARE_REQUEST',400);
   return signer.issue(r.subject,'liftd_compensation_rules',{nonce:r.nonce,binding:digest(b),rules:{minimumDriverCentsPerHour:p.minimumDriverCentsPerHour,minimumAllowanceCentsPerKm:p.minimumAllowanceCentsPerKm,rulesRef:p.rulesRef}},p.validUntil);
  }
 });
}
/** Merchant preparation is an owner boundary. The separately operated Wallet
 * selection proof is checked before creating the deterministic invoice descriptor.
 * The owner executor must perform the actual merchant-authorized transaction;
 * its response alone is never treated as success. */
export function createPayPreparationAuthority({config,owner,selectWallet,ensureMerchantInvoice,clock=()=>Math.floor(Date.now()/1000)}){
 const signer=createFinancialSigner(config,clock),verify=createAuthorityVerifier(config.walletSelectionTrust,{purpose:'liftd_pay_selection',fields:['nonce','binding','payer','controller','payerNonce','marketId','inputAsset','maxInput']});
 if(!owner?.prepareQuote||typeof selectWallet!=='function'||typeof ensureMerchantInvoice!=='function'||!int(config.invoiceSeconds)||config.invoiceSeconds<60||config.invoiceSeconds>86400||signer.trust.issuer===config.walletSelectionTrust.issuer||
 Object.values(signer.trust.keys).some(k=>Object.values(config.walletSelectionTrust.keys).some(v=>createPublicKey(k).export({type:'spki',format:'der'}).equals(createPublicKey(v).export({type:'spki',format:'der'})))))fail();
 return Object.freeze({trust:signer.trust,ready:owner.ready,async prepare(r){
  record(r,['nonce','subject','binding']);const {invoiceRequest,...b}=r.binding;
  record(b,['intentId','tripId','quoteHash','accountId','totalCents','tipCents','currency']);
  if(![r.nonce,r.subject,b.intentId,b.tripId,b.accountId].every(id)||!h(b.quoteHash)||b.currency!=='CAD'||money(b.totalCents)<=0||money(b.tipCents)>b.totalCents||canonical(invoiceRequest)!==canonical(owner.invoiceRequest(b)))fail('INVALID_PAY_REQUEST',400);
  const nonce=randomBytes(24).toString('base64url'),binding={...b,invoiceRequest};
  const signed=await selectWallet({nonce,subject:r.subject,binding}),selection=verify(signed,clock());
  if(selection.sub!==r.subject||selection.nonce!==nonce||selection.binding!==digest(binding)||uint(selection.payerNonce)===0n||uint(selection.maxInput)===0n)fail('WALLET_SELECTION_REQUIRED',403);
  address(selection.payer);address(selection.controller);address(selection.inputAsset);bytes32(selection.marketId);
  if(!await owner.invoiceExists(b)){
   const expiresAt=clock()+config.invoiceSeconds,descriptor=owner.invoiceCreation(b,{marketId:selection.marketId,inputAsset:selection.inputAsset,expiresAt,refundUntil:expiresAt+invoiceRequest.refundSeconds});
   // Idempotent owner command identity is the immutable invoice identifier, not a
   // fresh random UUID on each retry. No backend private transaction key exists.
   await ensureMerchantInvoice({commandId:descriptor.invoiceId,descriptor,binding});
  }
  const intent=await owner.prepareQuote(b,selection);
  if(selection.exp<=clock())fail('WALLET_SELECTION_REQUIRED',403);
  // The signed envelope expiry bounds the intent expiry; neither can extend the quote.
  const expiresAt=Math.min(intent.expiresAt,selection.exp,clock()+25);
  if(expiresAt<=clock())fail('PAY_INTENT_EXPIRED',403);
  return signer.issue(r.subject,'liftd_pay_intent',{nonce:r.nonce,binding:digest(r.binding),intent:{...intent,expiresAt}},expiresAt);
 }});
}
export async function startFinancialAuthority(config,{transport=fetch,host='127.0.0.1',port=8083}={}){
 if(host!=='127.0.0.1'||typeof config?.credential!=='string'||!/^[A-Za-z0-9_-]{43}$/.test(config.credential))fail();
 let service,methods,extraReady=async()=>true;
 if(config.mode==='fare'){service=createFareAuthority({config});methods={'/v1/liftd/fare':service.fare,'/v1/liftd/compensation':service.compensation};}
 else if(config.mode==='prepare'){
  const owner=createCanonicalFinancialOwner(config.canonicalFinancialOwner,config.pay,{transport,timeoutMs:config.timeoutMs});
  const selection=createProviderClient(config.walletSelection,{transport,timeoutMs:config.timeoutMs}),merchant=createProviderClient(config.merchantExecution,{media:'application/json',transport,timeoutMs:config.timeoutMs});
  service=createPayPreparationAuthority({config,owner,selectWallet:selection.call,ensureMerchantInvoice:merchant.call});
  methods={'/v1/liftd/pay/prepare':service.prepare};extraReady=async()=>await selection.ready()&&await merchant.ready();
 }else fail();
 const ready=async()=>await service.ready()&&await extraReady();
 if(!await ready())fail();
 const server=createServer({maxHeaderSize:8192},async(req,res)=>{
  const abort=new AbortController(),timer=setTimeout(()=>abort.abort(),15000);req.once('aborted',()=>abort.abort());
  const send=(status,data,type='application/json')=>{if(res.headersSent||res.destroyed)return;res.writeHead(status,{'content-type':type,'cache-control':'no-store','x-content-type-options':'nosniff','connection':'close'});res.end(type==='application/json'?JSON.stringify(data):data)};
  try{await runInRequest(abort.signal,async()=>{
   if(typeof req.headers.authorization!=='string'||!timingSafeEqual(hash(req.headers.authorization),hash('Bearer '+config.credential))||req.headers.origin||req.headers.cookie)return send(403,{error:'DENIED'});
   if(req.method==='GET'&&req.url==='/internal/ready'){const healthy=await ready();return send(healthy?200:503,{ready:healthy})}
   if(req.method!=='POST'||!Object.hasOwn(methods,req.url)||req.headers['content-type']!=='application/json')return send(404,{error:'NOT_FOUND'});
   const chunks=[];let size=0;for await(const part of req){size+=part.length;if(size>65536)return send(413,{error:'TOO_LARGE'});chunks.push(part);abort.signal.throwIfAborted()}
   const result=await methods[req.url](JSON.parse(Buffer.concat(chunks).toString('utf8')));abort.signal.throwIfAborted();send(200,result,'application/jwt');
  })}catch(e){send(e instanceof AuthError?e.status:503,{error:'DENIED'})}finally{clearTimeout(timer)}
 });
 server.requestTimeout=15000;server.headersTimeout=5000;server.maxConnections=16;server.maxRequestsPerSocket=1;
 await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,host,()=>{server.off('error',reject);resolve()})});
 return Object.freeze({async stop(){await new Promise(resolve=>server.close(resolve))}});
}
