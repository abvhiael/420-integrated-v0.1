const IDS={
  media:'420/service/media/v1',
  search:'420/service/search/v1',
  notifications:'420/service/notifications/v1'
};
function nullableURL(value){
  if(value===null)return true;
  if(typeof value!=='string'||!value.trim())return false;
  try{
    const u=new URL(value);
    if(u.username||u.password||u.hash)return false;
    return u.protocol==='https:'||(u.protocol==='http:'&&['localhost','127.0.0.1','::1'].includes(u.hostname));
  }catch{return false;}
}
export function validateRuntimeConfig(config,origin=globalThis.location?.origin){
  if(!config||config.schema!=='doobtube-web-runtime-v1')throw Error('invalid DoobTube runtime schema');
  if(config.site?.productionOrigin!==null)throw Error('production origin must remain unresolved before deployment');
  const chain=config.network?.chainId;
  if(chain!==null&&(!Number.isSafeInteger(chain)||chain<=0))throw Error('invalid chainId');
  const network=config.network?.network;
  if(network!==null&&(typeof network!=='string'||!network.trim()))throw Error('invalid network');
  for(const [name,id] of Object.entries(IDS)){
    if(config.services?.[name]?.serviceId!==id)throw Error(name+' service id mismatch');
  }
  for(const key of ['doobtube','media','search','notifications']){
    const value=config.services?.[key]?.baseUrl;
    if(!nullableURL(value)||value!==null&&(!origin||new URL(value).origin!==origin||new URL(value).search))throw Error('invalid '+key+' service URL');
  }
  if(config.execution?.accountGateway===true){
    const origin='https://doobtube.420integrated.org';
    if(config.services?.doobtube?.baseUrl!==origin||
       ![null,origin+'/native/media'].includes(config.services?.media?.baseUrl))throw Error('Untrusted account gateway origin');
  }
  const raw=JSON.stringify(config);
  if(/privateKey|seedPhrase|mnemonic|apiKey|authorizationToken|password|rawSecret/i.test(raw))throw Error('secret-like runtime field forbidden');
  return structuredClone(config);
}
export function readiness(config){
  const missing=[];
  if(!config?.network?.chainId)missing.push('chainId');
  if(!config?.network?.network)missing.push('network');
  if(!config?.services?.doobtube?.baseUrl)missing.push('doobtubeApi');
  if(!config?.services?.media?.baseUrl)missing.push('mediaApi');
  return {ready:missing.length===0,missing};
}
export function feature(config,key){return config?.features?.[key]===true;}
export {IDS};

// Admission is discovery compatibility, not user signing or protocol authority.
export function validateMediaAuthority(compat,caps,expected){
  if(!Number.isSafeInteger(expected?.chainId)||expected.chainId<=0||typeof expected.network!=='string'||!expected.network.trim())throw Error('Media network unresolved');
  if(compat?.service_id!==IDS.media||compat.api_version!=='v1'||compat.compatibility_major!==1||compat.minimum_client_major!==1)throw Error('Media compatibility mismatch');
  if(compat.chain_id!==expected.chainId||compat.network!==expected.network)throw Error('Media chain/network mismatch');
  if(caps?.service_id!==IDS.media||caps.api_version!=='v1'||caps.compatibility_major!==1)throw Error('Media capability service/version mismatch');
  return true;
}
