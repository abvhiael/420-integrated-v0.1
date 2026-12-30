import base64, concurrent.futures, hashlib, hmac, http.client, json, os, pathlib, socket, tempfile, threading, time, unittest
from dataclasses import replace
from doobtube.api import Backend, RuntimeConfig
from doobtube.api.persistence import SCHEMA_VERSION
from doobtube.integrations.budget import Budget,current
from doobtube.integrations.native import NativeRuntime
from doobtube.integrations.transport import Endpoint,Transport,NativeError
from doobtube.ops.service import Service,ServiceConfig
from doobtube.security.edge import EdgeAuthority,DOMAIN
from doobtube.tests import test_doobtube_native as fixture

EDGE=b"e"*32
OP=b"o"*32
SUBJECT="23456789-1234-4234-8234-123456789abc"
WALLET="0x"+"a"*40
def b64(v):return base64.urlsafe_b64encode(v).decode().rstrip("=")
def assertion(method,target,body=b"",key="",subject=SUBJECT,wallet="",token=""):
    a={"method":method,"target":target,"body_hash":hashlib.sha256(body).hexdigest(),"key":key,"subject":subject,"wallet":wallet,"token":token,"chain":420,"network":"testnet","expires":int(time.time())+8,"nonce":b64(os.urandom(32))}
    raw=json.dumps(a,separators=(",",":")).encode()
    return b64(raw)+"."+hmac.new(EDGE,DOMAIN+raw,hashlib.sha256).hexdigest()

class ServiceTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):fixture.NativeTests.setUpClass()
    @classmethod
    def tearDownClass(cls):fixture.NativeTests.tearDownClass()
    def setUp(self):
        self.native=fixture.NativeTests()
        self.native.setUp()
        self.tmp=tempfile.TemporaryDirectory();self.root=pathlib.Path(self.tmp.name)
        (self.root/"index.html").write_text("DoobTube");(self.root/"420id-client.mjs").write_text("export {}")
        self.cfg=ServiceConfig("127.0.0.1",0,420,"testnet",str(self.root/"state.sqlite"),str(self.root),{},"operator:ci",12,4,5)
        self.start()
    def start(self):
        b=Backend(RuntimeConfig(420,"testnet",self.cfg.database_path),native_runtime=NativeRuntime(self.native.discovery(),gateway_configured=True))
        self.s=Service(self.cfg,b,EdgeAuthority(EDGE,420,"testnet"),OP)
        self.t=threading.Thread(target=self.s.serve_forever,kwargs={"poll_interval":.05});self.t.start()
    def stop(self):
        if self.s:self.s.drain();self.t.join(3);self.s=None
    def tearDown(self):
        self.stop();self.native.tearDown();self.tmp.cleanup()
    def req(self,method,path,body=None,headers=None):
        conn=http.client.HTTPConnection("127.0.0.1",self.s.server_port,timeout=7)
        try:
            h=dict(headers or {})
            if body is not None:h.setdefault("Content-Type","application/json")
            conn.request(method,path,body=body,headers=h)
            res=conn.getresponse();raw=res.read()
            return res.status,json.loads(raw) if res.getheader("Content-Type")=="application/json" else raw
        finally:conn.close()
    def auth(self,method,path,body=b"",key="",subject=SUBJECT,wallet="",token=""):
        return {"X-DoobTube-Assertion":assertion(method,path,body,key,subject,wallet,token),**({"Idempotency-Key":key} if key else {})}
    def operator(self,key=None):
        return {"Authorization":"Bearer "+b64(OP),**({"Idempotency-Key":key} if key else {})}
    def test_supported_routes_and_actual_native_dependency_status(self):
        self.assertEqual(self.req("GET","/v1/health")[0],200)
        code,value=self.req("GET","/v1/readiness");self.assertEqual(code,200)
        d=value["data"];self.assertEqual(d["schema_version"],1);self.assertEqual(d["database_schema_version"],SCHEMA_VERSION);self.assertTrue(d["workflows"]["ecosystem_search"]);self.assertFalse(d["live_qualified"]);self.assertFalse(d["workflows"]["upload"])
        code,value=self.req("GET","/v1/feed");self.assertEqual(code,200);self.assertEqual([x["media_asset_id"] for x in value["data"]["items"]],["asset-1"])
        self.assertEqual(self.req("GET","/native/media/v1/assets/secret")[0],404)
        self.native.search.results=[{"schema":"420-search-result-v1","domain":"asset","sourceKey":"media:"+id,"id":"srch_"+hashlib.sha256(("420-search-result-v1|asset|420Indexer|media:"+id).encode()).hexdigest(),"presentation":{"category":"media_asset","canonicalUrl":"/media/"+id,"title":"Video"},"provenance":{"source":"420Indexer","chainId":420}} for id in ("asset-1","secret")]
        code,value=self.req("GET","/native/media/v1/search?q=video");self.assertEqual(code,200);self.assertEqual([x["id"] for x in value["data"]["items"]],["asset-1"])
        self.assertEqual(self.req("GET","/v1/nonexistent")[0],404)
        self.assertEqual(self.req("POST","/v1/feed",b"{}")[0],405)
        self.assertEqual(self.req("GET","/420id-client.mjs")[1],b"export {}")
        self.native.media.chain=421
        self.assertEqual(self.req("GET","/v1/readiness")[0],503)
        self.assertEqual(self.req("GET","/v1/feed")[0],502)
    def test_unadopted_content_and_callback_routes(self):
        # These surfaces are intentionally not adopted by DoobTube. Verify
        # that the actual local relay does not contact the upstream owner.
        calls=len(self.native.media.calls)
        for path in ("/native/media/v1/thumbnails/dt-"+"a"*64,
                     "/native/media/v1/posters/dt-"+"a"*64,
                     "/native/media/v1/webhooks"):
            self.assertEqual(self.req("GET",path)[0],404)
        self.assertEqual(self.req("POST","/webhooks",b"{}")[0],501)
        self.assertEqual(len(self.native.media.calls),calls)

    def test_protected_operations_and_restart(self):
        path="/v1/preferences";body=b'{"autoplay":true}'
        self.assertEqual(self.req("GET",path)[0],401)
        self.assertEqual(self.req("PUT",path,body,{"X-Wallet":WALLET,"Idempotency-Key":"p"})[0],401)
        h=self.auth("PUT",path,body,"p")
        self.assertEqual(self.req("PUT",path,body,h)[0],200)
        self.assertEqual(self.req("PUT",path,body,h)[0],401)
        self.assertEqual(self.req("GET",path,headers=self.auth("GET",path))[1]["data"]["preferences"],{"autoplay":True})
        other="33456789-1234-4234-8234-123456789abc"
        self.assertEqual(self.req("GET",path,headers=self.auth("GET",path,subject=other))[1]["data"]["preferences"],{})
        self.assertEqual(self.req("GET","/v1/metrics",headers=self.auth("GET","/v1/metrics"))[0],401)
        self.assertEqual(self.req("GET","/v1/metrics",headers=self.operator())[0],200)
        self.assertEqual(self.req("GET","/v1/metrics",headers={**self.operator(),"Origin":"https://doobtube.420integrated.org"})[0],401)
        p="/v1/control/rebuild";a=self.req("POST",p,b"{}",self.operator("rebuild"));self.assertEqual(a[0],202)
        self.assertEqual(self.req("POST",p,b"{}",self.operator("rebuild")),a)
        with self.s.serial():
            rows=self.s.backend.store.db.execute("SELECT payload_json FROM jobs").fetchall()
            self.assertEqual(len(rows),1);self.assertEqual(json.loads(rows[0][0]),{"requested_by":"operator:ci"})
        self.stop();self.start()
        self.assertEqual(self.req("GET",path,headers=self.auth("GET",path))[1]["data"]["preferences"],{"autoplay":True})
        self.assertEqual(self.req("POST",p,b"{}",self.operator("rebuild")),a)
    def test_concurrent_requests_idempotency_and_isolation(self):
        path="/v1/preferences";body=b'{"autoplay":true}'
        def send(i):
            h=self.auth("PUT",path,body,"concurrent")
            return self.req("PUT",path,body,h)
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:out=list(pool.map(send,range(16)))
        self.assertTrue(all(x[0]==200 and x[1]==out[0][1] for x in out),out)
        with self.s.serial():
            rows=self.s.backend.store.db.execute("SELECT count(*) FROM idempotency").fetchone()
            self.assertEqual(rows[0],1)
        body=b'{"autoplay":false}'
        self.assertEqual(self.req("PUT",path,body,self.auth("PUT",path,body,"concurrent"))[0],409)
        with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:out=list(pool.map(lambda _:self.req("GET","/v1/health"),range(24)))
        self.assertTrue(all(x[0]==200 for x in out))
    def test_strict_framing_and_body_validation(self):
        path="/v1/preferences"
        for body in (b'{"autoplay":true,"autoplay":false}',b'{"autoplay":"true"}',b'[]'):
            self.assertEqual(self.req("PUT",path,body,self.auth("PUT",path,body,"bad"))[0],400)
        self.assertEqual(self.req("GET","/v1/feed?limit=1&limit=2")[0],400)
        self.assertEqual(self.req("GET","/v1/%66eed")[0],400)
        self.assertEqual(self.req("GET","/v1/health",headers={"Host":"foreign.example"})[0],400)
        def raw(request):
            with socket.create_connection(("127.0.0.1",self.s.server_port),timeout=5) as sock:
                sock.sendall(request);return sock.recv(4096)
        prefix=f"POST /v1/control/rebuild HTTP/1.1\r\nHost: 127.0.0.1:{self.s.server_port}\r\n".encode()
        for suffix,status in [(b"Content-Length: 200000\r\n\r\n",b"413"),(b"Content-Length: 0\r\nContent-Length: 0\r\n\r\n",b"400"),(b"Transfer-Encoding: chunked\r\n\r\n",b"400")]:
            self.assertIn(status,raw(prefix+suffix).split(b"\r\n")[0])
    def test_protected_media_actor_and_no_ambient_authority(self):
        legacy="/native/media/v1/uploads/prepare";body=json.dumps({"id":"asset-1","owner_ref":WALLET}).encode()
        self.assertEqual(self.req("POST",legacy,body,self.auth("POST",legacy,body,"u"))[0],401)
        self.assertEqual(self.req("POST",legacy,body,self.auth("POST",legacy,body,"u",wallet=WALLET,token="t"*43))[0],404)
        path="/native/media/v1/uploads/admit";body=b"{}"
        self.assertEqual(self.req("POST",path,body,self.auth("POST",path,body,"u"))[0],401)
        # The actual HTTP owner fixture rejects the scoped bearer, proving the
        # relay cannot substitute a browser wallet or ambient service identity.
        self.assertEqual(self.req("POST",path,body,self.auth("POST",path,body,"u",wallet=WALLET,token="t"*43))[0],401)
        self.assertEqual(self.native.media.calls[-1][2],"Bearer "+"t"*43)
        self.req("GET","/v1/feed");self.assertIsNone(self.native.media.calls[-1][2])
    def test_relay_admission_limits_before_owner_calls(self):
        from unittest.mock import patch
        from doobtube.security.relay import POLICIES
        path="/native/media/v1/uploads/admit";body=b"{}"
        with patch.dict(POLICIES,{"upload.admission":(2,4,3600)}):
            for i in range(2):
                self.assertEqual(self.req("POST",path,body,self.auth("POST",path,body,"budget-"+str(i),wallet=WALLET,token="t"*43))[0],401)
            calls=len(self.native.media.calls)
            status,result=self.req("POST",path,body,self.auth("POST",path,body,"budget-3",wallet=WALLET,token="t"*43))
            self.assertEqual(status,429)
            self.assertEqual(result["error"]["code"],"RATE_LIMITED")
            self.assertEqual(len(self.native.media.calls),calls)
    def test_deadline_disconnect_and_connection_capacity(self):
        tr=Transport(Endpoint(self.native.origin,"127.0.0.1",True),deadline=2,attempts=1)
        cancelled=threading.Event();b=Budget(2,cancelled.is_set);token=current.set(b)
        timer=threading.Timer(.12,cancelled.set);timer.start();begin=time.monotonic()
        try:
            with self.assertRaisesRegex(NativeError,"REQUEST_CANCELLED"):tr.request("GET","/v1/slow")
            self.assertLess(time.monotonic()-begin,.55)
        finally:timer.cancel();current.reset(token)
        # Fill the private connection pool with partial requests; the next connection fails closed.
        held=[]
        try:
            for _ in range(self.cfg.connections):
                s=socket.create_connection(("127.0.0.1",self.s.server_port));s.sendall(b"GET ");held.append(s)
            end=time.monotonic()+2
            while time.monotonic()<end:
                with self.s.lock:
                    if len(self.s.active)==self.cfg.connections:break
                time.sleep(.01)
            with socket.create_connection(("127.0.0.1",self.s.server_port),timeout=2) as s:
                s.sendall(b"GET /v1/health HTTP/1.1\r\n\r\n");self.assertIn(b"503",s.recv(4096))
        finally:
            for s in held:s.close()
        self.stop()
    def test_configuration_refuses_public_listener_and_loopback_owner(self):
        d={"manifest":str(self.root/"registry.json"),"publicKey":str(self.root/"pub.pem"),"publicKeySha256":"a"*64,"pins":{"420Media":{"origin":"https://media.example","address":"8.8.8.8"}},"revisionFloors":{}}
        cfg=replace(self.cfg,port=8420,discovery=d);cfg.validate()
        with self.assertRaises(ValueError):replace(cfg,host="0.0.0.0").validate()
        with self.assertRaises(NativeError):replace(cfg,discovery={**d,"pins":{"420Media":{"origin":"http://127.0.0.1:1","address":"127.0.0.1"}}}).validate()

if __name__=="__main__":unittest.main()
