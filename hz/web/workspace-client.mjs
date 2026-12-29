// Exact operation-bound owner proof; no long-lived bearer or browser storage.
const canonical=v=>Array.isArray(v)?v.map(canonical):v&&typeof v==="object"?Object.fromEntries(Object.keys(v).sort().map(k=>[k,canonical(v[k])])):v;
export async function digest420(v){return Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",new TextEncoder().encode(JSON.stringify(canonical(v))))),b=>b.toString(16).padStart(2,"0")).join("")}
const token=s=>typeof s==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(s);
const addr=s=>typeof s==="string"&&/^0x[0-9a-f]{40}$/.test(s);
const hash=s=>typeof s==="string"&&/^0x[0-9a-f]{64}$/.test(s);
export async function createWorkspaceClient420({config,wallet,fetcher=fetch,now=Date.now}){
 if(!Number.isSafeInteger(config?.chainId)||!token(config.networkId)||!hash(config.serviceId)||!config.serviceOrigin||typeof wallet?.connect!=="function"||typeof wallet?.signMessage!=="function")throw Error("Verified Wallet and service configuration required");
 const endpoint=new URL(config.serviceOrigin,globalThis.location?.href??"https://hz.420integrated.org");
 if(endpoint.protocol!=="https:"&&!(config.qualification===true&&endpoint.protocol==="http:"&&["127.0.0.1","localhost"].includes(endpoint.hostname))||endpoint.username||endpoint.password||endpoint.search||endpoint.hash)throw Error("Invalid service origin");
 const identity=await wallet.connect({chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId});
 if(!identity||![identity.account,identity.initialOwner,identity.recoveryAuthority,identity.owner].every(addr)||!hash(identity.salt)||!Number.isSafeInteger(identity.epoch)||identity.epoch<1)throw Error("Verified smart-account owner context required");
 const {account,initialOwner,recoveryAuthority,salt,epoch,owner}=identity;
 const controller=new AbortController();
 const ensureActive=()=>{if(controller.signal.aborted)throw Error("Wallet disconnected")};
 const signal=()=>AbortSignal.any([controller.signal,AbortSignal.timeout(30000)]);
 async function authorize(action,materialDigest,resourceRef){
  ensureActive();
  const sessionDigest=await digest420(["420hz-http-owner-session-v1",config.chainId,config.networkId,config.serviceId,action,materialDigest,null]);
  const expiresAt=now()+120000;
  const message="0x"+await digest420(["420hz-owner-authorization-v1",config.chainId,config.networkId,config.serviceId,account,initialOwner,recoveryAuthority,salt,epoch,expiresAt,sessionDigest]);
  const signature=String(await wallet.signMessage({owner,message,operation:action,resourceRef,chainId:config.chainId})).toLowerCase();
  ensureActive();
  if(!/^0x[0-9a-f]{130}$/.test(signature))throw Error("Wallet authorization unavailable");
  const proof={account,initialOwner,recoveryAuthority,salt,epoch,expiresAt,signature};
  return btoa(JSON.stringify({version:1,proof,identity:null})).replaceAll("+","-").replaceAll("/","_").replace(/=+$/,"");
 }
 async function call(domain,operation,resourceRef,payload={},options={}){
  if(!token(domain)||!token(operation)||!token(resourceRef))throw Error("Invalid workspace operation");
  const idempotencyKey=options.mutation?(options.idempotencyKey??crypto.randomUUID()):null;
  const expectedRevision=options.expectedRevision??null;
  const material={domain,operation,resourceRef,payload,idempotencyKey,expectedRevision,sourceCheckpoint:null,capabilityRef:null,deadline:null,chainId:config.chainId,networkId:config.networkId,audience:config.serviceId};
  const materialDigest=await digest420(material);
  const bearer=await authorize(domain+":"+operation,materialDigest,resourceRef);
  const requestId=crypto.randomUUID();
  const body={schemaVersion:1,requestId,domain,operation,resourceRef,payload,actorRef:account,chainId:config.chainId,networkId:config.networkId,...(idempotencyKey?{idempotencyKey}:{}),...(expectedRevision?{expectedRevision}:{})};
  const response=await fetcher(new URL("/v1/"+domain+"/"+operation,endpoint),{method:"POST",headers:{"Content-Type":"application/json","Authorization":"Bearer "+bearer},body:JSON.stringify(body),cache:"no-store",credentials:"omit",redirect:"error",referrerPolicy:"no-referrer",signal:signal()});
  const result=await response.json();ensureActive();
  if(result.requestId!==requestId||result.schemaVersion!==1||result.source!=="420hz:"+domain||result.sourceVersion!=="1"||(!response.ok&&!(result.status==="FAILED"&&(result.data?.jobId||domain==="publication"&&result.data?.requestId)))||!["OK","ACCEPTED","PENDING","FAILED"].includes(result.status))throw Error(result.error??"Workspace request rejected");
  return result.data;
 }
 async function playback(method,path,range=null){
  const open=/^\/playback\/[1-9]\d{0,77}\/[1-9]\d{0,77}$/.test(path),m=/^\/session\/[0-9a-f]{64}\/(media|finish|terminate)$/.exec(path);
  const op=open&&method==="POST"?"open":m&&(m[1]==="media"?method==="GET":method==="POST")?m[1]:null;
  if(!op||op!=="media"&&range!==null||range!==null&&!/^bytes=\d{1,12}-\d{1,12}$/.test(range))throw Error("Invalid playback request");
  const digest=await digest420(["420hz-playback-request-v1",config.chainId,config.networkId,config.serviceId,method,path,range]);
  const bearer=await authorize("playback:"+op,digest,path);
  const response=await fetcher(new URL(path,endpoint),{method,headers:{Authorization:"Bearer "+bearer,...(range?{Range:range}:{})},cache:"no-store",credentials:"omit",redirect:"error",referrerPolicy:"no-referrer",signal:signal()});
  ensureActive();if(!response.ok)throw Error("Playback request rejected ("+response.status+")");return response;
 }
 return Object.freeze({account,call,playback,disconnect:()=>controller.abort()});
}

// Existing 420 Wallet EIP-1193 personal_sign approval path; server verifies
// factory derivation, ERC-1271 signature and current authorization epoch.
export function createEip1193OwnerWallet420(provider,readContext){
 if(typeof provider?.request!=="function"||typeof readContext!=="function")return null;
 return Object.freeze({
  on:(event,fn)=>provider.on?.(event,fn),
  async connect(config){
   const chain=await provider.request({method:"eth_chainId"});if(BigInt(chain)!==BigInt(config.chainId))throw Error("Wrong Wallet network");
   const accounts=await provider.request({method:"eth_requestAccounts"});if(!Array.isArray(accounts)||!addr(String(accounts[0]).toLowerCase()))throw Error("Wallet account unavailable");
   const context=readContext();return {...context,owner:String(accounts[0]).toLowerCase()};
  },
  async signMessage({message,owner,chainId}){
   if(BigInt(await provider.request({method:"eth_chainId"}))!==BigInt(chainId))throw Error("Wrong Wallet network");
   return provider.request({method:"personal_sign",params:[message,owner]});
  }
 });
}
