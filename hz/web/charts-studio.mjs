// Anonymous, read-only chart presentation. No fallback to sample rankings.
export function mountCharts420(doc=document,{config=globalThis.HZ420_CONFIG,fetcher=fetch}={}){
 const root=doc.querySelector("#charts");if(!root)return null;
 const q=id=>root.querySelector("#chart"+id),element=(tag,value)=>{const e=doc.createElement(tag);e.textContent=value;return e};
 async function call(operation,payload){
  if(!config?.serviceOrigin||!Number.isSafeInteger(config.chainId)||typeof config.networkId!=="string")throw Error("Verified chart service unavailable");
  const url=new URL(config.serviceOrigin,globalThis.location?.href??"https://hz.420integrated.org");
  if(url.protocol!=="https:"&&!(config.qualification===true&&url.protocol==="http:"&&["localhost","127.0.0.1"].includes(url.hostname))||url.username||url.password||url.search||url.hash)throw Error("Invalid service origin");
  const requestId=crypto.randomUUID(),r=await fetcher(new URL("/v1/charts/"+operation,url),{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({schemaVersion:1,requestId,domain:"charts",operation,resourceRef:"catalog",payload,chainId:config.chainId,networkId:config.networkId}),credentials:"omit",cache:"no-store",redirect:"error",referrerPolicy:"no-referrer",signal:AbortSignal.timeout(30000)}),x=await r.json();
  if(!r.ok||x.schemaVersion!==1||x.requestId!==requestId||x.source!=="420hz:charts"||x.sourceVersion!=="1"||x.status!=="OK"||!/^0x[0-9a-f]{64}$/.test(x.sourceCheckpoint))throw Error("Verified finalized source unavailable");
  return x;
 }
 const clearChart=()=>{q("Rows").replaceChildren();q("Context").textContent=""};
 let chartEpoch=0;
 for(const id of ["Family","Period"])q(id).addEventListener("change",()=>{chartEpoch++;clearChart();q("Status").textContent="Selection changed. Load a finalized chart."});
 q("Refresh").addEventListener("click",async()=>{
  const epoch=++chartEpoch,family=q("Family").value,window=q("Period").value;clearChart();q("Refresh").disabled=true;q("Status").textContent="Checking finalized source...";
  try{
   const response=await call("snapshot",{family,window}),s=response.data;
   if(epoch!==chartEpoch)return;
   if(!s||s.family!==family||s.window!==window||s.policyVersion!=="2"||s.stale!==false||s.checkpoint!==response.sourceCheckpoint||!Array.isArray(s.rows)||!Number.isSafeInteger(s.windowStart)||!Number.isSafeInteger(s.windowEnd)||!(/^[0-9a-f]{64}$/.test(s.resultCommitment))||s.rows.some((x,i)=>x.rank!==i+1||typeof x.id!=="string"||!Number.isSafeInteger(x.score)||x.score<0))throw Error("Invalid chart evidence");
   q("Context").textContent="Policy V"+s.policyVersion+" • "+new Date(s.windowStart).toISOString()+" to "+new Date(s.windowEnd).toISOString()+" UTC • Finalized checkpoint "+s.checkpoint+" • Result "+s.resultCommitment;
   q("Rows").replaceChildren(...s.rows.map(x=>element("li",family==="NEW_RECORDINGS"?"Recording "+x.id+" — "+new Date(x.publishedAt).toISOString():family==="TOP_ARTISTS"?"Artist "+x.id+" — score "+x.score:"Recording "+x.id+" — score "+x.score)));
   q("Status").textContent=s.rows.length?"Finalized chart loaded.":family==="COMMUNITY_FAVORITES"?"Community favorite scoring is not enabled.":"No eligible chart entries.";
  }catch{if(epoch===chartEpoch){clearChart();q("Status").textContent="Chart unavailable: finalized source could not be verified."}}finally{q("Refresh").disabled=false}
 });
 q("Discover").addEventListener("click",async()=>{q("Discover").disabled=true;q("DiscoveryRows").replaceChildren();q("DiscoveryStatus").textContent="Checking finalized source...";
  try{const payload={newOnly:q("NewOnly").checked};for(const k of ["Genre","Mood"]){const v=q(k).value.trim();if(v)payload[k.toLowerCase()]=v}const x=await call("discover",payload);if(!Array.isArray(x.data)||x.data.some(r=>typeof r.id!=="string"||typeof r.creatorId!=="string"))throw Error("Invalid discovery");q("DiscoveryRows").replaceChildren(...x.data.map(r=>element("p","Recording "+r.id+" • Artist "+r.creatorId+(r.genre?" • "+r.genre:""))));q("DiscoveryStatus").textContent=x.data.length?"Verified public recordings • "+x.sourceCheckpoint:"No eligible public recordings."}
  catch{q("DiscoveryRows").replaceChildren();q("DiscoveryStatus").textContent="Discovery unavailable: finalized source could not be verified."}finally{q("Discover").disabled=false}
 });
 return {clear:()=>{chartEpoch++;clearChart();q("DiscoveryRows").replaceChildren()}};
}
if(typeof document!=="undefined"){if(document.readyState==="loading")document.addEventListener("DOMContentLoaded",()=>mountCharts420(),{once:true});else mountCharts420()}
