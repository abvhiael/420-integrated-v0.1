const JSON_HEADERS={"Accept":"application/json","Content-Type":"application/json","X-PuffBuddies-Client":"web-v1"};
const mutationKey=()=>globalThis.crypto?.randomUUID?.()||`pb-${Date.now()}-${Math.random().toString(16).slice(2)}`;

export class ApiError extends Error {
  constructor(message,status=0){ super(message); this.name="ApiError"; this.status=status; }
}

export function createApiClient({apiBase,tokenProvider,epochProvider=()=>0,fetchImpl=globalThis.fetch}){
  if(typeof apiBase!=="string" || !apiBase.startsWith("/") || apiBase.includes("://")){
    throw new Error("same-origin PuffBuddies API base required");
  }
  if(typeof fetchImpl!=="function") throw new Error("fetch implementation required");

  const request=async(path,{method="GET",body}={})=>{
    const epoch=epochProvider();
    if(!path.startsWith("/")) throw new Error("relative API path required");
    const token=String(tokenProvider?.()||"");
    const headers={...JSON_HEADERS};
    if(token) headers.Authorization=`Bearer ${token}`;
    if(method!=="GET") headers["Idempotency-Key"]=mutationKey();
    let response;
    try{
      response=await fetchImpl(apiBase+path,{
        method,headers,credentials:"same-origin",cache:"no-store",redirect:"error",
        body:body===undefined?undefined:JSON.stringify(body)
      });
    }catch(error){
      throw new ApiError("PuffBuddies API unavailable",0,{cause:error});
    }
    if(epoch!==epochProvider())throw new ApiError("Session changed",409);
    if(!response?.ok) throw new ApiError("PuffBuddies request denied",response?.status||0);
    if(response.status===204) return null;
    const data=await response.json();
    if(epoch!==epochProvider())throw new ApiError("Session changed",409);
    if(!data || typeof data!=="object") throw new ApiError("Invalid PuffBuddies response",502);
    return data;
  };

  return {
    session:()=>request("/session"),
    eligibility:()=>request("/eligibility"),
    profile:()=>request("/profile"),
    uploadMedia:async(file)=>{
      const epoch=epochProvider();
      if(!(file instanceof Blob)) throw new Error("profile media file required");
      if(file.size<=0 || file.size>10*1024*1024) throw new Error("profile media must be 1..10MiB");
      if(!["image/jpeg","image/png","image/webp"].includes(file.type)) throw new Error("unsupported profile media type");
      const token=String(tokenProvider?.()||"");
      const headers={"X-PuffBuddies-Client":"web-v1"}; if(token) headers.Authorization=`Bearer ${token}`; headers["Idempotency-Key"]=mutationKey();
      const form=new FormData();form.set("media",file);
      let response;
      try{response=await fetchImpl(apiBase+"/profile/media",{method:"POST",headers,credentials:"same-origin",cache:"no-store",redirect:"error",body:form})}
      catch(error){throw new ApiError("PuffBuddies media API unavailable",0)}
      if(epoch!==epochProvider())throw new ApiError("Session changed",409);
      if(!response?.ok) throw new ApiError("PuffBuddies media upload denied",response?.status||0);
      const data=await response.json();
      if(epoch!==epochProvider())throw new ApiError("Session changed",409);
      if(!data || typeof data!=="object") throw new ApiError("Invalid media response",502);
      return data;
    },
    saveProfile:(profile)=>request("/profile",{method:"PUT",body:{profile}}),
    preview:(profileId,audience)=>request("/profile/preview",{method:"POST",body:{...(profileId?{profileId}:{}),...(audience?{audience}:{})}}),
    readMedia:(profileId,mediaRef)=>request("/profile/media/read",{method:"POST",body:{profileId,mediaRef}}),
    manageMedia:(mediaRefs)=>request("/profile/media",{method:"PUT",body:{mediaRefs}}),
    fieldVisibility:(field,visibility)=>request("/profile/visibility",{method:"PUT",body:{field,visibility}}),
    discovery:()=>request("/discovery"),
    discoveryPage:(cursor)=>request("/discovery/page",{method:"POST",body:cursor?{cursor}:{}}),
    discoveryPreferences:()=>request("/discovery/preferences"),
    saveDiscoveryPreferences:(preferences)=>request("/discovery/preferences",{method:"PUT",body:preferences}),
    relationshipAction:(profileId,action,consentEpoch)=>request("/relationships/action",{method:"POST",body:{profileId,action,consentEpoch}}),
    matches:()=>request("/matches"),
    messengerEntry:(profileId,consentEpoch)=>request("/messenger/entry",{method:"POST",body:{profileId,consentEpoch}}),
    messengerContext:(scope)=>request("/messenger/context",{method:"POST",body:scope}),
    messengerExchange:(operation)=>request("/messenger/exchange",{method:"POST",body:operation}),
    notifications:()=>request("/notifications"),
    notificationPreferences:()=>request("/notifications/preferences"),
    saveNotificationPreferences:(preferences)=>request("/notifications/preferences",{method:"PUT",body:{preferences}}),
    openNotification:(notificationId)=>request("/notifications/open",{method:"POST",body:{notificationId}}),

    reviews:(body)=>request("/safety/reviews",{method:"POST",body}),
    safetyAction:(profileId,action,details={},consentEpoch)=>request("/safety/action",{method:"POST",body:{profileId,action,details,consentEpoch}}),
    visibility:(visibility)=>request("/profile/visibility",{method:"PUT",body:{visibility}}),
    lifecycle:(action)=>request("/lifecycle",{method:"POST",body:{action}}),
    deletionStatus:()=>request("/deletion/status"),
    verification:()=>request("/verification"),
    premium:()=>request("/premium/entitlements"),
    premiumAction:(body)=>request("/premium/subscription",{method:"POST",body})
  };
}
