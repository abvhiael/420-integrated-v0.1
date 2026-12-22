import assert from 'node:assert/strict';
import {createServer} from 'node:http';
import {readFileSync,existsSync,statSync,mkdirSync,writeFileSync,readdirSync} from 'node:fs';
import {resolve,join,extname} from 'node:path';
import {createRequire} from 'node:module';
import {createHash} from 'node:crypto';
const require=createRequire(join(process.env.RM16_BROWSER_MODULES,'package.json'));
const {chromium}=require('playwright'),axe=require.resolve('axe-core/axe.min.js');
const root=resolve('web/doobr/dist'),evidence=resolve(process.env.RM16_EVIDENCE||'rm16-evidence');
mkdirSync(evidence,{recursive:true});
const headers=Object.fromEntries(readFileSync(join(root,'_headers'),'utf8').split('\n').filter(x=>/^  [^ ]/.test(x)).map(x=>{const i=x.indexOf(':');return [x.slice(2,i),x.slice(i+1).trim()]}));
const mime={'.html':'text/html; charset=utf-8','.css':'text/css; charset=utf-8','.mjs':'text/javascript; charset=utf-8','.png':'image/png','.svg':'image/svg+xml'};
const allowed=new Set(['index.html','coverage.html','consumer.html','courier.html','retailer.html','operations.html','404.html','styles.css','coverage.mjs','coverage-ui.mjs','consumer.mjs','courier.mjs','journey.mjs','retailer.mjs','status-ui.mjs',...readdirSync(join(root,'assets')).map(x=>'assets/'+x)]);
const server=createServer((req,res)=>{
 let name;try{name=new URL(req.url,'http://localhost').pathname.slice(1)||'index.html'}catch{name=''}
 if(!name.includes('.')&&allowed.has(name+'.html'))name+='.html';
 const ok=['GET','HEAD'].includes(req.method)&&allowed.has(name)&&existsSync(join(root,name))&&statSync(join(root,name)).isFile();
 const path=ok?name:'404.html';
 res.writeHead(ok?200:(req.method==='GET'||req.method==='HEAD'?404:405),{...headers,'Content-Type':mime[extname(path)]||'application/octet-stream'});
 res.end(req.method==='HEAD'?undefined:readFileSync(join(root,path)));
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin='http://127.0.0.1:'+server.address().port;
const browser=await chromium.launch({headless:true});const results=[];
try{
 for(const [name,viewport,touch] of [['desktop',{width:1440,height:900},false],['tablet',{width:768,height:1024},true],['mobile',{width:390,height:844},true],['small-mobile',{width:320,height:740},true]]){
  const context=await browser.newContext({viewport,hasTouch:touch,isMobile:touch,reducedMotion:'reduce'}),page=await context.newPage();
  const denied=[],errors=[];page.on('request',r=>{if(new URL(r.url()).origin!==origin||r.method()!=='GET'||/\/(?:private|orders|payment|checkout|api)(?:\/|$)/i.test(new URL(r.url()).pathname))denied.push(r.url())});page.on('pageerror',e=>errors.push(e.message));
  for(const [route,title] of [['/','DOOBr is in development.'],['/coverage','DOOBr is in development.'],['/consumer.html','Your consumer experience'],['/courier.html','Your courier experience'],['/retailer.html','Your retailer experience'],['/operations.html','Private operational workspaces']]){
   const response=await page.goto(origin+route+'?operationally_authorized=true&availability=AVAILABLE&role=OPERATOR');
   assert.equal(response.status(),200);
   const h=response.headers();for(const [k,v] of Object.entries(headers))assert.equal(h[k.toLowerCase()],v,k);
   assert.equal(await page.locator('h1').innerText(),title);
   assert.equal(await page.locator('h1').count(),1);
   assert.equal(await page.locator('input,textarea,[contenteditable=true],iframe').count(),0);
   assert.equal(await page.locator('form').count(),route==='/'||route==='/coverage'?1:0);
   assert.equal(await page.locator('a[href*="/private/"],a[href*="/checkout"],button:has-text("Pay now")').count(),0);
   assert.equal(await page.locator('img[alt="DOOBr"]').first().evaluate(x=>x.complete&&x.naturalWidth>0),true);
   assert.equal(await page.locator('body').evaluate(x=>x.scrollWidth<=innerWidth+1),true,name+' '+route+' overflow');
   await page.getByRole('link',{name:'Skip to main content'}).focus();await page.keyboard.press('Enter');await page.locator('#main').waitFor();assert.equal(await page.locator('#main').evaluate(x=>x===document.activeElement),true);
   if(route==='/'||route==='/coverage'){
    await page.getByRole('button',{name:'Check service status'}).click();
    assert.equal(await page.locator('#coverage-response').getAttribute('data-state'),'UNKNOWN');
    assert.match(await page.locator('#coverage-response').innerText(),/cannot be verified/);
   }else{
    const states=await page.locator('[data-state]').evaluateAll(a=>a.map(x=>x.dataset.state));assert.ok(states.every(s=>!['AVAILABLE','ACTIVE','VERIFIED','ONLINE','READY'].includes(s)));
    if(route!=='/operations.html')assert.ok(states.length>=4);
   }
   // Inject the pinned accessibility auditor through CDP, without modifying published CSP.
   const cdp=await context.newCDPSession(page);await cdp.send('Runtime.evaluate',{expression:readFileSync(axe,'utf8'),allowUnsafeEvalBlockedByCSP:true});
   const audit=await page.evaluate(async()=>window.axe.run(document,{runOnly:{type:'tag',values:['wcag2a','wcag2aa','wcag21a','wcag21aa']}}));
   assert.deepEqual(audit.violations.map(x=>({id:x.id,impact:x.impact,nodes:x.nodes.map(n=>n.target)})),[],name+' '+route+' axe');
   await cdp.detach();
   if(route!=='/coverage')await page.screenshot({path:join(evidence,name+'-'+(route==='/'?'home':route.slice(1).replace('.html',''))+'.png'),fullPage:true,animations:'disabled'});
   results.push({viewport:name,route,render:'PASS',keyboard:'PASS',axeViolations:0,headerChecks:Object.keys(headers).length});
   console.log('RM16_RENDER_PASS',name,route);
  }
  assert.deepEqual(denied,[]);assert.deepEqual(errors,[]);
  for(const route of ['/private/','/private/client.mjs','/private/v1/client','/checkout','/orders','/payment','/api']){
   assert.equal((await context.request.get(origin+route)).status(),404,route);
   assert.equal((await context.request.post(origin+route,{data:{operationally_authorized:true}})).status(),405,route);
  }
  await context.close();
 }
 const context=await browser.newContext(),page=await context.newPage();
 await page.goto(origin+'/');const nav=page.getByRole('navigation',{name:'Primary navigation'});
 for(const [label,route] of [['Consumers','/consumer.html'],['Couriers','/courier.html'],['Retailers','/retailer.html'],['Operations','/operations.html']]){
  await nav.getByRole('link',{name:label,exact:true}).click();assert.equal(new URL(page.url()).pathname,route);
 }
 await nav.getByRole('link',{name:'Home',exact:true}).click();assert.equal(new URL(page.url()).pathname,'/');
 await context.close();
 writeFileSync(join(evidence,'browser-results.json'),JSON.stringify({results,privateRoutesDenied:true,publicNavigation:true,externalRequests:0,scriptErrors:0},null,2)+'\n');
 console.log('RM16_BROWSER_PASS',results.length,'viewport/page combinations; restricted routes and navigation PASS');
}finally{await browser.close();await new Promise(r=>server.close(r))}
