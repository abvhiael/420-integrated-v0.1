"""Real Chromium, actual 420ID HTTP/SSO and PostgreSQL publishing."""
import datetime, json, os, time
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

ORIGIN="https://smokesignals.420integrated.org"
AUTH="https://auth.420integrated.org"
OUT=Path(os.environ["SS04_BROWSER_EVIDENCE"])
OUT.mkdir(parents=True,exist_ok=True)
endpoint=os.environ["SS04_BROWSER_ENDPOINT"]
assert endpoint.startswith("127.0.0.1:")
views=[(320,740),(360,800),(390,844),(768,1024),(1024,768),(1440,900)]
def button(page,name): return page.get_by_role("button",name=name,exact=True)
def status(page,text): expect(page.locator("#publishing-status")).to_contain_text(text)
def mail():
    path=Path(os.environ["SS04_BROWSER_MAILBOX"])
    for _ in range(100):
        if path.exists() and len(path.read_text())==43: return path.read_text()
        time.sleep(.05)
    raise AssertionError("private test mailbox not delivered")
def field(page,i=1): return page.locator("#text-"+str(i))
def card(page): return page.locator("article.signal-card").first
def sign_in(page):
    page.goto(ORIGIN+"/account.html#/me")
    expect(page.get_by_role("link",name="Sign in with email or passkey")).to_be_visible()
    page.get_by_role("link",name="Sign in with email or passkey").click()
    page.wait_for_url(AUTH+"/sso/authorize?*")
    page.locator("#email").fill(os.environ["SS04_BROWSER_EMAIL"])
    button(page,"Send verification code").click()
    expect(page.locator("#secret")).to_be_visible()
    page.locator("#secret").fill(mail());button(page,"Verify email").click()
    expect(page.locator("#signed-in")).to_contain_text("Signed in")
    expect(page.locator("#sso-approve")).to_be_enabled();page.locator("#sso-approve").click()
    page.wait_for_url(ORIGIN+"/")
    page.goto(ORIGIN+"/account.html#/me")
    page.locator("#field-handle").fill(os.environ["SS04_BROWSER_HANDLE"])
    page.locator("#field-displayName").fill("Publication browser fixture")
    page.locator("#field-public").check();button(page,"Save profile").click()
    expect(page.get_by_role("heading",name="Publication browser fixture")).to_be_visible()
def main():
    results=[];errors=[]
    with sync_playwright() as p:
        browser=p.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP smokesignals.420integrated.org {endpoint}, MAP auth.420integrated.org {endpoint}, MAP * ~NOTFOUND"])
        try:
            context=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},device_scale_factor=1,reduced_motion="reduce")
            page=context.new_page();page.on("pageerror",lambda e:errors.append(str(e)))
            dialogs=[]
            if os.environ.get("SS17_BROWSER_SECURITY_ONLY")=="1":
                page.on("dialog",lambda d:(dialogs.append(d.message),d.dismiss()))
            sign_in(page)
            # Actual shell link into the real publishing workspace.
            if os.environ.get("SS17_BROWSER_SECURITY_ONLY")=="1":
                # The current home feed no longer carries the SS04 promotional link.
                # Exercise the actual published compose route, not the obsolete link.
                page.goto(ORIGIN+"/signals.html#/new")
            else:
                page.goto(ORIGIN+"/index.html#/home")
                page.get_by_role("link",name="Open signal publishing").click()
            expect(page.get_by_role("heading",name="Compose signal")).to_be_visible()
            first="Hello #日本語 @friend_1 🌿 https://example.org/path <img src=x onerror=alert(1)>"
            field(page).fill("🌿"*421)
            expect(page.locator("output").first).to_have_text("421 / 420")
            field(page).fill(first)
            button(page,"Add thread part").click()
            field(page,2).fill("Part two — Unicode")
            page.locator("#audience").select_option("public")
            button(page,"Save draft").click()
            expect(button(page,"Publish saved draft")).to_be_visible()
            saved=page.url;assert "#/signal/" in saved
            page.reload();expect(field(page)).to_have_value(first)
            expect(field(page,2)).to_have_value("Part two — Unicode")
            expect(card(page)).to_contain_text("draft")
            page.get_by_role("link",name="My signals and drafts").click()
            expect(page.get_by_role("heading",name="Saved signals and drafts")).to_be_visible()
            page.get_by_role("link",name="Open signal or draft").click()
            expect(button(page,"Publish saved draft")).to_be_visible()
            assert page.url==saved
            button(page,"Publish saved draft").click()
            expect(card(page)).to_contain_text("published")
            expect(card(page).locator(".signal-text").first).to_have_text(first)
            expect(card(page).locator("img")).to_have_count(0)
            expect(card(page).get_by_role("link",name="https://example.org/path")).to_have_attribute("href","https://example.org/path")
            expect(card(page).get_by_text("#日本語",exact=True)).to_be_visible()
            expect(card(page).get_by_role("link",name="@friend_1")).to_have_attribute("href","account.html#/profile/friend_1")
            expect(card(page).get_by_role("link",name="Signal 2 of 2")).to_be_visible()
            if os.environ.get("SS17_BROWSER_SECURITY_ONLY")=="1":
                guest=browser.new_context(ignore_https_errors=True);gpage=guest.new_page()
                gpage.on("dialog",lambda d:(dialogs.append(d.message),d.dismiss()))
                response=gpage.goto(saved)
                assert response is not None and "script-src 'self'" in response.headers.get("content-security-policy","")
                expect(card(gpage).locator(".signal-text").first).to_have_text(first)
                expect(card(gpage).locator("img,script")).to_have_count(0)
                expect(gpage.get_by_role("heading",name="Edit signal")).to_have_count(0)
                assert not dialogs and not errors,(dialogs,errors)
                guest.close();context.close()
                (OUT/"browser.json").write_text(json.dumps({"actual_http":True,"stored_xss_text_only":True,"csp":True,"guest_no_owner_editor":True,"dialogs":0},indent=2)+"\n")
                return
            field(page).fill("Edited "+first);button(page,"Save changes").click()
            expect(card(page).locator(".signal-text").first).to_have_text("Edited "+first)
            button(page,"Show edit history").click()
            expect(page.get_by_role("heading",name="Edit history")).to_be_visible()
            expect(page.locator(".signal-history").get_by_text(first,exact=True).first).to_be_visible()
            # Six viewports on actual responsive editor, with untrusted text and
            # real stored thread data. No CSS/JS CSP bypass.
            for width,height in views:
                page.set_viewport_size({"width":width,"height":height})
                page.goto(saved)
                expect(page.get_by_role("heading",name="Edit signal")).to_be_visible()
                expect(card(page).locator(".signal-text").first).to_have_text("Edited "+first)
                assert page.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),(width,height)
                page.locator("img:visible").evaluate_all("(xs)=>Promise.all(xs.map(x=>x.decode()))")
                page.get_by_role("link",name="Published signals",exact=True).focus()
                expect(page.get_by_role("link",name="Published signals",exact=True)).to_be_focused()
                page.keyboard.press("Tab")
                expect(page.get_by_role("link",name="My signals and drafts",exact=True)).to_be_focused()
                name=f"ss04-{width}x{height}.png";page.screenshot(path=str(OUT/name),full_page=True)
                results.append({"viewport":[width,height],"status":"PASS","screenshot":name})
            # Guest can read the public share link, not the owner editor/history.
            guest=browser.new_context(ignore_https_errors=True);gpage=guest.new_page()
            gpage.goto(saved+"/2");expect(card(gpage).locator(".signal-text").first).to_have_text("Edited "+first)
            expect(gpage.get_by_role("heading",name="Edit signal")).to_have_count(0)
            # Navigate through Chromium, which owns the disposable host mapping.
            # APIRequestContext uses independent DNS and cannot reach this fixture.
            history_response=gpage.goto(ORIGIN+"/api/v1/signals/"+saved.split("/")[-1]+"/history")
            assert history_response is not None and history_response.status==401
            guest.close();page.bring_to_front();page.goto(saved)
            expect(card(page).get_by_role("link",name="Reply to part 2")).to_be_visible()
            card(page).get_by_role("link",name="Reply to part 2").click()
            expect(page.get_by_text("Replying to",exact=False)).to_be_visible()
            field(page).fill("Nested conversation");page.locator("#audience").select_option("public");button(page,"Save draft").click()
            expect(button(page,"Publish saved draft")).to_be_visible()
            button(page,"Publish saved draft").click();expect(card(page)).to_contain_text("published")
            replyURL=page.url
            card(page).get_by_role("link",name="Parent signal").click()
            page.wait_for_url(saved+"/2")
            # The old reply card also contains "Nested conversation". Wait for
            # the actual parent editor and its separate loaded reply list.
            expect(card(page).locator(".signal-text").first).to_have_text("Edited "+first)
            expect(field(page)).to_have_value("Edited "+first)
            expect(page.get_by_role("heading",name="Replies",exact=True)).to_be_visible()
            expect(page.locator("article.signal-card").nth(1).get_by_text("Nested conversation",exact=True)).to_be_visible()
            # Owner edits audience; assert both command and authoritative response.
            expect(button(page,"Save changes")).to_be_enabled()
            page.locator("#audience").select_option("private")
            expect(page.locator("#audience")).to_have_value("private")
            with page.expect_response(lambda r:r.url==ORIGIN+"/api/v1/signals/commands" and r.request.method=="POST") as saved_response:
                button(page,"Save changes").click()
            response=saved_response.value
            payload=response.request.post_data_json
            assert payload["id"]==saved.split("/")[-1] and payload["action"]=="edit" and payload["audience"]=="private",payload
            assert response.status==200,response.status
            committed=response.json()
            assert committed["id"]==payload["id"] and committed["audience"]=="private" and committed["revision"]==payload["revision"]+1,committed
            expect(card(page).locator(".signal-meta")).to_contain_text("published · private")
            expect(page.locator("#audience")).to_have_value("private")
            page.reload()
            expect(card(page).locator(".signal-meta")).to_contain_text("published · private")
            guest=browser.new_context(ignore_https_errors=True);gpage=guest.new_page()
            for u in [saved,replyURL]:
                gpage.goto(u);status(gpage,"Request unavailable (404)")
            guest.close();page.bring_to_front()
            page.goto(ORIGIN+"/signals.html#/new");expect(field(page)).to_be_visible();field(page).fill("Schedule me");button(page,"Save draft").click()
            expect(button(page,"Schedule saved draft")).to_be_visible()
            future=datetime.datetime.now()+datetime.timedelta(hours=2)
            page.locator("#scheduled-at").fill(future.strftime("%Y-%m-%dT%H:%M"))
            button(page,"Schedule saved draft").click();expect(card(page)).to_contain_text("scheduled")
            expect(button(page,"Cancel schedule")).to_be_enabled()
            button(page,"Cancel schedule").click();expect(card(page).locator(".signal-meta")).to_contain_text("draft · private")
            page.once("dialog",lambda d:d.accept());button(page,"Delete signal").click()
            expect(page.get_by_role("heading",name="Saved signals and drafts")).to_be_visible()
            page.goto(saved);expect(button(page,"Delete signal")).to_be_visible()
            page.once("dialog",lambda d:d.accept());button(page,"Delete signal").click()
            expect(page.get_by_role("heading",name="Saved signals and drafts")).to_be_visible()
            page.goto(saved);status(page,"Request unavailable (404)")
            assert not errors,errors
            context.close()
        finally:browser.close()
    (OUT/"browser.json").write_text(json.dumps({"viewports":results,"actual_http":True,"draft_recovery":True,"thread":True,"unicode":True,"safe_text":True,"edit_history":True,"public_share":True,"nested_reply":True,"privacy":True,"schedule_cancel":True,"delete":True},indent=2)+"\n")
if __name__=="__main__":main()
