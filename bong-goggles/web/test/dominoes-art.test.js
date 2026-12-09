import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,readFile,writeFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {resolve} from 'node:path';
import sharp from 'sharp';
import {auditInventory,publishDominoesArt,verifyDominoesArt,validatePips,prefix,budget,tileNames,runtimeNames} from '../scripts/dominoes-art-publish.mjs';
const root=resolve(import.meta.dirname,'..');
test('DM-2 exact original inventory and all 28 decoded pip layouts',async()=>{
 const audit=await auditInventory(root);
 assert.equal(audit.assets.length,82);
 assert.equal(tileNames.length,28);
 assert.equal(runtimeNames.length,79);
 assert.equal(audit.runtimeByteBudget,2124771);
});
test('DM-2 pip geometry rejects swapped faces, missing and extra marks',async()=>{
 const {data,info}=await sharp(await readFile(resolve(root,prefix,'dominoes-tile-0-1.png'))).ensureAlpha().raw().toBuffer({resolveWithObject:true});
 const check=(buf,name='dominoes-tile-0-1.png')=>validatePips(buf,info.width,info.height,name);
 check(data);
 assert.throws(()=>check(data,'dominoes-tile-1-1.png'));
 assert.throws(()=>check(data,'dominoes-tile-0-0.png'));
 const removed=Buffer.from(data);
 for(let y=172;y<=190;y++)for(let x=55;x<=73;x++)removed.fill(255,(y*128+x)*4,(y*128+x)*4+4);
 assert.throws(()=>check(removed));
 const extra=Buffer.from(data);extra.fill(0,(75*128+48)*4,(75*128+48)*4+3);extra[(75*128+48)*4+3]=255;
 assert.throws(()=>check(extra));
});
test('DM-2 runtime publication exact bytes, no reference sheets or unexpected assets',async()=>{
 const out=await mkdtemp(resolve(tmpdir(),'dm2-'));
 try{
  await publishDominoesArt(root,out);
  assert.equal(await verifyDominoesArt(out,root),budget);
  const extra=resolve(out,prefix,'unexpected.png');await writeFile(extra,Buffer.from('extra'));
  await assert.rejects(verifyDominoesArt(out,root));await rm(extra);
  const tile=resolve(out,prefix,tileNames[0]);const data=await readFile(tile);
  await writeFile(tile,Buffer.concat([data,Buffer.from([0])]));
  await assert.rejects(verifyDominoesArt(out,root));
 }finally{await rm(out,{recursive:true,force:true});}
});
