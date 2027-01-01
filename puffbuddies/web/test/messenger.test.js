import test from "node:test";
import assert from "node:assert/strict";
import {pbCrypto} from "../messenger-crypto.js";
import {encodeProofMessage,walletCall} from "../messenger-panel.js";
import {createApiClient} from "../api-client.js";
test("encrypted text and bounded attachment round trip",async()=>{
 const a=await pbCrypto.keyPair(),b=await pbCrypto.keyPair();
 assert.equal(a.privateKey.extractable,false);
 const fields={device:"device-a",recipient_device:"device-b",message_id:"message-1",sender_revision:1,recipient_revision:1};
 const body=pbCrypto.attachment("note.txt",new TextEncoder().encode("private content"));
 const e=await pbCrypto.encrypt(a.privateKey,await pbCrypto.publicKey(b),"pair",fields,body);
 assert.equal(await pbCrypto.decrypt(b.privateKey,await pbCrypto.publicKey(a),"pair",e),body);
 assert.equal(new TextDecoder().decode(pbCrypto.parseAttachment(body).data),"private content");
 await assert.rejects(pbCrypto.decrypt(b.privateKey,await pbCrypto.publicKey(a),"other",e));
 assert.throws(()=>pbCrypto.attachment("../bad.txt",new Uint8Array([1])));
 assert.throws(()=>pbCrypto.attachment("large",new Uint8Array(24577)));
});
test("proof and Wallet intent bind exact scope, operation and approved target",()=>{
 const ctx={chain_id:420,manifest_sha256:"a".repeat(64),scope:{actor:"a",peer:"b",context_id:"c"},targets:{conversations:"0x"+"1".repeat(40)}};
 const message=encodeProofMessage(ctx,"request",{device:"d"},100,"salt");
 assert.deepEqual(JSON.parse(message),["PuffBuddies Messenger v1",420,"a".repeat(64),"c","a","b","request",[["device","d"]],100,"salt"]);
 const from="0x"+"2".repeat(40),result={executor:"0x"+"3".repeat(40),transaction:{to:ctx.targets.conversations,data:"0xa29b1b3d"+"0".repeat(192)}};
 assert.equal(walletCall(ctx,"request",result,from).value,"0x0");
 assert.throws(()=>walletCall(ctx,"request",{...result,transaction:{...result.transaction,to:from}},from));
});
test("Messenger operations stay same origin and do not carry an app bearer in the browser",async()=>{
 const calls=[];
 const api=createApiClient({apiBase:"/api/puffbuddies/v1",fetchImpl:async(url,opts)=>{calls.push({url,opts});return {ok:true,status:200,json:async()=>({status:"accepted"})}}});
 await api.messengerContext({profileId:"peer",consentEpoch:2});await api.messengerExchange({profileId:"peer",consentEpoch:2,operation:"inbox",payload:{device:"d"},walletProof:"proof"});
 assert.equal(calls.length,2);
 for(const c of calls){assert.equal(c.opts.credentials,"same-origin");assert.equal(c.opts.cache,"no-store");assert.ok(c.opts.headers["Idempotency-Key"]);assert.equal(c.opts.headers.Authorization,undefined)}
 assert.equal(JSON.parse(calls[1].opts.body).consentEpoch,2);
});
