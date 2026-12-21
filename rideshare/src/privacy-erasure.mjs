import {createHash} from 'node:crypto';
import {canonical} from './canonical.mjs';
import {AuthError} from './auth.mjs';
export const digest=x=>createHash('sha256').update(canonical(x)).digest('hex');
export const lockPrivacy=c=>c.query("SELECT pg_advisory_xact_lock(hashtextextended('liftd:privacy-retention',0))");
export const routeBinding=r=>({routeRef:r.route_ref,riderId:r.rider_id,accountId:r.account_id,commandId:r.command_id,expiresAt:Number(r.expires_at)});
const fail=(code,status=503)=>{throw new AuthError(code,status)};
export async function eraseLocation(c,row,{owner,requestRef,now,restoring=false}){
 const binding=routeBinding(row),bindingHash=digest(binding);
 if(!row.tombstoned&&(await c.query('SELECT liftd.privacy_is_protected($1) AS protected',[row.trip_id])).rows[0].protected)fail('PRIVACY_PROTECTED_RECORD',403);
 const existing=(await c.query('SELECT * FROM liftd.privacy_tombstones WHERE route_ref=$1',[row.route_ref])).rows[0];
 if(existing&&existing.binding_hash!==bindingHash)fail('PRIVACY_TOMBSTONE_CONFLICT');
 if(row.tombstoned&&existing&&(!owner||existing.owner_receipt))return false;
 // Independent journal must durably commit BEFORE primary ciphertext removal.
 const receipt=owner?await owner.tombstone({bindingHash,routeRef:row.route_ref,subjectRef:row.rider_id,requestRef,restoring}):null;
 if(owner&&(!receipt||receipt.bindingHash!==bindingHash||receipt.routeRef!==row.route_ref))fail('PRIVACY_JOURNAL_UNCONFIRMED');
 await c.query('INSERT INTO liftd.privacy_tombstones(route_ref,binding_hash,owner_receipt,recorded_at) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING',[row.route_ref,bindingHash,receipt,now]);
 await c.query('INSERT INTO liftd.privacy_erasure_jobs(route_ref,request_ref,subject_ref,next_attempt) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING',[row.route_ref,'erase_'+bindingHash,row.rider_id,now]);
 await c.query('UPDATE liftd.private_locations SET sealed=NULL,tombstoned=true WHERE route_ref=$1 AND NOT tombstoned',[row.route_ref]);
 return !row.tombstoned;
}
export async function eraseExpiredLocations(c,{now,owner,limit=100}){
 await lockPrivacy(c);
 const rows=(await c.query('SELECT * FROM liftd.private_locations WHERE NOT tombstoned AND expires_at<=$1 AND NOT liftd.privacy_is_protected(trip_id) ORDER BY expires_at,route_ref LIMIT $2 FOR UPDATE',[now,limit])).rows;
 let count=0;for(const row of rows)if(await eraseLocation(c,row,{owner,now,requestRef:'expiry_'+digest(routeBinding(row))}))count++;
 return count;
}
