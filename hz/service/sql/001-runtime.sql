-- Explicit operator migration; application startup never creates or resets tables.
CREATE TABLE IF NOT EXISTS hz_runtime_schema (
  singleton boolean PRIMARY KEY CHECK (singleton),
  version integer NOT NULL CHECK (version = 1)
);
INSERT INTO hz_runtime_schema(singleton,version) VALUES(true,1) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS hz_runtime_state (
  namespace text PRIMARY KEY CHECK (namespace ~ '^[0-9a-f]{64}$'),
  revision bigint NOT NULL CHECK (revision >= 0),
  payload bytea NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS hz_runtime_receipt (
  namespace text NOT NULL REFERENCES hz_runtime_state(namespace),
  request_key text NOT NULL CHECK (request_key ~ '^[0-9a-f]{64}$'),
  material_digest text NOT NULL CHECK (material_digest ~ '^[0-9a-f]{64}$'),
  resource_scope text NOT NULL CHECK (resource_scope ~ '^[0-9a-f]{64}$'),
  state text NOT NULL CHECK (state IN ('DONE','IN_DOUBT')),
  owner uuid,
  response bytea,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (namespace,request_key),
  CHECK ((state='DONE' AND response IS NOT NULL AND owner IS NULL) OR
         (state='IN_DOUBT' AND owner IS NOT NULL AND response IS NULL))
);
CREATE UNIQUE INDEX IF NOT EXISTS hz_runtime_one_uncertain_effect
  ON hz_runtime_receipt(namespace,resource_scope) WHERE state='IN_DOUBT';

-- Encrypted recovery context for uncertain external effects. Existing receipts are retained.
CREATE TABLE IF NOT EXISTS hz_runtime_effect (
 namespace text NOT NULL,
 request_key text NOT NULL,
 context bytea NOT NULL,
 PRIMARY KEY(namespace,request_key),
 FOREIGN KEY(namespace,request_key) REFERENCES hz_runtime_receipt(namespace,request_key)
);
