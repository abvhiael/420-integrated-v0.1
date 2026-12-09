-- One PostgreSQL statement uses one MVCC snapshot for identity, finality and provenance.
with boundary as (
  select pinned.block_number, pinned.block_hash, genesis.block_hash as genesis_hash
  from idx_checkpoints cp
  join idx_blocks genesis on genesis.chain_id = cp.chain_id and genesis.block_number = 0
  join idx_canonical_history genesis_history
    on genesis_history.chain_id = cp.chain_id and genesis_history.block_number = 0
    and genesis_history.block_hash = genesis.block_hash
  join idx_blocks pinned on pinned.chain_id = cp.chain_id and pinned.block_number = $3
  join idx_canonical_history pinned_history
    on pinned_history.chain_id = cp.chain_id and pinned_history.block_number = pinned.block_number
    and pinned_history.block_hash = pinned.block_hash
  join idx_canonical_history finalized
    on finalized.chain_id = cp.chain_id and finalized.block_number = cp.finalized_number
    and finalized.block_hash = cp.finalized_hash
  join idx_canonical_history head
    on head.chain_id = cp.chain_id and head.block_number = cp.block_number
    and head.block_hash = cp.block_hash
  where cp.chain_id = $1 and genesis.block_hash = $2 and pinned.block_hash = $4
    and cp.finalized_number between pinned.block_number and cp.block_number
),
approved as (
  select * from jsonb_to_recordset($6::jsonb) as version(
    game_id text, game_version_id text, game_registry text, wager_registry text,
    wager_router text, settlement_engine text
  )
),
canonical_logs as not materialized (
  select l.*, b.block_timestamp
  from idx_logs l
  join boundary on l.block_number <= boundary.block_number
  join idx_canonical_history h on (h.chain_id, h.block_number, h.block_hash) =
    (l.chain_id, l.block_number, l.block_hash)
  join idx_blocks b on (b.chain_id, b.block_number, b.block_hash) =
    (l.chain_id, l.block_number, l.block_hash)
  join idx_receipts r on (r.chain_id, r.tx_hash, r.block_number, r.block_hash, r.tx_index) =
    (l.chain_id, l.tx_hash, l.block_number, l.block_hash, l.tx_index)
  join idx_transactions t on (t.chain_id, t.tx_hash, t.block_number, t.block_hash, t.tx_index) =
    (l.chain_id, l.tx_hash, l.block_number, l.block_hash, l.tx_index)
  where l.chain_id = $1 and r.status = 1
),
wagers as (
  select a.*, v.game_id, v.game_version_id, v.settlement_engine,
    a.topics->>1 as wager_id, count(*) over (partition by a.topics->>1) as copies
  from canonical_logs a
  join approved v on a.address = v.wager_registry and a.topics->>3 = v.game_version_id
  where a.topics->>0 = $8 and a.topics->>2 = $5
    and a.topics->>1 ~ '^0x[0-9a-f]{64}$' and jsonb_array_length(a.topics) = 4
    and length(a.data) = 514 and a.data ~ '^0x[0-9a-f]+$'
    and exists (
      select 1 from canonical_logs g
      where g.address = v.game_registry and g.topics->>0 = $7
        and g.topics->>1 = v.game_id and g.topics->>2 = v.game_version_id
        and jsonb_array_length(g.topics) = 4 and g.data ~ '^0x[0-9a-f]{64}$'
        and (g.block_number, g.tx_index, g.log_index) < (a.block_number, a.tx_index, a.log_index)
    )
    and exists (
      select 1 from canonical_logs r
      where r.address = v.wager_router and r.topics->>0 = $9
        and r.topics->>1 = a.topics->>1 and r.topics->>2 = a.topics->>2
        and r.topics->>3 = v.game_version_id and r.tx_hash = a.tx_hash
        and r.block_hash = a.block_hash and r.log_index > a.log_index
        and jsonb_array_length(r.topics) = 4 and length(r.data) = 322 and r.data ~ '^0x[0-9a-f]+$'
        -- Both receipts must commit the same vault, stake and maximum payout.
        and substring(r.data from 3 for 64) = substring(a.data from 67 for 64)
        and substring(r.data from 67 for 128) = substring(a.data from 195 for 128)
    )
),
terminals as (
  select s.*, w.wager_id, w.game_id, w.game_version_id,
    count(*) over (partition by w.wager_id) as copies
  from wagers w
  join canonical_logs s on s.address = w.address and s.topics->>1 = w.wager_id
  where w.copies = 1 and s.topics->>0 = $10 and jsonb_array_length(s.topics) = 2
    and s.data ~ '^0x[0-9a-f]{192}$'
    and (s.block_number, s.tx_index, s.log_index) > (w.block_number, w.tx_index, w.log_index)
    and exists (
      select 1 from canonical_logs e
      where e.address = w.settlement_engine and e.topics->>0 = $11 and e.topics->>1 = w.wager_id
        and e.tx_hash = s.tx_hash and e.block_hash = s.block_hash and e.log_index > s.log_index
        and jsonb_array_length(e.topics) = 2 and e.data ~ '^0x[0-9a-f]{192}$'
        and left(e.data, 130) = left(s.data, 130)
    )
),
activity as (
  select wager_id, game_id, game_version_id, tx_hash, tx_index, log_index,
    block_number, block_hash, block_timestamp, address as emitter, 'accepted' as event
  from wagers where copies = 1
  union all
  select wager_id, game_id, game_version_id, tx_hash, tx_index, log_index,
    block_number, block_hash, block_timestamp, address, 'settled'
  from terminals where copies = 1
),
recent as (
  select *, block_timestamp::text as timestamp, block_number::text as height
  from activity order by block_number desc, tx_index desc, log_index desc limit 100
)
select boundary.block_number::text as finalized_number, boundary.block_hash as finalized_hash,
  boundary.genesis_hash, coalesce((
    select jsonb_agg(to_jsonb(recent) order by block_number desc, tx_index desc, log_index desc)
    from recent
  ), '[]'::jsonb) as items
from boundary;
