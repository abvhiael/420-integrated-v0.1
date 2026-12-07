import assert from 'node:assert/strict';
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { chromium } from '../../../search/web/node_modules/playwright/index.mjs';

const root = new URL('../public/', import.meta.url);
let phase = 'ready';
let height = 100;
let requests = 0;
const assetTypes = {'/':'text/html','/app.js':'text/javascript','/styles.css':'text/css'};
const server = createServer(async (req,res) => {
  if (req.url === '/v1/overview') {
    requests++;
    const captured = height;
    const status = phase === 'outage' ? 503 : phase === 'throttled' ? 429 : 200;
    if (phase === 'overlap' && captured === 101) await new Promise(r=>setTimeout(r,350));
    res.writeHead(status,{'content-type':'application/json'});
    res.end(JSON.stringify(status!==200 ? {ready:false} : {
      ready:true,status:{stale:false,chainId:420,indexedHeight:captured,finalityMode:'head',freshUntil:new Date(Date.now()+60000).toISOString()},
      metrics:[{label:'Indexed height',value:String(captured),unit:'blocks',provenance:{source:'420Indexer',indexedHeadHash:'hash'},
        methodology:{id:'indexed-height',version:'v1'},window:{kind:'point'}}]
    }));
    return;
  }
  if (!(req.url in assetTypes)) {res.writeHead(404).end();return;}
  try {
    const file = req.url === '/' ? 'index.html' : req.url.slice(1);
    res.writeHead(200,{'content-type':assetTypes[req.url]}).end(await readFile(new URL(file,root)));
  } catch { res.end(); }
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const bin=process.env.ANALYTICS_CHROMIUM_EXECUTABLE;
let browser;
try {
  browser=await chromium.launch(bin?{executablePath:bin,args:['--no-zygote','--single-process']}:{});
  const page=await browser.newPage();
  const failures=[];
  page.on('pageerror',err=>failures.push(err.message));
  await page.goto(`http://127.0.0.1:${server.address().port}`);
  const rendered=height=>page.locator('#metricGrid').getByText(`${height} blocks`,{exact:true});
  await rendered(100).waitFor();
  assert.equal(await page.locator('#finalizedHeight').textContent(),'—');
  phase='overlap';
  height=101;
  const sent=page.waitForRequest(r=>r.url().endsWith('/v1/overview'));
  await page.locator('#refresh').click();
  await sent;
  while(requests<2) await new Promise(r=>setTimeout(r,5));
  height=102;
  await page.locator('#refresh').evaluate(button=>{for(let i=0;i<24;i++)button.click();});
  await rendered(102).waitFor();
  await page.waitForTimeout(450);
  assert.equal(await rendered(101).count(),0);
  for (const failure of ['outage','throttled']) {
    phase=failure;
    await page.locator('#refresh').click();
    await page.getByText('projection unavailable',{exact:true}).waitFor();
    assert.equal(await page.locator('#metricGrid .card').count(),0);
    assert.equal(await page.locator('#indexedHeight').textContent(),'—');
    phase='ready';
    height++;
    await page.locator('#refresh').click();
    await rendered(height).waitFor();
  }
  assert.deepEqual(failures,[]);
  assert.ok(requests>=30);
  console.log('Chromium network overview passed overlap, 503 outage, 429 throttling, and recovery');
} finally {
  await browser?.close();
  await new Promise(r=>server.close(r));
}
