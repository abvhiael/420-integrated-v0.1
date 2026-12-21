import {assertSafetyRiskAllowed} from './safety-control.mjs';
import {samePrincipal,AuthError, record} from './auth.mjs';
import {createTrip, transitionTrip, participantView} from './trip.mjs';
const id = value => typeof value === 'string' && /^[A-Za-z0-9_-]{1,128}$/.test(value);
// Protected application boundary. Store must be server-owned; durable CAS is L01.4.
export function createTripService({authenticator, store, clock = () => Math.floor(Date.now() / 1000),
  isPaused = () => true, admissionFor = async () => undefined, eligibilityAdapter, privateLocationStore, dispatchAdapter, quoteService, paymentService}) {
  if (!authenticator || typeof authenticator.authorize !== 'function' || !store ||
    (typeof store.get !== 'function' || (typeof store.execute !== 'function' && ['create', 'compareAndSwap'].some(method => typeof store[method] !== 'function')))) throw new AuthError('SERVICE_UNAVAILABLE', 503);
  if (eligibilityAdapter !== undefined && typeof eligibilityAdapter?.admissionFor !== 'function') throw new AuthError('SERVICE_UNAVAILABLE', 503);
  if (quoteService && (!store.execute || !dispatchAdapter || !eligibilityAdapter)) throw new AuthError('SERVICE_UNAVAILABLE',503);
  if(paymentService && (!quoteService||!dispatchAdapter||!store.execute)) throw new AuthError('SERVICE_UNAVAILABLE',503);
  const resolveAdmission = eligibilityAdapter?.admissionFor ?? admissionFor;
  const current = principal => {
    const now = clock();
    if (!Number.isSafeInteger(now) || now < 0 || now >= principal.expiresAt) throw new AuthError('AUTHORIZATION_EXPIRED');
    return now;
  };
  const actor = principal => ({subject: principal.subject, role: principal.role === 'operator' ? 'dispatcher' : principal.role});
  return Object.freeze({
    async create(token, input) {
      record(input, ['id', 'routeRef', 'riderId', 'commandId', 'quoteId']);
      if (!id(input.riderId)) throw new AuthError('INVALID_REQUEST', 400);
      const principal = await authenticator.authorize(token, {action: 'trip.create', resource: `account:${input.riderId}`});
      const trip = createTrip({id: input.id, routeRef: input.routeRef}, actor(principal));
      current(principal);
      if (store.execute) {
        const guard = async () => {
          const fresh = await authenticator.authorize(token, {action: 'trip.create', resource: `account:${input.riderId}`});
          if (!samePrincipal(fresh,principal)) throw new AuthError('SESSION_BINDING_MISMATCH');
          current(fresh);
        };
        return store.execute({actorId: principal.subject, commandId: input.commandId, tripId: trip.id, action: 'create',
          request: {id: input.id, routeRef: input.routeRef, riderId: input.riderId, ...(input.quoteId !== undefined ? {quoteId:input.quoteId} : {})}, guard, commitGuard:guard, beforeLock:paymentService?.lock,
          afterWrite: async (client,next) => {
            if(privateLocationStore) await privateLocationStore.bind(client,next,principal);
            if(quoteService) await quoteService.bind(client,next,principal,input.quoteId);
            if(paymentService) await paymentService.recordLifecycle(client,next,'create',current(principal));
          }}, async (_old,client) => {if(client?.query)await assertSafetyRiskAllowed(client);return trip});
      }
      const fresh=await authenticator.authorize(token,{action:'trip.create',resource:`account:${input.riderId}`});if(!samePrincipal(fresh,principal))throw new AuthError('SESSION_BINDING_MISMATCH');current(fresh);
      await store.create(trip); return trip;
    },
    async read(token, tripId) {
      if (!id(tripId)) throw new AuthError('INVALID_REQUEST', 400);
      const principal = await authenticator.authorize(token, {action: 'trip.read', resource: `trip:${tripId}`});
      const trip = await store.get(tripId);
      if (!trip) throw new AuthError('TRIP_UNAVAILABLE', 404);
      const fresh=await authenticator.authorize(token,{action:'trip.read',resource:`trip:${tripId}`});
      if(!samePrincipal(fresh,principal))throw new AuthError('SESSION_BINDING_MISMATCH');current(fresh);
      return participantView(trip, actor(principal));
    },
    async transition(token, tripId, command) {
      if (!id(tripId)) throw new AuthError('INVALID_REQUEST', 400);
      record(command, ['action', 'expectedRevision', 'driverId', 'vehicleId', 'commandId', 'pickupConfirmed']);
      if (!['assign', 'match', 'arrive', 'start', 'complete', 'cancel', 'expire', 'offer_reject'].includes(command.action)) throw new AuthError('INVALID_REQUEST', 400);
      const action = command.action === 'match' ? 'assign' : command.action;
      if(action==='start'&&command.pickupConfirmed!==true)throw new AuthError('PICKUP_CONFIRMATION_REQUIRED',403);
      if(action!=='start'&&Object.hasOwn(command,'pickupConfirmed'))throw new AuthError('INVALID_REQUEST',400);
      if(action==='offer_reject'&&(!dispatchAdapter||!store.execute))throw new AuthError('DISPATCH_UNAVAILABLE',503);
      if ((command.action === 'match' || action === 'expire') && (!dispatchAdapter || !store.execute)) throw new AuthError('DISPATCH_UNAVAILABLE',503);
      if (dispatchAdapter && action === 'assign' && (command.action !== 'match' || 'driverId' in command || 'vehicleId' in command)) throw new AuthError('SERVER_MATCH_REQUIRED',400);
      const principal = await authenticator.authorize(token, {action: action==='offer_reject'?'offer.respond':`trip.${action}`, resource: `trip:${tripId}`});
      const {commandId, ...originalCommand} = command;
      const {pickupConfirmed,...transitionFields}=originalCommand;
      let domainCommand = {...transitionFields,action};
      let lastAdmission, lockedTrip, selection, lease, transactionClient, viability;
      const produce = async (trip, client) => {
        if (!trip) throw new AuthError('TRIP_UNAVAILABLE', 404);
        lockedTrip = trip; transactionClient = client;
        if (dispatchAdapter && action === 'assign') {
          selection = await dispatchAdapter.select(client,trip,domainCommand,quoteService ? candidate=>quoteService.assignment(client,trip,candidate) : undefined); domainCommand = selection.command;
        } else if (dispatchAdapter && trip.driverId) lease = await dispatchAdapter.leaseFor(client,trip,action);
        lastAdmission = ['assign', 'arrive', 'start'].includes(action) ? await resolveAdmission(trip, domainCommand, principal) : undefined;
        if(quoteService && ['assign','arrive','start'].includes(action)) viability=await quoteService.assignment(client,trip,domainCommand);
        const now = current(principal);
        return transitionTrip(trip, domainCommand, actor(principal), {now, paused: isPaused(), admission: lastAdmission, ...(['expire','offer_reject'].includes(action) ? {assignmentExpiresAt:Number(lease?.expires_at)} : {})});
      };
      let next;
      if (store.execute) {
        const guard = async () => {
          const fresh = await authenticator.authorize(token, {action: action==='offer_reject'?'offer.respond':`trip.${action}`, resource: `trip:${tripId}`});
          if (!samePrincipal(fresh,principal)) throw new AuthError('SESSION_BINDING_MISMATCH');
          if (lastAdmission) lastAdmission = await resolveAdmission(lockedTrip, domainCommand, fresh);
          if (transactionClient && dispatchAdapter) await dispatchAdapter.check(transactionClient,lockedTrip,action,selection,lease);
          if(transactionClient && quoteService && ['assign','arrive','start'].includes(action)) viability=await quoteService.assignment(transactionClient,lockedTrip,domainCommand);
          const final=await authenticator.authorize(token,{action: action==='offer_reject'?'offer.respond':`trip.${action}`,resource:`trip:${tripId}`});
          if(!samePrincipal(final,principal))throw new AuthError('SESSION_BINDING_MISMATCH');
          const now = current(final);
          if (lastAdmission && lastAdmission.expiresAt <= now) throw new AuthError('ADMISSION_REQUIRED', 403);
          if (['assign', 'arrive', 'start'].includes(action) && isPaused()) throw new AuthError('SERVICE_PAUSED', 409);
        };
        next = await store.execute({actorId: principal.subject, commandId, tripId, action, request: originalCommand, guard, commitGuard:async()=>{const fresh=await authenticator.authorize(token,{action:action==='offer_reject'?'offer.respond':`trip.${action}`,resource:`trip:${tripId}`});if(!samePrincipal(fresh,principal))throw new AuthError('SESSION_BINDING_MISMATCH');current(fresh);
          if(selection&&dispatchAdapter)await dispatchAdapter.check(transactionClient,lockedTrip,action,selection,lease);
          if(lastAdmission){lastAdmission=await resolveAdmission(lockedTrip,domainCommand,fresh);if(isPaused()||lastAdmission.expiresAt<=current(fresh))throw new AuthError('ADMISSION_REQUIRED',403);}
          if(selection&&selection.expiresAt<=current(fresh)||lease&&['arrive','offer_reject'].includes(action)&&Number(lease.expires_at)<=current(fresh))throw new AuthError('ASSIGNMENT_EXPIRED');
          const final=await authenticator.authorize(token,{action:action==='offer_reject'?'offer.respond':`trip.${action}`,resource:`trip:${tripId}`});if(!samePrincipal(final,principal))throw new AuthError('SESSION_BINDING_MISMATCH');current(final);
          if(lastAdmission&&(lastAdmission.expiresAt<=clock()||isPaused())||selection&&selection.expiresAt<=clock()||lease&&['arrive','offer_reject'].includes(action)&&Number(lease.expires_at)<=clock())throw new AuthError('ADMISSION_REQUIRED',403);
        }, beforeLock:paymentService?.lock,
          afterWrite: async(client,result)=>{
            if(dispatchAdapter) await dispatchAdapter.apply(client,result,action,selection);
            if(quoteService) await quoteService.apply(client,result,action==='offer_reject'?'cancel':action,viability);
            if(paymentService) await paymentService.recordLifecycle(client,result,action==='offer_reject'?'cancel':action,current(principal));
          }}, produce);
      } else {
        const trip = await store.get(tripId); next = await produce(trip);
        const fresh=await authenticator.authorize(token,{action:action==='offer_reject'?'offer.respond':`trip.${action}`,resource:`trip:${tripId}`});if(!samePrincipal(fresh,principal))throw new AuthError('SESSION_BINDING_MISMATCH');current(fresh);
        await store.compareAndSwap(trip.id, trip.revision, next);
      }
      return principal.role === 'operator' ? Object.freeze({id: next.id, state: next.state, revision: next.revision}) : participantView(next, actor(principal));
    },
  });
}
