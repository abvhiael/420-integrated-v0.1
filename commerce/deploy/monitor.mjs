import {pathToFileURL} from 'node:url';
// An operator supplies only the public origin and expected chain. No credentials.
export async function probeHealth(env=process.env,fetcher=fetch,now=Date.now){
  try{
    const endpoint=env.COMMERCE_PUBLIC_ORIGIN,chain=env.COMMERCE_EXPECTED_CHAIN_ID,url=new URL(endpoint);
    if(url.origin!==endpoint||url.protocol!=='https:'||!(/^[1-9][0-9]*$/).test(chain??''))return false;
    const r=await fetcher(new URL('/v1/health',url),{redirect:'error',signal:AbortSignal.timeout(10000),headers:{Accept:'application/json'}});
    if(!r.ok||!r.body)return false;
    const reader=r.body.getReader(),chunks=[];let size=0;
    try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>16384)return false;chunks.push(Buffer.from(value));}}
    finally{await reader.cancel().catch(()=>{});reader.releaseLock();}
    const d=JSON.parse(Buffer.concat(chunks).toString('utf8')).data,clock=now();
    return !!(d&&d.chainId===chain&&d.authoritative===false&&d.state==='ready'&&Number.isSafeInteger(d.updatedAt)&&clock-d.updatedAt<=120000&&d.updatedAt<=clock+5000);
  }catch{return false;}
}
if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href){
  if(await probeHealth())console.log(JSON.stringify({event:'commerce_health_ready',state:'ready'}));
  else{console.error(JSON.stringify({event:'commerce_health_alert',state:'unavailable_or_degraded'}));process.exitCode=1;}
}
