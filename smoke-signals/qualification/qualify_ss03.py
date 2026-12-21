"""Real Chromium plus disposable 420ID/SmokeSignals HTTP and PostgreSQL."""
import json, os, time, io
from pathlib import Path
from PIL import Image
from playwright.sync_api import sync_playwright, expect

ORIGIN = "https://smokesignals.420integrated.org"
AUTH = "https://auth.420integrated.org"
HANDLE = os.environ["SS03_BROWSER_HANDLE"]
OUT = Path(os.environ["SS03_BROWSER_EVIDENCE"])
OUT.mkdir(parents=True, exist_ok=True)
endpoint = os.environ["SS03_BROWSER_ENDPOINT"]
assert endpoint.startswith("127.0.0.1:")
views = [(320,740),(360,800),(390,844),(768,1024),(1024,768),(1440,900)]
def button(page, name):
    return page.get_by_role("button", name=name, exact=True)
def status(page, value):
    expect(page.locator("#account-status")).to_contain_text(value)
def account(page):
    page.goto(ORIGIN+"/account.html#/me")
def wait_mail():
    path=Path(os.environ["SS03_BROWSER_MAILBOX"])
    for _ in range(100):
        if path.exists() and len(path.read_text())==43: return path.read_text()
        time.sleep(.05)
    raise AssertionError("verification email not delivered to private test mailbox")
def upload(page,kind):
    data=io.BytesIO();Image.new("RGB",(48,32),"#8c9b58").save(data,format="PNG")
    page.locator("#upload-"+kind).set_input_files({"name":kind+".png","mimeType":"image/png","buffer":data.getvalue()})
    button(page,"Upload "+kind).click()
    expect(page.get_by_alt_text("Profile "+kind)).to_be_visible()
    expect(button(page,"Upload "+kind)).to_be_visible()
def verify_public(page, public):
    page.goto(ORIGIN+"/account.html#/profile/"+HANDLE)
    if public:
        expect(page.get_by_role("heading",name="Browser profile <literal>")).to_be_visible()
    else:
        status(page,"Request unavailable (404)")
        expect(page.get_by_role("heading",name="Browser profile <literal>")).to_have_count(0)
def signon(page, consent=False):
    expect(page.locator("#sso-approve")).to_be_enabled()
    expect(page.locator("#sso-wallet-consent")).to_be_visible()
    expect(page.locator("#sso-wallet-consent")).not_to_be_checked()
    if consent: page.locator("#sso-wallet-consent").check()
    page.locator("#sso-approve").click()
    page.wait_for_url(ORIGIN+"/")
    account(page)
    status(page,"Signed in with 420ID")
def main():
    results=[];errors=[]
    with sync_playwright() as p:
        browser=p.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP smokesignals.420integrated.org {endpoint}, MAP auth.420integrated.org {endpoint}, MAP * ~NOTFOUND"])
        try:
            context=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},device_scale_factor=1,reduced_motion="reduce")
            page=context.new_page();page.on("pageerror",lambda e: errors.append(str(e)))
            cdp=context.new_cdp_session(page);cdp.send("WebAuthn.enable")
            cdp.send("WebAuthn.addVirtualAuthenticator",{"options":{"protocol":"ctap2","transport":"internal","hasResidentKey":True,"hasUserVerification":True,"isUserVerified":True,"automaticPresenceSimulation":True}})
            account(page);status(page,"Guest browsing")
            page.get_by_role("link",name="Sign in with email or passkey").click()
            page.wait_for_url(AUTH+"/sso/authorize?*")
            page.locator("#email").fill(os.environ["SS03_BROWSER_EMAIL"])
            button(page,"Send verification code").click()
            expect(page.locator("#secret")).to_be_visible()
            page.locator("#secret").fill(wait_mail())
            button(page,"Verify email").click()
            expect(page.locator("#signed-in")).to_contain_text("Signed in")
            page.locator("#register").click()
            expect(page.locator("#status")).to_contain_text("Passkey registered")
            signon(page,True)
            expect(page.get_by_text("420ID verifies no active wallet association.")).to_be_visible()
            page.locator("#field-handle").fill(HANDLE)
            page.locator("#field-displayName").fill("Browser profile <literal>")
            page.locator("#field-bio").fill("Private biography <img src=x onerror=alert(1)>")
            page.locator("#field-website").fill("https://example.org/profile")
            expect(page.locator("#field-public")).not_to_be_checked()
            button(page,"Save profile").click()
            expect(page.get_by_role("heading",name="Browser profile <literal>")).to_be_visible()
            expect(page.get_by_text("Private biography <img src=x onerror=alert(1)>")).to_be_visible()
            upload(page,"avatar");upload(page,"banner")
            guest=browser.new_context(ignore_https_errors=True);gpage=guest.new_page()
            verify_public(gpage,False)
            assert gpage.goto(ORIGIN+"/api/v1/profiles/"+HANDLE+"/avatar").status==404
            page.bring_to_front();account(page);expect(page.locator("#field-public")).to_be_visible()
            page.locator("#field-public").check();button(page,"Save profile").click()
            expect(page.locator("#field-public")).to_be_checked()
            expect(page.get_by_alt_text("Profile banner")).to_be_visible()
            verify_public(gpage,True)
            expect(gpage.get_by_alt_text("Profile avatar")).to_be_visible()
            gpage.get_by_role("link",name="Discover accounts").click()
            gpage.locator("#field-search").fill(HANDLE);button(gpage,"Search").click()
            expect(gpage.get_by_role("link",name="Open profile")).to_have_count(1)
            gpage.get_by_role("link",name="Open profile").click()
            expect(gpage.get_by_role("heading",name="Browser profile <literal>")).to_be_visible()
            gpage.go_back();expect(gpage.locator("#field-search")).to_be_visible()
            guest.close();page.bring_to_front()
            # Actual packaged responsive profile editor, including images and focus.
            for width,height in views:
                page.set_viewport_size({"width":width,"height":height})
                account(page)
                expect(page.get_by_role("heading",name="Edit profile")).to_be_visible()
                expect(page.get_by_alt_text("Profile avatar")).to_be_visible()
                expect(page.get_by_alt_text("Profile banner")).to_be_visible()
                assert page.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"), (width,height,page.locator("html").evaluate("(e)=>({scroll:e.scrollWidth,width:e.clientWidth})"))
                page.locator("img:visible").evaluate_all("(xs)=>Promise.all(xs.map(x=>x.decode()))")
                assert page.locator("img:visible").evaluate_all("(xs)=>xs.every(x=>x.complete&&x.naturalWidth>0)")
                page.keyboard.press("Tab");assert page.locator(":focus").count()==1
                filename=f"ss03-{width}x{height}.png";page.screenshot(path=str(OUT/filename),full_page=True)
                results.append({"viewport":[width,height],"status":"PASS","screenshot":filename})
            button(page,"Renew sign-in").click();page.wait_for_url(AUTH+"/sso/authorize?*")
            # Central source session is deliberately revoked before passkey login.
            expect(page.locator("#logout")).to_be_enabled();page.locator("#logout").click()
            expect(page.locator("#signed-in")).to_have_text("Signed out")
            page.locator("#login").click()
            expect(page.locator("#status")).to_contain_text("Signed in with passkey")
            signon(page,False)
            expect(page.get_by_text("Wallet-link status not shared.",exact=False)).to_be_visible()
            expect(page.get_by_role("heading",name="Browser profile <literal>")).to_be_visible()
            button(page,"Deactivate profile").click()
            expect(button(page,"Reactivate profile")).to_be_visible()
            expect(page.get_by_role("heading",name="Edit profile")).to_have_count(0)
            button(page,"Reactivate profile").click()
            expect(page.get_by_role("heading",name="Edit profile")).to_be_visible()
            expect(page.locator("#field-public")).not_to_be_checked()
            page.once("dialog",lambda d:d.accept());button(page,"Delete profile").click()
            status(page,"Request unavailable (403)")
            expect(page.get_by_role("heading",name="Edit profile")).to_have_count(0)
            button(page,"Sign out").click();status(page,"Guest browsing")
            assert not errors,errors
            context.close()
        finally: browser.close()
    (OUT/"browser.json").write_text(json.dumps({"viewports":results,"email":True,"virtual_passkey":True,"wallet_consent":True,"media":True,"privacy":True,"discovery":True,"renewal":True,"lifecycle":True,"logout":True,"actual_http":True},indent=2)+"\n")
if __name__=="__main__":main()
