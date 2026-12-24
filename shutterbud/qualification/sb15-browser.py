import json,os,pathlib
from playwright.sync_api import sync_playwright,expect
origin="https://shutterbud.420integrated.org"
evidence=pathlib.Path(os.environ["SB15_BROWSER_EVIDENCE"])
target=os.environ["SB15_BROWSER_ENDPOINT"]
report=[]
with sync_playwright() as p:
    browser=p.chromium.launch(args=["--no-proxy-server","--use-fake-ui-for-media-stream","--use-fake-device-for-media-stream",f"--host-resolver-rules=MAP shutterbud.420integrated.org {target}, MAP * ~NOTFOUND"])
    for role in ("HOST","VIEWER"):
        ctx=browser.new_context(ignore_https_errors=True,viewport={"width":390,"height":900})
        ctx.add_cookies([{"name":os.environ["SB15_BROWSER_COOKIE_NAME"],"value":os.environ["SB15_BROWSER_"+role],"url":origin,"secure":True,"httpOnly":True}])
        if role=="HOST":ctx.grant_permissions(["camera","microphone"],origin=origin)
        page=ctx.new_page();errors=[]
        page.on("pageerror",lambda e:errors.append(str(e)))
        page.goto(origin+"/account")
        panel=page.locator("#live-panel")
        expect(panel).to_be_visible(timeout=30000)
        panel.get_by_role("button",name="Open Actual live fixture",exact=True).click(timeout=30000)
        expect(page.locator("#live-room-title")).to_have_text("Actual live fixture")
        if role=="HOST":
            expect(page.locator("#live-host")).to_be_visible()
            page.get_by_label("Media session grant").fill(os.environ["SB15_BROWSER_TOKEN"])
            page.get_by_role("button",name="Start or resume camera broadcast").click()
            expect(page.locator("#live-status")).to_contain_text("segment 3 accepted",timeout=50000)
            page.get_by_role("button",name="Pause camera").click()
            expect(page.locator("#live-status")).to_contain_text("Camera paused")
        else:
            expect(page.locator("#live-host")).to_be_hidden()
            page.get_by_role("button",name="Play stream or replay").click()
            page.wait_for_function("()=>document.querySelector('#live-video').videoWidth>0",timeout=30000)
            page.get_by_label("Chat message").fill("Browser viewer")
            page.get_by_role("button",name="Send chat",exact=True).click()
            expect(page.locator("#live-chat")).to_contain_text("Browser viewer",timeout=20000)
        for width in (320,390,768,1440):
            page.set_viewport_size({"width":width,"height":900})
            assert panel.evaluate("(e)=>e.scrollWidth<=e.clientWidth+2"),(role,width)
        page.set_viewport_size({"width":390,"height":900})
        page.locator("#live-room-title").scroll_into_view_if_needed()
        page.screenshot(path=str(evidence/(role.lower()+"-mobile.png")))
        assert not errors,errors
        report.append({"role":role.lower(),"widths":[320,390,768,1440],"errors":errors,"camera_segment":role=="HOST","playback_chat":role=="VIEWER"})
        ctx.close()
    browser.close()
(evidence/"browser.json").write_text(json.dumps(report,indent=2)+"\n")
print("SB15 actual authenticated Chromium capture, playback and chat PASS")
