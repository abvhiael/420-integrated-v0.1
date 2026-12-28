BEGIN;
-- A rebuildable projection, never payout authority.
CREATE TABLE IF NOT EXISTS streaming_settlements (
  settlement_id TEXT PRIMARY KEY,
  playback_epoch BIGINT NOT NULL UNIQUE CHECK (playback_epoch > 0),
  playback_root TEXT NOT NULL,
  revenue_root TEXT NOT NULL UNIQUE,
  total_play_count NUMERIC(78,0) NOT NULL CHECK (total_play_count > 0),
  total_qualified_ms NUMERIC(78,0) NOT NULL CHECK (total_qualified_ms > 0),
  gross_revenue NUMERIC(78,0) NOT NULL CHECK (gross_revenue > 0),
  state TEXT NOT NULL CHECK (state IN ('COMMITTED','FINALIZED')),
  committed_block BIGINT NOT NULL,
  finalized_block BIGINT,
  allocation_root TEXT,
  recording_count INTEGER,
  allocated_revenue NUMERIC(78,0),
  routed_revenue NUMERIC(78,0) NOT NULL DEFAULT 0 CHECK (routed_revenue >= 0 AND routed_revenue <= gross_revenue),
  selected_attempt TEXT,
  CHECK ((state='COMMITTED' AND finalized_block IS NULL) OR (state='FINALIZED' AND finalized_block IS NOT NULL)),
  CHECK (
    (allocation_root IS NULL AND recording_count IS NULL AND allocated_revenue IS NULL)
    OR
    (allocation_root IS NOT NULL AND recording_count > 0 AND allocated_revenue = gross_revenue)
  )
);

CREATE TABLE IF NOT EXISTS streaming_recording_allocations (
  settlement_id TEXT NOT NULL REFERENCES streaming_settlements(settlement_id) ON DELETE CASCADE,
  recording_id NUMERIC(78,0) NOT NULL CHECK (recording_id > 0),
  play_count NUMERIC(78,0) NOT NULL CHECK (play_count > 0),
  qualified_ms NUMERIC(78,0) NOT NULL CHECK (qualified_ms > 0),
  revenue NUMERIC(78,0) NOT NULL CHECK (revenue >= 0),
  routed BOOLEAN NOT NULL DEFAULT FALSE,
  route_settlement_id TEXT UNIQUE,
  routed_block BIGINT,
  PRIMARY KEY (settlement_id, recording_id),
  CHECK (
    (routed = FALSE AND route_settlement_id IS NULL AND routed_block IS NULL)
    OR
    (routed = TRUE AND route_settlement_id IS NOT NULL AND routed_block IS NOT NULL)
  )
);

CREATE TABLE IF NOT EXISTS streaming_allocation_attempts (
  settlement_id TEXT NOT NULL REFERENCES streaming_settlements(settlement_id) ON DELETE CASCADE,
  attempt_id TEXT NOT NULL,
  abandoned BOOLEAN NOT NULL DEFAULT FALSE,
  PRIMARY KEY(settlement_id, attempt_id)
);

CREATE TABLE IF NOT EXISTS streaming_allocation_proposals (
  settlement_id TEXT NOT NULL,
  attempt_id TEXT NOT NULL,
  recording_id NUMERIC(78,0) NOT NULL CHECK(recording_id > 0),
  play_count NUMERIC(78,0) NOT NULL CHECK(play_count > 0),
  qualified_ms NUMERIC(78,0) NOT NULL CHECK(qualified_ms > 0),
  revenue NUMERIC(78,0) NOT NULL CHECK(revenue >= 0),
  PRIMARY KEY(settlement_id, attempt_id, recording_id),
  FOREIGN KEY(settlement_id, attempt_id) REFERENCES streaming_allocation_attempts(settlement_id, attempt_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS streaming_allocations_recording_idx ON streaming_recording_allocations(recording_id, settlement_id);
COMMIT;
