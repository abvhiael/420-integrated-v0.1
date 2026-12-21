import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {readFile,writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {validateRuntimeConfig} from '../core/runtime-config.js';
const origin=process.env.GO10_ORIGIN||'https://bonggoggles.420integrated.org',out='../../qualification/go10-live';
const get=async path=>{const r=await fetch(origin+path,{cache:'no-store',redirect:'error',signal:AbortSignal.timeout(20000)});assert.equal(r.status,200,path);return r};
const online=process.env.GO10_ONLINE==='true';
const raw=await(await get('/runtime-config.json')).json(),cfg=validateRuntimeConfig(raw);
assert.equal(cfg.features.goProduction,online);
if(online){const ready=await(await get('/social-api/go-readiness')).json();assert.ok(ready.ready&&ready.workerReady&&ready.rulesVersion==='v1')}
const art=JSON.parse(await readFile(new URL('../core/go-art.json',import.meta.url),'utf8'));
for(const [name,pin] of Object.entries(art.assets)){const data=Buffer.from(await(await get('/'+art.root+'/'+name)).arrayBuffer());assert.equal(data.length,pin.bytes,name);assert.equal(createHash('sha256').update(data).digest('hex'),pin.sha256,name)}
const browser=await chromium.launch({headless:true});try{
 const page=await browser.newPage({viewport:{width:1366,height:850}});const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.goto(origin+'/games');await page.getByRole('link',{name:'Play Go',exact:true}).click();
 await page.locator('[data-go-start]').waitFor();await page.locator('[data-go-level]').selectOption('easy');await page.locator('[data-go-human]').selectOption('1');
 await page.locator('[data-go-start]').click();assert.equal(await page.locator('[data-go-point]').count(),361);
 await page.locator('[data-go-point="180"][data-legal="true"]').click({timeout:30000});
 await page.locator('[data-go-move]').filter({hasText:/^[2-9][0-9]*$/}).waitFor({timeout:30000});
 const before=Number(await page.locator('[data-go-move]').textContent());await page.reload();await page.locator('[data-go-move]').filter({hasText:new RegExp('^'+before+'$')}).waitFor({timeout:15000});
 assert.equal(errors.length,0);await page.screenshot({path:out+'/guest-go.png'});
 await writeFile(out+'/public.json',JSON.stringify({origin,online,assets:Object.keys(art.assets).length,guestActions:before,localRecovery:true,authenticatedProductionMatch:false},null,2));
 console.log('GO10 PUBLIC PASS assets='+Object.keys(art.assets).length+' guestActions='+before+' online='+online);
}finally{await browser.close()}
