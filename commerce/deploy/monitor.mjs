// External probe for the approved public HTTPS origin. No secrets or wallet state.
const endpoint=process.env.COMMERCE_PUBLIC_ORIGIN,chain=process.env.COMMERCE_EXPECTED_CHAIN_ID;
try{
 const url=new URL(endpoint);if(url.origin!==endpoint||url.protocol!=='https:'||!(/^[1-9][0-9]*$/).test(chain??''))throw Error();
 const r=await fetch(new URL('/v1/health',url),{redirect:'error',signal:AbortSignal.timeout(10000),headers:{Accept:'application/json'}});
 const d=(await r.json()).data;
 if(!r.ok||!d||d.chainId!==chain||d.authoritative!==false||d.state!=='ready'||!Number.isSafeInteger(d.updatedAt)||Date.now()-d.updatedAt>120000||d.updatedAt>Date.now()+5000)throw Error();
 console.log(JSON.stringify({event:'commerce_health_ready',state:'ready'}));
}catch{console.error(JSON.stringify({event:'commerce_health_alert',state:'unavailable_or_degraded'}));process.exitCode=1;}
