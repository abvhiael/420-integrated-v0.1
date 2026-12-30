import datetime as dt
import json
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from doobtube.integrations.native import MediaClient
from doobtube.integrations.transport import Transport, Endpoint, NativeError

ID="10000000-0000-4000-8000-000000000001"
W="0x"+"a"*40
REF="0x"+"b"*64
def view():
    return dict(id=ID,controller=W,stream_ref=REF,status="LIVE",protocol="webm-clip-v1",title="Fixture",sequence=1,expires_at="2099-01-01T00:00:00Z",updated_at="2026-12-30T00:00:00Z")

class Owner(BaseHTTPRequestHandler):
    def log_message(self,*a):pass
    def do_GET(self):self.respond()
    def do_HEAD(self):self.respond()
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length","0")))
        self.respond()
    def respond(self):
        if self.path.startswith("/v1/broadcast-viewers/"):
            self.server.last_auth=self.headers.get("Authorization")
            data=b"fixture media bytes"
            self.send_response(200);self.send_header("Content-Type","video/mp4");self.send_header("Content-Length",str(len(data)));self.end_headers()
            if self.command!="HEAD":self.wfile.write(data)
            return
        v=view()
        if self.server.bad:v["controller"]="0x"+"c"*40
        if self.path.endswith("/grant"):
            result={"session":v,"credential":"a"*43,"expires_at":(dt.datetime.now(dt.timezone.utc)+dt.timedelta(seconds=60)).isoformat()}
        elif self.path.endswith("broadcasts") and self.command=="GET" or self.path.endswith("broadcast-viewers"):
            result={"items":[v],"next_cursor":""}
        else:result=v
        body=json.dumps({"version":"v1","data":result}).encode()
        self.send_response(200);self.send_header("Content-Type","application/json");self.send_header("Content-Length",str(len(body)));self.end_headers();self.wfile.write(body)

class DT11Relay(unittest.TestCase):
    def setUp(self):
        self.server=ThreadingHTTPServer(("127.0.0.1",0),Owner)
        self.server.bad=False;self.server.last_auth=None
        self.thread=threading.Thread(target=self.server.serve_forever,daemon=True);self.thread.start()
        self.transport=Transport(Endpoint("http://127.0.0.1:"+str(self.server.server_port),"127.0.0.1",True),attempts=1)
        self.client=MediaClient(self.transport,420,"testnet")
    def tearDown(self):
        self.server.shutdown();self.server.server_close();self.thread.join()
    def test_dt11_owner_and_public_routes(self):
        self.assertEqual(self.client.broadcast("GET","broadcast-viewers")["items"][0]["id"],ID)
        self.assertEqual(self.client.broadcast("GET","broadcasts",session="fixture",wallet=W)["items"][0]["controller"],W)
        grant=self.client.broadcast("POST","broadcasts/"+ID+"/grant",payload={},session="fixture",key="fixture-key",wallet=W)
        self.assertEqual(len(grant["credential"]),43)
        self.server.bad=True
        with self.assertRaises(NativeError):self.client.broadcast("GET","broadcasts",session="fixture",wallet=W)
        with self.assertRaises(NativeError):self.client.broadcast("GET","broadcasts")
    def test_dt11_public_clip(self):
        p="/v1/broadcast-viewers/"+ID+"/1"
        status,headers,data=self.transport.playback("GET",p)
        self.assertEqual((status,data),(200,b"fixture media bytes"))
        self.assertIsNone(self.server.last_auth)
        status,headers,data=self.transport.playback("HEAD",p)
        self.assertEqual((status,data),(200,b""))
        with self.assertRaises(NativeError):self.transport.playback("GET",p,token="not-public")
if __name__=="__main__":unittest.main()
