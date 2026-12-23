import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,readFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {resolve} from 'node:path';
import {cribbageLogoPaths,cribbageLogoBudget,publishCribbageLogos,verifyCribbageLogos,verifyCribbageLogo} from '../scripts/cribbage-logo-publish.mjs';
test('Cribbage logos publish byte-exact transparent PNGs within their separate budget',async()=>{
 const root=resolve(import.meta.dirname,'..'),out=await mkdtemp(resolve(tmpdir(),'bg-cribbage-logos-'));
 try{
  assert.equal(cribbageLogoPaths.size,2);
  assert.equal(await verifyCribbageLogos(root),cribbageLogoBudget);
  await publishCribbageLogos(root,out);
  assert.equal(await verifyCribbageLogos(out),cribbageLogoBudget);
  for(const path of cribbageLogoPaths){
   const source=await readFile(resolve(root,path));
   assert.deepEqual(await readFile(resolve(out,path)),source);
   const tampered=Buffer.from(source);tampered[tampered.length-1]^=1;
   await assert.rejects(verifyCribbageLogo(path,tampered),/Invalid or altered/);
  }
 }finally{await rm(out,{recursive:true,force:true});}
});
