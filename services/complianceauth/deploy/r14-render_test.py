import copy, importlib.util, pathlib, tempfile, unittest
p=pathlib.Path(__file__).with_name("r14-render.py")
s=importlib.util.spec_from_file_location("render",p);m=importlib.util.module_from_spec(s);s.loader.exec_module(m)
def fixture():
    return dict(schema="420compliance-release/v1",environment="testnet",release_enabled=False,implementation_sha="a"*40,migration_inventory_sha256="b"*64,runtime_image="registry.example/runtime@sha256:"+"1"*64,maintenance_image="registry.example/maintenance@sha256:"+"2"*64,namespace="compliance-testnet-fixture",runtime_secret_provider="runtime",monitor_secret_provider="monitor",history_claim="history",approval_reference="fixture-only",networks=dict(ingress=["192.0.2.1/32"],dns=["192.0.2.2/32"],managed_authority_sources=["192.0.2.3/32"],application_database=["198.51.100.4/32"],recovery_database=["203.0.113.5/32"]))
class R14(unittest.TestCase):
    def test_inert_and_isolated(self):
        items=m.render(fixture())["items"]
        d=next(x for x in items if x["kind"]=="Deployment")
        c=next(x for x in items if x["kind"]=="CronJob")
        self.assertEqual(d["spec"]["replicas"],0);self.assertTrue(c["spec"]["suspend"])
        p=d["spec"]["template"]["spec"];self.assertFalse(p["automountServiceAccountToken"])
        self.assertTrue(p["containers"][0]["securityContext"]["readOnlyRootFilesystem"])
        self.assertEqual(p["containers"][0]["readinessProbe"]["exec"]["command"][-1],"/run/compliance/server-ca.crt")
        self.assertEqual(len([x for x in items if x["kind"]=="NetworkPolicy"]),3)
        self.assertEqual(m.render(fixture()),m.render(fixture()))
    def test_negative(self):
        for field,bad in [("release_enabled",True),("environment","production"),("runtime_image","registry.example/runtime:latest"),("namespace","default"),("monitor_secret_provider","runtime"),("approval_reference",""),("implementation_sha","main")]:
            v=fixture();v[field]=bad
            with self.subTest(field=field),self.assertRaises(ValueError):m.render(v)
        for bad in ["0.0.0.0/0","::/0","127.0.0.1/32","192.0.2.0/16"]:
            v=fixture();v["networks"]["ingress"]=[bad]
            with self.assertRaises(ValueError):m.render(v)
        v=fixture();v["networks"]["recovery_database"]=v["networks"]["application_database"]
        with self.assertRaises(ValueError):m.render(v)
        with tempfile.TemporaryDirectory() as tmp:
            f=pathlib.Path(tmp)/"bad.json";f.write_text('{"release_enabled":false,"release_enabled":true}')
            with self.assertRaises(ValueError):m.load(f)
if __name__=="__main__":unittest.main()
