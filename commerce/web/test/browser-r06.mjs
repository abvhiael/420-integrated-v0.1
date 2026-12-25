import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {createHash} from 'node:crypto';
import {execFileSync} from 'node:child_process';
import {chromium} from 'playwright';
import AxeBuilder from '@axe-core/playwright';
import {Interface,keccak256} from 'ethers';
import {buyer,seller,b32,address,NOW} from '../../test/fixtures.mjs';
import {disputeFixture} from '../../test/hsm-r06-fixture.mjs';
import {commerceServer} from '../../src/http.mjs';
import {RequestAuth} from '../../src/security.mjs';
import {arbitrationRegistryABI,linkABIs} from '../../src/arbitration.mjs';
import {fixture} from './fixture.mjs';
import {orderABI} from '../native-pay.js';

const x=await disputeFixture(),{f,attempt,order,record,policy,ruling,claim,requested,caseId}=x,wf=fixture();
const temp=mkdtempSync(join(tmpdir(),'com4-browser-r06-'));
let api,browser,account=buyer,errors=[],broadcasts=[];
const server=createServer((req,res)=>{
 if(req.url.startsWith('/v1/'))return api.listeners('request')[0](req,res);
 const path=req.url==='/'?'index.html':req.url.slice(1);
 if(!['index.html','public.html','public.js','operations.html','operations.js','public.css','high_street_logo.png'].includes(path)){res.writeHead(404);res.end();return;}
 res.writeHead(200,{'Content-Type':path.endsWith('.js')?'text/javascript':path.endsWith('.css')?'text/css':path.endsWith('.png')?'image/png':'text/html','Content-Security-Policy':"default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' blob:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"});
 res.end(readFileSync(join(temp,'site',path)));
});
try{
 await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
 api=commerceServer(f.service,new RequestAuth(f.db,{origin,chainId:'420',now:f.now}),{origin,now:f.now,rateLimit:10000});
 const addr={router:address(201),policies:address(202),cases:address(203),rulings:address(204)},codeHash=keccak256('0x6000');
 const binding={serviceId:'420/service/arbitration/v1',chainId:'420',version:1,router:{address:addr.router,codeHash,verified:true},dependencies:Object.fromEntries(['policies','cases','rulings'].map(n=>[n,{address:addr[n],codeHash,verified:true}])),manifestHash:b32(211),interfaceHash:b32(212),dependencyRoot:b32(213)};
 const config={...wf.config,origin,apiUrl:origin+'/',arbitration:binding};
 f.source.intent=(method,args)=>({chainId:'420',target:config.contracts.OrderRegistry420.address,method,args,requiresWalletAuthorization:true,canonicalAuthority:false});
 const manifest=join(temp,'manifest.json');writeFileSync(manifest,JSON.stringify(config));
 execFileSync(process.execPath,['scripts/build.mjs'],{cwd:new URL('..',import.meta.url),env:{...process.env,COMMERCE_WEB_TEST_OUTPUT:join(temp,'site'),COMMERCE_WEB_MANIFEST:manifest,COMMERCE_WEB_MANIFEST_SHA256:createHash('sha256').update(readFileSync(manifest)).digest('hex')},stdio:'inherit'});
 browser=await chromium.launch({headless:true,...process.env.COMMERCE_CHROMIUM_PATH?{executablePath:process.env.COMMERCE_CHROMIUM_PATH,args:['--no-sandbox','--disable-dev-shm-usage']}:{}});const context=await browser.newContext({viewport:{width:1280,height:900}}),page=await context.newPage();
 page.on('pageerror',e=>errors.push(e.message));page.on('dialog',d=>d.accept());
 const registry=new Interface(arbitrationRegistryABI),abis=Object.fromEntries(Object.entries(linkABIs).map(([n,abi])=>[n,new Interface(abi)]));
 const actions=new Interface(['function disputeOrder(bytes32,bytes32)','function openCase(bytes32,address,bytes32,bytes32,bytes32,bytes32)','function submitEvidence(bytes32,bytes32)','function appeal(bytes32)','function finalizeRuling(bytes32)']);
 await page.exposeFunction('walletRequest',async call=>{
   const {method,params}=call,tx=params?.[0];
   if(['eth_accounts','eth_requestAccounts'].includes(method))return [account.address.toLowerCase()];
   if(method==='personal_sign')return account.signMessage(Buffer.from(params[0].slice(2),'hex'));
   if(method==='eth_getBlockByNumber')return {hash:f.source.blockHash,timestamp:'0x'+f.source.blockTimestamp.toString(16)};
   if(method==='eth_sendTransaction'){
     const parsed=actions.parseTransaction({data:tx.data});assert.ok(parsed);assert.equal(tx.from,account.address.toLowerCase());assert.equal(tx.value,'0x0');
     assert.equal(tx.to,parsed.name==='disputeOrder'?config.contracts.OrderRegistry420.address:parsed.name==='finalizeRuling'?addr.rulings:addr.cases);
     broadcasts.push(parsed.name);return b32(900+broadcasts.length);
   }
   if(method==='eth_call'){
     const to=tx.to.toLowerCase(),data=tx.data;
     if(to===config.registry.address&&data.startsWith(registry.getFunction('getService').selector))return registry.encodeFunctionResult('getService',[[addr.router,codeHash,b32(1),1,0,true]]);
     if(to===config.registry.address&&data.startsWith(registry.getFunction('getRegistrationProfile').selector))return registry.encodeFunctionResult('getRegistrationProfile',[[1,binding.manifestHash,binding.dependencyRoot,binding.interfaceHash]]);
     if(to===config.contracts.OrderRegistry420.address&&data.startsWith(orderABI.getFunction('getOrder').selector))return orderABI.encodeFunctionResult('getOrder',[[order.listingId,1,order.buyer,order.seller,1,order.paymentAsset,100,order.settlementAdapterId,order.paymentRef,b32(0),order.disputeHash,Number(order.status),1,2]]);
     const name=Object.keys(addr).find(n=>addr[n]===to),abi=abis[name];
     if(abi){
       let fn;try{fn=abi.parseTransaction({data})?.name;}catch{}
       const values={protocolVersion:[1],policies:[addr.policies],cases:[addr.cases],rulings:[addr.rulings],rulingRegistry:[addr.rulings],getPolicy:[[policy.resolver,policy.appealResolver,policy.evidenceWindow,policy.appealWindow,policy.maxAppeals,policy.active,policy.exists]],getCase:[[record.claimant,record.respondent,record.domainId,record.originComponentId,record.originObjectId,record.claimHash,record.requestedRemedyHash,record.resolver,record.appealResolver,record.evidenceWindow,record.appealWindow,record.openedAt,record.evidenceDeadline,record.appealDeadline,record.maxAppeals,record.round,record.state,record.exists]],getRuling:[[ruling.outcomeCode,ruling.rulingHash,ruling.remedyCommitment,ruling.panelCommitment,ruling.resolver,ruling.ruledAt,ruling.exists]]};
       if(fn&&values[fn])return abi.encodeFunctionResult(fn,values[fn]);
     }
     if(tx.from){let parsed;try{parsed=actions.parseTransaction({data});}catch{}if(parsed)return '0x';}
   }
   return wf.provider.request(call);
 });
 await page.addInitScript(({now})=>{Date.now=()=>now;const listeners={};window.ethereum={request:c=>window.walletRequest(c),on:(e,fn)=>listeners[e]=fn,removeListener:e=>delete listeners[e]};window.emitWallet=e=>listeners[e]?.();},{now:NOW});
 const clean=async()=>assert.equal(await page.locator('#error').isVisible(),false,await page.locator('#error').textContent());
 const refresh=async()=>{await page.locator('#refresh').click();await page.waitForFunction(()=>document.querySelector('#message').textContent.includes('Chain-backed order/payment status refreshed')||!document.querySelector('#error').hidden);await clean();};
 const connect=async()=>{await page.goto(origin+'/');await page.waitForFunction(()=>document.querySelector('#message').textContent==='Results loaded');await page.locator('#connect').click();await page.locator('#refresh').waitFor();await page.waitForFunction(()=>!document.querySelector('#refresh').disabled||!document.querySelector('#error').hidden);await clean();await refresh();};
 const clickBroadcast=async name=>{const count=broadcasts.length;await page.getByRole('button',{name,exact:true}).click();await page.getByText('Broadcast '+b32(901+count),{exact:false}).waitFor();await clean();assert.equal(broadcasts.length,count+1);};
 await connect();
 await page.getByLabel('Dispute evidence commitment',{exact:true}).fill(claim);
 await clickBroadcast('Prepare buyer dispute');assert.equal(broadcasts[0],'disputeOrder');assert.equal(order.status,'2');
 order.status='6';order.disputeHash=claim;x.advanceBlock();
 await connect(); // new browser page state retrieves durable attempt via signed buyer route
 await page.getByLabel('Requested remedy commitment').fill(requested);await clickBroadcast('Prepare independent Arbitration case');assert.equal(broadcasts.at(-1),'openCase');
 await page.getByLabel('Finalized Arbitration Case ID').fill(caseId);await page.getByRole('button',{name:'Verify and bind case'}).click();
 await page.getByRole('button',{name:'Submit Arbitration evidence'}).waitFor();await clean();
 await page.getByLabel('Evidence commitment',{exact:true}).fill(b32(725));await clickBroadcast('Submit Arbitration evidence');
 x.rule();await connect();await clickBroadcast('Prepare Arbitration appeal');assert.equal(broadcasts.at(-1),'appeal');
 record.round='1';record.state='1';record.evidenceDeadline=String(f.source.blockTimestamp+200);x.advanceBlock();
 x.rule();x.advanceBlock(101);await connect();await clickBroadcast('Finalize ruling after appeal window');assert.equal(broadcasts.at(-1),'finalizeRuling');
 record.state='3';x.advanceBlock();await connect();
 const count=broadcasts.length;await page.getByLabel('Ruling-approved refund amount (base units)').fill('40');await page.getByRole('button',{name:'Request separately governed refund remedy'}).click();
 await page.getByText('Governance approval required; no funds sent.',{exact:false}).waitFor();await clean();assert.equal(broadcasts.length,count);
 const req=f.db.get('SELECT * FROM refund_requests');assert.equal('0x'+req.request_id,x.commitment('40'));
 x.setAccounting('40','40');x.setProof({refundId:'0x'+req.request_id,paymentId:req.payment_id,settlementAsset:req.asset,recipient:req.recipient,amount:req.amount,reasonHash:req.reason_hash});
 await connect();await page.getByText('Funds returned',{exact:false}).waitFor();assert.equal(f.db.get('SELECT COUNT(*) AS n FROM refund_requests').n,1);
 assert.deepEqual((await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa','wcag22aa']).analyze()).violations,[]);
 await page.setViewportSize({width:320,height:740});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);
 await page.evaluate(()=>window.emitWallet('accountsChanged'));assert.equal(await page.locator('#attempts li').count(),0);assert.deepEqual(errors,[]);
 console.log('HSM-R06 Chromium buyer lifecycle, reconnect, evidence, appeal, finalization, separately governed remedy, verified delivery, responsive and account reset: PASS (local HTTP/SQLite, mocked RPC; no live settlement claim)');
}finally{await browser?.close();await new Promise(r=>server.close(r));f.close();rmSync(temp,{recursive:true,force:true});}
