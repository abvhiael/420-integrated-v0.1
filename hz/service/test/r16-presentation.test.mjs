import test from "node:test";
import assert from "node:assert/strict";
import {createWebPresentation420} from "../src/presentation-reader.mjs";
import {createWorkspaceClient420} from "../../web/workspace-client.mjs";
test("R16 stable catalogue pagination, filtering, withdrawal and checkpoint mismatch",async()=>{
 const cp="0x"+"1".repeat(64),next="0x"+"2".repeat(64);let checkpoint=cp,commitment=cp;
 const catalog=Array.from({length:43},(_,i)=>({recordingId:String(i+1),releaseId:String(i+1),creatorId:i%2?"1":"2",recordingTitle:"Track "+(i+1),disclosure:i%2?"HUMAN":"AI_GENERATED"}));
 const service=createWebPresentation420({readPublicPresentation:async()=>({checkpoint:{hash:checkpoint},commitment,catalog})},{detail:async t=>t});
 const list=payload=>service({operation:"catalog",resourceRef:"catalog",payload});
 const a=await list({page:1});assert.equal(a.data.items.length,20);assert.equal(a.data.total,43);assert.equal(a.data.hasNext,true);
 const b=await list({page:2,checkpoint:cp,commitment:cp});assert.equal(b.data.items[0].recordingId,"21");
 const c=await list({page:3,checkpoint:cp,commitment:cp});assert.equal(c.data.items.length,3);assert.equal(c.data.hasNext,false);
 assert.equal((await list({query:"TRACK 43",creatorId:"2",disclosure:"AI_GENERATED"})).data.total,1);
 assert.equal((await list({query:"no track"})).data.total,0);
 commitment=next;await assert.rejects(list({page:2,checkpoint:cp,commitment:cp}),/STALE_STATE/);
 checkpoint=next;await assert.rejects(list({page:2,checkpoint:cp,commitment:cp}),/STALE_STATE/);
 catalog.splice(0,1);await assert.rejects(service({operation:"detail",resourceRef:"1",payload:{releaseId:"1",checkpoint:next}}),/NOT_FOUND/);
});
test("R16 disconnect revokes pending signing and prevents HTTP mutation",async()=>{
 const account="0x"+"a".repeat(40);let release,started;const startedPromise=new Promise(r=>started=r);let sends=0;
 const client=await createWorkspaceClient420({config:{chainId:31337,networkId:"qualification",serviceId:"0x"+"1".repeat(64),serviceOrigin:"https://example.test"},wallet:{connect:async()=>({account,initialOwner:account,recoveryAuthority:account,owner:account,salt:"0x"+"2".repeat(64),epoch:1}),signMessage:async()=>{started();return new Promise(r=>release=r)}},fetcher:async()=>{sends++;throw Error("unexpected request")}});
 const pending=client.call("workspace","create",account,{name:"Private"},{mutation:true});await startedPromise;client.disconnect();release("0x"+"3".repeat(130));await assert.rejects(pending,/Wallet disconnected/);assert.equal(sends,0);
 await assert.rejects(client.call("workspace","list",account),/Wallet disconnected/);
});