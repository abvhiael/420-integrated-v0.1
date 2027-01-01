export const pbCrypto = (() => {
 const bytes = v => Uint8Array.from(atob(v), c=>c.charCodeAt(0));
 const b64 = v => btoa(String.fromCharCode(...new Uint8Array(v)));
 const utf = v => new TextEncoder().encode(v);
 const id = () => crypto.randomUUID();
 const aad = (scope, envelope) => utf(JSON.stringify(["pb-messenger-v1",scope,envelope.device,envelope.recipient_device,envelope.message_id,envelope.sender_revision,envelope.recipient_revision]));
 async function keyPair(){return crypto.subtle.generateKey({name:"ECDH",namedCurve:"P-256"},false,["deriveBits"]);}
 async function publicKey(pair){return b64(await crypto.subtle.exportKey("raw",pair.publicKey));}
 async function key(privateKey,peer,scope,envelope){
   const p=await crypto.subtle.importKey("raw",bytes(peer),{name:"ECDH",namedCurve:"P-256"},false,[]);
   const shared=await crypto.subtle.deriveBits({name:"ECDH",public:p},privateKey,256);
   const material=await crypto.subtle.importKey("raw",shared,"HKDF",false,["deriveKey"]);
   return crypto.subtle.deriveKey({name:"HKDF",hash:"SHA-256",salt:utf("420Messenger/PuffBuddies/v1"),info:aad(scope,envelope)},material,{name:"AES-GCM",length:256},false,["encrypt","decrypt"]);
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
   const db=await new Promise((resolve,reject)=>{const r=indexedDB.open("puffbuddies-encrypted-device-v1",1);r.onupgradeneeded=()=>r.result.createObjectStore("devices");r.onsuccess=()=>resolve(r.result);r.onerror=()=>reject(Error("Device storage unavailable."));});
   try{return await new Promise((resolve,reject)=>{const tx=db.transaction("devices",mutate?"readwrite":"readonly");const s=tx.objectStore("devices");let value;const r=s.get(scope);r.onsuccess=()=>{try{value=mutate?mutate(r.result):r.result;if(mutate){if(value===null)s.delete(scope);else s.put(value,scope);}}catch{tx.abort();}};tx.oncomplete=()=>resolve(value);tx.onabort=tx.onerror=()=>reject(Error("Device storage failed."));});}finally{db.close();}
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
 const attachmentPrefix="puffbuddies:attachment:v1:";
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
 return {id,keyPair,publicKey,encrypt,decrypt,store,possession,attachment,parseAttachment};
})();
