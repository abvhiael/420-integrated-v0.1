import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {connect} from 'node:tls';
import {createHash,X509Certificate} from 'node:crypto';
import {mkdir,writeFile} from 'node:fs/promises';
import {resolve} from 'node:path';
const {SP7_URL:url,SP7_MATCH:id,SP7_COOKIE_NAME:name,SP7_COOKIE:cookie,SP7_OUTSIDER:outsider,SP7_HANDS:hands}=process.env;
const origin=new URL(url);assert.equal(origin.hostname,'127.0.0.1');assert.equal(origin.protocol,'https:');
const pin=await new Promise((ok,fail)=>{const sock=connect({host:origin.hostname,port:Number(origin.port),rejectUnauthorized:false},()=>{try{ok(createHash('sha256').update(new X509Certificate(sock.getPeerCertificate().raw).publicKey.export({type:'spki',format:'der'})).digest('base64'));}catch(e){fail(e);}finally{sock.end();}});sock.once('error',fail);sock.setTimeout(5000,()=>sock.destroy(Error('TLS fixture probe timeout')));});
const out=resolve(import.meta.dirname,'../../../qualification/sp7-current');await mkdir(out,{recursive:true});
const report={status:'FAIL',scenarios:[],errors:[],externalRequests:0};let browser,page;
try{
 browser=await chromium.launch({args:['--ignore-certificate-errors-spki-list='+pin]});
 async function ctx(value,width,height){const c=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width,height},serviceWorkers:'block'});await c.addCookies([{name,value,url,secure:true,httpOnly:true,sameSite:'Lax'}]);await c.route('**/*',r=>{if(new URL(r.request().url()).origin!==origin.origin){report.externalRequests++;return r.abort();}return r.continue();});const p=await c.newPage();p.on('pageerror',e=>report.errors.push(e.message));return {c,p};}
 const route=url+'/games/spades/online?match='+id,{c,p}=await ctx(cookie,390,844);page=p;
 await p.goto(route);await p.locator('[data-sp-tabletop][data-bound=true]').waitFor({timeout:30000});
 const dialog=p.locator('[data-sp-dialog][open]');if(await dialog.count())await dialog.getByRole('button',{name:'Close',exact:true}).click();
 const panel=p.locator('[data-sp-online-social]');await panel.getByRole('heading',{name:'Room chat'}).waitFor();
 if(process.env.SP7_CORRECTIVE!=='1'){
 await panel.getByRole('textbox',{name:'Room message'}).fill('SP-7 browser chat verification');
 await panel.getByRole('button',{name:'Send',exact:true}).click();
 await panel.getByText('SP-7 browser chat verification',{exact:false}).waitFor();
 await panel.getByRole('button',{name:'👍',exact:true}).last().click();
 await panel.getByText('👍 1',{exact:true}).waitFor();report.scenarios.push('authenticated chat and reaction');
 await panel.getByRole('button',{name:'Review completed hands & match history'}).click();
 const selection=panel.getByRole('combobox',{name:'Completed hand'});await selection.waitFor();
 assert.equal(await selection.locator('option').count(),Number(hands));await selection.selectOption('1');
 await panel.getByRole('button',{name:'Completed tricks'}).click();assert.equal(await panel.locator('[data-sp-review-trick]').count(),13);
 await panel.getByRole('button',{name:'Original hands'}).click();assert.equal(await panel.locator('[data-sp-review-hand]').count(),4);
 report.scenarios.push('all completed hands and trick review');
 await panel.getByRole('button',{name:'Share completed result to BongGoggles feed'}).click();await panel.locator('[data-sp-social-status]').filter({hasText:'Completed result shared'}).waitFor();
 await panel.getByRole('button',{name:'Open rematch room'}).waitFor();report.scenarios.push('verified share and rematch navigation');
 }
 await panel.getByRole('button',{name:'My statistics & leaderboard'}).click();await panel.getByRole('heading',{name:'My Spades statistics'}).waitFor();
 const api=await c.request.get(url+'/social-api/v1/spades-matches/statistics');assert.equal(api.status(),200);const {statistics:s}=await api.json();
 const expected=[['Matches played',s.gamesPlayed],['Wins',s.wins],['Losses',s.losses],['Win percentage',s.winPercentage.toFixed(1)+'%'],['Hands played',s.handsPlayed],['Contracts fulfilled',s.contractsFulfilled],['Average bid',s.averageBid.toFixed(2)],['Average tricks',s.averageTricks.toFixed(2)],['Mean absolute bid error',s.biddingAccuracy.toFixed(2)],['Successful Nil bids',s.successfulNil],['Failed Nil bids',s.failedNil],['Career bags',s.bagsAccumulated],['Bag penalties',s.bagPenalties],['Current winning streak',s.winningStreak],['Best winning streak',s.bestStreak],['Best eligible partnership','At least three completed matches with a human partner required']].map(([k,v])=>[k,String(v)]);
 assert.equal(s.gamesPlayed,1);assert.equal(s.handsPlayed,Number(hands));assert.equal(s.leaderboardOptIn,true);
 const stats=panel.locator('[data-sp-stats]');await stats.locator('dt').filter({hasText:/^Mean absolute bid error$/}).waitFor();
 const labels=await stats.locator('dl').evaluate(dl=>Array.from(dl.querySelectorAll('dt'),dt=>[dt.textContent,dt.nextElementSibling.textContent]));
 assert.deepEqual(labels,expected);assert.equal(await stats.locator('dt').filter({hasText:/^Mean absolute bid error$/}).evaluate(el=>getComputedStyle(el).textTransform),'none');
 await stats.getByRole('button',{name:'Hide me from leaderboard'}).waitFor();
 report.statistics={fields:labels.length,hands:s.handsPlayed,meanAbsoluteBidError:s.biddingAccuracy,leaderboardOptIn:s.leaderboardOptIn};report.scenarios.push('career statistics: all 16 displayed fields match authenticated API; case and opt-in verified');
 assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true);
 await p.screenshot({path:resolve(out,'sp7-mobile.png'),fullPage:true});await c.close();page=null;
 const guest=await ctx(outsider,1440,900);page=guest.p;await page.goto(route);await page.locator('[data-sp-network-status]').filter({hasText:/not authorized/}).waitFor();assert.equal(await page.locator('[data-sp-online-social]').count(),0);report.scenarios.push('outsider denied');await guest.c.close();page=null;
 assert.deepEqual(report.errors,[]);assert.equal(report.externalRequests,0);report.status='PASS';console.log('SP7 CHROMIUM PASS scenarios='+report.scenarios.length);
}catch(e){report.error=String(e);report.stack=e.stack;if(page&&!page.isClosed()){report.diagnostic=await page.evaluate(()=>({body:document.querySelector('#app')?.textContent?.slice(0,1600),stats:document.querySelector('[data-sp-stats]')?.textContent,status:document.querySelector('[data-sp-social-status]')?.textContent})).catch(()=>null);await page.screenshot({path:resolve(out,'failure.png'),fullPage:true}).catch(()=>{});}throw e;}finally{await writeFile(resolve(out,'browser-report.json'),JSON.stringify(report,null,2)+'\n');await browser?.close();}
