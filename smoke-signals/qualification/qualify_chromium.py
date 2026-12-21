"""Chromium acceptance for the built, allowlisted SS-01 static preview."""
import argparse, functools, http.server, json, threading
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
class Handler(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
        self.send_header("X-Content-Type-Options","nosniff")
        super().end_headers()
def qualify(dist, evidence):
    evidence.mkdir(parents=True,exist_ok=True)
    server=http.server.ThreadingHTTPServer(("127.0.0.1",0),functools.partial(Handler,directory=str(dist.resolve())))
    thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
    results=[]
    try:
        with sync_playwright() as p:
            browser=p.chromium.launch()
            try:
                for width,height in [(360,800),(390,844),(768,1024),(1440,900)]:
                    page=browser.new_page(viewport={"width":width,"height":height},device_scale_factor=1)
                    errors=[];failed=[];bad=[]
                    page.on("pageerror",lambda error:errors.append(str(error)))
                    page.on("requestfailed",lambda request:failed.append(request.url))
                    page.on("response",lambda response:bad.append(response.url) if response.status>=400 else None)
                    page.goto(f"http://127.0.0.1:{server.server_port}/foundation.html",wait_until="networkidle")
                    expect(page.get_by_role("heading",name="SmokeSignals")).to_be_visible()
                    expect(page.get_by_role("img",name="Smoke Signals by 420Integrated")).to_be_visible()
                    expect(page.get_by_role("button",name="Post")).to_be_disabled()
                    nav=page.get_by_role("navigation",name="Preview navigation")
                    expect(nav.get_by_role("button")).to_have_count(5)
                    expect(nav.get_by_role("button",name="home")).to_have_attribute("aria-current","page")
                    for name in ["explore","signals","alerts","profile","home"]:
                        nav.get_by_role("button",name=name).click()
                        expect(nav.get_by_role("button",name=name)).to_have_attribute("aria-current","page")
                        expect(nav.locator('[aria-current="page"]')).to_have_count(1)
                        expect(page.locator("p[role=status]")).to_have_text(name+" — interface preview only")
                    expect(page.get_by_text("#420Integrated",exact=True)).to_be_visible()
                    assert page.locator("output").inner_text()=="0"
                    # Playwright locators + browser-native DOM measurements, no application mutation.
                    assert page.locator("html").evaluate("(el)=>el.scrollWidth <= el.clientWidth"),"horizontal overflow"
                    assert page.locator("img").evaluate_all("(imgs)=>imgs.every(i=>i.complete && i.naturalWidth>0)"),"image decode failed"
                    assert not (errors or failed or bad),(errors,failed,bad)
                    shot=f"chromium-{width}x{height}.png"
                    page.screenshot(path=str(evidence/shot),full_page=True)
                    results.append({"viewport":[width,height],"status":"PASS","screenshot":shot})
                    page.close()
            finally: browser.close()
    finally: server.shutdown();server.server_close();thread.join()
    (evidence/"chromium.json").write_text(json.dumps({"viewports":results},indent=2)+"\n")
if __name__=="__main__":
    parser=argparse.ArgumentParser();parser.add_argument("dist",type=Path);parser.add_argument("evidence",type=Path)
    args=parser.parse_args();qualify(args.dist,args.evidence)
