import {AuthError} from './auth.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
import {address,bytes32,uint} from './payment-protocol.mjs';
const fail=()=>{throw new AuthError('INVALID_DEVELOPMENT_CONTRIBUTION',403)};
const hash=s=>keccak256Hex(new TextEncoder().encode(s));
const hexHash=s=>keccak256Hex(Buffer.from(s,'hex'));
const word=n=>uint(String(n)).toString(16).padStart(64,'0');
const addr=a=>address(a).slice(2).padStart(64,'0');
const b32=x=>bytes32(x).slice(2);
const dynamicString=s=>{const b=Buffer.from(s,'utf8');return word(b.length)+b.toString('hex').padEnd(Math.ceil(b.length/32)*64,'0')};
export const DEVELOPMENT_BPS=1000n;
export const BPS_DENOMINATOR=10000n;
export const DEVELOPMENT_POLICY=hash('420/REVENUE/POLICY/APPLICATION_REVENUE/V1');
export const DEVELOPMENT_COMPONENT=hash('420/REVENUE/DEVELOPMENT_COMPENSATION/COMPONENT/V1');
export const DEVELOPMENT_ACTION=hash('420/REVENUE/DEVELOPMENT_COMPENSATION/ACTION/CONTRIBUTE/V1');
export const DEVELOPMENT_BENEFICIARY_ID=hash('420/REVENUE/BENEFICIARY/420_INTEGRATED_LABS/V1');
export function developmentShare(basis){
 if(typeof basis!=='bigint'||basis<0n||basis>((1n<<256n)-1n)/DEVELOPMENT_BPS)fail();
 return basis*DEVELOPMENT_BPS/BPS_DENOMINATOR;
}
export function developmentScope(sourceApplicationId){
 return hexHash(word(64)+b32(sourceApplicationId)+dynamicString('420/REVENUE/DEVELOPMENT_COMPENSATION/SCOPE/SOURCE/V1'));
}
export function developmentContributionId(source,sourceApplicationId,revenueRef){
 return hexHash(word(128)+addr(source)+b32(sourceApplicationId)+b32(revenueRef)+dynamicString('420/REVENUE/DEVELOPMENT_COMPENSATION/CONTRIBUTION/V1'));
}
/** Exact unsigned ERC20 descriptor, never a transfer or an authority grant.
 * The Pay/Treasury owner must supply the independently approved adjusted commission
 * basis in settlement asset units. CAD cents must never be passed as token units. */
export function describeDevelopmentContribution({source,sourceApplicationId,revenueRef,asset,vault,beneficiary,adjustedCommissionUnits}){
 const gross=uint(adjustedCommissionUnits),amount=developmentShare(gross);
 if(gross===0n||amount===0n)fail();
 const target=address(vault),recipient=address(beneficiary);
 const calldata=hash('contributeToken(address,bytes32,bytes32,bytes32,uint256,uint16)').slice(0,10)+
  addr(asset)+b32(sourceApplicationId)+b32(revenueRef)+b32(DEVELOPMENT_POLICY)+word(gross)+word(DEVELOPMENT_BPS);
 return Object.freeze({target,value:'0',calldata,source:address(source),sourceApplicationId:bytes32(sourceApplicationId),revenueRef:bytes32(revenueRef),
  asset:address(asset),beneficiary:recipient,beneficiaryId:DEVELOPMENT_BENEFICIARY_ID,policyRef:DEVELOPMENT_POLICY,
  componentId:DEVELOPMENT_COMPONENT,capabilityId:DEVELOPMENT_ACTION,scopeHash:developmentScope(sourceApplicationId),
  contributionId:developmentContributionId(source,sourceApplicationId,revenueRef),grossProtocolRevenue:gross.toString(),
  compensationBps:Number(DEVELOPMENT_BPS),compensationAmount:amount.toString(),admission:'UNAUTHORIZED_PROJECTION_ONLY'});
}
