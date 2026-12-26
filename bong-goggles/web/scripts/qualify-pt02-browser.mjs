import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile,mkdir,writeFile,stat} from 'node:fs/promises';
import {resolve,extname,sep} from 'node:path';
import {renderGameCatalogue} from '../core/games-ui.js';
const root=resolve(import.meta.dirname,'..'),dist=resolve(process.env.PT02_DIST||resolve(root,'dist')),out=resolve(process.env.PT02_EVIDENCE||resolve(root,'../../qualification/pt02/browser'));
await mkdir(out,{recursive:true});
const mime={'.js':'text/javascript','.css':'text/css','.html':'text/html; charset=utf-8','.png':'image/png','.json':'application/json','.webp':'image/webp','.svg':'image/svg+xml','.ico':'image/x-icon'};
const csp="default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'";
const server=createServer(async(req,res)=>{try{
 const pathname=decodeURIComponent(new URL(req.url,'http://localhost').pathname);
 // A catalogue fixture uses the actual application renderer, with no wallet or live service dependency.
 if(pathname==='/__pt02_catalogue'){res.writeHead(200,{'Content-Type':'text/html; charset=utf-8','Content-Security-Policy':csp});res.end('<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><link rel="stylesheet" href="/classics.css"><main>'+renderGameCatalogue()+'</main></html>');return;}
 let p=resolve(dist,'.'+pathname);if(p!==dist&&!p.startsWith(dist+sep))throw Error('path');
 try{if((await stat(p)).isDirectory())p=resolve(p,'index.html');}catch{p=resolve(dist,'index.html');}
 const data=await readFile(p);res.writeHead(200,{'Content-Type':mime[extname(p)]||'application/octet-stream','Content-Security-Policy':csp});res.end(data);
 }catch{res.writeHead(404);res.end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin='http://127.0.0.1:'+server.address().port;let browser;const results=[];
try{
 browser=await chromium.launch();
 for(const [width,height] of [[1440,900],[1024,768],[768,1024],[390,844],[320,640]]){
  const page=await browser.newPage({viewport:{width,height}}),errors=[],failed=[],unexpected=[];
  page.on('pageerror',e=>errors.push(e.message));page.on('response',r=>{if(r.status()>=400&&r.url().includes('/potopoly'))failed.push(r.url()+': '+r.status());});
  page.on('request',r=>{if(r.resourceType()==='fetch'||r.resourceType()==='xhr'||!r.url().startsWith(origin+'/'))unexpected.push(r.url());});
  await page.goto(origin+'/__pt02_catalogue');
  const link=page.getByRole('link',{name:'Potopoly',exact:true});assert.equal(await link.getAttribute('href'),'/games/potopoly/');
  const tile=link.locator('xpath=ancestor::article');assert.equal(await tile.locator('img').getAttribute('src'),'/assets/games/potopoly/potopoly-logo.png');assert.match(await tile.textContent(),/Planned — not yet playable/);
  // The actual renderer link loads the built standalone production route.
  await link.click();await page.waitForURL(origin+'/games/potopoly/');
  await page.locator('#pt-players .pt-player').first().waitFor();
  await page.evaluate(async()=>{await Promise.all([...document.querySelectorAll('#pt-shell img')].map(i=>i.decode()));const u=getComputedStyle(document.querySelector('#pt-shell')).backgroundImage.match(/url\("?(.*?)"?\)/)?.[1];if(!u)throw Error('wallpaper missing');const img=new Image();img.src=u;await img.decode();});
  const board=await page.locator('#pt-board').boundingBox();assert.ok(board.width>0&&board.height>0&&Math.abs(board.width-board.height)<3,'board aspect ratio');
  assert.equal(await page.locator('.pt-player').count(),4);
  await page.locator('#pt-count').selectOption('6');assert.equal(await page.locator('.pt-player').count(),6);
  await page.getByRole('textbox',{name:'Player 1 name'}).fill('<Preview & player name>');assert.equal(await page.locator('[data-seat="1"] strong').textContent(),'<Preview & player name>');
  await page.getByRole('combobox',{name:'Player 1 token'}).selectOption('10');
  assert.match(await page.locator('[data-seat="1"] img').getAttribute('src'),/pink-flamingo/);
  assert.equal(await page.getByRole('combobox',{name:'Player 2 token'}).locator('option[value="10"]').isDisabled(),true);
  await page.locator('#pt-count').selectOption('2');assert.equal(await page.locator('.pt-player').count(),2);await page.locator('#pt-count').selectOption('6');assert.equal(await page.getByRole('textbox',{name:'Player 1 name'}).inputValue(),'<Preview & player name>');
  assert.equal(await page.locator('[data-game-action]').count(),10);assert.equal(await page.locator('[data-game-action]:enabled').count(),0);assert.ok(await page.locator('#pt-message').isDisabled());assert.ok(await page.getByRole('button',{name:'Send',exact:true}).isDisabled());
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1),true,'horizontal overflow '+width);
  await page.getByRole('button',{name:'Full screen',exact:true}).click();await page.waitForFunction(()=>document.querySelector('#pt-fullscreen').getAttribute('aria-pressed')==='true');const full=await page.evaluate(()=>document.fullscreenElement?.id==='pt-shell'||document.querySelector('#pt-shell').classList.contains('pt-expanded'));assert.ok(full);
  await page.getByRole('button',{name:'Exit full screen',exact:true}).click();await page.waitForFunction(()=>document.querySelector('#pt-fullscreen').getAttribute('aria-pressed')==='false');
  await page.getByRole('button',{name:'Rules',exact:true}).click();assert.ok(await page.locator('dialog').isVisible());
  await page.evaluate(()=>{window.__ptPrint=0;window.print=()=>window.__ptPrint++;});await page.getByRole('button',{name:'Print rules'}).click();assert.equal(await page.evaluate(()=>window.__ptPrint),1);
  await page.emulateMedia({media:'print'});assert.equal(await page.locator('.pt-layout').isVisible(),false);assert.ok(await page.locator('#pt-rule-sheet').isVisible());await page.pdf({path:resolve(out,width+'-rules.pdf'),format:'A4'});await page.emulateMedia({media:'screen'});
  await page.keyboard.press('Escape');assert.equal(await page.locator('dialog').isVisible(),false);assert.equal(await page.locator('#pt-rules').evaluate(el=>el===document.activeElement),true);
  await page.screenshot({path:resolve(out,width+'-table.jpg'),fullPage:true,type:'jpeg',quality:80});
  await page.goto(origin+'/games/potopoly/table/#rules');assert.ok(await page.locator('dialog').isVisible());await page.getByRole('button',{name:'Close rules'}).click();assert.equal(await page.locator('[data-game-action]:enabled').count(),0);
  assert.deepEqual(errors,[]);assert.deepEqual(failed,[]);assert.deepEqual(unexpected,[]);
  results.push({width,height,route:true,artwork:true,seatCounts:[2,4,6],uniqueTokens:true,fullscreen:true,rules:true,print:true,gated:true,overflow:false,errors});await page.close();
 }
 await writeFile(resolve(out,'BROWSER.json'),JSON.stringify({status:'PASS',browser:'Chromium',catalogue:'actual renderer fixture; built route',results},null,2)+'\n');
 console.log('PT-02 Chromium: '+results.length+' responsive configurations passed');
}finally{await browser?.close();await new Promise(r=>server.close(r));}
