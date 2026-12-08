import test from 'node:test';
import assert from 'node:assert/strict';
import type {
  AssetTransferPageRequest420,
  IndexerPublicApi420,
  LogPageRequest420,
  PageRequest420,
  ProtocolEventPageRequest420,
  SearchResult420,
  TransactionPageRequest420
} from '../src/api-surface.js';
import { INDEXER_API_VERSION_420 } from '../src/api-surface.js';
import type { AddressDto420, AssetTransferDto420, BlockDto420, ProtocolEventDto420, ProtocolObjectStateDto420, TransactionDto420 } from '../src/public-dto.js';
import type { LogDto420, ReceiptDto420 } from '../src/receipt-log-dto.js';
import type { QueryPage420 } from '../src/query-layer.js';
import { routeIndexerHttp420 } from '../src/http-transport.js';

class FakeApi420 implements IndexerPublicApi420 {
  readonly version = INDEXER_API_VERSION_420;
  calls: Array<{ name: string; chainId: bigint; request?: unknown }> = [];

  async health() { return { status: 'ok' as const, apiVersion: 'v1' as const }; }
  async readiness(chainId: bigint) { this.calls.push({ name: 'readiness', chainId }); return { ready: true, databaseReady: true, chainId: chainId.toString(), indexedHead: '10' }; }
  async status(chainId: bigint) { this.calls.push({ name: 'status', chainId }); return { chainId: chainId.toString(), indexedHead: '10', indexedHeadHash: '0x10', indexedHeadTimestamp: '1700000010', finality: { mode: 'finalized' as const, confirmations: null, safeHead: '10' }, lag: null, authoritative: false as const }; }

  async blocks(chainId: bigint, request: PageRequest420 = {}): Promise<QueryPage420<BlockDto420>> { this.calls.push({ name: 'blocks', chainId, request }); return { items: [{ chainId: chainId.toString(), number: '10', hash: '0x10', parentHash: '0x09', timestamp: '1700000010' }], nextCursor: 'next-block' }; }
  async block(chainId: bigint, id: string): Promise<BlockDto420 | null> { this.calls.push({ name: 'block', chainId, request: { id } }); return id === 'missing' ? null : { chainId: chainId.toString(), number: '10', hash: '0x10', parentHash: '0x09', timestamp: '1700000010' }; }
  async transactions(chainId: bigint, request: TransactionPageRequest420 = {}): Promise<QueryPage420<TransactionDto420>> { this.calls.push({ name: 'transactions', chainId, request }); return { items: [], nextCursor: null }; }
  async transaction(chainId: bigint, hash: string): Promise<TransactionDto420 | null> { this.calls.push({ name: 'transaction', chainId, request: { hash } }); return hash === 'missing' ? null : { chainId: chainId.toString(), hash, blockNumber: '10', blockHash: '0x10', transactionIndex: 0, from: '0xfrom', to: '0xto', valueWei: '1', input: '0x' }; }
  async receipt(chainId: bigint, hash: string): Promise<ReceiptDto420 | null> { this.calls.push({ name: 'receipt', chainId, request: { hash } }); return hash === 'missing' ? null : { chainId: chainId.toString(), transactionHash: hash, blockNumber: '10', blockHash: '0x10', transactionIndex: 0, status: 1, contractAddress: null }; }
  async logs(chainId: bigint, request: LogPageRequest420 = {}): Promise<QueryPage420<LogDto420>> { this.calls.push({ name: 'logs', chainId, request }); return { items: [{ chainId: chainId.toString(), blockNumber: '10', blockHash: '0x10', transactionHash: '0xabc', transactionIndex: 0, logIndex: 1, address: '0xcontract', topics: ['0xtopic'], data: '0xdata' }], nextCursor: null }; }
  async address(chainId: bigint, address: string): Promise<AddressDto420 | null> { this.calls.push({ name: 'address', chainId, request: { address } }); return address === 'missing' ? null : { chainId: chainId.toString(), address, isContract: false }; }
  async assetTransfers(chainId: bigint, request: AssetTransferPageRequest420 = {}): Promise<QueryPage420<AssetTransferDto420>> { this.calls.push({ name: 'assetTransfers', chainId, request }); return { items: [], nextCursor: null }; }
  async protocolEvents(chainId: bigint, request: ProtocolEventPageRequest420 = {}): Promise<QueryPage420<ProtocolEventDto420>> { this.calls.push({ name: 'protocolEvents', chainId, request }); return { items: [], nextCursor: null }; }
  async protocolObject(chainId: bigint, protocol: string, objectKey: string): Promise<ProtocolObjectStateDto420 | null> { this.calls.push({ name: 'protocolObject', chainId, request: { protocol, objectKey } }); if (objectKey === 'missing') return null; return { chainId: chainId.toString(), protocol, objectKey, contractAddress: '0xcontract', eventName: 'ProposalActivated', lifecycleState: 'ACTIVE', fields: { proposalId: objectKey }, blockNumber: '10', blockHash: '0x10', transactionHash: '0xabc', transactionIndex: 0, logIndex: 1 }; }
  async treasuryBudget(chainId: bigint, budgetId: string) { this.calls.push({ name: 'treasuryBudget', chainId, request: { budgetId } }); if (budgetId === 'missing') return null; return { chainId: chainId.toString(), budgetId, vaultId:'0x02', category:'0x03', asset:'0x0000000000000000000000000000000000000420', ceiling:'1000', committed:'500', executed:'250', validFrom:'1', validUntil:'100', civicActionHash:'0x04', metadataHash:'0x05', blockNumber:'10', blockHash:'0x10', transactionHash:'0xabc', transactionIndex:0, logIndex:1, authoritative:false as const }; }
  async treasuryAssetPolicy(chainId: bigint, asset: string) { this.calls.push({ name: 'treasuryAssetPolicy', chainId, request: { asset } }); return { chainId: chainId.toString(), asset, allowed:true, maxSingleDisbursement:'10', maxEpochDisbursement:'20', epochSeconds:'60', revision:'1', blockNumber:'10',blockHash:'0x10',transactionHash:'0xabc',transactionIndex:0,logIndex:1,authoritative:false as const }; }
  async treasuryDisbursement(chainId: bigint, disbursementId: string) { this.calls.push({ name: 'treasuryDisbursement', chainId, request: { disbursementId } }); if (disbursementId === 'missing') return null; return { chainId: chainId.toString(), disbursementId, budgetId:'0x01', recipient:'0x00000000000000000000000000000000000000aa', asset:'0x0000000000000000000000000000000000000420', amount:'250', notBefore:'1', expiresAt:'100', civicActionHash:'0x04', purposeHash:'0x06', vaultReleaseHash:null, executor:null, state:'SCHEDULED' as const, blockNumber:'10', blockHash:'0x10', transactionHash:'0xabc', transactionIndex:0, logIndex:1, authoritative:false as const }; }
  async grantsProgram(chainId: bigint, programId: string) { this.calls.push({ name:'grantsProgram', chainId, request:{ programId } }); return null; }
  async grantsApplication(chainId: bigint, applicationId: string) { this.calls.push({ name:'grantsApplication', chainId, request:{ applicationId } }); return null; }
  async grantsAward(chainId: bigint, awardId: string) { this.calls.push({ name:'grantsAward', chainId, request:{ awardId } }); return null; }
  async grantsMilestone(chainId: bigint, milestoneId: string) { this.calls.push({ name:'grantsMilestone', chainId, request:{ milestoneId } }); return null; }
  async aiProviders(chainId: bigint, request: PageRequest420 = {}) { this.calls.push({ name:'aiProviders', chainId, request }); return { items:[], nextCursor:null }; }
  async aiProvider(chainId: bigint, providerId: string) { this.calls.push({ name:'aiProvider', chainId, request:{ providerId } }); return providerId==='missing'?null:{ schemaVersion:'420-ai-read-v1' as const, chainId:chainId.toString(), providerId, operatorAccount:'0x1', settlementAccount:'0x2', stakeRef:'0x3', computeProviderRef:'0x4', metadataHash:null, revision:null, state:'ACTIVE', blockNumber:'1', blockHash:'0x1', transactionHash:'0x2', transactionIndex:0, logIndex:0, authoritative:false as const }; }
  async aiModels(chainId: bigint, request: PageRequest420 = {}) { this.calls.push({ name:'aiModels', chainId, request }); return { items:[], nextCursor:null }; }
  async aiModel(chainId: bigint, modelId: string) { this.calls.push({ name:'aiModel', chainId, request:{ modelId } }); return modelId==='missing'?null:{ schemaVersion:'420-ai-read-v1' as const, chainId:chainId.toString(), modelId, creator:'0x1', metadataHash:'0x2', licensePolicyId:'0x3', revision:null, state:'ACTIVE', blockNumber:'1', blockHash:'0x1', transactionHash:'0x2', transactionIndex:0, logIndex:0, authoritative:false as const }; }
  async aiModelVersions(chainId: bigint, request: PageRequest420 = {}) { this.calls.push({ name:'aiModelVersions', chainId, request }); return { items:[], nextCursor:null }; }
  async aiModelVersion(chainId: bigint, modelVersionId: string) { this.calls.push({ name:'aiModelVersion', chainId, request:{ modelVersionId } }); return modelVersionId==='missing'?null:{ schemaVersion:'420-ai-read-v1' as const, chainId:chainId.toString(), modelVersionId, modelId:'0x1', version:'1', artifactHash:'0x2', artifactManifestHash:'0x3', deprecated:false, blockNumber:'1', blockHash:'0x1', transactionHash:'0x2', transactionIndex:0, logIndex:0, authoritative:false as const }; }
  async aiDeployments(chainId: bigint, request: PageRequest420 = {}) { this.calls.push({ name:'aiDeployments', chainId, request }); return { items:[], nextCursor:null }; }
  async aiDeployment(chainId: bigint, deploymentId: string) { this.calls.push({ name:'aiDeployment', chainId, request:{ deploymentId } }); return deploymentId==='missing'?null:{ schemaVersion:'420-ai-read-v1' as const, chainId:chainId.toString(), deploymentId, providerId:'0x1', modelVersionId:'0x2', computeOfferRef:'0x3', endpointManifestHash:null, revision:null, state:'ACTIVE', blockNumber:'1', blockHash:'0x1', transactionHash:'0x2', transactionIndex:0, logIndex:0, authoritative:false as const }; }
  async aiJobs(chainId: bigint, request: PageRequest420 = {}) { this.calls.push({ name:'aiJobs', chainId, request }); return { items:[], nextCursor:null }; }
  async aiJob(chainId: bigint, jobId: string) { this.calls.push({ name:'aiJob', chainId, request:{ jobId } }); return jobId==='missing'?null:{ schemaVersion:'420-ai-read-v1' as const, chainId:chainId.toString(), jobId, requester:'0x1', modelVersionId:'0x2', workloadClass:'0x3', maxSpend:'1', deadline:'2', creation:{blockNumber:'1',blockHash:'0x1',transactionHash:'0x2',transactionIndex:0,logIndex:0}, fundingRef:null, fundedAmount:null, computeRequestId:null, computeJobId:null, providerId:null, status:'CREATED', resultHash:null, resultManifestHash:null, disputeRef:null, disputeUpheld:null, resolutionRef:null, payer:null, escrowProviderId:null, escrowAmount:null, vaultRef:null, beneficiary:null, releasedTo:null, releasedAmount:null, refundedTo:null, refundedAmount:null, settlementRef:null, escrowState:null, blockNumber:'1', blockHash:'0x1', transactionHash:'0x2', transactionIndex:0, logIndex:0, authoritative:false as const }; }
  async aiPolicies(chainId: bigint, request: PageRequest420 = {}) { this.calls.push({ name:'aiPolicies', chainId, request }); return { items:[], nextCursor:null }; }
  async aiPolicy(chainId: bigint, policyId: string) { this.calls.push({ name:'aiPolicy', chainId, request:{ policyId } }); return policyId==='missing'?null:{ schemaVersion:'420-ai-read-v1' as const, chainId:chainId.toString(), policyId, revision:'1', workloadClass:'0x1', verificationProfileId:'0x2', maxSpend420:'1', maxDeadlineSeconds:'2', active:true, privacyPolicyId:null, servicePricingPolicyId:null, blockNumber:'1', blockHash:'0x1', transactionHash:'0x2', transactionIndex:0, logIndex:0, authoritative:false as const }; }
  async aiReputations(chainId: bigint, request: PageRequest420 = {}) { this.calls.push({ name:'aiReputations', chainId, request }); return { items:[], nextCursor:null }; }
  async aiReputation(chainId: bigint, providerId: string) { this.calls.push({ name:'aiReputation', chainId, request:{ providerId } }); return providerId==='missing'?null:{ schemaVersion:'420-ai-read-v1' as const, chainId:chainId.toString(), providerId, completed:'1', disputed:'0', upheld:'0', failed:'0', latestEvidenceId:null, latestOutcome:null, blockNumber:'1', blockHash:'0x1', transactionHash:'0x2', transactionIndex:0, logIndex:0, authoritative:false as const }; }
  async search(chainId: bigint, term: string, limit?: number): Promise<SearchResult420[]> { this.calls.push({ name: 'search', chainId, request: { term, limit } }); return [{ type: 'block', key: '10', value: '0x10' }]; }
}

test('HTTP transport exposes health readiness and indexer status metadata', async () => {
  const api = new FakeApi420();
  const health = await routeIndexerHttp420(api, 'GET', '/health');
  const ready = await routeIndexerHttp420(api, 'GET', '/ready?chainId=420');
  const status = await routeIndexerHttp420(api, 'GET', '/v1/status?chainId=420');
  assert.equal(health.status, 200);
  assert.deepEqual(health.body, { apiVersion: 'v1', data: { status: 'ok', apiVersion: 'v1' } });
  assert.equal(ready.status, 200);
  assert.equal(status.status, 200);
  assert.deepEqual(api.calls, [{ name: 'readiness', chainId: 420n }, { name: 'status', chainId: 420n }]);
});

test('HTTP transport routes paged block requests through the stable public API', async () => {
  const api = new FakeApi420();
  const result = await routeIndexerHttp420(api, 'GET', '/v1/blocks?chainId=420&limit=25&direction=asc&cursor=abc');
  assert.equal(result.status, 200);
  assert.deepEqual(api.calls[0], { name: 'blocks', chainId: 420n, request: { cursor: 'abc', limit: 25, direction: 'asc' } });
});

test('HTTP transport routes direct block, transaction, receipts, logs and address resources', async () => {
  const api = new FakeApi420();
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/blocks/10?chainId=420')).status, 200);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/transactions/0xabc?chainId=420')).status, 200);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/transactions/0xabc/receipt?chainId=420')).status, 200);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/logs?chainId=420&address=0xcontract')).status, 200);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/addresses/0xdef?chainId=420')).status, 200);
});

test('HTTP transport routes direct protocol object state with encoded keys', async () => {
  const api = new FakeApi420();
  const result = await routeIndexerHttp420(api, 'GET', '/v1/protocols/420Governance/objects/proposal%3A0xabc?chainId=420');
  assert.equal(result.status, 200);
  assert.deepEqual(api.calls[0], { name: 'protocolObject', chainId: 420n, request: { protocol: '420Governance', objectKey: 'proposal:0xabc' } });
});


test('HTTP transport exposes non-authoritative Treasury budget and disbursement state', async () => {
  const api = new FakeApi420();
  const budget = await routeIndexerHttp420(api, 'GET', '/v1/treasury/budgets/0xabc?chainId=420');
  const disbursement = await routeIndexerHttp420(api, 'GET', '/v1/treasury/disbursements/0xdef?chainId=420');
  assert.equal(budget.status, 200);
  assert.equal(disbursement.status, 200);
  assert.equal((budget.body as { data: { authoritative: boolean } }).data.authoritative, false);
  assert.equal((disbursement.body as { data: { authoritative: boolean } }).data.authoritative, false);
  assert.deepEqual(api.calls, [
    { name:'treasuryBudget', chainId:420n, request:{ budgetId:'0xabc' } },
    { name:'treasuryDisbursement', chainId:420n, request:{ disbursementId:'0xdef' } }
  ]);
});

test('HTTP transport returns stable 404 envelopes for missing direct resources', async () => {
  const api = new FakeApi420();
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/blocks/missing?chainId=420')).status, 404);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/transactions/missing?chainId=420')).status, 404);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/transactions/missing/receipt?chainId=420')).status, 404);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/addresses/missing?chainId=420')).status, 404);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/protocols/420Governance/objects/missing?chainId=420')).status, 404);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/treasury/budgets/missing?chainId=420')).status, 404);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/treasury/disbursements/missing?chainId=420')).status, 404);
});

test('HTTP transport parses transaction, asset, protocol and search filters', async () => {
  const api = new FakeApi420();
  await routeIndexerHttp420(api, 'GET', '/v1/transactions?chainId=420&address=0xabc');
  await routeIndexerHttp420(api, 'GET', '/v1/assets/transfers?chainId=420&assetKey=native%3A420&address=0xabc&beforeBlock=100');
  await routeIndexerHttp420(api, 'GET', '/v1/protocols/events?chainId=420&protocol=420Governance&objectKey=proposal%3A0xabc');
  await routeIndexerHttp420(api, 'GET', '/v1/search?chainId=420&q=10&limit=5');
  assert.equal(api.calls.length, 4);
});

test('HTTP transport exposes version metadata without requiring a chain id', async () => {
  const result = await routeIndexerHttp420(new FakeApi420(), 'GET', '/v1');
  assert.equal(result.status, 200);
  assert.deepEqual(result.body, { apiVersion: 'v1', data: { version: 'v1' } });
});

test('HTTP transport fails closed on invalid query parameters and unknown routes', async () => {
  const api = new FakeApi420();
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/blocks')).status, 400);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/blocks?chainId=420&limit=201')).status, 400);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/blocks?chainId=420&direction=sideways')).status, 400);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/search?chainId=420')).status, 400);
  assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/nope?chainId=420')).status, 404);
  assert.equal((await routeIndexerHttp420(api, 'POST', '/v1/blocks?chainId=420')).status, 405);
  assert.equal(api.calls.length, 0);
});

test('HTTP transport exposes AI read collections and direct resources with stable pagination inputs', async () => {
  const api=new FakeApi420();
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/providers?chainId=420&limit=5&direction=asc')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/models/0xabc?chainId=420')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/model-versions/0xdef?chainId=420')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/deployments/0x123?chainId=420')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/jobs/0x456?chainId=420')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/jobs/missing?chainId=420')).status,404);
  assert.deepEqual(api.calls[0],{name:'aiProviders',chainId:420n,request:{cursor:undefined,limit:5,direction:'asc'}});
});


test('HTTP transport exposes AI policy and reputation read surfaces without authority claims', async () => {
  const api=new FakeApi420();
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/policies?chainId=420&limit=10')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/policies/0xabc?chainId=420')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/reputation?chainId=420')).status,200);
  assert.equal((await routeIndexerHttp420(api,'GET','/v1/ai/reputation/0xdef?chainId=420')).status,200);
});

test('HTTP transport exposes optional non-authoritative Compute projections', async () => {
  const api=new FakeApi420() as FakeApi420 & any;
  api.computeJob=async(chainId:bigint,jobId:string)=>({schemaVersion:'420-compute-read-v1',chainId:chainId.toString(),jobId,requestId:'0x'+'01'.repeat(32),owner:'0x'+'02'.repeat(20),manifestHash:'0x'+'03'.repeat(32),workloadType:'0x'+'04'.repeat(32),status:'VERIFIED',revision:'3',worker:null,assignmentRef:null,resultCommitment:null,verifier:null,verificationRef:null,approved:null,blockNumber:'1',blockHash:'0x1',transactionHash:'0x2',transactionIndex:0,logIndex:0,authoritative:false});
  const id='0x'+'aa'.repeat(32);const result=await routeIndexerHttp420(api,'GET','/v1/compute/jobs/'+id+'?chainId=420');assert.equal(result.status,200);assert.equal((result.body as any).data.authoritative,false);
});
test('HTTP transport fails closed when optional Compute projection support is unavailable', async () => {
  const id='0x'+'aa'.repeat(32);const result=await routeIndexerHttp420(new FakeApi420(),'GET','/v1/compute/jobs/'+id+'?chainId=420');assert.equal(result.status,503);
});

test('HTTP transport exposes bounded Compute collections for 420Compute application',async()=>{const api=new FakeApi420() as FakeApi420 & any;api.computeJobs=async(chainId:bigint,request:any)=>{api.calls.push({name:'computeJobs',chainId,request});return{items:[],nextCursor:null};};api.computeRewards=async(chainId:bigint,request:any)=>{api.calls.push({name:'computeRewards',chainId,request});return{items:[],nextCursor:null};};assert.equal((await routeIndexerHttp420(api,'GET','/v1/compute/jobs?chainId=420&owner=0x0000000000000000000000000000000000000001&limit=5')).status,200);assert.equal((await routeIndexerHttp420(api,'GET','/v1/compute/rewards?chainId=420&beneficiary=0x0000000000000000000000000000000000000001')).status,200);assert.equal(api.calls.at(-2)?.name,'computeJobs');assert.equal(api.calls.at(-1)?.name,'computeRewards');});
test('HTTP transport exposes Compute reputation and stake references',async()=>{const api=new FakeApi420() as FakeApi420 & any;const id='0x'+'ab'.repeat(32);api.computeReputationReference=async()=>({referenceId:id,authoritative:false});api.computeStakeReference=async()=>({referenceId:id,authoritative:false});assert.equal((await routeIndexerHttp420(api,'GET','/v1/compute/reputation/'+id+'?chainId=420')).status,200);assert.equal((await routeIndexerHttp420(api,'GET','/v1/compute/stake/'+id+'?chainId=420')).status,200);});

test('HTTP transport exposes contributor-scoped Compute contribution records',async()=>{const api=new FakeApi420() as FakeApi420 & any;api.computeContributions=async(chainId:bigint,request:any)=>{api.calls.push({name:'computeContributions',chainId,request});return{items:[],nextCursor:null};};const account='0x0000000000000000000000000000000000000001';const result=await routeIndexerHttp420(api,'GET','/v1/compute/contributions?chainId=420&contributor='+account+'&limit=10');assert.equal(result.status,200);assert.equal(api.calls.at(-1)?.name,'computeContributions');assert.equal((api.calls.at(-1)?.request as any).contributor,account);});

 test('Treasury asset-policy route exposes a derived result and rejects malformed addresses', async () => {
 const api = new FakeApi420();
 const asset = '0x' + '0'.repeat(40);
 const response = await routeIndexerHttp420(api, 'GET', '/v1/treasury/asset-policies/'+asset+'?chainId=420');
 assert.equal(response.status, 200);
 assert.equal((await routeIndexerHttp420(api, 'GET', '/v1/treasury/asset-policies/invalid?chainId=420')).status, 400);
 });
