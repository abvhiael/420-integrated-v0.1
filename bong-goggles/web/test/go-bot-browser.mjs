import assert from 'node:assert/strict';
import {chromium} from 'playwright';
const base=process.env.GO4_BASE;
if(!base)throw Error('GO4_BASE must point to the candidate build');
const browser=await chromium.launch();
try{
 for(const level of ['easy','medium','hard'])for(const human of ['1','2']){
  const page=await browser.newPage();const errors=[];const workers=[];
  page.on('pageerror',e=>errors.push(String(e)));page.on('worker',w=>workers.push(w.url()));
  await page.goto(new URL('/games/go/table?practice=1',base).href);
  await page.locator('[data-go-level]').selectOption(level);
  await page.locator('[data-go-human]').selectOption(human);
  await page.evaluate(()=>{window.go4Gaps=[];let last=performance.now();window.go4Timer=setInterval(()=>{const now=performance.now();window.go4Gaps.push(now-last);last=now},20)});
  const start=Date.now();await page.locator('[data-go-start]').click();
  if(human==='2'){await page.waitForFunction(()=>Number(document.querySelector('[data-go-move]').textContent)===1,{},{timeout:10000});assert.ok(Date.now()-start>=1400,'computer first move pacing')}
  await page.locator('[data-go-point][data-legal="true"]').first().waitFor();
  const before=Number(await page.locator('[data-go-move]').textContent());const placed=Date.now();
  await page.locator('[data-go-point][data-legal="true"]').first().click();
  await page.waitForFunction(n=>Number(document.querySelector('[data-go-move]').textContent)===n+2,before,{timeout:10000});
  assert.ok(Date.now()-placed>=1400,'reply pacing');
  assert.ok(workers.some(u=>u.includes('go-bot-worker.js')),'dedicated worker missing');
  const maxGap=await page.evaluate(()=>{clearInterval(window.go4Timer);return Math.max(...window.go4Gaps)});
  assert.ok(maxGap<200,'main-thread timer gap '+maxGap);assert.deepEqual(errors,[]);
  console.log(JSON.stringify({level,human,replyMs:Date.now()-placed,maxGap}));
  await page.close();
 }
}finally{await browser.close()}
