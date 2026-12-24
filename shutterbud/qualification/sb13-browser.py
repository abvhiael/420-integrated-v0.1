import json, os, pathlib
from playwright.sync_api import sync_playwright, expect

origin="https://shutterbud.420integrated.org"
target=os.environ["SB13_BROWSER_ENDPOINT"]
evidence=pathlib.Path(os.environ["SB13_BROWSER_EVIDENCE"])
report=[]
with sync_playwright() as p:
    browser=p.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP shutterbud.420integrated.org {target}, MAP * ~NOTFOUND"])
    def session(role):
        ctx=browser.new_context(ignore_https_errors=True,viewport={"width":320,"height":850},accept_downloads=True)
        ctx.add_cookies([{"name":os.environ["SB13_BROWSER_COOKIE_NAME"],"value":os.environ["SB13_BROWSER_"+role],"url":origin,"secure":True,"httpOnly":True}])
        return ctx
    ctx=session("OWNER");page=ctx.new_page();errors=[]
    page.on("pageerror",lambda error:errors.append(str(error)))
    page.goto(origin+"/account")
    panel=page.locator("#darkroom-panel");expect(panel).to_be_visible(timeout=30000)
    expect(page.locator("#darkroom-status")).to_contain_text("Import an original",timeout=30000)
    drafts=page.get_by_label("Recover a saved draft")
    drafts.select_option(os.environ["SB13_PHOTO"])
    expect(page.locator("#darkroom-status")).to_contain_text("Saved draft recovered")
    expect(page.get_by_label("Crop left (%)")).to_have_value("25")
    crop=page.get_by_label("Crop width (%)");expect(crop).to_have_value("50")
    crop.focus();crop.press("ArrowUp");expect(crop).to_have_value("50.01")
    page.get_by_label("Film stock preset").select_option("silver")
    page.get_by_label("Photographic frame").select_option("instant")
    page.get_by_role("button",name="Render and save changes").click()
    expect(page.locator("#darkroom-status")).to_contain_text("Original preserved",timeout=40000)
    im=panel.get_by_alt_text("Saved photograph with current Darkroom recipe")
    expect(im).to_be_visible()
    page.wait_for_function("img => img.complete && img.naturalWidth > 0",arg=im.element_handle())
    for width in (320,390,768,1440):
        page.set_viewport_size({"width":width,"height":900})
        assert panel.evaluate("(e)=>e.scrollWidth<=e.clientWidth"),("photo",width)
        assert page.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),("document",width)
        assert page.get_by_role("button",name="Render and save changes").evaluate("(e)=>e.getBoundingClientRect().height>=44")
    page.set_viewport_size({"width":320,"height":900});panel.scroll_into_view_if_needed()
    page.screenshot(path=str(evidence/"photo-mobile.png"))
    page.reload();expect(page.locator("#darkroom-status")).to_contain_text("Import an original",timeout=30000)
    drafts.select_option(os.environ["SB13_PHOTO"]);expect(page.locator("#darkroom-status")).to_contain_text("Saved draft recovered")
    expect(page.get_by_label("Film stock preset")).to_have_value("silver")
    expect(page.get_by_label("Crop width (%)")).to_have_value("50.01")
    with page.expect_download() as downloaded:
        page.get_by_role("link",name="Download original").click()
    assert downloaded.value.suggested_filename.endswith(".png")
    drafts.select_option(os.environ["SB13_VIDEO"]);expect(page.locator("#darkroom-status")).to_contain_text("Saved draft recovered")
    expect(page.get_by_label("Trim start (seconds)")).to_have_value("1")
    expect(page.get_by_label("Trim end (seconds)")).to_have_value("3")
    page.get_by_label("Cover time (seconds)").fill("1.5")
    page.get_by_role("button",name="Render and save changes").click()
    expect(page.locator("#darkroom-status")).to_contain_text("Original preserved",timeout=40000)
    expect(panel.get_by_alt_text("Selected video cover")).to_be_visible()
    page.wait_for_function("img=>img.complete&&img.naturalWidth>0",arg=panel.get_by_alt_text("Selected video cover").element_handle())
    assert panel.locator("video track").count()==1
    for width in (320,390,768,1440):
        page.set_viewport_size({"width":width,"height":900})
        assert panel.evaluate("(e)=>e.scrollWidth<=e.clientWidth"),("video",width)
        assert page.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),("document",width)
    page.set_viewport_size({"width":390,"height":900});panel.locator("video").scroll_into_view_if_needed()
    page.screenshot(path=str(evidence/"video-mobile.png"))
    assert not errors,errors
    report.append({"role":"owner","widths":[320,390,768,1440],"photo_edit":True,"keyboard":True,"draft_recovered":True,"original_download":True,"video_trim_cover":True,"caption_track":True,"errors":errors})
    ctx.close()
    ctx=session("FOREIGN");page=ctx.new_page();page.goto(origin+"/account")
    expect(page.locator("#darkroom-status")).to_contain_text("Import an original",timeout=30000)
    assert page.locator("#darkroom-drafts option").count()==1
    assert page.evaluate("(id)=>fetch('/api/v1/darkroom/'+id+'/source').then(r=>r.status)",os.environ["SB13_PHOTO"])==404
    report.append({"role":"foreign","private_draft_access":"denied"})
    ctx.close();browser.close()
(evidence/"browser.json").write_text(json.dumps(report,indent=2)+"\n")
print("SB13 authenticated Darkroom mobile editing passed")
