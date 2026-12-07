import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {once} from 'node:events';
import {readFile, mkdtemp, rm} from 'node:fs/promises';
import {createServer} from 'node:http';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {execFileSync} from 'node:child_process';
import {fileURLToPath} from 'node:url';
import {deflateSync} from 'node:zlib';
import test from 'node:test';
import {chromium} from 'playwright';
import {tokenHashHex420,tokenReadCall420} from '../../wallet/web/core/token-sdk.js';

const wallet=new URL('../../wallet/web/',import.meta.url);
const account='0x'+'b'.repeat(40);
const consent='0x'+'c'.repeat(40);
const campaign='0x'+'d'.repeat(64);
const genesis='0x'+'e'.repeat(64);
const checkpoint='0x'+'f'.repeat(64);
const word=value=>BigInt(value).toString(16).padStart(64,'0');
const hash=bytes=>'0x'+createHash('sha256').update(bytes).digest('hex');

function chunk(type, data) {
  const body=Buffer.concat([Buffer.from(type),data]);
  let crc=0xffffffff;
  for(const byte of body) {
    crc^=byte;
    for(let bit=0;bit<8;bit++) crc=(crc>>>1)^(0xedb88320&-(crc&1));
  }
  const start=Buffer.alloc(4), end=Buffer.alloc(4);
  start.writeUInt32BE(data.length);
  end.writeUInt32BE((crc^0xffffffff)>>>0);
  return Buffer.concat([start,body,end]);
}

const png=Buffer.concat([
  Buffer.from([137,80,78,71,13,10,26,10]),
  chunk('IHDR',Buffer.from([0,0,0,1,0,0,0,1,8,6,0,0,0])),
  chunk('IDAT',deflateSync(Buffer.from([0,255,0,0,255]))),
  chunk('IEND',Buffer.alloc(0))
]);
const scriptPayload=Buffer.from('<svg xmlns="http://www.w3.org/2000/svg" onload="window.ethereum.request({method: &quot;personal_sign&quot;})"/>');

test('sponsor publication packages an integrity-bound static PNG',async t=>{
  const output=await mkdtemp(join(tmpdir(),'cannaseur-creative-'));
  t.after(()=>rm(output,{recursive:true,force:true}));
  const {writeFile}=await import('node:fs/promises');
  const input=join(output,'source.png');
  await writeFile(input,png);
  const published=JSON.parse(execFileSync(process.execPath,[
    fileURLToPath(new URL('scripts/package-cannaseur-creative.mjs',wallet)),input,output
  ],{encoding:'utf8'}));
  assert.equal(published.metadataHash,hash(png));
  assert.equal(published.path,join(output,'cannaseur-media',hash(png).slice(2)+'.png'));
  assert.deepEqual(await readFile(published.path),png);
});

test('Wallet delivers only verified, consented static creative without requesting signatures', {timeout:45000}, async t=>{
  let mode='valid', enabled=false;
  const mediaRequests=[];
  let trackerRequests=0;
  const validHash=hash(png);
  const runtime={
    network:{chainId:'0x1a4'},
    cannaseurCreative:{enabled:false,genesisHash:genesis,campaignCodeHash:tokenHashHex420('0x6001'),
      consentAddress:consent,consentCodeHash:tokenHashHex420('0x6002')}
  };
  const server=createServer(async(req,res)=>{
    if(req.url==='/runtime-config.json') {
      return res.writeHead(200,{'content-type':'application/json'}).end(JSON.stringify({
        ...runtime,cannaseurCreative:{...runtime.cannaseurCreative,enabled}
      }));
    }
    if(req.url==='/tracker') {
      trackerRequests++;
      return res.writeHead(200).end();
    }
    if(req.url.startsWith('/cannaseur-media/')) {
      mediaRequests.push({url:req.url,referer:req.headers.referer,cookie:req.headers.cookie});
      if(mode==='redirect') return res.writeHead(302,{location:'/tracker?campaign=secret'}).end();
      if(mode==='missing') return res.writeHead(404).end();
      const bytes=mode==='executable'?scriptPayload:mode==='mismatch'?Buffer.from('wrong'):png;
      return res.writeHead(200,{'content-type':'image/png'}).end(bytes);
    }
    const path=req.url.slice(1);
    if(!/^(?:core\/)?[a-z0-9-]+\.(?:html|css|js)$/.test(path))return res.writeHead(404).end();
    try {
      const bytes=await readFile(new URL(path,wallet));
      const contentType={js:'text/javascript',html:'text/html',css:'text/css'}[path.split('.').at(-1)];
      res.writeHead(200,{'content-type':contentType}).end(bytes);
    } catch {res.writeHead(404).end();}
  });
  server.listen(0,'127.0.0.1');
  t.after(()=>new Promise(resolve=>server.close(resolve)));
  await once(server,'listening');
  const origin='http://127.0.0.1:'+server.address().port;

  const browser=await chromium.launch();
  t.after(()=>browser.close());
  const page=await browser.newPage();
  await page.context().addCookies([{name:'wallet_fixture',value:'private',url:origin}]);
  const campaignCall=tokenReadCall420('campaign(bytes32)',['bytes32'],[campaign]);
  const consentCall=tokenReadCall420('isOptedIn(address,bytes32)',['address','bytes32'],[account,campaign]);
  await page.addInitScript(({account,consent,genesis,checkpoint,validHash,campaignCall,consentCall})=>{
    const handlers=new Map();
    const state={optedIn:false,hash:validHash,rpc:[],chain:'0x1a4'};
    window.fixture=state;
    window.ethereum={
      on(event,cb){handlers.set(event,cb);},
      async request({method,params}) {
        state.rpc.push(method);
        if(method==='eth_chainId')return state.chain;
        if(method==='eth_accounts')return [account];
        if(method==='eth_getBlockByNumber')return params[0]==='0x0'?{hash:genesis}:
          {hash:checkpoint,timestamp:'0x'+Math.floor(Date.now()/1000).toString(16)};
        if(params[1]?.blockHash!==checkpoint || params[1]?.requireCanonical!==true)throw Error('unpinned read');
        if(method==='eth_getCode')return params[0]===consent?'0x6002':'0x6001';
        if(method==='eth_call') {
          const word=value=>BigInt(value).toString(16).padStart(64,'0');
          if(params[0].data===consentCall && params[0].to===consent)return '0x'+word(state.optedIn?1:0);
          if(params[0].data===campaignCall)return '0x'+[word(1),word(2),state.hash.slice(2),word(3),
            word(10),word(1),word(1),word(1),word(2n**63n),word(2)].join('');
        }
        throw Error('Unexpected Wallet request');
      },
      emit(event){handlers.get(event)?.();}
    };
  },{account,consent,genesis,checkpoint,validHash,campaignCall,consentCall});
  const go=()=>page.goto(origin+'/cannaseur.html');
  await go();
  assert.equal(await page.locator('#creative-form').isVisible(),false);
  assert.equal(mediaRequests.length,0);

  enabled=true;
  await go();
  const view=page.locator('#creative-view img');
  const status=page.locator('#creative-status');
  const request=async()=>{
    await page.locator('#campaign-id').fill(campaign);
    await page.getByRole('button',{name:'View creative'}).click();
  };
  const unavailable=()=>page.getByText(/^Creative unavailable\. Check/).waitFor();
  await request();
  await unavailable();
  assert.equal(mediaRequests.length,0);

  await page.evaluate(()=>{window.fixture.optedIn=true;});
  await request();
  await view.waitFor();
  await page.waitForFunction(()=>document.querySelector('#creative-view img')?.naturalWidth===1);
  assert.match(await view.getAttribute('src'),/^blob:/);
  assert.deepEqual(mediaRequests[0],{url:'/cannaseur-media/'+validHash.slice(2)+'.png',referer:undefined,cookie:undefined});

  await page.evaluate(()=>{window.fixture.optedIn=false;});
  await view.waitFor({state:'detached'});
  assert.match(await status.textContent(),/could not be verified/);
  await page.evaluate(()=>{window.fixture.optedIn=true;});

  for(const failure of ['mismatch','redirect','missing','executable']) {
    mode=failure;
    await page.evaluate(value=>{window.fixture.hash=value;},failure==='executable'?hash(scriptPayload):validHash);
    await request();
    await unavailable();
    assert.equal(await view.count(),0);
  }
  assert.equal(trackerRequests,0);
  mode='valid';
  await page.evaluate(value=>{window.fixture.hash=value;},validHash);
  await request();
  await view.waitFor();
  await page.evaluate(()=>window.ethereum.emit('accountsChanged'));
  await view.waitFor({state:'detached'});
  const calls=await page.evaluate(()=>window.fixture.rpc);
  assert.deepEqual(new Set(calls),new Set(['eth_accounts','eth_chainId','eth_getBlockByNumber','eth_getCode','eth_call']));
});
