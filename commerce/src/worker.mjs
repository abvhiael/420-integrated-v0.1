import { IndexerEventStream420 } from '../../420-indexer/dist/src/event-stream.js';
import { encodePositionCursor420 } from '../../420-indexer/dist/src/query-layer.js';
import { requireThat } from './security.mjs';
import {marketTopics} from './projection.mjs';

// Shared indexer stream adapter; RPC is used only for chain ancestry/finality,
// never log indexing. No requests to user-supplied origins and no redirects.
export class ProjectionWorker {
  constructor(projection,authority,{indexerUrl,fetcher=fetch}) {
    const base=new URL(indexerUrl); requireThat(base.protocol==='https:'||(authority.config.environment==='local'&&base.hostname==='127.0.0.1'),'insecure_indexer');
    this.projection=projection;this.authority=authority;this.busy=false;
    this.stream=new IndexerEventStream420({protocolEvents:async(chainId,request)=>{
      const url=new URL('/v1/protocols/events',base);url.searchParams.set('chainId',chainId.toString());url.searchParams.set('protocol','420Market');url.searchParams.set('direction','asc');url.searchParams.set('limit','200');if(request.cursor)url.searchParams.set('cursor',request.cursor);
      const response=await fetcher(url,{redirect:'error',signal:AbortSignal.timeout(8000)});
      requireThat(response.ok,'indexer_unavailable',503);
      const bytes=Buffer.from(await response.arrayBuffer());requireThat(bytes.length<=4*1024*1024,'indexer_resource_limit',503);
      const result=JSON.parse(bytes);requireThat(result.apiVersion==='v1'&&Array.isArray(result.data?.items)&&result.data.items.length<=200,'indexer_schema',503);return result.data;
    }});
  }
  async syncOnce(){requireThat(!this.busy,'projection_busy',503);this.busy=true;try{return await this.sync();}catch(e){this.projection.db.run('UPDATE projection_checkpoints SET updated_at=0 WHERE chain_id=?',this.projection.chainId);throw e;}finally{this.busy=false;}}
  async sync() {
    const p=this.projection,a=this.authority;
    await a.snapshot();requireThat(p.health().state!=='halted','projection_halted',503);
    const cp=p.db.get('SELECT * FROM projection_checkpoints WHERE chain_id=?',p.chainId);
    const finalized=await a.rpc.send('eth_getBlockByNumber',['finalized',false]);
    let cursor=cp.cursor,from=cp.height;
    if(cp.height>=p.startHeight) {
      const head=await a.rpc.send('eth_getBlockByNumber',['0x'+cp.height.toString(16),false]);
      requireThat(head,'block_unavailable',503);
      if(head.hash!==cp.canonical_block_hash) {
        if(cp.height<=cp.finalized_height)return p.halt('finalized_mismatch');
        let ancestor=cp.height-1;
        for(;ancestor>=p.startHeight;ancestor--) {
          const known=p.db.get('SELECT * FROM projection_blocks WHERE height=?',ancestor),canonical=await a.rpc.send('eth_getBlockByNumber',['0x'+ancestor.toString(16),false]);
          requireThat(known&&canonical,'block_unavailable',503);if(known.hash===canonical.hash)break;
          if(known?.finalized || ancestor<=cp.finalized_height)return p.halt('finalized_mismatch');
        }
        if(ancestor<cp.finalized_height)return p.halt('finalized_mismatch');
        from=ancestor+1;cursor=encodePositionCursor420({blockNumber:String(ancestor),txIndex:100000,logIndex:100000});
      }
    } else {from=p.startHeight;cursor=encodePositionCursor420({blockNumber:String(p.startHeight-1),txIndex:100000,logIndex:100000});}
    const batch=await this.stream.protocolEvents(BigInt(p.chainId),cursor?{cursor}:{ });
    requireThat(finalized&&/^0x[0-9a-f]+$/i.test(finalized.number),'finality_unavailable',503);
    const finalizedHeight=Number(BigInt(finalized.number));requireThat(Number.isSafeInteger(finalizedHeight)&&finalizedHeight>=cp.finalized_height,'finality_regression',503);
    const exhausted=batch.nextCursor===null;
    requireThat(exhausted||batch.events.length>0&&batch.nextCursor!==cursor,'indexer_cursor_stalled',503);
    const streamEvents=batch.events;
    let previous=null;for(const e of streamEvents){const p=e.provenance,position=[Number(p.blockNumber),p.transactionIndex,p.logIndex];requireThat(p.chainId===this.projection.chainId&&e.protocol==='420Market'&&Number.isSafeInteger(position[0])&&position[0]>=this.projection.startHeight&&position.slice(1).every(n=>Number.isSafeInteger(n)&&n>=0&&n<=100000)&&(!previous||position[0]>previous[0]||position[0]===previous[0]&&(position[1]>previous[1]||position[1]===previous[1]&&position[2]>previous[2])),'indexer_position',503);previous=position;}
    if(streamEvents.length)from=Math.min(from,Number(streamEvents[0].provenance.blockNumber));
    // Revisit the first not-yet-finalized block to promote older rows, not just the tail.
    if(cp.finalized_height<Math.min(cp.height,finalizedHeight))from=Math.min(from,cp.finalized_height+1);
    const last=streamEvents.at(-1),end=exhausted?Math.max(from,finalizedHeight,last?Number(last.provenance.blockNumber):0):Math.max(from,Number(last.provenance.blockNumber));
    batch.events=streamEvents.filter(e=>Object.hasOwn(marketTopics,e.eventName));
    const headers=[];
    const boundedEnd=Math.min(end,from+255);
    for(let height=from;height<=boundedEnd;height++) {
      const block=await a.rpc.send('eth_getBlockByNumber',['0x'+height.toString(16),false]);requireThat(block,'block_unavailable',503);
      headers.push({height,hash:block.hash,parentHash:block.parentHash,finalized:height<=Number(BigInt(finalized.number))});
    }
    if(end>boundedEnd){batch.events=batch.events.filter(e=>Number(e.provenance.blockNumber)<=boundedEnd);const tail=streamEvents.filter(e=>Number(e.provenance.blockNumber)<=boundedEnd).at(-1);batch.nextCursor=tail?encodePositionCursor420({blockNumber:tail.provenance.blockNumber,txIndex:tail.provenance.transactionIndex,logIndex:tail.provenance.logIndex}):from<cp.height?cursor:encodePositionCursor420({blockNumber:String(boundedEnd),txIndex:100000,logIndex:100000});}
    else if(exhausted){batch.nextCursor=last?encodePositionCursor420({blockNumber:last.provenance.blockNumber,txIndex:last.provenance.transactionIndex,logIndex:last.provenance.logIndex}):cursor;}
    batch.caughtUp=exhausted&&end<=boundedEnd;
    return p.ingest(batch,headers);
  }
}
