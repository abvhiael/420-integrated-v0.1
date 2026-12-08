#!/usr/bin/env python3
import hashlib
import json
import zipfile
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
VERIFY = ROOT / "scripts/verify-notifications-readiness.py"


class ReadinessTests(unittest.TestCase):
    def test_repository_state(self):
        result = subprocess.run(["python3", VERIFY], check=True, text=True, capture_output=True)
        self.assertEqual(result.stdout.strip(), "DEPLOYMENT_ABSENT")

    def test_live_pass_cannot_be_claimed_without_publication_or_evidence(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            path = root / "testnet/public-services/notifications/readiness.json"
            path.parent.mkdir(parents=True)
            config = {"schema":"420-testnet-notifications-readiness-v1", "deployment_status":"LIVE_QUALIFIED",
                      "live_qualified":True, "backend":{"url":"REPLACE","status":"PENDING"},
                      "frontend":{"url":"REPLACE","status":"PENDING"}}
            path.write_text(json.dumps(config))
            run = subprocess.run(["python3", VERIFY, "--root", root], text=True, capture_output=True)
            self.assertNotEqual(run.returncode, 0)
            self.assertIn("unsupported readiness claim", run.stderr)

    def test_published_release_requires_signed_complete_evidence(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            base = root / "testnet/public-services/notifications"
            base.mkdir(parents=True)
            network = root / "developer-hub/manifests/testnet.json"
            network.parent.mkdir(parents=True)
            endpoints = {key: f"https://{key}.example.org/" for key in ("backend", "frontend", "rpc", "indexer", "wallet")}
            network.write_text(json.dumps({"network":{"environment":"testnet","chainId":"420"},
                "rpc":{"http":[endpoints["rpc"]]},"services":{"indexer":endpoints["indexer"]}}))
            public = root / "testnet/public/state.json"
            public.parent.mkdir()
            public.write_text(json.dumps({"phase":"S5-PUBLIC_LIVE","public_launch_authorized":True,
                                          "public_launch_record":"fixture"}))
            key = root / "key.pem"
            signer = base / "qualification-signer.pem"
            subprocess.run(["openssl","genpkey","-algorithm","Ed25519","-out",key],check=True)
            subprocess.run(["openssl","pkey","-in",key,"-pubout","-out",signer],check=True)
            digest = lambda data: hashlib.sha256(data).hexdigest()
            release = {"schema":"420-notifications-testnet-deployment-v1","candidate_sha":"a"*40,
                       "network_manifest_sha256":digest(network.read_bytes()),"qualification_signer_sha256":digest(signer.read_bytes()),
                       "channels":["in_app"],"endpoints":endpoints,"registry_checkpoint":{
                           "registryAddress":"0x0000000000000000000000000000000000000434","chainId":420,
                           "finalityMode":"rpc-finalized","finalizedBlock":4,"finalizedHash":"0x"+"b"*64,
                           "genesisHash":"0x"+"c"*64,"registryRuntimeHash":"0x"+"d"*64}}
            (base/"deployment.json").write_text(json.dumps(release))
            config = {"schema":"420-testnet-notifications-readiness-v1","deployment_status":"DEPLOYMENT_PUBLISHED_QUALIFICATION_PENDING",
                      "live_qualified":False, **{name:{"url":endpoints[name],"status":"PUBLISHED"} for name in ("backend","frontend")}}
            readiness = base / "readiness.json"
            readiness.write_text(json.dumps(config))
            self.assertEqual(subprocess.check_output(["python3",VERIFY,"--root",root],text=True).strip(),
                             "DEPLOYMENT_PUBLISHED_QUALIFICATION_PENDING")
            config.update(deployment_status="LIVE_QUALIFIED",live_qualified=True)
            config["backend"]["status"]="QUALIFIED"
            config["frontend"]["status"]="QUALIFIED"
            archive=root/"live-qualification.zip"
            checks=["indexer","owner-isolation","in-app","wallet","restart-reorg","provider-policy","outage-recovery"]
            manifest={"schema":"420-notifications-live-qualification-v1","identity":release,
                      "checks":[{"id":name,"receipt":f"{name}.log","status":"PASS"} for name in checks]}
            files={f"{name}.log":b"synthetic test receipt" for name in checks}
            files["manifest.json"]=json.dumps(manifest).encode()
            with zipfile.ZipFile(archive,"w") as zip_out:
                for name,data in files.items():
                    zip_out.writestr(name,data)
                zip_out.writestr("SHA256SUMS","".join(f"{digest(data)}  {name}\n" for name,data in files.items()))
            signature=root/"live-qualification.sig"
            signature.write_bytes(b"x"*64)
            config["live_evidence_sha256"]=digest(archive.read_bytes())
            readiness.write_text(json.dumps(config))
            command=["python3",VERIFY,"--root",root,"--live-evidence-dir",root]
            wrong=subprocess.run(command,capture_output=True,text=True)
            self.assertNotEqual(wrong.returncode,0)
            self.assertIn("signature verification failed",wrong.stderr)
            subprocess.run(["openssl","pkeyutl","-sign","-inkey",key,"-rawin","-in",archive,"-out",signature],check=True)
            self.assertEqual(subprocess.check_output(command,text=True).strip(),"LIVE_QUALIFIED")


if __name__ == "__main__":
    unittest.main()
