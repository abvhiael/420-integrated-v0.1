import test,{before,after} from 'node:test';
import assert from 'node:assert/strict';
import {randomBytes,createHash,generateKeyPairSync} from 'node:crypto';
import {readFileSync} from 'node:fs';
import {createDatabasePool,migrate} from '../../src/postgres-store.mjs';
import {createPostgresDriverOnboardingStore} from '../../src/postgres-driver-onboarding.mjs';
import {createPrivateEvidenceAuthority,servePrivateEvidenceAuthority} from '../../src/private-evidence-authority.mjs';
import {createPrivateEvidenceVault} from '../../src/private-evidence-vault.mjs';
import {createProviderClient} from '../../src/runtime-provider.mjs';
import {createDriverOnboardingService} from '../../src/driver-onboarding.mjs';
import {createDriverOnboardingReviewService} from '../../src/driver-onboarding-review.mjs';
import {createHttpHandler} from '../../src/http.mjs';
assert.ok(process.env.LIFTD_DATABASE_URL&&process.env.LIFTD_VAULT_DATABASE_URL,'Two isolated PostgreSQL databases required');
const password='r08_qualification_only';
let appPool,admin,vaultPool,server,authority,client,vault,handler,clock=1000,offline=false;
const driver='r08_driver',account='r08_account',vehicle='r08_vehicle',operator='r08_operator',operatorAccount='r08_operator_account';
const access='a'.repeat(43),reviewAccess='b'.repeat(43),self='c'.repeat(43);
const proofKey=generateKeyPairSync('ed25519');
const cfg={proofSigningKey:proofKey.privateKey.export({type:'pkcs8',format:'pem'}),publicOrigin:'https://vault.example',applicationOrigin:'https://liftd.example',credential:randomBytes(32).toString('base64url'),adminCredential:randomBytes(32).toString('base64url'),capabilityKey:randomBytes(32).toString('base64'),activeKey:'v1',keys:{v1:randomBytes(32).toString('base64')}};
const bytes=Buffer.from('%PDF-1.4\nR08 private synthetic document\n%%EOF\n');
const sha256=createHash('sha256').update(bytes).digest('hex');
const bind=(kind='licence',v=vehicle,expiry=3000)=>({driverId:driver,accountId:account,vehicleId:v,kind,expiresAt:expiry});
const payload=(rev,kind='licence',v=vehicle,expiry=3000)=>({driverId:driver,vehicleId:v,kind,expiresAt:expiry,expectedRevision:rev,commandId:'upload_'+rev+'_'+kind,sha256,size:bytes.length,mediaType:'application/pdf'});
const callVault=async(url,options)=>{if(offline)throw Error('vault outage');const u=new URL(url);return fetch('http://127.0.0.1:'+server.port+u.pathname,options)};
async function start(){
 const url=new URL(process.env.LIFTD_VAULT_DATABASE_URL);url.username='liftd_evidence_runtime';url.password=password;vaultPool=createDatabasePool({connectionString:url.href});
 authority=createPrivateEvidenceAuthority({config:cfg,pool:vaultPool,clock:()=>clock,scanner:async(content,type,digest)=>createHash('sha256').update(content).digest('hex')===digest&&type==='application/pdf'});
 assert.equal(await authority.ready(),true);
 server=await servePrivateEvidenceAuthority({authority,config:cfg,port:0});
 client=createProviderClient({endpoint:cfg.publicOrigin+'/v1/evidence/proof',healthEndpoint:cfg.publicOrigin+'/internal/ready',credential:cfg.credential},{media:'application/json',transport:callVault,timeoutMs:3000});
 vault=createPrivateEvidenceVault({call:client.call,endpoint:cfg.publicOrigin+'/v1/evidence/proof',publicKey:proofKey.publicKey.export({type:'spki',format:'pem'}),clock:()=>clock});
 const store=createPostgresDriverOnboardingStore(appPool);
 const authenticator={authorize:async(token,scope)=>{
  if(scope.resource!=='account:'+driver)throw Error('foreign driver');
  const role=token===access?'driver':token===reviewAccess||token===self?'operator':null;
  if(!role||scope.action!==(role==='driver'?'onboarding.manage':'onboarding.review'))throw Error('denied');
  return {role,subject:role==='driver'?driver:operator,accountId:role==='driver'||token===self?account:operatorAccount,sessionId:'r08_session_'+role,expiresAt:clock+120};
 }};
 const onboarding=createDriverOnboardingService({authenticator,store,clock:()=>clock,preparePrivateUpload:vault.prepareUpload,verifyPrivateReceipt:vault.verifyReceipt});
 const review=createDriverOnboardingReviewService({authenticator,store,clock:()=>clock,verifyPrivateReceipt:vault.verifyReceipt,preparePrivateReview:vault.prepareReview,verifyIndependentDecision:async(attestation,b)=>attestation==='independent'?{...b,status:'APPROVED',remediation:[],authorityRef:'transport_review',expiresAt:clock+100}:attestation==='remediate'?{...b,status:'REMEDIATION_REQUIRED',remediation:['document_invalid'],authorityRef:'transport_review',expiresAt:clock+100}:null});
 handler=createHttpHandler(undefined,undefined,undefined,undefined,undefined,undefined,undefined,onboarding,review);
}
const root='/v1/rideshare/drivers/'+driver+'/onboarding';
async function app(token,tail='',body){return handler(new Request('https://liftd.example'+root+tail,{method:body?'POST':'GET',headers:{authorization:'Bearer '+token,...(body?{'content-type':'application/json'}:{})},...(body?{body:JSON.stringify(body)}:{})}))}
async function upload(grant,content=bytes,type='application/pdf',origin=cfg.applicationOrigin){
 return callVault(grant.url,{method:'POST',headers:{origin,authorization:'Bearer '+grant.capability,'content-type':type},body:content});
}
async function read(grant){return callVault(grant.url,{method:'GET',headers:{origin:cfg.applicationOrigin,authorization:'Bearer '+grant.capability}})}
async function prepare(p){const res=await app(access,'/upload',p);assert.equal(res.status,200);return res.json()}
async function submit(ref,rev,kind='licence',v=vehicle,expiry=3000){return app(access,'',{driverId:driver,vehicleId:v,expectedRevision:rev,commandId:'submit_'+rev,documents:[{kind,privateRef:ref,expiresAt:expiry}]})}
async function decision(rev,attestation='independent',token=reviewAccess){return app(token,'/review',{driverId:driver,expectedRevision:rev,commandId:'review_'+rev,attestation})}
before(async()=>{
 appPool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});
 admin=createDatabasePool({connectionString:process.env.LIFTD_VAULT_DATABASE_URL});
 assert.equal((await appPool.query('SELECT current_database() AS db')).rows[0].db,'liftd_qualification');
 assert.equal((await admin.query('SELECT current_database() AS db')).rows[0].db,'liftd_vault_qualification');
 await migrate(appPool);
 await admin.query(readFileSync(new URL('../../evidence-authority/schema.sql',import.meta.url),'utf8'));
 await admin.query("CREATE ROLE liftd_evidence_runtime LOGIN PASSWORD 'r08_qualification_only'");
 await admin.query('GRANT USAGE ON SCHEMA liftd_evidence TO liftd_evidence_runtime; GRANT SELECT,INSERT,UPDATE ON liftd_evidence.documents,liftd_evidence.grants TO liftd_evidence_runtime; GRANT INSERT ON liftd_evidence.audit TO liftd_evidence_runtime; GRANT USAGE ON ALL SEQUENCES IN SCHEMA liftd_evidence TO liftd_evidence_runtime');
 await start();
});
after(async()=>{await server?.stop();await vaultPool?.end();await appPool?.end();await admin?.end()});
let ref;
test('protected direct upload executes actual independent encrypted vault over HTTP, rejects wrong origin/digest and single-use replay',async()=>{
 const p=payload(0),grant=await prepare(p);assert.equal(grant.validUntil,1060);
 assert.equal((await upload(grant,bytes,'application/pdf','https://foreign.example')).status,403);
 const wrong=Buffer.from(bytes);wrong[10]^=1;assert.equal((await upload(grant,wrong)).status,400);
 const completed=await upload(grant);assert.equal(completed.status,200);ref=(await completed.json()).privateRef;
 assert.equal((await upload(grant)).status,403);
 const recovered=await prepare(p);assert.deepEqual(recovered,{completed:true,privateRef:ref});
 const stored=(await admin.query('SELECT * FROM liftd_evidence.documents WHERE private_ref=$1',[ref])).rows[0];
 assert.equal(stored.sha256,sha256);assert.ok(!stored.ciphertext.equals(bytes));assert.equal(stored.iv.length,12);assert.equal(stored.tag.length,16);
 assert.equal((await appPool.query("SELECT to_regclass('liftd_evidence.documents') AS table")).rows[0].table,null);
 assert.equal((await submit(ref,0)).status,200);
});
test('actual vault receipt verification denies foreign account, driver, vehicle and document type; authenticated applicant cannot self-review',async()=>{
 for(const patch of [{accountId:'other'},{driverId:'other'},{vehicleId:'other'},{kind:'insurance'},{expiresAt:3001}])assert.equal(await vault.verifyReceipt(ref,{...bind(),...patch}),false);
 assert.equal((await app(self,'/review')).status,403);
 assert.equal((await decision(1,'independent',self)).status,403);
 assert.notEqual((await app(access,'/review')).status,200);
 const view=await app(reviewAccess,'/review');assert.equal(view.status,200);assert.ok(!JSON.stringify(await view.json()).includes(ref));
});
test('actual reviewer grant decrypts exact bytes once and writes an independent audit event',async()=>{
 const g=await app(reviewAccess,'/review/evidence',{driverId:driver,expectedRevision:1,kind:'licence'});assert.equal(g.status,200);
 const grant=await g.json(),res=await read(grant);assert.equal(res.status,200);assert.deepEqual(Buffer.from(await res.arrayBuffer()),bytes);
 assert.equal((await read(grant)).status,403);
 const row=(await admin.query("SELECT binding FROM liftd_evidence.audit WHERE operation='REVIEW' AND private_ref=$1",[ref])).rows[0];
 assert.equal(row.binding.reviewerAccountId,operatorAccount);
 assert.equal((await decision(1)).status,200);
});
test('actual outage fails closed, restart recovers encrypted evidence, and independent revocation invalidates approval and outstanding review capability',async()=>{
 const g=await app(reviewAccess,'/review/evidence',{driverId:driver,expectedRevision:2,kind:'licence'});assert.equal(g.status,200);const grant=await g.json();
 offline=true;assert.equal((await app(access)).status,503);offline=false;
 await server.stop();await vaultPool.end();await start();
 assert.equal(await vault.verifyReceipt(ref,bind()),true);
 const revoke=await callVault(cfg.publicOrigin+'/v1/evidence/revoke',{method:'POST',headers:{authorization:'Bearer '+cfg.adminCredential,'content-type':'application/json'},body:JSON.stringify({privateRef:ref,binding:bind(),commandId:'revoke_1'})});
 assert.equal(revoke.status,200);assert.equal(await vault.verifyReceipt(ref,bind()),false);
 assert.equal((await read(grant)).status,403);
 const status=await app(access);assert.equal(status.status,200);assert.equal((await status.json()).status,'REMEDIATION_REQUIRED');
 assert.equal((await submit(ref,2)).status,403);
 assert.equal((await decision(2,'remediate')).status,200);
});
test('replacement is scoped, expired grants and documents denied, and no stale review can approve',async()=>{
 const grant=await prepare(payload(3,'licence',vehicle,1200));const response=await upload(grant);assert.equal(response.status,200);const replacement=(await response.json()).privateRef;
 assert.equal((await submit(replacement,3,'licence','foreign_vehicle',1200)).status,403);
 assert.equal((await submit(replacement,3,'licence',vehicle,1200)).status,200);
 const expiring=await prepare(payload(4,'insurance',vehicle,3000));clock=1100;assert.equal((await upload(expiring)).status,403);
 clock=1201;assert.equal((await decision(4)).status,403);assert.equal((await decision(3)).status,409);
 assert.equal((await app(access)).status,200);
});
