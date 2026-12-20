import test from 'node:test';
import assert from 'node:assert/strict';
import {execFileSync} from 'node:child_process';
import {readFileSync} from 'node:fs';
import {derivePaymentId,directSettlementCall,PAYMENT_STATUSES} from '../../src/payment-protocol.mjs';
import {describeDevelopmentContribution,developmentShare,developmentScope,developmentContributionId,DEVELOPMENT_POLICY,DEVELOPMENT_COMPONENT,DEVELOPMENT_ACTION,DEVELOPMENT_BENEFICIARY_ID,DEVELOPMENT_BPS,BPS_DENOMINATOR} from '../../src/development-contribution.mjs';
import {PROTOCOL_REGISTRY,PAY_ROUTER_COMPONENT,REPLAY_COMPONENT,PAY_REPLAY_DOMAIN} from '../../src/contract-discovery.mjs';
const cast=(...args)=>execFileSync('cast',args,{encoding:'utf8'}).trim();
const hash=s=>cast('keccak',s);
const a=n=>'0x'+BigInt(n).toString(16).padStart(40,'0'),h=n=>'0x'+BigInt(n).toString(16).padStart(64,'0');
const source=p=>readFileSync(new URL('../../../'+p,import.meta.url),'utf8');
test('exact payment identity, amount extremes and direct settlement calldata agree byte-for-byte with independent Foundry ABI encoding',()=>{
 for(const amount of ['1','100000',String((1n<<256n)-1n)]){
  const p={invoiceId:h(1),payer:a(500),merchant:a(5),asset:a(6),amountUnits:amount,payQuoteId:h(2),payerNonce:'42'};
  const domain=hash('420/APP/420PAY_PAYMENT_ID');
  const encoded=cast('abi-encode','f(bytes32,bytes32,address,address,address,uint256,address,uint256,bytes32,uint256)',domain,p.invoiceId,p.payer,p.merchant,p.asset,amount,p.asset,amount,p.payQuoteId,p.payerNonce);
  p.paymentId=derivePaymentId(p);assert.equal(p.paymentId,hash(encoded));
  assert.equal(directSettlementCall(p),cast('calldata','executeDirectTokenSplitSettlement(bytes32,address,address,uint256,address[],uint16[],uint8)',p.paymentId,p.payer,p.asset,amount,'['+p.merchant+']','[10000]','0'));
 }
 const s=source('contracts/src/pay/PaymentRegistry420.sol');
 assert.deepEqual(Object.entries(PAYMENT_STATUSES),s.match(/enum Status\s*\{([^}]+)\}/)[1].split(',').map(x=>x.trim()).filter(Boolean).map((n,i)=>[n,i]));
});
test('canonical Registry anchor, component and capability identifiers match owner source',()=>{
 const cfg=JSON.parse(source('contracts/config/genesis-canonical-addresses.json'));
 assert.equal(cfg.anchors.find(x=>x.id==='protocol-registry').address,PROTOCOL_REGISTRY);
 for(const n of ['payment-router','smart-account-factory','capability-registry'])assert.ok(cfg.registry_resolved.some(x=>x.id===n&&!x.address));
 for(const [path,preimage,actual] of [
  ['contracts/src/pay/PayIds420.sol','420/APP/420PAY/PAYMENT_ROUTER',PAY_ROUTER_COMPONENT],
  ['contracts/src/libraries/AppDependencyIds420.sol','420/APP/REPLAY_PROTECTION',REPLAY_COMPONENT],
  ['contracts/src/pay/ReplayDomainIds420.sol','420/PAY/REPLAY/SETTLEMENT/V1',PAY_REPLAY_DOMAIN],
  ...[['420/REVENUE/POLICY/APPLICATION_REVENUE/V1',DEVELOPMENT_POLICY],['420/REVENUE/DEVELOPMENT_COMPENSATION/COMPONENT/V1',DEVELOPMENT_COMPONENT],['420/REVENUE/DEVELOPMENT_COMPENSATION/ACTION/CONTRIBUTE/V1',DEVELOPMENT_ACTION],['420/REVENUE/BENEFICIARY/420_INTEGRATED_LABS/V1',DEVELOPMENT_BENEFICIARY_ID]].map(([p,v])=>['contracts/src/revenue/DevelopmentCompensationIds420.sol',p,v])
 ]){assert.ok(source(path).includes('"'+preimage+'"'));assert.equal(actual,hash(preimage))}
});
test('exact Vault denominator, floor rounding, overflow bounds, dynamic ABI domains and contribution calldata match independent encoders',()=>{
 const s=source('contracts/src/revenue/DevelopmentCompensationVault420.sol');
 assert.match(s,/BPS_DENOMINATOR\s*=\s*10_000/);assert.match(s,/MAX_COMPENSATION_BPS\s*=\s*1_000/);
 assert.equal(DEVELOPMENT_BPS,1000n);assert.equal(BPS_DENOMINATOR,10000n);
 for(const [basis,expected] of [[0n,0n],[9n,0n],[10n,1n],[512n,51n],[513n,51n],[9999n,999n],[10000n,1000n]])assert.equal(developmentShare(basis),expected);
 assert.throws(()=>developmentShare(-1n));assert.throws(()=>developmentShare(1n<<256n));
 const p={source:a(1),sourceApplicationId:h(2),revenueRef:h(3),asset:a(4),vault:a(5),beneficiary:a(6),adjustedCommissionUnits:'512'};
 const d=describeDevelopmentContribution(p);
 assert.equal(d.compensationAmount,'51');assert.equal(d.grossProtocolRevenue,'512');
 assert.equal(d.scopeHash,hash(cast('abi-encode','f(string,bytes32)','420/REVENUE/DEVELOPMENT_COMPENSATION/SCOPE/SOURCE/V1',p.sourceApplicationId)));
 assert.equal(d.contributionId,hash(cast('abi-encode','f(string,address,bytes32,bytes32)','420/REVENUE/DEVELOPMENT_COMPENSATION/CONTRIBUTION/V1',p.source,p.sourceApplicationId,p.revenueRef)));
 assert.equal(d.calldata,cast('calldata','contributeToken(address,bytes32,bytes32,bytes32,uint256,uint16)',p.asset,p.sourceApplicationId,p.revenueRef,DEVELOPMENT_POLICY,'512','1000'));
 assert.equal(d.admission,'UNAUTHORIZED_PROJECTION_ONLY');
 assert.notEqual(developmentContributionId(p.source,p.sourceApplicationId,h(4)),d.contributionId);
 assert.notEqual(developmentScope(h(4)),d.scopeHash);
 assert.throws(()=>describeDevelopmentContribution({...p,adjustedCommissionUnits:'9'}));
 assert.throws(()=>describeDevelopmentContribution({...p,sourceApplicationId:h(0)}));
});
