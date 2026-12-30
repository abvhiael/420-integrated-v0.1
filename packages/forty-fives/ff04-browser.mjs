import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { resolve } from 'node:path';
import assert from 'node:assert/strict';
const tool=process.env.FF04_PLAYWRIGHT;
if(!tool)throw Error('FF04_PLAYWRIGHT must point to the isolated Playwright installation');
const {chromium}=await import(pathToFileURL(resolve(tool,'node_modules/playwright/index.mjs')).href);
const root=new URL('./',import.meta.url);
const server=createServer(async(req,res)=>{
  try{
    if(req.url==='/'){res.writeHead(200,{'Content-Type':'text/html'});res.end('<!doctype html><meta charset="utf-8"><title>FF04 rules qualification</title>');return;}
    const name=req.url.slice(1);
    if(!['engine.mjs','profile.mjs','ff04-oracle.mjs','ff04-matrix.mjs','ff04-scenarios.json'].includes(name)){res.writeHead(404);res.end();return;}
    const body=await readFile(new URL(name,root));res.writeHead(200,{'Content-Type':name.endsWith('.json')?'application/json':'text/javascript'});res.end(body);
  }catch(e){res.writeHead(500);res.end(String(e));}
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
let browser;
try{
  browser=await chromium.launch({headless:true});
  const page=await browser.newPage(),errors=[];
  page.on('pageerror',e=>errors.push(String(e)));
  await page.goto('http://127.0.0.1:'+server.address().port+'/');
  const result=await page.evaluate(async()=>{
    const E=await import('/engine.mjs'),{runMatrix,runStateScenarios}=await import('/ff04-matrix.mjs');
    const F=await fetch('/ff04-scenarios.json').then(r=>r.json());
    const matrix=runMatrix(E),state=runStateScenarios(E);
    if(JSON.stringify(matrix)!==JSON.stringify(F.matrix))throw Error('matrix fixture mismatch');
    if(JSON.stringify(state)!==JSON.stringify({robCases:F.robCases,bonusCases:F.bonusCases,interactions:F.interactions,actionChecks:F.actionChecks}))throw Error('state fixture mismatch');
    return {matrix,total:Object.values(matrix).reduce((a,b)=>a+b.count,0),robCases:state.robCases.length,exchanges:state.robCases.reduce((s,x)=>s+(x.exchanges?.length??0),0),bonusCases:state.bonusCases.length,interactions:state.interactions,illegalActionRejections:state.actionChecks};
  });
  assert.deepEqual(errors,[]);console.log(JSON.stringify({browser:'chromium',version:browser.version(),errors,...result}));
}finally{if(browser)await browser.close();await new Promise(r=>server.close(r));}
