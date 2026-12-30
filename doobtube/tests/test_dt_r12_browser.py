import json,threading,unittest
from pathlib import Path
from http.server import SimpleHTTPRequestHandler,ThreadingHTTPServer
from urllib.parse import urlsplit,parse_qs
from playwright.sync_api import sync_playwright
ROOT=Path(__file__).resolve().parents[1]/"web/dist"
A="0x"+"a"*40;B="0x"+"b"*40
class Handler(SimpleHTTPRequestHandler):
    def __init__(self,*a,**kw):super().__init__(*a,directory=str(ROOT),**kw)
    def log_message(self,*args):pass
    def data(self,v,status=200):
        b=json.dumps(v).encode();self.send_response(status);self.send_header("Content-Type","application/json");self.send_header("Content-Length",str(len(b)));self.end_headers();self.wfile.write(b)
    def env(self,v):self.data({"version":"v1","data":v})
    def do_GET(self):
        u=urlsplit(self.path);p=u.path;q=parse_qs(u.query);base="http://127.0.0.1:"+str(self.server.server_port)
        if p=="/runtime-config.json":
            cfg=json.loads((ROOT/"runtime-config.json").read_text());cfg["network"]={"chainId":420,"network":"testnet"};cfg["services"]["doobtube"]["baseUrl"]=base;cfg["services"]["media"]["baseUrl"]=base+"/native/media";cfg["features"]["search"]=True;return self.data(cfg)
        if p=="/v1/feed":return self.env({"items":[],"next_cursor":""})
        if p.endswith("/compatibility"):return self.env({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":420,"network":"testnet"})
        if p.endswith("/capabilities"):return self.env({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{}})
        if "/creators/" in p:
            owner=p.rsplit("/",1)[1]
            if self.server.fail:return self.data({"error":{"code":"UNAVAILABLE","message":"Fixture owner unavailable"}},503)
            items=[];cursor=""
            if owner==A:
                second=q.get("cursor")==["next"];items=[{"id":"dt-"+("b" if second else "a")*64,"owner_ref":A,"title":"Second video" if second else "First video","status":"PUBLISHED","visibility":"PUBLIC"}];cursor="" if second else "next"
            return self.env({"items":items,"creator_ref":owner,"next_cursor":cursor})
        return super().do_GET()
class CreatorBrowser(unittest.TestCase):
    def test_creator_pagination_empty_failure_recovery(self):
        server=ThreadingHTTPServer(("127.0.0.1",0),Handler);server.fail=False
        thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
        try:
            with sync_playwright() as pw:
                browser=pw.chromium.launch();page=browser.new_page(viewport={"width":390,"height":844},has_touch=True)
                page.on("pageerror",lambda e:print("pageerror",e,flush=True))
                base="http://127.0.0.1:"+str(server.server_port)
                page.goto(base+"/#/creator/"+A);page.locator("#creator-items").get_by_text("First video").wait_for(timeout=15000)
                page.locator("#creator-more").click();page.locator("#creator-items").get_by_text("Second video").wait_for()
                self.assertEqual(page.locator("#creator-items a").count(),2)
                page.evaluate("v=>location.hash=v","/creator/"+B)
                page.wait_for_function("document.querySelector('#creator-state').textContent.includes('No public videos')")
                self.assertEqual(page.locator("#creator-items a").count(),0)
                server.fail=True;page.evaluate("v=>location.hash=v","/creator/"+A)
                page.wait_for_function("document.querySelector('#creator-state').textContent.includes('unavailable')")
                server.fail=False;page.locator("#creator-refresh").click();page.locator("#creator-items").get_by_text("First video").wait_for()
                page.evaluate("location.hash='/library'");page.wait_for_function("!document.querySelector('#library-error').hidden")
                self.assertEqual(page.locator("#library-grid a").count(),0)
                browser.close()
        finally:server.shutdown();server.server_close();thread.join(2)
