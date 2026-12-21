"""SS-02 browser qualification of the actual allowlisted publication."""
import argparse,functools,http.server,json,threading
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
class Handler(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
        super().end_headers()
def qualify(dist,evidence):
    evidence.mkdir(parents=True,exist_ok=True)
    server=http.server.ThreadingHTTPServer(("127.0.0.1",0),functools.partial(Handler,directory=str(dist.resolve())))
    thread=threading.Thread(target=server.serve_forever,daemon=True);thread.start()
    url=f"http://127.0.0.1:{server.server_port}/"
    results=[]
    try:
        with sync_playwright() as p:
            browser=p.chromium.launch()
            try:
                for width,height in [(320,740),(360,800),(390,844),(768,1024),(1024,768),(1440,900)]:
                    context=browser.new_context(viewport={"width":width,"height":height},device_scale_factor=1,reduced_motion="reduce")
                    page=context.new_page();errors=[];failed=[];bad=[];assets=set()
                    page.on("pageerror",lambda e:errors.append(str(e)))
                    page.on("requestfailed",lambda r:failed.append((r.url,r.failure)))
                    page.on("response",lambda r:bad.append(r.url) if r.status>=400 else None)
                    page.on("request",lambda r:assets.add(r.url) if "/assets/" in r.url else None)
                    page.goto(url+"#/home",wait_until="networkidle")
                    expect(page.get_by_role("heading",name="Home",exact=True)).to_be_visible()
                    expect(page.get_by_role("img",name="Smoke Signals by 420Integrated")).to_be_visible()
                    expect(page.locator("article.post-card")).to_have_count(3)
                    expect(page.get_by_role("button",name="Post",exact=True)).to_be_disabled()
                    nav=page.get_by_role("navigation",name="Mobile navigation" if width<=600 else "Main navigation")
                    expect(nav).to_be_visible();expect(nav.locator('[aria-current="page"]')).to_have_count(1)
                    if width<=600:
                        expect(nav.get_by_role("link")).to_have_count(5)
                        expect(page.locator(".left-rail")).to_be_hidden()
                    elif width>=1024:
                        assert page.locator(".shell").evaluate("(e)=>getComputedStyle(e).gridTemplateColumns.split(' ').length===3")
                    page.locator("html").evaluate("(e)=>{if(e.scrollWidth>e.clientWidth)throw Error('horizontal overflow')}")
                    assert page.locator("img:visible").evaluate_all("(xs)=>xs.filter(x=>x.loading!=='lazy').every(x=>x.complete&&x.naturalWidth>0)")
                    page.screenshot(path=str(evidence/f"ss02-{width}x{height}.png"),full_page=True)
                    draft=page.get_by_label("What's on your mind?")
                    draft.fill("test draft <literal>")
                    expect(page.locator("#draft-count")).to_have_text(str(len("test draft <literal>"))+" / 2000")
                    nav.get_by_role("link",name="Explore",exact=True).click()
                    expect(page.get_by_role("heading",name="Explore",exact=True)).to_be_visible()
                    page.get_by_role("searchbox",name="Search signals").fill("#420")
                    page.get_by_role("button",name="Search",exact=True).click()
                    expect(page.locator("article.post-card")).to_have_count(1)
                    page.locator("article.post-card").get_by_role("link",name="Open",exact=True).click()
                    expect(page.get_by_role("heading",name="Signal detail",exact=True)).to_be_visible()
                    page.go_back();expect(page.get_by_role("heading",name="Explore",exact=True)).to_be_visible()
                    page.go_forward();expect(page.get_by_role("heading",name="Signal detail",exact=True)).to_be_visible()
                    page.reload(wait_until="networkidle");expect(page.get_by_role("heading",name="Signal detail",exact=True)).to_be_visible()
                    nav.get_by_role("link",name="Home",exact=True).click()
                    # Reload intentionally discards in-memory draft; verify in-session retention.
                    page.get_by_label("What's on your mind?").fill("retained")
                    nav.get_by_role("link",name="Signals",exact=True).click()
                    expect(page.get_by_label("What's on your mind?")).to_have_value("retained")
                    nav.get_by_role("link",name="Home",exact=True).click()
                    state=page.get_by_label("Preview display")
                    for key,title in [("loading","Loading signals"),("empty","No signals yet"),("error","Couldn't load signals"),("offline","You're offline"),("disconnected","Service disconnected")]:
                        state.select_option(key)
                        expect(page.get_by_role("heading",name=title,exact=True)).to_be_visible()
                    state.select_option("ready");expect(page.locator("article.post-card")).to_have_count(3)
                    page.keyboard.press("Tab")
                    assert page.locator(":focus").count()==1
                    assert page.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth")
                    assert not errors,errors
                    assert not bad,bad
                    assert not failed,failed
                    assert len(assets)<=28,len(assets)
                    results.append({"viewport":[width,height],"status":"PASS","routes":True,"states":True,"asset_requests":len(assets),"screenshot":f"ss02-{width}x{height}.png"})
                    context.close()
            finally: browser.close()
    finally: server.shutdown();server.server_close();thread.join()
    (evidence/"browser.json").write_text(json.dumps({"viewports":results},indent=2)+"\n")
if __name__=="__main__":
    a=argparse.ArgumentParser();a.add_argument("dist",type=Path);a.add_argument("evidence",type=Path);x=a.parse_args();qualify(x.dist,x.evidence)
