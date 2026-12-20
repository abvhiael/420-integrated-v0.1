import {AuthError} from './auth.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
const fail=()=>{throw new AuthError('CANONICAL_DISCOVERY_MISMATCH',403)};
const hash=s=>keccak256Hex(new TextEncoder().encode(s));
const selector=s=>hash(s).slice(0,10);
const address=x=>typeof x==='string'&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const word=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x);
const decodeAddress=x=>{if(!word(x)||!/^0x0{24}/.test(x))fail();const a='0x'+x.slice(-40);if(!address(a))fail();return a};
const hashCode=x=>{if(typeof x!=='string'||!/^0x(?:[0-9a-f]{2})+$/.test(x))fail();return keccak256Hex(Buffer.from(x.slice(2),'hex'))};
export const PROTOCOL_REGISTRY='0x0000000000000000000000000000000000000434';
export const PAY_ROUTER_COMPONENT=hash('420/APP/420PAY/PAYMENT_ROUTER');
export const REPLAY_COMPONENT=hash('420/APP/REPLAY_PROTECTION');
export const PAY_REPLAY_DOMAIN=hash('420/PAY/REPLAY/SETTLEMENT/V1');
/** Verified catalogue is discovery, not spending authority. Check active Registry
 * resolution, exact runtime bytes and replay state on one canonical block. */
export async function verifyPayDiscovery(sdk,intent){
 try{
  if(typeof sdk?.rpc!=='function'||typeof sdk?.contract!=='function'||sdk.network?.chainId!==BigInt(intent.chainId)||
    !address(intent.target)||!word(intent.paymentId))fail();
  const entry=sdk.contract('PaymentRouter420'),registry=sdk.contract('ProtocolRegistry');
  if(entry?.verified!==true||entry.address?.toLowerCase()!==intent.target||
    registry?.verified!==true||registry.address?.toLowerCase()!==PROTOCOL_REGISTRY)fail();
  const rpc=(method,params=[])=>sdk.rpc({method,params});
  const [chain,block]=await Promise.all([rpc('eth_chainId'),rpc('eth_getBlockByNumber',['latest',false])]);
  if(typeof chain!=='string'||!/^0x[0-9a-f]+$/.test(chain)||BigInt(chain)!==BigInt(intent.chainId)||
    !block||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(block.number)||!word(block.hash))fail();
  const call=(to,signature,arg)=>rpc('eth_call',[{to,data:selector(signature)+arg.slice(2)},block.number]);
  const code=to=>rpc('eth_getCode',[to,block.number]);
  async function resolved(component){
   const [a,active,expected]=await Promise.all([call(PROTOCOL_REGISTRY,'resolve(bytes32)',component),
    call(PROTOCOL_REGISTRY,'isActive(bytes32)',component),call(PROTOCOL_REGISTRY,'runtimeCodeHash(bytes32)',component)]);
   const target=decodeAddress(a);
   if(active!=='0x'+'0'.repeat(63)+'1'||!word(expected)||hashCode(await code(target))!==expected)fail();
   return target;
  }
  const [router,replay]=await Promise.all([resolved(PAY_ROUTER_COMPONENT),resolved(REPLAY_COMPONENT)]);
  if(router!==intent.target)fail();
  const [used,shared,finalBlock,finalChain]=await Promise.all([call(router,'consumedPaymentAuthorization(bytes32)',intent.paymentId),
    call(replay,'isConsumed(bytes32)',intent.paymentId),rpc('eth_getBlockByNumber',[block.number,false]),rpc('eth_chainId')]);
  const zero='0x'+'0'.repeat(64);
  if(used!==zero||shared!==zero||finalBlock?.hash!==block.hash||finalBlock?.number!==block.number||finalChain!==chain||
    sdk.contract('PaymentRouter420')?.verified!==true||sdk.contract('PaymentRouter420')?.address?.toLowerCase()!==intent.target||
    sdk.contract('ProtocolRegistry')?.verified!==true||sdk.contract('ProtocolRegistry')?.address?.toLowerCase()!==PROTOCOL_REGISTRY)fail();
  return Object.freeze({router,replay,blockHash:block.hash,blockNumber:block.number});
 }catch{fail()}
}
