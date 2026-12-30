import test from 'node:test';import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import {transferScopedUpload,admissionFromForm} from '../core/upload.js';
const fields={visibility:'PRIVATE',objectId:'0x'+'1'.repeat(64),manifestId:'0x'+'2'.repeat(64),agreementId:'0x'+'3'.repeat(64),capacityReservationId:'0x'+'4'.repeat(64),commitmentId:'0x'+'5'.repeat(64),nodeId:'0x'+'6'.repeat(64),rightsSubjectId:'0x'+'7'.repeat(64),rightId:'0x'+'8'.repeat(64),sha256:'a'.repeat(64)};
test('DT08 canonical references, bounded parts and cold resume without browser identity',async()=>{
 const data=new Uint8Array(48*1024*2+19).fill(42),file=new Blob([data],{type:'video/mp4'});const a=admissionFromForm({get:k=>fields[k]},file);
 assert.equal(a.object_id,fields.objectId);assert.equal('owner_ref' in a,false);assert.equal('id' in a,false);assert.equal(a.commitment_id,fields.commitmentId);
 const fullArrayBuffer=file.arrayBuffer.bind(file);file.arrayBuffer=()=>{throw Error('whole file buffering forbidden');};
 let offset=48*1024,calls=0;const v=()=>({upload_id:'1'.repeat(64),asset_id:'asset',size_bytes:file.size,offset,state:'RECEIVING',expires_at:new Date(Date.now()+60000).toISOString(),chunk_bytes:48*1024});
 const owner={async admitUpload(p){assert.deepEqual(p,a);return v();},async appendUpload(id,p){assert.equal(id,v().upload_id);assert.equal(p.offset,offset);const b=Buffer.from(p.data,'base64');assert.ok(b.length<=48*1024);assert.equal(p.sha256,createHash('sha256').update(b).digest('hex'));offset+=b.length;calls++;return v();},async finishUpload(){return {...v(),state:'STORED'};}};
 const out=await transferScopedUpload(owner,a,file,()=>{});assert.equal(out.offset,file.size);assert.equal(calls,2);
 await assert.rejects(async()=>transferScopedUpload({...owner,async admitUpload(){return {...v(),size_bytes:1};}},a,file,()=>{}),/Invalid scoped/);
 assert.throws(()=>admissionFromForm({get:k=>k==='manifestId'?'invented':fields[k]},file),/canonical/);
});
