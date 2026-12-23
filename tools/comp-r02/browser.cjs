'use strict';
// Standalone C06.8 replacement: actual Chromium semantics, no external issuer.
const {chromium}=require('playwright');
const {pathToFileURL}=require('node:url');
const path=require('node:path');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const pages=[
 ['compliance/web/index.html','public'],['compliance/web/browser.html','public'],['compliance/web/scenarios.html','public'],
 ['services/complianceauth/authorweb/workspace.html','author'],
 ['services/complianceauth/reviewerweb/console.html','reviewer'],
 ['services/complianceauth/operatorweb/dashboard.html','operator']
];
(async()=>{
 const browser=await chromium.launch({headless:true,args:['--no-sandbox']});
 const rows=[];
 try{
 for(const [file,role] of pages){
  for(const width of [320,375,768,1280]){
   const context=await browser.newContext({viewport:{width,height:820},reducedMotion:'reduce'});
   try{
    const page=await context.newPage();
    await page.goto(pathToFileURL(path.resolve(file)).href,{waitUntil:'domcontentloaded'});
    const snap=await page.locator('body').ariaSnapshot();
    assert.match(snap,/heading .*level=1/,file+' heading');
    assert.match(snap,/main/,file+' landmark');
    assert.ok(await page.locator('html[lang]').count(),file+' language');
    assert.ok(await page.locator('meta[name=viewport]').count(),file+' viewport');
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth+1),false,file+' overflow '+width);
    await page.keyboard.press('Tab');
    const focus=await page.evaluate(()=>({tag:document.activeElement?.tagName,name:(document.activeElement?.getAttribute('aria-label')||document.activeElement?.textContent||'').trim()}));
    assert.ok(['A','BUTTON','INPUT','SELECT','TEXTAREA'].includes(focus.tag)&&focus.name,file+' keyboard focus');
    if(role!=='public'){
     assert.ok(await page.locator('a[href="#main"]').count(),file+' skip link');
     assert.ok(await page.locator('[role="status"],[role="alert"],[aria-live]').count(),file+' live feedback');
     assert.match(snap,/button/,file+' accessible controls');
     if(role==='author'||role==='reviewer')assert.ok(await page.locator('fieldset:disabled').count(),file+' private controls unlocked');
     if(role==='operator')assert.ok(await page.locator('#halt:disabled').count(),file+' unauthenticated halt enabled');
     await page.waitForTimeout(100);
     if(role==='author'||role==='reviewer')assert.ok(await page.locator('fieldset:disabled').count(),file+' private controls unlocked after load');
     if(role==='operator')assert.ok(await page.locator('#halt:disabled').count(),file+' halt enabled after load');
    }
    rows.push({file,role,width,heading:true,landmark:true,keyboard:true,horizontal_overflow:false,private_denial:role==='public'?'not_applicable':true});
   }finally{await context.close()}
  }
 }
 assert.equal(rows.length,24);
 fs.writeFileSync(process.env.COMP_R02_OUT+'/C06-8-browser-result.json',JSON.stringify({step:'C06.8',qualification_level:1,evidence_type:'CURRENT_CANDIDATE_BROWSER_REPLACEMENT',implementation_sha:process.env.EXPECTED_SHA,run_id:process.env.GITHUB_RUN_ID,browser:'Chromium',browser_version:browser.version(),result:'PASS',cases:rows,manual_screen_reader:'NOT_RUN',live_consumer_and_external_issuer:'NOT_CERTIFIED'},null,2)+'\n');
 console.log('C06.8 24 standalone Chromium cases PASS; manual screen reader and deployed issuer remain distinct.');
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
