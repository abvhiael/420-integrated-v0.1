import assert from 'node:assert/strict';
import {startProxy,buildApproved,responsive} from './r15-proxy-fixture.mjs';
let edge;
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
import {RequestAuth} from '../../src/security.mjs';
import {ABIS} from '../../src/authority.mjs';
import {authorityLinks,canonicalVersionResult,payComponentPreimages} from '../../src/authority-spec.mjs';
import {fixture} from './fixture.mjs';
import {orderABI,listingABI,inventoryABI} from '../buyer-order.js';
import {invoiceABI,merchantABI,paymentABI,routerABI,quoteABI,adapterABI} from '../native-pay.js';
const f=setup(),{product,listing}=await published(f),wf=fixture(),zero=address(0),Z=b32(0),payId=b32(901),invoiceId=b32(900),quoteId=b32(902),assetHash=b32(903);
listing.quoteAsset=zero;
f.db.run('INSERT INTO catalogue_projection VALUES(?,?,?,?,?)',b32(2),JSON.stringify(listing),b32(100),100,1);
const temp=mkdtempSync(join(tmpdir(),'com4-browser-r08-'));
let api,browser,account=buyer,errors=[],broadcasts=[],walletCalls=0,attempt=null,order=null,invoice=null,payment=null;
const server=createServer((req,res)=>{
 if(req.url.startsWith('/v1/'))return edge?edge.serve(req,res):api.listeners('request')[0](req,res);
 const path=req.url==='/'?'index.html':req.url.slice(1);
 if(!['index.html','public.html','public.js','public.css','high_street_logo.png'].includes(path)){res.writeHead(404);res.end();return;}
 res.writeHead(200,{'Content-Type':path.endsWith('.js')?'text/javascript':path.endsWith('.css')?'text/css':path.endsWith('.png')?'image/png':'text/html','Content-Security-Policy':"default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"});
 res.end(readFileSync(join(temp,'site',path)));
});
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
 api=commerceServer(f.service,new RequestAuth(f.db,{origin,chainId:'420',now:f.now}),{origin,now:f.now,rateLimit:10000});
  if(process.env.HSM_R15_PROXY==='1')edge=await startProxy(api,f.projection,origin);
 for(const [i,name] of ['PaymentRouter420','CanonicalPayQuote420','SettlementRouter420'].entries())wf.config.contracts[name]={address:address(80+i),verified:true,version:'1',versionResult:canonicalVersionResult(name),codeHash:keccak256('0x6000'),componentId:keccak256(toUtf8Bytes(payComponentPreimages[name])),registryVersion:[1,0,0]};
 const config={...wf.config,origin,apiUrl:origin+'/',nativePayment:{approved:true,native420AcceptedAssetsHash:assetHash}};
 f.source.intent=(method,args)=>({chainId:'420',target:config.contracts.OrderRegistry420.address,method,args,requiresWalletAuthorization:true,canonicalAuthority:false});
 f.source.transaction=(contract,method,args)=>({contract,method,args,chainId:'420',target:config.contracts[contract].address,data:new Interface(ABIS[contract]).encodeFunctionData(method,args),canonicalAuthority:false,requiresWalletAuthorization:true});
 const manifest=join(temp,'manifest.json');writeFileSync(manifest,JSON.stringify(config));
 execFileSync(process.execPath,['scripts/build.mjs'],{cwd:new URL('..',import.meta.url),env:{...(edge?buildApproved(manifest,origin):process.env),COMMERCE_WEB_TEST_OUTPUT:join(temp,'site'),COMMERCE_WEB_MANIFEST:manifest,COMMERCE_WEB_MANIFEST_SHA256:createHash('sha256').update(readFileSync(manifest)).digest('hex')},stdio:'inherit'});
 browser=await chromium.launch({headless:true,...process.env.COMMERCE_CHROMIUM_PATH?{executablePath:process.env.COMMERCE_CHROMIUM_PATH,args:['--no-sandbox','--disable-dev-shm-usage']}:{}});const context=await browser.newContext({viewport:{width:1280,height:900}}),page=await context.newPage();
 page.on('pageerror',e=>errors.push(e.message));page.on('dialog',d=>d.accept());
 const registry=new Interface(['function component(bytes32) view returns(tuple(bytes32 componentId,address implementation,bytes32 runtimeCodeHash,tuple(uint16 major,uint16 minor,uint16 patch) version,uint8 lifecycle))','function isActive(bytes32) view returns(bool)']);
 const nativeOrderABI=new Interface(['function orderGuard(bytes32) view returns(address)']);
 const actions=new Interface(['function createOrder(bytes32,bytes32,uint32,uint256,address,uint256)','function cancelOrder(bytes32)','function completeOrder(bytes32)','function payNativeInvoice(bytes32,uint256,uint64,bytes32)']);
 const orderRow=()=>order?[order.listingId,Number(order.listingRevision),order.buyer,order.seller,BigInt(order.quantity),order.paymentAsset,BigInt(order.totalAmount),order.settlementAdapterId,order.paymentRef,order.fulfillmentHash??Z,order.disputeHash??Z,Number(order.status),1,2]:[Z,0,zero,zero,0,zero,0,Z,Z,Z,Z,0,0,0];
 await page.exposeFunction('walletRequest',async call=>{
   walletCalls++;const {method,params}=call,tx=params?.[0];
   if(['eth_accounts','eth_requestAccounts'].includes(method))return [account.address.toLowerCase()];
   if(method==='personal_sign')return account.signMessage(Buffer.from(params[0].slice(2),'hex'));
   if(method==='eth_getBlockByNumber')return {hash:f.source.blockHash,number:'0x64',timestamp:'0x'+f.source.blockTimestamp.toString(16)};
   if(method==='eth_getTransactionReceipt')return null;
   if(method==='eth_sendTransaction'){
     const parsed=actions.parseTransaction({data:tx.data});assert.ok(parsed);assert.equal(tx.from,account.address.toLowerCase());assert.equal(tx.value,parsed.name==='payNativeInvoice'?'0xc8':'0x0');
     assert.equal(tx.to,config.contracts[parsed.name==='payNativeInvoice'?'PaymentRouter420':'OrderRegistry420'].address);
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
       if(data.startsWith(invoiceABI.getFunction('getInvoice').selector))return invoiceABI.encodeFunctionResult('getInvoice',[[b32(1),seller.address,Z,'0x343230',200,Math.floor(f.now()/1000)+1000,Math.floor(f.now()/1000)+2000,0,1,false,0,assetHash,Z,Z,true]]);
       if(data.startsWith(invoiceABI.getFunction('guardedInvoices').selector))return invoiceABI.encodeFunctionResult('guardedInvoices',[config.contracts.MarketPaySettlementAdapter420.address,config.contracts.MarketPaySettlementAdapter420.codeHash,seller.address,buyer.address,zero,200]);
       if(data.startsWith(invoiceABI.getFunction('isClosed').selector))return invoiceABI.encodeFunctionResult('isClosed',[!!payment]);
       if(data.startsWith(invoiceABI.getFunction('paidAmount').selector))return invoiceABI.encodeFunctionResult('paidAmount',[payment?200:0]);
     }
     if(name==='MarketPaySettlementAdapter420'){
       if(data.startsWith(adapterABI.getFunction('invoiceIdForOrder').selector))return adapterABI.encodeFunctionResult('invoiceIdForOrder',[invoiceId]);
       if(data.startsWith(adapterABI.getFunction('invoiceOrder').selector))return adapterABI.encodeFunctionResult('invoiceOrder',[attempt.order_id]);
     }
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
 await page.goto(origin+'/');await ready();assert.equal(walletCalls,0);
 await page.getByRole('button',{name:'Add to cart',exact:true}).click();await page.getByRole('button',{name:'Add to cart',exact:true}).click();
 assert.match(await page.locator('#cart').textContent(),/PRODUCT · 2/);await page.reload();await ready();assert.match(await page.locator('#cart').textContent(),/PRODUCT · 2/);assert.equal(walletCalls,0);
 console.log('PASS HSM-R08 anonymous shopping and reload recovery without Wallet access');
 await connected();await page.locator('#review').click();await page.getByRole('button',{name:'Review and sign Market order'}).waitFor();await clean();
 attempt=f.db.get('SELECT * FROM checkout_attempts');assert.ok(attempt);assert.equal(attempt.quantity,'2');
 const stableOrder=attempt.order_id;
 await page.reload();await ready();await connected();await page.getByRole('button',{name:'Review and sign Market order'}).waitFor();
 assert.equal(f.db.get('SELECT COUNT(*) AS n FROM checkout_attempts').n,1);assert.equal(f.db.get('SELECT order_id FROM checkout_attempts').order_id,stableOrder);
 await page.getByRole('button',{name:'Review and sign Market order'}).click();await page.getByText('Prior order submission unresolved.',{exact:false}).waitFor();await clean();assert.deepEqual(broadcasts,['createOrder']);
 await page.reload();await ready();await connected();await page.getByText('Prior order submission unresolved.',{exact:false}).waitFor();assert.equal(await page.getByRole('button',{name:'Review and sign Market order'}).count(),0);assert.equal(broadcasts.length,1);
 console.log('PASS HSM-R08 signed history, stable order ID, interrupted submission and duplicate Wallet fencing');
 order={listingId:b32(2),listingRevision:'1',buyer:buyer.address.toLowerCase(),seller:seller.address.toLowerCase(),quantity:'2',paymentAsset:zero,totalAmount:'200',settlementAdapterId:listing.settlementAdapterId,status:'1',paymentRef:Z,fulfillmentHash:Z,disputeHash:Z};f.orders.set(stableOrder,order);
 await refreshed();await page.getByText('Merchant must publish the exact guarded invoice',{exact:false}).waitFor();await page.getByRole('button',{name:'Review cancellation of unpaid order'}).waitFor();
 await page.getByLabel('Delivery address').fill('Private delivery');await page.getByLabel('Contact',{exact:true}).fill('Private contact');await page.getByRole('button',{name:'Save encrypted delivery'}).click();await page.getByText('Delivery details saved to protected order storage.').waitFor();
 assert.equal((await f.service.readDelivery(buyer.address,attempt.attempt_id)).address,'Private delivery');
 invoice={active:true,merchantId:b32(1),merchant:order.seller,amount:'200',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:String(f.now()/1000+1000),refundUntil:String(f.now()/1000+2000)};
 f.invoices.set(invoiceId,invoice);await refreshed();await page.getByRole('button',{name:'Review and pay native $420 through approved Pay'}).click();await page.getByText('Atomic Pay checkout broadcast',{exact:false}).waitFor();await clean();assert.deepEqual(broadcasts,['createOrder','payNativeInvoice']);
 await page.reload();await ready();await connected();await page.getByText('Prior payment submission unresolved.',{exact:false}).waitFor();assert.equal(await page.getByRole('button',{name:'Review and pay native $420 through approved Pay'}).count(),0);assert.equal(await page.getByRole('button',{name:'Review cancellation of unpaid order'}).count(),0);
 console.log('PASS HSM-R08 guarded invoice, protected delivery, reviewed native checkout and pending payment recovery');
 payment={invoiceId,payer:order.buyer,merchant:order.seller,settlementAsset:zero,settlementAmount:'200',receiptHash:b32(55),status:'5',refundedAmount:'0',tipAmount:'0'};
 f.payments.set(payId,payment);f.source.invoicePaid=async()=>({amount:'200',closed:true});order.paymentRef=payId;order.status='3';order.fulfillmentHash=b32(56);
 await refreshed();await page.getByText('Receipt commitment:',{exact:false}).waitFor();await page.getByRole('button',{name:'Review completion of fulfilled order'}).click();await page.getByText('Prior completeOrder submission unresolved.',{exact:false}).waitFor();await clean();assert.equal(broadcasts.at(-1),'completeOrder');
 order.status='4';await refreshed();await page.getByText('COMPLETED · Canonical payment confirmed',{exact:false}).waitFor();
 account=attacker;await page.evaluate(()=>window.emitWallet('accountsChanged'));assert.equal(await page.locator('#attempts li').count(),0);await connected();assert.equal(await page.locator('#attempts li').count(),0);assert.equal(await page.locator('#cart li').count(),0);
 account=buyer;await page.evaluate(()=>window.emitWallet('accountsChanged'));await connected();await page.getByText('COMPLETED · Canonical payment confirmed',{exact:false}).waitFor();
 assert.deepEqual(errors,[]);await page.setViewportSize({width:320,height:740});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);assert.deepEqual((await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa','wcag22aa']).analyze()).violations,[]);
 if(edge)await responsive(page,'customer checkout');
 console.log('PASS HSM-R08 finalized receipt, buyer completion, account isolation and responsive accessibility');
 console.log('HSM-R08 Chromium customer lifecycle: 4 PASS, 0 failed, 0 skipped; real signed HTTP/SQLite/SDK, mocked Wallet/RPC; no live-chain claim');
  if(edge){assert.ok(edge.requests()>0);console.log('PASS HSM-R15 real authenticated Pages proxy hop');}
}finally{if(browser)await browser.close();await new Promise(r=>server.close(r));if(edge)await edge.close();f.close();rmSync(temp,{recursive:true,force:true});}
