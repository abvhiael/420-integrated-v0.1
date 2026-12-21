import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtempSync,writeFileSync,chmodSync,symlinkSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {readPinnedFile,sha256,strictDatabaseOptions,loadR14Runtime} from '../src/r14-managed-config.mjs';
test('managed credential file rejects tampering, permissive modes, symlinks and missing independent pins',()=>{
 const dir=mkdtempSync(join(tmpdir(),'liftd-r14-'));try{
  const path=join(dir,'secret'),link=join(dir,'link'),bytes=Buffer.from('synthetic');
  writeFileSync(path,bytes,{mode:0o600});const digest=sha256(bytes);
  assert.deepEqual(readPinnedFile(path,digest),bytes);
  assert.throws(()=>readPinnedFile(path,'a'.repeat(64)),/DIGEST_MISMATCH/);
  assert.throws(()=>readPinnedFile(path,''),/DIGEST_REQUIRED/);
  symlinkSync(path,link);assert.throws(()=>readPinnedFile(link,digest),/FILE_DENIED/);
  chmodSync(path,0o644);assert.throws(()=>readPinnedFile(path,digest),/FILE_DENIED/);
  assert.throws(()=>loadR14Runtime({LIFTD_DEPLOY_CONFIG_FILE:path}),/RELEASE_UNPINNED/);
 }finally{rmSync(dir,{recursive:true,force:true})}
});
test('PostgreSQL connection uses explicit CA and hostname verification; URL cannot override TLS options',()=>{
 const ca='-----BEGIN CERTIFICATE-----\nfixture';
 const good='postgres://liftd_runtime:fixture@localhost/liftd_qualification?sslmode=verify-full';
 const options=strictDatabaseOptions(good,'liftd_runtime',ca);
 assert.deepEqual(options.ssl,{rejectUnauthorized:true,ca});assert.equal(options.enableChannelBinding,true);
 assert.equal(new URL(options.connectionString).search,'');
 for(const url of [good+'&sslmode=disable',good+'&sslrootcert=/tmp/unsafe',good.replace('verify-full','require'),good.replace('liftd_runtime','postgres'),good+'#unsafe'])assert.throws(()=>strictDatabaseOptions(url,'liftd_runtime',ca),/DATABASE_CONFIG_DENIED/);
});
