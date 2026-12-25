import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const base=process.env.FH06_BASE,cookies=process.env.FH06_COOKIES.split(','),name=process.env.FH06_COOKIE_NAME,out=resolve(process.env.FH06_EVIDENCE);
await mkdir(out,{recursive:true});const browser=await chromium.launch(),pages=[],errors=[];
const path='/core/five-hundred-online.html',action=(p,a)=>p.locator('button[data-action="'+a+'"]'),idOf=(p,k)=>new URL(p.url()).searchParams.get(k);
async function wait(p,fn,arg){await p.waitForFunction(fn,arg,{timeout:30000});}
try{
 for(let i=0;i<2;i++){const ctx=await browser.newContext({ignoreHTTPSErrors:true,viewport:i===0?{width:1440,height:900}:{width:390,height:844}});await ctx.addCookies([{name,value:cookies[i],url:base,secure:true,httpOnly:true}]);const p=await ctx.newPage();p.on('pageerror',e=>errors.push(e.message));pages.push(p);}
 const [a,b]=pages;
 await a.goto(base+path);await action(a,'create').click();await a.waitForURL('**?room=*');const room=idOf(a,'room');
 await b.goto(base+path+'?room='+room);await b.locator('[data-action="join"][data-seat="2"]').click();
 await wait(b,()=>document.querySelector('[data-room-seat="2"]')?.textContent.includes('You'));
 for(const i of [1,3]){const changed=a.waitForResponse(r=>r.url().endsWith('/v1/classic-rooms/'+room+'/change')&&r.request().method()==='POST');await a.locator('[data-action="bot"][data-seat="'+i+'"]').click();const response=await changed;assert.equal(response.status(),200,await response.text());await wait(a,i=>document.querySelector('[data-room-seat="'+i+'"]')?.textContent.includes('bot'),i);}
 await wait(a,()=>document.querySelector('[data-room-seat="2"]')?.textContent.includes('human'));console.log('FH06 LOBBY SYNC PASS');
 const message='<script>window.fh06XSS=true</script> & chat';await a.getByRole('textbox',{name:'Room message'}).fill(message);await a.locator('.fh-chat button').click();
 await b.locator('[data-fh-messages]').getByText(message,{exact:false}).waitFor();assert.equal(await b.evaluate(()=>window.fh06XSS),undefined);
 await action(a,'start').click();await a.waitForURL('**?match=*');const id=idOf(a,'match');await b.goto(base+path+'?match='+id);
 await a.locator('[data-sequence]').waitFor();await b.locator('[data-sequence]').waitFor();
 await a.getByRole('textbox',{name:'Room message'}).fill('preserved draft');await b.getByRole('textbox',{name:'Room message'}).fill('in-game chat');await b.locator('.fh-chat button').click();
 await a.locator('[data-fh-messages]').getByText('in-game chat',{exact:false}).waitFor();
 assert.equal(await a.getByRole('textbox',{name:'Room message'}).inputValue(),'preserved draft');
 await a.screenshot({path:resolve(out,'desktop-chat.jpg'),type:'jpeg',fullPage:true});
 await b.screenshot({path:resolve(out,'mobile-chat.jpg'),type:'jpeg',fullPage:true});
 assert.equal(await b.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
 a.on('dialog',d=>d.accept());await action(a,'resign').click();await a.locator('[data-terminal]').waitFor();await b.locator('[data-terminal]').waitFor();
 assert.match(await b.locator('[data-terminal]').innerText(),/no competitive win recorded/);
 await action(a,'rematch').click();await a.waitForURL('**?room=*');const next=idOf(a,'room');assert.notEqual(next,room);
 await b.goto(base+path);await b.locator('[data-fh-history] a[href*="'+next+'"]').waitFor({timeout:30000});
 await b.locator('[data-fh-history] a[href*="'+next+'"]').click();await b.locator('[data-action="accept"][data-seat="2"]').click();await action(a,'start').waitFor();await action(a,'start').click();await a.waitForURL('**?match=*');assert.notEqual(idOf(a,'match'),id);
 assert.deepEqual(errors,[]);
 const result={authenticatedContexts:2,roomChat:true,storedXSSInert:true,draftPreserved:true,abandonment:true,invitationInbox:true,rematchStarted:true,errors};await writeFile(resolve(out,'BROWSER.json'),JSON.stringify(result,null,2)+'\n');console.log('FH06 BROWSER PASS '+JSON.stringify(result));
}catch(e){for(let i=0;i<pages.length;i++){const p=pages[i];console.log('FH06 FAILURE VIEW '+i+' '+(await p.locator('body').innerText().catch(()=>'' )).slice(0,1800));await p.screenshot({path:resolve(out,'failure-'+i+'.jpg'),type:'jpeg',fullPage:true}).catch(()=>{});}throw e;}finally{await browser.close();}
