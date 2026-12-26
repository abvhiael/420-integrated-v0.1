import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {fileURLToPath} from 'node:url';
import {resolve,sep,extname} from 'node:path';
import assert from 'node:assert/strict';
import {products,merchants} from './catalog.js';
const root=fileURLToPath(new URL('../dist/',import.meta.url));
const inventory=JSON.parse(await readFile(resolve(root,'showcase/assets/manifest.json'),'utf8'));
const types={'.html':'text/html','.js':'text/javascript','.css':'text/css','.png':'image/png'};
const server=createServer(async(req,res)=>{try{const path=new URL(req.url,'http://localhost').pathname;const rel=path==='/'?'index.html':path.startsWith('/showcase/')?path.slice(1):['/demo.html','/public.html','/builder.html','/operations.html'].includes(path)?path.slice(1):'';const file=resolve(root,rel);if(!rel||!file.startsWith(root+ (root.endsWith(sep)?'':sep)))throw Error('not found');const data=await readFile(file);res.writeHead(200,{'Content-Type':types[extname(file)]??'application/octet-stream','Content-Security-Policy':"default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'none'; form-action 'none'"});res.end(data);}catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin='http://127.0.0.1:'+server.address().port;
// Wait for the rendered route and its unique level-one heading, not a product-card h3.
const heading=(page,name)=>page.getByRole('heading',{level:1,name,exact:true});
const count=async(page,selector,expected,label)=>{await page.waitForFunction(({selector,expected})=>document.querySelectorAll(selector).length===expected,{selector,expected},{timeout:10000});assert.equal(await page.locator(selector).count(),expected,label);};
const text=async(locator,expected)=>{await locator.waitFor({state:'visible'});await locator.evaluate((el,expected)=>{if(el.textContent.trim()!==expected)throw Error('Unexpected text: '+el.textContent);},expected);};
const route=async(page,hash,name)=>{await page.waitForURL(u=>u.hash===hash);await heading(page,name).waitFor({state:'visible'});};
const fit=async(page,label)=>{await page.evaluate(async()=>{await document.fonts.ready;await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));});const size=await page.evaluate(()=>({scroll:document.documentElement.scrollWidth,viewport:innerWidth}));assert.ok(size.scroll<=size.viewport+1,label+' '+JSON.stringify(size));};
const observe=(page,errors,bad,external)=>{page.on('pageerror',e=>errors.push(e.message));page.on('response',r=>{if(r.status()>=400)bad.push(r.url());});page.on('request',r=>{if(!r.url().startsWith(origin+'/')||['fetch','xhr','websocket'].includes(r.resourceType()))external.push(r.url());});};
let browser;
try{
  browser=await chromium.launch({headless:true,...(process.env.COMMERCE_CHROMIUM_PATH?{executablePath:process.env.COMMERCE_CHROMIUM_PATH}:{})});
  const errors=[],bad=[],external=[],failures=[];
  for(const [width,height] of [[1440,900],[768,1024],[320,640]]){
    const viewport=width+'x'+height,page=await browser.newPage({viewport:{width,height}});observe(page,errors,bad,external);
    const log=stage=>console.log('PASS '+viewport+' '+stage);
    try{
      await page.goto(origin+'/');await heading(page,'shop independent. live elevated.').waitFor();
      await count(page,'.product-card',12,'featured and new products');await count(page,'.merchant-card',6,'featured merchants');log('home');
      await page.getByRole('link',{name:'Explore the marketplace →',exact:true}).click();await route(page,'#catalog','All Products');
      await count(page,'.product-card',72,'catalogue');await fit(page,'catalogue overflow');
      const filters=page.locator('.filters');
      for(const name of ['Category','Merchant','Sort by']){const select=filters.getByRole('combobox',{name,exact:true});await select.waitFor();assert.equal(await select.count(),1,name);}
      await filters.getByRole('combobox',{name:'Category',exact:true}).selectOption('Garden');
      await heading(page,'Garden').waitFor();await count(page,'.product-card',6,'garden category');log('accessible filters');
      await filters.getByRole('combobox',{name:'Sort by',exact:true}).selectOption('price-up');
      await page.locator('.product-card').first().getByRole('link',{name:'Wooden Plant Markers',exact:true}).waitFor();log('price sort');
      await filters.getByRole('searchbox',{name:'Search',exact:true}).fill('shears');
      await filters.getByRole('button',{name:'Apply filters',exact:true}).click();
      await count(page,'.product-card',1,'search');log('search');
      await page.getByRole('link',{name:'Precision Pruning Shears',exact:true}).click();
      await route(page,'#product/pruning-shears','Precision Pruning Shears');
      const detail=page.locator('.detail-copy');await detail.waitFor();
      const notice=detail.locator('.status');await text(notice,'Preview only. No stock, order, payment or purchase is available.');
      assert.equal(await notice.count(),1);await fit(page,'product detail overflow');log('product preview and demonstration notice');
      const save=detail.getByRole('button',{name:'Save sample Precision Pruning Shears',exact:true});
      await save.click();await page.waitForFunction(()=>document.querySelector('#saved-count')?.textContent==='1');
      assert.equal(await save.getAttribute('aria-pressed'),'true');log('save product');
      await detail.getByRole('link',{name:'Visit sample merchant →',exact:true}).click();
      await route(page,'#merchant/root-and-ritual','Root & Ritual');await count(page,'.product-card',6,'merchant products');log('merchant preview');
      const nav=page.getByRole('navigation',{name:'Main navigation'});
      await nav.getByRole('link',{name:'Merchants',exact:true}).click();await route(page,'#merchants','Meet the Merchants');
      await count(page,'.merchant-card',12,'merchant directory');await fit(page,'merchant directory overflow');log('merchant directory');
      await page.getByRole('link',{name:'Saved sample products',exact:true}).click();await route(page,'#saved','Saved sample products');
      await count(page,'.product-card',1,'saved products');await page.locator('.product-card').getByRole('link',{name:'Precision Pruning Shears',exact:true}).waitFor();log('saved state');
      await nav.getByRole('link',{name:'Marketplace',exact:true}).click();await route(page,'#home','shop independent. live elevated.');
      await count(page,'.product-card',12,'return home');await page.locator('img').evaluateAll(imgs=>imgs.forEach(i=>i.loading='eager'));
      await page.waitForFunction(()=>Array.from(document.images).every(i=>i.complete&&i.naturalWidth>0),undefined,{timeout:15000});
      assert.equal(await page.locator('.missing-photo').count(),0);await fit(page,'home overflow');log('home image rendering and responsive layout');
      console.log('PASS viewport '+viewport);
    }catch(e){failures.push(viewport+': '+e.message);console.error('FAIL '+viewport+' '+e.stack);console.error('route: '+page.url());}
    finally{await page.close();}
  }
  const check=await browser.newPage();observe(check,errors,bad,external);await check.goto(origin+'/');
  const paths=[inventory.hero,...products.map(p=>p.image),...merchants.map(m=>m.banner),...inventory.ui];
  const failed=await check.evaluate(async paths=>{const result=await Promise.all(paths.map(path=>new Promise(resolve=>{const i=new Image();i.onload=()=>resolve(i.naturalWidth>0?null:path);i.onerror=()=>resolve(path);i.src='/showcase/'+path;})));return result.filter(Boolean);},paths);
  assert.equal(paths.length,97);assert.deepEqual(failed,[]);console.log('PASS 97 runtime PNGs decoded');await check.close();
  assert.deepEqual(errors,[],'browser page errors');assert.deepEqual(bad,[],'failed HTTP requests');assert.deepEqual(external,[],'external requests or commerce API traffic');console.log('PASS network and commerce isolation');
  assert.deepEqual(failures,[],'viewport failures');console.log('HSM-UX01 desktop/tablet/320px mobile: all browser assertions passed.');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
