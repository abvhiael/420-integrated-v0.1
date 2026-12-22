-- RM10 append-only canonical case linkage and independent decision receipts.
DO $$
DECLARE n text;
BEGIN
 SELECT conname INTO STRICT n FROM pg_constraint WHERE conrelid='doobr_private.console_cases'::regclass
 AND contype='c' AND pg_get_constraintdef(oid) LIKE '%APPROVED%EXECUTED%approver_id%';
 EXECUTE format('ALTER TABLE doobr_private.console_cases DROP CONSTRAINT %I',n);
END $$;
ALTER TABLE doobr_private.console_cases ADD CONSTRAINT rm10_reviewer_state
 CHECK ((state IN ('APPROVED','EXECUTED') AND approver_id IS NOT NULL AND approver_subject IS NOT NULL)
 OR (state IN ('PENDING','REJECTED') AND approver_id IS NULL AND approver_subject IS NULL)
 OR (state='EXPIRED' AND ((approver_id IS NULL)=(approver_subject IS NULL))));
ALTER TABLE doobr_private.console_case_events ADD CONSTRAINT rm10_event_actor_scope UNIQUE(tenant_id,event_id,case_id,actor_id);
CREATE TABLE doobr_private.case_authority_receipts(
 tenant_id uuid NOT NULL, case_id uuid NOT NULL, event_id uuid NOT NULL,
 operation text NOT NULL CHECK(operation IN ('REVIEW','EXECUTED')),
 issuer text NOT NULL, proof_id text NOT NULL, proof_digest text NOT NULL CHECK(proof_digest ~ '^[a-f0-9]{64}$'),
 actor_id uuid NOT NULL, binding_digest text NOT NULL CHECK(binding_digest ~ '^[a-f0-9]{64}$'),
 recorded_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_id,case_id,operation), UNIQUE(issuer,proof_id),
 FOREIGN KEY(tenant_id,case_id) REFERENCES doobr_private.console_cases(tenant_id,case_id),
 FOREIGN KEY(tenant_id,event_id,case_id,actor_id) REFERENCES doobr_private.console_case_events(tenant_id,event_id,case_id,actor_id) DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE doobr_private.arbitration_links(
 tenant_id uuid NOT NULL, local_case_id uuid NOT NULL, order_id uuid NOT NULL,
 chain_id bigint NOT NULL CHECK(chain_id>0), case_ref text NOT NULL CHECK(case_ref ~ '^0x[a-f0-9]{64}$'),
 binding jsonb NOT NULL, created_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_id,local_case_id), UNIQUE(chain_id,case_ref),
 FOREIGN KEY(tenant_id,local_case_id) REFERENCES doobr_private.console_cases(tenant_id,case_id),
 FOREIGN KEY(tenant_id,order_id) REFERENCES doobr_private.delivery_orders(tenant_id,order_id)
);
CREATE TABLE doobr_private.arbitration_observations(
 tenant_id uuid NOT NULL, local_case_id uuid NOT NULL, block_height bigint NOT NULL CHECK(block_height>0),
 block_hash text NOT NULL CHECK(block_hash ~ '^0x[a-f0-9]{64}$'),
 observation jsonb NOT NULL, issuer text NOT NULL, proof_id text NOT NULL,
 proof_digest text NOT NULL CHECK(proof_digest ~ '^[a-f0-9]{64}$'), observed_at timestamptz NOT NULL,
 PRIMARY KEY(tenant_id,local_case_id,block_height), UNIQUE(issuer,proof_id),
 FOREIGN KEY(tenant_id,local_case_id) REFERENCES doobr_private.arbitration_links(tenant_id,local_case_id)
);
DO $$
DECLARE t text;
BEGIN
 FOREACH t IN ARRAY ARRAY['case_authority_receipts','arbitration_links','arbitration_observations'] LOOP
  EXECUTE format('ALTER TABLE doobr_private.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE doobr_private.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY tenant_isolation ON doobr_private.%I USING(tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid) WITH CHECK(tenant_id=nullif(current_setting(''doobr.tenant_id'',true),'''')::uuid)',t);
 END LOOP;
END $$;
