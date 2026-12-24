// HSM-R02: canonical consumed deployment identities, not a deployment manifest.
// Pay GenesisResidentAccess420 uses a Version tuple; Market and Registry use uint32.
import {AbiCoder,keccak256,toUtf8Bytes} from 'ethers';
const id=value=>keccak256(toUtf8Bytes(value));
export const payComponentIds=Object.freeze(Object.fromEntries(Object.entries({
 MerchantRegistry420:'MERCHANT_REGISTRY',PaymentRegistry420:'PAYMENT_REGISTRY',
 InvoiceRegistry420:'INVOICE_REGISTRY',RefundManager420:'REFUND_MANAGER',
 PaymentRouter420:'PAYMENT_ROUTER'
}).map(([name,suffix])=>[name,id('420/APP/420PAY/'+suffix)])));
export const protocolVersions=Object.freeze({
 Registry:4,MarketPolicyRegistry420:1,ListingRegistry420:2,InventoryReservation420:1,
 OrderRegistry420:2,MarketPaySettlementAdapter420:1,
 MerchantRegistry420:Object.freeze([1,0,0]),PaymentRegistry420:Object.freeze([1,0,0]),
 InvoiceRegistry420:Object.freeze([1,0,0]),RefundManager420:Object.freeze([1,0,0]),
 PaymentRouter420:Object.freeze([1,0,0])
});
export function canonicalVersionResult(name){
 const version=protocolVersions[name];
 if(version===undefined)throw Error('Unknown canonical authority version: '+name);
 return Array.isArray(version)?AbiCoder.defaultAbiCoder().encode(['tuple(uint16,uint16,uint16)'],[version]):AbiCoder.defaultAbiCoder().encode(['uint32'],[version]);
}
export const authorityLinks=Object.freeze([
 ['ListingRegistry420','policyRegistry','MarketPolicyRegistry420'],
 ['OrderRegistry420','listingRegistry','ListingRegistry420'],
 ['OrderRegistry420','policyRegistry','MarketPolicyRegistry420'],
 ['OrderRegistry420','inventoryReservation','InventoryReservation420'],
 ['InventoryReservation420','listingRegistry','ListingRegistry420'],
 ['InventoryReservation420','orderRegistry','OrderRegistry420'],
 ['MarketPaySettlementAdapter420','orders','OrderRegistry420'],
 ['MarketPaySettlementAdapter420','payments','PaymentRegistry420'],
 ['MarketPaySettlementAdapter420','invoices','InvoiceRegistry420'],
 ['MarketPaySettlementAdapter420','merchants','MerchantRegistry420'],
 ...Object.keys(payComponentIds).map(name=>[name,'registry','Registry']),
 ['RefundManager420','paymentRegistry','PaymentRegistry420']
].map(Object.freeze));
export const MARKET_DOMAIN=id('420/arbitration/domain/market/v1');
export const MARKET_ORIGIN=id('420/component/market/v1');
// No deployment addresses, service registration or Genesis membership are created here.
export function validateCanonicalBindings(config,fail){
 const rows=[['Registry',config.registry],...Object.entries(config.contracts)];
 const seen=new Set(),components=new Set();
 for(const [name,b] of rows){
  if(!b||typeof b.address!=='string'||!/^0x[0-9a-f]{40}$/i.test(b.address)||/^0x0{40}$/i.test(b.address)||!/^0x[0-9a-f]{64}$/.test(b.codeHash)||/^0x0{64}$/.test(b.codeHash))fail('invalid_authority_binding');
  const address=b.address.toLowerCase();
  if(seen.has(address))fail('aliased_authority_binding');
  seen.add(address);
  if(name==='Registry')continue;
  if(b.versionResult!==canonicalVersionResult(name))fail('unsupported_protocol_version');
  if(payComponentIds[name]&&(b.componentId!==payComponentIds[name]||!Array.isArray(b.registryVersion)||b.registryVersion.length!==3||b.registryVersion.some((v,i)=>v!==protocolVersions[name][i])))fail('invalid_pay_component_version');
  if(b.componentId){
   if(!/^0x[0-9a-f]{64}$/.test(b.componentId)||/^0x0{64}$/.test(b.componentId)||components.has(b.componentId))fail('invalid_component_identity');
   components.add(b.componentId);
  }
 }
 const a=config.arbitration,d=config.identityNames;
 for(const binding of [...(a?[a.router,a.dependencies?.policies,a.dependencies?.cases,a.dependencies?.rulings]:[]),...(d?[d.identity,d.names]:[])]){
  const address=binding?.address?.toLowerCase();
  if(!address||seen.has(address))fail('aliased_authority_binding');
  seen.add(address);
 }
 if((config.arbitrationDomainId!==undefined&&config.arbitrationDomainId!==MARKET_DOMAIN)||(config.arbitrationOriginComponentId!==undefined&&config.arbitrationOriginComponentId!==MARKET_ORIGIN))fail('invalid_market_arbitration_origin');
}
