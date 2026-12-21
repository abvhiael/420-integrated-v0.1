import {checkSchema} from './schema.mjs';
import {assessReadiness} from './deployment-security.mjs';
const deny=()=>{throw Error('R14_DATABASE_AUTHORITY_DENIED')};
// Every relation from migrations 001–022 is explicitly classified. No wildcard
// future-table grants. Append-only records receive no UPDATE or DELETE privilege.
const append='events commands availability_commands fare_quotes quote_consents quote_commands trip_quotes trip_viability subsidy_bindings cancellation_assessments wallet_consents payment_events financial_receipts financial_commands payout_projections settlement_funding operation_events safety_incidents safety_commands safety_resolutions driver_onboarding_commands offer_commands operator_audit travel_handoffs support_commands support_events review_commands review_events fraud_commands fraud_events privacy_commands privacy_events arbitration_observations safety_delivery_receipts safety_operations incident_evidence privacy_tombstones privacy_request_routes'.split(' ');
const mutable='trips private_locations driver_availability assignment_leases trip_financial_timing payment_intents pay_operations rider_preferences driver_onboarding support_cases trip_reviews fraud_cases privacy_requests recovery_jobs communication_outbox reputation_outbox arbitration_links safety_duty_queue safety_audit_queue safety_worker_status privacy_legal_holds privacy_erasure_jobs privacy_alerts'.split(' ');
const singleton='safety_control privacy_worker'.split(' ');
export const tablePolicy=Object.freeze(Object.fromEntries([
 ['migrations',['SELECT']],...append.map(t=>[t,['SELECT','INSERT']]),...mutable.map(t=>[t,['SELECT','INSERT','UPDATE']]),...singleton.map(t=>[t,['SELECT','UPDATE']]),['mobile_signins',['SELECT','INSERT','UPDATE','DELETE']]
].map(([t,p])=>[t,Object.freeze(p)])));
const seqPolicy=Object.freeze(['payout_projections_id_seq','operator_audit_id_seq']);
const same=(a,b)=>a.length===b.length&&a.slice().sort().join(',')===b.slice().sort().join(',');
async function identity(c,role,database){
 const r=(await c.query("SELECT current_user AS role,current_database() AS db,r.rolsuper,r.rolcreatedb,r.rolcreaterole,r.rolreplication,r.rolbypassrls,EXISTS(SELECT 1 FROM pg_auth_members WHERE member=r.oid) AS member,(SELECT ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid()) AS tls FROM pg_roles r WHERE r.rolname=current_user")).rows[0];
 if(!r||r.role!==role||r.db!==database||r.rolsuper||r.rolcreatedb||r.rolcreaterole||r.rolreplication||r.rolbypassrls||r.member||r.tls!==true)deny();
}
async function inventory(c){
 const rows=(await c.query("SELECT c.relname AS name,c.relkind AS kind,pg_get_userbyid(c.relowner) AS owner FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='liftd' AND c.relkind IN ('r','p','S','v','m','f')")).rows;
 if(!same(rows.filter(x=>x.kind==='r'||x.kind==='p').map(x=>x.name),Object.keys(tablePolicy))||
 !same(rows.filter(x=>x.kind==='S').map(x=>x.name),seqPolicy)||rows.some(x=>x.owner!=='liftd_migrator'||!['r','p','S'].includes(x.kind)))deny();
}
export async function verifyMigrator(pool,database){
 const c=await pool.connect();try{await identity(c,'liftd_migrator',database)}finally{c.release()}
}
export async function applyRuntimePolicy(pool,database){
 const c=await pool.connect();
 try{
  await identity(c,'liftd_migrator',database);
  await c.query('BEGIN');
  await checkSchema(c);await inventory(c);
  const r=(await c.query("SELECT oid,rolsuper,rolcreatedb,rolcreaterole,rolreplication,rolbypassrls,rolcanlogin FROM pg_roles WHERE rolname='liftd_runtime'")).rows[0];
  if(!r||!r.rolcanlogin||r.rolsuper||r.rolcreatedb||r.rolcreaterole||r.rolreplication||r.rolbypassrls||(await c.query('SELECT 1 FROM pg_auth_members WHERE member=$1',[r.oid])).rowCount)deny();
  // Identifiers originate solely from the reviewed static policy.
  await c.query('REVOKE ALL ON SCHEMA liftd FROM PUBLIC,liftd_runtime');
  await c.query('REVOKE ALL ON ALL TABLES IN SCHEMA liftd FROM PUBLIC,liftd_runtime');
  await c.query('REVOKE ALL ON ALL SEQUENCES IN SCHEMA liftd FROM PUBLIC,liftd_runtime');
  await c.query('REVOKE ALL ON ALL FUNCTIONS IN SCHEMA liftd FROM PUBLIC,liftd_runtime');
  await c.query('GRANT USAGE ON SCHEMA liftd TO liftd_runtime');
  for(const [t,p] of Object.entries(tablePolicy))await c.query('GRANT '+p.join(',')+' ON liftd.'+t+' TO liftd_runtime');
  await c.query('GRANT USAGE ON SEQUENCE liftd.payout_projections_id_seq TO liftd_runtime');
  await c.query('GRANT EXECUTE ON FUNCTION liftd.privacy_is_protected(text) TO liftd_runtime');
  await c.query('COMMIT');
 }catch(e){await c.query('ROLLBACK').catch(()=>{});throw e}finally{c.release()}
}
export async function verifyRuntimePolicy(pool,database){
 const c=await pool.connect();try{
  await identity(c,'liftd_runtime',database);
  await checkSchema(c);await inventory(c);
  const privileges=(await c.query("SELECT has_database_privilege(current_user,current_database(),'CREATE') AS db_create,has_database_privilege(current_user,current_database(),'TEMP') AS db_temp,has_schema_privilege(current_user,'liftd','CREATE') AS schema_create,has_schema_privilege(current_user,'public','CREATE') AS public_create,has_schema_privilege(current_user,'liftd','USAGE') AS schema_use,(SELECT pg_get_userbyid(datdba)=current_user FROM pg_database WHERE datname=current_database()) AS db_owner")).rows[0];
  if(!privileges?.schema_use||Object.entries(privileges).some(([k,v])=>k!=='schema_use'&&v))deny();
  const rows=(await c.query("SELECT c.relname AS name,p.priv,has_table_privilege(current_user,c.oid,p.priv) AS allowed,has_table_privilege(current_user,c.oid,p.priv||' WITH GRANT OPTION') AS grantable,CASE WHEN p.priv IN ('SELECT','INSERT','UPDATE','REFERENCES') THEN has_any_column_privilege(current_user,c.oid,p.priv) ELSE false END AS column_allowed FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace CROSS JOIN unnest(ARRAY['SELECT','INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER']) AS p(priv) WHERE n.nspname='liftd' AND c.relkind IN ('r','p')")).rows;
  if(rows.length!==Object.keys(tablePolicy).length*7||rows.some(x=>x.allowed!==tablePolicy[x.name]?.includes(x.priv)||x.grantable||(!x.allowed&&x.column_allowed)))deny();
  const seq=(await c.query("SELECT has_sequence_privilege(current_user,'liftd.payout_projections_id_seq','USAGE') AS use,has_sequence_privilege(current_user,'liftd.payout_projections_id_seq','UPDATE') AS update,has_sequence_privilege(current_user,'liftd.payout_projections_id_seq','SELECT') AS read,has_sequence_privilege(current_user,'liftd.payout_projections_id_seq','USAGE WITH GRANT OPTION') AS grantable")).rows[0];
  if(!seq?.use||seq.update||seq.read||seq.grantable)deny();
  const identitySeq=(await c.query("SELECT has_sequence_privilege(current_user,'liftd.operator_audit_id_seq','USAGE') AS use,has_sequence_privilege(current_user,'liftd.operator_audit_id_seq','UPDATE') AS update,has_sequence_privilege(current_user,'liftd.operator_audit_id_seq','SELECT') AS read")).rows[0];
  if(!identitySeq||Object.values(identitySeq).some(Boolean))deny();
  const f=(await c.query("SELECT p.proname AS name,pg_get_function_identity_arguments(p.oid) AS args,has_function_privilege(current_user,p.oid,'EXECUTE') AS allowed,has_function_privilege(current_user,p.oid,'EXECUTE WITH GRANT OPTION') AS grantable FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname='liftd'")).rows;
  if(f.filter(x=>x.allowed).length!==1||f.some(x=>x.grantable||x.allowed&&x.name!=='privacy_is_protected'))deny();
 }finally{c.release()}
 const state=await assessReadiness(pool,{minimumMigrations:22});
 return Object.freeze({ready:true,appliedMigrations:state.appliedMigrations});
}
