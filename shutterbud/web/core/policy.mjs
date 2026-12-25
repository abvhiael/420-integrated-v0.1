// Frozen pre-testnet inactive admission contract. No environment override and no network calls.
const flags = Object.freeze(["publicBrowse","accountSessions","publishing","socialGraph","mediaUpload","mediaDelivery","messenger","notifications","search","analytics","reputation","trust","arbitration","registry","appStore","indexer","explorer","walletBinding","creatorRewards","sponsoredAttention","payments","subscriptions","tips","commerce","liveStreaming","externalServices","chainWrites","settlement"]);
const services = Object.freeze(["420ID","420Wallet","420Pay","420Media","420Storage","420Messenger","420Notifications","420Search","420Analytics","420Reputation","420Trust","420Arbitration","420Registry","420Indexer","420Explorer","420AppStore","Rewards","Cannaseur","SmokeSignals","BongGoggles","420Mail","420BnB","420Travel","DOOBr","LIFTd"]);
const canonical = {"schemaVersion":1,"name":"ShutterBud","slug":"shutterbud","ecosystem":"420Integrated","classification":"post-genesis","registryId":null,"registered":false,"launchEnabled":false,"origin":"https://shutterbud.420integrated.org","apiPrefix":"/api/v1","nativeId":"org.integrated420.shutterbud","database":{"name":"shutterbud","migrationRole":"shutterbud_migrator","runtimeRole":"shutterbud_runtime","workerRole":"shutterbud_worker"},"walletRequiredForSocial":false,"settlementRequiresCanonicalWallet":true,"capabilities":{"publicBrowse":false,"accountSessions":false,"publishing":false,"socialGraph":false,"mediaUpload":false,"mediaDelivery":false,"messenger":false,"notifications":false,"search":false,"analytics":false,"reputation":false,"trust":false,"arbitration":false,"registry":false,"appStore":false,"indexer":false,"explorer":false,"walletBinding":false,"creatorRewards":false,"sponsoredAttention":false,"payments":false,"subscriptions":false,"tips":false,"commerce":false,"liveStreaming":false,"externalServices":false,"chainWrites":false,"settlement":false},"serviceOrigins":{"420ID":null,"420Wallet":null,"420Pay":null,"420Media":null,"420Storage":null,"420Messenger":null,"420Notifications":null,"420Search":null,"420Analytics":null,"420Reputation":null,"420Trust":null,"420Arbitration":null,"420Registry":null,"420Indexer":null,"420Explorer":null,"420AppStore":null,"Rewards":null,"Cannaseur":null,"SmokeSignals":null,"BongGoggles":null,"420Mail":null,"420BnB":null,"420Travel":null,"DOOBr":null,"LIFTd":null},"chainId":null,"contractAddresses":{},"economicPolicy":{"nativeUnit":"kief","creatorRewards":"disabled","sponsoredAttention":"disabled","commercialPayments":"disabled","rates":null,"budget":null},"registration":{"descriptor":"contracts/src/shutterbud/ShutterBudApplication420.sol","serviceIdDomain":"420/service/shutterbud/v1","approval":"operator-governance-required","runtimeProjection":"/api/v1/ecosystem","qualificationOnly":true}};
function equal(a,b) {
  if (a === b) return true;
  if (!a || !b || typeof a !== "object" || typeof b !== "object" || Array.isArray(a) || Array.isArray(b)) return false;
  const ak=Object.keys(a), bk=Object.keys(b);
  return ak.length===bk.length && ak.every(k=>Object.hasOwn(b,k) && equal(a[k],b[k]));
}
function freeze(value) {
  if (value && typeof value==="object") { Object.values(value).forEach(freeze); Object.freeze(value); }
  return value;
}
export function loadFoundationPolicy(value) {
  if (!equal(value,canonical)) throw new Error("ShutterBud configuration is not the frozen inactive profile");
  return freeze(structuredClone(canonical));
}
export function requireCapability(policy, capability) {
  const p=loadFoundationPolicy(policy);
  if (!flags.includes(capability) || p.capabilities[capability]!==true) throw new Error("ShutterBud capability unavailable");
}
export function externalOrigin(policy, service) {
  const p=loadFoundationPolicy(policy);
  if (!services.includes(service) || p.serviceOrigins[service]===null) throw new Error("ShutterBud integration unavailable");
  return p.serviceOrigins[service];
}
