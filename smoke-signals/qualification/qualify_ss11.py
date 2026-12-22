"""Focused browser check of the published, opt-in sponsored module."""
import functools, http.server, json, sys, threading
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

dist=Path(sys.argv[1])
evidence=Path(sys.argv[2])
evidence.mkdir(parents=True,exist_ok=True)
assert (dist/"core/sponsored.mjs").is_file()
assert not (dist/"core/sponsored.test.mjs").exists()
(dist/"ss11-fixture.html").write_text('<!doctype html><html><head><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="styles/shell.css"></head><body><main id="fixture"><p>Ordinary social feed</p></main><script type="module" src="ss11-fixture.mjs"></script></body></html>')
(dist/"ss11-fixture.mjs").write_text('import {mountSponsored} from "./core/sponsored.mjs"; mountSponsored(document.getElementById("fixture"),false);')
class Handler(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
        super().end_headers()
    def log_message(self,*args): pass
server=http.server.ThreadingHTTPServer(("127.0.0.1",0),functools.partial(Handler,directory=str(dist)))
thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
origin=f"http://127.0.0.1:{server.server_port}"
creative={"id":"0x"+"a"*64,"title":"Approved sponsored creative","body":"Static reviewed text only","sponsorLabel":"Independent sponsor","policy":"0x"+"b"*64}
view={"creative":creative,"Rate":"10000000000000000","Eligible":True,"CanObserve":True,"Sponsor":"0x"+"3"*40}
results=[]
try:
    with sync_playwright() as p:
        browser=p.chromium.launch()
        try:
            for width,height in [(390,844),(1440,900)]:
                context=browser.new_context(viewport={"width":width,"height":height})
                page=context.new_page()
                mode={"value":"eligible"}
                errors=[];outside=[];calls=[]
                page.on("pageerror",lambda e:errors.append(str(e)))
                page.on("request",lambda r:outside.append(r.url) if not r.url.startswith(origin+"/") else None)
                def route(r):
                    if r.request.url.endswith("/start"):
                        calls.append("start");r.fulfill(json={"engagement":"0x"+"c"*64,"minimumSeconds":15})
                    elif r.request.url.endswith("/finish"):
                        calls.append("finish");r.fulfill(json={"state":"independent-review-required","engagement":"0x"+"c"*64})
                    elif mode["value"]=="outage":r.fulfill(status=503,json={"error":"unavailable"})
                    elif mode["value"]=="withdrawn":r.fulfill(json={"available":True,"items":[]})
                    else:r.fulfill(json={"available":True,"items":[view]})
                page.route("**/api/v1/sponsored**",route)
                page.goto(origin+"/ss11-fixture.html",wait_until="domcontentloaded")
                ordinary=page.get_by_text("Ordinary social feed",exact=True)
                card=page.locator("article").filter(has_text="Approved sponsored creative")
                expect(ordinary).to_be_visible()
                expect(card).to_be_visible()
                expect(card.get_by_text("Sponsored",exact=True)).to_be_visible()
                expect(card.get_by_text("Sponsor: Independent sponsor",exact=True)).to_be_visible()
                assert card.locator("img,iframe,script,a").count()==0
                card.get_by_role("button",name="Start voluntary 15-second viewing").click()
                expect(card.get_by_role("button",name="Confirm viewed sponsored signal")).to_be_disabled()
                context.set_offline(True)
                expect(card).to_have_count(0)
                expect(ordinary).to_be_visible()
                mode["value"]="withdrawn"
                context.set_offline(False)
                expect(card).to_have_count(0)
                expect(ordinary).to_be_visible()
                mode["value"]="eligible"
                page.reload(wait_until="domcontentloaded")
                expect(card).to_be_visible()
                mode["value"]="outage"
                page.get_by_role("button",name="Refresh sponsored state").click()
                expect(card).to_have_count(0)
                expect(ordinary).to_be_visible()
                assert calls==["start"],calls
                assert not errors and not outside,(errors,outside)
                results.append({"viewport":[width,height],"status":"PASS","disclosure":True,"explicitObservation":True,"offlineAndOutageIsolation":True,"externalRequests":0})
                context.close()
        finally:browser.close()
finally:
    server.shutdown();server.server_close();thread.join()
(evidence/"browser.json").write_text(json.dumps({"results":results},indent=2)+"\n")
print(json.dumps({"passed":len(results),"total":2}))
