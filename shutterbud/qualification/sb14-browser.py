import os,json,pathlib
from playwright.sync_api import sync_playwright,expect
origin="https://shutterbud.420integrated.org"
evidence=pathlib.Path(os.environ["SB14_BROWSER_EVIDENCE"])
report=[]
with sync_playwright() as p:
    browser=p.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP shutterbud.420integrated.org {os.environ['SB14_BROWSER_ENDPOINT']}, MAP * ~NOTFOUND"])
    for role in ("MEMBER","VISITOR"):
        ctx=browser.new_context(ignore_https_errors=True,viewport={"width":390,"height":900})
        ctx.add_cookies([{"name":os.environ["SB14_BROWSER_COOKIE_NAME"],"value":os.environ["SB14_BROWSER_"+role],"url":origin,"secure":True,"httpOnly":True}])
        page=ctx.new_page();errors=[]
        page.on("pageerror",lambda e:errors.append(str(e)))
        page.goto(origin+"/account")
        panel=page.locator("#communities-panel")
        expect(panel).to_be_visible(timeout=30000)
        expect(page.locator("#communities-status")).to_contain_text("Communities refreshed",timeout=30000)
        if role=="MEMBER":
            panel.get_by_role("button",name="Open Restricted Grow Room",exact=True).click()
            expect(panel).to_contain_text("Restricted cultivation photo")
            expect(panel).to_contain_text("Private member description")
            img=panel.get_by_alt_text("Culture photograph").first
            expect(img).to_be_visible()
            page.wait_for_function("img=>img.complete&&img.naturalWidth>0",arg=img.element_handle())
            for width in (320,390,768,1440):
                page.set_viewport_size({"width":width,"height":900})
                assert panel.evaluate("(e)=>e.scrollWidth<=e.clientWidth+2"),width
            page.set_viewport_size({"width":390,"height":900})
            img.scroll_into_view_if_needed();page.screenshot(path=str(evidence/"community-mobile.png"))
        else:
            expect(panel).not_to_contain_text("Private member description")
            expect(panel.get_by_role("button",name="Open Restricted Grow Room",exact=True)).to_have_count(0)
            assert page.evaluate("(id)=>fetch('/api/v1/publishing/posts/'+id+'/image/1').then(r=>r.status)",os.environ["SB14_POST"])==404
        assert not errors,errors
        report.append({"role":role.lower(),"access":"granted" if role=="MEMBER" else "denied","widths":[320,390,768,1440] if role=="MEMBER" else [390],"errors":errors})
        ctx.close()
    browser.close()
(evidence/"browser.json").write_text(json.dumps(report,indent=2)+"\n")
print("SB14 actual authenticated community browser passed")
