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
import {setup,published,seller,buyer,b32,address,NOW} from '../../test/fixtures.mjs';
import {commerceServer} from '../../src/http.mjs';
import {RequestAuth} from '../../src/security.mjs';
import {ABIS,refundReadABI} from '../../src/authority.mjs';
import {canonicalVersionResult} from '../../src/authority-spec.mjs';
import {fixture} from './fixture.mjs';
import {refundABI} from '../merchant-refund.js';
import {orderABI,invoiceABI,paymentABI,adapterABI} from '../native-pay.js';
const f=setup(),wf=fixture(),temp=mkdtempSync(join(tmpdir(),'com4-browser-r05-'));
const zero=address(0),z32=b32(0),payId=b32(901),invId=b32(900),mid=b32(1),reason=b32(77);
let api,browser,requestRecord=null,delivered=0n,authorized=0n,escrow=0n,mode='unknown',broadcasts=[],errors=[];
const server=createServer((req,res)=>{
 if(req.url.startsWith('/v1/'))return api.listeners('request')[0](req,res);
 const path=req.url==='/'?'index.html':req.url.slice(1);
 if(!['index.html','operations.html','operations.js','public.css','high_street_logo.png'].includes(path)){res.writeHead(404);res.end();return;}
 res.writeHead(200,{'Content-Type':path.endsWith('.js')?'text/javascript':path.endsWith('.css')?'text/css':path.endsWith('.png')?'image/png':'text/html'});
 res.end(readFileSync(join(temp,'site',path)));
});
try{
 const {store,listing}=await published(f);listing.quoteAsset=zero;
 const cart=f.service.cart(buyer.address,{storeId:store.store_id,lines:[{listingId:b32(2),revision:1,quantity:'1'}]});
 const {attempts:[attempt]}=await f.service.prepare(buyer.address,{cartId:cart.cart_id,cartVersion:1,idempotencyKey:'r05-browser-checkout'});
 const order={listingId:b32(2),listingRevision:'1',buyer:buyer.address.toLowerCase(),seller:seller.address.toLowerCase(),quantity:'1',paymentAsset:zero,totalAmount:'100',settlementAdapterId:b32(41),status:'4',paymentRef:payId};
 f.orders.set(attempt.orderId,order);
 const invoice={active:true,merchantId:mid,merchant:order.seller,amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:String(NOW/1000+1000),refundUntil:String(NOW/1000+2000)};
 f.invoices.set(invId,invoice);
 const payment={invoiceId:invId,payer:order.buyer,merchant:order.seller,settlementAsset:zero,settlementAmount:'100',tipAmount:'10',receiptHash:b32(55),status:'7',refundedAmount:'10'};
 f.payments.set(payId,payment);
 f.source.blockTimestamp=NOW/1000;
 const setState=(auth,paid,m)=>{authorized=BigInt(auth);delivered=BigInt(paid);mode=m;payment.refundedAmount=String(auth);payment.status=auth===110?'6':auth===0?'5':'7';f.source.blockNumber++;f.source.blockHash=b32(f.source.blockNumber);};
 setState(10,0,'unknown');
 f.source.deliveredRefund=async()=>mode==='unknown'?null:delivered.toString();
 f.source.refundRecorded=async()=>delivered.toString();f.source.refundEscrow=async()=>escrow.toString();
 f.source.fundedRefund=async rid=>requestRecord?.refundId===rid&&mode==='returned'?{executed:true,record:{paymentId:payId,settlementAsset:zero,recipient:order.buyer,amount:requestRecord.amount,reasonHash:reason}}:{executed:false,record:{paymentId:z32}};
 await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));const origin='http://127.0.0.1:'+server.address().port;
 api=commerceServer(f.service,new RequestAuth(f.db,{origin,chainId:'420',now:f.now}),{origin,now:f.now,rateLimit:10000});
 wf.config.contracts.RefundManager420={address:address(88),codeHash:wf.config.registry.codeHash,verified:true,version:'1',versionResult:canonicalVersionResult('RefundManager420'),componentId:keccak256(toUtf8Bytes('420/APP/420PAY/REFUND_MANAGER')),registryVersion:[1,0,0]};
 const config={...wf.config,origin,apiUrl:origin+'/'},manager=config.contracts.RefundManager420.address,adapter=config.contracts.MarketPaySettlementAdapter420.address;
 f.source.transaction=(contract,method,args)=>({contract,method,args,target:config.contracts[contract].address,chainId:'420',data:new Interface(contract==='RefundManager420'?refundReadABI:ABIS[contract]).encodeFunctionData(method,args),canonicalAuthority:false,requiresWalletAuthorization:true});
 const manifest=join(temp,'manifest.json');writeFileSync(manifest,JSON.stringify(config));
 execFileSync(process.execPath,['scripts/build.mjs'],{cwd:new URL('..',import.meta.url),env:{...process.env,COMMERCE_WEB_TEST_OUTPUT:join(temp,'site'),COMMERCE_WEB_MANIFEST:manifest,COMMERCE_WEB_MANIFEST_SHA256:createHash('sha256').update(readFileSync(manifest)).digest('hex')},stdio:'inherit'});
 browser=await chromium.launch({headless:true,...process.env.COMMERCE_CHROMIUM_PATH?{executablePath:process.env.COMMERCE_CHROMIUM_PATH,args:['--no-sandbox','--disable-dev-shm-usage']}:{}});
 const context=await browser.newContext({viewport:{width:1280,height:900}});
 const page=await context.newPage();page.on('pageerror',e=>errors.push(e.message));page.on('dialog',d=>d.accept());
 const merchantABI=new Interface(ABIS.MerchantRegistry420);
 await page.exposeFunction('walletRequest',async call=>{
   if(['eth_accounts','eth_requestAccounts'].includes(call.method))return [order.seller];
   if(call.method==='personal_sign')return seller.signMessage(Buffer.from(call.params[0].slice(2),'hex'));
   if(call.method==='eth_getBlockByNumber')return {hash:f.source.blockHash,timestamp:'0x'+Math.floor(NOW/1000).toString(16)};
   if(call.method==='eth_sendTransaction'){
     const tx=call.params[0];assert.equal(tx.to,manager);const d=refundABI.parseTransaction({data:tx.data});assert.equal(d.name,'payMerchantRefund');assert.equal(d.args[1],payId);assert.equal(d.args[2],100n);assert.equal(d.args[3],reason);assert.equal(tx.value,'0x64');
     broadcasts.push(tx);requestRecord={refundId:d.args[0],amount:d.args[2].toString()};return b32(999);
   }
   if(call.method==='eth_call'){
     const tx=call.params[0];if(call.params[1]==='latest'){assert.equal(tx.to,manager);return '0x';}
     const n=Object.keys(config.contracts).find(k=>config.contracts[k].address===tx.to);
     const iface=({OrderRegistry420:orderABI,PaymentRegistry420:paymentABI,InvoiceRegistry420:invoiceABI,MerchantRegistry420:merchantABI,MarketPaySettlementAdapter420:adapterABI,RefundManager420:refundABI})[n];
     const d=iface?.parseTransaction({data:tx.data}),fn=d?.name;
     const values={
       getOrder:[[order.listingId,1,order.buyer,order.seller,1,zero,100,order.settlementAdapterId,payId,z32,z32,4,1,2]],
       getPayment:[[invId,order.buyer,order.seller,zero,100,zero,100,b32(56),1,payment.receiptHash,10,authorized,Number(payment.status)]],
       getInvoice:[[mid,order.seller,z32,'0x343230',100,invoice.expiresAt,invoice.refundUntil,0,1,false,0,b32(3),z32,z32,true]],
       merchants:[order.seller,z32,z32,1,true,1],
       invoiceIdForOrder:[invId],invoiceOrder:[attempt.orderId],checkoutPaymentForInvoice:[payId],orderGuard:[adapter],
       paymentRegistry:[config.contracts.PaymentRegistry420.address],
       refunds:mode==='returned'?[payId,zero,order.buyer,100,reason,1]:[z32,zero,zero,0,z32,0],
       fundedRefundExecuted:[mode==='returned'],deliveredByPayment:[delivered],refundedByPayment:[delivered],authorizedRefundEscrow:[escrow]
     };
     if(fn&&values[fn])return iface.encodeFunctionResult(fn,values[fn]);
   }
   return wf.provider.request(call);
 });
 await page.addInitScript(({now})=>{Date.now=()=>now;window.ethereum={request:c=>window.walletRequest(c),on:()=>{},removeListener:()=>{}};},{now:NOW});
 const load=async()=>{
   await page.goto(origin+'/operations.html');await page.locator('#connect').click();
   await page.waitForFunction(()=>document.querySelector('#status').textContent.includes('Verified Wallet connected')||!document.querySelector('#error').hidden);
   assert.equal(await page.locator('#error').isVisible(),false,await page.locator('#error').textContent());
   await page.locator('#open input').fill(store.store_id);await page.locator('#open button').click();
   await page.waitForFunction(()=>document.querySelector('#status').textContent.includes('Verified finalized merchant operations loaded')||!document.querySelector('#error').hidden);
   assert.equal(await page.locator('#error').isVisible(),false,await page.locator('#error').textContent());
 };
 await load();assert.match(await page.locator('#orders').textContent(),/refund delivery unknown/);assert.match(await page.locator('#assets').textContent(),/"netBaseUnits":null/);
 setState(10,0,'authorized');await load();assert.match(await page.locator('#orders').textContent(),/authorization is not full delivery/);assert.match(await page.locator('#assets').textContent(),/"netBaseUnits":"110"/);
 setState(10,10,'ready');await load();
 await page.locator('#orders input').nth(1).fill(reason);
 await page.getByRole('button',{name:'Prepare refund handoff'}).click();
 await page.getByRole('button',{name:'Review and fund refund via Wallet'}).waitFor();
 assert.equal(broadcasts.length,0);assert.match(await page.locator('#orders').textContent(),/Governance handoff/);
 await page.getByRole('button',{name:'Review and fund refund via Wallet'}).click();
 await page.waitForFunction(()=>document.querySelector('#orders').textContent.includes('REFUND_BROADCAST_NOT_FINAL')||!document.querySelector('#error').hidden);
 assert.equal(await page.locator('#error').isVisible(),false,await page.locator('#error').textContent());assert.equal(broadcasts.length,1);
 assert.match(await page.locator('#orders').textContent(),/no returned funds claimed/);
 setState(110,110,'returned');await load();
 assert.match(await page.locator('#refunds').textContent(),/FUNDS_RETURNED_COMPLETED_ORDER_TERMINAL/);assert.match(await page.locator('#orders').textContent(),/completed order remains terminal/);
 assert.match(await page.locator('#assets').textContent(),/"netBaseUnits":"0"/);assert.equal(await page.getByRole('button',{name:'Review and fund refund via Wallet'}).count(),0);
 assert.deepEqual((await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa','wcag22aa']).analyze()).violations,[]);
 await page.setViewportSize({width:320,height:740});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);
 assert.deepEqual(errors,[]);assert.equal(f.db.get('SELECT COUNT(*) AS n FROM refund_requests').n,1);
 console.log('HSM-R05 Chromium signed HTTP/SQLite checkout, refund request, explicit Wallet review, broadcast, finalized tip-inclusive completed refund, unknown delivery and responsive accessibility: PASS (mock RPC, actual local service; no live-chain claim)');
}finally{await browser?.close();await new Promise(resolve=>server.close(resolve));f.close();rmSync(temp,{recursive:true,force:true});}
