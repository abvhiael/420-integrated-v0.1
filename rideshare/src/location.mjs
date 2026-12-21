import {eraseExpiredLocations,digest,routeBinding} from './privacy-erasure.mjs';
import {randomBytes, createHash,createHmac,createCipheriv,createDecipheriv} from 'node:crypto';
import {samePrincipal,AuthError,record,createAuthorityVerifier} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {VANCOUVER_SCOPE} from './eligibility.mjs';
const id=v=>typeof v==='string' && /^[A-Za-z0-9_-]{1,128}$/.test(v);
const integer=v=>Number.isSafeInteger(v)&&v>=0;
const fail=(code,status=403)=>{throw new AuthError(code,status);};
export function normalizePoint(point) {
  record(point,['latitude','longitude','precision']);
  if (!Number.isFinite(point.latitude)||!Number.isFinite(point.longitude)||Math.abs(point.latitude)>90||Math.abs(point.longitude)>180||
    !['exact','approximate'].includes(point.precision)) fail('INVALID_LOCATION',400);
  const round=v=>Math.round(v*100)/100;
  return Object.freeze({latitude:point.precision==='approximate'?round(point.latitude):point.latitude,
    longitude:point.precision==='approximate'?round(point.longitude):point.longitude,precision:point.precision});
}
export function locationPayload(input) {
  record(input,['riderId','commandId','pickup','dropoff','passengerCount']);
  if(!id(input.riderId)||!id(input.commandId)||!integer(input.passengerCount)||input.passengerCount<1||input.passengerCount>32) fail('INVALID_LOCATION',400);
  return Object.freeze({pickup:normalizePoint(input.pickup),dropoff:normalizePoint(input.dropoff),passengerCount:input.passengerCount});
}
function validatePoints(points,payload){
 if(!Array.isArray(points)||points.length<2||points.length>500)fail('INVALID_ROUTE');
 const result=points.map(p=>{record(p,['latitude','longitude']);const v=normalizePoint({...p,precision:'exact'});return Object.freeze({latitude:v.latitude,longitude:v.longitude})});
 for(const [a,b] of [[result[0],payload.pickup],[result.at(-1),payload.dropoff]])if(a.latitude!==b.latitude||a.longitude!==b.longitude)fail('LOCATION_BINDING_MISMATCH');
 return Object.freeze(result);
}
const routeIdentity=d=>canonical(Object.fromEntries(['routeRef','country','region','municipality','service','precision','provider','provenanceRef','revision'].map(k=>[k,d[k]])));
function requireSameRoute(stored,result){if(!stored?.descriptor||routeIdentity(stored.descriptor)!==routeIdentity(result.descriptor))fail('STALE_ROUTE',409)}
export function createLocationRoutingAdapter({authority,resolveRoute,clock=()=>Math.floor(Date.now()/1000)}) {
  const fields=['nonce','routeRef','pointsDigest','provider','provenanceRef','revision','distanceMeters','durationSeconds','country','region','municipality','service','airport','crossBoundary','available','ambiguous'];
  const verify=createAuthorityVerifier(authority,{purpose:'liftd_location_route',fields});
  const verifyNavigation=createAuthorityVerifier(authority,{purpose:'liftd_location_navigation',fields:[...fields,'points']});
  const verifyLookup=createAuthorityVerifier(authority,{purpose:'liftd_location_lookup',fields:['nonce','queryDigest','results']});
  if(typeof resolveRoute!=='function') fail('LOCATION_UNAVAILABLE',503);
  async function resolve(routeRef,riderId,payload,navigation=false) {
    const nonce=randomBytes(24).toString('base64url');
    const pointsDigest=createHash('sha256').update(canonical(payload)).digest('hex');
    const before=clock(); if(!integer(before)||!id(routeRef)||!id(riderId)) fail('LOCATION_UNAVAILABLE',503);
    let signed;
    try {const request=Object.freeze({nonce,routeRef,riderId,pointsDigest,origin:payload.pickup,destination:payload.dropoff,passengerCount:payload.passengerCount});
      signed=await resolveRoute(navigation?{operation:'navigation',request}:request);}
    catch {fail('LOCATION_UNAVAILABLE',503);}
    const now=clock();if(!integer(now)||now<before) fail('LOCATION_UNAVAILABLE',503);
    const proof=(navigation?verifyNavigation:verify)(signed,now);
    if(proof.sub!==riderId||proof.nonce!==nonce||proof.routeRef!==routeRef||proof.pointsDigest!==pointsDigest) fail('LOCATION_BINDING_MISMATCH');
    if(proof.available!==true||proof.ambiguous!==false||!id(proof.provider)||!id(proof.provenanceRef)||!integer(proof.revision)||
      !integer(proof.distanceMeters)||!integer(proof.durationSeconds)||proof.distanceMeters>100000000||proof.durationSeconds>604800||
      Object.entries(VANCOUVER_SCOPE).some(([field,value])=>proof[field]!==value)||proof.airport!==false||proof.crossBoundary!==false) fail('INVALID_ROUTE');
    return Object.freeze({descriptor:Object.freeze({routeRef,...VANCOUVER_SCOPE,precision:'municipality',distanceMeters:proof.distanceMeters,
      durationSeconds:proof.durationSeconds,provider:proof.provider,provenanceRef:proof.provenanceRef,revision:proof.revision}),
      scope:Object.freeze({routeRef,scopeRef:proof.provenanceRef,revision:proof.revision,...VANCOUVER_SCOPE,passengerCount:payload.passengerCount,
        expiresAt:proof.exp,airport:false,crossBoundary:false}),...(navigation?{points:validatePoints(proof.points,payload)}:{})});
  }
  return Object.freeze({resolve,async lookup(riderId,query){
    if(!id(riderId)||typeof query!=='string'||query.trim()!==query||query.length<3||query.length>200||/[\u0000-\u001f]/.test(query))fail('INVALID_LOCATION',400);
    const nonce=randomBytes(24).toString('base64url'),queryDigest=createHash('sha256').update(query).digest('hex'),before=clock();let signed;
    try{signed=await resolveRoute({operation:'lookup',request:{nonce,riderId,query,queryDigest}})}catch{fail('LOCATION_UNAVAILABLE',503)}
    const now=clock();if(!integer(now)||now<before)fail('LOCATION_UNAVAILABLE',503);
    const proof=verifyLookup(signed,now);if(proof.sub!==riderId||proof.nonce!==nonce||proof.queryDigest!==queryDigest||!Array.isArray(proof.results)||proof.results.length>10)fail('LOCATION_BINDING_MISMATCH');
    return Object.freeze(proof.results.map(p=>{record(p,['label','latitude','longitude','precision','source']);if(typeof p.label!=='string'||p.label.length<3||p.label.length>200||/[\u0000-\u001f]/.test(p.label)||p.source!=='place'||p.precision!=='exact')fail('INVALID_LOCATION');return Object.freeze({label:p.label,...normalizePoint({latitude:p.latitude,longitude:p.longitude,precision:p.precision}),source:'place'})}));
  }});
}
export function createPrivateLocationStore(pool,{keys,activeKey,retentionSeconds,verifyRoute,privacyOwner,clock=()=>Math.floor(Date.now()/1000)}) {
  if(!keys||!id(activeKey)||!integer(retentionSeconds)||retentionSeconds<1||retentionSeconds>2592000) fail('PRIVACY_CONFIGURATION_REQUIRED',503);
  const pinned=new Map(Object.entries(keys).map(([key,value])=>[key,Buffer.from(value)]));
  if(!pinned.has(activeKey)||[...pinned].some(([key,value])=>!id(key)||value.length!==32)) fail('PRIVACY_CONFIGURATION_REQUIRED',503);
  const aad=row=>Buffer.from(canonical({routeRef:row.route_ref,riderId:row.rider_id,accountId:row.account_id,expiresAt:Number(row.expires_at)}));
  const alive=row=>{const now=clock();if(!integer(now)||!row||row.tombstoned||!row.sealed||Number(row.expires_at)<=now) fail('LOCATION_EXPIRED');};
  async function verifyLive(row){alive(row);if(privacyOwner&&(await privacyOwner.status({routeRef:row.route_ref,bindingHash:digest(routeBinding(row))})).erased)fail('LOCATION_EXPIRED');}
  function decrypt(row) {
    alive(row);
    try {
      const key=pinned.get(row.sealed.keyId);if(!key) throw Error('missing key');
      const decipher=createDecipheriv('aes-256-gcm',key,Buffer.from(row.sealed.iv,'base64url'));
      decipher.setAAD(aad(row));decipher.setAuthTag(Buffer.from(row.sealed.tag,'base64url'));
      return JSON.parse(Buffer.concat([decipher.update(Buffer.from(row.sealed.ciphertext,'base64url')),decipher.final()]).toString('utf8'));
    } catch {fail('PRIVATE_LOCATION_UNAVAILABLE',503);}
  }
  async function rowFor(routeRef,client=pool,lock=false) {
    if(!id(routeRef)) fail('INVALID_LOCATION',400);
    return (await client.query(`SELECT * FROM liftd.private_locations WHERE route_ref=$1${lock?' FOR UPDATE':''}`,[routeRef])).rows[0];
  }
  return Object.freeze({
    async existingRouteRef(principal,commandId,payload){
      const prior=(await pool.query('SELECT * FROM liftd.private_locations WHERE rider_id=$1 AND command_id=$2',[principal.subject,commandId])).rows[0];
      if(!prior)return createHmac('sha256',pinned.get(activeKey)).update(canonical(['liftd-location-route-ref-v1',principal.subject,principal.accountId,commandId])).digest('base64url');
      await verifyLive(prior);
      if(prior.account_id!==principal.accountId||canonical(decrypt(prior))!==canonical(payload))fail('IDEMPOTENCY_CONFLICT',409);
      return prior.route_ref;
    },
    async save(principal,commandId,payload,descriptor,guard) {
      let client;
      try {
        client=await pool.connect();await client.query('BEGIN');
        await client.query("SET LOCAL lock_timeout='3s'");
        await client.query('SELECT pg_advisory_xact_lock(hashtextextended($1,0))',[`liftd:location:${principal.subject}:${commandId}`]);
        await guard();
        const prior=(await client.query('SELECT * FROM liftd.private_locations WHERE rider_id=$1 AND command_id=$2 FOR UPDATE',[principal.subject,commandId])).rows[0];
        if(prior) {
          await verifyLive(prior);
          if(prior.account_id!==principal.accountId||canonical(decrypt(prior))!==canonical(payload)) fail('IDEMPOTENCY_CONFLICT',409);
          requireSameRoute(prior,{descriptor});await guard();await client.query('COMMIT');return Object.freeze({...prior.descriptor,expiresAt:Number(prior.expires_at)});
        }
        const now=clock();if(!integer(now)) fail('PRIVACY_CONFIGURATION_REQUIRED',503);
        const row={route_ref:descriptor.routeRef,rider_id:principal.subject,account_id:principal.accountId,expires_at:now+retentionSeconds};
        const iv=randomBytes(12),cipher=createCipheriv('aes-256-gcm',pinned.get(activeKey),iv);cipher.setAAD(aad(row));
        const ciphertext=Buffer.concat([cipher.update(canonical(payload),'utf8'),cipher.final()]);
        const sealed={keyId:activeKey,iv:iv.toString('base64url'),tag:cipher.getAuthTag().toString('base64url'),ciphertext:ciphertext.toString('base64url')};
        await guard();
        await client.query('INSERT INTO liftd.private_locations(route_ref,rider_id,account_id,command_id,expires_at,sealed,descriptor) VALUES($1,$2,$3,$4,$5,$6,$7)',
          [row.route_ref,row.rider_id,row.account_id,commandId,row.expires_at,sealed,descriptor]);
        await guard();await client.query('COMMIT');return Object.freeze({...descriptor,expiresAt:row.expires_at});
      } catch(error) {if(client){try{await client.query('ROLLBACK');}catch{}}if(error instanceof AuthError)throw error;fail('PRIVATE_LOCATION_UNAVAILABLE',503);}
      finally{client?.release();}
    },
    async bind(client,trip,principal) {
      const row=await rowFor(trip.routeRef,client,true);await verifyLive(row);
      if(row.rider_id!==principal.subject||row.account_id!==principal.accountId||(row.trip_id&&row.trip_id!==trip.id)) fail('LOCATION_SCOPE_DENIED');
      if(verifyRoute){const result=await verifyRoute(row.route_ref,row.rider_id,decrypt(row));requireSameRoute(row,result);if(clock()>=result.scope.expiresAt)fail('LOCATION_EXPIRED');alive(row);}
      await client.query('UPDATE liftd.private_locations SET trip_id=$1 WHERE route_ref=$2',[trip.id,trip.routeRef]);
    },
    async owned(routeRef,principal,trip) {
      const row=await rowFor(routeRef);await verifyLive(row);
      const rider=principal.role==='rider'&&principal.subject===row.rider_id&&principal.accountId===row.account_id;
      const driver=principal.role==='driver'&&trip&&trip.id===row.trip_id&&trip.routeRef===routeRef&&trip.driverId===principal.subject&&
        ['ASSIGNED','ARRIVED','IN_PROGRESS'].includes(trip.state);
      if(!rider&&!driver) fail('LOCATION_SCOPE_DENIED');
      return Object.freeze({payload:decrypt(row),riderId:row.rider_id,descriptor:row.descriptor,expiresAt:Number(row.expires_at)});
    },
    async assertLive(routeRef){await verifyLive(await rowFor(routeRef))},
    async forRouting(routeRef) {
      const row=await rowFor(routeRef);await verifyLive(row);
      return Object.freeze({payload:decrypt(row),riderId:row.rider_id,descriptor:row.descriptor,expiresAt:Number(row.expires_at)});
    },
    async purgeExpired() {
      const now=clock();if(!integer(now))fail('PRIVACY_CONFIGURATION_REQUIRED',503);
      const c=await pool.connect();try{await c.query('BEGIN');await c.query("SET LOCAL lock_timeout='3s'");const n=await eraseExpiredLocations(c,{now,owner:privacyOwner});await c.query('COMMIT');return n}catch{await c.query('ROLLBACK').catch(()=>{});fail('PRIVATE_LOCATION_UNAVAILABLE',503)}finally{c.release()}
    },
  });
}
export function createLocationService({authenticator,tripStore,privateStore,routingAdapter,verifyDriver,clock=()=>Math.floor(Date.now()/1000)}) {
  const current=p=>{const now=clock();if(!integer(now)||now>=p.expiresAt)fail('AUTHORIZATION_EXPIRED',401);};
  const refreshed=async(stored,navigation=false)=>{
    const result=await routingAdapter.resolve(stored.descriptor.routeRef,stored.riderId,stored.payload,navigation);
    requireSameRoute(stored,result);if(clock()>=stored.expiresAt||clock()>=result.scope.expiresAt)fail('LOCATION_EXPIRED');
    return result;
  };
  const readPrivate=async(token,tripId,navigation=false)=>{
    const permission={action:'trip.read',resource:`trip:${tripId}`};
    const principal=await authenticator.authorize(token,permission);current(principal);
    const trip=await tripStore.get(tripId);if(!trip)fail('LOCATION_SCOPE_DENIED');
    if(navigation&&principal.role!=='driver'||principal.role==='rider'&&trip.riderId!==principal.subject)fail('LOCATION_SCOPE_DENIED');
    const result=await privateStore.owned(trip.routeRef,principal,trip);
    const route=navigation?await refreshed(result,true):null;
    const admission=principal.role==='driver'&&verifyDriver?await verifyDriver(trip,principal):null;
    const latest=await tripStore.get(tripId),fresh=await authenticator.authorize(token,permission);current(fresh);
    if(!latest||canonical(latest)!==canonical(trip)||!samePrincipal(fresh,principal))fail('LOCATION_SCOPE_DENIED');
    if(privateStore.assertLive)await privateStore.assertLive(trip.routeRef);
    if(clock()>=result.expiresAt||route&&clock()>=route.scope.expiresAt||admission&&clock()>=admission.expiresAt)fail('LOCATION_EXPIRED');
    if(!navigation)return Object.freeze({...result.payload,expiresAt:result.expiresAt});
    return Object.freeze({tripId:trip.id,routeRef:trip.routeRef,tripRevision:trip.revision,routeRevision:route.scope.revision,provenanceRef:route.scope.scopeRef,
      expiresAt:Math.min(result.expiresAt,route.scope.expiresAt,fresh.expiresAt,admission?.expiresAt??Infinity),distanceMeters:route.descriptor.distanceMeters,durationSeconds:route.descriptor.durationSeconds,
      points:route.points,pickup:result.payload.pickup,dropoff:result.payload.dropoff});
  };
  return Object.freeze({
    async lookup(token,input){
      record(input,['riderId','query']);if(!id(input.riderId)||typeof input.query!=='string')fail('INVALID_LOCATION',400);
      const permission={action:'route.prepare',resource:`account:${input.riderId}`},p=await authenticator.authorize(token,permission);current(p);
      if(p.role!=='rider'||p.subject!==input.riderId)fail('LOCATION_SCOPE_DENIED');
      const results=await routingAdapter.lookup(p.subject,input.query.trim()),fresh=await authenticator.authorize(token,permission);current(fresh);
      if(!samePrincipal(p,fresh))fail('LOCATION_SCOPE_DENIED');return results;
    },
    async prepare(token,input) {
      const payload=locationPayload(input);
      const permission={action:'route.prepare',resource:`account:${input.riderId}`};
      const principal=await authenticator.authorize(token,permission);current(principal);
      if(principal.subject!==input.riderId||principal.role!=='rider')fail('LOCATION_SCOPE_DENIED');
      const routeRef=await privateStore.existingRouteRef(principal,input.commandId,payload)??randomBytes(24).toString('base64url');
      const result=await routingAdapter.resolve(routeRef,principal.subject,payload);
      const guard=async()=>{const fresh=await authenticator.authorize(token,permission);current(fresh);
        if(!samePrincipal(fresh,principal))fail('LOCATION_SCOPE_DENIED');if(clock()>=result.scope.expiresAt)fail('LOCATION_EXPIRED');};
      return privateStore.save(principal,input.commandId,payload,result.descriptor,guard);
    },
    coordinates:(token,tripId)=>readPrivate(token,tripId),
    navigation:(token,tripId)=>readPrivate(token,tripId,true),
    async quoteRouteFor(routeRef){const result=await refreshed(await privateStore.forRouting(routeRef));if(privateStore.assertLive)await privateStore.assertLive(routeRef);return result},
    async routeScopeFor(routeRef){const result=await refreshed(await privateStore.forRouting(routeRef));if(privateStore.assertLive)await privateStore.assertLive(routeRef);return result.scope},

  });
}
