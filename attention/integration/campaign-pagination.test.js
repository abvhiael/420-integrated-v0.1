import assert from 'node:assert/strict';
import {once} from 'node:events';
import {readFile} from 'node:fs/promises';
import {createServer} from 'node:http';
import {createRequire} from 'node:module';
import test from 'node:test';
import {chromium} from 'playwright';
import {IndexerPublicApiAdapter420} from '../../420-indexer/dist/src/api-surface.js';
import {createIndexerHttpServer420} from '../../420-indexer/dist/src/http-transport.js';
import {IndexerQueryService420} from '../../420-indexer/dist/src/query-service.js';
import {createAttentionHttpServer420} from '../service/core/http.js';
import {AttentionIndexerSource420} from '../service/core/indexer-source.js';
import {AttentionProjectionService420} from '../service/core/service.js';

const {Interface}=createRequire(new URL('../service/package.json',import.meta.url))('ethers');
const web=new URL('../web/dist/',import.meta.url);
const hash=n=>'0x'+n.toString(16).padStart(64,'0');
const address=n=>'0x'+n.toString(16).padStart(40,'0');
const campaignRegistry=address(0x43b);
const sponsor=address(1);
const verifier=address(2);
const abi=new Interface([
  'event CampaignCreated(bytes32 indexed campaignId,address indexed sponsor,address indexed verifier,uint256 declaredBudget)',
  'function campaign(bytes32) view returns (address sponsor,address verifier,bytes32 metadataHash,bytes32 audiencePolicyHash,uint256 declaredBudget,uint256 rewardPerUnit,uint256 maxRewardPerAccount,uint64 startsAt,uint64 endsAt,uint8 state)'
]);
const config={
  chainId:'420',
  contracts:{campaignRegistry,attentionTreasury:address(0x421),consentRegistry:address(0x1002),
    proofRegistry:address(0x1003),rewardRegistry:address(0x1004),attentionRouter:address(0x1001)},
  projection:{pageLimit:50,maxPageLimit:200}
};

async function listen(t,server){
  server.listen(0,'127.0.0.1');
  t.after(()=>new Promise(resolve=>server.close(resolve)));
  await once(server,'listening');
  return 'http://127.0.0.1:'+server.address().port;
}

function campaignRows(count,blockHash) {
  return Array.from({length:count},(_,i)=>{
    const log=abi.encodeEventLog('CampaignCreated',[hash(i+1),sponsor,verifier,100+i]);
    return {chain_id:'420',block_number:'1',block_hash:blockHash,tx_hash:hash(1000+i),
      tx_index:i,log_index:0,address:campaignRegistry,...log};
  });
}

test('Chromium paginates and reconciles a sponsor receipt through the local Attention and Indexer APIs', {timeout:45000},async t=>{
  const evidence={indexerStatus:0,indexerLogs:0,enrichments:0};
  let checkpoint=hash(101),rows=campaignRows(25,checkpoint);
  const db={async query(sql,params){
    assert.equal(params[0],'420');
    if(sql.includes('from idx_blocks')){
      evidence.indexerStatus++;
      return {rows:[{block_number:'1',block_hash:checkpoint,block_timestamp:'1700000000'}]};
    }
    assert.match(sql,/idx_logs/);
    evidence.indexerLogs++;
    return {rows:params.includes(campaignRegistry)?rows:[]};
  }};
  const indexer=await listen(t,createIndexerHttpServer420(new IndexerPublicApiAdapter420(new IndexerQueryService420(db))));
  const rpc=await listen(t,createServer(async(req,res)=>{
    const chunks=[];
    for await(const chunk of req)chunks.push(chunk);
    const {id,method,params}=JSON.parse(Buffer.concat(chunks));
    let result;
    if(method==='eth_chainId')result='0x1a4';
    if(method==='eth_blockNumber')result='0x1';
    if(method==='eth_getBlockByNumber')result={number:'0x1',hash:checkpoint,timestamp:'0x6553f100'};
    if(method==='eth_call'){
      const [call,block]=params;
      assert.equal(call.to,campaignRegistry);
      assert.deepEqual(block,{blockHash:checkpoint,requireCanonical:true});
      const [id]=abi.decodeFunctionData('campaign',call.data);
      assert.ok(BigInt(id)>=1n&&BigInt(id)<=BigInt(rows.length));
      evidence.enrichments++;
      result=abi.encodeFunctionResult('campaign',[sponsor,verifier,hash(93),hash(94),
        99n+BigInt(id),1,10,1700000000,1700000100,1]);
    }
    res.writeHead(200,{'content-type':'application/json'});
    res.end(JSON.stringify({jsonrpc:'2.0',id,result}));
  }));
  const source=new AttentionIndexerSource420({...config,indexerBaseUrl:indexer,rpcUrl:rpc,maxRetries:0});
  const service=new AttentionProjectionService420({config,source,maxAgeMs:60000});
  await service.rebuild();
  const server=createAttentionHttpServer420(service);
  const serviceHandler=server.listeners('request')[0];
  server.removeAllListeners('request');
  const runtime=JSON.parse(await readFile(new URL('../web/runtime-config.example.json',import.meta.url),'utf8'));
  const {headers}=JSON.parse(await readFile(new URL('security-headers.json',web),'utf8'));
  const mime={html:'text/html',js:'text/javascript',css:'text/css',png:'image/png'};
  server.on('request',async(req,res)=>{
    if(req.url.startsWith('/v1/'))return serviceHandler(req,res);
    if(req.url==='/runtime-config.json'){
      res.writeHead(200,{...headers,'content-type':'application/json'});
      res.end(JSON.stringify(runtime));
      return;
    }
    const path=req.url==='/'?'index.html':req.url.slice(1);
    if(!/^(?:core\/)?[a-z0-9-]+\.(?:html|css|js|png)$/.test(path)){
      res.writeHead(404).end();
      return;
    }
    try{
      const data=await readFile(new URL(path,web));
      res.writeHead(200,{...headers,'content-type':mime[path.split('.').at(-1)]}).end(data);
    }catch{
      res.writeHead(404).end();
    }
  });
  const base=await listen(t,server);
  runtime.api.baseUrl=base;

  const browser=await chromium.launch();
  t.after(()=>browser.close());
  const page=await browser.newPage();
  await page.goto(base);
  const cards=page.locator('.campaign-card');
  const more=page.getByRole('button',{name:'Load more campaigns'});
  await cards.nth(23).waitFor();
  assert.equal(await cards.count(),24);
  const [second]=await Promise.all([
    page.waitForResponse(r=>new URL(r.url()).searchParams.has('cursor')),
    more.click()
  ]);
  assert.equal(second.status(),200);
  const body=await second.json();
  assert.deepEqual(body.items.map(item=>item.campaignId),[hash(25)]);
  assert.equal(body.nextCursor,null);
  await cards.nth(24).waitFor();
  await more.waitFor({state:'hidden'});
  assert.equal(new Set(await cards.allTextContents()).size,25);

  await page.locator('#refresh-campaigns').click();
  await more.waitFor();
  checkpoint=hash(102);
  rows=campaignRows(26,checkpoint);
  await service.rebuild();
  await more.click();
  await page.getByText('Campaigns changed. Refresh to continue.',{exact:true}).waitFor();
  assert.equal(await cards.count(),24);
  await more.waitFor({state:'hidden'});
  await page.locator('#refresh-campaigns').click();
  await more.waitFor();
  await more.click();
  await cards.nth(25).waitFor();
  assert.equal(new Set(await cards.allTextContents()).size,26);
  assert.ok(evidence.indexerStatus>=4);
  assert.ok(evidence.indexerLogs>=2);
  assert.equal(evidence.enrichments,51);
  // The Wallet sees the creation receipt before the Indexer exposes its campaign.
  const inclusion=hash(103);
  const newId=hash(27);
  const txHash=hash(1026);
  const event=abi.encodeEventLog('CampaignCreated',[newId,sponsor,verifier,126]);
  await page.addInitScript(({sponsor,campaignRegistry,inclusion,txHash,event})=>{
    let sent;
    window.fixtureSends=0;
    window.ethereum={on(){},removeListener(){},async request({method,params}){
      if(method==='eth_requestAccounts'||method==='eth_accounts')return [sponsor];
      if(method==='eth_chainId')return '0x1a4';
      if(method==='eth_estimateGas')return '0x5208';
      if(method==='eth_getTransactionCount')return '0x1';
      if(method==='eth_sendTransaction'){
        sent=params[0];
        window.fixtureSends++;
        return txHash;
      }
      const position={blockNumber:'0x1',blockHash:inclusion,transactionIndex:'0x1a',transactionHash:txHash};
      if(method==='eth_getTransactionReceipt')return {...position,from:sponsor,to:campaignRegistry,status:'0x1',
        logs:[{...position,...event,address:campaignRegistry,logIndex:'0x0'}]};
      if(method==='eth_getTransactionByHash')return {...position,...sent,hash:txHash,input:sent.data};
      if(method==='eth_blockNumber')return '0x1';
      if(method==='eth_getBlockByNumber')return {hash:inclusion};
      if(method==='eth_call')return '0x'+sponsor.slice(2).padStart(64,'0')+'0'.repeat(5*64);
      throw Error(method);
    }};
  },{sponsor,campaignRegistry,inclusion,txHash,event});
  await page.reload();
  await cards.nth(23).waitFor();
  await page.locator('#connect-wallet').click();
  const create=page.locator('#create-campaign-form');
  for(const [field,value] of Object.entries({metadataHash:hash(93),audiencePolicyHash:hash(94),verifier,
    declaredBudget:'126',rewardPerUnit:'1',maxRewardPerAccount:'10',startsAt:'1700000000',endsAt:'1700000100'})){
    await create.locator('[name="'+field+'"]').fill(value);
  }
  await create.locator('button').click();
  await page.locator('#submit-review').click();
  await page.getByText('Confirmed on-chain. Waiting for Indexer accounting.',{exact:true}).waitFor();
  assert.equal(await page.locator('#tx-campaign').textContent(),newId);
  assert.equal(await create.locator('button').isDisabled(),true);

  checkpoint=inclusion;
  rows=campaignRows(27,checkpoint);
  await service.rebuild();
  await page.locator('#recheck-sponsor').click();
  await page.getByText('Confirmed and reconciled with Indexer.',{exact:true}).waitFor();
  assert.equal(await page.locator('#campaign-id').textContent(),newId);
  assert.equal(await page.locator('#campaign-funded').textContent(),'0 wei');
  assert.equal(await page.evaluate(()=>window.fixtureSends),1);
  console.log(JSON.stringify({chromium:browser.version(),campaigns:27,sponsorSends:1,...evidence}));
});
