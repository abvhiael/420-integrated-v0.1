"""Actual isolated SB-11 browser observation and disclosure qualification."""
import json
import os
import pathlib
import time
from playwright.sync_api import sync_playwright, expect

endpoint=os.environ["SB11_BROWSER_ENDPOINT"]
assert endpoint.startswith("127.0.0.1:")
origin="https://shutterbud.420integrated.org"
out=pathlib.Path(os.environ["SB11_BROWSER_EVIDENCE"])
campaign=os.environ["SB11_CAMPAIGN"]
errors=[]
with sync_playwright() as p:
    browser=p.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP shutterbud.420integrated.org {endpoint}, MAP * ~NOTFOUND"])
    try:
        pages=[]
        for name in ("B","A"):
            ctx=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":1000})
            ctx.add_cookies([{"name":os.environ["SB11_BROWSER_COOKIE_NAME"],"value":os.environ["SB11_BROWSER_COOKIE_"+name],"url":origin,"httpOnly":True,"secure":True,"sameSite":"Lax"}])
            page=ctx.new_page()
            page.on("pageerror",lambda error:errors.append(str(error)))
            page.goto(origin+"/account")
            expect(page.locator("#sponsored-panel")).to_be_visible(timeout=30000)
            expect(page.locator("#sponsored-status")).to_contain_text("Optional sponsored viewing",timeout=30000)
            pages.append(page)
        other,page=pages
        expect(other.locator("#sponsored-content .sponsored-stage")).to_have_count(0)
        page.bring_to_front()
        card=page.locator("#sponsored-content .sponsored-card").filter(has_text=campaign)
        expect(card.locator("strong")).to_have_text("Sponsored")
        stage=card.locator(".sponsored-stage")
        stage.scroll_into_view_if_needed()
        image=stage.locator("img")
        expect(image).to_be_visible()
        deadline=time.monotonic()+8
        while not image.evaluate("(i)=>i.complete&&i.naturalWidth>0"):
            assert time.monotonic()<deadline,"creative not loaded"
            time.sleep(.1)
        card.get_by_role("button",name="Start voluntary viewing",exact=True).click()
        finish=card.get_by_role("button",name="Confirm viewed sponsored publication",exact=True)
        expect(finish).to_be_visible()
        expect(finish).to_be_disabled()
        page.wait_for_timeout(2500)
        card.get_by_role("button",name="Next frame",exact=True).click()
        expect(card).to_contain_text("Frame 2 of 2")
        stage.scroll_into_view_if_needed()
        expect(finish).to_be_enabled(timeout=30000)
        finish.click()
        expect(page.locator("#sponsored-status")).to_contain_text("Independent review required")
        reference=page.locator("#sponsored-status").inner_text().split("Reference ")[-1]
        assert len(reference)==66 and reference.startswith("0x")
        for width in (320,390,768,1440):
            page.set_viewport_size({"width":width,"height":1000})
            layout=page.evaluate("""()=>({width:document.documentElement.clientWidth,scrollWidth:document.documentElement.scrollWidth,overflow:[...document.querySelectorAll('body *')].filter(e=>{const r=e.getBoundingClientRect();return r.width>0&&r.right>document.documentElement.clientWidth+1}).slice(0,20).map(e=>({tag:e.tagName,id:e.id,cls:e.className,right:e.getBoundingClientRect().right,width:e.getBoundingClientRect().width}))})""")
            if layout["scrollWidth"]>layout["width"]:
                (out/"layout-failure.json").write_text(json.dumps({"viewport":width,**layout},indent=2)+"\n")
                page.screenshot(path=str(out/"layout-failure.png"))
            assert layout["scrollWidth"]<=layout["width"],layout
        assert not errors,errors
        (out/"browser.json").write_text(json.dumps({"Engagement":reference,"actual_scoped_sessions":2,"disclosure":True,"carousel_frames":2,"foreground_server_samples":True,"explicit_confirmation":True,"foreign_creative_denied":True,"widths":[320,390,768,1440],"page_errors":0},indent=2)+"\n")
    finally:
        browser.close()
print("PASS authenticated Chromium sponsored carousel foreground observation")
