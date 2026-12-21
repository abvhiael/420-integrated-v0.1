import test from 'node:test';
import assert from 'node:assert/strict';
import {generateKeyPairSync,sign,createHash} from 'node:crypto';
import {canonical} from '../src/canonical.mjs';
import {emitPrivacyMetric,writeOperationalCode} from '../src/privacy-telemetry.mjs';
import {redactedPrivacyTelemetry} from '../src/privacy-retention.mjs';
import {createVaultMalwareScanner} from '../src/vault-malware-scanner.mjs';
import {createPrivateEvidenceVault} from '../src/private-evidence-vault.mjs';
const h='a'.repeat(64),key=generateKeyPairSync('ed25519'),pub=key.publicKey.export({type:'spki',format:'pem'});
test('privacy telemetry only accepts closed event vocabulary and aggregate data, rejects keys and values with private canaries',()=>{
 const logs=[],sink=x=>logs.push(x),canary='sensitive_subject_49_282731';
 emitPrivacyMetric({kind:'sweep',status:'passed',count:1,durationMs:10},sink);writeOperationalCode('LIFTD_PRIVACY_RETENTION_INCOMPLETE',sink);
 assert.throws(()=>emitPrivacyMetric({kind:'sweep',status:'passed',count:1,durationMs:10,[canary]:'private'},sink));
 assert.throws(()=>writeOperationalCode(canary,sink));assert.throws(()=>redactedPrivacyTelemetry({event:canary,domain:'privacy',status:'allowed',count:1,elapsedMs:1}));
 assert.ok(!logs.join('').includes(canary));
});
test('managed vault scanner verifies exact bytes, signed nonce and verdict; malware, tampering and outage fail closed',async()=>{
 let verdict='CLEAN',bad=false,down=false;const bytes=Buffer.from('%PDF-1.4 synthetic'),sha=createHash('sha256').update(bytes).digest('hex');
 const scanner=createVaultMalwareScanner({endpoint:'https://scanner.example/scan',publicKey:pub,credential:'a'.repeat(43),timeoutMs:1000},{clock:()=>1000,transport:async(_u,q)=>{if(down)throw Error('private');const payload={nonce:q.headers['x-scan-nonce'],sha256:bad?h:sha,size:bytes.length,mediaType:'application/pdf',verdict,scannedAt:999,expiresAt:1020};return Response.json({payload,signature:sign(null,Buffer.from(canonical(payload)),key.privateKey).toString('base64')})}});
 assert.equal(await scanner(bytes,'application/pdf',sha),true);verdict='INFECTED';await assert.rejects(()=>scanner(bytes,'application/pdf',sha),{code:'VAULT_DOCUMENT_QUARANTINED'});verdict='CLEAN';bad=true;await assert.rejects(()=>scanner(bytes,'application/pdf',sha),{code:'VAULT_SCAN_BINDING_INVALID'});bad=false;down=true;await assert.rejects(()=>scanner(bytes,'application/pdf',sha),{code:'VAULT_SCAN_UNAVAILABLE'});
});
test('managed vault denies unsigned, altered and replayed proof envelopes',async()=>{
 let mode='signed',old;const binding={driverId:'driver',accountId:'account',vehicleId:'vehicle',kind:'licence',expiresAt:2000};
 const vault=createPrivateEvidenceVault({endpoint:'https://vault.example/proof',publicKey:pub,clock:()=>1000,call:async q=>{const payload={...q,verified:true,encrypted:true,state:'ACTIVE',sha256:h,size:10,mediaType:'application/pdf'};const w={payload,signature:sign(null,Buffer.from(canonical(payload)),key.privateKey).toString('base64')};if(mode==='unsigned')return payload;if(mode==='replay')return old;if(mode==='alter')w.payload.size=11;old=w;return w}});
 assert.equal(await vault.verifyReceipt('doc',binding),true);for(const v of ['unsigned','replay','alter']){mode=v;await assert.rejects(()=>vault.verifyReceipt('doc',binding),{code:'INVALID_VAULT_PROOF'})}
});
