const fail=()=>{throw Error("PLAYBACK_AUTHORITY_UNVERIFIED")};
const fn=(o,k)=>{if(typeof o?.[k]!=="function")fail();return o[k].bind(o)};
export function bindCanonicalPlayback420(config,bindings,readers,creative){
 if(!config.production)return bindings;
 const p=bindings.playback,resolve=fn(p,"resolvePublished"),mapping=fn(p,"resolveStorageObject");
 const auth=fn(p,"authenticate"),submit=fn(p,"submitAttestation"),attestor=p.attestorRef;
 if(typeof attestor!=="string"||!/^0x[0-9a-f]{40}$/.test(attestor)||/^0x0+$/.test(attestor))fail();
 const prepare=fn(creative,"preparePlaybackAttestation"),confirm=fn(creative,"confirmPlaybackAttestation");
 const execute=async(operation,request)=>{
  const intent=await prepare({operation,id:"0x"+request.id,attestor,...(operation==="open"?{listener:"0x"+request.listener,release:request.release,recording:request.recording}:operation==="close"?{observedMs:request.observedMs}:{})});
  // The approved attestor owns signing and durable intent-key deduplication.
  // A successful signer response alone never establishes canonical execution.
  const txHash=await submit(intent);
  return confirm(intent,txHash);
 };
 return Object.freeze({...bindings,playback:Object.freeze({
  authenticate:auth,
  async resolvePublished(request){
   const [access,c]=await Promise.all([resolve(request),creative.publishedPlayback({releaseId:request.release,recordingId:request.recording})]);
   if(access?.entitled!==true||access.state!==c.state||String(access.revision)!==c.revision||access.durationMs!==c.durationMs||access.sha256!==c.masterContentHash.slice(2)||access.locatorHash!==c.locatorHash||access.sourceRef!==c.locatorHash)fail();
   return {entitled:true,state:c.state,revision:c.revision,durationMs:c.durationMs,sha256:c.masterContentHash.slice(2),sourceRef:c.locatorHash};
  },
  async loadSource(ref,max){const resolved=await mapping(ref);if(!resolved||resolved.locatorHash!==ref||!resolved.object||!resolved.access)fail();return readers.storage.retrieve({object:resolved.object,access:resolved.access},max)},
  openAttestation:request=>execute("open",request),closeAttestation:request=>execute("close",request),terminateAttestation:id=>execute("terminate",{id})
 })});
}
