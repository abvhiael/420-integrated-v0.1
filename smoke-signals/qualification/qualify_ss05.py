"""Actual two-account Chromium/420ID/SmokeSignals/PostgreSQL qualification."""
import json, os, time
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
ORIGIN="https://smokesignals.420integrated.org"
AUTH="https://auth.420integrated.org"
OUT=Path(os.environ["SS05_BROWSER_EVIDENCE"]);OUT.mkdir(parents=True,exist_ok=True)
endpoint=os.environ["SS05_BROWSER_ENDPOINT"];assert endpoint.startswith("127.0.0.1:")
views=[(320,740),(360,800),(390,844),(768,1024),(1024,768),(1440,900)]
def button(p,name):return p.get_by_role("button",name=name,exact=True)
def social(p,route):p.goto(ORIGIN+"/social.html#/"+route)
def sign_in(p,suffix="",public=True):
    mailbox=Path(os.environ["SS05_BROWSER_MAILBOX"]);mailbox.unlink(missing_ok=True)
    p.goto(ORIGIN+"/account.html#/me")
    p.get_by_role("link",name="Sign in with email or passkey").click()
    p.wait_for_url(AUTH+"/sso/authorize?*")
    p.locator("#email").fill(os.environ["SS05_BROWSER_EMAIL"+suffix]);button(p,"Send verification code").click()
    expect(p.locator("#secret")).to_be_visible()
    for _ in range(100):
        if mailbox.exists() and len(mailbox.read_text())==43:break
        time.sleep(.05)
    p.locator("#secret").fill(mailbox.read_text());button(p,"Verify email").click()
    expect(p.locator("#signed-in")).to_contain_text("Signed in")
    expect(p.locator("#sso-approve")).to_be_enabled();p.locator("#sso-approve").click()
    p.wait_for_url(ORIGIN+"/");p.goto(ORIGIN+"/account.html#/me")
    p.locator("#field-handle").fill(os.environ["SS05_BROWSER_HANDLE"+suffix])
    p.locator("#field-displayName").fill("Social fixture "+(suffix or "1"))
    p.locator("#field-public").set_checked(public);button(p,"Save profile").click()
    expect(p.get_by_role("heading",name="Social fixture "+(suffix or "1"))).to_be_visible()
def command(p,name):
    with p.expect_response(lambda r:r.url==ORIGIN+"/api/v1/social/commands" and r.request.method=="POST") as rr:button(p,name).click()
    assert rr.value.status==200,rr.value.status
    assert rr.value.json()["applied"] is True
def main():
    errors=[];results=[]
    ha=os.environ["SS05_BROWSER_HANDLE"];hb=os.environ["SS05_BROWSER_HANDLE2"]
    with sync_playwright() as pw:
        browser=pw.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP smokesignals.420integrated.org {endpoint}, MAP auth.420integrated.org {endpoint}, MAP * ~NOTFOUND"])
        try:
            ca=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce",device_scale_factor=1)
            a=ca.new_page();a.on("pageerror",lambda e:errors.append(str(e)));sign_in(a,public=False)
            cb=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce",device_scale_factor=1)
            b=cb.new_page();b.on("pageerror",lambda e:errors.append(str(e)));sign_in(b,"2")
            social(b,"find");b.locator("#social-handle").fill(ha);button(b,"Find account").click()
            expect(button(b,"Request follow")).to_be_visible();command(b,"Request follow");expect(button(b,"Cancel request")).to_be_visible()
            a.bring_to_front();social(a,"requests");expect(a.get_by_text("@"+hb+" · public",exact=True)).to_be_visible()
            command(a,"Accept");expect(a.get_by_text("No entries.",exact=True)).to_be_visible()
            social(a,"followers");expect(a.get_by_text("@"+hb+" · public",exact=True)).to_be_visible()
            # Publish while the account is private: accepted follower only.
            a.goto(ORIGIN+"/signals.html#/new");a.locator("#text-1").fill("Smoke #garden and flowers")
            a.locator("#audience").select_option("public");button(a,"Save draft").click();expect(button(a,"Publish saved draft")).to_be_visible()
            button(a,"Publish saved draft").click();expect(button(a,"Pin to profile")).to_be_enabled();saved=a.url
            command(a,"Pin to profile");expect(button(a,"Unpin")).to_be_visible()
            b.bring_to_front();b.goto(saved);expect(button(b,"Like")).to_be_visible()
            command(b,"Like");expect(button(b,"Unlike")).to_be_visible()
            command(b,"Repost");expect(button(b,"Undo repost")).to_be_visible()
            command(b,"Bookmark");expect(button(b,"Remove bookmark")).to_be_visible()
            expect(b.get_by_text("1 likes · 1 reposts · 0 quotes · 0 replies",exact=True)).to_be_visible()
            social(b,"bookmarks");expect(b.get_by_text("Smoke #garden and flowers",exact=True)).to_be_visible()
            social(b,"profile/"+ha+"/pinned");expect(b.get_by_text("Smoke #garden and flowers",exact=True)).to_be_visible()
            b.goto(saved);expect(b.get_by_role("link",name="Quote signal",exact=True)).to_be_visible()
            b.get_by_role("link",name="Quote signal",exact=True).click();expect(b.get_by_text("Quoting @"+ha,exact=True)).to_be_visible()
            b.locator("#text-1").fill("My quoted commentary");b.locator("#audience").select_option("public")
            button(b,"Save draft").click();expect(button(b,"Publish saved draft")).to_be_visible()
            button(b,"Publish saved draft").click();expect(button(b,"Like")).to_be_visible();quoted=b.url
            expect(b.get_by_role("link",name="Quoted signal",exact=True)).to_be_visible()
            social(b,"terms");b.locator("#mute-kind").select_option("hashtag");b.locator("#mute-term").fill("#GARDEN")
            command(b,"Add muted term");expect(b.get_by_text("hashtag · garden",exact=True)).to_be_visible()
            b.goto(ORIGIN+"/signals.html#/public");expect(b.get_by_role("heading",name="Published signals",exact=True)).to_be_visible()
            expect(b.get_by_text("Smoke #garden and flowers",exact=True)).to_have_count(0)
            social(b,"terms");command(b,"Remove muted term");expect(b.get_by_text("No entries.",exact=True)).to_be_visible()
            social(b,"following");expect(b.get_by_text("@"+ha+" · private",exact=True)).to_be_visible()
            for w,h in views:
                b.set_viewport_size({"width":w,"height":h});social(b,"following")
                expect(b.get_by_text("@"+ha+" · private",exact=True)).to_be_visible()
                assert b.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),(w,h)
                n=f"ss05-{w}x{h}.png";b.screenshot(path=str(OUT/n),full_page=True);results.append({"viewport":[w,h],"status":"PASS","screenshot":n})
            a.bring_to_front();social(a,"member/"+hb);expect(button(a,"Block")).to_be_visible()
            a.once("dialog",lambda d:d.accept());command(a,"Block")
            expect(button(a,"Unblock")).to_be_visible()
            b.bring_to_front();b.goto(saved);expect(b.locator("#publishing-status")).to_contain_text("Request unavailable (404)")
            social(b,"bookmarks");expect(b.get_by_text("No entries.",exact=True)).to_be_visible()
            social(b,"member/"+ha);expect(b.locator("#social-status")).to_contain_text("Request unavailable (404)")
            guest=browser.new_context(ignore_https_errors=True);g=guest.new_page();g.goto(quoted)
            expect(g.locator("#publishing-status")).to_contain_text("Request unavailable (404)")
            guest.close();a.bring_to_front();social(a,"blocks");command(a,"Unblock");expect(a.get_by_text("No entries.",exact=True)).to_be_visible()
            b.bring_to_front();b.goto(saved);expect(b.locator("#publishing-status")).to_contain_text("Request unavailable (404)")
            assert not errors,errors
            ca.close();cb.close()
        finally:browser.close()
    (OUT/"browser.json").write_text(json.dumps({"viewports":results,"two_actual_accounts":True,"private_follow_accept":True,"authoritative_counts":True,"bookmark":True,"repost":True,"quote":True,"pin":True,"muted_terms":True,"block":True,"unblock_no_restoration":True},indent=2)+"\n")
if __name__=="__main__":main()
