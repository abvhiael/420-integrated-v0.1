"""Exact-source isolated deployment acceptance; no public owner calls."""
import hashlib,json,os,shutil
from pathlib import Path
from unittest.mock import patch
from doobtube.ops.deployment import materialize,preflight,verify_tls_dsn,gateway_settings
from doobtube.ops.release_manifest import inventory
from doobtube.tests.test_doobtube_service import ServiceTests
from doobtube.integrations.transport import NativeError

ROOT=Path(__file__).resolve().parents[1]
class DeploymentTests(ServiceTests):
    def test_actual_http_serves_exact_frontend_and_nonsecret_runtime(self):
        shutil.copytree(ROOT/"web/dist",self.root,dirs_exist_ok=True)
        (self.root/"internal.json").write_text("{}")
        for path in ("build-meta.json","asset-manifest.json"):
            code,value=self.req("GET","/"+path)
            self.assertEqual(code,200)
            self.assertEqual(value["sourceSha"],os.environ["DOOBTUBE_SOURCE_SHA"])
            self.assertEqual(value,json.loads((ROOT/"web/dist"/path).read_text()))
        self.assertEqual(self.req("GET","/internal.json")[0],404)
        status,cfg=self.req("GET","/runtime-config.json")
        self.assertEqual(status,200)
        self.assertEqual(cfg["network"],{"chainId":420,"network":"testnet"})
        self.assertEqual(cfg["services"]["doobtube"]["baseUrl"],"https://doobtube.420integrated.org")
        self.assertEqual(cfg["services"]["media"]["baseUrl"],"https://doobtube.420integrated.org/native/media")
        self.assertTrue(cfg["execution"]["requireHTTPS"])
        self.assertIsNone(cfg["site"]["productionOrigin"])
        self.assertNotIn("127.0.0.1",json.dumps(cfg))
        self.assertNotIn("password",json.dumps(cfg).lower())
        self.assertEqual(self.req("GET","/v1/metrics")[0],401)

    def test_signed_materialization_and_exact_release_preflight(self):
        source=os.environ["DOOBTUBE_SOURCE_SHA"]
        self.native.data["services"]=[self.native.row("420Registry",None),self.native.row("420Media","https://media.example")]
        self.native.sign()
        shutil.copyfile(self.native.manifest,self.root/"registry.json")
        shutil.copyfile(self.native.public,self.root/"registry-public.pem")
        inputs={"schema":"doobtube-deployment-input-v1","chainId":420,"network":"testnet","registryPublicKeySha256":hashlib.sha256((self.root/"registry-public.pem").read_bytes()).hexdigest(),"pins":{"420Media":{"origin":"https://media.example","address":"8.8.8.8"}},"revisionFloors":{"420Registry":1,"420Media":1}}
        cfg=materialize(inputs,self.root,ROOT/"web/dist",self.root)
        path=self.root/"service.json";path.write_text(json.dumps(cfg))
        (self.root/"suspension.json").write_text(json.dumps({"schema":"doobtube-suspension-v1","suspended":["upload","broadcast","rebuild"]}))
        manifest=self.root/"build.json";manifest.write_text(json.dumps(inventory(ROOT,source)))
        gateway=gateway_settings(cfg)
        self.assertEqual(gateway["DOOBTUBE_CHAIN_ID"],"420")
        self.assertEqual(gateway["DOOBTUBE_NETWORK"],"testnet")
        self.assertEqual(gateway["DOOBTUBE_BACKEND_URL"],"http://127.0.0.1:8420")
        self.assertNotIn("APP420_CLIENT_SECRET",gateway)
        with patch.dict(os.environ,{"DOOBTUBE_DATABASE_DSN":"postgresql://runtime:fixture@db.example/db?sslmode=verify-full"}):
            result=preflight(path,source,ROOT,manifest)
            self.assertEqual(result["configuredServices"],["420Media","420Registry"])
            self.assertFalse(result["liveQualified"])
            cfg["runtime"]["webRoot"]=str(self.root);path.write_text(json.dumps(cfg))
            with self.assertRaisesRegex(ValueError,"web root"):preflight(path,source,ROOT,manifest)
            cfg["runtime"]["webRoot"]=str(ROOT/"web/dist");path.write_text(json.dumps(cfg))
            (self.root/"suspension.json").write_text("{}")
            with self.assertRaisesRegex(ValueError,"suspension"):preflight(path,source,ROOT,manifest)
        for dsn in ("postgresql://runtime@db.example/db","postgresql://runtime@db.example/db?sslmode=require","postgresql://runtime@db.example/db?sslmode=verify-full&sslmode=disable"):
            with self.assertRaises(ValueError):verify_tls_dsn(dsn)
        for changed in ({"registryPublicKeySha256":"REQUIRED_OPERATOR_PIN"},{"pins":{}},{"revisionFloors":{}},{"pins":{"420Media":{"origin":"http://127.0.0.1:80","address":"127.0.0.1"}}}):
            with self.assertRaises((NativeError,ValueError)):materialize({**inputs,**changed},self.root,ROOT/"web/dist",self.root)
