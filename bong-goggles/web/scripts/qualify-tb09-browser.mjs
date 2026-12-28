import assert from 'node:assert/strict';
import {pathToFileURL} from 'node:url';
import {resolve} from 'node:path';
const engines=await import(pathToFileURL(process.env.TB08_PLAYWRIGHT));
const name=process.env.TB09_BROWSER;
assert(['chromium','firefox','webkit'].includes(name));
const browser=await engines[name].launch({headless:true});
const base=process.env.TB08_BASE,online=base+'/games/tarabish/online/?match='+process.env.TB08_MATCH,local=base+'/games/tarabish/play/';
const sizes=[['desktop',1440,960],['tablet',768,1024],['phone',390,844],['narrow',320,700]];
try{
 const ctx=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:1440,height:960},reducedMotion:'reduce'});
 await ctx.addCookies([{name:process.env.TB08_COOKIE_NAME,value:process.env.TB08_COOKIE_A,url:base,secure:true,httpOnly:true}]);
 const page=await ctx.newPage();page.setDefaultTimeout(25000);const errors=[];page.on('pageerror',e=>errors.push(e.message));
 async function layout(mode){for(const [size,width,height] of sizes){
  await page.setViewportSize({width,height});
  assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+2),mode+' overflow '+size);
  await page.screenshot({path:resolve(process.env.TB08_EVIDENCE,name+'-'+mode+'-'+size+'.png'),fullPage:true});
  console.log('TB09 LAYOUT PASS '+name+' '+mode+' '+size);
 }}
 await page.goto(local);await page.getByRole('heading',{name:'Take your seat'}).waitFor();
 const rules=page.getByRole('button',{name:'Rules',exact:true});await rules.focus();await page.keyboard.press('Enter');await page.getByRole('dialog').waitFor();
 await page.keyboard.press('Escape');await page.getByRole('dialog').waitFor({state:'hidden'});assert(await rules.evaluate(x=>x===document.activeElement),'Rules focus returned');
 await page.getByRole('button',{name:'Start match',exact:true}).focus();await page.keyboard.press('Enter');await page.locator('#game').waitFor({state:'visible'});await layout('local');
 await page.goto(online);await page.getByRole('heading',{name:'Scorecard'}).waitFor();
 const scores=page.getByRole('table',{name:'Partnership scores'});assert.equal(await scores.getByRole('columnheader').count(),3);
 assert.equal(await scores.getByRole('rowheader').count(),4);
 assert(await page.locator('.tb-card').count()>0);
 for(const card of await page.locator('.tb-card').all())assert.match(await card.getAttribute('aria-label'),/^(Ace|King|Queen|Jack|[6-9]|10) of (spades|hearts|diamonds|clubs)$/);
 await layout('online');
 const skip=page.getByRole('link',{name:'Skip to table'});await skip.focus();await page.keyboard.press('Enter');assert.equal(await page.evaluate(()=>document.activeElement.id),'tb-online-content');
 const call=page.getByRole('button',{name:/^Call /}).first();await call.focus();assert(await call.evaluate(x=>x===document.activeElement&&x.getBoundingClientRect().height>=44));await page.keyboard.press('Enter');
 await page.getByText(/Trump: (spades|hearts|clubs|diamonds)/).waitFor();
 const chat=page.getByRole('textbox',{name:'Room message'});await chat.focus();await chat.fill('Keyboard draft');await page.waitForTimeout(3000);assert.equal(await chat.inputValue(),'Keyboard draft');
 assert(await chat.evaluate(x=>x===document.activeElement),'chat focus persists through polling');
 assert.deepEqual(errors,[]);
 console.log('TB09 BROWSER PASS '+name+' local/online responsive, keyboard, semantic scorecard/card names and polling focus');
}finally{await browser.close()}
