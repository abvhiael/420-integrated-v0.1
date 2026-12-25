import { IndexerEventStream420 } from '../../420-indexer/dist/src/event-stream.js';
import { encodePositionCursor420,decodePositionCursor420 } from '../../420-indexer/dist/src/query-layer.js';
import { requireThat } from './security.mjs';
import {marketTopics} from './projection.mjs';
import {boundedJson,approvedOrigin} from './external-projections.mjs';

const boundary=height=>encodePositionCursor420({blockNumber:String(height),txIndex:100000,logIndex:100000});
const position=e=>({blockNumber:BigInt(e.provenance.blockNumber),txIndex:e.provenance.transactionIndex,logIndex:e.provenance.logIndex});
const later=(a,b)=>a.blockNumber>b.blockNumber||a.blockNumber===b.blockNumber&&(a.txIndex>b.txIndex||a.txIndex===b.txIndex&&a.logIndex>b.logIndex);
const equal=(a,b)=>!later(a,b)&&!later(b,a);
// The upstream checkpoint must attest complete indexed coverage; an empty
// event page alone never establishes that an RPC block has been indexed.
export class ProjectionWorker {
  constructor(projection,authority,{indexerUrl,fetcher=fetch}) {
    const base=approvedOrigin(indexerUrl,authority.config.environment);
    this.projection=projection;this.authority=authority;this.busy=false;
    this.read=async(path,params)=>{
      const url=new URL(path,base);for(const [k,v] of Object.entries(params))if(v!==undefined&&v!==null)url.searchParams.set(k,String(v));
      const result=await boundedJson(fetcher,url,4*1024*1024,8000);
      requireThat(result.apiVersion==='v1'&&result.data&&typeof result.data==='object','indexer_schema',503);return result.data;
    };
    this.stream=new IndexerEventStream420({protocolEvents:async(chainId,request)=>{
      const result=await this.read('/v1/protocols/events',{chainId,protocol:'420Market',direction:'asc',limit:200,cursor:request.cursor});
      requireThat(Array.isArray(result.items)&&result.items.length<=200&&(result.nextCursor===null||typeof result.nextCursor==='string'&&result.nextCursor.length<=4096),'indexer_schema',503);return result;
    }});
  }
  async indexerStatus(){
    const s=await this.read('/v1/status',{chainId:this.projection.chainId});
    requireThat(s.chainId===this.projection.chainId&&s.authoritative===false&&typeof s.indexedHead==='string'&&/^(0|[1-9][0-9]*)$/.test(s.indexedHead)&&Number.isSafeInteger(Number(s.indexedHead))&&/^0x[0-9a-f]{64}$/.test(s.indexedHeadHash)&&(!s.runtime||s.runtime.stale===false&&s.runtime.readinessReason===null),'indexer_coverage_unavailable',503);
    const height=Number(s.indexedHead),block=await this.authority.rpc.send('eth_getBlockByNumber',['0x'+height.toString(16),false]);
    requireThat(block?.hash===s.indexedHeadHash,'indexer_checkpoint_mismatch',503);
    return {height,hash:s.indexedHeadHash};
  }
  async syncOnce(){requireThat(!this.busy,'projection_busy',503);this.busy=true;try{return await this.sync();}catch(e){this.projection.db.run('UPDATE projection_checkpoints SET updated_at=0 WHERE chain_id=?',this.projection.chainId);throw e;}finally{this.busy=false;}}
  async sync(){
    const p=this.projection,a=this.authority;
    await a.snapshot();requireThat(p.health().state!=='halted','projection_halted',503);
    const cp=p.db.get('SELECT * FROM projection_checkpoints WHERE chain_id=?',p.chainId);
    const finalized=await a.rpc.send('eth_getBlockByNumber',['finalized',false]);
    requireThat(finalized&&/^0x[0-9a-f]+$/i.test(finalized.number),'finality_unavailable',503);
    const finalizedHeight=Number(BigInt(finalized.number));requireThat(Number.isSafeInteger(finalizedHeight)&&finalizedHeight>=cp.finalized_height,'finality_regression',503);
    let cursor=cp.cursor,from=cp.height,rewound=false;
    if(cp.height>=p.startHeight){
      const head=await a.rpc.send('eth_getBlockByNumber',['0x'+cp.height.toString(16),false]);requireThat(head,'block_unavailable',503);
      if(head.hash!==cp.canonical_block_hash){
        if(cp.height<=cp.finalized_height)return p.halt('finalized_mismatch');
        let ancestor=cp.height-1;
        for(;ancestor>=p.startHeight;ancestor--){
          const known=p.db.get('SELECT * FROM projection_blocks WHERE height=?',ancestor),canonical=await a.rpc.send('eth_getBlockByNumber',['0x'+ancestor.toString(16),false]);
          requireThat(known&&canonical,'block_unavailable',503);if(known.hash===canonical.hash)break;
          if(known.finalized||ancestor<=cp.finalized_height)return p.halt('finalized_mismatch');
        }
        if(ancestor<cp.finalized_height)return p.halt('finalized_mismatch');
        from=ancestor+1;cursor=boundary(ancestor);rewound=true;
      }
    }else{from=p.startHeight;cursor=boundary(p.startHeight-1);}
    const coverage=await this.indexerStatus();
    requireThat(coverage.height>=from&&coverage.height>=cp.finalized_height&&(rewound||coverage.height>=cp.height),'indexer_coverage_unavailable',503);
    const batch=await this.stream.protocolEvents(BigInt(p.chainId),cursor?{cursor}:{});
    const exhausted=batch.nextCursor===null,streamEvents=batch.events;
    requireThat(exhausted||streamEvents.length>0&&batch.nextCursor!==cursor,'indexer_cursor_stalled',503);
    let previous=cursor?decodePositionCursor420(cursor):null;
    for(const e of streamEvents){
      const event=e.provenance;
      requireThat(event.chainId===p.chainId&&e.protocol==='420Market'&&/^(0|[1-9][0-9]*)$/.test(event.blockNumber)&&Number.isSafeInteger(Number(event.blockNumber))&&Number(event.blockNumber)>=p.startHeight&&Number(event.blockNumber)<=coverage.height&&[event.transactionIndex,event.logIndex].every(n=>Number.isSafeInteger(n)&&n>=0&&n<=100000),'indexer_position',503);
      const pos=position(e);requireThat(!previous||later(pos,previous),'indexer_position',503);previous=pos;
    }
    if(!exhausted)requireThat(equal(decodePositionCursor420(batch.nextCursor),previous),'indexer_cursor_mismatch',503);
    // Promote the earlier unfinalized prefix even if the next event is later.
    if(cp.finalized_height<Math.min(cp.height,finalizedHeight))from=Math.min(from,cp.finalized_height+1);
    if(streamEvents.length)from=Math.min(from,Number(streamEvents[0].provenance.blockNumber));
    const last=streamEvents.at(-1),end=exhausted?coverage.height:Math.max(from,Number(last.provenance.blockNumber));
    const boundedEnd=Math.min(end,from+255),headers=[];
    for(let height=from;height<=boundedEnd;height++){
      const block=await a.rpc.send('eth_getBlockByNumber',['0x'+height.toString(16),false]);requireThat(block,'block_unavailable',503);
      headers.push({height,hash:block.hash,parentHash:block.parentHash,finalized:height<=finalizedHeight});
    }
    const tail=streamEvents.filter(e=>Number(e.provenance.blockNumber)<=boundedEnd).at(-1);
    batch.events=streamEvents.filter(e=>Number(e.provenance.blockNumber)<=boundedEnd&&Object.hasOwn(marketTopics,e.eventName));
    const candidate=tail?encodePositionCursor420(position(tail)):cursor;
    if((end>boundedEnd||exhausted)&&(!tail||Number(tail.provenance.blockNumber)<boundedEnd)&&(!candidate||decodePositionCursor420(candidate).blockNumber<BigInt(boundedEnd))){
      const edge=boundary(boundedEnd);batch.nextCursor=candidate&&later(decodePositionCursor420(candidate),decodePositionCursor420(edge))?candidate:edge;
    }else if(exhausted||end>boundedEnd)batch.nextCursor=candidate;
    // Do not advance over omitted events when an upstream checkpoint changes mid-read.
    const after=await this.indexerStatus();
    requireThat(after.height===coverage.height&&after.hash===coverage.hash,'indexer_snapshot_changed',503);
    batch.caughtUp=exhausted&&end<=boundedEnd&&coverage.height>=finalizedHeight;
    return p.ingest(batch,headers);
  }
}
