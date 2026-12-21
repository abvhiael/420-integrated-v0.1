"""RM02 narrow HTTP/contract qualification; no regulated or live provider activity."""
import io
import json
import unittest
from datetime import datetime, timezone
from pathlib import Path
from threading import Event
from unittest.mock import Mock, MagicMock, patch
from doobr.auth import Denied
from doobr.runtime import Config, Dependencies, make_app, worker_once, run, ready
from doobr.runtime_contract import EVENT_TYPES, validate_event

TENANT = "00000000-0000-4000-8000-000000000101"
ORDER = "00000000-0000-4000-8000-000000000102"
DEVICE = "00000000-0000-4000-8000-000000000103"
AT = datetime(2026, 12, 21, tzinfo=timezone.utc)
ROOT = Path(__file__).resolve().parents[3]

class Tests(unittest.TestCase):
    def setUp(self):
        self.deps = Dependencies(Mock(), Mock(), Mock(return_value=True), Mock(), Mock(), Mock())
        self.config = Config(TENANT, "api")
        self.private = Config(TENANT, "private")
        self.app = make_app(self.config, self.deps, clock=lambda: AT)
        self.priv = make_app(self.private, self.deps, clock=lambda: AT)
        self.deps.private_transport.authenticate.return_value = dict(tenant_id=TENANT,
            bearer_token="token", origin_ok=True, csrf_ok=True, mfa_ok=True)
        self.deps.replay_transport.authenticate.return_value = dict(tenant_id=TENANT,
            bearer_token="token", device_id=DEVICE, origin_ok=True, csrf_ok=True, device_ok=True)

    def call(self, path, method="GET", raw=b"", auth=True, app=None, **extra):
        env = dict(PATH_INFO=path, REQUEST_METHOD=method, QUERY_STRING="",
                   CONTENT_TYPE="application/json", CONTENT_LENGTH=str(len(raw)),
                   **{"wsgi.input": io.BytesIO(raw)})
        if auth:
            env["HTTP_AUTHORIZATION"] = "Bearer token"
        env.update(extra)
        captured = []
        body = b"".join((app or self.app)(env, lambda s, h: captured.append((s,h))))
        self.assertEqual(dict(captured[0][1])["Cache-Control"], "no-store")
        return int(captured[0][0].split()[0]), json.loads(body)

    def test_liveness_and_readiness(self):
        self.assertEqual(self.call("/health/live", auth=False), (200, {"status":"LIVE"}))
        self.assertEqual(self.call("/health/ready")[0], 503)
        with patch("doobr.runtime.ready", return_value=True):
            self.assertEqual(self.call("/health/ready")[0], 200)

    def test_public_no_claim_or_identity(self):
        status, body = self.call("/v1/public/regions/vancouver/presence", auth=False)
        self.assertEqual(status, 200)
        self.assertEqual(body["status"], "UNKNOWN")
        self.assertEqual(body["jurisdiction_policy_ref"],"UNVERIFIED")
        self.assertEqual(set(body), {"schema_version","region_id","status","observed_at","expires_at","jurisdiction_policy_ref","handoff_url"})
        self.deps.connect.assert_not_called()

    def test_disabled_and_private_isolation(self):
        self.assertEqual(self.call("/v1/orders", "POST", auth=False)[0], 401)
        self.assertEqual(self.call("/v1/orders", "POST")[1]["error"], "OPERATION_DISABLED")
        self.assertEqual(self.call("/private/v1/operations")[0], 404)
        for action in ("approve","execute"):
            self.assertEqual(self.call("/private/v1/cases/"+action,"POST", app=self.priv)[0], 403)
        self.assertEqual(self.call("/v1/orders/"+ORDER, app=self.priv)[0], 404)

    def test_missing_bearer_and_unknown_route(self):
        self.assertEqual(self.call("/v1/orders/"+ORDER, auth=False)[0], 401)
        self.assertEqual(self.call("/v1/orders/"+ORDER, "POST")[0], 405)
        self.assertEqual(self.call("/v1/orders/"+ORDER, QUERY_STRING="tenant=other")[0], 400)
        self.assertEqual(self.call("/v1/checkout","POST")[0], 404)

    def test_consumer_handler_denial_and_tenant_pinning(self):
        from doobr.consumer_view import ConsumerView
        with patch("doobr.runtime.read_own_order", return_value=ConsumerView(ORDER,"DRAFT",1,"NOT_VERIFIED",False)) as handler:
            self.assertEqual(self.call("/v1/orders/"+ORDER, HTTP_X_TENANT_ID=DEVICE),
                             (200, {"order_id":ORDER,"state":"DRAFT","version":1}))
            self.assertEqual(self.call("/v1/orders/"+ORDER+"/view")[1]["receipt_status"],"NOT_VERIFIED")
            self.assertEqual(handler.call_args.kwargs["tenant_id"], TENANT)
        with patch("doobr.runtime.read_own_order", side_effect=Denied("sensitive reference")):
            self.assertEqual(self.call("/v1/orders/"+ORDER), (403, {"schema_version":"doobr-error/v1","error":"DENIED"}))

    def test_actual_consumer_auth_session_and_database_projection(self):
        from doobr.auth import VerifiedPrincipal
        from datetime import timedelta
        expiry = AT + timedelta(minutes=10)
        self.deps.issuer.verify.return_value = VerifiedPrincipal("issuer", "subject", "doobr-api", "jti", expiry)
        self.deps.issuer.is_revoked.return_value = False
        connection = MagicMock()
        cursor = connection.__enter__.return_value.cursor.return_value.__enter__.return_value
        self.deps.connect.return_value = connection
        cursor.fetchall.side_effect = [[(DEVICE,"issuer",expiry,None,False,None,"issuer:subject")],
                                        [("CONSUMER","order:"+ORDER,expiry,None)]]
        cursor.fetchone.return_value = (DEVICE,"DRAFT",1)
        self.assertEqual(self.call("/v1/orders/"+ORDER), (200,{"order_id":ORDER,"state":"DRAFT","version":1}))
        self.deps.issuer.is_revoked.return_value = True
        self.assertEqual(self.call("/v1/orders/"+ORDER)[0],403)

    def test_private_transport_denial_and_json_validation(self):
        p = "/private/v1/mobile/replay"
        self.deps.replay_transport.authenticate.return_value["device_ok"] = 1
        self.assertEqual(self.call(p, "POST", b'{"commands":[]}', app=self.priv)[0], 403)
        self.deps.replay_transport.authenticate.return_value["device_ok"] = True
        for raw in (b'{"commands":[],"tenant_id":"x"}', b'{"commands":[],"commands":[]}', b'{"commands":NaN}'):
            self.assertEqual(self.call(p, "POST", raw, app=self.priv)[0], 400)
        self.assertEqual(self.call(p, "POST", b"x"*8193, app=self.priv)[0], 413)
        self.assertEqual(self.call(p, "POST", b'{}', app=self.priv, CONTENT_TYPE="text/plain")[0],415)

    def test_replay_uses_real_handler_and_denies_revocation(self):
        p = "/private/v1/mobile/replay"
        self.deps.replay_identity.verify_replay.return_value = False
        self.assertEqual(self.call(p,"POST",b'{"commands":[]}',app=self.priv)[0],403)
        self.deps.replay_identity.verify_replay.return_value = True
        self.assertEqual(self.call(p,"POST",b'{"commands":[]}',app=self.priv),
                         (200,{"status":"OK","processed":[]}))

    def test_configuration_and_draining(self):
        with self.assertRaises(ValueError):
            Config.from_env({"DOOBR_TENANT_ID":TENANT,"DOOBR_REGULATED_OPERATIONS":"true"})
        with self.assertRaises(ValueError):
            Config(TENANT,"private",bind="0.0.0.0").validate()
        stop = Event()
        stop.set()
        app = make_app(self.config,self.deps,draining=stop)
        self.assertEqual(self.call("/health/ready",app=app)[0],503)
        self.assertEqual(self.call("/v1/orders/"+ORDER,app=app)[0],503)
        with patch("doobr.runtime.worker_once") as work:
            run(Config(TENANT,"worker"),self.deps,stop)
            work.assert_not_called()

    def test_worker_maintenance_only(self):
        with patch("doobr.runtime.heartbeat") as hb:
            worker_once(Config(TENANT,"worker"),self.deps,DEVICE,AT)
            self.assertEqual(hb.call_args.kwargs["role"],"MAINTENANCE")

    def test_event_contract(self):
        payload = {"order_id":ORDER,"command_id":DEVICE,"revision":1,"state":"DRAFT"}
        self.assertEqual(validate_event("ORDER_CANCEL",payload)["schema_version"],"doobr-outbox/v1")
        with self.assertRaises(Denied):
            validate_event("ORDER_CANCEL",dict(payload,address="private"))
        e = json.loads((ROOT/"docs/doobr/events-v1.json").read_text())
        self.assertEqual(set(e["outbox_schema"]["properties"]["event_type"]["enum"]),EVENT_TYPES)
        self.assertFalse(e["public_projection"]["emission_enabled"])
        self.assertEqual(e["transport"],"at_least_once_outbox_with_idempotent_consumers")
        self.assertGreaterEqual(len(e["events"]),14)
        self.assertEqual(e["public_projection"]["allow_event"],"region.presence_updated.v1")

    def test_openapi_routes(self):
        from doobr.runtime import route
        spec = json.loads((ROOT/"docs/doobr/openapi-v1.yaml").read_text())
        for path, methods in spec["paths"].items():
            actual = path.replace("{order_id}",ORDER).replace("{retailer_id}",DEVICE).replace("{region_id}","vancouver")
            for method, op in methods.items():
                mode = "private" if op.get("x-private-listener") else "api"
                self.assertEqual(route(method.upper(),actual,mode)[2],method.upper())
        self.assertTrue(spec["paths"]["/v1/orders"]["post"]["x-operation-disabled"])
        self.assertTrue(spec["paths"]["/v1/orders"]["post"]["security"])
        p = spec["components"]["schemas"]["PublicRegionPresence"]
        self.assertEqual(set(p["properties"]), {"schema_version","region_id","status","observed_at","expires_at","jurisdiction_policy_ref","handoff_url"})
        self.assertEqual(set(p["properties"]["status"]["enum"]), {"AVAILABLE","LIMITED","UNAVAILABLE","UNKNOWN"})
        self.assertEqual(set(spec["components"]["schemas"]["DeliveryStatus"]["properties"]), {"order_id","state","version"})

if __name__ == "__main__":
    unittest.main()
