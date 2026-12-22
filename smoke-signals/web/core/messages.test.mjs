import test from "node:test";
import assert from "node:assert/strict";
import {ssCrypto as c} from "./messages.mjs";
test("encrypted message scope and attachment recovery",async()=>{
 const a=await c.keyPair(),b=await c.keyPair(),env={device:"device-a",recipient_device:"device-b",message_id:c.id(),sender_revision:1,recipient_revision:1};
 assert.equal(a.privateKey.extractable,false);
 const x=await c.encrypt(a.privateKey,await c.publicKey(b),"scope",env,"private");
 assert.equal(await c.decrypt(b.privateKey,await c.publicKey(a),"scope",x),"private");
 await assert.rejects(c.decrypt(b.privateKey,await c.publicKey(a),"other",x));
 await assert.rejects(c.decrypt(b.privateKey,await c.publicKey(a),"scope",{...x,message_id:c.id()}));
 const data=Uint8Array.from({length:1024*1024},(_,i)=>i%251),parts=await c.attachmentParts("sample.bin",data),chunks=parts.map(c.parseChunk);
 assert.equal(await c.assembleChunks(chunks.slice(1)),null);
 assert.deepEqual((await c.assembleChunks(chunks.reverse())).data,data);
 await assert.rejects(c.assembleChunks([...chunks,chunks[0]]));
});
