export const GO_FISH_RELEASE_EVIDENCE='gf10:1d326b0e05992d5bb4e5017a3c288593257584d4:dd2ca804e1d1edd7bcfbe7d2ad861e1bc2957c7971f090e3ac0574b63452630c:36330ab63c706b779dccc9c46d41ccba204a815d48d9284c2aa3c3fb141a7bc9';
export const ROLLIN_STONED_RELEASE_EVIDENCE='rs10:28c0cacc51a1768f28fd87330d643b96992f23cf:c823f173930a9f0219431a47ce632f47f14988d02d03422a0fb43ba9c5a7f6f1:c71998d400c4a95ccc43ba4eccbfb49ca2d40a254c3b83b1157ec1f6f806da61';
export const DOMINOES_RELEASE_EVIDENCE='dm10:1da43764504496aad2d9a2c2ac2056e3caaae5c1:d70860c557fa40bae9854224be1211fbd6e10d95f213ebd652c0f0c99c0954f5';
export const BACKGAMMON_RELEASE_EVIDENCE='bg11:064d215949b886f631d2162db5179ce817eee71a:6022dd0387daf5257df72024374d8335726e7ef9d03ec5e90841a88f93c1fed7';
export const HEARTS_RELEASE_EVIDENCE='hr10:9d70ae7146a63e8209acbcc5fc41704f0505b9da:5984b20457b4393251045a075d5e37ec85c8da2da5ef2271928fb0c832a34264:50d7bf6e50ec7d6bc0d12a880b8ac9ba3756dd1e9c7066521442198147bf78c2:35bc71b1b79e495acd3a41681c3e8b0993b6de0ee41511a936f04e7c51ff27b4';
export const GO_RELEASE_EVIDENCE='go10:78604fe391ca3afa27b23a37c802f25066f31fe3:3111e6fe1be4eb1ae95c725db89549707919eb5bc2d5a35f9f166eb9bb374326:9b6a77ce96302eaf3a5b85844c20336f198e1c68446292547b658c7a30d3ce81';
const ENVIRONMENTS=new Set(['testnet','staging','production']);

function requiredString(value,field){
  if(typeof value!=='string'||value.trim()==='') throw new Error(`${field} is required`);
  return value.trim();
}

function httpsUrl(value,field,{allowLocalhost=false}={}){
  const text=requiredString(value,field);
  const url=new URL(text);
  const local=allowLocalhost && ['localhost','127.0.0.1','::1'].includes(url.hostname);
  if(url.protocol!=='https:' && !(local&&url.protocol==='http:')) throw new Error(`${field} must use https`);
  return url.toString().replace(/\/$/,'');
}

export function validateRuntimeConfig(input){
  if(!input||typeof input!=='object'||Array.isArray(input)) throw new Error('runtime config object required');
  const environment=requiredString(input.environment,'environment');
  if(!ENVIRONMENTS.has(environment)) throw new Error('unsupported environment');

  const chainId=Number(input.chainId);
  if(!Number.isSafeInteger(chainId)||chainId<=0) throw new Error('chainId must be a positive safe integer');

  const allowLocalhost=environment!=='production';
  const roomsOn=input.features?.accountSocial===true&&input.features?.accountGames===true&&input.features?.classicRooms===true;
  const bgProduction=environment==='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.backgammonProduction===true&&input.backgammonReleaseAuthorization===BACKGAMMON_RELEASE_EVIDENCE&&input.socialApiUrl!=null;
  const dmProduction=environment==='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.dominoesProduction===true&&input.dominoesReleaseAuthorization===DOMINOES_RELEASE_EVIDENCE&&input.socialApiUrl!=null;
  const rsProduction=environment==='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.rollinStonedProduction===true&&input.rollinStonedReleaseAuthorization===ROLLIN_STONED_RELEASE_EVIDENCE&&input.socialApiUrl!=null;
  const gfProduction=environment==='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.goFishProduction===true&&input.goFishReleaseAuthorization===GO_FISH_RELEASE_EVIDENCE&&input.socialApiUrl!=null;
  const hrProduction=environment==='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.heartsProduction===true&&input.heartsReleaseAuthorization===HEARTS_RELEASE_EVIDENCE&&input.socialApiUrl!=null;
  const goProduction=environment==='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.goProduction===true&&input.goReleaseAuthorization===GO_RELEASE_EVIDENCE&&input.socialApiUrl!=null;
  const features=Object.freeze({...input.features,
    accountSocial:input.features?.accountSocial===true,
    accountMessaging:input.features?.accountSocial===true&&input.features?.accountMessaging===true,
    accountGames:input.features?.accountSocial===true&&input.features?.accountGames===true,
    classicRooms:roomsOn,
    classicCommunications:roomsOn&&input.features?.classicCommunications===true,
    wordSaladRestricted:roomsOn&&input.features?.classicCommunications===true&&(environment!=='production'&&input.features?.wordSaladRestricted===true||input.features?.wordSaladProduction===true),
    // BG-11: production requires explicit evidence-bound release authorization.
    backgammonProduction:bgProduction,
    backgammonRestricted:bgProduction||environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.backgammonRestricted===true&&input.socialApiUrl!=null,
    dominoesProduction:dmProduction,
    dominoesRestricted:dmProduction||environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.dominoesRestricted===true&&input.socialApiUrl!=null,
    crazyEightsRestricted:environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.crazyEightsRestricted===true&&input.socialApiUrl!=null,
    euchreRestricted:environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.euchreRestricted===true&&input.socialApiUrl!=null,
    goProduction,
    goRestricted:goProduction||environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.goRestricted===true&&input.socialApiUrl!=null,
    heartsProduction:hrProduction,
    heartsRestricted:hrProduction||environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.heartsRestricted===true&&input.socialApiUrl!=null,
    goFishProduction:gfProduction,
    goFishRestricted:gfProduction||environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.goFishRestricted===true&&input.socialApiUrl!=null,
    rollinStonedProduction:rsProduction,
    rollinStonedRestricted:rsProduction||environment!=='production'&&roomsOn&&input.features?.classicCommunications===true&&input.features?.rollinStonedRestricted===true&&input.socialApiUrl!=null,
    checkersProduction:false,
    checkersRestricted:roomsOn&&input.features?.classicCommunications===true&&input.features?.checkersRestricted===true,
    chessRestricted:roomsOn&&input.features?.classicCommunications===true&&input.features?.chessRestricted===true,
    accountXP:input.features?.accountSocial===true&&input.features?.accountXP===true,
    accountMonetization:input.features?.accountSocial===true&&input.features?.accountMonetization===true
  });
  const socialEnabled=features.publicDiscoverFeed===true;
  const socialApiUrl=input.socialApiUrl==null?null:httpsUrl(input.socialApiUrl,'socialApiUrl',{allowLocalhost});
  if(socialEnabled&&!socialApiUrl) throw new Error('qualified socialApiUrl required for publicDiscoverFeed');
  if(socialApiUrl){
    const u=new URL(socialApiUrl);
    if(u.username||u.password||u.search||u.hash||u.pathname!=='/')throw new Error('socialApiUrl must be an origin without credentials, path or query');
    if(socialApiUrl===httpsUrl(input.appOrigin,'appOrigin',{allowLocalhost})||
      socialApiUrl===httpsUrl(input.indexerUrl,'indexerUrl',{allowLocalhost}))throw new Error('socialApiUrl must be independently deployed');
  }
  const config={
    schema:'bg-web-runtime-v1',
    environment,
    appOrigin:httpsUrl(input.appOrigin,'appOrigin',{allowLocalhost}),
    chainId,
    rpcUrl:httpsUrl(input.rpcUrl,'rpcUrl',{allowLocalhost}),
    indexerUrl:httpsUrl(input.indexerUrl,'indexerUrl',{allowLocalhost}),
    mediaUrl:httpsUrl(input.mediaUrl,'mediaUrl',{allowLocalhost}),
    messengerUrl:httpsUrl(input.messengerUrl,'messengerUrl',{allowLocalhost}),
    notificationsUrl:httpsUrl(input.notificationsUrl,'notificationsUrl',{allowLocalhost}),
    walletUrl:httpsUrl(input.walletUrl,'walletUrl',{allowLocalhost}),
    explorerUrl:httpsUrl(input.explorerUrl,'explorerUrl',{allowLocalhost}),
    socialApiUrl,
    maintenance:input.maintenance===true,
    features,
    authoritative:false,
  };

  if(environment==='production' && new URL(config.appOrigin).hostname!=='bonggoggles.420integrated.org'){
    throw new Error('production appOrigin must be bonggoggles.420integrated.org');
  }
  return Object.freeze(config);
}

export async function loadRuntimeConfig(fetchImpl=fetch,url='/runtime-config.json'){
  const response=await fetchImpl(url,{cache:'no-store',credentials:'same-origin'});
  if(!response.ok) throw new Error(`runtime config request failed: ${response.status}`);
  return validateRuntimeConfig(await response.json());
}
