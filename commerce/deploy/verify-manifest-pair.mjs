import {readFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
const [backend,web]=process.argv.slice(2);
const read=(file,digest)=>{const b=readFileSync(file);if(!/^[a-f0-9]{64}$/.test(digest??'')||createHash('sha256').update(b).digest('hex')!==digest)throw Error('unapproved manifest');return JSON.parse(b);};
const a=read(backend,process.env.COMMERCE_MANIFEST_SHA256),b=read(web,process.env.COMMERCE_WEB_MANIFEST_SHA256);
for(const key of ['environment','chainId','origin'])if(a[key]!==b[key])throw Error('profile mismatch');
if(!['local','testnet'].includes(a.environment)||a.chainId!==process.env.COMMERCE_EXPECTED_CHAIN_ID||a.origin!==process.env.COMMERCE_PUBLIC_ORIGIN||a.environment!==process.env.COMMERCE_DEPLOYMENT_ENV)throw Error('operator profile mismatch');
if(b.schema!=='420-commerce-web-v1'||new URL(b.apiUrl).origin!==a.origin)throw Error('public manifest invalid');
function binding(a,b){for(const k of ['address','codeHash','versionResult','verified','componentId','registryVersion'])if(JSON.stringify(a[k])!==JSON.stringify(b[k]))throw Error('contract binding mismatch');}
binding(a.registry,b.registry);
const names=Object.keys(a.contracts).sort();
if(JSON.stringify(names)!==JSON.stringify(Object.keys(b.contracts).sort()))throw Error('binding inventory mismatch');
for(const name of names)binding(a.contracts[name],b.contracts[name]);
if(JSON.stringify(a.arbitration??null)!==JSON.stringify(b.arbitration??null))throw Error('arbitration binding mismatch');
if(JSON.stringify(a.nativePayment??null)!==JSON.stringify(b.nativePayment??null))throw Error('native payment policy mismatch');
if(Object.hasOwn(b,'nativePayment')){
 const p=b.nativePayment;
 if(!p||Object.keys(p).sort().join(',')!=='approved,native420AcceptedAssetsHash'||p.approved!==true||!/^0x[0-9a-f]{64}$/.test(p.native420AcceptedAssetsHash)||/^0x0{64}$/.test(p.native420AcceptedAssetsHash)||!['PaymentRouter420','CanonicalPayQuote420','SettlementRouter420'].every(name=>b.contracts?.[name]?.verified===true))throw Error('unapproved native payment policy');
}
console.log('Approved backend/public manifest pair agrees; no live authority assertion');
