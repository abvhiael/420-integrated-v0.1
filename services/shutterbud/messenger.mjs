export const sbCrypto = (() => {
 const bytes = v => Uint8Array.from(atob(v), c=>c.charCodeAt(0));
 const b64 = v => btoa(String.fromCharCode(...new Uint8Array(v)));
 const utf = v => new TextEncoder().encode(v);
 const id = () => crypto.randomUUID();
 const aad = (scope, envelope) => utf(JSON.stringify(["sb-messenger-v1",scope,envelope.device,envelope.recipient_device,envelope.message_id,envelope.sender_revision,envelope.recipient_revision]));
 async function keyPair(){return crypto.subtle.generateKey({name:"ECDH",namedCurve:"P-256"},false,["deriveBits"]);}
 async function publicKey(pair){return b64(await crypto.subtle.exportKey("raw",pair.publicKey));}
 async function key(privateKey,peer,scope,envelope){
   const p=await crypto.subtle.importKey("raw",bytes(peer),{name:"ECDH",namedCurve:"P-256"},false,[]);
   const shared=await crypto.subtle.deriveBits({name:"ECDH",public:p},privateKey,256);
   const material=await crypto.subtle.importKey("raw",shared,"HKDF",false,["deriveKey"]);
   return crypto.subtle.deriveKey({name:"HKDF",hash:"SHA-256",salt:utf("420Messenger/ShutterBud/v1"),info:aad(scope,envelope)},material,{name:"AES-GCM",length:256},false,["encrypt","decrypt"]);
 }
 async function encrypt(privateKey,peer,scope,envelope,body){
   const plain=utf(body);if(!plain.length||plain.length>36848)throw Error("Message length is invalid.");
   const iv=crypto.getRandomValues(new Uint8Array(12));
   const ciphertext=await crypto.subtle.encrypt({name:"AES-GCM",iv,additionalData:aad(scope,envelope)},await key(privateKey,peer,scope,envelope),plain);
   return {...envelope,iv:b64(iv),ciphertext:b64(ciphertext)};
 }
 async function decrypt(privateKey,peer,scope,envelope){
   const plain=await crypto.subtle.decrypt({name:"AES-GCM",iv:bytes(envelope.iv),additionalData:aad(scope,envelope)},await key(privateKey,peer,scope,envelope),bytes(envelope.ciphertext));
   return new TextDecoder("utf-8",{fatal:true}).decode(plain);
 }
 async function store(scope,mutate){
   const db=await new Promise((resolve,reject)=>{const r=indexedDB.open("shutterbud-encrypted-device-v1",1);r.onupgradeneeded=()=>r.result.createObjectStore("devices");r.onsuccess=()=>resolve(r.result);r.onerror=()=>reject(Error("Device storage unavailable."));});
   try{return await new Promise((resolve,reject)=>{const tx=db.transaction("devices",mutate?"readwrite":"readonly");const s=tx.objectStore("devices");let value;const r=s.get(scope);r.onsuccess=()=>{value=mutate?mutate(r.result):r.result;if(mutate){if(value===null)s.delete(scope);else s.put(value,scope);}};tx.oncomplete=()=>resolve(value);tx.onabort=tx.onerror=()=>reject(Error("Device storage failed."));});}finally{db.close();}
 }
 async function possession(privateKey,server,message){
   const pub=await crypto.subtle.importKey("raw",bytes(server),{name:"ECDH",namedCurve:"P-256"},false,[]);
   const secret=await crypto.subtle.deriveBits({name:"ECDH",public:pub},privateKey,256);
   const source=await crypto.subtle.importKey("raw",secret,"HKDF",false,["deriveKey"]);
   const mac=await crypto.subtle.deriveKey({name:"HKDF",hash:"SHA-256",salt:utf("420Messenger/BnB/device/v1"),info:utf("proof")},source,{name:"HMAC",hash:"SHA-256",length:256},false,["sign"]);
   return b64(await crypto.subtle.sign("HMAC",mac,utf(message)));
 }
 // Attachment metadata and bytes are inside the authenticated ciphertext.
 // Larger files use independently authenticated bounded chunks, with metadata encrypted.
 const attachmentPrefix="shutterbud:attachment:v1:";
 function attachment(name,data){
   if(typeof name!=="string"||!name.length||name.length>255||/[\\/\x00-\x1f\x7f]/.test(name))throw Error("Invalid attachment name.");
   const raw=new Uint8Array(data);
   if(!raw.length||raw.length>24576)throw Error("Attachment must be 1–24576 bytes.");
   const value=attachmentPrefix+JSON.stringify({name,data:b64(raw)});
   if(utf(value).length>36848)throw Error("Attachment exceeds encrypted envelope limit.");
   return value;
 }
 function parseAttachment(value){
   if(!value.startsWith(attachmentPrefix))return null;
   try{
     const item=JSON.parse(value.slice(attachmentPrefix.length));
     if(Object.keys(item).sort().join(",")!=="data,name"||typeof item.data!=="string")return null;
     const raw=bytes(item.data);
     if(attachment(item.name,raw)!==value)return null;
     return {name:item.name,data:raw};
   }catch{return null;}
 }
 const chunkPrefix="shutterbud:attachment:v2:", chunkSize=24576, maxAttachment=1024*1024;
 const digestHex=async raw=>Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256",raw)),b=>b.toString(16).padStart(2,"0")).join("");
 async function attachmentParts(name,data){
   const raw=new Uint8Array(data);
   if(!raw.length||raw.length>maxAttachment)throw Error("Attachment exceeds 1 MiB.");
   if(raw.length<=chunkSize)return [attachment(name,raw)];
   attachment(name,raw.subarray(0,1)); // Validate the name with the legacy policy.
   const transfer=id(),sha256=await digestHex(raw),count=Math.ceil(raw.length/chunkSize);
   return Array.from({length:count},(_,index)=>chunkPrefix+JSON.stringify({
     transfer,name,size:raw.length,sha256,index,count,data:b64(raw.subarray(index*chunkSize,(index+1)*chunkSize))
   }));
 }
 function parseChunk(value){
   if(!value.startsWith(chunkPrefix))return null;
   const c=JSON.parse(value.slice(chunkPrefix.length));
   if(Object.keys(c).sort().join(",")!=="count,data,index,name,sha256,size,transfer"||
      typeof c.transfer!=="string"||!/^[a-f0-9-]{36}$/.test(c.transfer)||
      typeof c.sha256!=="string"||!/^[a-f0-9]{64}$/.test(c.sha256)||
      !Number.isSafeInteger(c.size)||c.size<=chunkSize||c.size>maxAttachment||
      c.count!==Math.ceil(c.size/chunkSize)||!Number.isSafeInteger(c.index)||
      c.index<0||c.index>=c.count||typeof c.data!=="string"||c.data.length>32768)throw Error("Invalid attachment chunk.");
   const raw=bytes(c.data);
   if(raw.length!==Math.min(chunkSize,c.size-c.index*chunkSize)||b64(raw)!==c.data)throw Error("Invalid attachment chunk length.");
   attachment(c.name,raw.subarray(0,1));
   return {...c,data:raw};
 }
 async function assembleChunks(chunks){
   const first=chunks[0];
   if(!first)return null;
   const result=new Uint8Array(first.size),seen=new Set();
   for(const c of chunks){
     if(["transfer","name","size","sha256","count"].some(k=>c[k]!==first[k])||seen.has(c.index))throw Error("Conflicting attachment chunks.");
     seen.add(c.index);result.set(c.data,c.index*chunkSize);
   }
   if(seen.size!==first.count)return null;
   if(await digestHex(result)!==first.sha256)throw Error("Attachment integrity failed.");
   return {name:first.name,data:result};
 }
 return {id,keyPair,publicKey,encrypt,decrypt,store,possession,attachment,parseAttachment,attachmentParts,parseChunk,assembleChunks,maxAttachment};
})();
function messengerHandoff(requestId){
 const panel=document.createElement("section"), status=document.createElement("p");
 panel.className="encrypted-conversation";panel.dataset.requestId=requestId;
 panel.setAttribute("aria-label","Encrypted conversation");
 status.setAttribute("role","status");status.dataset.messengerStatus="true";
 const open=document.createElement("button");open.type="button";open.textContent="Open encrypted Messenger conversation";
 panel.append(open,status);
 open.addEventListener("click",async()=>{
  open.disabled=true;
  try{
   const route="/api/v1/messages/"+encodeURIComponent(requestId)+"/";
   const response=await fetch(route+"authorization",{headers:{"Content-Type":"application/json"},credentials:"same-origin",cache:"no-store"});
   if(!response.ok)throw Error("Encrypted Messenger is unavailable or not authorized.");
   const ctx=await response.json();
   if(!panel.isConnected)throw Error("Session ended.");
   if(ctx.schema!=="shutterbud-messenger-context/v1"||ctx.context_id!==requestId||typeof ctx.actor_subject!=="string"||typeof ctx.peer_subject!=="string")throw Error("Invalid Messenger context.");
   const scope=JSON.stringify([ctx.actor_subject,ctx.chain_id]);
   panel.style.overflowWrap="anywhere";
   panel.style.minWidth="0";
   let device=await sbCrypto.store(scope);
   if(!device){
     const prior=await sbCrypto.store(JSON.stringify([ctx.actor_subject,requestId]));
     if(prior)device=await sbCrypto.store(scope,old=>old||{...prior,pendingContext:prior.pending?requestId:null});
   }
   const controls=document.createElement("div"), messages=document.createElement("div");
   const field=(label,type)=>{const l=document.createElement("label"),v=document.createElement(type==="textarea"?"textarea":"input");if(type!=="textarea")v.type=type;l.textContent=label;l.append(v);controls.append(l);return v;};
   // Prefer the packaged 420Wallet EIP-6963 announcement, including when another wallet owns window.ethereum.
   let wallet=null;
   const discover=event=>{const candidate=event.detail?.provider;if(event.detail?.info?.name==="420 Wallet"&&candidate?.is420Wallet===true&&typeof candidate.request==="function")wallet=candidate;};
   window.addEventListener("eip6963:announceProvider",discover);
   try{window.dispatchEvent(new Event("eip6963:requestProvider"));}finally{window.removeEventListener("eip6963:announceProvider",discover);}
   wallet=wallet||window.ethereum;
   if(!wallet?.request||wallet.is420Wallet!==true||!Number.isSafeInteger(ctx.chain_id)||!/^[a-f0-9]{64}$/.test(ctx.manifest_sha256))throw Error("Connect 420 Wallet.");
   const check=()=>{if(document.hidden||!panel.isConnected)throw Error("Session ended.");};
   const hex=v=>"0x"+Array.from(new TextEncoder().encode(v),x=>x.toString(16).padStart(2,"0")).join("");
   const methods={register:["a5988566",4],rotate:["a5988566",4],revoke:["a5988566",4],request:["a29b1b3d",3],accept:["33146b7d",2],close:["8a345eee",2],send:["fa6b357d",5],ack:["2f2b120a",3],block:["e3027216",3]};
   async function identity(connect=false){
     check();
     const accounts=await wallet.request({method:connect?"eth_requestAccounts":"eth_accounts"});
     if(!Array.isArray(accounts)||accounts.length!==1)throw Error("Select exactly one authorized Wallet account.");
     const [from]=accounts;
     if(typeof from!=="string"||!/^0x[0-9a-fA-F]{40}$/.test(from)||Number(await wallet.request({method:"eth_chainId"}))!==ctx.chain_id)throw Error("Wallet chain or account mismatch.");
     check();return from.toLowerCase();
   }
   const delegated={value:"",addEventListener(){}};
   const body=field("Encrypted message","textarea");body.maxLength=16000;
   const shared=field("Post ID to share","text");shared.maxLength=36;
   if(requestId==="device")shared.parentElement.hidden=true;
   else {const share=document.createElement("button");share.type="button";share.textContent="Prepare encrypted post reference";controls.append(share);
    share.addEventListener("click",async()=>{if(busy)return;try{check();const post=shared.value.trim();if(!/^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/.test(post))throw Error();
     const r=await fetch("/api/v1/experience/share-check",{method:"POST",credentials:"same-origin",cache:"no-store",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify({post,context:requestId})});if(!r.ok)throw Error();const v=await r.json();check();if(v.reference!=="/account#post="+post)throw Error();body.value="shutterbud:post:v1:"+post;shared.value="";status.textContent="Reference prepared. Send the encrypted message to share it.";}catch{status.textContent="Post is not available to both participants.";}});}
   const file=field("Encrypted attachment (up to 1 MiB)","file");
   const target=field("Device ID to revoke","text");
   let busy=false, walletEpoch=0;
   const changed=()=>{walletEpoch++;};
   const walletEvents=["accountsChanged","chainChanged","disconnect"];
   for(const event of walletEvents)wallet.on?.(event,changed);
   delegated.addEventListener("input",changed);
   const cleanup=new MutationObserver(()=>{if(!panel.isConnected){cleanup.disconnect();for(const event of walletEvents)wallet.removeListener?.(event,changed);}});
   cleanup.observe(document.documentElement,{childList:true,subtree:true});
   async function op(operation,payload){
     // Initial connection may legitimately emit accountsChanged. Pin only after explicit connection, then use passive reads.
     const from=await identity(true),epoch=walletEpoch,delegation=delegated.value.trim()?[delegated.value.trim()]:[];
     const fence=()=>{check();if(walletEpoch!==epoch||delegated.value.trim()!==(delegation[0]||""))throw Error("Wallet authorization changed.");};
     async function assertAuthority(){fence();if(await identity()!==from)throw Error("Wallet account changed.");fence();}
     async function submit(){
       const expiry=Math.floor(Date.now()/1000)+110,salt=crypto.randomUUID().replaceAll("-","");
       const message=JSON.stringify(["ShutterBud Messenger v1",ctx.chain_id,ctx.manifest_sha256,requestId,ctx.actor_subject,ctx.peer_subject,operation,Object.keys(payload).sort().map(k=>[k,payload[k]]),expiry,salt,...delegation]).replace(/[^ -~]/g,c=>"\\u"+c.charCodeAt(0).toString(16).padStart(4,"0"));
       await assertAuthority();
       const signature=await wallet.request({method:"personal_sign",params:[hex(message),from]});
       await assertAuthority();
       if(typeof signature!=="string"||!/^0x[0-9a-fA-F]{130}$/.test(signature))throw Error("Wallet signature invalid.");
       const proofs=[];
       if(operation!=="revoke"){
         if(!device||payload.device!==device.id)throw Error("Device changed.");
         proofs.push(await sbCrypto.possession(device.pair.privateKey,ctx.device_proof_key,message));
         if(operation==="rotate")proofs.push(await sbCrypto.possession(device.rotation.pair.privateKey,ctx.device_proof_key,message));
       }
       await assertAuthority();const wallet_proof=btoa(JSON.stringify([expiry,salt,signature,proofs,...delegation]));
       const r=await fetch(route+"operation",{method:"POST",headers:{"Content-Type":"application/json"},credentials:"same-origin",cache:"no-store",body:JSON.stringify({operation,payload,wallet_proof})});
       if(!r.ok)throw Error("Messenger operation rejected.");
       const result=await r.json();fence();return result;
     }
     const deviceMutation=["register","rotate","revoke"].includes(operation);
     const attempts=1;
     for(let attempt=0;attempt<attempts;attempt++){
     const result=await submit();
     if(result.status!=="wallet_transaction")return result;
     if(!methods[operation]||!result.transaction)throw Error("Unexpected Wallet transaction.");
     const {to,data}=result.transaction,[selector,count]=methods[operation];
     if(!/^0x[a-f0-9]{40}$/.test(to)||!/^0x[a-f0-9]+$/.test(data)||!data.startsWith("0x"+selector)||data.length!==10+64*count||await identity()!==from)throw Error("Invalid transaction.");
     if(!/^0x[a-f0-9]{40}$/.test(result.executor))throw Error("Invalid Wallet executor.");
     const word=n=>n.toString(16).padStart(64,"0"), bytes=data.slice(2);
     const call="0xb61d27f6"+to.slice(2).padStart(64,"0")+word(0)+word(96)+word(bytes.length/2)+bytes.padEnd(Math.ceil(bytes.length/64)*64,"0");
     await assertAuthority();let hash;
     try{hash=await wallet.request({method:"eth_sendTransaction",params:[{from,to:result.executor,value:"0x0",data:call,chainId:"0x"+ctx.chain_id.toString(16)}]});}
     catch(error){
       await assertAuthority();
       // Never retry a rejected or ambiguous broadcast automatically. Only a fresh
       // signed user action may reconcile an uncertain transaction.
       throw error;
     }
     if(typeof hash!=="string"||!/^0x[0-9a-fA-F]{64}$/.test(hash))throw Error("Invalid Wallet transaction hash.");
     for(let i=0;i<60;i++){
       await assertAuthority();status.textContent="Waiting for finalized Wallet transaction…";
       const receipt=await wallet.request({method:"eth_getTransactionReceipt",params:[hash]});
       if(receipt){
         if(receipt.status!=="0x1"){
           if(deviceMutation&&attempt+1<attempts)break;
           throw Error("Transaction rejected.");
         }
         const block=await wallet.request({method:"eth_getBlockByNumber",params:["finalized",false]});
         if(block&&BigInt(block.number)>=BigInt(receipt.blockNumber)){await assertAuthority();return submit();}
       }
       await new Promise(resolve=>setTimeout(resolve,2000));
     }
     // A mined reverted device transaction is safe to rebase using the current
     // package; an unknown transaction outcome must instead remain recoverable.
     if(!deviceMutation||attempt+1>=attempts)throw Error("Retry after finality.");
     }
     throw Error("Device package reconciliation exhausted.");
   }
   function needDevice(){if(!device||!device.registered||device.rotation)throw Error("Register this device or finish its pending rotation first.");return device;}
   function confirmed(result){if(result.status!=="accepted")throw Error("Canonical operation not confirmed.");}
   function action(label,fn){const deviceAction=["Register / retry device","Rotate encryption key / retry","List registered devices","Revoke device"].includes(label);if((requestId==="device")!==deviceAction)return;const b=document.createElement("button");b.type="button";b.textContent=label;b.addEventListener("click",async()=>{if(busy)return;busy=true;b.disabled=true;try{device=await sbCrypto.store(scope);await fn();status.textContent="Operation confirmed by canonical service.";}catch{status.textContent="Operation not confirmed. Verify authorization, service availability and device state before retrying.";}finally{busy=false;b.disabled=false;}});controls.append(b);}
   action("Register / retry device",async()=>{
     if(!device){const pair=await sbCrypto.keyPair();const candidate={id:sbCrypto.id(),revision:1,pair,registered:false};device=await sbCrypto.store(scope,old=>old||candidate);}
     confirmed(await op("register",{device:device.id,public_key:await sbCrypto.publicKey(device.pair),revision:device.revision}));
     const current=device;device=await sbCrypto.store(scope,old=>old&&old.id===current.id?{...old,registered:true}:old);if(!device||!device.registered)throw Error("Device changed.");
   });
   action("Rotate encryption key / retry",async()=>{
     device=await sbCrypto.store(scope);
     if(!device||!device.registered||device.pending)throw Error("Finish the pending message before rotating.");
     if(!device.rotation){
       const pair=await sbCrypto.keyPair(), current=device;
       if(!Number.isSafeInteger(current.revision+1))throw Error("Revision exhausted.");
       device=await sbCrypto.store(scope,old=>old&&old.id===current.id&&old.revision===current.revision&&!old.pending?{...old,rotation:old.rotation||{pair,revision:old.revision+1}}:old);
     }
     if(!device||!device.rotation||device.pending)throw Error("Device state changed.");
     const d=device, next=d.rotation;
     confirmed(await op("rotate",{device:d.id,public_key:await sbCrypto.publicKey(next.pair),revision:next.revision}));
     device=await sbCrypto.store(scope,old=>old&&old.id===d.id&&old.rotation&&old.rotation.revision===next.revision?
       {...old,pair:old.rotation.pair,revision:old.rotation.revision,rotation:null,previous:[...(old.previous||[]),{revision:old.revision,pair:old.pair}]}:old);
     if(!device||device.rotation||device.revision!==next.revision)throw Error("Rotation state changed.");
   });
   action("Request conversation",async()=>confirmed(await op("request",{device:needDevice().id})));
   action("Accept conversation",async()=>confirmed(await op("accept",{device:needDevice().id})));
   action("Reject / close conversation",async()=>confirmed(await op("close",{device:needDevice().id})));
   action("List registered devices",async()=>{
     const result=await op("devices",{device:needDevice().id});confirmed(result);
     if(!Array.isArray(result.devices)||result.devices.length>100)throw Error("Invalid device list.");
     messages.replaceChildren();
     for(const d of result.devices){if(typeof d.device!=="string"||!Number.isSafeInteger(d.revision))throw Error("Invalid device.");const row=document.createElement("p");row.textContent=d.device+" · revision "+d.revision+" · "+(d.revoked===true?"revoked":"registered");messages.append(row);}
   });
   action("Send encrypted message / retry",async()=>{
     device=await sbCrypto.store(scope);const d=needDevice();
     if(d.pending&&d.pendingContext!==requestId)throw Error("Pending in another conversation.");
     if(!d.pending){
       const keys=await op("keys",{device:d.id});
       if(keys.status!=="accepted"||keys.peer_subject!==ctx.peer_subject||typeof keys.public_key!=="string"||typeof keys.device!=="string"||!Number.isSafeInteger(keys.revision)||keys.revision<1)throw Error("Peer endpoint unavailable.");
       if(!Array.isArray(keys.devices)||!keys.devices.length||!Array.isArray(keys.own_devices))throw Error("Invalid endpoints.");
       const targets=[...keys.devices,...keys.own_devices];
       if(targets.length>200||targets.some(k=>k.device===d.id)||new Set(targets.map(k=>k.device)).size!==targets.length)throw Error("Invalid endpoints.");
       const pending=[];
       if(file.files.length&&body.value)throw Error("Send text and attachment separately.");
       const selected=file.files[0];
       if(selected&&(!selected.size||selected.size>sbCrypto.maxAttachment))throw Error("Invalid attachment size.");
       if(!selected&&body.value.startsWith("shutterbud:post:v1:")){const post=body.value.slice("shutterbud:post:v1:".length);const response=await fetch("/api/v1/experience/share-check",{method:"POST",credentials:"same-origin",cache:"no-store",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify({post,context:requestId})});if(!response.ok)throw Error("Post is not available to both participants.");}
       const parts=selected?await sbCrypto.attachmentParts(selected.name,await selected.arrayBuffer()):[body.value];
       if(parts.length*targets.length>512)throw Error("Attachment fan-out exceeds device queue limit.");
       for(const k of targets){
         if(!Number.isSafeInteger(k.revision)||k.revision<1)throw Error("Invalid endpoint.");
         for(const plain of parts)pending.push(await sbCrypto.encrypt(d.pair.privateKey,k.public_key,requestId,{device:d.id,recipient_device:k.device,message_id:sbCrypto.id(),sender_revision:d.revision,recipient_revision:k.revision},plain));
       }
       device=await sbCrypto.store(scope,old=>old&&old.id===d.id&&old.revision===d.revision&&!old.rotation&&!old.pending?{...old,pending:pending[0],remaining:pending.slice(1),pendingContext:requestId}:old);
       if(device?.pending?.message_id!==pending[0].message_id)throw Error("Device changed.");
       body.value="";file.value="";
     }
     while(device?.pending){
       if(device.pendingContext!==requestId||device.id!==d.id)throw Error("Device changed.");
       const sent=device.pending;
       confirmed(await op("send",sent));
       device=await sbCrypto.store(scope,old=>{
         if(old?.pending?.message_id!==sent.message_id)return old;
         const [next,...remaining]=old.remaining||[];
         return {...old,pending:next||null,remaining,pendingContext:next?requestId:null};
       });
     }
   });
   function renderMessage(entry,text,suffix,attachment=sbCrypto.parseAttachment(text)){
     if(!attachment){const prefix="shutterbud:post:v1:",id=text.slice(prefix.length);if(text.startsWith(prefix)&&/^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/.test(id)){const a=document.createElement("a");a.href="/account#post="+id;a.textContent="Open shared photograph";entry.append(a,document.createTextNode(suffix));}else entry.textContent=text+suffix;return;}
     const label=document.createElement("span");label.textContent="Encrypted attachment: "+attachment.name+suffix;
     const save=document.createElement("button");save.type="button";save.textContent="Save attachment";
     save.addEventListener("click",()=>{
       const url=URL.createObjectURL(new Blob([attachment.data],{type:"application/octet-stream"}));
       const link=document.createElement("a");link.href=url;link.download=attachment.name;
       link.click();setTimeout(()=>URL.revokeObjectURL(url),1000);
     });
     entry.append(label,save);
   }
   async function readPages(operation,d){
     const rows=[];let before=null;
     for(let page=0;page<100;page++){
       const result=await op(operation,before===null?{device:d.id}:{device:d.id,before});confirmed(result);
       if(!Array.isArray(result.messages)||result.messages.length>100)throw Error("Invalid message page.");
       rows.push(...result.messages);
       if(result.next_before===undefined)return rows;
       if(!Number.isSafeInteger(result.next_before)||result.next_before<=0||
          (before!==null&&result.next_before>=before))throw Error("Invalid message cursor.");
       before=result.next_before;
     }
     throw Error("Message history exceeds bounded retrieval.");
   }
   function collectChunk(groups,text,m,suffix){
     const c=sbCrypto.parseChunk(text);if(!c)return false;
     const key=JSON.stringify([m.sender_subject,m.device,m.recipient_device,c.transfer]);
     let group=groups.get(key);
     if(!group){group={chunks:[],suffix,rows:[]};groups.set(key,group);}
     group.chunks.push(c);group.rows.push(m);return true;
   }
   async function renderChunks(groups,acknowledge){
     for(const group of groups.values()){
       const entry=document.createElement("p");
       let file;
       try{file=await sbCrypto.assembleChunks(group.chunks);}
       catch{entry.textContent="Encrypted attachment rejected: "+group.chunks[0].name;messages.append(entry);continue;}
       if(!file){entry.textContent="Encrypted attachment incomplete; refresh to resume.";messages.append(entry);continue;}
       renderMessage(entry,"",group.suffix,file);messages.append(entry);
       if(acknowledge)for(const m of group.rows)acknowledge(m);
     }
   }
   action("Sent messages and receipts",async()=>{
     const d=needDevice(),rows=await readPages("history",d),groups=new Map();
     messages.replaceChildren();
     for(const m of rows){
       if(m.sender_subject!==ctx.actor_subject)continue;
       const outgoing=m.device===d.id;
       if(!outgoing&&m.recipient_device!==d.id)continue;
       const rev=outgoing?m.sender_revision:m.recipient_revision;
       const owner=rev===d.revision?d:(d.previous||[]).find(x=>x.revision===rev);
       if(!owner)continue;
       const text=await sbCrypto.decrypt(owner.pair.privateKey,outgoing?m.recipient_public_key:m.sender_public_key,requestId,m);
       const suffix=" · "+(m.read_at?"Read":m.delivered_at?"Delivered":"Committed");
       if(collectChunk(groups,text,m,""))continue;
       const entry=document.createElement("p");
       renderMessage(entry,text,suffix);
       messages.append(entry);
     }
     await renderChunks(groups,null);
   });
   action("Refresh encrypted inbox",async()=>{
     const d=needDevice(),rows=await readPages("inbox",d),groups=new Map();
     messages.replaceChildren();
     function acknowledge(m){
       for(const read of [false,true]){const ack=document.createElement("button");ack.type="button";ack.textContent=read?"Acknowledge read":"Acknowledge delivery";
       ack.addEventListener("click",async()=>{if(busy)return;busy=true;try{confirmed(await op("ack",{device:d.id,message_id:m.message_id,read}));ack.disabled=true;}catch{status.textContent="Receipt not confirmed.";}finally{busy=false;}});messages.append(ack);}
     }
     for(const m of rows){
       if(m.recipient_device!==d.id||m.sender_subject!==ctx.peer_subject)continue;
       const revision=m.recipient_revision===d.revision?d:(d.previous||[]).find(x=>x.revision===m.recipient_revision);
       if(!revision)continue;
       const text=await sbCrypto.decrypt(revision.pair.privateKey,m.sender_public_key,requestId,m);
       if(collectChunk(groups,text,m,""))continue;
       const entry=document.createElement("p");renderMessage(entry,text," · "+m.message_id);
       messages.append(entry);acknowledge(m);
     }
     await renderChunks(groups,acknowledge);
   });
   action("Revoke device",async()=>{device=await sbCrypto.store(scope);const id=target.value||(device&&device.id);if(!id)throw Error("Enter the lost device ID.");confirmed(await op("revoke",{device:id}));if(device&&id===device.id){device=await sbCrypto.store(scope,old=>old&&old.id===id?null:old);messages.replaceChildren();}});
   for(const el of controls.querySelectorAll("button,input,textarea,select")){el.style.maxWidth="100%";el.style.boxSizing="border-box";}
   if(requestId==="device"){body.parentElement.hidden=true;file.parentElement.hidden=true;}else target.parentElement.hidden=true;
   panel.append(controls,messages);status.textContent="Device-local encryption available. Each action requires canonical Wallet authorization.";
  }catch{status.textContent="Encrypted Messenger is unavailable or not authorized.";open.disabled=false;}
 });
 return panel;
}
export function mountMessages(root){
 const area=document.createElement("section"), status=document.createElement("p"), list=document.createElement("div");
 area.className="state-panel";status.setAttribute("role","status");area.append(status,list);root.append(area);
 let disposed=false, generation=0;
 async function api(path,method="GET",body){const res=await fetch("/api/v1/messages"+path,{method,credentials:"same-origin",cache:"no-store",redirect:"error",headers:{"Content-Type":"application/json"},...(body?{body:JSON.stringify(body)}:{})});if(!res.ok)throw Error("Request not authorized.");return res.json();}
 const button=(label,fn)=>{const b=document.createElement("button");b.type="button";b.textContent=label;b.addEventListener("click",async()=>{b.disabled=true;try{await fn();}catch{status.textContent="Operation unavailable or not authorized.";}finally{b.disabled=false;}});return b;};
 async function refresh(){
  const epoch=++generation;list.replaceChildren();status.textContent="Loading private conversation requests…";
  try{const data=await api("");if(disposed||epoch!==generation||document.hidden)return;
   status.textContent=data.available?"Encrypted Messenger · Wallet authorization required":"Messenger is not configured; no private messages are available.";
   const label=document.createElement("label"),mode=document.createElement("select");label.textContent="Allow requests from ";
   for(const [v,t] of [["off","Nobody"],["public","People permitted by my profile privacy"],["followers","Approved followers"]]){const o=document.createElement("option");o.value=v;o.textContent=t;mode.append(o);}mode.value=data.mode;label.append(mode);list.append(label,button("Save request preference",async()=>{await api("/preferences","PUT",{mode:mode.value});status.textContent="Preference saved.";}));
   if(!data.available)return;
   list.append(messengerHandoff("device"));
   const l=document.createElement("label"),handle=document.createElement("input");l.textContent="Recipient handle";handle.maxLength=30;l.append(handle);list.append(l,button("Prepare conversation",async()=>{await api("/prepare","POST",{handle:handle.value.trim().toLowerCase().replace(/^@/,"")});await refresh();}));
   for(const item of data.conversations){const card=document.createElement("section"),h=document.createElement("h3");h.textContent="@"+item.handle+" · "+item.state;card.append(h);if(item.state!=="closed")card.append(messengerHandoff(item.id));list.append(card);}
  }catch{if(!disposed&&epoch===generation)status.textContent="Sign in to access private communications.";}
 }
 area.prepend(button("Refresh / clear decrypted content",refresh));
 const visibility=()=>{if(document.hidden){generation++;list.replaceChildren();status.textContent="Private content cleared.";}else refresh();};
 document.addEventListener("visibilitychange",visibility);refresh();
 return ()=>{disposed=true;generation++;document.removeEventListener("visibilitychange",visibility);area.remove();};
}
