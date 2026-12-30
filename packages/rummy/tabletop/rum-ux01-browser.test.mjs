import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import {createServer} from 'node:http';
import {readFile,stat,writeFile,mkdir} from 'node:fs/promises';
import {resolve,extname} from 'node:path';
const req=createRequire(new URL('../../../bong-goggles/web/package.json',import.meta.url));
const {chromium}=req('playwright');
const root=resolve(process.env.RUM11_CANDIDATE),evidence=resolve(process.env.RUM11_EVIDENCE),live=process.env.RUM11_LIVE_ORIGIN;
await mkdir(evidence,{recursive:true});
const mime={'.html':'text/html','.mjs':'text/javascript','.js':'text/javascript','.css':'text/css','.json':'application/json','.png':'image/png','.svg':'image/svg+xml'};
const server=createServer(async(q,s)=>{try{const p=new URL(q.url,'http://localhost').pathname;if(p==='/favicon.ico'){s.writeHead(204);return s.end()}let f=resolve(root,'.'+decodeURIComponent(p));if(!f.startsWith(root+'/'))throw Error('path');if((await stat(f)).isDirectory())f=resolve(f,'index.html');s.writeHead(200,{'Content-Type':mime[extname(f)]??'application/octet-stream','Cache-Control':'no-store'});s.end(await readFile(f))}catch{s.writeHead(404);s.end()}});
if(!live)await new Promise(r=>server.listen(0,'127.0.0.1',r));const origin=live??'http://127.0.0.1:'+server.address().port;
const browser=await chromium.launch(),reports=[];
try{
 for(const [name,width,height] of [['desktop',1280,800],['tablet',820,1100],['mobile',390,844]]){
  const ctx=await browser.newContext({viewport:{width,height},hasTouch:name!=='desktop'});const p=await ctx.newPage(),errors=[];
  p.on('pageerror',e=>errors.push(e.message));await p.goto(origin+'/games/rummy/play/');await p.getByRole('heading',{name:'New game'}).waitFor();
  const link=p.getByRole('link',{name:'Return to Games',exact:true});assert.equal(await link.getAttribute('href'),'/games');assert(await link.isVisible());
  const art=await p.evaluate(async()=>{const {deckFor}=await import('/games/rummy/engine.mjs'),{cardImageURL,CARD_ASSET_REVISION}=await import('/games/rummy/play/tabletop.mjs');const manifest=await (await fetch('/core/rummy-art.json')).json();if(CARD_ASSET_REVISION!==manifest.runtimeSha256ListSha256)throw Error('art revision mismatch');
   return await Promise.all(deckFor('joker').map(async id=>{const url=cardImageURL(id),img=new Image();img.src=url;try{await img.decode();return {id,url,width:img.naturalWidth,height:img.naturalHeight}}catch(e){return {id,url,error:String(e)}}}))
  });assert.equal(art.length,54);assert.deepEqual(art.filter(a=>a.width!==300||a.height!==420),[],'every front must actually decode');
  await p.getByRole('button',{name:'Single player',exact:true}).click();await p.getByRole('button',{name:'Choose avatar for seat 1',exact:true}).click();await p.getByRole('dialog').getByRole('button',{name:'Avatar 1',exact:true}).click();await p.getByRole('dialog').getByRole('button',{name:'Close',exact:true}).click();await p.getByRole('button',{name:'Start game',exact:true}).click();await p.locator('.hand-card').first().waitFor();await p.waitForFunction(()=>Array.from(document.querySelectorAll('[data-card-face]')).every(n=>n.tagName==='IMG'&&n.complete&&n.naturalWidth===300));
  assert.equal(await p.getByRole('button',{name:'Reveal hand',exact:true}).count(),0);assert(await link.isVisible());assert.deepEqual(errors,[]);
  if(!live&&name==='desktop'){
   // Deliberately fail the first request for one card; retry must recover.
   await p.reload();await p.getByRole('heading',{name:'New game'}).waitFor();
   let attempts=0;const path='/assets/games/rummy/card-clubs-a.png';
   await ctx.route('**'+path+'?*',r=>{attempts++;return attempts===1?r.abort():r.continue()});
   const probe=await p.evaluate(async()=>{const {cardFace}=await import('/games/rummy/play/tabletop.mjs');const n=cardFace('clubs-a');n.id='retry-probe';document.body.append(n);return true});
   assert(probe);await p.waitForFunction(()=>{const n=document.getElementById('retry-probe');return n?.complete&&n.naturalWidth===300&&n.src.includes('&retry=')});assert.equal(attempts,2);await ctx.unroute('**'+path+'?*');
   let failures=0;await ctx.route('**/assets/games/rummy/card-spades-k.png?*',r=>{failures++;return r.abort()});
   await p.evaluate(async()=>{const {cardFace}=await import('/games/rummy/play/tabletop.mjs');document.body.append(cardFace('spades-k'))});
   await p.locator('.card-face-fallback[data-card-face="spades-k"]').waitFor();assert.equal(await p.locator('.card-face-fallback[data-card-face="spades-k"]').getAttribute('aria-label'),'King of spades');assert.equal(failures,2);
  }
  if(live){await link.click();await p.waitForURL('**/games');await p.goBack();await p.reload();await p.getByRole('button',{name:'Resume saved game',exact:true}).waitFor()}
  reports.push({device:name,viewport:[width,height],decoded:art.length,fronts:art,navigation:true,visibleHand:true,errors});await ctx.close()
 }
 await writeFile(resolve(evidence,live?'LIVE-CARD-BROWSER.json':'LOCAL-CARD-BROWSER.json'),JSON.stringify({status:'PASS',origin,reports},null,2)+'\n');
 console.log('RUMMY ALL 54 CARD FRONTS, CONTINUOUS HAND, NAVIGATION PASS');
}finally{await browser.close();if(!live)await new Promise(r=>server.close(r))}
