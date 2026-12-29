// Operator-configured HTTPS destinations only; pin a vetted DNS resolution to
// the actual TLS socket. No redirects, decompression, or untrusted host override.
import {lookup as dnsLookup} from "node:dns/promises";
import {isIP} from "node:net";
import {request as httpsRequest} from "node:https";
import {Readable} from "node:stream";
const fail=()=>{throw Object.assign(Error("OUTBOUND_DENIED"),{status:503,code:"DEPENDENCY_UNAVAILABLE"})};
export function publicAddress420(addr){
 const v=isIP(addr);
 if(v===4){
  const [a,b,c]=addr.split(".").map(Number);
  return !(a===0||a===10||a===127||a>=224||a===100&&b>=64&&b<=127||a===169&&b===254||a===172&&b>=16&&b<=31||a===192&&(b===0||b===168||b===88&&c===99)||a===198&&(b===18||b===19||b===51&&c===100)||a===203&&b===0&&c===113);
 }
 if(v===6){
  const [first,second]=addr.toLowerCase().split(":").map(x=>parseInt(x,16));
  return first>=0x2000&&first<=0x3fff&&first!==0x2002&&!(first===0x2001&&((second||0)<0x200||second===0xdb8))&&first!==0x3fff;
 }
 return false;
}
export async function resolvePublic420(host,resolver=dnsLookup){
 if(typeof host!=="string"||!host||host.endsWith(".local")||host.endsWith(".internal")||host==="localhost")fail();
 if(isIP(host)){if(!publicAddress420(host))fail();return {address:host,family:isIP(host)}}
 const records=await resolver(host,{all:true,verbatim:true});
 if(!Array.isArray(records)||!records.length||records.length>32||records.some(x=>!publicAddress420(x.address)||x.family!==isIP(x.address)))fail();
 return records.find(x=>x.family===4)??records[0];
}
export async function safeFetch420(value,options={}){
 let url;try{url=new URL(value)}catch{fail()}
 if(url.protocol!=="https:"||url.username||url.password||url.hash||url.href.length>8192||options.redirect!=="error"||!["GET","POST"].includes(options.method??"GET"))fail();
 const host=url.hostname.replace(/^\[|\]$/g,""),signal=options.signal??AbortSignal.timeout(5000);
 signal.throwIfAborted();
 let abort;const abortPromise=new Promise((_,reject)=>{abort=()=>reject(signal.reason);signal.addEventListener("abort",abort,{once:true})});
 let pinned;try{pinned=await Promise.race([resolvePublic420(host),abortPromise])}finally{signal.removeEventListener("abort",abort)}
 signal.throwIfAborted();
 const headers=new Headers(options.headers);
 for(const k of ["host","connection","transfer-encoding","content-length","proxy-authorization","upgrade"])if(headers.has(k))fail();
 headers.set("accept-encoding","identity");
 const body=options.body;
 if(body!==undefined&&(typeof body!=="string"||Buffer.byteLength(body)>16*1024*1024))fail();
 if(body!==undefined)headers.set("content-length",String(Buffer.byteLength(body)));
 return new Promise((resolve,reject)=>{
  const req=httpsRequest(url,{method:options.method??"GET",headers:Object.fromEntries(headers),agent:false,signal,rejectUnauthorized:true,lookup:(_hostname,opts,callback)=>{if(opts.all)callback(null,[pinned]);else callback(null,pinned.address,pinned.family)}},res=>{
   if(res.statusCode>=300&&res.statusCode<400||res.headers["content-encoding"]&&res.headers["content-encoding"]!=="identity"){res.destroy();reject(Error("OUTBOUND_DENIED"));return}
   const status=res.statusCode;
   try{resolve(new Response([204,205].includes(status)?null:Readable.toWeb(res),{status,headers:res.headers}));if([204,205].includes(status))res.resume()}catch(e){res.destroy();reject(e)}
  });
  req.once("error",reject);req.end(body);
 });
}
export async function boundedText420(res,max){
 if(!res.ok||!res.body||!Number.isSafeInteger(max)||max<1)fail();
 const declared=res.headers.get("content-length");if(declared&&(!/^\d+$/.test(declared)||Number(declared)>max)){await res.body.cancel();fail()}
 const reader=res.body.getReader(),chunks=[];let size=0;
 try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>max){await reader.cancel();fail()}chunks.push(Buffer.from(value))}}
 finally{reader.releaseLock()}
 try{return new TextDecoder("utf-8",{fatal:true}).decode(Buffer.concat(chunks,size))}catch{fail()}
}
