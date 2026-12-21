-- RM06: default deny. Synthetic qualification is explicitly owner-marked.
ALTER TABLE doobr_private.lifecycle_control ADD COLUMN compliance_mode text NOT NULL DEFAULT 'BLOCKED'
 CHECK(compliance_mode IN ('BLOCKED','SYNTHETIC','VERIFIED'));
CREATE TABLE doobr_private.compliance_publications (
 tenant_id uuid NOT NULL REFERENCES doobr_private.tenants(tenant_id),
 publication_scope text NOT NULL,
 sequence bigint NOT NULL CHECK(sequence>0),revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, actor_id uuid NOT NULL,
 receipt_digest text NOT NULL CHECK(receipt_digest ~ '^[0-9a-f]{64}$'),
 operation_id text NOT NULL CHECK(length(operation_id) BETWEEN 1 AND 128),
 expected_revision bigint NOT NULL CHECK(expected_revision>0),
 prior_state text NOT NULL, stage text NOT NULL, action text NOT NULL,
 entry text NOT NULL CHECK(entry IN ('API','ALTERNATE_ENDPOINT','OPERATOR')),
 context_digest text NOT NULL CHECK(context_digest ~ '^[0-9a-f]{64}$'),
 prior_receipt_digest text NOT NULL CHECK(prior_receipt_digest ~ '^[0-9a-f]{64}$'),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}$'),
 review_digest text NOT NULL CHECK(review_digest ~ '^[0-9a-f]{64}$'),
 publication_scope text NOT NULL, sequence bigint NOT NULL CHECK(sequence>0),
 revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}$'),
 facts_digest text NOT NULL CHECK(facts_digest ~ '^[0-9a-f]{64}$'),
 request_digest text NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 sale_halted boolean NOT NULL, mutates_order boolean NOT NULL,
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 1 AND 16384),
 signature bytea NOT NULL CHECK(octet_length(signature)=64),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 PRIMARY KEY(tenant_id,receipt_digest),
 UNIQUE(tenant_id,order_id,action,operation_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>issued_at AND expires_at<=issued_at+interval '15 seconds')
);
CREATE UNIQUE INDEX rm06_one_receipt_per_transition ON doobr_private.compliance_receipts(tenant_id,order_id,expected_revision) WHERE mutates_order;
ALTER TABLE doobr_private.compliance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_receipts
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm06_receipts_immutable BEFORE UPDATE OR DELETE ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
-- Serialize publication observations across orders. The server verifies actual
-- cryptographic signatures; SQL is a supporting consistency boundary under the
-- existing trusted-runtime database model, not a second signature verifier.
CREATE FUNCTION doobr_private.rm06_receipt_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id AND compliance_mode='VERIFIED')
  OR NEW.transaction_id<>txid_current() OR NEW.issued_at>clock_timestamp() OR NEW.expires_at<=clock_timestamp()
 THEN RAISE EXCEPTION 'unverified or expired compliance receipt'; END IF;
 INSERT INTO doobr_private.compliance_publications AS p(tenant_id,publication_scope,sequence,revocation_epoch,policy_digest,dependency_digest)
 VALUES(NEW.tenant_id,NEW.publication_scope,NEW.sequence,NEW.revocation_epoch,NEW.policy_digest,NEW.dependency_digest)
 ON CONFLICT(tenant_id,publication_scope) DO UPDATE
 SET sequence=EXCLUDED.sequence,revocation_epoch=EXCLUDED.revocation_epoch,
     policy_digest=EXCLUDED.policy_digest,dependency_digest=EXCLUDED.dependency_digest
 WHERE EXCLUDED.revocation_epoch>=p.revocation_epoch AND
 (EXCLUDED.sequence>p.sequence OR (EXCLUDED.sequence=p.sequence AND EXCLUDED.revocation_epoch=p.revocation_epoch
  AND EXCLUDED.policy_digest=p.policy_digest AND EXCLUDED.dependency_digest=p.dependency_digest));
 IF NOT FOUND THEN RAISE EXCEPTION 'conflicting or stale compliance publication'; END IF;
 RETURN NEW;
END $rm06$;
CREATE TRIGGER rm06_receipt_consistency BEFORE INSERT ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_receipt_consistency();
CREATE FUNCTION doobr_private.rm06_require_receipt(t uuid,o uuid,rev bigint,prior text,actions text[],mutation boolean,actor uuid DEFAULT NULL)
 RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(t);
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=t;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=t AND r.order_id=o
   AND r.expected_revision=rev AND r.prior_state=prior AND r.action=ANY(actions) AND r.mutates_order=mutation
   AND r.receipt_digest=current_setting('doobr.rm06_receipt',true) AND r.transaction_id=txid_current()
   AND r.issued_at<=clock_timestamp() AND r.expires_at>clock_timestamp()
   AND (actor IS NULL OR r.actor_id=actor))
 THEN RAISE EXCEPTION 'current scoped compliance receipt required'; END IF;
END $rm06$;
CREATE FUNCTION doobr_private.rm06_order_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE actions text[];
BEGIN
 IF NEW.state=OLD.state THEN RETURN NEW; END IF;
 actions:=CASE NEW.state WHEN 'ELIGIBILITY_PENDING' THEN ARRAY['ADMIT'] WHEN 'ELIGIBLE' THEN ARRAY['APPROVE_ELIGIBILITY']
  WHEN 'RETAILER_READY' THEN CASE OLD.state WHEN 'OFFERED' THEN ARRAY['DECLINE'] WHEN 'ASSIGNED' THEN ARRAY['RELEASE'] ELSE ARRAY['READY_PICKUP'] END
  WHEN 'OFFERED' THEN ARRAY['OFFER'] WHEN 'ASSIGNED' THEN ARRAY['ASSIGN'] WHEN 'PICKED_UP' THEN ARRAY['PICKUP']
  WHEN 'IN_TRANSIT' THEN ARRAY['START_TRANSIT'] WHEN 'HANDOFF_PENDING' THEN ARRAY['START_HANDOFF']
  WHEN 'DELIVERED' THEN ARRAY['DELIVER'] WHEN 'DELIVERY_FAILED' THEN ARRAY['FAIL_DELIVERY']
  WHEN 'RETURN_REQUIRED' THEN ARRAY['REQUIRE_RETURN'] WHEN 'RETURNED' THEN ARRAY['RETURN']
  WHEN 'RECONCILED' THEN ARRAY['RECONCILE'] WHEN 'CLOSED' THEN ARRAY['CLOSE'] WHEN 'DISPUTED' THEN ARRAY['DISPUTE']
  WHEN 'CANCELLED' THEN ARRAY['CANCEL'] WHEN 'EXPIRED' THEN ARRAY['EXPIRE'] ELSE ARRAY[]::text[] END;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,OLD.revision,OLD.state,actions,true);
 RETURN NEW;
END $rm06$;
-- Runs before the existing RM05 state trigger, including automatic cleanup.
CREATE TRIGGER a_rm06_order_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_order_gate();
CREATE FUNCTION doobr_private.rm06_tracking_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE s text; rev bigint; action text;
BEGIN
 -- Revoking location access is always a privacy-preserving local veto; this
 -- includes automatic cleanup performed by RM05. No fresh ALLOW is required
 -- to stop collecting data. Explicit revocation still checks identity.
 IF TG_TABLE_NAME='location_permissions' THEN
  IF NEW.state='REVOKED' THEN RETURN NEW; END IF;
  IF TG_OP='UPDATE' THEN RETURN NEW; END IF;
 END IF;
 action:=CASE WHEN TG_TABLE_NAME='location_samples' THEN 'WRITE_LOCATION' ELSE 'GRANT_LOCATION' END;
 SELECT state,revision INTO s,rev FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,rev,s,ARRAY[action],false,NEW.courier_id);
 RETURN NEW;
END $rm06$;
CREATE TRIGGER a_rm06_tracking_grant BEFORE INSERT ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE TRIGGER a_rm06_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE FUNCTION doobr_private.rm06_command_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)
),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, actor_id uuid NOT NULL,
 receipt_digest text NOT NULL CHECK(receipt_digest ~ '^[0-9a-f]{64}$'),
 operation_id text NOT NULL CHECK(length(operation_id) BETWEEN 1 AND 128),
 expected_revision bigint NOT NULL CHECK(expected_revision>0),
 prior_state text NOT NULL, stage text NOT NULL, action text NOT NULL,
 entry text NOT NULL CHECK(entry IN ('API','ALTERNATE_ENDPOINT','OPERATOR')),
 context_digest text NOT NULL CHECK(context_digest ~ '^[0-9a-f]{64}$'),
 prior_receipt_digest text NOT NULL CHECK(prior_receipt_digest ~ '^[0-9a-f]{64}$'),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}$'),
 review_digest text NOT NULL CHECK(review_digest ~ '^[0-9a-f]{64}$'),
 publication_scope text NOT NULL, sequence bigint NOT NULL CHECK(sequence>0),
 revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}$'),
 facts_digest text NOT NULL CHECK(facts_digest ~ '^[0-9a-f]{64}$'),
 request_digest text NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 sale_halted boolean NOT NULL, mutates_order boolean NOT NULL,
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 1 AND 16384),
 signature bytea NOT NULL CHECK(octet_length(signature)=64),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 PRIMARY KEY(tenant_id,receipt_digest),
 UNIQUE(tenant_id,order_id,action,operation_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>issued_at AND expires_at<=issued_at+interval '15 seconds')
);
CREATE UNIQUE INDEX rm06_one_receipt_per_transition ON doobr_private.compliance_receipts(tenant_id,order_id,expected_revision) WHERE mutates_order;
ALTER TABLE doobr_private.compliance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_receipts
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm06_receipts_immutable BEFORE UPDATE OR DELETE ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
-- Serialize publication observations across orders. The server verifies actual
-- cryptographic signatures; SQL is a supporting consistency boundary under the
-- existing trusted-runtime database model, not a second signature verifier.
CREATE FUNCTION doobr_private.rm06_receipt_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id AND compliance_mode='VERIFIED')
  OR NEW.transaction_id<>txid_current() OR NEW.issued_at>clock_timestamp() OR NEW.expires_at<=clock_timestamp()
 THEN RAISE EXCEPTION 'unverified or expired compliance receipt'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(NEW.tenant_id::text||':'||NEW.publication_scope,0));
 IF EXISTS(SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=NEW.tenant_id
  AND r.publication_scope=NEW.publication_scope AND
  (r.sequence>NEW.sequence OR r.revocation_epoch>NEW.revocation_epoch OR
  (r.sequence=NEW.sequence AND (r.policy_digest<>NEW.policy_digest OR r.dependency_digest<>NEW.dependency_digest
   OR r.revocation_epoch<>NEW.revocation_epoch)))) THEN RAISE EXCEPTION 'conflicting or stale compliance publication'; END IF;
 RETURN NEW;
END $rm06$;
CREATE TRIGGER rm06_receipt_consistency BEFORE INSERT ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_receipt_consistency();
CREATE FUNCTION doobr_private.rm06_require_receipt(t uuid,o uuid,rev bigint,prior text,actions text[],mutation boolean,actor uuid DEFAULT NULL)
 RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(t);
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=t;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=t AND r.order_id=o
   AND r.expected_revision=rev AND r.prior_state=prior AND r.action=ANY(actions) AND r.mutates_order=mutation
   AND r.receipt_digest=current_setting('doobr.rm06_receipt',true) AND r.transaction_id=txid_current()
   AND r.issued_at<=clock_timestamp() AND r.expires_at>clock_timestamp()
   AND (actor IS NULL OR r.actor_id=actor))
 THEN RAISE EXCEPTION 'current scoped compliance receipt required'; END IF;
END $rm06$;
CREATE FUNCTION doobr_private.rm06_order_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE actions text[];
BEGIN
 IF NEW.state=OLD.state THEN RETURN NEW; END IF;
 actions:=CASE NEW.state WHEN 'ELIGIBILITY_PENDING' THEN ARRAY['ADMIT'] WHEN 'ELIGIBLE' THEN ARRAY['APPROVE_ELIGIBILITY']
  WHEN 'RETAILER_READY' THEN CASE OLD.state WHEN 'OFFERED' THEN ARRAY['DECLINE'] WHEN 'ASSIGNED' THEN ARRAY['RELEASE'] ELSE ARRAY['READY_PICKUP'] END
  WHEN 'OFFERED' THEN ARRAY['OFFER'] WHEN 'ASSIGNED' THEN ARRAY['ASSIGN'] WHEN 'PICKED_UP' THEN ARRAY['PICKUP']
  WHEN 'IN_TRANSIT' THEN ARRAY['START_TRANSIT'] WHEN 'HANDOFF_PENDING' THEN ARRAY['START_HANDOFF']
  WHEN 'DELIVERED' THEN ARRAY['DELIVER'] WHEN 'DELIVERY_FAILED' THEN ARRAY['FAIL_DELIVERY']
  WHEN 'RETURN_REQUIRED' THEN ARRAY['REQUIRE_RETURN'] WHEN 'RETURNED' THEN ARRAY['RETURN']
  WHEN 'RECONCILED' THEN ARRAY['RECONCILE'] WHEN 'CLOSED' THEN ARRAY['CLOSE'] WHEN 'DISPUTED' THEN ARRAY['DISPUTE']
  WHEN 'CANCELLED' THEN ARRAY['CANCEL'] WHEN 'EXPIRED' THEN ARRAY['EXPIRE'] ELSE ARRAY[]::text[] END;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,OLD.revision,OLD.state,actions,true);
 RETURN NEW;
END $rm06$;
-- Runs before the existing RM05 state trigger, including automatic cleanup.
CREATE TRIGGER a_rm06_order_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_order_gate();
CREATE FUNCTION doobr_private.rm06_tracking_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE s text; rev bigint; action text;
BEGIN
 -- Revoking location access is always a privacy-preserving local veto; this
 -- includes automatic cleanup performed by RM05. No fresh ALLOW is required
 -- to stop collecting data. Explicit revocation still checks identity.
 IF TG_TABLE_NAME='location_permissions' AND NEW.state='REVOKED' THEN RETURN NEW; END IF;
 -- Sample insertion is the authorization point; its subsequent sequence update
 -- must not require a second independent grant.
 IF TG_TABLE_NAME='location_permissions' AND TG_OP='UPDATE' THEN RETURN NEW; END IF;
 action:=CASE WHEN TG_TABLE_NAME='location_samples' THEN 'WRITE_LOCATION' ELSE 'GRANT_LOCATION' END;
 SELECT state,revision INTO s,rev FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,rev,s,ARRAY[action],false,NEW.courier_id);
 RETURN NEW;
END $rm06$;
CREATE TRIGGER a_rm06_tracking_grant BEFORE INSERT ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE TRIGGER a_rm06_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
),
 PRIMARY KEY(tenant_id,publication_scope)
);
ALTER TABLE doobr_private.compliance_publications ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_publications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_publications
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TABLE doobr_private.compliance_receipts (
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, actor_id uuid NOT NULL,
 receipt_digest text NOT NULL CHECK(receipt_digest ~ '^[0-9a-f]{64}$'),
 operation_id text NOT NULL CHECK(length(operation_id) BETWEEN 1 AND 128),
 expected_revision bigint NOT NULL CHECK(expected_revision>0),
 prior_state text NOT NULL, stage text NOT NULL, action text NOT NULL,
 entry text NOT NULL CHECK(entry IN ('API','ALTERNATE_ENDPOINT','OPERATOR')),
 context_digest text NOT NULL CHECK(context_digest ~ '^[0-9a-f]{64}$'),
 prior_receipt_digest text NOT NULL CHECK(prior_receipt_digest ~ '^[0-9a-f]{64}$'),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}$'),
 review_digest text NOT NULL CHECK(review_digest ~ '^[0-9a-f]{64}$'),
 publication_scope text NOT NULL, sequence bigint NOT NULL CHECK(sequence>0),
 revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}$'),
 facts_digest text NOT NULL CHECK(facts_digest ~ '^[0-9a-f]{64}$'),
 request_digest text NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 sale_halted boolean NOT NULL, mutates_order boolean NOT NULL,
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 1 AND 16384),
 signature bytea NOT NULL CHECK(octet_length(signature)=64),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 PRIMARY KEY(tenant_id,receipt_digest),
 UNIQUE(tenant_id,order_id,action,operation_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>issued_at AND expires_at<=issued_at+interval '15 seconds')
);
CREATE UNIQUE INDEX rm06_one_receipt_per_transition ON doobr_private.compliance_receipts(tenant_id,order_id,expected_revision) WHERE mutates_order;
ALTER TABLE doobr_private.compliance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_receipts
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm06_receipts_immutable BEFORE UPDATE OR DELETE ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
-- Serialize publication observations across orders. The server verifies actual
-- cryptographic signatures; SQL is a supporting consistency boundary under the
-- existing trusted-runtime database model, not a second signature verifier.
CREATE FUNCTION doobr_private.rm06_receipt_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id AND compliance_mode='VERIFIED')
  OR NEW.transaction_id<>txid_current() OR NEW.issued_at>clock_timestamp() OR NEW.expires_at<=clock_timestamp()
 THEN RAISE EXCEPTION 'unverified or expired compliance receipt'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(NEW.tenant_id::text||':'||NEW.publication_scope,0));
 IF EXISTS(SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=NEW.tenant_id
  AND r.publication_scope=NEW.publication_scope AND
  (r.sequence>NEW.sequence OR r.revocation_epoch>NEW.revocation_epoch OR
  (r.sequence=NEW.sequence AND (r.policy_digest<>NEW.policy_digest OR r.dependency_digest<>NEW.dependency_digest
   OR r.revocation_epoch<>NEW.revocation_epoch)))) THEN RAISE EXCEPTION 'conflicting or stale compliance publication'; END IF;
 RETURN NEW;
END $rm06$;
CREATE TRIGGER rm06_receipt_consistency BEFORE INSERT ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_receipt_consistency();
CREATE FUNCTION doobr_private.rm06_require_receipt(t uuid,o uuid,rev bigint,prior text,actions text[],mutation boolean,actor uuid DEFAULT NULL)
 RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(t);
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=t;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=t AND r.order_id=o
   AND r.expected_revision=rev AND r.prior_state=prior AND r.action=ANY(actions) AND r.mutates_order=mutation
   AND r.receipt_digest=current_setting('doobr.rm06_receipt',true) AND r.transaction_id=txid_current()
   AND r.issued_at<=clock_timestamp() AND r.expires_at>clock_timestamp()
   AND (actor IS NULL OR r.actor_id=actor))
 THEN RAISE EXCEPTION 'current scoped compliance receipt required'; END IF;
END $rm06$;
CREATE FUNCTION doobr_private.rm06_order_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE actions text[];
BEGIN
 IF NEW.state=OLD.state THEN RETURN NEW; END IF;
 actions:=CASE NEW.state WHEN 'ELIGIBILITY_PENDING' THEN ARRAY['ADMIT'] WHEN 'ELIGIBLE' THEN ARRAY['APPROVE_ELIGIBILITY']
  WHEN 'RETAILER_READY' THEN CASE OLD.state WHEN 'OFFERED' THEN ARRAY['DECLINE'] WHEN 'ASSIGNED' THEN ARRAY['RELEASE'] ELSE ARRAY['READY_PICKUP'] END
  WHEN 'OFFERED' THEN ARRAY['OFFER'] WHEN 'ASSIGNED' THEN ARRAY['ASSIGN'] WHEN 'PICKED_UP' THEN ARRAY['PICKUP']
  WHEN 'IN_TRANSIT' THEN ARRAY['START_TRANSIT'] WHEN 'HANDOFF_PENDING' THEN ARRAY['START_HANDOFF']
  WHEN 'DELIVERED' THEN ARRAY['DELIVER'] WHEN 'DELIVERY_FAILED' THEN ARRAY['FAIL_DELIVERY']
  WHEN 'RETURN_REQUIRED' THEN ARRAY['REQUIRE_RETURN'] WHEN 'RETURNED' THEN ARRAY['RETURN']
  WHEN 'RECONCILED' THEN ARRAY['RECONCILE'] WHEN 'CLOSED' THEN ARRAY['CLOSE'] WHEN 'DISPUTED' THEN ARRAY['DISPUTE']
  WHEN 'CANCELLED' THEN ARRAY['CANCEL'] WHEN 'EXPIRED' THEN ARRAY['EXPIRE'] ELSE ARRAY[]::text[] END;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,OLD.revision,OLD.state,actions,true);
 RETURN NEW;
END $rm06$;
-- Runs before the existing RM05 state trigger, including automatic cleanup.
CREATE TRIGGER a_rm06_order_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_order_gate();
CREATE FUNCTION doobr_private.rm06_tracking_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE s text; rev bigint; action text;
BEGIN
 -- Revoking location access is always a privacy-preserving local veto; this
 -- includes automatic cleanup performed by RM05. No fresh ALLOW is required
 -- to stop collecting data. Explicit revocation still checks identity.
 IF TG_TABLE_NAME='location_permissions' AND NEW.state='REVOKED' THEN RETURN NEW; END IF;
 -- Sample insertion is the authorization point; its subsequent sequence update
 -- must not require a second independent grant.
 IF TG_TABLE_NAME='location_permissions' AND TG_OP='UPDATE' THEN RETURN NEW; END IF;
 action:=CASE WHEN TG_TABLE_NAME='location_samples' THEN 'WRITE_LOCATION' ELSE 'GRANT_LOCATION' END;
 SELECT state,revision INTO s,rev FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,rev,s,ARRAY[action],false,NEW.courier_id);
 RETURN NEW;
END $rm06$;
CREATE TRIGGER a_rm06_tracking_grant BEFORE INSERT ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE TRIGGER a_rm06_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;

  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)
),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, actor_id uuid NOT NULL,
 receipt_digest text NOT NULL CHECK(receipt_digest ~ '^[0-9a-f]{64}$'),
 operation_id text NOT NULL CHECK(length(operation_id) BETWEEN 1 AND 128),
 expected_revision bigint NOT NULL CHECK(expected_revision>0),
 prior_state text NOT NULL, stage text NOT NULL, action text NOT NULL,
 entry text NOT NULL CHECK(entry IN ('API','ALTERNATE_ENDPOINT','OPERATOR')),
 context_digest text NOT NULL CHECK(context_digest ~ '^[0-9a-f]{64}$'),
 prior_receipt_digest text NOT NULL CHECK(prior_receipt_digest ~ '^[0-9a-f]{64}$'),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}$'),
 review_digest text NOT NULL CHECK(review_digest ~ '^[0-9a-f]{64}$'),
 publication_scope text NOT NULL, sequence bigint NOT NULL CHECK(sequence>0),
 revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}$'),
 facts_digest text NOT NULL CHECK(facts_digest ~ '^[0-9a-f]{64}$'),
 request_digest text NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 sale_halted boolean NOT NULL, mutates_order boolean NOT NULL,
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 1 AND 16384),
 signature bytea NOT NULL CHECK(octet_length(signature)=64),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 PRIMARY KEY(tenant_id,receipt_digest),
 UNIQUE(tenant_id,order_id,action,operation_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>issued_at AND expires_at<=issued_at+interval '15 seconds')
);
CREATE UNIQUE INDEX rm06_one_receipt_per_transition ON doobr_private.compliance_receipts(tenant_id,order_id,expected_revision) WHERE mutates_order;
ALTER TABLE doobr_private.compliance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_receipts
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm06_receipts_immutable BEFORE UPDATE OR DELETE ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
-- Serialize publication observations across orders. The server verifies actual
-- cryptographic signatures; SQL is a supporting consistency boundary under the
-- existing trusted-runtime database model, not a second signature verifier.
CREATE FUNCTION doobr_private.rm06_receipt_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id AND compliance_mode='VERIFIED')
  OR NEW.transaction_id<>txid_current() OR NEW.issued_at>clock_timestamp() OR NEW.expires_at<=clock_timestamp()
 THEN RAISE EXCEPTION 'unverified or expired compliance receipt'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(NEW.tenant_id::text||':'||NEW.publication_scope,0));
 IF EXISTS(SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=NEW.tenant_id
  AND r.publication_scope=NEW.publication_scope AND
  (r.sequence>NEW.sequence OR r.revocation_epoch>NEW.revocation_epoch OR
  (r.sequence=NEW.sequence AND (r.policy_digest<>NEW.policy_digest OR r.dependency_digest<>NEW.dependency_digest
   OR r.revocation_epoch<>NEW.revocation_epoch)))) THEN RAISE EXCEPTION 'conflicting or stale compliance publication'; END IF;
 RETURN NEW;
END $rm06$;
CREATE TRIGGER rm06_receipt_consistency BEFORE INSERT ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_receipt_consistency();
CREATE FUNCTION doobr_private.rm06_require_receipt(t uuid,o uuid,rev bigint,prior text,actions text[],mutation boolean,actor uuid DEFAULT NULL)
 RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(t);
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=t;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=t AND r.order_id=o
   AND r.expected_revision=rev AND r.prior_state=prior AND r.action=ANY(actions) AND r.mutates_order=mutation
   AND r.receipt_digest=current_setting('doobr.rm06_receipt',true) AND r.transaction_id=txid_current()
   AND r.issued_at<=clock_timestamp() AND r.expires_at>clock_timestamp()
   AND (actor IS NULL OR r.actor_id=actor))
 THEN RAISE EXCEPTION 'current scoped compliance receipt required'; END IF;
END $rm06$;
CREATE FUNCTION doobr_private.rm06_order_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE actions text[];
BEGIN
 IF NEW.state=OLD.state THEN RETURN NEW; END IF;
 actions:=CASE NEW.state WHEN 'ELIGIBILITY_PENDING' THEN ARRAY['ADMIT'] WHEN 'ELIGIBLE' THEN ARRAY['APPROVE_ELIGIBILITY']
  WHEN 'RETAILER_READY' THEN CASE OLD.state WHEN 'OFFERED' THEN ARRAY['DECLINE'] WHEN 'ASSIGNED' THEN ARRAY['RELEASE'] ELSE ARRAY['READY_PICKUP'] END
  WHEN 'OFFERED' THEN ARRAY['OFFER'] WHEN 'ASSIGNED' THEN ARRAY['ASSIGN'] WHEN 'PICKED_UP' THEN ARRAY['PICKUP']
  WHEN 'IN_TRANSIT' THEN ARRAY['START_TRANSIT'] WHEN 'HANDOFF_PENDING' THEN ARRAY['START_HANDOFF']
  WHEN 'DELIVERED' THEN ARRAY['DELIVER'] WHEN 'DELIVERY_FAILED' THEN ARRAY['FAIL_DELIVERY']
  WHEN 'RETURN_REQUIRED' THEN ARRAY['REQUIRE_RETURN'] WHEN 'RETURNED' THEN ARRAY['RETURN']
  WHEN 'RECONCILED' THEN ARRAY['RECONCILE'] WHEN 'CLOSED' THEN ARRAY['CLOSE'] WHEN 'DISPUTED' THEN ARRAY['DISPUTE']
  WHEN 'CANCELLED' THEN ARRAY['CANCEL'] WHEN 'EXPIRED' THEN ARRAY['EXPIRE'] ELSE ARRAY[]::text[] END;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,OLD.revision,OLD.state,actions,true);
 RETURN NEW;
END $rm06$;
-- Runs before the existing RM05 state trigger, including automatic cleanup.
CREATE TRIGGER a_rm06_order_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_order_gate();
CREATE FUNCTION doobr_private.rm06_tracking_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE s text; rev bigint; action text;
BEGIN
 -- Revoking location access is always a privacy-preserving local veto; this
 -- includes automatic cleanup performed by RM05. No fresh ALLOW is required
 -- to stop collecting data. Explicit revocation still checks identity.
 IF TG_TABLE_NAME='location_permissions' AND NEW.state='REVOKED' THEN RETURN NEW; END IF;
 -- Sample insertion is the authorization point; its subsequent sequence update
 -- must not require a second independent grant.
 IF TG_TABLE_NAME='location_permissions' AND TG_OP='UPDATE' THEN RETURN NEW; END IF;
 action:=CASE WHEN TG_TABLE_NAME='location_samples' THEN 'WRITE_LOCATION' ELSE 'GRANT_LOCATION' END;
 SELECT state,revision INTO s,rev FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,rev,s,ARRAY[action],false,NEW.courier_id);
 RETURN NEW;
END $rm06$;
CREATE TRIGGER a_rm06_tracking_grant BEFORE INSERT ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE TRIGGER a_rm06_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
),
 PRIMARY KEY(tenant_id,publication_scope)
);
ALTER TABLE doobr_private.compliance_publications ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_publications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_publications
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TABLE doobr_private.compliance_receipts (
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, actor_id uuid NOT NULL,
 receipt_digest text NOT NULL CHECK(receipt_digest ~ '^[0-9a-f]{64}$'),
 operation_id text NOT NULL CHECK(length(operation_id) BETWEEN 1 AND 128),
 expected_revision bigint NOT NULL CHECK(expected_revision>0),
 prior_state text NOT NULL, stage text NOT NULL, action text NOT NULL,
 entry text NOT NULL CHECK(entry IN ('API','ALTERNATE_ENDPOINT','OPERATOR')),
 context_digest text NOT NULL CHECK(context_digest ~ '^[0-9a-f]{64}$'),
 prior_receipt_digest text NOT NULL CHECK(prior_receipt_digest ~ '^[0-9a-f]{64}$'),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}$'),
 review_digest text NOT NULL CHECK(review_digest ~ '^[0-9a-f]{64}$'),
 publication_scope text NOT NULL, sequence bigint NOT NULL CHECK(sequence>0),
 revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}$'),
 facts_digest text NOT NULL CHECK(facts_digest ~ '^[0-9a-f]{64}$'),
 request_digest text NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 sale_halted boolean NOT NULL, mutates_order boolean NOT NULL,
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 1 AND 16384),
 signature bytea NOT NULL CHECK(octet_length(signature)=64),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 PRIMARY KEY(tenant_id,receipt_digest),
 UNIQUE(tenant_id,order_id,action,operation_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>issued_at AND expires_at<=issued_at+interval '15 seconds')
);
CREATE UNIQUE INDEX rm06_one_receipt_per_transition ON doobr_private.compliance_receipts(tenant_id,order_id,expected_revision) WHERE mutates_order;
ALTER TABLE doobr_private.compliance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_receipts
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm06_receipts_immutable BEFORE UPDATE OR DELETE ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
-- Serialize publication observations across orders. The server verifies actual
-- cryptographic signatures; SQL is a supporting consistency boundary under the
-- existing trusted-runtime database model, not a second signature verifier.
CREATE FUNCTION doobr_private.rm06_receipt_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id AND compliance_mode='VERIFIED')
  OR NEW.transaction_id<>txid_current() OR NEW.issued_at>clock_timestamp() OR NEW.expires_at<=clock_timestamp()
 THEN RAISE EXCEPTION 'unverified or expired compliance receipt'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(NEW.tenant_id::text||':'||NEW.publication_scope,0));
 IF EXISTS(SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=NEW.tenant_id
  AND r.publication_scope=NEW.publication_scope AND
  (r.sequence>NEW.sequence OR r.revocation_epoch>NEW.revocation_epoch OR
  (r.sequence=NEW.sequence AND (r.policy_digest<>NEW.policy_digest OR r.dependency_digest<>NEW.dependency_digest
   OR r.revocation_epoch<>NEW.revocation_epoch)))) THEN RAISE EXCEPTION 'conflicting or stale compliance publication'; END IF;
 RETURN NEW;
END $rm06$;
CREATE TRIGGER rm06_receipt_consistency BEFORE INSERT ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_receipt_consistency();
CREATE FUNCTION doobr_private.rm06_require_receipt(t uuid,o uuid,rev bigint,prior text,actions text[],mutation boolean,actor uuid DEFAULT NULL)
 RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(t);
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=t;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=t AND r.order_id=o
   AND r.expected_revision=rev AND r.prior_state=prior AND r.action=ANY(actions) AND r.mutates_order=mutation
   AND r.receipt_digest=current_setting('doobr.rm06_receipt',true) AND r.transaction_id=txid_current()
   AND r.issued_at<=clock_timestamp() AND r.expires_at>clock_timestamp()
   AND (actor IS NULL OR r.actor_id=actor))
 THEN RAISE EXCEPTION 'current scoped compliance receipt required'; END IF;
END $rm06$;
CREATE FUNCTION doobr_private.rm06_order_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE actions text[];
BEGIN
 IF NEW.state=OLD.state THEN RETURN NEW; END IF;
 actions:=CASE NEW.state WHEN 'ELIGIBILITY_PENDING' THEN ARRAY['ADMIT'] WHEN 'ELIGIBLE' THEN ARRAY['APPROVE_ELIGIBILITY']
  WHEN 'RETAILER_READY' THEN CASE OLD.state WHEN 'OFFERED' THEN ARRAY['DECLINE'] WHEN 'ASSIGNED' THEN ARRAY['RELEASE'] ELSE ARRAY['READY_PICKUP'] END
  WHEN 'OFFERED' THEN ARRAY['OFFER'] WHEN 'ASSIGNED' THEN ARRAY['ASSIGN'] WHEN 'PICKED_UP' THEN ARRAY['PICKUP']
  WHEN 'IN_TRANSIT' THEN ARRAY['START_TRANSIT'] WHEN 'HANDOFF_PENDING' THEN ARRAY['START_HANDOFF']
  WHEN 'DELIVERED' THEN ARRAY['DELIVER'] WHEN 'DELIVERY_FAILED' THEN ARRAY['FAIL_DELIVERY']
  WHEN 'RETURN_REQUIRED' THEN ARRAY['REQUIRE_RETURN'] WHEN 'RETURNED' THEN ARRAY['RETURN']
  WHEN 'RECONCILED' THEN ARRAY['RECONCILE'] WHEN 'CLOSED' THEN ARRAY['CLOSE'] WHEN 'DISPUTED' THEN ARRAY['DISPUTE']
  WHEN 'CANCELLED' THEN ARRAY['CANCEL'] WHEN 'EXPIRED' THEN ARRAY['EXPIRE'] ELSE ARRAY[]::text[] END;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,OLD.revision,OLD.state,actions,true);
 RETURN NEW;
END $rm06$;
-- Runs before the existing RM05 state trigger, including automatic cleanup.
CREATE TRIGGER a_rm06_order_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_order_gate();
CREATE FUNCTION doobr_private.rm06_tracking_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE s text; rev bigint; action text;
BEGIN
 -- Revoking location access is always a privacy-preserving local veto; this
 -- includes automatic cleanup performed by RM05. No fresh ALLOW is required
 -- to stop collecting data. Explicit revocation still checks identity.
 IF TG_TABLE_NAME='location_permissions' AND NEW.state='REVOKED' THEN RETURN NEW; END IF;
 -- Sample insertion is the authorization point; its subsequent sequence update
 -- must not require a second independent grant.
 IF TG_TABLE_NAME='location_permissions' AND TG_OP='UPDATE' THEN RETURN NEW; END IF;
 action:=CASE WHEN TG_TABLE_NAME='location_samples' THEN 'WRITE_LOCATION' ELSE 'GRANT_LOCATION' END;
 SELECT state,revision INTO s,rev FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,rev,s,ARRAY[action],false,NEW.courier_id);
 RETURN NEW;
END $rm06$;
CREATE TRIGGER a_rm06_tracking_grant BEFORE INSERT ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE TRIGGER a_rm06_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
 THEN RETURN NEW; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=NEW.tenant_id AND r.order_id=NEW.order_id
  AND r.actor_id=NEW.actor_id AND r.expected_revision=NEW.expected_revision AND r.action=NEW.action
  AND r.operation_id=NEW.command_id::text AND r.mutates_order AND r.transaction_id=txid_current())
 THEN RAISE EXCEPTION 'command/Compliance receipt mismatch'; END IF;
 RETURN NEW;
END $rm06$;
CREATE CONSTRAINT TRIGGER rm06_command_receipt AFTER INSERT ON doobr_private.order_commands
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_command_gate();
CREATE FUNCTION doobr_private.rm06_committed_receipt() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 IF NEW.mutates_order AND NOT EXISTS(
  SELECT 1 FROM doobr_private.lifecycle_history h WHERE h.tenant_id=NEW.tenant_id AND h.order_id=NEW.order_id
   AND h.revision=NEW.expected_revision+1 AND h.prior_state=NEW.prior_state)
 THEN RAISE EXCEPTION 'orphan Compliance transition receipt'; END IF;
 RETURN NEW;
END $rm06$;
CREATE CONSTRAINT TRIGGER rm06_committed_receipt AFTER INSERT ON doobr_private.compliance_receipts
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_committed_receipt();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, actor_id uuid NOT NULL,
 receipt_digest text NOT NULL CHECK(receipt_digest ~ '^[0-9a-f]{64}$'),
 operation_id text NOT NULL CHECK(length(operation_id) BETWEEN 1 AND 128),
 expected_revision bigint NOT NULL CHECK(expected_revision>0),
 prior_state text NOT NULL, stage text NOT NULL, action text NOT NULL,
 entry text NOT NULL CHECK(entry IN ('API','ALTERNATE_ENDPOINT','OPERATOR')),
 context_digest text NOT NULL CHECK(context_digest ~ '^[0-9a-f]{64}$'),
 prior_receipt_digest text NOT NULL CHECK(prior_receipt_digest ~ '^[0-9a-f]{64}$'),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}$'),
 review_digest text NOT NULL CHECK(review_digest ~ '^[0-9a-f]{64}$'),
 publication_scope text NOT NULL, sequence bigint NOT NULL CHECK(sequence>0),
 revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}$'),
 facts_digest text NOT NULL CHECK(facts_digest ~ '^[0-9a-f]{64}$'),
 request_digest text NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 sale_halted boolean NOT NULL, mutates_order boolean NOT NULL,
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 1 AND 16384),
 signature bytea NOT NULL CHECK(octet_length(signature)=64),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 PRIMARY KEY(tenant_id,receipt_digest),
 UNIQUE(tenant_id,order_id,action,operation_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>issued_at AND expires_at<=issued_at+interval '15 seconds')
);
CREATE UNIQUE INDEX rm06_one_receipt_per_transition ON doobr_private.compliance_receipts(tenant_id,order_id,expected_revision) WHERE mutates_order;
ALTER TABLE doobr_private.compliance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_receipts
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm06_receipts_immutable BEFORE UPDATE OR DELETE ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
-- Serialize publication observations across orders. The server verifies actual
-- cryptographic signatures; SQL is a supporting consistency boundary under the
-- existing trusted-runtime database model, not a second signature verifier.
CREATE FUNCTION doobr_private.rm06_receipt_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id AND compliance_mode='VERIFIED')
  OR NEW.transaction_id<>txid_current() OR NEW.issued_at>clock_timestamp() OR NEW.expires_at<=clock_timestamp()
 THEN RAISE EXCEPTION 'unverified or expired compliance receipt'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(NEW.tenant_id::text||':'||NEW.publication_scope,0));
 IF EXISTS(SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=NEW.tenant_id
  AND r.publication_scope=NEW.publication_scope AND
  (r.sequence>NEW.sequence OR r.revocation_epoch>NEW.revocation_epoch OR
  (r.sequence=NEW.sequence AND (r.policy_digest<>NEW.policy_digest OR r.dependency_digest<>NEW.dependency_digest
   OR r.revocation_epoch<>NEW.revocation_epoch)))) THEN RAISE EXCEPTION 'conflicting or stale compliance publication'; END IF;
 RETURN NEW;
END $rm06$;
CREATE TRIGGER rm06_receipt_consistency BEFORE INSERT ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_receipt_consistency();
CREATE FUNCTION doobr_private.rm06_require_receipt(t uuid,o uuid,rev bigint,prior text,actions text[],mutation boolean,actor uuid DEFAULT NULL)
 RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(t);
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=t;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=t AND r.order_id=o
   AND r.expected_revision=rev AND r.prior_state=prior AND r.action=ANY(actions) AND r.mutates_order=mutation
   AND r.receipt_digest=current_setting('doobr.rm06_receipt',true) AND r.transaction_id=txid_current()
   AND r.issued_at<=clock_timestamp() AND r.expires_at>clock_timestamp()
   AND (actor IS NULL OR r.actor_id=actor))
 THEN RAISE EXCEPTION 'current scoped compliance receipt required'; END IF;
END $rm06$;
CREATE FUNCTION doobr_private.rm06_order_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE actions text[];
BEGIN
 IF NEW.state=OLD.state THEN RETURN NEW; END IF;
 actions:=CASE NEW.state WHEN 'ELIGIBILITY_PENDING' THEN ARRAY['ADMIT'] WHEN 'ELIGIBLE' THEN ARRAY['APPROVE_ELIGIBILITY']
  WHEN 'RETAILER_READY' THEN CASE OLD.state WHEN 'OFFERED' THEN ARRAY['DECLINE'] WHEN 'ASSIGNED' THEN ARRAY['RELEASE'] ELSE ARRAY['READY_PICKUP'] END
  WHEN 'OFFERED' THEN ARRAY['OFFER'] WHEN 'ASSIGNED' THEN ARRAY['ASSIGN'] WHEN 'PICKED_UP' THEN ARRAY['PICKUP']
  WHEN 'IN_TRANSIT' THEN ARRAY['START_TRANSIT'] WHEN 'HANDOFF_PENDING' THEN ARRAY['START_HANDOFF']
  WHEN 'DELIVERED' THEN ARRAY['DELIVER'] WHEN 'DELIVERY_FAILED' THEN ARRAY['FAIL_DELIVERY']
  WHEN 'RETURN_REQUIRED' THEN ARRAY['REQUIRE_RETURN'] WHEN 'RETURNED' THEN ARRAY['RETURN']
  WHEN 'RECONCILED' THEN ARRAY['RECONCILE'] WHEN 'CLOSED' THEN ARRAY['CLOSE'] WHEN 'DISPUTED' THEN ARRAY['DISPUTE']
  WHEN 'CANCELLED' THEN ARRAY['CANCEL'] WHEN 'EXPIRED' THEN ARRAY['EXPIRE'] ELSE ARRAY[]::text[] END;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,OLD.revision,OLD.state,actions,true);
 RETURN NEW;
END $rm06$;
-- Runs before the existing RM05 state trigger, including automatic cleanup.
CREATE TRIGGER a_rm06_order_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_order_gate();
CREATE FUNCTION doobr_private.rm06_tracking_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE s text; rev bigint; action text;
BEGIN
 -- Revoking location access is always a privacy-preserving local veto; this
 -- includes automatic cleanup performed by RM05. No fresh ALLOW is required
 -- to stop collecting data. Explicit revocation still checks identity.
 IF TG_TABLE_NAME='location_permissions' AND NEW.state='REVOKED' THEN RETURN NEW; END IF;
 -- Sample insertion is the authorization point; its subsequent sequence update
 -- must not require a second independent grant.
 IF TG_TABLE_NAME='location_permissions' AND TG_OP='UPDATE' THEN RETURN NEW; END IF;
 action:=CASE WHEN TG_TABLE_NAME='location_samples' THEN 'WRITE_LOCATION' ELSE 'GRANT_LOCATION' END;
 SELECT state,revision INTO s,rev FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,rev,s,ARRAY[action],false,NEW.courier_id);
 RETURN NEW;
END $rm06$;
CREATE TRIGGER a_rm06_tracking_grant BEFORE INSERT ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE TRIGGER a_rm06_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
),
 PRIMARY KEY(tenant_id,publication_scope)
);
ALTER TABLE doobr_private.compliance_publications ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_publications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_publications
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TABLE doobr_private.compliance_receipts (
 tenant_id uuid NOT NULL, order_id uuid NOT NULL, actor_id uuid NOT NULL,
 receipt_digest text NOT NULL CHECK(receipt_digest ~ '^[0-9a-f]{64}$'),
 operation_id text NOT NULL CHECK(length(operation_id) BETWEEN 1 AND 128),
 expected_revision bigint NOT NULL CHECK(expected_revision>0),
 prior_state text NOT NULL, stage text NOT NULL, action text NOT NULL,
 entry text NOT NULL CHECK(entry IN ('API','ALTERNATE_ENDPOINT','OPERATOR')),
 context_digest text NOT NULL CHECK(context_digest ~ '^[0-9a-f]{64}$'),
 prior_receipt_digest text NOT NULL CHECK(prior_receipt_digest ~ '^[0-9a-f]{64}$'),
 policy_digest text NOT NULL CHECK(policy_digest ~ '^[0-9a-f]{64}$'),
 review_digest text NOT NULL CHECK(review_digest ~ '^[0-9a-f]{64}$'),
 publication_scope text NOT NULL, sequence bigint NOT NULL CHECK(sequence>0),
 revocation_epoch bigint NOT NULL CHECK(revocation_epoch>0),
 dependency_digest text NOT NULL CHECK(dependency_digest ~ '^[0-9a-f]{64}$'),
 facts_digest text NOT NULL CHECK(facts_digest ~ '^[0-9a-f]{64}$'),
 request_digest text NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 sale_halted boolean NOT NULL, mutates_order boolean NOT NULL,
 payload bytea NOT NULL CHECK(octet_length(payload) BETWEEN 1 AND 16384),
 signature bytea NOT NULL CHECK(octet_length(signature)=64),
 transaction_id bigint NOT NULL DEFAULT txid_current(),
 PRIMARY KEY(tenant_id,receipt_digest),
 UNIQUE(tenant_id,order_id,action,operation_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id),
 FOREIGN KEY(tenant_id,actor_id) REFERENCES doobr_private.actors(tenant_id,actor_id),
 CHECK(expires_at>issued_at AND expires_at<=issued_at+interval '15 seconds')
);
CREATE UNIQUE INDEX rm06_one_receipt_per_transition ON doobr_private.compliance_receipts(tenant_id,order_id,expected_revision) WHERE mutates_order;
ALTER TABLE doobr_private.compliance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE doobr_private.compliance_receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON doobr_private.compliance_receipts
 USING (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid)
 WITH CHECK (tenant_id=nullif(current_setting('doobr.tenant_id',true),'')::uuid);
CREATE TRIGGER rm06_receipts_immutable BEFORE UPDATE OR DELETE ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.block_audit_modification();
-- Serialize publication observations across orders. The server verifies actual
-- cryptographic signatures; SQL is a supporting consistency boundary under the
-- existing trusted-runtime database model, not a second signature verifier.
CREATE FUNCTION doobr_private.rm06_receipt_consistency() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(NEW.tenant_id);
 IF NOT EXISTS(SELECT 1 FROM doobr_private.lifecycle_control WHERE tenant_id=NEW.tenant_id AND compliance_mode='VERIFIED')
  OR NEW.transaction_id<>txid_current() OR NEW.issued_at>clock_timestamp() OR NEW.expires_at<=clock_timestamp()
 THEN RAISE EXCEPTION 'unverified or expired compliance receipt'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended(NEW.tenant_id::text||':'||NEW.publication_scope,0));
 IF EXISTS(SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=NEW.tenant_id
  AND r.publication_scope=NEW.publication_scope AND
  (r.sequence>NEW.sequence OR r.revocation_epoch>NEW.revocation_epoch OR
  (r.sequence=NEW.sequence AND (r.policy_digest<>NEW.policy_digest OR r.dependency_digest<>NEW.dependency_digest
   OR r.revocation_epoch<>NEW.revocation_epoch)))) THEN RAISE EXCEPTION 'conflicting or stale compliance publication'; END IF;
 RETURN NEW;
END $rm06$;
CREATE TRIGGER rm06_receipt_consistency BEFORE INSERT ON doobr_private.compliance_receipts
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_receipt_consistency();
CREATE FUNCTION doobr_private.rm06_require_receipt(t uuid,o uuid,rev bigint,prior text,actions text[],mutation boolean,actor uuid DEFAULT NULL)
 RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE mode text;
BEGIN
 PERFORM doobr_private.assert_lifecycle_control(t);
 SELECT compliance_mode INTO mode FROM doobr_private.lifecycle_control WHERE tenant_id=t;
 IF mode='SYNTHETIC' AND current_database() ~ '^doobr_(rm[0-9]+|r02_[0-9]+)$'
  AND session_user ~ '^doobr_(ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)$' THEN RETURN; END IF;
 IF mode IS DISTINCT FROM 'VERIFIED' OR NOT EXISTS(
  SELECT 1 FROM doobr_private.compliance_receipts r WHERE r.tenant_id=t AND r.order_id=o
   AND r.expected_revision=rev AND r.prior_state=prior AND r.action=ANY(actions) AND r.mutates_order=mutation
   AND r.receipt_digest=current_setting('doobr.rm06_receipt',true) AND r.transaction_id=txid_current()
   AND r.issued_at<=clock_timestamp() AND r.expires_at>clock_timestamp()
   AND (actor IS NULL OR r.actor_id=actor))
 THEN RAISE EXCEPTION 'current scoped compliance receipt required'; END IF;
END $rm06$;
CREATE FUNCTION doobr_private.rm06_order_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE actions text[];
BEGIN
 IF NEW.state=OLD.state THEN RETURN NEW; END IF;
 actions:=CASE NEW.state WHEN 'ELIGIBILITY_PENDING' THEN ARRAY['ADMIT'] WHEN 'ELIGIBLE' THEN ARRAY['APPROVE_ELIGIBILITY']
  WHEN 'RETAILER_READY' THEN CASE OLD.state WHEN 'OFFERED' THEN ARRAY['DECLINE'] WHEN 'ASSIGNED' THEN ARRAY['RELEASE'] ELSE ARRAY['READY_PICKUP'] END
  WHEN 'OFFERED' THEN ARRAY['OFFER'] WHEN 'ASSIGNED' THEN ARRAY['ASSIGN'] WHEN 'PICKED_UP' THEN ARRAY['PICKUP']
  WHEN 'IN_TRANSIT' THEN ARRAY['START_TRANSIT'] WHEN 'HANDOFF_PENDING' THEN ARRAY['START_HANDOFF']
  WHEN 'DELIVERED' THEN ARRAY['DELIVER'] WHEN 'DELIVERY_FAILED' THEN ARRAY['FAIL_DELIVERY']
  WHEN 'RETURN_REQUIRED' THEN ARRAY['REQUIRE_RETURN'] WHEN 'RETURNED' THEN ARRAY['RETURN']
  WHEN 'RECONCILED' THEN ARRAY['RECONCILE'] WHEN 'CLOSED' THEN ARRAY['CLOSE'] WHEN 'DISPUTED' THEN ARRAY['DISPUTE']
  WHEN 'CANCELLED' THEN ARRAY['CANCEL'] WHEN 'EXPIRED' THEN ARRAY['EXPIRE'] ELSE ARRAY[]::text[] END;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,OLD.revision,OLD.state,actions,true);
 RETURN NEW;
END $rm06$;
-- Runs before the existing RM05 state trigger, including automatic cleanup.
CREATE TRIGGER a_rm06_order_gate BEFORE UPDATE OF state ON doobr_private.delivery_orders
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_order_gate();
CREATE FUNCTION doobr_private.rm06_tracking_gate() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,doobr_private AS $rm06$
DECLARE s text; rev bigint; action text;
BEGIN
 -- Revoking location access is always a privacy-preserving local veto; this
 -- includes automatic cleanup performed by RM05. No fresh ALLOW is required
 -- to stop collecting data. Explicit revocation still checks identity.
 IF TG_TABLE_NAME='location_permissions' AND NEW.state='REVOKED' THEN RETURN NEW; END IF;
 -- Sample insertion is the authorization point; its subsequent sequence update
 -- must not require a second independent grant.
 IF TG_TABLE_NAME='location_permissions' AND TG_OP='UPDATE' THEN RETURN NEW; END IF;
 action:=CASE WHEN TG_TABLE_NAME='location_samples' THEN 'WRITE_LOCATION' ELSE 'GRANT_LOCATION' END;
 SELECT state,revision INTO s,rev FROM doobr_private.delivery_orders WHERE tenant_id=NEW.tenant_id AND order_id=NEW.order_id;
 PERFORM doobr_private.rm06_require_receipt(NEW.tenant_id,NEW.order_id,rev,s,ARRAY[action],false,NEW.courier_id);
 RETURN NEW;
END $rm06$;
CREATE TRIGGER a_rm06_tracking_grant BEFORE INSERT ON doobr_private.location_permissions
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
CREATE TRIGGER a_rm06_tracking_sample BEFORE INSERT ON doobr_private.location_samples
 FOR EACH ROW EXECUTE FUNCTION doobr_private.rm06_tracking_gate();
REVOKE EXECUTE ON ALL FUNCTIONS IN SCHEMA doobr_private FROM PUBLIC;
