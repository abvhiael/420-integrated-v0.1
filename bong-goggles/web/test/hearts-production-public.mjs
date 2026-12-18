import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {writeFile} from 'node:fs/promises';
import {createHash} from 'node:crypto';
import {HR_ART,HR_NAMES,HR_PREFIX} from '../core/hearts-art.js';
import {validateRuntimeConfig,HEARTS_RELEASE_EVIDENCE} from '../core/runtime-config.js';
const origin='https://bonggoggles.420integrated.org',out='../../qualification/hr10-live';
const get=async path=>{const r=await fetch(origin+path,{cache:'no-store',redirect:'error',signal:AbortSignal.timeout(20000)});assert.equal(r.status,200,path);return r};
let cfg;
for(let i=0;i<18;i++){try{cfg=await (await get('/runtime-config.json?hr10='+process.env.GITHUB_SHA)).json();if(cfg.heartsReleaseAuthorization===HEARTS_RELEASE_EVIDENCE&&cfg.features.heartsProduction===true)break;}catch{}await new Promise(r=>setTimeout(r,10000));}
assert.equal(validateRuntimeConfig(cfg).features.heartsProduction,true);
assert.equal((await (await get('/social-api/healthz')).json()).ready,true);
const assets=[];for(const name of HR_NAMES){const data=Buffer.from(await(await get(HR_PREFIX+name)).arrayBuffer());assert.equal(data.length,HR_ART[name].bytes,name);assert.equal(createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),HR_ART[name].blob,name);assets.push(name);}
// Poll DOM attributes through Playwright locators from Node, not page evaluation.
async function waitForRevision(frame,previous){
 const deadline=Date.now()+15000;
 while(Date.now()<deadline){
  const remaining=deadline-Date.now();
  const current=await frame.getAttribute('data-revision',{timeout:Math.max(1,remaining)});
  if(current!==null&&current!==previous)return;
  await new Promise(resolve=>setTimeout(resolve,100));
 }
 throw Error('Local Hearts revision did not advance within 15 seconds');
}
const browser=await chromium.launch({headless:true});try{
 const ctx=await browser.newContext({viewport:{width:1366,height:768}});const page=await ctx.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.goto(origin+'/games');await page.getByRole('link',{name:'Play Hearts',exact:true}).waitFor();await page.getByRole('link',{name:'Play Hearts',exact:true}).click();await page.getByRole('button',{name:'Start local match'}).waitFor();
 await page.getByLabel('Target score',{exact:true}).selectOption('50');for(let i=1;i<4;i++)await page.getByLabel('Seat '+(i+1),{exact:true}).selectOption(['easy','medium','hard'][i-1]);await page.getByRole('button',{name:'Start local match'}).click();
 const frame=page.locator('.hr-local-game');await frame.waitFor();const start=Number(await frame.getAttribute('data-revision'));
 for(let j=0;j<24;j++){const phase=await frame.getAttribute('data-phase'),revision=await frame.getAttribute('data-revision'),turn=Number(await frame.getAttribute('data-turn'));if(phase==='finished')break;if(phase==='between-rounds')await page.getByRole('button',{name:'Next round',exact:true}).click();else if(turn===0){if(phase==='pass'){for(let k=0;k<3;k++)await page.locator('.hr-hand [data-card]').nth(k).click();await page.getByRole('button',{name:'Pass selected cards'}).click();}else await page.locator('.hr-hand button:not([disabled])').first().click();}await waitForRevision(frame,revision);}
 const final=Number(await frame.getAttribute('data-revision'));assert.ok(final>start+3);assert.equal(errors.length,0);await page.screenshot({path:out+'/guest-hearts.png'});await writeFile(out+'/public.json',JSON.stringify({origin,production:true,workerReady:true,assets:assets.length,guestActions:final-start},null,2));console.log('HR10 PUBLIC PASS artwork='+assets.length+' wallet-free actions='+(final-start));await ctx.close();
}finally{await browser.close();}
