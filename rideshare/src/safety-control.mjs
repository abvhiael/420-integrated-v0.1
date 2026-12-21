import {AuthError} from './auth.mjs';
// This is an additional durable stop, never an admission authority. Existing
// independent production/transport and Pay admission guards remain mandatory.
export async function assertSafetyRiskAllowed(client){
 await client.query("SELECT pg_advisory_xact_lock_shared(hashtextextended('liftd:safety-control',0))");
 const s=(await client.query('SELECT state FROM liftd.safety_control WHERE singleton=true')).rows[0]?.state;
 if(!['PAUSED','RESTORED_PAUSED'].includes(s))throw new AuthError('SERVICE_SUSPENDED',409);
}
