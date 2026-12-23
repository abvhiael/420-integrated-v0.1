import test from "node:test";
import assert from "node:assert/strict";
import {webcrypto} from "node:crypto";
import {parsePending,nativeAvailable,savePending,pendingCommand,clearPending,storeComposer,loadComposer} from "./native-recovery.mjs";
if(!globalThis.crypto)Object.defineProperty(globalThis,'crypto',{value:webcrypto});
test("native command journal preserves exact command and refuses foreign origin",async()=>{
 const data=new Map();globalThis.location={origin:"https://smokesignals.420integrated.org"};
 globalThis.window={webkit:{messageHandlers:{smokeNative:{postMessage:async p=>{const [key,op]=p.op.split("-");if(op==="set")data.set(key,p.value);if(op==="clear")data.delete(key);return {id:p.id,ok:true,value:data.get(key)};}}}}};
 const c={commandId:crypto.randomUUID(),action:"create",parts:["draft"],audience:"private"};
 assert.ok(nativeAvailable());await savePending(c);assert.deepEqual(await pendingCommand(),c);await clearPending();assert.equal(await pendingCommand(),null);
 await storeComposer({route:"new",parts:["draft"],audience:"private"});assert.deepEqual(await loadComposer(),{route:"new",parts:["draft"],audience:"private"});
 assert.equal(parsePending('{"action":"create"}'),null);location.origin="https://evil.example";assert.equal(nativeAvailable(),false);await assert.rejects(savePending(c));
});
