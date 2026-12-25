import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {createHash} from 'node:crypto';
import {execFileSync} from 'node:child_process';
import {chromium} from 'playwright';
import AxeBuilder from '@axe-core/playwright';
import {Interface,keccak256,toUtf8Bytes} from 'ethers';
import {buyer,seller,attacker,b32,address,setup,published} from '../../test/fixtures.mjs';
import {commerceServer} from '../../src/http.mjs';
import {CommerceAdmission,SharedServices} from '../../src/shared-services.mjs';
import {batch,header} from '../../test/fixtures.mjs';
import {hash,RequestAuth} from '../../src/security.mjs';
import {ABIS} from '../../src/authority.mjs';
import {authorityLinks,canonicalVersionResult,payComponentPreimages} from '../../src/authority-spec.mjs';
import {fixture} from './fixture.mjs';
import {stateABIs} from '../core/wallet.js';
import {issueInvoiceABI} from '../merchant-order.js';
import {orderABI,listingABI,inventoryABI} from '../buyer-order.js';
import {invoiceABI,merchantABI,paymentABI,routerABI,quoteABI,adapterABI} from '../native-pay.js';
const f=setup(),{store,product,listing}=await published(f),wf=fixture(),zero=address(0),Z=b32(0),payId=b32(901),invoiceId=b32(900),quoteId=b32(902),assetHash=b32(903);
listing.quoteAsset=zero;f.source.nativeAcceptedAssetsHash=async()=>assetHash;
f.db.run('INSERT INTO catalogue_projection VALUES(?,?,?,?,?)',b32(2),JSON.stringify(listing),b32(100),100,1);
const temp=mkdtempSync(join(tmpdir(),'com4-browser-r11-'));
let api,browser,account=buyer,errors=[],broadcasts=[],walletCalls=0,attempt=null,order=null,invoice=null,payment=null;
const server=createServer((req,res)=>{
 if(req.url.startsWith('/v1/'))return api.listeners('request')[0](req,res);
 const path=req.url==='/'?'index.html':req.url.slice(1);
 if(!['index.html','public.html','public.js','public.css','operations.html','operations.js','high_street_logo.png'].includes(path)){res.writeHead(404);res.end();return;}
 res.writeHead(200,{'Content-Type':path.endsWith('.js')?'text/javascript':path.endsWith('.css')?'text/css':path.endsWith('.png')?'image/png':'text/html','Content-Security-Policy':"default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"});
 res.end(readFileSync(join(temp,'site',path)));
});
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
 api=commerceServer(f.service,new RequestAuth(f.db,{origin,chainId:'420',now:f.now}),{origin,now:f.now,rateLimit:10000});
 for(const [i,name] of ['PaymentRouter420','CanonicalPayQuote420','SettlementRouter420'].entries())wf.config.contracts[name]={address:address(80+i),verified:true,version:'1',versionResult:canonicalVersionResult(name),codeHash:keccak256('0x6000'),componentId:keccak256(toUtf8Bytes(payComponentPreimages[name])),registryVersion:[1,0,0]};
 const config={...wf.config,origin,apiUrl:origin+'/',nativePayment:{approved:true,native420AcceptedAssetsHash:assetHash}};
 f.source.intent=(method,args)=>({chainId:'420',target:config.contracts.OrderRegistry420.address,method,args,requiresWalletAuthorization:true,canonicalAuthority:false});
 f.source.transaction=(contract,method,args)=>({contract,method,args,chainId:'420',target:config.contracts[contract].address,data:new Interface(ABIS[contract]).encodeFunctionData(method,args),canonicalAuthority:false,requiresWalletAuthorization:true});
 const manifest=join(temp,'manifest.json');writeFileSync(manifest,JSON.stringify(config));
 execFileSync(process.execPath,['scripts/build.mjs'],{cwd:new URL('..',import.meta.url),env:{...process.env,COMMERCE_WEB_TEST_OUTPUT:join(temp,'site'),COMMERCE_WEB_MANIFEST:manifest,COMMERCE_WEB_MANIFEST_SHA256:createHash('sha256').update(readFileSync(manifest)).digest('hex')},stdio:'inherit'});
 browser=await chromium.launch({headless:true,...process.env.COMMERCE_CHROMIUM_PATH?{executablePath:process.env.COMMERCE_CHROMIUM_PATH,args:['--no-sandbox','--disable-dev-shm-usage']}:{}});const context=await browser.newContext({viewport:{width:1280,height:900}}),page=await context.newPage();
 page.on('pageerror',e=>errors.push(e.message));page.on('dialog',d=>d.accept());
 const registry=new Interface(['function component(bytes32) view returns(tuple(bytes32 componentId,address implementation,bytes32 runtimeCodeHash,tuple(uint16 major,uint16 minor,uint16 patch) version,uint8 lifecycle))','function isActive(bytes32) view returns(bool)']);
 const nativeOrderABI=new Interface(['function orderGuard(bytes32) view returns(address)']);
 const actions=new Interface(['function createOrder(bytes32,bytes32,uint32,uint256,address,uint256)','function cancelOrder(bytes32)','function completeOrder(bytes32)','function payNativeInvoice(bytes32,uint256,uint64,bytes32)','function recordFulfillment(bytes32,bytes32)','function reconcilePayment(bytes32)',...issueInvoiceABI.fragments]);
 const merchantStateABI=new Interface(stateABIs.MerchantRegistry420);
 const orderRow=()=>order?[order.listingId,Number(order.listingRevision),order.buyer,order.seller,BigInt(order.quantity),order.paymentAsset,BigInt(order.totalAmount),order.settlementAdapterId,order.paymentRef,order.fulfillmentHash??Z,order.disputeHash??Z,Number(order.status),1,2]:[Z,0,zero,zero,0,zero,0,Z,Z,Z,Z,0,0,0];
 await page.exposeFunction('walletRequest',async call=>{
   walletCalls++;const {method,params}=call,tx=params?.[0];
   if(['eth_accounts','eth_requestAccounts'].includes(method))return [account.address.toLowerCase()];
   if(method==='personal_sign')return account.signMessage(Buffer.from(params[0].slice(2),'hex'));
   if(method==='eth_getBlockByNumber')return {hash:f.source.blockHash,number:'0x64',timestamp:'0x'+f.source.blockTimestamp.toString(16)};
   if(method==='eth_getTransactionReceipt')return null;
   if(method==='eth_sendTransaction'){
     const parsed=actions.parseTransaction({data:tx.data});assert.ok(parsed);assert.equal(tx.from,account.address.toLowerCase());assert.equal(tx.value,parsed.name==='payNativeInvoice'?'0xc8':'0x0');
     assert.equal(tx.to,config.contracts[parsed.name==='payNativeInvoice'?'PaymentRouter420':parsed.name==='createMerchantInvoice'?'InvoiceRegistry420':parsed.name==='reconcilePayment'?'MarketPaySettlementAdapter420':'OrderRegistry420'].address);
     if(parsed.name==='createMerchantInvoice'){const terms=parsed.args[1];assert.equal(parsed.args[0],invoiceId);assert.equal(terms.merchant.toLowerCase(),seller.address.toLowerCase());assert.equal(terms.amount,200n);assert.equal(terms.acceptedAssetsHash,assetHash);assert.equal(terms.partialPayments,false);}
     if(parsed.name==='recordFulfillment')assert.equal(parsed.args[1],b32(56));
     broadcasts.push(parsed.name);return b32(950+broadcasts.length);
   }
   if(method==='eth_call'){
     const to=tx.to.toLowerCase(),data=tx.data,name=Object.keys(config.contracts).find(n=>config.contracts[n].address===to);
     if(to===config.registry.address){let p;try{p=registry.parseTransaction({data})}catch{}if(p){const b=Object.values(config.contracts).find(v=>v.componentId===p.args[0]);return registry.encodeFunctionResult(p.name,p.name==='isActive'?[true]:[[b.componentId,b.address,b.codeHash,[1,0,0],2]]);}}
     if(name==='MarketPaySettlementAdapter420')for(const [method,target] of [['paymentRouter','PaymentRouter420'],['quoteSource','CanonicalPayQuote420'],['settlementRouter','SettlementRouter420']]){const abi=new Interface(['function '+method+'() view returns(address)']);if(data===abi.encodeFunctionData(method))return abi.encodeFunctionResult(method,[config.contracts[target].address]);}
     if(name==='OrderRegistry420'&&data.startsWith(orderABI.getFunction('getOrder').selector))return orderABI.encodeFunctionResult('getOrder',[orderRow()]);
     if(name==='OrderRegistry420'&&data.startsWith(nativeOrderABI.getFunction('orderGuard').selector))return nativeOrderABI.encodeFunctionResult('orderGuard',[config.contracts.MarketPaySettlementAdapter420.address]);
     if(name==='ListingRegistry420'&&data.startsWith(listingABI.getFunction('getListing').selector))return listingABI.encodeFunctionResult('getListing',[[listing.seller,Z,Z,Z,listing.metadataHash,listing.policyId,listing.saleMechanism,listing.settlementAdapterId,zero,100,10,0,1,true]]);
     if(name==='InventoryReservation420'&&data.startsWith(inventoryABI.getFunction('available').selector))return inventoryABI.encodeFunctionResult('available',[10]);
     if(name==='InvoiceRegistry420'){
       if(data.startsWith(invoiceABI.getFunction('getInvoice').selector))return invoiceABI.encodeFunctionResult('getInvoice',invoice?[[b32(1),seller.address,Z,'0x343230',200,Math.floor(f.now()/1000)+86400,Math.floor(f.now()/1000)+2678400,0,1,false,0,assetHash,Z,Z,true]]:[[Z,zero,Z,'0x000000',0,0,0,0,0,false,0,Z,Z,Z,false]]);
       if(data.startsWith(invoiceABI.getFunction('guardedInvoices').selector))return invoiceABI.encodeFunctionResult('guardedInvoices',[config.contracts.MarketPaySettlementAdapter420.address,config.contracts.MarketPaySettlementAdapter420.codeHash,seller.address,buyer.address,zero,200]);
       if(data.startsWith(invoiceABI.getFunction('isClosed').selector))return invoiceABI.encodeFunctionResult('isClosed',[!!payment]);
       if(data.startsWith(invoiceABI.getFunction('paidAmount').selector))return invoiceABI.encodeFunctionResult('paidAmount',[payment?200:0]);
     }
     if(name==='MarketPaySettlementAdapter420'){
       if(data.startsWith(adapterABI.getFunction('invoiceIdForOrder').selector))return adapterABI.encodeFunctionResult('invoiceIdForOrder',[invoiceId]);
       if(data.startsWith(adapterABI.getFunction('invoiceOrder').selector))return adapterABI.encodeFunctionResult('invoiceOrder',[attempt.order_id]);
     }
     if(name==='MerchantRegistry420'&&data.startsWith(merchantStateABI.getFunction('merchants').selector))return merchantStateABI.encodeFunctionResult('merchants',[seller.address,Z,Z,1,true,1]);
     if(name==='MerchantRegistry420'&&data.startsWith(merchantABI.getFunction('currentPayout').selector))return merchantABI.encodeFunctionResult('currentPayout',[seller.address,1,Z]);
     if(name==='CanonicalPayQuote420'){
       if(data.startsWith(quoteABI.getFunction('nativeAcceptedAssetsHash').selector))return quoteABI.encodeFunctionResult('nativeAcceptedAssetsHash',[assetHash]);
       if(data.startsWith(quoteABI.getFunction('quoteNative').selector))return quoteABI.encodeFunctionResult('quoteNative',[[quoteId,seller.address,seller.address,200,Math.floor(f.now()/1000)+40]]);
     }
     if(name==='PaymentRegistry420'){
       if(data.startsWith(paymentABI.getFunction('checkoutPaymentForInvoice').selector))return paymentABI.encodeFunctionResult('checkoutPaymentForInvoice',[payment?payId:Z]);
       if(data.startsWith(paymentABI.getFunction('derivePaymentId').selector))return paymentABI.encodeFunctionResult('derivePaymentId',[payId]);
       if(data.startsWith(paymentABI.getFunction('getPayment').selector))return paymentABI.encodeFunctionResult('getPayment',[[invoiceId,buyer.address,seller.address,zero,200,zero,200,quoteId,1,payment?b32(55):Z,0,0,payment?5:0]]);
     }
     if(name==='PaymentRouter420'&&data.startsWith(routerABI.getFunction('usedCheckoutNonces').selector))return routerABI.encodeFunctionResult('usedCheckoutNonces',[false]);
     if(tx.from){let p;try{p=actions.parseTransaction({data})}catch{}if(p)return '0x';}
     if(name)for(const [owner,getter,target] of authorityLinks){if(owner!==name)continue;const abi=new Interface(['function '+getter+'() view returns(address)']);if(data===abi.encodeFunctionData(getter))return abi.encodeFunctionResult(getter,[target==='Registry'?config.registry.address:config.contracts[target].address]);}
   }
   return wf.provider.request(call);
 });
 await page.addInitScript(({now})=>{Date.now=()=>now;const listeners={};window.ethereum={request:c=>window.walletRequest(c),on:(e,fn)=>listeners[e]=fn,removeListener:e=>delete listeners[e]};window.emitWallet=e=>listeners[e]?.();},{now:f.now()});
 const clean=async()=>assert.equal(await page.locator('#error').isVisible(),false,await page.locator('#error').textContent());
 const ready=async()=>{await page.waitForFunction(()=>document.querySelector('#message').textContent==='Results loaded'||!document.querySelector('#error').hidden);await clean();};
 const connected=async()=>{await page.getByRole('button',{name:'Connect Wallet for checkout'}).click();await page.waitForFunction(()=>document.querySelector('#message').textContent.includes('Chain-backed order/payment status refreshed')||!document.querySelector('#error').hidden);await clean();};
 const refreshed=async()=>{await page.locator('#message').evaluate(e=>e.textContent='refreshing');await page.locator('#refresh').click();await page.waitForFunction(()=>document.querySelector('#message').textContent.includes('Chain-backed order/payment status refreshed')||!document.querySelector('#error').hidden);await clean();};

 const sellerLoad=async()=>{account=seller;await page.goto(origin+'/operations.html');await page.getByRole('button',{name:'Connect verified Wallet'}).click();await page.getByText('Verified Wallet connected.',{exact:false}).waitFor();await page.locator('#open input').fill(store.store_id);await page.locator('#open button').click();await page.waitForFunction(()=>document.querySelector('#status').textContent.includes('Verified finalized merchant operations loaded')||!document.querySelector('#error').hidden);await clean();};
 const sellerRefresh=async()=>{await page.locator('#status').evaluate(e=>e.textContent='refreshing');await page.locator('#refresh').click();await page.waitForFunction(()=>document.querySelector('#status').textContent.includes('Verified finalized merchant operations loaded')||!document.querySelector('#error').hidden);await clean();};

 const itemClass=keccak256(toUtf8Bytes('420/MARKET/ITEM/PHYSICAL_GOOD/V1'));
 Object.assign(listing,{itemClass,assetRef:b32(13)});
 f.db.run('UPDATE catalogue_projection SET payload=? WHERE listing_id=?',JSON.stringify(listing),b32(2));
 const policy={environment:'local',chainId:'420',commerceAdmission:{schema:'420-commerce-synthetic-admission-v1',chainId:'420',reviewed:true,requireCompliance:false,policyDigest:'a'.repeat(64),entries:[{listingId:b32(2),merchantId:b32(1),controller:seller.address.toLowerCase(),generation:'0',category:'synthetic_ordinary_goods',metadataHash:product.metadata_hash,assetRef:b32(13),policyId:b32(40),adapterId:b32(41),reviewDigest:'b'.repeat(64),expiresAt:f.now()+10000}]}};
 const admission=new CommerceAdmission(policy,{now:f.now});f.service.admission=admission;
 await page.goto(origin+'/');await ready();assert.match(await page.locator('#count').textContent(),/1 products loaded/);assert.equal(walletCalls,0);
 f.service.admission=new CommerceAdmission({environment:'local',chainId:'420'},{now:f.now});
 await page.goto(origin+'/');await ready();assert.match(await page.locator('#count').textContent(),/0 products loaded/);assert.equal(walletCalls,0);
 f.service.admission=admission;
 console.log('PASS HSM-R11 approved synthetic catalogue and fail-closed anonymous fallback');
 const cart=f.service.cart(buyer.address,{storeId:store.store_id,lines:[{listingId:b32(2),revision:1,quantity:'1'}]});
 const plan=await f.service.prepare(buyer.address,{cartId:cart.cart_id,cartVersion:1,idempotencyKey:'hsm-r11-browser-0001'});
 attempt=f.db.get('SELECT * FROM checkout_attempts WHERE attempt_id=?',plan.attempts[0].attemptId);
 order={listingId:b32(2),listingRevision:'1',buyer:buyer.address.toLowerCase(),seller:seller.address.toLowerCase(),quantity:'1',paymentAsset:zero,totalAmount:'100',settlementAdapterId:listing.settlementAdapterId,status:'1',paymentRef:Z,fulfillmentHash:Z,disputeHash:Z};f.orders.set(attempt.order_id,order);
 await f.projection.ingest(batch([]),[header(1,b32(100),b32(99),true)]);
 const e={eventName:'OrderCreated',fields:{orderId:attempt.order_id},provenance:{transactionHash:b32(200),logIndex:0}},eventId='420evt:v1:420:'+b32(100)+':'+b32(200)+':0',payload=JSON.stringify(e);
 f.db.run('INSERT INTO event_inbox VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,1)',eventId,'420',1,b32(100),b32(200),0,0,address(23),'420Market.OrderCreated',hash(payload),payload,'finalized',f.now());
 const requests=[],route={storeId:store.store_id,controller:seller.address.toLowerCase(),generation:'0',subject:'merchant-subject',subscriptionId:'subscription-1',recipient:'opaque-recipient',policyVersion:'policy-1'};
 f.service.sharedServices=new SharedServices({environment:'local',chainId:'420',sharedServices:{notifications:{verified:true,chainId:'420',apiVersion:'private-delivery-v1',origin:'https://notifications.example.invalid',routes:[route]}}},{notificationsCredential:'n'.repeat(64),fetcher:async(url,options)=>{const req=JSON.parse(options.body);requests.push(req);return new Response(JSON.stringify({deliveryId:'pending-1',idempotencyKey:req.idempotencyKey,status:'pending',version:1}));}});
 await sellerLoad();assert.equal(await page.getByLabel('Enable local in-app alerts').isChecked(),false);assert.equal(await page.getByLabel('Enable external operational alert delivery').isChecked(),false);
 assert.match(await page.locator('#integrations').textContent(),/ResourceProtocol: DISABLED_UNQUALIFIED/);
 const save=async()=>{await page.locator('#status').evaluate(e=>e.textContent='saving');await page.getByRole('button',{name:'Save notification preference'}).click();await page.waitForFunction(()=>document.querySelector('#status').textContent.includes('Verified finalized merchant operations loaded')||!document.querySelector('#error').hidden);await clean();};
 await page.getByLabel('Enable local in-app alerts').check();await save();assert.equal(await page.getByRole('button',{name:'Queue external operational alert'}).count(),0);assert.equal(requests.length,0);
 await page.getByLabel('Enable external operational alert delivery').check();await save();await page.getByRole('button',{name:'Queue external operational alert'}).click();await page.getByText('420Notifications receipt: pending',{exact:false}).waitFor();assert.equal(requests.length,1);assert.equal(requests[0].event.eventId,hash(eventId));assert.equal(JSON.stringify(requests[0]).includes(attempt.order_id),false);
 await page.getByLabel('Enable local in-app alerts').uncheck();await save();assert.equal(await page.getByRole('button',{name:'Queue external operational alert'}).count(),0);assert.equal(await page.getByLabel('Enable external operational alert delivery').isChecked(),false);
 console.log('PASS HSM-R11 signed separate operational consent and pending-only external delivery');
 await page.getByLabel('Enable local in-app alerts').check();await page.getByLabel('Enable external operational alert delivery').check();await save();
 f.setController(attacker.address);f.setController(seller.address);await sellerRefresh();assert.equal(await page.getByLabel('Enable external operational alert delivery').isChecked(),false);assert.equal(await page.getByLabel('Enable external operational alert delivery').isDisabled(),true);assert.equal(await page.getByRole('button',{name:'Queue external operational alert'}).count(),0);
 await page.setViewportSize({width:320,height:740});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);
 assert.deepEqual((await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa','wcag22aa']).analyze()).violations,[]);
 assert.deepEqual(errors,[]);assert.equal(broadcasts.length,0);
 console.log('PASS HSM-R11 controller rotation invalidates consent and responsive accessible controls');
 console.log('HSM-R11 Chromium: 3 PASS; actual HTTP/SQLite/SDK; mocked Wallet/RPC and external response; no live delivery or settlement claim');
}finally{if(browser)await browser.close();await new Promise(r=>server.close(r));f.close();rmSync(temp,{recursive:true,force:true});}
