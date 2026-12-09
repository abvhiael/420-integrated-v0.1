import json
import os
from pathlib import Path
import unittest
from unittest.mock import Mock

from chain_authorization420 import AuthenticatedRPC, FulfillmentRejection
from healthcheck420 import assess
from operational_custody420 import ProofRequest
from operations_monitor420 import alarms, configuration, inspect
from threshold_collector420 import prepare_fulfillment


class OperationsRehearsal(unittest.TestCase):
    def setUp(self):
        self.genesis = "0x" + "11" * 32
        self.anchor = "0x" + "22" * 32
        self.head = "0x" + "33" * 32
        self.router = "0x" + "44" * 20
        self.settings = configuration(dict(chainId=31337, genesisHash=self.genesis, router=self.router,
                                           deploymentBlock=1, deploymentBlockHash=self.anchor,
                                           failureWindowSeconds=300, maxSnapshotAgeSeconds=100,
                                           persistentBacklogLimit=2, persistentAgeLimitSeconds=60))
        self.blocks = {
            "0x0": dict(number="0x0", hash=self.genesis),
            "0x1": dict(number="0x1", hash=self.anchor),
            "0x2": dict(number="0x2", hash=self.head, timestamp=hex(100)),
            "finalized": dict(number="0x2", hash=self.head),
        }
        self.cursor = Mock()
        self.cursor.fetchone.side_effect = [(2, self.head, 100), (1, 2, 60, 0, 1)]

    def rpc(self, method, params):
        return hex(31337) if method == "eth_chainId" else self.blocks[params[0]]

    def test_overdue_backlog_and_receipt_alarms(self):
        counts = inspect(self.cursor, self.rpc, self.settings, 150)
        self.assertEqual(alarms(counts, self.settings),
                         ["overdue_request", "persistent_backlog", "persistent_request_age",
                          "fulfillment_reverted"])
        self.assertEqual(self.cursor.execute.call_args.args[1]["height"], 2)

    def test_stale_snapshot_does_not_publish_counters(self):
        with self.assertRaisesRegex(ValueError, "stale"):
            inspect(self.cursor, self.rpc, self.settings, 201)
        self.cursor.execute.assert_called_once()

    def test_unfinalized_snapshot_does_not_publish_counters(self):
        self.blocks["finalized"]["number"] = "0x1"
        with self.assertRaisesRegex(ValueError, "not finalized"):
            inspect(self.cursor, self.rpc, self.settings, 150)
        self.cursor.execute.assert_called_once()

    def test_conflicting_finalized_hash_does_not_publish_counters(self):
        self.blocks["finalized"]["hash"] = self.anchor
        with self.assertRaisesRegex(ValueError, "finalized block hash mismatch"):
            inspect(self.cursor, self.rpc, self.settings, 150)
        self.cursor.execute.assert_called_once()

    def test_forked_snapshot_does_not_publish_counters(self):
        self.blocks["0x2"]["hash"] = self.anchor
        with self.assertRaisesRegex(ValueError, "identity mismatch"):
            inspect(self.cursor, self.rpc, self.settings, 150)
        self.cursor.execute.assert_called_once()

    def test_provider_and_witness_outage(self):
        errors = assess({"WITNESS": None, **{f"MEMBER_{i}": None for i in range(1, 4)}}, True)
        self.assertEqual(len(errors), 4)

    def test_fulfillment_rejections_page_without_rpc_details(self):
        request = ProofRequest(b"a" * 32, b"b" * 32, b"c" * 32)
        rpc = AuthenticatedRPC("https://rpc.example.invalid", "private-token")
        for selector, signal in (("0x09bde339", "invalid_fulfillment_proof"),
                                 ("0x4d739bfe", "unauthorized_fulfillment")):
            with self.subTest(signal=signal):
                response = Mock()
                response.read.side_effect = [
                    json.dumps(dict(jsonrpc="2.0", id=1, result={"hash": self.head})).encode(),
                    json.dumps(dict(jsonrpc="2.0", id=1, error={"data": selector, "message": "private-token"})).encode(),
                ]
                rpc._opener = Mock()
                rpc._opener.open.return_value.__enter__ = Mock(return_value=response)
                rpc._opener.open.return_value.__exit__ = Mock(return_value=False)
                with self.assertLogs("random420-collector", "WARNING") as logged:
                    with self.assertRaisesRegex(FulfillmentRejection, signal):
                        prepare_fulfillment(request, bytes(32), b"proof", self.router, self.router, rpc)
                self.assertEqual(logged.output, ["WARNING:random420-collector:random420_alarm " + signal])

    @unittest.skipUnless(os.environ.get("RANDOM420_TEST_MONITOR_DSN"), "operational PostgreSQL fixture unavailable")
    def test_canonical_request_and_receipt_projection(self):
        import psycopg
        from psycopg.types.json import Jsonb

        migrations = Path(__file__).resolve().parents[2] / "420-indexer/sql"
        with psycopg.connect(os.environ["RANDOM420_TEST_MONITOR_DSN"]) as connection:
            with connection.cursor() as cursor:
                cursor.execute("create schema random420_monitor_test")
                cursor.execute("set local search_path to random420_monitor_test")
                for filename in ("001-core-projections.sql", "003-genesis-projections.sql",
                                 "007-durable-recovery.sql", "008-finalized-recovery.sql"):
                    cursor.execute((migrations / filename).read_text())
                cursor.executemany("insert into idx_blocks values (31337, %s, %s, %s, %s)",
                                   [(1, self.anchor, self.genesis, 20), (2, self.head, self.anchor, 100)])
                cursor.executemany("insert into idx_canonical_history values (31337, %s, %s, %s)",
                                   [(1, self.anchor, self.genesis), (2, self.head, self.anchor)])
                cursor.execute("insert into idx_checkpoints values (31337, 2, %s, %s, 2, %s)",
                               (self.head, self.anchor, self.head))
                events = [
                    (1, self.anchor, "RandomnessRequestCreated", {"requestId": "ordinary", "deadline": 90}),
                    (1, self.anchor, "RandomnessRequestCreated", {"requestId": "persistent", "deadline": 90}),
                    (1, self.anchor, "PersistentRandomnessRequested", {"requestId": "persistent"}),
                    (1, self.anchor, "RandomnessRequestCreated", {"requestId": "resolved", "deadline": 90}),
                    (2, self.head, "RandomnessResolved", {"requestId": "resolved"}),
                    (2, self.genesis, "RandomnessResolved", {"requestId": "persistent"}),
                    (1, self.anchor, "RandomnessRequestCreated", {"requestId": "at-deadline", "deadline": 100}),
                ]
                cursor.executemany(
                    "insert into idx_protocol_events values (31337, %s, %s, 'event', 0, %s, %s, '420Randomness', %s, %s)",
                    [(number, block, index, self.router, name, Jsonb(fields))
                     for index, (number, block, name, fields) in enumerate(events)],
                )
                cursor.execute("insert into idx_transactions values (31337, 'failed', 2, %s, 0, %s, %s, 0, '0x60fe2236')",
                               (self.head, self.router, self.router))
                cursor.execute("insert into idx_receipts values (31337, 'failed', 2, %s, 0, 0, null)", (self.head,))
                self.assertEqual(inspect(cursor, self.rpc, self.settings, 101),
                                 dict(overdue=1, persistentPending=1, oldestPendingSeconds=80,
                                      invalidLifecycles=0, revertedFulfillments=1))
            connection.rollback()
