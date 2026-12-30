import http.client
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from datetime import datetime,timezone,timedelta
import json
from doobtube.integrations.transport import Transport,Endpoint,NativeError
from doobtube.integrations.native import MediaClient
from doobtube.ops.server import Handler

ASSET="dt-"+"a"*64
TICKET="b"*100+"."+"c"*43
PATH="/v1/playback/"+ASSET+"/"+TICKET
SOURCE=b"0123456789"
class Owner(BaseHTTPRequestHandler):
    def log_message(self,*args):pass
    def do_GET(self):
        self.server.seen.append((self.command,self.path,self.headers.get("Authorization"),self.headers.get("Range")))
        if self.path=="/v1/publications/"+ASSET+"/locator":
            data={"version":"v1","data":{"path":PATH,"version":3,"mime_type":"video/mp4","expires_at":(datetime.now(timezone.utc)+timedelta(seconds=60)).isoformat()}}
            body=json.dumps(data).encode()
            self.send_response(200);self.send_header("Content-Type","application/json");self.send_header("Content-Length",str(len(body)));self.end_headers();self.wfile.write(body);return
        if self.path!=PATH:self.send_error(404);return
        if self.server.require_private and self.headers.get("Authorization")!="Bearer scoped":self.send_error(403);return
        if self.server.mode=="redirect":
            self.send_response(302);self.send_header("Location","http://example.invalid/");self.end_headers();return
        body=SOURCE
        partial=self.headers.get("Range")
        if partial:
            body=SOURCE[2:5]
            self.send_response(206)
            self.send_header("Content-Range","bytes 1-3/10" if self.server.mode=="wrong_range" else "bytes 2-4/10")
        else:self.send_response(200)
        self.send_header("Content-Type","text/html" if self.server.mode=="wrong_mime" else "video/mp4")
        self.send_header("Content-Length",str(len(body)))
        self.end_headers()
        if self.command!="HEAD":self.wfile.write(body)
    do_HEAD=do_GET

class Native:
    def __init__(self,client):self.client=client
    def media(self):return self.client
class PlaybackRelayTests(unittest.TestCase):
    def setUp(self):
        self.owner=ThreadingHTTPServer(("127.0.0.1",0),Owner)
        self.owner.seen=[];self.owner.mode="ok";self.owner.require_private=False
        self.thread=threading.Thread(target=self.owner.serve_forever,daemon=True);self.thread.start()
        self.transport=Transport(Endpoint("http://127.0.0.1:"+str(self.owner.server_port),"127.0.0.1",True),attempts=1)
        self.media=MediaClient(self.transport,420,"testnet")
    def tearDown(self):self.owner.shutdown();self.owner.server_close();self.thread.join(2)
    def test_locator_range_head_and_authorization(self):
        grant=self.media.publication("GET","publications/"+ASSET+"/locator")
        self.assertEqual(grant["path"],"/native/media"+PATH)
        status,headers,body=self.media.playback("GET",PATH.removeprefix("/v1/"),None,"bytes=2-4")
        self.assertEqual((status,headers["Content-Range"],body),(206,"bytes 2-4/10",b"234"))
        status,headers,body=self.media.playback("HEAD",PATH.removeprefix("/v1/"),None,None)
        self.assertEqual((status,headers["Content-Length"],body),(200,"10",b""))
        self.owner.require_private=True
        with self.assertRaises(NativeError) as caught:self.transport.playback("GET",PATH)
        self.assertEqual(caught.exception.status,403)
        self.assertEqual(self.transport.playback("GET",PATH,token="scoped")[2],SOURCE)
        self.assertEqual(self.owner.seen[-1][2],"Bearer scoped")
    def test_invalid_range_or_response_fails_closed(self):
        for rg in ("bytes=0-1,3-4","bytes=-","items=1-2"):
            n=len(self.owner.seen)
            with self.assertRaises(NativeError):self.transport.playback("GET",PATH,byte_range=rg)
            self.assertEqual(len(self.owner.seen),n)
        for mode in ("wrong_range","wrong_mime","redirect"):
            self.owner.mode=mode
            with self.assertRaises(NativeError):self.transport.playback("GET",PATH,byte_range="bytes=2-4")
    def test_actual_public_http_relay_no_store(self):
        server=ThreadingHTTPServer(("127.0.0.1",0),Handler)
        server.edge=None
        server.backend=type("Backend",(),{"native_runtime":Native(self.media)})()
        thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
        try:
            c=http.client.HTTPConnection("127.0.0.1",server.server_port,timeout=5)
            c.request("GET","/native/media"+PATH,headers={"Range":"bytes=2-4"})
            res=c.getresponse()
            self.assertEqual(res.status,206)
            self.assertIn("no-store",res.getheader("Cache-Control"))
            self.assertEqual(res.getheader("Content-Range"),"bytes 2-4/10")
            self.assertEqual(res.read(),b"234");c.close()
        finally:server.shutdown();server.server_close();thread.join(2)

class PublicationFeedTests(unittest.TestCase):
    def test_scoped_feed_uses_current_owner_not_legacy_projection(self):
        from doobtube.api.owner_feed import OwnerFeed
        other="dt-"+"d"*64
        class Client:
            def capabilities(self):return {"features":{"media.video_publication_v1":True}}
            def assets(self,cursor,limit):return {"items":[{"id":ASSET,"status":"READY","visibility":"PUBLIC"},{"id":other,"status":"READY","visibility":"PUBLIC"},{"id":"legacy","status":"READY","visibility":"PUBLIC"}]}
            def published(self,cursor,limit):return {"items":[{"id":ASSET,"status":"PUBLISHED","visibility":"PUBLIC","version":3},{"id":other,"status":"PUBLISHED","visibility":"UNLISTED"}]}
            def asset(self,asset_id):return {"id":asset_id,"status":"PUBLISHED","visibility":"PRIVATE"}
        f=OwnerFeed(None,None,420,"testnet")
        self.assertEqual(set(f._enumerate(Client())),{ASSET,"legacy"})
        self.assertIsNone(f._current(Client(),ASSET))

if __name__=="__main__":unittest.main()
