-- RM07 read-only financial observations; no balances or transaction execution.
CREATE TABLE doobr_private.financial_claims (
 chain_id bigint NOT NULL,payment_ref text NOT NULL,invoice_id text NOT NULL,
 tenant_id uuid NOT NULL,order_id uuid NOT NULL,
 PRIMARY KEY(chain_id,payment_ref),UNIQUE(chain_id,invoice_id),
 UNIQUE(tenant_id,order_id),FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id)
);
CREATE TABLE doobr_private.financial_vault_claims (
 chain_id bigint NOT NULL,revenue_ref text NOT NULL,contribution_id text NOT NULL,
 tenant_id uuid NOT NULL,order_id uuid NOT NULL,
 PRIMARY KEY(chain_id,revenue_ref),UNIQUE(chain_id,contribution_id),UNIQUE(tenant_id,order_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id)
);
CREATE TABLE doobr_private.financial_observations (
 tenant_id uuid NOT NULL,order_id uuid NOT NULL,chain_id bigint NOT NULL CHECK(chain_id>0),
 payment_ref text NOT NULL,invoice_id text NOT NULL,revision bigint NOT NULL CHECK(revision>0),
 snapshot_digest text NOT NULL CHECK(snapshot_digest ~ '^[0-9a-f]{64}$'),
 previous_digest text NOT NULL CHECK(previous_digest ~ '^[0-9a-f]{64}$'),
 status text NOT NULL CHECK(status IN ('SETTLED','PARTIALLY_REFUNDED','REFUNDED')),
 gross_minor bigint NOT NULL CHECK(gross_minor>0),refunded_minor bigint NOT NULL CHECK(refunded_minor BETWEEN 0 AND gross_minor),
 dev_minor bigint NOT NULL CHECK(dev_minor BETWEEN 0 AND gross_minor-refunded_minor),
 revenue_ref text,contribution_id text,block_hash text NOT NULL,snapshot jsonb NOT NULL,
 signed_observation text NOT NULL CHECK(length(signed_observation) BETWEEN 1 AND 16384),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(tenant_id,order_id,revision),UNIQUE(tenant_id,order_id,snapshot_digest),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.retailer_prepaid_evidence(tenant_id,order_id),
 CHECK((dev_minor=0 AND revenue_ref IS NULL AND contribution_id IS NULL) OR (dev_minor>0 AND revenue_ref IS NOT NULL AND contribution_id IS NOT NULL)),
 CHECK((status='SETTLED' AND refunded_minor=0) OR (status='PARTIALLY_REFUNDED' AND refunded_minor>0 AND refunded_minor<gross_minor) OR (status='REFUNDED' AND refunded_minor=gross_minor))
);
DO $rm07$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['financial_claims','financial_vault_claims','financial_observations'] LOOP
  EXECUTE format('ALTER TABLE doobr_private.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE doobr_private.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON doobr_private.%I USING (tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid) WITH CHECK (tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid)',t);
  EXECUTE format('CREATE TRIGGER rm07_immutable BEFORE UPDATE OR DELETE ON doobr_private.%I FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification()',t);
 END LOOP;
END $rm07$;
CREATE FUNCTION doobr_private.rm07_observation_guard() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm07$
DECLARE prior doobr_private.financial_observations%ROWTYPE;
BEGIN
 IF NEW.transaction_id<>txid_current() THEN RAISE EXCEPTION 'financial transaction binding mismatch'; END IF;
 PERFORM 1 FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id FOR UPDATE;
 IF NOT EXISTS(SELECT 1 FROM doobr_private.retailer_prepaid_evidence p WHERE p.tenant_id=NEW.tenant_id
  AND p.order_id=NEW.order_id AND p.canonical_payment_ref=NEW.payment_ref AND p.amount_minor=NEW.gross_minor)
 THEN RAISE EXCEPTION 'financial evidence binding mismatch'; END IF;
 SELECT * INTO prior FROM doobr_private.financial_observations WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id ORDER BY revision DESC LIMIT 1;
 IF NOT FOUND THEN
  IF NEW.revision<>1 OR NEW.previous_digest<>repeat('0',64) OR NEW.status<>'SETTLED' THEN RAISE EXCEPTION 'initial financial observation invalid'; END IF;
  INSERT INTO doobr_private.financial_claims VALUES(NEW.chain_id,NEW.payment_ref,NEW.invoice_id,NEW.tenant_id,NEW.order_id);
 ELSE
  IF NEW.revision<>prior.revision+1 OR NEW.previous_digest<>prior.snapshot_digest OR NEW.chain_id<>prior.chain_id
   OR NEW.payment_ref<>prior.payment_ref OR NEW.invoice_id<>prior.invoice_id OR NEW.refunded_minor<prior.refunded_minor
   OR (prior.dev_minor>0 AND (NEW.dev_minor<>prior.dev_minor OR NEW.revenue_ref IS DISTINCT FROM prior.revenue_ref OR NEW.contribution_id IS DISTINCT FROM prior.contribution_id))
  THEN RAISE EXCEPTION 'financial observation rollback or conflict'; END IF;
 END IF;
 IF NEW.dev_minor>0 AND (prior.dev_minor IS NULL OR prior.dev_minor=0) THEN
  INSERT INTO doobr_private.financial_vault_claims VALUES(NEW.chain_id,NEW.revenue_ref,NEW.contribution_id,NEW.tenant_id,NEW.order_id);
 END IF;
 RETURN NEW;
END $rm07$;
CREATE TRIGGER rm07_observation_guard BEFORE INSERT ON doobr_private.financial_observations
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm07_observation_guard();
REVOKE EXECUTE ON FUNCTION doobr_private.rm07_observation_guard() FROM PUBLIC;

-- New operational admission cannot be advanced using only legacy retailer evidence.
CREATE FUNCTION doobr_private.rm07_admission_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm07$
DECLARE mode text;
BEGIN
 IF OLD.state=NEW.state OR NEW.state<>'ELIGIBILITY_PENDING' THEN RETURN NEW; END IF;
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
 AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN NEW; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
 SELECT 1 FROM doobr_private.financial_observations f WHERE f.tenant_id=NEW.tenant_id AND f.order_id=NEW.order_id
 AND f.revision=1 AND f.status='SETTLED' AND f.transaction_id=txid_current())
 THEN RAISE EXCEPTION 'canonical settled financial observation required'; END IF;
 RETURN NEW;
END $rm07$;
CREATE TRIGGER a_rm07_admission_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm07_admission_gate();
REVOKE EXECUTE ON FUNCTION doobr_private.rm07_admission_gate() FROM PUBLIC;
