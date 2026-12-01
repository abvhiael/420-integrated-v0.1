import test from 'node:test';
import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';
import sharp from 'sharp';
import {inspectAsset,validateInventory,manifest,budget} from '../scripts/backgammon-art-publish.mjs';
const pin=data=>({name:'backgammon-test.png',bytes:data.length,blob:createHash('sha1').update('blob '+data.length+'\0').update(data).digest('hex'),alphaPolicy:'inspect-transparency',publication:'runtime'});
test('BG-2.2 inventory rejects malformed filenames, duplicate bytes and altered budget',()=>{
 validateInventory(manifest);assert.equal(budget,41925512);
 for(const change of [m=>m.assets[0].name='../outside.png',m=>m.assets[1].name=m.assets[0].name,m=>m.assets[1].blob=m.assets[0].blob,m=>m.runtimeByteBudget++]){
  const m=structuredClone(manifest);change(m);assert.throws(()=>validateInventory(m));
 }
});
test('BG-2.2 real RGBA decode measures transparent, fractional and opaque pixels',async()=>{
 const data=await sharp(Buffer.from([255,0,0,0,255,0,0,128,255,0,0,255]),{raw:{width:3,height:1,channels:4}}).png().toBuffer();
 const r=await inspectAsset(data,pin(data));assert.deepEqual([r.transparent,r.partial,r.opaque],[1,1,1]);assert.equal(r.width,3);
 const modified=Buffer.from(data);modified[modified.length-1]^=1;
 await assert.rejects(inspectAsset(modified,pin(data)));
 const invalid=Buffer.from('not a PNG');await assert.rejects(inspectAsset(invalid,pin(invalid)));
 const invisible=await sharp({create:{width:1,height:1,channels:4,background:{r:0,g:0,b:0,alpha:0}}}).png().toBuffer();await assert.rejects(inspectAsset(invisible,pin(invisible)),/invisible/);
});
test('BG-2.2 decoded pixel fingerprint ignores invisible RGB and detects duplicate appearance',async()=>{
 const make=rgb=>sharp(Buffer.from([...rgb,0,1,2,3,255]),{raw:{width:2,height:1,channels:4}}).png().toBuffer();
 const a=await make([255,0,0]),b=await make([0,255,0]);
 const ra=await inspectAsset(a,pin(a)),rb=await inspectAsset(b,pin(b));assert.equal(ra.pixelHash,rb.pixelHash);
});
