import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {mkdir,writeFile,readFile} from 'node:fs/promises';
import {createServer} from 'node:http';
import {resolve,extname,sep} from 'node:path';
const out=resolve('../../qualification/hr10-layout'),dist=resolve('dist');
await mkdir(out,{recursive:true});
let server,origin=process.env.HR_LAYOUT_ORIGIN;
if(!origin){
 server=createServer(async(req,res)=>{try{let p=resolve(dist,'.'+decodeURIComponent(new URL(req.url,'http://localhost').pathname));if(!p.startsWith(dist+sep))throw Error();if(!extname(p))p=resolve(dist,'index.html');const data=await readFile(p);res.writeHead(200,{'Content-Type':({'.js':'text/javascript','.css':'text/css','.html':'text/html','.png':'image/png','.json':'application/json','.svg':'image/svg+xml'})[extname(p)]??'application/octet-stream','Content-Security-Policy':"script-src 'self'"});res.end(data);}catch{res.writeHead(404);res.end();}});
 await new Promise(r=>server.listen(0,'127.0.0.1',r));origin='http://127.0.0.1:'+server.address().port;
}
const browser=await chromium.launch({headless:true}),reports=[];
try{
 for(const [width,height] of [[1920,1080],[1648,790],[1440,900],[1280,720],[768,1024],[390,844],[320,640]]){
  const ctx=await browser.newContext({viewport:{width,height}}),page=await ctx.newPage(),errors=[];
  page.on('pageerror',e=>errors.push(e.message));
  if(server)await page.route('**/*',r=>r.request().url().startsWith(origin+'/')?r.continue():r.abort());
  await page.goto(origin+'/games/hearts/play');await page.getByRole('button',{name:'Start local match'}).click();
  const table=page.locator('.hr-table'),hand=page.locator('.hr-hand'),trick=page.locator('.hr-trick'),side=page.locator('.hr-side');
  await table.waitFor();assert.equal(await hand.locator('[data-card]').count(),13);
  const bounds=async l=>{const b=await l.boundingBox();assert.ok(b);return b};
  const t=await bounds(table),s=await bounds(side),c=await bounds(trick),first=await bounds(hand.locator('img').first()),last=await bounds(hand.locator('img').last());
  assert.ok(t.x>=0&&t.x+t.width<=width+1,'table horizontal overflow');
  assert.ok(last.x+last.width<=t.x+t.width+1,'hand horizontal overflow');
  assert.ok(first.height>=50,'cards too small');
  if(width>=1000&&height>=650){
   assert.ok(t.y+t.height>=height-24,'table does not fill viewport');
   assert.ok(t.height>=height*.68,'table collapsed');
   assert.ok(t.x<=24&&s.x+s.width>=width-24,'layout not full width');
   assert.ok(s.x>=t.x+t.width,'sidebar overlaps table');
   assert.ok(c.height>=125,'trick area collapsed');
   assert.ok(last.y+last.height<=height,'hand clipped');
  }else assert.ok(s.y>=t.y+t.height-1,'narrow sidebar overlaps table');
  assert.deepEqual(errors,[]);
  await page.screenshot({path:resolve(out,(server?'package-':'live-')+width+'x'+height+'.png'),fullPage:true});
  reports.push({width,height,table:t,sidebar:s,trick:c,card:first});
  await ctx.close();
 }
 await writeFile(resolve(out,(server?'package':'live')+'.json'),JSON.stringify(reports,null,2));
 console.log('HR10 FULLSCREEN PASS '+reports.length+' viewport cases');
}finally{await browser.close();if(server)await new Promise(r=>server.close(r));}
