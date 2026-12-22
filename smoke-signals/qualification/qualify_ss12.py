"""Focused browser qualification of the actual published Studio module.
HTTP responses are controlled; the actual Pay and SSO path is tested separately.
"""
import functools,http.server,json,pathlib,sys,threading
from playwright.sync_api import sync_playwright,expect
dist=pathlib.Path(sys.argv[1]);evidence=pathlib.Path(sys.argv[2]);evidence.mkdir(parents=True,exist_ok=True)
assert (dist/"core/studio.mjs").is_file() and not (dist/"core/studio.test.mjs").exists()
(dist/"ss12-fixture.html").write_text('<!doctype html><html><head><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="styles/shell.css"></head><body><main id="fixture"></main><script type="module" src="ss12-fixture.mjs"></script></body></html>')
(dist/"ss12-fixture.mjs").write_text('import {mountStudio} from "./core/studio.mjs"; mountStudio(document.getElementById("fixture"));')
class Handler(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
        self.send_header("Cache-Control","no-store")
        super().end_headers()
    def log_message(self,*args):pass
server=http.server.ThreadingHTTPServer(("127.0.0.1",0),functools.partial(Handler,directory=str(dist)))
thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
origin=f"http://127.0.0.1:{server.server_port}"
publication="11111111-1111-4111-8111-111111111111"
premium="22222222-2222-4222-8222-222222222222"
offer="33333333-3333-4333-8333-333333333333"
dashboard={"Published":1,"Drafts":1,"Scheduled":0,"Followers":None,"Following":None,"EngagedAudience":5,"Publications":[{"ID":publication,"State":"draft","Audience":"public","Revision":1}],"Eligibility":[],"RewardAvailable":False,"Rewards":[]}
commerce={"available":True,"wallet":"0x"+"1"*40,"chainId":"0x7a69","business":{},"offers":[{"ID":offer,"Title":"Monthly membership","Creator":"creator","Kind":"subscription","Price":"10000000000000000","Days":30,"Enabled":True,"Own":False}],"premium":[{"ID":premium,"Offer":offer,"Title":"Subscriber article","Enabled":True,"Own":False}],"history":[],"historyLimit":100,"grossKief":"0","refundDeliveredKief":"0","netDeliveredKief":"0","historyComplete":True,"collaborations":[]}
results=[]
try:
    with sync_playwright() as p:
        browser=p.chromium.launch()
        try:
            for width,height in [(390,844),(1440,900)]:
                ctx=browser.new_context(viewport={"width":width,"height":height})
                page=ctx.new_page();mode={"authorized":False};errors=[];outside=[];commands=[]
                page.on("pageerror",lambda e:errors.append(str(e)))
                page.on("request",lambda r:outside.append(r.url) if not r.url.startswith(origin+"/") else None)
                def route(r):
                    path=r.request.url.split("/api/v1/studio",1)[1]
                    if path=="/commerce":r.fulfill(json=commerce)
                    elif path.startswith("/premium/"):
                        if mode["authorized"]:r.fulfill(json={"body":"Verified subscriber body","disclosure":"Premium subscriber content"})
                        else:r.fulfill(status=403,json={"error":"forbidden"})
                    elif path=="/schedule":
                        commands.append(r.request.post_data_json)
                        dashboard["Publications"][0]["State"]="scheduled"
                        dashboard["Publications"][0]["ScheduledAt"]=commands[-1]["scheduledAt"]
                        dashboard["Drafts"]=0;dashboard["Scheduled"]=1
                        r.fulfill(json={"state":"scheduled"})
                    elif path=="":r.fulfill(json=dashboard)
                    else:r.fulfill(status=400,json={"error":"unsupported"})
                # Fresh per-viewport draft fixture.
                dashboard["Publications"][0]={"ID":publication,"State":"draft","Audience":"public","Revision":1};dashboard["Drafts"]=1;dashboard["Scheduled"]=0
                page.route("**/api/v1/studio**",route);page.goto(origin+"/ss12-fixture.html",wait_until="domcontentloaded")
                expect(page.get_by_role("heading",name="Activity dashboard")).to_be_visible()
                expect(page.get_by_role("heading",name="Premium subscriber content")).to_be_visible()
                expect(page.get_by_text("Premium · Subscriber article",exact=True)).to_be_visible()
                expect(page.get_by_text("Verified subscriber body",exact=True)).to_have_count(0)
                page.get_by_role("button",name="Open premium content").click()
                expect(page.get_by_text("Verified subscriber body",exact=True)).to_have_count(0)
                expect(page.get_by_text("Request unavailable or rejected.",exact=False)).to_be_visible()
                mode["authorized"]=True
                page.get_by_role("button",name="Open premium content").click()
                expect(page.get_by_text("Verified subscriber body",exact=True)).to_be_visible()
                ctx.set_offline(True);expect(page.get_by_text("Verified subscriber body",exact=True)).to_have_count(0)
                ctx.set_offline(False);expect(page.get_by_role("heading",name="Activity dashboard")).to_be_visible()
                expect(page.get_by_text("Verified subscriber body",exact=True)).to_have_count(0)
                page.get_by_label("Publish at local date and time").fill("2099-01-01T12:00")
                page.get_by_role("button",name="Schedule publication").click()
                expect(page.get_by_role("button",name="Return to draft")).to_be_visible()
                assert len(commands)==1 and commands[0]["id"]==publication and commands[0]["revision"]==1 and commands[0]["action"]=="schedule"
                assert not errors and not outside,(errors,outside)
                results.append({"viewport":[width,height],"status":"PASS","premiumDisclosure":True,"unauthorizedBodyAbsent":True,"offlineClearsBody":True,"scheduleRevisionBinding":True,"externalRequests":0})
                ctx.close()
        finally:browser.close()
finally:server.shutdown();server.server_close();thread.join()
(evidence/"browser.json").write_text(json.dumps({"results":results},indent=2)+"\n")
print(json.dumps({"passed":len(results),"total":2}))
