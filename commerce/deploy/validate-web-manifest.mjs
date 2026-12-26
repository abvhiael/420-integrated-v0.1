import {readFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
const env=process.env,mode=env.COMMERCE_DEPLOYMENT_ENV??'local';
if(!['local','preview','testnet'].includes(mode))throw Error('deployment environment not permitted');
if(!env.COMMERCE_WEB_MANIFEST){
  if(mode==='testnet'||env.COMMERCE_WEB_MANIFEST_SHA256)throw Error('approved testnet manifest required');
  console.log('Unconfigured local/preview build; signing disabled');process.exit(0);
}
if(mode==='preview')throw Error('preview signing is disabled');
const data=readFileSync(env.COMMERCE_WEB_MANIFEST);
if(createHash('sha256').update(data).digest('hex')!==env.COMMERCE_WEB_MANIFEST_SHA256)throw Error('unapproved public manifest');
const c=JSON.parse(data);
const keys=new Set(['schema','environment','chainId','origin','apiUrl','registry','contracts','arbitration','nativePayment']);
if(c.environment!==mode||c.chainId!==env.COMMERCE_EXPECTED_CHAIN_ID||c.origin!==env.COMMERCE_PUBLIC_ORIGIN||Object.keys(c).some(k=>!keys.has(k)))throw Error('public deployment profile mismatch');
function check(value){
 if(value&&typeof value==='object')for(const [k,v] of Object.entries(value)){if(/secret|private|password|credential|token|rpcurl|indexerurl/i.test(k))throw Error('server-only manifest field');check(v);}
}
check(c);
if(Object.hasOwn(c,'nativePayment')){
 const p=c.nativePayment;
 if(!p||Object.keys(p).sort().join(',')!=='approved,native420AcceptedAssetsHash'||p.approved!==true||!/^0x[0-9a-f]{64}$/.test(p.native420AcceptedAssetsHash)||/^0x0{64}$/.test(p.native420AcceptedAssetsHash)||!['PaymentRouter420','CanonicalPayQuote420','SettlementRouter420'].every(name=>c.contracts?.[name]?.verified===true))throw Error('unapproved native payment policy');
}
const origin=new URL(c.origin);if(origin.origin!==c.origin||(mode==='local'?origin.hostname!=='127.0.0.1'||!['http:','https:'].includes(origin.protocol):origin.protocol!=='https:'))throw Error('public origin mismatch');
console.log('Public manifest profile and digest verified');
