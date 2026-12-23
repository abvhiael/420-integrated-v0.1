"""Actual two-account Chromium/420ID/SmokeSignals/PostgreSQL qualification."""
import json, os, time
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
ORIGIN="https://smokesignals.420integrated.org"
AUTH="https://auth.420integrated.org"
OUT=Path(os.environ["SS06_BROWSER_EVIDENCE"]);OUT.mkdir(parents=True,exist_ok=True)
endpoint=os.environ["SS06_BROWSER_ENDPOINT"];assert endpoint.startswith("127.0.0.1:")
views=[(320,740),(360,800),(390,844),(768,1024),(1024,768),(1440,900)]
def button(p,name):return p.get_by_role("button",name=name,exact=True)
def social(p,route):p.goto(ORIGIN+"/social.html#/"+route)
def sign_in(p,suffix="",public=True):
    mailbox=Path(os.environ["SS06_BROWSER_MAILBOX"]);mailbox.unlink(missing_ok=True)
    p.goto(ORIGIN+"/account.html#/me")
    p.get_by_role("link",name="Sign in with email or passkey").click()
    p.wait_for_url(AUTH+"/sso/authorize?*")
    p.locator("#email").fill(os.environ["SS06_BROWSER_EMAIL"+suffix]);button(p,"Send verification code").click()
    expect(p.locator("#secret")).to_be_visible()
    for _ in range(100):
        if mailbox.exists() and len(mailbox.read_text())==43:break
        time.sleep(.05)
    p.locator("#secret").fill(mailbox.read_text());button(p,"Verify email").click()
    expect(p.locator("#signed-in")).to_contain_text("Signed in")
    expect(p.locator("#sso-approve")).to_be_enabled();p.locator("#sso-approve").click()
    p.wait_for_url(ORIGIN+"/");p.goto(ORIGIN+"/account.html#/me")
    p.locator("#field-handle").fill(os.environ["SS06_BROWSER_HANDLE"+suffix])
    p.locator("#field-displayName").fill("Social fixture "+(suffix or "1"))
    p.locator("#field-public").set_checked(public);button(p,"Save profile").click()
    expect(p.get_by_role("heading",name="Social fixture "+(suffix or "1"))).to_be_visible()
def publish(p,body):
    return p.evaluate("""async body=>{
      async function send(c){const r=await fetch('/api/v1/signals/commands',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({...c,commandId:crypto.randomUUID()})});if(!r.ok)throw Error('command '+r.status);return r.json();}
      const draft=await send({action:'create',audience:'public',parts:[body]});return send({action:'publish',id:draft.id,revision:draft.revision});
    }""",body)
def main():
    results=[];errors=[]
    with sync_playwright() as pw:
        browser=pw.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP smokesignals.420integrated.org {endpoint}, MAP auth.420integrated.org {endpoint}, MAP * ~NOTFOUND"])
        try:
            ca=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce",device_scale_factor=1)
            a=ca.new_page();a.on("pageerror",lambda e:errors.append(str(e)));sign_in(a)
            a.goto(ORIGIN+"/index.html#/home?feed=latest")
            expect(a.locator("#connection")).to_contain_text("Connected")
            first=publish(a,"Live refresh #garden")
            expect(a.locator(".live-results").get_by_text("Live refresh #garden",exact=True)).to_be_visible(timeout=16000)
            for i in range(18):publish(a,f"Page fixture {i:02d} #garden")
            cb=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce",device_scale_factor=1)
            b=cb.new_page();b.on("pageerror",lambda e:errors.append(str(e)));sign_in(b,"2")
            b.goto(ORIGIN+"/index.html#/home?feed=latest")
            expect(b.locator("#connection")).to_contain_text("Connected")
            publish(b,"Second author #garden");publish(b,"Second author extra #garden")
            a.bring_to_front();a.reload();expect(a.locator(".live-results article")).to_have_count(20,timeout=20000)
            expect(button(a,"Load more")).to_be_enabled();button(a,"Load more").click()
            expect(a.locator(".live-results article")).to_have_count(21,timeout=20000)
            ids=a.locator(".live-results article").evaluate_all("(xs)=>xs.map(x=>x.dataset.signalId)")
            assert len(ids)==len(set(ids))==21 and first["id"] in ids
            b.bring_to_front();b.goto(ORIGIN+"/index.html#/explore?q=%23garden")
            expect(b.locator(".live-results").get_by_text("Second author #garden",exact=True)).to_be_visible(timeout=16000)
            b.locator("#search-text").fill("Second author");b.get_by_role("button",name="Search",exact=True).click()
            expect(b.locator(".live-results").get_by_text("Second author #garden",exact=True)).to_be_visible(timeout=16000)
            b.goto(ORIGIN+"/index.html#/alerts")
            expect(b.get_by_role("heading",name="Notification preferences")).to_be_visible()
            checkbox=b.get_by_label("mention / in_app",exact=True);checkbox.check();expect(checkbox).to_be_checked()
            # Confirm the preference persisted through the real authenticated API
            # before publishing, then observe the inbox without manual refresh.
            for _ in range(40):
                prefs=b.evaluate("async()=>await (await fetch('/api/v1/notifications/preferences')).json()")
                if any(x["kind"]=="mention" and x["channel"]=="in_app" and x["enabled"] for x in prefs):break
                time.sleep(.1)
            else:raise AssertionError("notification preference not persisted")
            # Keep the recipient page foreground; publish in the other context.
            publish(a,"Live mention @"+os.environ["SS06_BROWSER_HANDLE2"])
            b.bring_to_front()
            notice=b.get_by_role("link",name=os.environ["SS06_BROWSER_HANDLE"]+" mentioned you",exact=True)
            expect(notice).to_be_visible(timeout=16000)
            b.get_by_role("button",name="Mark read",exact=True).click()
            expect(b.get_by_role("button",name="Mark read",exact=True)).to_have_count(0)
            cb.set_offline(True);expect(notice).to_have_count(0,timeout=16000)
            cb.set_offline(False);expect(notice).to_be_visible(timeout=16000)
            b.goto(ORIGIN+"/index.html#/home?feed=latest")
            expect(b.locator("#connection")).to_contain_text("Connected")
            result=b.evaluate("""async handle=>{const r=await fetch('/api/v1/social/commands',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:JSON.stringify({action:'block',handle,commandId:crypto.randomUUID()})});return r.status;}""",os.environ["SS06_BROWSER_HANDLE"])
            assert result==200
            expect(b.locator(".live-results article")).to_have_count(2,timeout=16000)
            for width,height in views:
                b.set_viewport_size({"width":width,"height":height})
                b.goto(ORIGIN+"/index.html#/home?feed=latest")
                expect(b.locator(".live-results article")).to_have_count(2)
                assert b.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),(width,height)
                name=f"ss18-{width}x{height}.png";b.screenshot(path=str(OUT/name),full_page=True)
                results.append({"viewport":[width,height],"status":"PASS","screenshot":name})
            b.goto(ORIGIN+"/index.html#/alerts");expect(b.get_by_role("heading",name="Notification preferences")).to_be_visible();expect(notice).to_have_count(0)
            assert not errors,errors
            ca.close();cb.close()
        finally:browser.close()
    (OUT/"browser.json").write_text(json.dumps({"viewports":results,"actual_http":True,"live_feed":True,"pagination":True,"search":True,"live_notifications":True,"notification_read":True,"offline_privacy":True,"block_live_refresh":True},indent=2)+"\n")
if __name__=="__main__":main()
