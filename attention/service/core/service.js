import {AttentionProjection420} from './reducer.js';

export class AttentionProjectionService420 {
  constructor({config,source,clock=Date.now,refreshMs=5000,maxAgeMs=20000}) {
    this.config=config;
    this.upstream=source;
    this.clock=clock;
    this.refreshMs=refreshMs;
    this.maxAgeMs=maxAgeMs;
    this.projection=new AttentionProjection420(config.chainId);
    this.checkpoint=null;
    this.verifiedAt=null;
    this.refreshFailed=false;
    this.generation=0;
    this.inFlight=null;
  }

  rebuild() {
    this.inFlight??=this.refresh().finally(()=>{this.inFlight=null;});
    return this.inFlight;
  }

  async refresh() {
    const started=this.clock();
    try {
      const {checkpoint,events}=await this.upstream.rebuildSnapshot(this.checkpoint);
      if(checkpoint?.chainId!==String(this.config.chainId)||
        !/^\d+$/.test(checkpoint.blockNumber)||!/^0x[0-9a-f]{64}$/i.test(checkpoint.blockHash)){
        throw new Error('invalid Attention checkpoint');
      }
      if(events===null){
        if(this.checkpoint?.blockNumber!==checkpoint.blockNumber||this.checkpoint?.blockHash!==checkpoint.blockHash){
          throw new Error('cannot reuse Attention projection across checkpoints');
        }
      }else{
        this.projection=new AttentionProjection420(this.config.chainId).rebuild(events);
        this.generation++;
      }
      this.checkpoint=checkpoint;
      this.verifiedAt=started;
      this.refreshFailed=false;
    }catch(error){
      this.refreshFailed=true;
      throw error;
    }
  }

  startRefreshing() {
    let timer,stopped=false;
    const refresh=async()=>{
      try{await this.rebuild();}catch{
        // Readiness reports the failure without leaking upstream details.
      }finally{
        if(!stopped)timer=setTimeout(refresh,this.refreshMs);
      }
    };
    void refresh();
    return ()=>{stopped=true;clearTimeout(timer);};
  }

  readiness() {
    const ageMs=this.verifiedAt===null?null:Math.max(0,this.clock()-this.verifiedAt);
    const reason=this.refreshFailed?'upstream_unverified':
      ageMs===null?'checkpoint_unverified':ageMs>=this.maxAgeMs?'checkpoint_stale':null;
    return {ready:reason===null,reason,ageMs,maxAgeMs:this.maxAgeMs,checkpoint:this.checkpoint};
  }

  source() {
    if(!this.readiness().ready)throw new Error('Attention checkpoint unavailable');
    return {...this.checkpoint,chainId:'0x'+BigInt(this.config.chainId).toString(16)};
  }
}

export function projectionEnvelope420(service,data) {
  return {schema:'420-attention-projection-v1',canonical:true,authoritative:false,source:service.source(),...data};
}
