// Canonical native Creative mutation observation. All reads are tied to the
// verified deployment's finalized checkpoint. Only the exact, pre-signed
// type-2 transaction is broadcast; no server-held signing key.
import {keccak256} from "./registry.mjs";
const fail=()=>{throw Object.assign(Error("CREATIVE_PUBLICATION_AUTHORITY"),{status:503,code:"DEPENDENCY_UNAVAILABLE"})};
export const word420=v=>{let n;try{n=BigInt(v)}catch{fail()}if(n<0n||n>=2n**256n)fail();return n.toString(16).padStart(64,"0")};
export const hash420=s=>keccak256(Buffer.from(s));
export const calldata420=(sig,args="")=>hash420(sig).slice(0,10)+args;
export const isHash420=s=>typeof s==="string"&&/^0x[0-9a-f]{64}$/.test(s);
export const isAddress420=s=>typeof s==="string"&&/^0x[0-9a-f]{40}$/.test(s)&&!/^0x0+$/.test(s);
export const hashWord420=s=>{if(!isHash420(s))fail();return s.slice(2)};
export const addressWord420=s=>{if(!isAddress420(s))fail();return s.slice(2).padStart(64,"0")};
export const words420=s=>{if(typeof s!=="string"||!/^0x(?:[0-9a-f]{64})*$/.test(s))fail();return s.slice(2).match(/.{64}/g)??[]};
export const quantity420=s=>{if(typeof s!=="string"||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(s))fail();return BigInt(s)};
export function encodeExecute420(target,data){
 if(typeof data!=="string"||!/^0x(?:[0-9a-f]{2})+$/.test(data))fail();
 const body=data.slice(2);return calldata420("execute(address,uint256,bytes)",addressWord420(target)+word420(0)+word420(96)+word420(body.length/2)+body.padEnd(Math.ceil(body.length/64)*64,"0"));
}
// Strict, bounded RLP decoding for the only accepted transaction envelope.
// Reject unsigned, noncanonical, cross-chain, contract-creation and value-bearing
// transactions before a byte can be sent to the network.
function rlp(buf){
 let i=0,nodes=0;
 function len(n){if(n<1||n>4||i+n>buf.length||buf[i]===0)fail();let v=0;for(let j=0;j<n;j++)v=v*256+buf[i++];return v}
 function item(depth=0){
  if(depth>8||++nodes>2048||i>=buf.length)fail();const p=buf[i++];
  if(p<128)return Buffer.from([p]);
  if(p<192){const n=p<=183?p-128:len(p-183);if(n>buf.length-i||p>183&&n<56||n===1&&buf[i]<128)fail();const v=buf.subarray(i,i+n);i+=n;return v}
  const n=p<=247?p-192:len(p-247),end=i+n;if(end>buf.length||p>247&&n<56)fail();const v=[];while(i<end)v.push(item(depth+1));if(i!==end)fail();return v;
 }
 const result=item();if(i!==buf.length)fail();return result;
}
const number=b=>{if(!Buffer.isBuffer(b)||b.length>32||b.length&&b[0]===0)fail();return b.length?BigInt("0x"+b.toString("hex")):0n};
export function verifySignedPublication420(raw,intent){
 if(typeof raw!=="string"||raw.length>131074||!/^0x02(?:[0-9a-f]{2})+$/.test(raw))fail();
 const a=rlp(Buffer.from(raw.slice(4),"hex"));if(!Array.isArray(a)||a.length!==12||!Buffer.isBuffer(a[5])||!Buffer.isBuffer(a[7])||!Array.isArray(a[8]))fail();
 const [chain,nonce,tip,fee,gas,to,value,data,access,parity,r,s]=a;
 if(number(chain)!==BigInt(intent.chainId)||number(value)!==0n||to.length!==20||"0x"+to.toString("hex")!==intent.to||"0x"+data.toString("hex")!==intent.input||number(parity)>1n||number(r)===0n||number(s)===0n||number(gas)===0n||number(fee)<number(tip)||access.length!==0)fail();
 number(nonce);
 return keccak256(Buffer.from(raw.slice(2),"hex"));
}
export function createCreativePublicationReader420({config,modules,rpc,snapshot}){
 const target=key=>{const a=modules[key]?.address;if(!isAddress420(a))fail();return a};
 const view=async(key,sig,args="",s=null)=>{s??=await snapshot();return words420(await rpc("eth_call",[{to:target(key),data:calldata420(sig,args)},s.block]))};
 const profile=async id=>{const w=await view("profiles","profile(uint256)",word420(id));if(w.length!==6||w[5]!==word420(0))fail();const account="0x"+w[0].slice(24);if(!isAddress420(account))fail();return {account,metadataHash:"0x"+w[1]}};
 async function intent(spec){
  const s=await snapshot(),contract=target(spec.module),actor=spec.actorRef;
  if(!isAddress420(actor))fail();
  const code=await rpc("eth_getCode",[actor,s.block]);if(typeof code!=="string"||!/^0x(?:[0-9a-f]{2})*$/.test(code))fail();
  const data=calldata420(spec.signature,spec.args),smart=code!=="0x";
  return {...spec,chainId:config.chainId,networkId:config.networkId,audience:config.serviceId,target:contract,calldata:data,to:smart?actor:contract,input:smart?encodeExecute420(contract,data):data,smart};
 }
 async function confirm(intent,txHash){
  if(!isHash420(txHash)||intent.target!==target(intent.module)||intent.chainId!==config.chainId||intent.networkId!==config.networkId||intent.audience!==config.serviceId||intent.calldata!==calldata420(intent.signature,intent.args)||intent.input!==(intent.smart?encodeExecute420(intent.target,intent.calldata):intent.calldata)||intent.to!==(intent.smart?intent.actorRef:intent.target))fail();
  const s=await snapshot();
  const receipt=await rpc("eth_getTransactionReceipt",[txHash]);if(!receipt)return null;
  const [tx,tip]=await Promise.all([rpc("eth_getTransactionByHash",[txHash]),rpc("eth_getBlockByHash",[s.sourceCheckpoint,false])]);
  if(!tx||tip?.hash!==s.sourceCheckpoint||receipt.transactionHash!==txHash||tx.hash!==txHash||tx.to!==intent.to||receipt.to!==intent.to||tx.input!==intent.input||tx.value!=="0x0"||(!intent.smart&&tx.from!==intent.actorRef)||tx.from!==receipt.from||tx.blockHash!==receipt.blockHash||tx.blockNumber!==receipt.blockNumber||!isHash420(receipt.blockHash))fail();
  if(quantity420(receipt.blockNumber)>quantity420(tip.number))return null;
  const block=await rpc("eth_getBlockByNumber",[receipt.blockNumber,false]);if(block?.hash!==receipt.blockHash||block.number!==receipt.blockNumber)fail();
  if(receipt.status==="0x0")return {status:"REVERTED",txHash,sourceCheckpoint:s.sourceCheckpoint,finality:"FINALIZED"};
  if(receipt.status!=="0x1"||!Array.isArray(receipt.logs))fail();
  if(intent.smart){
   const executed=receipt.logs.filter(l=>l.address===intent.actorRef&&l.topics?.[0]===hash420("Executed(address,uint256,bytes4)")&&l.topics[1]==="0x"+addressWord420(intent.target)&&l.data==="0x"+word420(0)+intent.calldata.slice(2,10).padEnd(64,"0"));
   if(executed.length!==1)fail();
  }
  const matches=receipt.logs.filter(l=>l.address===intent.target&&l.topics?.[0]===hash420(intent.event.signature)&&l.topics.length===intent.event.topics.length+1&&intent.event.topics.every((v,i)=>v===null||l.topics[i+1]==="0x"+v)&&(()=>{const w=words420(l.data);return w.length===intent.event.data.length&&intent.event.data.every((v,i)=>v===null||w[i]===v)})());
  if(matches.length!==1)fail();
  const l=matches[0],out={status:"APPLIED",txHash,sourceCheckpoint:s.sourceCheckpoint,finality:"FINALIZED",topics:l.topics.slice(1),data:words420(l.data),blockNumber:receipt.blockNumber};
  return out;
 }
 async function broadcast(intent,raw,txHash){
  if(verifySignedPublication420(raw,intent)!==txHash)fail();
  // A lost RPC response is not a negative receipt. The caller retains the
  // exact signed bytes and can safely submit the same transaction again.
  try{const got=await rpc("eth_sendRawTransaction",[raw]);if(got!==txHash)fail()}catch(e){if(await rpc("eth_getTransactionByHash",[txHash])===null)throw e}
 }
 return Object.freeze({intent,confirm,broadcast,view,profile,async ready(){await snapshot();return true}});
}
