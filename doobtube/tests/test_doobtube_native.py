import base64, hashlib, http.client, json, os, pathlib, subprocess, tempfile, threading, time, unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from doobtube.integrations.discovery import Discovery, DOMAIN, SCHEMA
from doobtube.integrations.ecosystem import SERVICE_IDS, AdapterDenied
from doobtube.integrations.native import NativeRuntime, MediaClient, SearchClient
from doobtube.integrations.transport import Endpoint, Transport, NativeError
from doobtube.api import Backend, RuntimeConfig, Request
from doobtube.ops.config import NonProductionConfig
from doobtube.ops.server import create_server

class Handler(BaseHTTPRequestHandler):
    def log_message(self,*args): pass
    def reply(self,status,data,media=True):
        raw=json.dumps({"version":"v1","data":data} if media else data).encode()
        self.send_response(status);self.send_header("Content-Type","application/json")
        self.send_header("Content-Length",str(len(raw)));self.end_headers()
        try:self.wfile.write(raw)
        except OSError:pass
    def snapshot(self):
        return {"chainId":self.server.chain,"indexedHeight":42,"indexedBlockHash":"0x"+"a"*64,"finalityMode":"finalized","safeHeight":42,"finalizedHeight":40}
    def do_GET(self):
        self.server.calls.append((self.command,self.path,self.headers.get("Authorization")))
        p=self.path.split("?")[0]
        if p=="/v1/redirect": self.send_response(302);self.send_header("Location","http://127.0.0.1:1");self.end_headers();return
        if p=="/v1/transient": self.reply(503,{});return
        if p=="/v1/slow": time.sleep(.6);self.reply(200,{});return
        if p=="/v1/compatibility":
            self.reply(200,{"service_id":SERVICE_IDS["420Media"],"api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":self.server.chain,"network":"testnet"});return
        if p=="/v1/capabilities":
            if self.server.search:self.reply(200,{"api":"420-search-http-v1","endpoints":["search","readiness"]},False)
            else:self.reply(200,{"service_id":SERVICE_IDS["420Media"],"api_version":"v1","compatibility_major":1,"features":{"media.uploads":True},"resources":["assets","search"]})
            return
        if p=="/v1/readiness":self.reply(200,{"ok":True,"state":"ready",**self.snapshot()},False);return
        if p=="/v1/assets":
            if "cursor=native-cursor" in self.path:self.reply(200,{"items":[],"next_cursor":""});return
            self.reply(200,{"items":[{"id":"asset-1","status":"READY","visibility":"PUBLIC","owner_ref":"a"},{"id":"secret","status":"READY","visibility":"PRIVATE"}],"next_cursor":"native-cursor"});return
        if p.startswith("/v1/assets/"):
            asset=p.rsplit("/",1)[1];self.reply(200,{"id":asset,"status":"READY","visibility":"PRIVATE" if asset=="secret" else "PUBLIC"});return
        if p=="/v1/search":
            self.reply(200,{"results":getattr(self.server,"results",[]),"snapshot":self.snapshot()} if self.server.search else {"items":[{"id":"search-result","title":"Video","canonical_url":"/media/asset-1"},{"id":"secret","title":"Video"}],"next_cursor":"native-search-cursor"},not self.server.search);return
        self.reply(404,{})
    def do_POST(self):
        self.server.calls.append((self.command,self.path,self.headers.get("Authorization")))
        payload=json.loads(self.rfile.read(int(self.headers.get("Content-Length","0"))))
        if self.headers.get("Authorization")!="Bearer scoped":self.reply(401,{});return
        if payload.get("owner_ref")!="owner":self.reply(403,{});return
        self.reply(201,{"asset":{"id":payload["id"],"owner_ref":payload["owner_ref"]},"upload_id":"upload"})

def start(search=False):
    s=ThreadingHTTPServer(("127.0.0.1",0),Handler)
    s.calls=[];s.chain=420;s.search=search
    t=threading.Thread(target=s.serve_forever,daemon=True);t.start()
    return s,t

class NativeTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp=tempfile.TemporaryDirectory(); cls.root=pathlib.Path(cls.temp.name)
        cls.private=cls.root/"private.pem";cls.public=cls.root/"public.pem"
        subprocess.run(["openssl","genpkey","-algorithm","RSA","-pkeyopt","rsa_keygen_bits:2048","-out",str(cls.private)],check=True,capture_output=True)
        subprocess.run(["openssl","pkey","-in",str(cls.private),"-pubout","-out",str(cls.public)],check=True,capture_output=True)
    @classmethod
    def tearDownClass(cls):cls.temp.cleanup()
    def setUp(self):
        self.media,self.mt=start();self.search,self.st=start(True)
        self.clock=int(time.time());self.manifest=self.root/"signed.json"
        self.origin="http://127.0.0.1:"+str(self.media.server_port)
        self.so="http://127.0.0.1:"+str(self.search.server_port)
        self.pins={"420Media":{"origin":self.origin,"address":"127.0.0.1"},"420Search":{"origin":self.so,"address":"127.0.0.1"}}
        self.data={"schema":SCHEMA,"chain_id":420,"network":"testnet","issued_at":self.clock,"expires_at":self.clock+120,"services":[self.row("420Registry",None),self.row("420Media",self.origin),self.row("420Search",self.so)]}
        self.sign()
    def tearDown(self):
        for s,t in ((self.media,self.mt),(self.search,self.st)):
            s.shutdown();s.server_close();t.join(2)
    def row(self,name,endpoint):
        return {"name":name,"service_id":SERVICE_IDS[name],"revision":1,"active":True,"deprecated":False,"api_version":"420-search-http-v1" if name=="420Search" else "v1","endpoint":endpoint}
    def sign(self):
        raw=json.dumps(self.data,separators=(",",":")).encode()
        signature=subprocess.run(["openssl","dgst","-sha256","-sign",str(self.private)],input=DOMAIN+raw,capture_output=True,check=True).stdout
        self.manifest.write_text(json.dumps({"payload":base64.b64encode(raw).decode(),"signature":base64.b64encode(signature).decode()}))
    def discovery(self):
        return Discovery(self.manifest,self.public,hashlib.sha256(self.public.read_bytes()).hexdigest(),420,"testnet",self.pins,clock=lambda:self.clock,allow_loopback=True)
    def runtime(self):return NativeRuntime(self.discovery())
    def test_signed_native_media_and_search(self):
        native=self.runtime();s=native.status()
        self.assertTrue(s["public_ready"]);self.assertTrue(s["workflows"]["ecosystem_search"]);self.assertTrue(s["degraded"])
        self.assertFalse(s["workflows"]["upload"]);self.assertFalse(s["dependencies"]["420Identity"])
        self.assertEqual(native.media().asset("asset-1")["id"],"asset-1")
        self.assertEqual(native.search().search("video")["results"],[])
    def test_wrong_network_and_optional_failure(self):
        native=self.runtime();self.media.chain=421
        self.assertFalse(native.status()["public_ready"])
        self.media.chain=420
        self.data["services"][2]["deprecated"]=True;self.clock+=1;self.data["issued_at"]=self.clock;self.sign()
        state=native.status()
        self.assertTrue(state["public_ready"]);self.assertFalse(state["workflows"]["ecosystem_search"])
    def test_search_checkpoint_chain_and_native_cursor_schema(self):
        native=self.runtime()
        self.search.chain=421
        self.assertFalse(native.status()["workflows"]["ecosystem_search"])
        self.assertTrue(native.status()["public_ready"])
        self.search.chain=420
        self.assertTrue(native.status()["workflows"]["ecosystem_search"])
        self.assertEqual(native.media().search("video")["next_cursor"],"native-search-cursor")
        self.assertNotIn("q=",self.media.calls[-1][1])
        self.assertEqual(native.media().search("absent")["items"],[])
        self.assertEqual(native.media().search("video","native-search-cursor")["next_cursor"],"native-search-cursor")
        self.assertIn("cursor=native-search-cursor",self.media.calls[-1][1])
        with self.assertRaises(NativeError):native.media().assets("x"*513)
    def test_bad_signature_and_stale(self):
        d=self.discovery();self.assertIn("420Media",d.load())
        wrapper=json.loads(self.manifest.read_text());wrapper["signature"]=base64.b64encode(b"x"*256).decode();self.manifest.write_text(json.dumps(wrapper))
        with self.assertRaisesRegex(NativeError,"SIGNATURE"):d.load()
        self.sign();self.clock+=121
        with self.assertRaisesRegex(NativeError,"STALE"):d.load()
    def test_service_and_endpoint_substitution(self):
        self.data["services"][1]["service_id"]=SERVICE_IDS["420Rights"];self.sign()
        with self.assertRaisesRegex(NativeError,"SUBSTITUTION"):self.discovery().load()
        self.data["services"][1]=self.row("420Media",self.so);self.sign()
        with self.assertRaisesRegex(NativeError,"ENDPOINT_SUBSTITUTION"):self.discovery().load()
    def test_revision_rollback_and_revocation(self):
        self.data["services"][1]["revision"]=2;self.sign()
        d=self.discovery();native=NativeRuntime(d);client=native.media()
        self.clock+=1;self.data["issued_at"]=self.clock;self.data["services"][1]["revision"]=1;self.sign()
        with self.assertRaisesRegex(NativeError,"ROLLBACK"):client.assets()
        self.data["services"][1]["revision"]=2;self.data["services"][1]["deprecated"]=True;self.sign()
        with self.assertRaisesRegex(NativeError,"ADMISSION_CHANGED"):client.assets()
    def test_authenticated_write_and_no_ambient_session(self):
        c=self.runtime().media();p={"id":"asset-1","owner_ref":"owner"}
        before=len(self.media.calls)
        with self.assertRaisesRegex(NativeError,"SESSION_REQUIRED"):c.prepare_upload(p,None,"k")
        self.assertEqual(len(self.media.calls),before)
        self.assertEqual(c.prepare_upload(p,"scoped","k")["upload_id"],"upload")
        with self.assertRaises(NativeError) as e:c.prepare_upload({**p,"owner_ref":"other"},"scoped","k2")
        self.assertEqual(e.exception.status,403)
        c.assets();self.assertIsNone(self.media.calls[-1][2])
    def test_transitive_and_untrusted_endpoint_denial(self):
        native=self.runtime()
        with self.assertRaises(AdapterDenied):native._client("420Pay",native.discovery.load())
        for ip in ("169.254.169.254","10.0.0.1","127.0.0.1"):
            with self.assertRaises(NativeError):Endpoint("https://media.example",ip)
    def test_retry_circuit_redirect_timeout(self):
        t=Transport(Endpoint(self.origin,"127.0.0.1",True),deadline=.25,attempts=2,failure_threshold=1)
        with self.assertRaisesRegex(NativeError,"UPSTREAM_UNAVAILABLE"):t.request("GET","/v1/transient")
        self.assertEqual(len(self.media.calls),2)
        with self.assertRaisesRegex(NativeError,"CIRCUIT_OPEN"):t.request("GET","/v1/compatibility")
        t=Transport(Endpoint(self.origin,"127.0.0.1",True),deadline=.25,attempts=1)
        with self.assertRaisesRegex(NativeError,"REDIRECT"):t.request("GET","/v1/redirect",token="secret")
        begin=time.monotonic()
        with self.assertRaises(NativeError):t.request("GET","/v1/slow")
        self.assertLess(time.monotonic()-begin,.55)
    def test_pinned_tls_and_hostname_validation(self):
        import ssl
        with tempfile.TemporaryDirectory() as td:
            root=pathlib.Path(td);cert=root/"tls.pem";key=root/"tls.key"
            subprocess.run(["openssl","req","-x509","-newkey","rsa:2048","-nodes","-keyout",str(key),"-out",str(cert),"-days","1","-subj","/CN=localhost","-addext","subjectAltName=DNS:localhost"],check=True,capture_output=True)
            srv=ThreadingHTTPServer(("127.0.0.1",0),Handler)
            srv.calls=[];srv.chain=420;srv.search=False
            ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER);ctx.load_cert_chain(cert,key)
            srv.socket=ctx.wrap_socket(srv.socket,server_side=True)
            thread=threading.Thread(target=srv.serve_forever,daemon=True);thread.start()
            try:
                trust=ssl.create_default_context(cafile=str(cert))
                valid=Transport(Endpoint("https://localhost:"+str(srv.server_port),"127.0.0.1",True),tls=trust,attempts=1)
                self.assertEqual(valid.request("GET","/v1/compatibility")["data"]["chain_id"],420)
                invalid=Transport(Endpoint("https://127.0.0.1:"+str(srv.server_port),"127.0.0.1",True),tls=trust,attempts=1)
                with self.assertRaises(NativeError):invalid.request("GET","/v1/compatibility")
                self.assertEqual(len(srv.calls),1)
            finally:srv.shutdown();srv.server_close();thread.join(2)
    def test_connection_bound(self):
        t=Transport(Endpoint(self.origin,"127.0.0.1",True),deadline=.25,connections=1)
        self.assertTrue(t.slots.acquire())
        try:
            with self.assertRaisesRegex(NativeError,"CONNECTION_LIMIT"):t.request("GET","/v1/compatibility")
        finally:t.slots.release()
    def test_unconfigured_backend_and_boolean_override(self):
        b=Backend(RuntimeConfig(420,"testnet",":memory:"))
        try:self.assertEqual(b.readiness().status,503)
        finally:b.close()
        cfg=NonProductionConfig("127.0.0.1",8420,420,"testnet","x","web",True,True)
        with self.assertRaisesRegex(ValueError,"boolean"):cfg.validate()
    def test_actual_launcher_public_feed_proxy_and_mutation_denial(self):
        import socket
        with tempfile.TemporaryDirectory() as td:
            p=pathlib.Path(td);(p/"index.html").write_text("DoobTube")
            with socket.socket() as sock:sock.bind(("127.0.0.1",0));port=sock.getsockname()[1]
            cfg=NonProductionConfig("127.0.0.1",port,420,"testnet",str(p/"db"),td,native_discovery={"manifest":str(self.manifest),"publicKey":str(self.public),"publicKeySha256":hashlib.sha256(self.public.read_bytes()).hexdigest(),"pins":self.pins,"allowLoopback":True})
            s=create_server(cfg);t=threading.Thread(target=s.serve_forever,daemon=True);t.start()
            conn=http.client.HTTPConnection("127.0.0.1",port,timeout=10)
            def get(path,method="GET"):
                conn.request(method,path);resp=conn.getresponse();return resp.status,json.loads(resp.read())
            try:
                code,value=get("/runtime-config.json");self.assertEqual(code,200)
                self.assertTrue(value["services"]["media"]["baseUrl"].endswith("/native/media"));self.assertFalse(value["features"]["upload"])
                self.assertNotIn(self.origin,json.dumps(value))
                code,value=get("/v1/readiness");self.assertEqual(code,200);self.assertTrue(value["data"]["degraded"])
                code,value=get("/v1/feed");self.assertEqual(code,200);self.assertEqual([x["media_asset_id"] for x in value["data"]["items"]],["asset-1"])
                code,value=get("/v1/feed?cursor=native-cursor");self.assertEqual(code,400)
                code,value=get("/native/media/v1/assets/secret");self.assertEqual(code,404)
                self.search.results=[{"schema":"420-search-result-v1","domain":"asset","sourceKey":"media:"+id,"id":"srch_"+hashlib.sha256(("420-search-result-v1|asset|420Indexer|media:"+id).encode()).hexdigest(),"presentation":{"category":"media_asset","canonicalUrl":"/media/"+id,"title":"Video"},"provenance":{"source":"420Indexer","chainId":420}} for id in ("asset-1","secret")]
                code,value=get("/native/media/v1/search?q=video");self.assertEqual(code,200);self.assertEqual([x["id"] for x in value["data"]["items"]],["asset-1"])
                code,value=get("/native/media/v1/uploads/prepare","POST");self.assertEqual(code,501)
            finally:conn.close();s.shutdown();s.backend.close();s.server_close();t.join(2)

if __name__=="__main__":unittest.main()
