import json, os, pathlib
from playwright.sync_api import sync_playwright, expect
origin="https://shutterbud.420integrated.org"
target=os.environ["SB12_BROWSER_ENDPOINT"]
evidence=pathlib.Path(os.environ["SB12_BROWSER_EVIDENCE"])
report=[]
with sync_playwright() as p:
    browser=p.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP shutterbud.420integrated.org {target}, MAP * ~NOTFOUND"])
    for role in ("SELLER","BUYER","FOREIGN"):
        ctx=browser.new_context(ignore_https_errors=True,viewport={"width":390,"height":844})
        ctx.add_cookies([{"name":os.environ["SB12_BROWSER_COOKIE_NAME"],"value":os.environ["SB12_BROWSER_"+role],"url":origin,"secure":True,"httpOnly":True}])
        page=ctx.new_page()
        errors=[]
        page.on("pageerror",lambda error:errors.append(str(error)))
        page.goto(origin+"/account")
        panel=page.locator("#studio-panel")
        expect(panel).to_be_visible(timeout=30000)
        expect(page.locator("#studio-status")).to_contain_text("Studio refreshed",timeout=90000)
        if role=="SELLER":
            expect(panel).to_contain_text("Paid partnership: Fixture sponsor")
            expect(panel).to_contain_text("2 published")
        card=panel.get_by_role("heading",name="Subscriber article",exact=True).locator("..")
        card.get_by_role("button",name="Open subscriber content",exact=True).click()
        if role=="FOREIGN":
            expect(page.locator("#studio-status")).to_contain_text("unavailable or denied",timeout=30000)
            expect(card).not_to_contain_text("Private membership body")
        else:
            expect(card).to_contain_text("Private membership body, never organic",timeout=30000)
            image=card.get_by_alt_text("Premium creator photograph")
            expect(image).to_be_visible()
            page.wait_for_function("img => img.complete && img.naturalWidth > 0",arg=image.element_handle())
        for width in (320,390,768,1440):
            page.set_viewport_size({"width":width,"height":900})
            assert panel.evaluate("(el)=>el.scrollWidth <= el.clientWidth+2"),(role,width)
        assert not errors,errors
        report.append({"role":role,"widths":[320,390,768,1440],"authorization":"denied" if role=="FOREIGN" else "granted","errors":errors})
        ctx.close()
    browser.close()
(evidence/"browser.json").write_text(json.dumps(report,indent=2)+"\n")
print("SB12 actual authenticated Studio browser passed")
