import {createWorkspaceClient420,createEip1193OwnerWallet420} from "./workspace-client.mjs";
const hash=x=>typeof x==="string"&&/^0x[0-9a-f]{64}$/.test(x);
const id=x=>typeof x==="string"&&/^[1-9][0-9]{0,77}$/.test(x);
const ref=x=>typeof x==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(x);
const safe=x=>Number.isSafeInteger(x)&&x>=0;
const exactAmount=x=>typeof x==="string"&&/^(0|[1-9][0-9]{0,77})$/.test(x);
const originFor=config=>{
 if(!config?.serviceOrigin||!Number.isSafeInteger(config.chainId)||!ref(config.networkId)||!hash(config.serviceId))throw Error("Verified service configuration unavailable");
 const u=new URL(config.serviceOrigin,location.href);
 if(u.origin!==config.serviceOrigin||u.username||u.password||u.search||u.hash||u.protocol!=="https:"&&!(config.qualification===true&&u.protocol==="http:"&&["127.0.0.1","localhost"].includes(u.hostname)))throw Error("Invalid service origin");
 return u;
};
export async function publicRequest420(config,domain,operation,resourceRef,payload={},fetcher=fetch){
 const u=originFor(config),requestId=crypto.randomUUID();
 const r=await fetcher(new URL("/v1/"+domain+"/"+operation,u),{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({schemaVersion:1,requestId,domain,operation,resourceRef,payload,chainId:config.chainId,networkId:config.networkId}),credentials:"omit",cache:"no-store",redirect:"error",referrerPolicy:"no-referrer",signal:AbortSignal.timeout(30000)});
 const x=await r.json();
 if(!r.ok||x.schemaVersion!==1||x.requestId!==requestId||x.source!=="420hz:"+domain||x.sourceVersion!=="1"||x.status!=="OK")throw Error(x.error??"Verified service unavailable");
 if(domain==="presentation"&&!hash(x.sourceCheckpoint))throw Error("Invalid finalized checkpoint");
 return x;
}
export function mountPresentation420(doc=document,{config=globalThis.HZ420_CONFIG,wallet=globalThis.HZ420_WALLET,fetcher=fetch}={}){
 if(!doc.querySelector("#catalogLoad"))return null;
 const q=x=>doc.getElementById(x),val=x=>q(x).value.trim(),node=(tag,text)=>{const n=doc.createElement(tag);if(text!==undefined)n.textContent=String(text);return n},say=(id,text)=>q(id).textContent=text;
 const button=(text,fn)=>{const b=node("button",text);b.type="button";b.addEventListener("click",fn);return b};
 const fields=(target,rows)=>{target.replaceChildren(...rows.map(([k,v])=>{const p=node("p");p.append(node("strong",k+": "),doc.createTextNode(String(v??"Unavailable")));return p}))};
 wallet??=createEip1193OwnerWallet420(globalThis.ethereum,()=>({account:val("workspaceAccount").toLowerCase(),initialOwner:val("workspaceInitialOwner").toLowerCase(),recoveryAuthority:val("workspaceRecoveryAuthority").toLowerCase(),salt:val("workspaceSalt").toLowerCase(),epoch:Number(val("workspaceEpoch"))}));
 let api=null,epoch=0,catalogEpoch=0,awardEpoch=0,detailEpoch=0,query=null,page=null,track=null,season=null,catalogBusy=false,awardBusy=false,ownerBusy=false,playerBusy=false,session=null,url=null,playerEpoch=0,awardPending=new Map();
 const publicCall=(d,o,r,p={})=>publicRequest420(config,d,o,r,p,fetcher);
 const stale=()=>Error("Selection or Wallet context changed");
 const audio=q("recordingPlayer");
 function clearAudio(){audio.pause();audio.removeAttribute("src");audio.load();audio.hidden=true;if(url)URL.revokeObjectURL(url);url=null}
 function closeLocal(){playerEpoch++;clearAudio();session=null;q("playerStop").disabled=true}
 function reset(){api?.disconnect?.();epoch++;api=null;awardPending.clear();closeLocal();q("royaltyInfo").replaceChildren();q("awardProof").value="";q("awardTarget").value="";for(const k of ["royaltyCreator","royaltyAsset"])q(k).value="";say("accountStatus","Wallet disconnected. Private account data cleared.");say("playerStatus","Wallet disconnected. Local playback stopped; an unclosed native session expires under service policy.");sync()}
 globalThis.addEventListener?.("hz:disconnect",reset);globalThis.addEventListener?.("pagehide",reset,{once:true});
 for(const e of ["accountsChanged","chainChanged","disconnect"])wallet?.on?.(e,()=>globalThis.dispatchEvent(new Event("hz:disconnect")));
 function currentBallot(){return season?.ballots?.find(b=>b.id===val("awardBallot"))}
 function currentCategory(){return season?.categories?.find(c=>c.id===val("awardCategory"))}
 function sync(){
  q("walletButton").textContent=api?"Account / disconnect":"connect wallet";
  q("accountConnect").disabled=ownerBusy||!!api;q("accountDisconnect").disabled=!api;
  q("royaltyRead").disabled=!api||ownerBusy;q("playerPrepare").disabled=!api||!track||playerBusy||!!session;q("playerStop").disabled=(!session&&!playerBusy)||!api;
  q("catalogLoad").disabled=catalogBusy;q("catalogPrev").disabled=catalogBusy||!page||page.page<=1;q("catalogNext").disabled=catalogBusy||!page?.hasNext;
  q("awardRefresh").disabled=awardBusy;q("awardOpen").disabled=awardBusy||!val("awardSeason");
  q("awardNominate").disabled=!api||awardBusy||season?.season?.state!=="NOMINATIONS_OPEN"||currentCategory()?.state!=="ACTIVE";
  q("awardVote").disabled=!api||awardBusy||season?.season?.state!=="VOTING_OPEN"||currentBallot()?.state!=="OPEN"||!val("awardChoice");
 }
 async function ownerCall(d,o,r,p={},opts={}){if(!api)throw Error("Connect verified Wallet first");const at=epoch,value=await api.call(d,o,r,p,opts);if(at!==epoch)throw stale();return value}
 async function connect(){if(ownerBusy||api)return;ownerBusy=true;sync();say("accountStatus","Checking Wallet ownership…");const at=epoch;try{
  originFor(config);const connected=await createWorkspaceClient420({config,wallet,fetcher});if(at!==epoch){connected.disconnect();throw stale()}
  // Wallet context is not proof. Verify the exact account read before
  // enabling private actions or claiming that ownership is connected.
  await connected.call("workspace","list",connected.account);if(at!==epoch){connected.disconnect();throw stale()}api=connected;say("accountStatus","Verified Wallet connected: "+api.account);
 }catch(e){if(at===epoch)say("accountStatus",e.message)}finally{ownerBusy=false;sync()}}
 q("accountConnect").addEventListener("click",connect);q("walletButton").addEventListener("click",()=>{q("account").scrollIntoView();q(api?"accountDisconnect":"accountConnect").focus();if(!api)void connect()});
 q("accountDisconnect").addEventListener("click",()=>globalThis.dispatchEvent(new Event("hz:disconnect")));
 async function fetchPage(n,replace){
  if(catalogBusy)return;catalogBusy=true;const at=++catalogEpoch;detailEpoch++;track=null;q("recordingDetail").hidden=true;q("catalogRows").replaceChildren();say("catalogStatus","Checking finalized catalogue…");sync();
  try{
   if(replace){query={query:val("catalogQuery"),creatorId:val("catalogArtist"),releaseId:val("catalogRelease"),disclosure:val("catalogDisclosure")};page=null}
   const p={...query,page:n,...(!replace&&page?{checkpoint:page.checkpoint,commitment:page.commitment}:{})};
   const response=await publicCall("presentation","catalog","catalog",p),data=response.data;
   if(at!==catalogEpoch)return;
   if(!data||data.page!==n||data.pageSize!==20||typeof data.commitment!=="string"||!safe(data.total)||typeof data.hasNext!=="boolean"||!Array.isArray(data.items)||data.items.length>20||data.items.some(t=>![t.releaseId,t.recordingId,t.creatorId,t.publisherId].every(id)||!hash(t.recordingMetadataHash)||!hash(t.releaseMetadataHash)))throw Error("Invalid catalogue evidence");
   page={...data,checkpoint:response.sourceCheckpoint};
   q("catalogRows").replaceChildren(...data.items.map(t=>{const a=node("article");a.append(node("h3",t.recordingTitle??"Recording "+t.recordingId),node("p",(t.artistName??"Artist "+t.creatorId)+" • "+(t.releaseTitle??"Release "+t.releaseId)),node("p",t.disclosure??"Disclosure metadata unavailable"),button("Open release / recording",()=>openTrack(t,response.sourceCheckpoint)),button("Browse artist "+t.creatorId,()=>{q("catalogArtist").value=t.creatorId;void fetchPage(1,true)}));return a}));
   say("catalogPage","Page "+n+" of "+Math.max(1,Math.ceil(data.total/20)));say("catalogStatus",data.total?data.total+" eligible tracks • finalized "+response.sourceCheckpoint:"No eligible recordings match.");
  }catch(e){if(at===catalogEpoch){page=null;say("catalogPage","");say("catalogStatus","Catalogue unavailable: "+e.message)}}finally{catalogBusy=false;sync()}
 }
 q("catalogLoad").addEventListener("click",()=>fetchPage(1,true));q("catalogPrev").addEventListener("click",()=>fetchPage(page.page-1,false));q("catalogNext").addEventListener("click",()=>fetchPage(page.page+1,false));
 for(const k of ["catalogQuery","catalogArtist","catalogRelease","catalogDisclosure"])q(k).addEventListener("input",()=>{catalogEpoch++;detailEpoch++;track=null;page=null;q("catalogRows").replaceChildren();q("recordingDetail").hidden=true;say("catalogPage","");say("catalogStatus","Filters changed. Search again.");sync()});
 async function openTrack(t,checkpoint){
  const at=++detailEpoch;track=null;q("recordingDetail").hidden=true;q("licenseInfo").replaceChildren();sync();say("catalogStatus","Checking Creative recording and rights…");
  try{const r=await publicCall("presentation","detail",t.recordingId,{releaseId:t.releaseId,checkpoint}),d=r.data;
   if(at!==detailEpoch)return;if(r.sourceCheckpoint!==checkpoint||d?.track?.recordingId!==t.recordingId||d.track.releaseId!==t.releaseId||d.artist?.id!==t.creatorId||!id(d.work?.id)||!Array.isArray(d.rights))throw Error("Invalid Creative evidence");
   track={...t,checkpoint};fields(q("recordingInfo"),[["Artist",t.artistName? t.artistName+" ("+d.artist.id+")":d.artist.id],["Release",t.releaseTitle? t.releaseTitle+" ("+t.releaseId+")":t.releaseId],["Recording",t.recordingTitle? t.recordingTitle+" ("+t.recordingId+")":t.recordingId],["Work",d.work.id],["Work version",d.work.version],["Disclosure",t.disclosure],["Provenance commitment",d.recording.provenanceHash],["Artist metadata commitment",d.artist.metadataHash],["Recording metadata commitment",t.recordingMetadataHash]]);
   q("recordingRights").replaceChildren(...d.rights.map(x=>{const a=node("article");a.append(node("h4",x.assetType+" "+x.assetId+" • rights version "+x.version),node("p",x.finalized?"Finalized split":"Not finalized"));for(const h of x.holders??[])a.append(node("p","Creator "+h.creatorId+" — "+(h.bps/100).toFixed(2)+"%"));return a}));
   q("recordingDetail").hidden=false;q("recordingHeading").focus();say("catalogStatus","Verified Creative details • "+checkpoint);sync();
  }catch(e){if(at===detailEpoch)say("catalogStatus","Recording unavailable: "+e.message)}
 }
 q("licenseRead").addEventListener("click",async()=>{if(!track)return;const at=detailEpoch,selected=track;q("licenseInfo").replaceChildren(node("p","Checking license…"));try{
  const r=await publicCall("presentation","offer",selected.recordingId,{releaseId:selected.releaseId,offerId:val("licenseOffer"),checkpoint:selected.checkpoint}),d=r.data;
  if(at!==detailEpoch)return;if(d.recordingId!==selected.recordingId||!exactAmount(d.priceAtomic)||!exactAmount(d.permissionMask)||typeof d.available!=="boolean"||!hash(d.termsHash))throw Error("Invalid license evidence");
  fields(q("licenseInfo"),[["Offer",d.offerId],["Licensor profile",d.licensorId],["Price in atomic 420 units",d.priceAtomic],["Permission mask",d.permissionMask],["Terms commitment",d.termsHash],["State",d.available?"Available at finalized checkpoint":"Unavailable"]]);
 }catch(e){if(at===detailEpoch)say("licenseInfo",e.message)}});
 q("royaltyRead").addEventListener("click",async()=>{if(ownerBusy||!api)return;ownerBusy=true;sync();const at=epoch;say("royaltyInfo","Checking finalized creator authority…");try{
  const data=await ownerCall("presentation","royalties",val("royaltyCreator"),{assetType:val("royaltyType"),assetId:val("royaltyAsset")});
  if(!exactAmount(data?.claimableAtomic)||data.creatorId!==val("royaltyCreator")||data.assetId!==val("royaltyAsset")||data.assetType!==val("royaltyType")||data.asset!=="420_NATIVE")throw Error("Invalid royalty evidence");
  fields(q("royaltyInfo"),[["Claimable (atomic 420 units)",data.claimableAtomic],["Current share (basis points)",data.shareBps],["Rights version",data.rightsVersion]]);
 }catch(e){if(at===epoch)say("royaltyInfo",e.message)}finally{ownerBusy=false;sync()}});
 async function terminate(s){if(s)await s.client.playback("POST","/session/"+s.id+"/terminate")}
 async function stop(){const s=session;playerEpoch++;clearAudio();session=null;sync();if(s){try{await terminate(s);say("playerStatus","Playback stopped. No completed play claimed.")}catch{say("playerStatus","Playback stopped locally. Native closure unconfirmed; service expiry applies.")}}}
 q("playerStop").addEventListener("click",stop);
 q("playerPrepare").addEventListener("click",async()=>{if(!api||!track||playerBusy||session)return;
  playerBusy=true;const at=++playerEpoch,client=api,selected=track;sync();say("playerStatus","Approve playback and exact sequential media requests in Wallet…");let opened=null;
  const check=()=>{if(at!==playerEpoch||client!==api)throw stale()};
  try{const response=await client.playback("POST","/playback/"+selected.releaseId+"/"+selected.recordingId),x=await response.json();
   if(!/^[0-9a-f]{64}$/.test(x.id)||x.media!=="/session/"+x.id+"/media"||!Number.isSafeInteger(x.length)||x.length<=0||x.length>32*1024*1024)throw Error("Invalid playback session");
   opened={id:x.id,client};check();session=opened;sync();const chunks=[];
   for(let from=0;from<x.length;from+=256*1024){check();const to=Math.min(x.length-1,from+256*1024-1);const r=await client.playback("GET",x.media,"bytes="+from+"-"+to);
    if(r.status!==206||r.headers.get("content-range")!=="bytes "+from+"-"+to+"/"+x.length||!r.headers.get("content-type")?.startsWith("audio/wav"))throw Error("Invalid media response");
    const b=await r.arrayBuffer();check();if(b.byteLength!==to-from+1)throw Error("Incomplete media");chunks.push(b);say("playerStatus","Verified media received "+Math.round((to+1)*100/x.length)+"%");}
   check();url=URL.createObjectURL(new Blob(chunks,{type:"audio/wav"}));audio.src=url;audio.hidden=false;say("playerStatus","Media ready. Press play; completion requires separate Wallet approval.");q("streaming").scrollIntoView();
  }catch(e){if(opened&&at===playerEpoch){try{await terminate(opened)}catch{}session=null;clearAudio()}if(at===playerEpoch)say("playerStatus","Playback unavailable: "+e.message)}
  finally{playerBusy=false;sync()}
 });
 audio.addEventListener("ended",async()=>{const s=session,at=playerEpoch;if(!s||playerBusy)return;playerBusy=true;sync();try{await s.client.playback("POST","/session/"+s.id+"/finish");if(at===playerEpoch){closeLocal();say("playerStatus","Playback completion accepted by the service; chart qualification is separate.")}}catch(e){if(at===playerEpoch)say("playerStatus","Completion not confirmed: "+e.message+" — stop to close session.")}finally{playerBusy=false;sync()}});
 function options(el,items,format){el.replaceChildren(...items.map(x=>{const o=node("option",format(x));o.value=x.id;return o}));el.disabled=!items.length}
 function clearSeason(){season=null;q("awardDetails").replaceChildren();for(const k of ["awardCategory","awardBallot","awardChoice"])options(q(k),[],x=>x.id);sync()}
 function ballotChoices(){const b=currentBallot();options(q("awardChoice"),[...(b?.targets??[]),...(b?.allowAbstain?["ABSTAIN"]:[])].map(id=>({id})),x=>x.id==="ABSTAIN"?"Abstain":x.id);q("awardProof").disabled=!b||b.voterEligibility==="WALLET_ONE_ACCOUNT_ONE_VOTE";q("awardProof").value="";sync()}
 function awardRun(fn){return async()=>{if(awardBusy)return;awardBusy=true;sync();try{await fn()}catch(e){say("awardsSeasonState","Awards unavailable: "+e.message)}finally{awardBusy=false;sync()}}}
 q("awardRefresh").addEventListener("click",awardRun(async()=>{const at=++awardEpoch;clearSeason();options(q("awardSeason"),[],x=>x.id);say("awardsSeasonState","Loading verified seasons…");const r=await publicCall("awards","read","catalog",{kind:"catalog"});if(at!==awardEpoch)return;if(!Array.isArray(r.data?.seasons))throw Error("Invalid season catalogue");options(q("awardSeason"),r.data.seasons.filter(x=>ref(x.id)),x=>x.id+" • "+x.state);say("awardsSeasonState",r.data.seasons.length?"Select a season.":"No verified seasons.")}));
 q("awardSeason").addEventListener("change",()=>{awardEpoch++;clearSeason()});
 q("awardOpen").addEventListener("click",awardRun(async()=>{const at=++awardEpoch,id=val("awardSeason");clearSeason();const r=await publicCall("awards","read",id,{kind:"season"});if(at!==awardEpoch)return;const d=r.data;if(d?.season?.id!==id||!Array.isArray(d.categories)||!Array.isArray(d.ballots)||!Array.isArray(d.results)||!Array.isArray(d.badges))throw Error("Invalid season evidence");
  season=d;options(q("awardCategory"),d.categories.filter(x=>ref(x.id)),x=>x.key+" • "+x.state);options(q("awardBallot"),d.ballots.filter(x=>ref(x.id)),x=>x.id+" • "+x.state);ballotChoices();
  fields(q("awardDetails"),[["Season",id],["State",d.season.state],["Nominations close",new Date(d.season.nominationEnd).toISOString()],["Voting closes",new Date(d.season.votingEnd).toISOString()],["Finalized results",d.results.length],["Issued badges",d.badges.length]]);
  for(const result of d.results)q("awardDetails").append(node("p","Result "+result.id+" • winners: "+(result.winnerTargetIds.join(", ")||"none")+" • commitment "+result.resultCommitment));say("awardsSeasonState","Verified season loaded. Server determines eligibility and authoritative time.");
 }));
 q("awardBallot").addEventListener("change",ballotChoices);for(const k of ["awardCategory","awardChoice"])q(k).addEventListener("change",sync);
 async function awardWrite(op,id,payload){
  const at=epoch,k=JSON.stringify([op,id,payload]);if(!awardPending.has(k))awardPending.set(k,crypto.randomUUID());
  const data=await ownerCall("awards",op,id,payload,{mutation:true,idempotencyKey:awardPending.get(k)});if(at!==epoch)throw stale();awardPending.delete(k);return data;
 }
 q("awardNominate").addEventListener("click",awardRun(async()=>{if(!api||season?.season?.state!=="NOMINATIONS_OPEN"||currentCategory()?.state!=="ACTIVE")throw Error("Nomination unavailable");if(!ref(val("awardTarget")))throw Error("Target reference required");const receipt=await awardWrite("nominate",val("awardCategory"),{targetId:val("awardTarget")});q("awardTarget").value="";say("awardsSeasonState","Nomination recorded: "+receipt.id+" • "+receipt.state)}));
 q("awardVote").addEventListener("click",awardRun(async()=>{if(!api||season?.season?.state!=="VOTING_OPEN"||currentBallot()?.state!=="OPEN"||!val("awardChoice"))throw Error("Voting unavailable");if(!globalThis.confirm("Submit this ballot choice? The authority enforces uniqueness."))return;const p={targetId:val("awardChoice")},proof=val("awardProof");if(currentBallot().voterEligibility!=="WALLET_ONE_ACCOUNT_ONE_VOTE"){if(!ref(proof))throw Error("Eligibility proof required for this ballot");p.proof=proof;}await awardWrite("vote",val("awardBallot"),p);q("awardProof").value="";say("awardsSeasonState","Vote receipt accepted by Awards authority.")}));
 q("awardArchive").addEventListener("click",awardRun(async()=>{q("awardHistory").replaceChildren();const r=await publicCall("awards","read","catalog",{kind:"archive"});if(!Array.isArray(r.data))throw Error("Invalid archive");q("awardHistory").replaceChildren(...r.data.map(s=>{const a=node("article");a.append(node("h4",s.id+" • "+s.state));for(const x of s.results??[])a.append(node("p","Result "+x.id+" • "+x.winnerTargetIds.join(", ")+" • "+x.resultCommitment));for(const b of s.badges??[])a.append(node("p","Badge "+b.id+" • "+b.targetId));return a}));if(!r.data.length)say("awardHistory","No finalized archive entries.")}));
 q("awardPrizeRead").addEventListener("click",awardRun(async()=>{q("awardHistory").replaceChildren();const {data:d}=await publicCall("awards","read",val("awardPrize"),{kind:"prize"});if(!d||!safe(d.totalMinor)||!safe(d.settledMinor)||d.settledMinor>d.totalMinor)throw Error("Invalid prize accounting");fields(q("awardHistory"),[["Result",d.resultId],["Status",d.status],["Currency",d.currency],["Total minor units",d.totalMinor],["Settled minor units",d.settledMinor]])}));
 sync();return {disconnect:reset};
}
if(typeof document!=="undefined"){if(document.readyState==="loading")document.addEventListener("DOMContentLoaded",()=>mountPresentation420(),{once:true});else mountPresentation420()}
