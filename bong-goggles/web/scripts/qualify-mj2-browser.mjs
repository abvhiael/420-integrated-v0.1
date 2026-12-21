import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
const root=resolve(import.meta.dirname,'..'),dist=resolve(root,'dist'),out=resolve(root,'qualification/mj2');
await mkdir(out,{recursive:true});
// The published default configuration performs a read-only indexer diagnostic on
// each application bootstrap. It is not a Mahjong gameplay dependency.
const runtime=JSON.parse(await readFile(resolve(dist,'runtime-config.json'),'utf8'));
const diagnosticURL=runtime.indexerUrl.replace(/\/$/,'')+'/v1/status?chainId='+runtime.chainId;
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.webp':'image/webp','.svg':'image/svg+xml','.ico':'image/x-icon'};
const adapterHtml='<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta http-equiv="Content-Security-Policy" content="default-src &apos;self&apos;; script-src &apos;self&apos;; style-src &apos;self&apos;; img-src &apos;self&apos;; object-src &apos;none&apos;; base-uri &apos;self&apos;"><link rel="stylesheet" href="/core/mahjong.css"><title>MJ-2 adapter qualification</title></head><body><main class="mj-fullscreen" id="app"></main><script type="module" src="/__mj2-adapter.js"></script></body></html>';
const adapterJs="import {renderMahjongTabletop,bindMahjongTabletop,mahjongPreviewView} from '/core/mahjong-tabletop.js';const root=document.querySelector('#app');root.innerHTML=renderMahjongTabletop();const view=mahjongPreviewView();view.preview=false;view.players[0].name='<img src=x onerror=alert(1)>';view.players[0].hand=[{face:'dragon-white',id:'hidden'}];view.legalActions=[{action:'draw'},{action:'discard',tileIds:['preview-0']},{action:'chow',label:'1-2-3 Wan'},{action:'chow',label:'2-3-4 Wan'},{action:'pung'},{action:'kong'},{action:'mahjong'},{action:'pass'}];view.chatEnabled=true;bindMahjongTabletop(root,{initialView:view,onAction:async command=>{const next=structuredClone(view);next.history.push({text:command.action+(command.tileId?' '+command.tileId:command.label?' '+command.label:'')});next.legalActions=[];return next;},onChat:async text=>{document.querySelector('[data-mj-status]').textContent='Sent '+text;}});";
const server=createServer(async(req,res)=>{try{
 const pathname=decodeURIComponent(new URL(req.url,'http://localhost').pathname);
 if(pathname==='/__mj2-adapter.html'||pathname==='/__mj2-adapter.js'){
   res.writeHead(200,{'Content-Type':mime[extname(pathname)]});return res.end(pathname.endsWith('.js')?adapterJs:adapterHtml);
 }
 let p=resolve(dist,'.'+pathname);
 if(p!==dist&&!p.startsWith(dist+sep))throw Error('path');
 if(!extname(p))p=resolve(dist,'index.html');
 const data=await readFile(p);
 res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream'});res.end(data);
 }catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
let browser,activePage;const results=[];
async function open(path,width=1440,height=900){
 const page=await browser.newPage({viewport:{width,height},hasTouch:width<=600,reducedMotion:'reduce'});
 activePage=page;
 const errors=[],diagnostics=[];
 const record=message=>{errors.push(message);console.error('MJ-2 resource error: '+message);};
 page.on('pageerror',e=>record('Page error: '+e.message));
 page.on('console',m=>{if(m.type()==='error'&&/Content Security Policy|Refused to|Failed to load resource/i.test(m.text()))record(m.text()+' at '+(m.location().url||'(browser)'));});
 page.on('requestfailed',r=>record(r.method()+' '+r.url()+' '+(r.failure()?.errorText||'request failed')));
 page.on('response',r=>{if(r.status()>=400)record('HTTP '+r.status()+' '+r.url());});
 await page.route('**/*',async route=>{
  const request=route.request(),url=request.url();
  if(url.startsWith(origin+'/'))return route.continue();
  if(url===diagnosticURL&&request.method()==='GET'&&request.resourceType()==='fetch'){
   diagnostics.push({method:'GET',url,response:'non-authoritative unavailable diagnostic fixture'});
   console.log('MJ-2 isolated indexer diagnostic: '+url);
   // Successful HTTP transport, deliberately unavailable data. No fabricated
   // chain status, account session, permission or service qualification.
   return route.fulfill({status:200,contentType:'application/json',headers:{'access-control-allow-origin':origin,'cache-control':'no-store'},body:JSON.stringify({apiVersion:'v1',data:null})});
  }
  record('Unexpected external request: '+request.method()+' '+url);
  return route.abort();
 });
 await page.goto(origin+path);
 await page.locator('[data-mj-tabletop][data-bound="true"]').waitFor();
 await page.waitForLoadState('networkidle');
 return {page,errors,diagnostics};
}
try{
 browser=await chromium.launch();
 for(const [width,height] of [[1920,1080],[1440,900],[1280,720],[1024,768],[768,1024],[390,844],[320,640]]){
  const {page,errors,diagnostics}=await open('/games/mahjong/table',width,height);
  const table=page.locator('[data-mj-tabletop]'),hand=page.locator('[data-mj-tile]');
  assert.equal(await page.locator('.mj-fullscreen').count(),1);
  assert.equal(await page.locator('[data-mj-seat]').count(),4);
  assert.equal(await page.locator('[data-mj-wall]').count(),4);
  assert.equal(await page.locator('[data-mj-discards]').count(),4);
  assert.equal(await hand.count(),14);
  assert.equal(await page.locator('[data-mj-action]:disabled').count(),7);
  assert.equal(await page.locator('#mj-chat-input').isDisabled(),true);
  for(const selector of ['.mj-header','.mj-board','.mj-rack','.mj-actions','.mj-sidebar','.mj-felt','[data-mj-tile]','[data-mj-action]','.mj-player','.mj-bonus-group','.mj-meld']){
   const locator=page.locator(selector);
   for(let i=0;i<await locator.count();i++){
    const box=await locator.nth(i).boundingBox();
    assert.ok(box&&box.x>=-1&&box.x+box.width<=width+1,selector+' '+JSON.stringify(box));
   }
  }
  const rack=await page.locator('.mj-rack').boundingBox();
  for(let i=0;i<await hand.count();i++){const box=await hand.nth(i).boundingBox();assert.ok(box.width>=18&&box.x>=rack.x-1&&box.x+box.width<=rack.x+rack.width+1,'local hand must fit');}
  await page.screenshot({path:resolve(out,width+'x'+height+'-table.png'),fullPage:true});
  await hand.first().press('Enter');assert.equal(await hand.first().getAttribute('aria-pressed'),'true');
  if(width<=600)await hand.nth(1).tap();else await hand.nth(1).click();
  assert.equal(await hand.nth(1).getAttribute('aria-pressed'),'true');
  await page.locator('[data-mj-preview-next]').click();
  await page.locator('[data-mj-wall-count]').filter({hasText:'72 tiles'}).waitFor();assert.equal(await page.locator('[data-mj-wall-count]').textContent(),'72 tiles');
  assert.equal(await hand.count(),13);
  assert.match(await page.locator('[data-mj-status]').textContent(),/East/);
  const dialog=page.getByRole('dialog');
  await page.getByRole('button',{name:'Rules',exact:true}).click();
  await dialog.getByRole('heading',{name:'Green Goddess'}).waitFor();
  await dialog.getByRole('button',{name:'Close',exact:true}).click();
  await page.getByRole('button',{name:'Settings',exact:true}).click();
  await dialog.getByRole('checkbox',{name:'Reduce motion'}).check();
  assert.equal(await dialog.locator('[data-mj-avatar]').count(),16);
  await dialog.getByRole('button',{name:'Avatar 4',exact:true}).click();
  assert.equal(await dialog.getByRole('button',{name:'Avatar 4',exact:true}).getAttribute('aria-pressed'),'true');
  await dialog.getByRole('button',{name:'Close',exact:true}).click();
  assert.match(await page.locator('[data-mj-seat=south] .mj-avatar').getAttribute('src'),/avatar-player-04\.png$/);
  assert.match(await table.getAttribute('class'),/mj-reduced-motion/);
  await page.getByRole('button',{name:'History',exact:true}).click();
  assert.match(await dialog.textContent(),/South discarded Bamboo 1/);
  await page.keyboard.press('Escape');await dialog.waitFor({state:'hidden'});
  await page.getByRole('button',{name:'Leave',exact:true}).click();
  await dialog.getByRole('button',{name:'Close',exact:true}).click();
  await page.waitForLoadState('networkidle');await page.reload();await page.locator('[data-mj-tabletop][data-bound="true"]').waitFor();await page.waitForLoadState('networkidle');
  assert.equal(await hand.count(),14);assert.equal(await page.locator('[data-mj-action]:disabled').count(),7);
  assert.ok(diagnostics.length>=2,'Expected indexer diagnostic on initial load and reload');
  assert.deepEqual(errors,[]);
  results.push({width,height,route:'published table',status:'PASS',controls:'PASS',diagnostics});
  console.log('MJ-2 viewport PASS '+width+'x'+height);
  await page.close();activePage=null;
 }
 // All seven command controls against a deliberate non-production authority fixture.
 for(const action of ['draw','discard','chow','pung','kong','mahjong','pass','chat']){
  const {page,errors,diagnostics}=await open('/__mj2-adapter.html');
  assert.equal(await page.locator('[data-mj-seat=east] [alt="Dragon White"]').count(),0);
  assert.equal(await page.locator('[data-mj-seat=east] strong').textContent(),'<img src=x onerror=alert(1)>');
  if(action==='chat'){
   await page.locator('#mj-chat-input').fill('MJ-2 message');await page.getByRole('button',{name:'Send',exact:true}).click();
   await page.locator('[data-mj-status]').filter({hasText:'Sent MJ-2 message'}).waitFor();
  }else{
   const button=page.locator('[data-mj-action='+action+']');let expected=action;
   if(action==='discard'){
    assert.equal(await button.isDisabled(),true);await page.locator('[data-mj-tile]').nth(1).click();assert.equal(await button.isDisabled(),true);await page.locator('[data-mj-tile]').first().click();expected='discard preview-0';
   }
   await button.click();
   if(action==='chow'){await page.getByRole('dialog').getByRole('button',{name:'2-3-4 Wan',exact:true}).click();expected='chow 2-3-4 Wan';}
   await page.locator('[data-mj-action]:disabled').last().waitFor();assert.equal(await page.locator('[data-mj-action]:disabled').count(),7);
   await page.getByRole('button',{name:'History',exact:true}).click();assert.ok((await page.getByRole('dialog').textContent()).includes(expected));
  }
  await page.waitForLoadState('networkidle');assert.deepEqual(diagnostics,[]);assert.deepEqual(errors,[]);results.push({adapter:action,status:'PASS'});console.log('MJ-2 adapter PASS '+action);await page.close();activePage=null;
 }
 await writeFile(resolve(out,'report.json'),JSON.stringify({chromium:browser.version(),results},null,2)+'\n');
}catch(error){
 await writeFile(resolve(out,'partial-report.json'),JSON.stringify({chromium:browser?.version(),results,error:String(error),stack:error?.stack},null,2)+'\n');
 if(activePage&&!activePage.isClosed())await activePage.screenshot({path:resolve(out,'failure.png'),fullPage:true}).catch(()=>{});
 throw error;
}finally{await browser?.close();await new Promise(r=>server.close(r));}
