import {chromium} from 'playwright';
import {readFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {createServer} from 'node:http';
import assert from 'node:assert/strict';
const root=resolve(import.meta.dirname,'../dist/assets/games/backgammon');
const inventory=JSON.parse(await readFile(resolve(import.meta.dirname,'../scripts/backgammon-art-manifest.json'),'utf8'));
const assets=inventory.assets.filter(a=>a.publication==='runtime');
const names=new Set(assets.map(x=>x.name));
const server=createServer(async(req,res)=>{const name=req.url.slice(1);if(name===''){res.setHeader('Content-Type','text/html');res.end('<!doctype html><title>Backgammon artwork qualification</title><main style="display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:8px">'+assets.map(x=>'<img style="width:100%;height:110px;object-fit:contain" alt="'+x.name+'" src="/'+x.name+'">').join('')+'</main>');return;}if(!names.has(name)){res.statusCode=404;res.end();return;}res.setHeader('Content-Type','image/png');res.end(await readFile(resolve(root,name)));});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
let browser;try{browser=await chromium.launch({headless:true});for(const width of [1280,768,390]){const page=await browser.newPage({viewport:{width,height:900}});await page.goto('http://127.0.0.1:'+server.address().port);await page.locator('img').evaluateAll(async images=>Promise.all(images.map(x=>x.decode())));assert.equal(await page.locator('img').count(),assets.length);assert.ok(await page.locator('img').evaluateAll(images=>images.every(x=>x.naturalWidth>0&&x.naturalHeight>0)));await page.screenshot({path:'backgammon-art-'+width+'.png',fullPage:true});await page.close();}}finally{await browser?.close();await new Promise(r=>server.close(r));}
