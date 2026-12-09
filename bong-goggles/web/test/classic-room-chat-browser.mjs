import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import assert from 'node:assert/strict';
const root=resolve(import.meta.dirname,'..');
const server=createServer(async(req,res)=>{try{
 if(req.url==='/'){res.setHeader('Content-Type','text/html');res.end('<!doctype html><meta name="viewport" content="width=device-width,initial-scale=1"><main id="chat"></main>');return;}
 if(!/^\/core\/[a-z0-9-]+\.js$/.test(req.url)){res.writeHead(404).end();return;}
 res.setHeader('Content-Type','text/javascript');res.end(await readFile(root+req.url));
 }catch{res.writeHead(500).end();}});
await new Promise(r=>server.listen(0,'127.0.0.1',r));let browser;
try{browser=await chromium.launch({headless:true});
 for(const width of [1366,768,390]){
 const page=await browser.newPage({viewport:{width,height:900}});const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.goto('http://127.0.0.1:'+server.address().port);
 await page.evaluate(async()=>{
  const {mountRoomChat}=await import('/core/classic-room-chat.js');
  const roomId='10000000-1111-4111-8111-111111111111',actor='20000000-2222-4222-8222-222222222222';
  window.messages=[];window.requests=[];window.offline=false;window.denied=false;window.lost=false;
  const client={enabled:true,async request(path,opt={}){
   if(window.denied)return {status:404};
   if(window.offline)return {status:503};
   const after=Number(new URL(path,location.origin).searchParams.get('after'));
   if(opt.method==='POST'){requests.push(opt.body.requestId);if(!messages.some(m=>m.requestId===opt.body.requestId))messages.push({...opt.body,sequence:messages.length+1,sender:actor,displayName:'<img src=x onerror=alert(1)>',createdAt:new Date().toISOString()});if(window.lost){window.lost=false;return {status:503};}}
   return {status:200,data:{onChain:false,wager:false,rewards:false,playable:false,chat:{roomId,messages:messages.filter(m=>m.sequence>after),hasMore:false}}};
  }};
  window.mount=()=>mountRoomChat(document.querySelector('#chat'),{client,roomId,actor,principal:async()=>actor});
  window.ctrl=mount();
 });
 await page.getByRole('status').filter({hasText:'Connected'}).waitFor();
 await page.locator('textarea').fill('<script>alert(1)</script>');
 await page.evaluate(()=>window.lost=true);
 await page.getByRole('button',{name:'Send'}).click();
 await page.getByRole('status').filter({hasText:'reconnecting'}).waitFor();
 await page.evaluate(()=>window.dispatchEvent(new Event('online')));
 await page.getByText('<script>alert(1)</script>',{exact:false}).waitFor();
 assert.deepEqual(await page.evaluate(()=>[requests.length,new Set(requests).size,messages.length]),[2,1,1]);
 assert.equal(await page.locator('#chat script,#chat img').count(),0);
 await page.evaluate(()=>{ctrl.destroy();window.ctrl=mount();});
 await page.getByText('<script>alert(1)</script>',{exact:false}).waitFor();
 assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
 await page.screenshot({path:'backgammon-frontend-chat-'+width+'.png'});
 await page.evaluate(()=>{window.denied=true;window.dispatchEvent(new Event('online'));});
 await page.getByRole('status').filter({hasText:'access unavailable'}).waitFor();
 assert.equal(await page.locator('#chat li').count(),0);
 assert.equal(await page.locator('textarea').isDisabled(),true);assert.deepEqual(errors,[]);
 await page.close();
 }
}finally{await browser?.close();await new Promise(r=>server.close(r));}
