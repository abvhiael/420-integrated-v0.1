import json, os, pathlib, threading, functools, http.server
from playwright.sync_api import sync_playwright, expect
root=pathlib.Path(os.environ["SB_DIST"])
ev=pathlib.Path(os.environ["SB_EVIDENCE"])
class Handler(http.server.SimpleHTTPRequestHandler):
    def end_headers(self):
        self.send_header("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'none'; font-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'; object-src 'none'")
        super().end_headers()
server=http.server.ThreadingHTTPServer(("127.0.0.1",0),functools.partial(Handler,directory=str(root)))
threading.Thread(target=server.serve_forever,daemon=True).start()
origin=f"http://127.0.0.1:{server.server_port}"
routes={"feed":"Your feed","explore":"Explore","stories":"Stories","reels":"Reels","profile":"Profile","studio":"Creator Studio"}
report=[]
with sync_playwright() as p:
    browser=p.chromium.launch()
    for width,height in [(1440,900),(1024,768),(768,1024),(390,844),(320,640)]:
        page=browser.new_page(viewport={"width":width,"height":height},color_scheme="light")
        errors=[];external=[]
        page.on("pageerror",lambda e:errors.append(str(e)))
        page.on("request",lambda r:external.append(r.url) if not r.url.startswith(origin+"/") else None)
        page.goto(origin+"/")
        expect(page.locator("h1")).to_have_text("Your feed")
        assert page.locator("#status").inner_text().startswith("Design preview")
        expected_photos={"golden-hour.png","botanical.png","mountain-light.png"}
        page.wait_for_function("Array.from(document.images).every(i=>i.complete&&i.naturalWidth>0)")
        assert set(page.locator(".photo-card .photo").evaluate_all("imgs=>imgs.map(i=>i.src.split('/').pop())"))==expected_photos
        assert set(page.locator(".story-link img").evaluate_all("imgs=>imgs.map(i=>i.src.split('/').pop())"))==expected_photos
        for mode in ["light","dark"]:
            if mode=="dark": page.locator("#theme").click()
            assert page.locator("html").get_attribute("data-theme")==mode
            for route,title in routes.items():
                page.locator(f"nav a[data-route='{route}']").click()
                # Hashchange renders asynchronously; wait for the exact route and heading.
                expect(page.locator("h1")).to_have_text(title)
                expect(page.locator(f"nav a[data-route='{route}']")).to_have_attribute("aria-current","page")
                assert page.locator("h1").inner_text()==title
                assert page.locator("nav a[aria-current=page]").count()==1
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"),(width,route,mode)
                page.wait_for_function("Array.from(document.images).every(i=>i.complete&&i.naturalWidth>0)")
                assert page.evaluate("Array.from(document.images).every(i=>i.complete&&i.naturalWidth>0)"),(width,route,mode)
                assert page.evaluate("Array.from(document.querySelectorAll('.photo,.story-link img')).every(i=>i.src.endsWith('.png')&&i.naturalWidth===1448&&i.naturalHeight===1086)"),(width,route,mode)
                assert page.locator("main button:not([data-filter]):not([data-frame]):not([disabled])").count()==0
                if route=="explore":
                    page.get_by_role("button",name="Botanical",exact=True).click()
                    assert page.locator(".photo-card").count()==1
                    page.get_by_role("button",name="All",exact=True).click()
                    assert page.locator(".photo-card").count()==3
                if route in ("stories","reels"):
                    page.get_by_role("button",name="Next",exact=True).click()
                    expect(page.locator(".frame-nav span")).to_have_text("2 / 3")
                    page.get_by_role("button",name="Previous",exact=True).click()
                    expect(page.locator(".frame-nav span")).to_have_text("1 / 3")
                if route=="feed" or (width==1440 and mode=="light"):
                    page.screenshot(path=str(ev/f"{width}-{height}-{mode}-{route}.png"),full_page=True)
                report.append({"width":width,"height":height,"mode":mode,"route":route,"result":"pass"})
        page.reload()
        expect(page.locator("html")).to_have_attribute("data-theme","dark")
        assert page.locator("html").get_attribute("data-theme")=="dark"
        assert not errors and not external,(errors,external)
        page.close()
    browser.close()
server.shutdown()
(ev/"browser-report.json").write_text(json.dumps(report,indent=2)+"\n")
print(f"PASS {len(report)} route/viewport/theme combinations")
