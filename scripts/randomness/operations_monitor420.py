"""Read-only operational alarms from a pinned finalized Indexer snapshot."""
import re
from pathlib import Path

from chain_authorization420 import AuthenticatedRPC


SNAPSHOT = """
select c.finalized_number, c.finalized_hash, b.block_timestamp
from idx_checkpoints c
join idx_blocks b on b.chain_id = c.chain_id
    and b.block_number = c.finalized_number and b.block_hash = c.finalized_hash
join idx_canonical_history h on h.chain_id = c.chain_id
    and h.block_number = b.block_number and h.block_hash = b.block_hash
join idx_canonical_history anchor on anchor.chain_id = c.chain_id
    and anchor.block_number = %(deployment_block)s and anchor.block_hash = %(deployment_hash)s
where c.chain_id = %(chain_id)s
"""

COUNTS = """
with events as (
    select e.event_name, e.fields, b.block_timestamp
    from idx_protocol_events e
    join idx_blocks b using (chain_id, block_number, block_hash)
    join idx_canonical_history h using (chain_id, block_number, block_hash)
    where e.chain_id = %(chain_id)s and e.protocol = '420Randomness'
      and e.contract_address = %(router)s
      and e.block_number between %(deployment_block)s and %(height)s
      and e.event_name in ('RandomnessRequestCreated', 'PersistentRandomnessRequested',
                           'RandomnessResolved', 'RandomnessRequestVoided')
), state as (
    select fields->>'requestId' as request_id,
           count(*) filter (where event_name = 'RandomnessRequestCreated') as requests,
           max((fields->>'deadline')::numeric) filter (where event_name = 'RandomnessRequestCreated') as deadline,
           min(block_timestamp) filter (where event_name = 'RandomnessRequestCreated') as created,
           count(*) filter (where event_name = 'PersistentRandomnessRequested') as persistent,
           count(*) filter (where event_name in ('RandomnessResolved','RandomnessRequestVoided')) as terminal,
           bool_or(event_name = 'RandomnessRequestVoided') as voided
    from events group by fields->>'requestId'
)
select
    count(*) filter (where terminal = 0 and persistent = 0 and deadline < %(timestamp)s) as overdue,
    count(*) filter (where terminal = 0 and persistent = 1) as persistent_pending,
    coalesce(max(%(timestamp)s - created) filter (where terminal = 0 and persistent = 1), 0) as oldest_pending_seconds,
    count(*) filter (where request_id is null or requests <> 1 or deadline is null
                            or persistent > 1 or terminal > 1 or persistent = 1 and voided) as invalid_lifecycles,
    (select count(*) from idx_transactions t
        join idx_receipts r using (chain_id, tx_hash, block_number, block_hash, tx_index)
        join idx_blocks b using (chain_id, block_number, block_hash)
        join idx_canonical_history h using (chain_id, block_number, block_hash)
        where t.chain_id = %(chain_id)s and t.to_address = %(router)s
          and t.block_number between %(deployment_block)s and %(height)s
          and b.block_timestamp >= %(timestamp)s - %(failure_window_seconds)s
          and left(t.input, 10) = '0x60fe2236' and r.status = 0) as reverted_fulfillments
from state
"""


def _hash(value, size):
    if not isinstance(value, str) or not re.fullmatch(rf"0x[0-9a-f]{{{size * 2}}}", value):
        raise ValueError("invalid monitor identity")
    if int(value, 16) == 0:
        raise ValueError("zero monitor identity")
    return value


def _positive(config, key):
    value = config[key]
    if type(value) is not int or value <= 0:
        raise ValueError("invalid monitor setting")
    return value


def configuration(config):
    settings = {
        "chain_id": _positive(config, "chainId"),
        "genesis_hash": _hash(config["genesisHash"], 32),
        "router": _hash(config["router"], 20),
        "deployment_block": _positive(config, "deploymentBlock"),
        "deployment_hash": _hash(config["deploymentBlockHash"], 32),
        "failure_window_seconds": _positive(config, "failureWindowSeconds"),
        "max_age": _positive(config, "maxSnapshotAgeSeconds"),
        "max_backlog": _positive(config, "persistentBacklogLimit"),
        "max_pending_age": _positive(config, "persistentAgeLimitSeconds"),
    }
    return settings


def inspect(cursor, rpc, settings, now):
    """Caller supplies a read-only, repeatable-read transaction."""
    cursor.execute(SNAPSHOT, settings)
    indexed = cursor.fetchone()
    if indexed is None:
        raise ValueError("canonical Indexer snapshot unavailable")
    height, snapshot_hash, timestamp = indexed
    height, timestamp = int(height), int(timestamp)
    if height < settings["deployment_block"] or not 0 <= now - timestamp <= settings["max_age"]:
        raise ValueError("canonical Indexer snapshot stale")
    if int(rpc("eth_chainId", []), 16) != settings["chain_id"]:
        raise ValueError("monitor chain mismatch")
    for number, expected in ((0, settings["genesis_hash"]), (settings["deployment_block"], settings["deployment_hash"]),
                             (height, snapshot_hash)):
        block = rpc("eth_getBlockByNumber", [hex(number), False])
        if block is None or block["hash"] != _hash(expected, 32) or int(block["number"], 16) != number:
            raise ValueError("monitor block identity mismatch")
        if number == height and int(block["timestamp"], 16) != timestamp:
            raise ValueError("monitor block time mismatch")
    finalized = rpc("eth_getBlockByNumber", ["finalized", False])
    if finalized is None or int(finalized["number"], 16) < height:
        raise ValueError("monitor snapshot not finalized by RPC")
    if int(finalized["number"], 16) == height and finalized["hash"] != snapshot_hash:
        raise ValueError("monitor finalized block hash mismatch")
    cursor.execute(COUNTS, dict(settings, height=height, timestamp=timestamp))
    counts = cursor.fetchone()
    if counts is None:
        raise ValueError("monitor counters unavailable")
    return dict(zip(("overdue", "persistentPending", "oldestPendingSeconds",
                     "invalidLifecycles", "revertedFulfillments"), map(int, counts), strict=True))


def alarms(counts, settings):
    conditions = (
        ("overdue_request", counts["overdue"] > 0),
        ("persistent_backlog", counts["persistentPending"] >= settings["max_backlog"]),
        ("persistent_request_age", counts["oldestPendingSeconds"] >= settings["max_pending_age"]),
        ("invalid_indexed_lifecycle", counts["invalidLifecycles"] > 0),
        ("fulfillment_reverted", counts["revertedFulfillments"] > 0),
    )
    return [name for name, active in conditions if active]


def watch(config, secrets: Path, now):
    import psycopg

    settings = configuration(config)
    rpc = AuthenticatedRPC(config["rpcUrl"], (secrets / "random420-monitor-rpc-token").read_text().strip())
    dsn = (secrets / "random420-monitor-indexer-dsn").read_text().strip()
    with psycopg.connect(dsn, connect_timeout=5) as connection:
        with connection.cursor() as cursor:
            cursor.execute("set transaction isolation level repeatable read read only")
            cursor.execute("set local statement_timeout = '5s'")
            counts = inspect(cursor, rpc, settings, now)
    return counts, alarms(counts, settings)
