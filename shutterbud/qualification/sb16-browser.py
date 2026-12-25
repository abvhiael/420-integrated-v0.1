import json,os,pathlib
from playwright.sync_api import sync_playwright,expect
origin="https://shutterbud.420integrated.org"
out=pathlib.Path(os.environ["SB16_BROWSER_EVIDENCE"])
report=[]
with sync_playwright() as p:
    browser=p.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP shutterbud.420integrated.org {os.environ['SB16_BROWSER_ENDPOINT']}, MAP * ~NOTFOUND"])
    for role in ("OWNER","REVIEWER","FOREIGN"):
        ctx=browser.new_context(ignore_https_errors=True,viewport={"width":390,"height":900})
        ctx.add_cookies([{"name":os.environ["SB16_BROWSER_COOKIE_NAME"],"value":os.environ["SB16_BROWSER_"+role],"url":origin,"secure":True,"httpOnly":True}])
        page=ctx.new_page();errors=[]
        page.on("pageerror",lambda e:errors.append(str(e)))
        page.goto(origin+"/account")
        panel=page.locator("#safety-panel")
        expect(panel).to_be_visible(timeout=30000)
        expect(page.locator("#safety-status")).to_contain_text("Safety records refreshed",timeout=30000)
        if role=="REVIEWER":
            expect(page.locator("#safety-queue")).to_be_visible()
            expect(panel).to_contain_text("Private report detail sentinel <img id=\"sb19-injected\" src=\"x\" onerror=\"window.__sb19XSS=1\">")
            expect(panel.get_by_role("button",name="restore",exact=True)).to_be_visible()
        else:
            expect(page.locator("#safety-queue")).to_be_hidden()
            expect(panel).not_to_contain_text("Private report detail sentinel")
            if role=="OWNER":expect(page.locator("#safety-cases")).to_contain_text("appealed")
        expect(page.locator("#sb19-injected")).to_have_count(0)
        assert page.evaluate("typeof window.__sb19XSS === 'undefined'"),role
        for width in (320,390,768,1440):
            page.set_viewport_size({"width":width,"height":900})
            assert panel.evaluate("(e)=>e.scrollWidth<=e.clientWidth+2"),(role,width)
        page.set_viewport_size({"width":390,"height":900})
        panel.scroll_into_view_if_needed()
        page.screenshot(path=str(out/(role.lower()+"-mobile.png")))
        assert not errors,errors
        report.append({"role":role.lower(),"widths":[320,390,768,1440],"errors":errors,"moderator":role=="REVIEWER"})
        ctx.close()
    browser.close()
(out/"browser.json").write_text(json.dumps(report,indent=2)+"\n")
print("SB16 actual authenticated moderation browser PASS")
print("SB19 stored XSS and role visibility PASS")
