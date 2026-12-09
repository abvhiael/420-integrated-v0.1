// Canonical ABI selectors and static argument layouts for supported Attention actions.
const CAMPAIGN='campaignRegistryAddress';
const CONSENT='consentRegistryAddress';
const ACTIONS=new Map([
  ['set-global-consent',[CONSENT,'7eb1f864',['account:address','enabled:bool','policyHash:bytes32']]],
  ['set-campaign-consent',[CONSENT,'0047a39b',['account:address','campaignId:bytes32','enabled:bool','policyHash:bytes32']]],
  ['claim-reward',['rewardRegistryAddress','96c144f0',['rewardId:bytes32','account:address']]],
  ['create-campaign',[CAMPAIGN,'563930af',['metadataHash:bytes32','audiencePolicyHash:bytes32','verifier:address',
    'declaredBudget:uint256','rewardPerUnit:uint256','maxRewardPerAccount:uint256','startsAt:uint64','endsAt:uint64']]],
  ['claim-unused',['attentionTreasuryAddress','f4dab2f5',['campaignId:bytes32']]],
  ['fund-campaign',['attentionTreasuryAddress','bc9d87f3',['campaignId:bytes32']]],
  ['activate-campaign',[CAMPAIGN,'59db6e85',['campaignId:bytes32']]],
  ['pause-campaign',[CAMPAIGN,'ed56531a',['campaignId:bytes32']]],
  ['close-campaign',[CAMPAIGN,'39c79e0c',['campaignId:bytes32']]],
  ['cancel-campaign',[CAMPAIGN,'c4d252f5',['campaignId:bytes32']]]
]);
const ADDRESS=/^0x[0-9a-f]{40}$/i;

function unsigned(value,bits) {
  if(typeof value==='number'&&!Number.isSafeInteger(value))throw new Error('INVALID_ATTENTION_AMOUNT');
  const text=String(value);
  if(!/^(?:[0-9]+|0x[0-9a-f]+)$/i.test(text)||text.length>78)throw new Error('INVALID_ATTENTION_AMOUNT');
  const amount=BigInt(text);
  if(amount>=(1n<<BigInt(bits)))throw new Error('INVALID_ATTENTION_AMOUNT');
  return amount;
}

function word(value,type) {
  if(type==='address'&&ADDRESS.test(value))return value.slice(2).toLowerCase().padStart(64,'0');
  if(type==='bytes32'&&/^0x[0-9a-f]{64}$/i.test(value))return value.slice(2).toLowerCase();
  if(type==='bool'&&typeof value==='boolean')return (value?'1':'0').padStart(64,'0');
  if(type==='uint64'||type==='uint256')return unsigned(value,Number(type.slice(4))).toString(16).padStart(64,'0');
  throw new Error('INVALID_ATTENTION_ARGUMENT');
}

export function createAttentionIntent({config,wallet,kind,payload}) {
  const action=ACTIONS.get(kind);
  if(!action)throw new Error('UNSUPPORTED_ATTENTION_ACTION');
  const [targetKey,selector,args]=action;
  const account=wallet.account;
  const target=config.registry?.[targetKey];
  if(!ADDRESS.test(account))throw new Error('WALLET_NOT_CONNECTED');
  if(!ADDRESS.test(target))throw new Error('ATTENTION_TARGET_UNRESOLVED');
  const chainId=config.network?.chainId?.toLowerCase();
  if(!chainId||chainId!==wallet.chainId?.toLowerCase())throw new Error('WRONG_NETWORK');

  const input={...payload,account};
  const encoded=args.map(arg=>{
    const [name,type]=arg.split(':');
    return word(input[name],type);
  });
  const amount=kind==='fund-campaign'?unsigned(input.amount,256):0n;
  if(kind==='fund-campaign'&&amount===0n)throw new Error('INVALID_ATTENTION_AMOUNT');
  const refundAmount=kind==='claim-unused'?unsigned(input.refundAmount,256):null;
  if(refundAmount===0n)throw new Error('INVALID_ATTENTION_AMOUNT');
  return Object.freeze({
    kind,targetKey,account:account.toLowerCase(),chainId,refundAmount:refundAmount?.toString(),
    transaction:Object.freeze({to:target.toLowerCase(),data:'0x'+selector+encoded.join(''),value:'0x'+amount.toString(16)})
  });
}
