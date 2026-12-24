'use strict';
const {chromium,firefox,webkit}=require('playwright');
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const origin=process.env.R12_ORIGIN,out=process.env.COMP_R12_OUT;
const roles=[['author','Author','R12_AUTHOR','#editor-fields'],['review','Reviewer','R12_REVIEW','#fields'],['operator','Operator','R12_OPERATOR','#halt'],['auditor','Auditor','R12_AUDITOR','#fields']];
const results=[];
(async()=>{for(const [name,engine] of Object.entries({chromium,firefox,webkit})){const browser=await engine.launch({headless:true});try{
 for(const width of [320,375,768,1280]){
  for(const [route,cookie,key,ready] of [['public','','',null],...roles]){
   const context=await browser.newContext({viewport:{width,height:820},ignoreHTTPSErrors:true,reducedMotion:'reduce'});
   try{
    if(cookie)await context.addCookies([{name:'__Host-420Compliance'+cookie,value:process.env[key],url:origin,secure:true,httpOnly:true,sameSite:'Strict'}]);
    const page=await context.newPage(),violations=[];page.on('console',m=>{if(/Content Security Policy|violates the following Content Security Policy|Refused to apply inline style/i.test(m.text()))violations.push(m.text())});
    const response=await page.goto(origin+(route==='public'?'/browser.html':'/private/'+route),{waitUntil:'domcontentloaded'});assert.equal(response.status(),200,route);
    if(ready)await page.locator(ready).waitFor();if(ready)await page.waitForFunction(sel=>!document.querySelector(sel).disabled,ready);
    else await page.waitForFunction(()=>document.querySelector('#guidance-status').textContent.includes('Current reviewed transport information'));
    assert.equal(await page.locator('main').count(),1);assert.equal(await page.locator('h1').count(),1);
    const aria=await page.locator('body').ariaSnapshot();assert.match(aria,/heading .*level=1/);assert.match(aria,/main/);
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth+1),false,route+' overflow '+width);
    await page.keyboard.press('Tab');assert.equal(await page.evaluate(()=>document.activeElement!==document.body),true);
    assert.equal(await page.evaluate(()=>Array.from(document.querySelectorAll('input,textarea,select')).every(x=>x.labels&&x.labels.length>0)),true,route+' label');
    if(cookie){assert.match(response.headers()['cache-control'],/no-store/);assert.match(response.headers()['content-security-policy'],/frame-ancestors 'none'/)}
    assert.deepEqual(violations,[]);
    if(width===1280&&route==='author'){await page.locator('#draft-id').fill('draft1');await page.locator('#load').click();await page.waitForFunction(()=>document.querySelector('#revision').textContent.includes('Revision 1'));assert.match(await page.locator('#source-text').innerText(),/fixture citation/)}
    if(width===1280&&route==='review'){await page.locator('[name=draft_id]').fill('draft1');await page.locator('#inspect').click();await page.waitForFunction(()=>document.querySelector('#draft').textContent.includes('draft1'))}
    if(width===1280&&route==='auditor'){await page.locator('#source').fill('source-a');await page.locator('#evidence').fill('evidence-a');await page.getByRole('button',{name:'Inspect redacted evidence'}).click();await page.waitForFunction(()=>!document.querySelector('#download').disabled);assert.match(await page.locator('#status').innerText(),/digest verified/)}
    results.push({browser:name,width,route,result:'PASS'});
   }finally{await context.close()}
  }
 }
 const anon=await browser.newContext({ignoreHTTPSErrors:true});try{for(const [route] of roles){const res=await anon.request.get(origin+'/private/'+route);assert.equal(res.status(),401,route+' anonymous')}await anon.addCookies([{name:'__Host-420ComplianceReviewer',value:process.env.R12_AUTHOR,url:origin,secure:true,httpOnly:true,sameSite:'Strict'}]);assert.equal((await anon.request.get(origin+'/private/review')).status(),401);assert.equal((await anon.request.get(origin+'/auditorweb/workspace.html')).status(),404)}finally{await anon.close()}
 }finally{await browser.close()}}
 assert.equal(results.length,60);fs.writeFileSync(path.join(out,'browser-matrix.json'),JSON.stringify(results,null,2));console.log('COMP_R12_BROWSER_MATRIX_PASS 60/60')
})().catch(e=>{console.error(e);process.exitCode=1});
