-- GROW-R08: authoritative harvest-to-stock transaction and scoped inventory mutations.
BEGIN;
SELECT pg_advisory_xact_lock(420203);
-- The offline schema owner has transactional exclusive DDL locks. Temporarily
-- remove FORCE only for reconciliation across existing tenants, restore before
-- commit; any invalid historical quantity aborts the entire upgrade.
ALTER TABLE grow_private.harvest_records NO FORCE ROW LEVEL SECURITY;
ALTER TABLE grow_private.inventory_lots_v2 NO FORCE ROW LEVEL SECURITY;
ALTER TABLE grow_private.inventory_ledger_v2 NO FORCE ROW LEVEL SECURITY;
DO $reconcile$
BEGIN
 IF EXISTS (
 SELECT 1 FROM grow_private.inventory_lots_v2 l
 WHERE l.balance<>coalesce((SELECT sum(CASE WHEN e.kind IN ('ISSUE','CONSUME','ADJUST_OUT','TRANSFER_OUT') THEN -e.quantity ELSE e.quantity END)
 FROM grow_private.inventory_ledger_v2 e WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id),0)
 ) THEN RAISE EXCEPTION 'unreconciled legacy inventory balance'; END IF;
 IF EXISTS (
 SELECT 1 FROM grow_private.inventory_lots_v2 l JOIN grow_private.harvest_records h ON h.tenant_id=l.tenant_id AND h.harvest_id=l.harvest_id
 WHERE l.kind='HARVEST' AND (
  (SELECT count(*) FROM grow_private.inventory_ledger_v2 e WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id AND e.kind='OPENING' AND e.quantity=h.weight_grams)<>1
  OR EXISTS(SELECT 1 FROM grow_private.inventory_ledger_v2 e WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id AND e.kind NOT IN ('OPENING','ISSUE','CONSUME','ADJUST_OUT'))
  OR (SELECT count(*) FROM grow_private.inventory_ledger_v2 e WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id AND e.kind='OPENING')<>1
 )) THEN RAISE EXCEPTION 'unreconciled legacy harvest provenance; offline investigation required'; END IF;
END $reconcile$;
-- Missing inventory is derived solely from the immutable historical observed
-- weight. The new opening is explicitly a migration event, not backdated.
WITH added AS (
 INSERT INTO grow_private.inventory_lots_v2(tenant_id,lot_id,facility_id,zone_id,kind,unit,label,harvest_id,created_by)
 SELECT h.tenant_id,gen_random_uuid(),h.facility_id,h.zone_id,'HARVEST','g','Harvest '||h.harvest_id::text,h.harvest_id,'R08_MIGRATION_RECONCILIATION'
 FROM grow_private.harvest_records h WHERE NOT EXISTS(SELECT 1 FROM grow_private.inventory_lots_v2 l WHERE l.tenant_id=h.tenant_id AND l.harvest_id=h.harvest_id)
 RETURNING tenant_id,lot_id,facility_id,zone_id,harvest_id
)
INSERT INTO grow_private.inventory_ledger_v2(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,reference_id,occurred_at)
 SELECT a.tenant_id,gen_random_uuid(),a.lot_id,a.facility_id,a.zone_id,'OPENING',h.weight_grams,'Reconciled immutable historical harvest','R08_MIGRATION_RECONCILIATION','r08-migration','open:'||a.lot_id::text,h.harvest_id::text,clock_timestamp()
 FROM added a JOIN grow_private.harvest_records h ON h.tenant_id=a.tenant_id AND h.harvest_id=a.harvest_id;
SET CONSTRAINTS ALL IMMEDIATE;
ALTER TABLE grow_private.harvest_records FORCE ROW LEVEL SECURITY;
ALTER TABLE grow_private.inventory_lots_v2 FORCE ROW LEVEL SECURITY;
ALTER TABLE grow_private.inventory_ledger_v2 FORCE ROW LEVEL SECURITY;

-- Preserve a single paired transfer reference across concurrent transactions.
CREATE UNIQUE INDEX inventory_transfer_side_unique ON grow_private.inventory_ledger_v2(tenant_id,reference_id,kind) WHERE kind IN ('TRANSFER_IN','TRANSFER_OUT');
CREATE UNIQUE INDEX inventory_opening_unique ON grow_private.inventory_ledger_v2(tenant_id,lot_id) WHERE kind='OPENING';

-- No relabelling, scope changes or deletion of origin lots. Balance remains
-- mutable only through the existing guarded ledger trigger.
CREATE FUNCTION grow_private.guard_inventory_origin() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $fn$
BEGIN
 IF TG_OP='DELETE' OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id OR NEW.lot_id IS DISTINCT FROM OLD.lot_id
 OR NEW.facility_id IS DISTINCT FROM OLD.facility_id OR NEW.zone_id IS DISTINCT FROM OLD.zone_id
 OR NEW.kind IS DISTINCT FROM OLD.kind OR NEW.unit IS DISTINCT FROM OLD.unit OR NEW.label IS DISTINCT FROM OLD.label
 OR NEW.harvest_id IS DISTINCT FROM OLD.harvest_id OR NEW.created_by IS DISTINCT FROM OLD.created_by OR NEW.created_at IS DISTINCT FROM OLD.created_at
 THEN RAISE EXCEPTION 'inventory origin immutable' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $fn$;
CREATE TRIGGER inventory_origin_immutable BEFORE UPDATE OR DELETE ON grow_private.inventory_lots_v2
 FOR EACH ROW EXECUTE FUNCTION grow_private.guard_inventory_origin();

-- One origin lot per harvested plant. Reject additional opening credits,
-- untraceable replenishment or transfers between distinct harvest origins.
CREATE FUNCTION grow_private.guard_harvest_stock() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE l grow_private.inventory_lots_v2%ROWTYPE; h grow_private.harvest_records%ROWTYPE; debit numeric; returned numeric;
BEGIN
 SELECT * INTO l FROM grow_private.inventory_lots_v2 WHERE tenant_id=NEW.tenant_id AND lot_id=NEW.lot_id FOR UPDATE;
 IF NOT FOUND THEN RAISE EXCEPTION 'inventory origin missing' USING ERRCODE='23514'; END IF;
 IF NEW.kind='OPENING' AND EXISTS(SELECT 1 FROM grow_private.inventory_ledger_v2 WHERE tenant_id=NEW.tenant_id AND lot_id=NEW.lot_id AND kind='OPENING')
 THEN RAISE EXCEPTION 'duplicate opening' USING ERRCODE='23514'; END IF;
 IF l.kind<>'HARVEST' THEN RETURN NEW; END IF;
 SELECT * INTO h FROM grow_private.harvest_records WHERE tenant_id=l.tenant_id AND harvest_id=l.harvest_id;
 IF NEW.kind='OPENING' THEN
  IF NEW.quantity<>h.weight_grams OR NEW.reference_id<>h.harvest_id::text THEN RAISE EXCEPTION 'harvest opening mismatch' USING ERRCODE='23514'; END IF;
 ELSIF NEW.kind='ADJUST_IN' THEN
  SELECT quantity INTO debit FROM grow_private.inventory_ledger_v2 WHERE tenant_id=NEW.tenant_id AND lot_id=NEW.lot_id AND event_id::text=NEW.reference_id AND kind='ADJUST_OUT';
  SELECT coalesce(sum(quantity),0) INTO returned FROM grow_private.inventory_ledger_v2 WHERE tenant_id=NEW.tenant_id AND lot_id=NEW.lot_id AND kind='ADJUST_IN' AND reference_id=NEW.reference_id;
  IF debit IS NULL OR returned+NEW.quantity>debit OR l.balance+NEW.quantity>h.weight_grams THEN RAISE EXCEPTION 'unbacked harvest correction' USING ERRCODE='23514'; END IF;
 ELSIF NEW.kind NOT IN ('ISSUE','CONSUME','ADJUST_OUT') THEN
  RAISE EXCEPTION 'harvest origin cannot be mixed or replenished' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $fn$;
CREATE TRIGGER inventory_harvest_guard BEFORE INSERT ON grow_private.inventory_ledger_v2
 FOR EACH ROW EXECUTE FUNCTION grow_private.guard_harvest_stock();

-- Membership is re-read and locked inside the actual write transaction.
-- Same tenant lock as R05/R06 serializes competing scoped mutations.
CREATE FUNCTION grow_private.inventory_authorize(actor text,fid uuid,zid uuid,plant_writer boolean) RETURNS uuid
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid:=grow_private.current_tenant(); caller grow_private.memberships%ROWTYPE;
BEGIN
 IF tenant IS NULL OR actor IS NULL OR fid IS NULL OR zid IS NULL THEN RAISE EXCEPTION 'inventory denied' USING ERRCODE='42501'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(tenant::text,420505));
 SELECT * INTO caller FROM grow_private.memberships WHERE tenant_id=tenant AND subject_id=actor AND state='ACTIVE'
 AND (role IN ('OWNER','MANAGER') OR (plant_writer AND role='TECHNICIAN')) FOR SHARE;
 IF NOT FOUND OR (caller.facility_id IS NOT NULL AND caller.facility_id<>fid) OR (caller.zone_id IS NOT NULL AND caller.zone_id<>zid)
 THEN RAISE EXCEPTION 'inventory scope denied' USING ERRCODE='42501'; END IF;
 RETURN tenant;
END $fn$;
CREATE FUNCTION grow_private.record_harvest(actor text,hid uuid,fid uuid,zid uuid,pid uuid,weight double precision,occurred timestamptz,origin text,idem text)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid; lid uuid:=gen_random_uuid(); stamp timestamptz:=clock_timestamp();
BEGIN
 tenant:=grow_private.inventory_authorize(actor,fid,zid,true);
 IF occurred IS NULL OR occurred>stamp+interval '5 minutes' OR occurred<stamp-interval '2 years'
 OR weight IS NULL OR NOT(weight>0 AND weight<=1000000) THEN RAISE EXCEPTION 'invalid harvest measurement' USING ERRCODE='23514'; END IF;
 PERFORM 1 FROM grow_private.plants WHERE tenant_id=tenant AND plant_id=pid AND facility_id=fid AND zone_id=zid AND state='HARVESTED' FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'harvest plant unavailable' USING ERRCODE='42501'; END IF;
 INSERT INTO grow_private.dashboard_action_requests(tenant_id,subject_id,request_id) VALUES(tenant,actor,hid);
 INSERT INTO grow_private.harvest_records(tenant_id,harvest_id,facility_id,zone_id,plant_id,weight_grams,harvested_at,actor_subject,source,idempotency_key)
 VALUES(tenant,hid,fid,zid,pid,weight,occurred,actor,origin,idem);
 INSERT INTO grow_private.inventory_lots_v2(tenant_id,lot_id,facility_id,zone_id,kind,unit,label,harvest_id,created_by)
 VALUES(tenant,lid,fid,zid,'HARVEST','g','Harvest '||hid::text,hid,actor);
 INSERT INTO grow_private.inventory_ledger_v2(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,reference_id,occurred_at)
 VALUES(tenant,gen_random_uuid(),lid,fid,zid,'OPENING',weight,'Observed dry harvest',actor,'harvest-observation','open:'||lid::text,hid::text,occurred);
 RETURN true;
END $fn$;
CREATE FUNCTION grow_private.inventory_change(op text,actor text,rid uuid,lid uuid,fid uuid,zid uuid,entry_kind text,entry_unit text,entry_label text,
 amount double precision,why text,origin text,idem text,reference text,occurred timestamptz)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid; stamp timestamptz:=clock_timestamp();
BEGIN
 tenant:=grow_private.inventory_authorize(actor,fid,zid,false);
 IF amount IS NULL OR NOT(amount>=0 AND amount<=1000000) THEN RAISE EXCEPTION 'invalid quantity' USING ERRCODE='23514'; END IF;
 INSERT INTO grow_private.dashboard_action_requests(tenant_id,subject_id,request_id) VALUES(tenant,actor,rid);
 IF op='create' THEN
  IF entry_kind='HARVEST' OR lid<>rid THEN RAISE EXCEPTION 'harvest lots originate from observations only' USING ERRCODE='23514'; END IF;
  INSERT INTO grow_private.inventory_lots_v2(tenant_id,lot_id,facility_id,zone_id,kind,unit,label,created_by)
  VALUES(tenant,lid,fid,zid,entry_kind,entry_unit,entry_label,actor);
  IF amount>0 THEN
   INSERT INTO grow_private.inventory_ledger_v2(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,occurred_at)
   VALUES(tenant,gen_random_uuid(),lid,fid,zid,'OPENING',amount,'initial audited stock',actor,'creation','open:'||lid::text,stamp);
  END IF;
 ELSIF op='adjust' THEN
  IF entry_kind NOT IN ('RECEIVE','ADJUST_IN','ISSUE','CONSUME','ADJUST_OUT') OR amount<=0 OR occurred IS NULL
  OR occurred>stamp+interval '5 minutes' OR occurred<stamp-interval '2 years' THEN RAISE EXCEPTION 'invalid movement' USING ERRCODE='23514'; END IF;
  INSERT INTO grow_private.inventory_ledger_v2(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,reference_id,occurred_at)
  VALUES(tenant,rid,lid,fid,zid,entry_kind,amount,why,actor,origin,idem,reference,occurred);
 ELSE RAISE EXCEPTION 'unsupported inventory operation' USING ERRCODE='42501'; END IF;
 RETURN true;
END $fn$;
CREATE FUNCTION grow_private.inventory_transfer(actor text,rid uuid,source_lot uuid,source_facility uuid,source_zone uuid,
 destination_lot uuid,destination_facility uuid,destination_zone uuid,dest_event uuid,amount double precision,why text,origin text,source_key text,dest_key text,transfer_ref text,occurred timestamptz)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid; a grow_private.inventory_lots_v2%ROWTYPE; b grow_private.inventory_lots_v2%ROWTYPE; stamp timestamptz:=clock_timestamp();
BEGIN
 tenant:=grow_private.inventory_authorize(actor,source_facility,source_zone,false);
 PERFORM grow_private.inventory_authorize(actor,destination_facility,destination_zone,false);
 IF source_lot=destination_lot OR rid=dest_event OR transfer_ref IS NULL OR length(transfer_ref) NOT BETWEEN 1 AND 128 OR amount IS NULL OR NOT(amount>0 AND amount<=1000000) OR occurred IS NULL
 OR occurred>stamp+interval '5 minutes' OR occurred<stamp-interval '2 years' THEN RAISE EXCEPTION 'invalid transfer' USING ERRCODE='23514'; END IF;
 PERFORM 1 FROM grow_private.inventory_lots_v2 WHERE tenant_id=tenant AND lot_id IN (source_lot,destination_lot) ORDER BY lot_id FOR UPDATE;
 SELECT * INTO a FROM grow_private.inventory_lots_v2 WHERE tenant_id=tenant AND lot_id=source_lot AND facility_id=source_facility AND zone_id=source_zone;
 SELECT * INTO b FROM grow_private.inventory_lots_v2 WHERE tenant_id=tenant AND lot_id=destination_lot AND facility_id=destination_facility AND zone_id=destination_zone;
 IF a.lot_id IS NULL OR b.lot_id IS NULL OR a.kind<>b.kind OR a.unit<>b.unit OR a.kind='HARVEST' THEN RAISE EXCEPTION 'transfer provenance denied' USING ERRCODE='42501'; END IF;
 INSERT INTO grow_private.dashboard_action_requests(tenant_id,subject_id,request_id) VALUES(tenant,actor,rid);
 INSERT INTO grow_private.inventory_ledger_v2(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,reference_id,occurred_at)
 VALUES(tenant,rid,source_lot,source_facility,source_zone,'TRANSFER_OUT',amount,why,actor,origin,source_key,transfer_ref,occurred),
 (tenant,dest_event,destination_lot,destination_facility,destination_zone,'TRANSFER_IN',amount,why,actor,origin,dest_key,transfer_ref,occurred);
 RETURN true;
END $fn$;
CREATE FUNCTION grow_private.save_harvest_plan(actor text,rid uuid,pid uuid,fid uuid,zid uuid,start_time timestamptz,end_time timestamptz,origin text)
 RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $fn$
DECLARE tenant uuid; stamp timestamptz:=clock_timestamp();
BEGIN
 tenant:=grow_private.inventory_authorize(actor,fid,zid,true);
 IF start_time IS NULL OR end_time IS NULL OR start_time>=end_time OR end_time-start_time>interval '180 days'
 OR start_time<stamp-interval '366 days' OR end_time>stamp+interval '3 years' THEN RAISE EXCEPTION 'invalid harvest plan' USING ERRCODE='23514'; END IF;
 PERFORM 1 FROM grow_private.plants WHERE tenant_id=tenant AND plant_id=pid AND facility_id=fid AND zone_id=zid AND state IN ('SEED','CLONE','VEGETATIVE','FLOWERING') FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'plant unavailable for planning' USING ERRCODE='42501'; END IF;
 INSERT INTO grow_private.dashboard_action_requests(tenant_id,subject_id,request_id) VALUES(tenant,actor,rid);
 INSERT INTO grow_private.harvest_plans(tenant_id,facility_id,zone_id,plant_id,start_at,end_at,actor_subject,source)
 VALUES(tenant,fid,zid,pid,start_time,end_time,actor,origin)
 ON CONFLICT(tenant_id,plant_id) DO UPDATE SET start_at=EXCLUDED.start_at,end_at=EXCLUDED.end_at,actor_subject=EXCLUDED.actor_subject,source=EXCLUDED.source,updated_at=stamp;
 RETURN true;
END $fn$;
REVOKE ALL ON FUNCTION grow_private.save_harvest_plan(text,uuid,uuid,uuid,uuid,timestamptz,timestamptz,text) FROM PUBLIC;
REVOKE ALL ON FUNCTION grow_private.guard_inventory_origin(),grow_private.guard_harvest_stock(),grow_private.inventory_authorize(text,uuid,uuid,boolean),
 grow_private.record_harvest(text,uuid,uuid,uuid,uuid,double precision,timestamptz,text,text),
 grow_private.inventory_change(text,text,uuid,uuid,uuid,uuid,text,text,text,double precision,text,text,text,text,timestamptz),
 grow_private.inventory_transfer(text,uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,double precision,text,text,text,text,text,timestamptz) FROM PUBLIC;
ALTER TABLE grow_private.schema_attestation DROP CONSTRAINT schema_attestation_version_check;
DELETE FROM grow_private.schema_attestation WHERE version=18;
ALTER TABLE grow_private.schema_attestation ADD CONSTRAINT schema_attestation_version_check CHECK(version=19);
INSERT INTO grow_private.schema_attestation(version,fingerprint) VALUES(19,grow_private.schema_snapshot());
COMMIT;
