import assert from 'node:assert/strict';
import {pathToFileURL} from 'node:url';
import {resolve} from 'node:path';
import {writeFile} from 'node:fs/promises';
import {execFile} from 'node:child_process';
import {promisify} from 'node:util';
const exec=promisify(execFile), engines=await import(pathToFileURL(process.env.TB08_PLAYWRIGHT)), name=process.env.TB09_BROWSER;
const browser=await engines[name].launch({headless:false,...(name==='chromium'?{args:['--force-renderer-accessibility']}: {})});
const base=process.env.TB08_BASE,online=base+'/games/tarabish/online/?match='+process.env.TB08_MATCH,local=base+'/games/tarabish/play/',evidence=process.env.TB08_EVIDENCE;
const sizes=[['desktop',1440,960],['tablet',768,1024],['phone',390,844],['narrow',320,700]];
try{
 const ctx=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:1440,height:960},reducedMotion:'reduce'});
 await ctx.addCookies([{name:process.env.TB08_COOKIE_NAME,value:process.env.TB08_COOKIE_A,url:base,secure:true,httpOnly:true}]);
 const page=await ctx.newPage();page.setDefaultTimeout(20000);const errors=[];page.on('pageerror',e=>errors.push(e.message));
 async function fullscreen(mode,control){
  assert.equal(await control.getAttribute('aria-pressed'),'false');
  if(await page.evaluate(()=>document.fullscreenEnabled)){
   await control.focus();await page.keyboard.press('Enter');await page.waitForFunction(()=>!!document.fullscreenElement);
   await page.waitForFunction(el=>el.getAttribute('aria-pressed')==='true',await control.elementHandle());
   await control.click();await page.waitForFunction(()=>!document.fullscreenElement);
   await page.waitForFunction(el=>el.getAttribute('aria-pressed')==='false',await control.elementHandle());
   console.log('TB09 FULLSCREEN PASS '+name+' '+mode+' native enter/exit and pressed state');
  }else{
   await control.click();await page.getByRole('status').filter({hasText:/Fullscreen (is )?unavailable/}).first().waitFor();
   assert.equal(await control.getAttribute('aria-pressed'),'false');
   console.log('TB09 FULLSCREEN FALLBACK PASS '+name+' '+mode);
  }
 }
 async function capture(mode){for(const [size,width,height] of sizes){await page.setViewportSize({width,height});await page.screenshot({path:resolve(evidence,name+'-'+mode+'-'+size+'.png'),fullPage:true});console.log('TB09 EVIDENCE RECAPTURE '+name+' '+mode+' '+size)}await page.setViewportSize({width:1440,height:960})}
 async function platform(mode,expected){if(name!=='chromium')return;
  const {stdout}=await exec('/usr/bin/python3',[resolve(import.meta.dirname,'tb09-atspi.py'),...expected],{timeout:50000});
  await writeFile(resolve(evidence,name+'-'+mode+'-atspi.json'),stdout);
  const tree=JSON.parse(stdout);assert(expected.every(x=>tree.matches.some(m=>m.name===x)));
  console.log('TB09 AT-SPI PASS '+mode);
 }
 await page.goto(local);await page.getByRole('heading',{name:'Take your seat'}).waitFor();
 await fullscreen('local',page.getByRole('button',{name:'Fullscreen',exact:true}));
 const localTree=await page.locator('main').ariaSnapshot();assert.match(localTree,/heading "Take your seat"/);assert.match(localTree,/button "Start match"/);
 await writeFile(resolve(evidence,name+'-local-aria.txt'),localTree);
 await platform('local',['Take your seat','Start match','Rules']);
 await page.getByRole('button',{name:'Start match',exact:true}).click();await page.locator('#game').waitFor({state:'visible'});await capture('local');
 await page.goto(online);await page.getByRole('heading',{name:'Scorecard'}).waitFor();
 await fullscreen('online',page.getByRole('button',{name:'Full screen',exact:true}));
 await page.getByRole('textbox',{name:'Room message'}).waitFor();
 const onlineTree=await page.locator('main').ariaSnapshot();assert.match(onlineTree,/table "Partnership scores"/);assert.match(onlineTree,/textbox "Room message"/);assert.match(onlineTree,/button "Call /);
 await writeFile(resolve(evidence,name+'-online-aria.txt'),onlineTree);
 await platform('online',['Scorecard','Partnership scores','Room message']);await capture('online');
 assert.deepEqual(errors,[]);console.log('TB09 ASSISTIVE PASS '+name+' semantic tree, fullscreen or explicit fallback, no runtime errors');
}finally{await browser.close()}
