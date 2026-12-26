import {randomBytes,createHash} from 'node:crypto';
import {readFileSync} from 'node:fs';
import {execFileSync} from 'node:child_process';
import {Readable} from 'node:stream';
import {pipeline} from 'node:stream/promises';
import {proxy} from '../functions/v1/[[path]].js';
import {installDeploymentBoundary} from '../../src/deployment.mjs';
import assert from 'node:assert/strict';
import AxeBuilder from '@axe-core/playwright';

// Real loopback HTTP hop through the same Pages function and backend ingress
// boundary used in deployment. The browser cannot see the proxy credential.
export async function startProxy(api,projection,origin){
 const token=randomBytes(32).toString('hex');
 installDeploymentBoundary(api,projection,token);
 await new Promise(r=>api.listen(0,'127.0.0.1',r));
 const backend='http://127.0.0.1:'+api.address().port;
 const env={COMMERCE_DEPLOYMENT_ENV:'local',COMMERCE_PUBLIC_ORIGIN:origin,COMMERCE_BACKEND_ORIGIN:backend,COMMERCE_PROXY_TOKEN:token};
 assert.equal((await fetch(backend+'/v1/health')).status,403);
 let requests=0;
 const serve=async(req,res)=>{
   try{
     requests++;
     const init={method:req.method,headers:req.headers};
     if(!['GET','HEAD'].includes(req.method)){init.body=Readable.toWeb(req);init.duplex='half';}
     const response=await proxy(new Request(origin+req.url,init),env);
     res.writeHead(response.status,Object.fromEntries(response.headers));
     if(response.body)await pipeline(Readable.fromWeb(response.body),res);else res.end();
   }catch{if(!res.headersSent){res.writeHead(502);res.end();}else res.destroy();}
 };
 return {serve,requests:()=>requests,close:async()=>new Promise(r=>{api.close(r);api.closeAllConnections();})};
}
export function buildApproved(manifest,origin){
 const env={...process.env,COMMERCE_DEPLOYMENT_ENV:'local',COMMERCE_EXPECTED_CHAIN_ID:'420',COMMERCE_PUBLIC_ORIGIN:origin,COMMERCE_WEB_MANIFEST:manifest,COMMERCE_WEB_MANIFEST_SHA256:createHash('sha256').update(readFileSync(manifest)).digest('hex')};
 execFileSync(process.execPath,['../deploy/validate-web-manifest.mjs'],{cwd:new URL('..',import.meta.url),env,stdio:'inherit'});
 return env;
}
export async function responsive(page,description){
 for(const [width,height] of [[1280,900],[768,1024],[320,740]]){
  await page.setViewportSize({width,height});
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true,description+' horizontal overflow at '+width);
  const scan=await new AxeBuilder({page}).withTags(['wcag2a','wcag2aa','wcag21aa','wcag22aa']).analyze();
  assert.deepEqual(scan.violations,[],description+' accessibility at '+width);
  console.log('PASS HSM-R15 '+description+' responsive and WCAG axe '+width+'x'+height);
 }
}
