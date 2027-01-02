import {pbCrypto} from "./messenger-crypto.js";

const OP_TARGET={register:"endpoints",rotate:"endpoints",revoke:"endpoints",request:"conversations",accept:"conversations",close:"conversations",send:"envelopes",ack:"receipts"};
const METHODS={register:["a5988566",4],rotate:["a5988566",4],revoke:["a5988566",4],request:["a29b1b3d",3],accept:["33146b7d",2],close:["8a345eee",2],send:["fa6b357d",5],ack:["2f2b120a",3]};
const address=/^0x[0-9a-f]{40}$/;
const profile=/^pb-[0-9a-f]{48}$/;
const hex=v=>"0x"+Array.from(new TextEncoder().encode(v),x=>x.toString(16).padStart(2,"0")).join("");
const word=n=>n.toString(16).padStart(64,"0");
const encodeProofMessage=(ctx,operation,payload,expiry,salt)=>JSON.stringify(["PuffBuddies Messenger v1",ctx.chain_id,ctx.manifest_sha256,ctx.scope.context_id,ctx.scope.actor,ctx.scope.peer,operation,Object.keys(payload).sort().map(k=>[k,payload[k]]),expiry,salt]).replace(/[^ -~]/g,c=>"\\u"+c.charCodeAt(0).toString(16).padStart(4,"0"));
export {encodeProofMessage};
export function walletCall(ctx,operation,result,from){
  const [selector,count]=METHODS[operation]||[];
  const tx=result.transaction;
  if(!selector||!tx||tx.to!==ctx.targets[OP_TARGET[operation]]||!address.test(tx.to)||!address.test(result.executor)||!address.test(from)||typeof tx.data!=="string"||!new RegExp("^0x"+selector+"[0-9a-f]{"+(64*count)+"}$").test(tx.data))throw Error("Unexpected canonical Wallet transaction.");
  const bytes=tx.data.slice(2);
  const data="0xb61d27f6"+tx.to.slice(2).padStart(64,"0")+word(0)+word(96)+word(bytes.length/2)+bytes.padEnd(Math.ceil(bytes.length/64)*64,"0");
  return {from,to:result.executor,value:"0x0",data,chainId:"0x"+ctx.chain_id.toString(16)};
}

function validContext(ctx){
 if(!ctx||!ctx.scope||!profile.test(ctx.scope.actor)||!profile.test(ctx.scope.peer)||!Number.isSafeInteger(ctx.chain_id)||ctx.chain_id<=0||!/^[a-f0-9]{64}$/.test(ctx.manifest_sha256)||typeof ctx.device_proof_key!=="string")throw Error("Invalid Messenger context.");
 const device=ctx.scope.context_id==="device";
 if(device?(ctx.scope.actor!==ctx.scope.peer||ctx.consentEpoch!==null):(ctx.scope.actor===ctx.scope.peer||!/^[0-9a-f]{64}$/.test(ctx.scope.context_id)||!Number.isSafeInteger(ctx.consentEpoch)||ctx.consentEpoch<1))throw Error("Invalid Messenger scope.");
 for(const name of Object.values(OP_TARGET))if(!address.test(ctx.targets?.[name]))throw Error("Invalid Messenger targets.");
 return ctx;
}

export async function mountMessenger(root,api,initial,isCurrent){
 const ctx=validContext(initial),scope=ctx.scope,deviceMode=scope.context_id==="device";
 const deviceScope=JSON.stringify([scope.actor,ctx.chain_id]);
 const pairScope=JSON.stringify([scope.context_id,...[scope.actor,scope.peer].sort()]);
 root.replaceChildren();
 const panel=document.createElement("section"),status=document.createElement("p"),messages=document.createElement("div"),controls=document.createElement("div");
 panel.setAttribute("aria-label",deviceMode?"Messenger device":"Encrypted private conversation");
 status.setAttribute("role","status");messages.setAttribute("aria-live","polite");messages.className="messenger-transcript";controls.className="messenger-controls";
 root.append(panel);panel.append(status,messages,controls);
 const field=(label,type)=>{const l=document.createElement("label"),v=document.createElement(type==="textarea"?"textarea":"input");l.textContent=label;if(type!=="textarea")v.type=type;l.append(v);controls.append(l);return v;};
 const body=deviceMode?null:field("Encrypted message","textarea");
 if(body)body.maxLength=16000;
 const file=deviceMode?null:field("Encrypted attachment (up to 24 KiB)","file");
 const revokeId=deviceMode?field("Device ID to revoke","text"):null;
 let wallet=null,busy=false,alive=true,walletEpoch=0,timer,connecting=false;
 const discover=e=>{const p=e.detail?.provider;if(e.detail?.info?.name==="420 Wallet"&&p?.is420Wallet===true&&typeof p.request==="function")wallet=p};
 window.addEventListener("eip6963:announceProvider",discover);
 try{window.dispatchEvent(new Event("eip6963:requestProvider"))}finally{window.removeEventListener("eip6963:announceProvider",discover)}
 wallet=wallet||window.ethereum;
 if(!wallet?.request||wallet.is420Wallet!==true){status.textContent="Connect the canonical 420 Wallet to communicate.";return}
 const check=()=>{if(!alive||!panel.isConnected||!isCurrent()||document.hidden)throw Error("Conversation authorization changed.")};
 const teardown=()=>{alive=false;walletEpoch++;clearInterval(timer);messages.replaceChildren();if(body)body.value="";if(file)file.value="";for(const event of events)wallet.removeListener?.(event,walletChanged);observer.disconnect();document.removeEventListener("visibilitychange",hidden);window.removeEventListener("offline",offline)};
 const events=["accountsChanged","chainChanged","disconnect"];
 const hidden=()=>{if(document.hidden){messages.replaceChildren();if(body)body.value="";if(file)file.value="";walletEpoch++}};
 const offline=()=>{messages.replaceChildren();status.textContent="Offline. Reconnect and refresh; pending encrypted sends can be retried."};
 const walletChanged=()=>{if(!connecting)teardown()};
 for(const event of events)wallet.on?.(event,walletChanged);
 const observer=new MutationObserver(()=>{if(!panel.isConnected)teardown()});observer.observe(document.documentElement,{childList:true,subtree:true});
 document.addEventListener("visibilitychange",hidden);window.addEventListener("offline",offline);
 const dataScope=deviceMode?{}:{profileId:scope.peer,consentEpoch:ctx.consentEpoch};
 async function current(){
   check();
   const actual=validContext(await api.messengerContext(dataScope));
   check();
   if(actual.scope.actor!==scope.actor||actual.scope.peer!==scope.peer||actual.scope.context_id!==scope.context_id||actual.consentEpoch!==ctx.consentEpoch||actual.chain_id!==ctx.chain_id||actual.manifest_sha256!==ctx.manifest_sha256||Object.keys(OP_TARGET).some(k=>actual.targets[OP_TARGET[k]]!==ctx.targets[OP_TARGET[k]])||actual.device_proof_key!==ctx.device_proof_key)throw Error("Current Messenger context changed.");
 }
 timer=setInterval(async()=>{if(!alive||document.hidden)return;try{await current()}catch{teardown();status.textContent="Conversation no longer available. Refresh your matches."}},10000);
 async function identity(connect=false){
   check();
   let accounts;
   connecting=connect;try{accounts=await wallet.request({method:connect?"eth_requestAccounts":"eth_accounts"})}finally{connecting=false}
   if(!Array.isArray(accounts)||accounts.length!==1||!/^0x[0-9a-fA-F]{40}$/.test(accounts[0])||Number(await wallet.request({method:"eth_chainId"}))!==ctx.chain_id)throw Error("Wallet account or chain mismatch.");
   check();return accounts[0].toLowerCase();
 }
 async function op(operation,payload,device){
   await current();
   const from=await identity(true),epoch=walletEpoch;
   const assertCurrent=async()=>{check();if(walletEpoch!==epoch||await identity()!==from)throw Error("Wallet changed.");};
   const submit=async()=>{
     await assertCurrent();await current();
     const expiry=Math.floor(Date.now()/1000)+110,salt=crypto.randomUUID().replaceAll("-","");
     const message=encodeProofMessage(ctx,operation,payload,expiry,salt);
     const signature=await wallet.request({method:"personal_sign",params:[hex(message),from]});
     await assertCurrent();
     if(typeof signature!=="string"||!/^0x[0-9a-fA-F]{130}$/.test(signature))throw Error("Wallet signature invalid.");
     const proofs=[];
     if(operation!=="revoke"){
       if(!device||payload.device!==device.id)throw Error("Device changed.");
       proofs.push(await pbCrypto.possession(device.pair.privateKey,ctx.device_proof_key,message));
       if(operation==="rotate")proofs.push(await pbCrypto.possession(device.rotation.pair.privateKey,ctx.device_proof_key,message));
     }
     await assertCurrent();
     const result=await api.messengerExchange({...dataScope,operation,payload,walletProof:btoa(JSON.stringify([expiry,salt,signature,proofs]))});
     await assertCurrent();return result;
   };
   const result=await submit();
   if(result.status==="accepted")return result;
   if(result.status!=="wallet_transaction")throw Error("Canonical operation unavailable.");
   const tx=walletCall(ctx,operation,result,from);
   // Wallet approval remains explicit. Never silently retry ambiguous broadcasts.
   await assertCurrent();await current();
   const hash=await wallet.request({method:"eth_sendTransaction",params:[tx]});
   if(typeof hash!=="string"||!/^0x[0-9a-fA-F]{64}$/.test(hash))throw Error("Uncertain transaction. Reconcile before retrying.");
   for(let i=0;i<60;i++){
     await assertCurrent();if(i%5===0)await current();
     status.textContent="Waiting for finalized Wallet transaction…";
     const receipt=await wallet.request({method:"eth_getTransactionReceipt",params:[hash]});
     if(receipt){
       if(receipt.status!=="0x1")throw Error("Wallet transaction rejected.");
       const block=await wallet.request({method:"eth_getBlockByNumber",params:["finalized",false]});
       if(block&&BigInt(block.number)>=BigInt(receipt.blockNumber)){
         const confirmed=await submit();
         if(confirmed.status!=="accepted")throw Error("Finality not yet reconciled.");
         return confirmed;
       }
     }
     await new Promise(resolve=>setTimeout(resolve,2000));
   }
   throw Error("Transaction outcome pending. Retry reconciliation explicitly.");
 }
 const action=(label,fn)=>{const b=document.createElement("button");b.type="button";b.textContent=label;controls.append(b);b.addEventListener("click",async()=>{
   if(busy||!alive)return;busy=true;b.disabled=true;
   try{await current();await fn();check();status.textContent="Canonical operation confirmed."}
   catch(e){messages.replaceChildren();status.textContent=e?.message||"Messenger unavailable or not authorized."}
   finally{busy=false;b.disabled=false}
 })};
 async function device(){
   const d=await pbCrypto.store(deviceScope);
   if(!d||!d.registered||d.rotation)throw Error("Register the encryption device or finish its rotation first.");
   return d;
 }
 if(deviceMode){
   action("Register / retry device",async()=>{
     let d=await pbCrypto.store(deviceScope);
     if(!d){const pair=await pbCrypto.keyPair(),candidate={id:pbCrypto.id(),revision:1,pair,registered:false};d=await pbCrypto.store(deviceScope,old=>old||candidate)}
     await op("register",{device:d.id,public_key:await pbCrypto.publicKey(d.pair),revision:d.revision},d);
     await pbCrypto.store(deviceScope,old=>old?.id===d.id?{...old,registered:true}:old);
   });
   action("Rotate / retry device key",async()=>{
     let d=await pbCrypto.store(deviceScope);
     if(!d?.registered||d.pending)throw Error("Finish pending message before rotating.");
     if(!d.rotation){const pair=await pbCrypto.keyPair();d=await pbCrypto.store(deviceScope,old=>old?.id===d.id?{...old,rotation:{pair,revision:old.revision+1}}:old)}
     await op("rotate",{device:d.id,public_key:await pbCrypto.publicKey(d.rotation.pair),revision:d.rotation.revision},d);
     await pbCrypto.store(deviceScope,old=>old?.id===d.id?{...old,pair:d.rotation.pair,revision:d.rotation.revision,rotation:null,previous:[...(old.previous||[]),{pair:old.pair,revision:old.revision}].slice(-5)}:old);
   });
   action("Discard pending encrypted send",async()=>{const d=await pbCrypto.store(deviceScope);if(d?.pending)await pbCrypto.store(deviceScope,old=>({...old,pending:null}))});
   action("List registered devices",async()=>{const d=await device(),r=await op("devices",{device:d.id},d);messages.replaceChildren();for(const x of r.devices||[]){const p=document.createElement("p");p.textContent=x.device+" — "+(x.revoked?"Revoked":"Active");messages.append(p)}});
   action("Revoke device",async()=>{const d=await pbCrypto.store(deviceScope);const id=revokeId.value.trim();if(!id)throw Error("Select a registered device ID.");await op("revoke",{device:id},d);if(d?.id===id)await pbCrypto.store(deviceScope,()=>null)});
 }else{
   for(const [label,operation] of [["Request conversation","request"],["Accept conversation","accept"],["Close conversation","close"]])action(label,async()=>{const d=await device();await op(operation,{device:d.id},d)});
   const keyAt=(d,rev)=>rev===d.revision?d.pair.privateKey:(d.previous||[]).find(x=>x.revision===rev)?.pair.privateKey;
   async function send(){
     let d=await device(),pending=d.pending;
     if(pending&&pending.context!==scope.context_id)throw Error("An encrypted send is pending in another conversation. Reconcile that send first.");
     if(!pending){
       const content=file?.files?.[0]?pbCrypto.attachment(file.files[0].name,await file.files[0].arrayBuffer()):body.value;
       if(!content.trim())throw Error("Enter a message.");
       const keys=await op("keys",{device:d.id},d);
       const recipient=keys.devices?.[0];if(!recipient)throw Error("Recipient has no active encryption device.");
       const envelope=await pbCrypto.encrypt(d.pair.privateKey,recipient.public_key,pairScope,{device:d.id,recipient_device:recipient.device,message_id:pbCrypto.id(),sender_revision:d.revision,recipient_revision:recipient.revision},content);
       pending={context:scope.context_id,envelope};
       await pbCrypto.store(deviceScope,old=>{if(old?.id!==d.id||old.pending)throw Error("Device changed.");return {...old,pending}});
     }
     await op("send",pending.envelope,d);
     await pbCrypto.store(deviceScope,old=>old?.pending?.envelope.message_id===pending.envelope.message_id?{...old,pending:null}:old);
     body.value="";file.value="";
   }
   action("Send / retry message",send);
   action("Discard pending encrypted message",async()=>{const d=await device();if(d.pending?.context===scope.context_id)await pbCrypto.store(deviceScope,old=>({...old,pending:null}))});
   async function render(operation){
     const d=await device(),r=await op(operation,{device:d.id},d);messages.replaceChildren();
     for(const m of (r.messages||[]).slice().reverse()){
       check();const incoming=operation==="inbox",rev=incoming?m.recipient_revision:m.sender_revision;
       const privateKey=keyAt(d,rev);if(!privateKey)continue;
       const plain=await pbCrypto.decrypt(privateKey,incoming?m.sender_public_key:m.recipient_public_key,pairScope,m);check();
       const p=document.createElement("p"),attachment=pbCrypto.parseAttachment(plain);p.dataset.direction=incoming?"received":"sent";
       if(attachment){
         p.textContent="Encrypted attachment: "+attachment.name+" ("+attachment.data.length+" bytes)";
         const b=document.createElement("button");b.type="button";b.textContent="Save attachment";b.addEventListener("click",async()=>{try{await current();const u=URL.createObjectURL(new Blob([attachment.data],{type:"application/octet-stream"}));const a=document.createElement("a");a.href=u;a.download=attachment.name;a.click();URL.revokeObjectURL(u)}catch{messages.replaceChildren()}});p.append(b);
       }else p.textContent=(incoming?"Received: ":"Sent: ")+plain;
       if(incoming){
         const report=document.createElement("button");report.type="button";report.textContent="Report message";
         report.addEventListener("click",()=>{if(alive)document.dispatchEvent(new CustomEvent("pb-report",{detail:{profileId:scope.peer,messageId:m.message_id,consentEpoch:ctx.consentEpoch}}))});
         p.append(report);
       }
       if(incoming){const b=document.createElement("button");b.type="button";b.textContent="Acknowledge read";b.addEventListener("click",async()=>{if(busy)return;busy=true;try{await op("ack",{device:d.id,message_id:m.message_id,read:true},d);b.disabled=true}catch{messages.replaceChildren()}finally{busy=false}});p.append(b)}
       messages.append(p);
     }
     if(!messages.children.length)messages.textContent="No current messages for this device.";
   }
   action("Incoming messages",()=>render("inbox"));
   action("Sent messages",()=>render("history"));
 }
 status.textContent=deviceMode?"Register or manage your encrypted device.":"Request or accept the conversation, then exchange encrypted messages.";
}
