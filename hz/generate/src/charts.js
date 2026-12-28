import { createHash } from "node:crypto";
const families=new Set(["TOP_RECORDINGS","TRENDING_RECORDINGS","NEW_RECORDINGS","TOP_ARTISTS","COMMUNITY_FAVORITES"]);
const windows=Object.freeze({DAILY:86400000,WEEKLY:604800000,MONTHLY:2592000000,ALL_TIME:null});
const startFor=(window,end,policy="1")=>window==="ALL_TIME"?0:policy==="1"?end-windows[window]:Math.max(0,end-windows[window]);
const hash=x=>createHash("sha256").update(JSON.stringify(x)).digest("hex");
const validId=x=>typeof x==="string" && /^[A-Za-z0-9][A-Za-z0-9:_-]{0,127}$/.test(x);
const compare=(a,b)=>b.score-a.score||a.id.localeCompare(b.id,"en");
export class Charts420 {
 constructor({recording,creator,policyVersion="1",qualification,verifyCheckpoint=null,production=false}={}){
  if(typeof recording!=="function"||typeof creator!=="function")throw Error("SOURCE_REQUIRED");
  if(!["1","2"].includes(policyVersion))throw Error("UNSUPPORTED_POLICY");
  this.policyVersion=policyVersion;
  if(production&&(typeof qualification!=="function"||typeof verifyCheckpoint!=="function"))throw Error("PRODUCTION_CHART_AUTHORITIES_REQUIRED");
  this.production=production;this.recording=recording;this.creator=creator;this.qualification=qualification;this.verifyCheckpoint=verifyCheckpoint;
  this.events=new Map();this.history=new Map();
 }
 ingest(event){
  if(!event||!validId(event.id)||!validId(event.recordingId)||!Number.isSafeInteger(event.at)||event.at<0||!validId(event.checkpoint))throw Error("INVALID_EVENT");
  if(!["RAW_PLAY","QUALIFIED_PLAY","DISTINCT_LISTENER","PUBLIC_FAVORITE","PUBLIC_PLAYLIST_ADD","PUBLIC_FOLLOW","PUBLIC_SHARE","AWARD_VOTE","SEARCH_CLICK","GENERATE_COUNT"].includes(event.signal))throw Error("UNKNOWN_SIGNAL");
  if(event.signal==="QUALIFIED_PLAY"){
   // Trusted ingest adapter MUST supply a positive cryptographic/source qualification result.
   // No client-asserted booleans or RAW_PLAY can become QUALIFIED_PLAY.
   if(typeof this.qualification!=="function"||this.qualification(event)!==true)throw Error("UNVERIFIED_QUALIFICATION");
   if(!validId(event.listenerToken))throw Error("MISSING_PRIVACY_TOKEN");
   if(event.actorAccount&&event.sourceOwner&&event.actorAccount===event.sourceOwner)throw Error("SELF_INFLATION");
  }
  const committed={id:event.id,recordingId:event.recordingId,signal:event.signal,at:event.at,checkpoint:event.checkpoint,listenerToken:event.listenerToken||null,public:event.public===true,fixture:event.fixture===true};
  const previous=this.events.get(event.id);
  if(previous){if(hash(previous)!==hash(committed))throw Error("REPLAY_CONFLICT");return false;}
  this.events.set(event.id,committed);return true;
 }
 eligible(id){const r=this.recording(id);return r&&r.status==="PUBLISHED"&&r.visibility==="PUBLIC"&&!r.rightsBlocked&&!r.deleted&&validId(r.creatorId)?r:null;}
 discover({genre,mood,disclosure,category,newOnly=false,asOf=Date.now()}={}){
  if(typeof this.recording.list!=="function")throw Error("DISCOVERY_SOURCE_REQUIRED");
  if(!Number.isSafeInteger(asOf))throw Error("INVALID_TIME");
  return this.recording.list().filter(x=>this.eligible(x.id)&&(!genre||x.genre===genre)&&(!mood||x.mood===mood)&&(!disclosure||x.disclosure===disclosure)&&(!category||x.category===category)&&(!newOnly||(x.publishedAt<=asOf&&x.publishedAt>asOf-windows.MONTHLY))).sort((a,b)=>b.publishedAt-a.publishedAt||a.id.localeCompare(b.id,"en")).map(x=>({id:x.id,creatorId:x.creatorId,publishedAt:x.publishedAt,genre:x.genre,mood:x.mood,disclosure:x.disclosure,category:x.category}));
 }
 snapshot({family="TOP_RECORDINGS",window="WEEKLY",windowEnd,checkpoint,stale=false,sourceFinal=true,sourceReady=true,inputCommitment=null}={}){
  if(!families.has(family)||!Object.hasOwn(windows,window)||this.policyVersion==="1"&&window==="ALL_TIME"||!Number.isSafeInteger(windowEnd)||windowEnd<0||!validId(checkpoint))throw Error("INVALID_SNAPSHOT");
  if(!sourceFinal||!sourceReady||stale||this.verifyCheckpoint&&this.verifyCheckpoint(checkpoint)!==true)throw Error("STALE_SOURCE");
  const start=startFor(window,windowEnd,this.policyVersion),count=new Map(),listeners=new Map(),seenListener=new Set();
  const records=[...this.events.values()].sort((a,b)=>a.id.localeCompare(b.id,"en"));
  for(const e of records){
   if(e.at<start||e.at>=windowEnd||e.fixture||!e.public||e.checkpoint!==checkpoint)continue;
   const r=this.eligible(e.recordingId);if(!r)continue;
   if(e.signal!=="QUALIFIED_PLAY")continue; // No score conversion for RAW_PLAY, AwardVote, follows, shares or private signals.
   const key=JSON.stringify([e.recordingId,e.listenerToken,window]);
   // Conservative V1 abuse cap: only one qualified play per listener/recording/window.
   if(seenListener.has(key))continue;seenListener.add(key);
   count.set(e.recordingId,(count.get(e.recordingId)||0)+1);
   listeners.set(e.recordingId,(listeners.get(e.recordingId)||0)+1);
  }
  let rows=[];
  if(family==="TRENDING_RECORDINGS"&&this.policyVersion==="2"){
   // A bounded comparison of equal recent/prior halves; ALL_TIME trending
   // uses only the most recent 30 days. Scores use only qualified listeners.
   const lower=Math.max(0,window==="ALL_TIME"?windowEnd-windows.MONTHLY:start),mid=Math.floor((lower+windowEnd)/2),recent=new Map(),prior=new Map();
   for(const e of records){if(e.at<lower||e.at>=windowEnd||e.fixture||!e.public||e.checkpoint!==checkpoint||e.signal!=="QUALIFIED_PLAY"||!this.eligible(e.recordingId))continue;const m=e.at>=mid?recent:prior;if(!m.has(e.recordingId))m.set(e.recordingId,new Set());m.get(e.recordingId).add(e.listenerToken)}
   rows=[...recent].map(([id,a])=>({id,score:2*Math.max(0,a.size-(prior.get(id)?.size??0)),recentDistinctListeners:a.size,priorDistinctListeners:prior.get(id)?.size??0})).filter(r=>r.score>0).sort(compare);
  }else if(family==="NEW_RECORDINGS"){
   rows=this.discover({asOf:windowEnd}).filter(r=>r.publishedAt>=start&&r.publishedAt<windowEnd).map(r=>({id:r.id,score:0,publishedAt:r.publishedAt})).sort((a,b)=>b.publishedAt-a.publishedAt||a.id.localeCompare(b.id,"en"));
  }else if(family==="TOP_ARTISTS"){
   const totals=new Map(),artistListeners=new Map();
   for(const [id,n] of count){const r=this.eligible(id);if(r&&this.creator(r.creatorId)?.visibility==="PUBLIC")totals.set(r.creatorId,(totals.get(r.creatorId)||0)+n);}
   for(const e of records){if(e.at<start||e.at>=windowEnd||e.fixture||!e.public||e.checkpoint!==checkpoint||e.signal!=="QUALIFIED_PLAY")continue;const r=this.eligible(e.recordingId);if(!r||!totals.has(r.creatorId))continue;if(!artistListeners.has(r.creatorId))artistListeners.set(r.creatorId,new Set());artistListeners.get(r.creatorId).add(e.listenerToken)}
   rows=[...totals].map(([id,n])=>({id,score:this.policyVersion==="1"?2*n:n+(artistListeners.get(id)?.size??0)})).sort(compare);
  }else if(family==="COMMUNITY_FAVORITES"){
   // V1 favorite weight is zero: present eligible public recordings without fabricating favoriting.
   rows=this.policyVersion==="2"?[]:[...count].map(([id])=>({id,score:0})).sort(compare);
  }else {
   rows=[...count].map(([id,n])=>({id,score:n+(listeners.get(id)||0),qualifiedPlays:n,distinctListeners:listeners.get(id)||0})).sort(compare);
  }
  rows=rows.map((r,i)=>({...r,rank:i+1}));
  const base={family,policyVersion:this.policyVersion,window,windowStart:start,windowEnd,checkpoint,rows,stale:false,...(inputCommitment?{inputCommitment}:{})};
  const resultCommitment=hash(base);const snap={...base,resultCommitment};
  const key=JSON.stringify([...(this.policyVersion==="2"?["2"]:[]),family,window,start,windowEnd,checkpoint]),old=this.history.get(key)||[];
  const related=this.policyVersion==="2"?[...this.history.values()].flat().filter(x=>x.policyVersion==="2"&&x.family===family&&x.window===window&&x.windowStart===start&&x.windowEnd===windowEnd):[];
  // Link immutable V2 revisions even when a correction restores earlier bytes.
  const referenced=new Set(related.map(x=>x.supersedesSnapshotId).filter(Boolean)),tips=related.filter(x=>!referenced.has(x.snapshotId));
  if(this.policyVersion==="2"&&tips.length>1)throw Error("CHART_HISTORY_FORK");
  const predecessor=this.policyVersion==="2"?tips[0]:old.at(-1);
  if(predecessor?.resultCommitment===resultCommitment)return structuredClone(predecessor);
  const final={...snap,supersedes:predecessor?.resultCommitment||null,...(this.policyVersion==="2"?{supersedesSnapshotId:predecessor?.snapshotId??null,snapshotId:hash([resultCommitment,predecessor?.snapshotId??null])}:{})};
  this.history.set(key,[...old,final]);return structuredClone(final);
 }
 historyFor({family,window,windowEnd,checkpoint}){return structuredClone(this.history.get(JSON.stringify([...(this.policyVersion==="2"?["2"]:[]),family,window,startFor(window,windowEnd,this.policyVersion),windowEnd,checkpoint]))||[]);}
}

// Exact finalized input batches, not mutable client events, are authoritative
// inputs to production charts. The history map contains immutable outputs;
// source batches in the encrypted runtime can reproduce historical bytes.
export function canonicalChartView420(batch,{history=new Map()}={}){
 if(!batch||!validId(batch.checkpoint)||!Number.isSafeInteger(batch.asOf)||batch.asOf<0||!Array.isArray(batch.records)||!Array.isArray(batch.artists)||!Array.isArray(batch.events)||batch.policyVersion!=="2"||batch.inputCommitment!==hash([batch.policyVersion,batch.checkpoint,batch.asOf,batch.records,batch.artists,batch.events]))throw Error("CHART_INPUT_INTEGRITY");
 const recordingMap=new Map(batch.records.map(r=>[r.id,r])),artists=new Map(batch.artists.map(r=>[r.id,r])),eventMap=new Map(batch.events.map(e=>[e.id,e]));
 if(recordingMap.size!==batch.records.length||artists.size!==batch.artists.length||eventMap.size!==batch.events.length||batch.events.some(e=>e.signal!=="QUALIFIED_PLAY"||e.checkpoint!==batch.checkpoint||e.public!==true||e.fixture!==false||e.at>batch.asOf||!recordingMap.has(e.recordingId))||batch.records.some(r=>!artists.has(r.creatorId)||r.publishedAt>batch.asOf))throw Error("CHART_INPUT_INTEGRITY");
 const recording=id=>recordingMap.get(id);recording.list=()=>batch.records;
 const engine=new Charts420({recording,creator:id=>artists.get(id),policyVersion:"2",production:true,qualification:e=>eventMap.has(e.id)&&hash(eventMap.get(e.id))===hash(e),verifyCheckpoint:cp=>cp===batch.checkpoint});
 engine.history=history;for(const e of batch.events)engine.ingest(e);
 return Object.freeze({
  discover:filters=>engine.discover({...filters,asOf:batch.asOf}),
  snapshot:({family="TOP_RECORDINGS",window="WEEKLY",windowEnd=null}={})=>{
   // The cutoff is UTC and cannot be advanced beyond finalized source time.
   // Daily/weekly/monthly are trailing exact durations, aligned to UTC day
   // boundaries; ALL_TIME is bounded by the finalized source checkpoint.
   const cutoff=windowEnd??(window==="ALL_TIME"?batch.asOf+1:Math.floor(batch.asOf/86400000)*86400000);
   if(!Object.hasOwn(windows,window)||!families.has(family)||!Number.isSafeInteger(cutoff)||cutoff<0||cutoff>batch.asOf+1||window!=="ALL_TIME"&&cutoff%86400000!==0)throw Error("INVALID_SNAPSHOT");
   return engine.snapshot({family,window,windowEnd:cutoff,checkpoint:batch.checkpoint,inputCommitment:batch.inputCommitment});
  }
 });
}
