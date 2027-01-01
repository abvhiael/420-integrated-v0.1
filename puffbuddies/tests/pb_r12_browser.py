"""UI to real HTTPS gateway. Only static assets and test wallet enrollment are fixtures."""
from pathlib import Path
from urllib.parse import urlparse
import json
import mimetypes
import os
from playwright.sync_api import sync_playwright, expect
from puffbuddies.tests import test_pb_r04_runtime as r04


class Browser(r04.BackendTests):
    def test_context(self):
        tokens=tuple(ch*64 for ch in "abcd")
        self.fixture.extra_tokens=tokens
        self.start_process()
        _,_,mod,appeals=[self.onboard(t,n)[0] for t,n in zip(tokens,("Alice","Bob","Casey","Dana"))]
        self.stop_process()
        self.env["PB_REVIEW_ROLES"]=json.dumps({mod:"SENIOR_MODERATOR",appeals:"APPEALS"})
        self.start_process()
        root=Path(__file__).resolve().parents[1]/"web"
        origin="https://"+self.host
        errors=[]
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.environ.get("PB_CHROMIUM"))
            def serve(route):
                name=urlparse(route.request.url).path.strip("/") or "index.html"
                if name.startswith("api/"):
                    route.continue_()
                elif (root/name).is_file() and "/" not in name:
                    route.fulfill(path=root/name,content_type=mimetypes.guess_type(name)[0])
                else:
                    route.fulfill(status=404)
            def open_page(i):
                ctx=browser.new_context(ignore_https_errors=True)
                ctx.add_cookies([dict(name="__Host-pb-session",value=tokens[i],url=origin+"/",httpOnly=True,secure=True)])
                page=ctx.new_page()
                page.set_default_timeout(6000)
                page.route(origin+"/**",serve)
                page.on("pageerror",lambda err:errors.append(str(err)))
                page.on("dialog",lambda d:d.accept())
                page.goto(origin)
                expect(page.locator("#runtime-status")).to_contain_text("loaded")
                return page
            a=open_page(0)
            a.click("#refresh-discovery")
            bob=a.locator("#discovery-cards article").filter(has_text="Bob")
            bob.get_by_text("Report",exact=True).click()
            a.select_option("#safety-form select[name=category]","IMPERSONATION_CATFISHING")
            a.fill("#safety-form textarea","Unverified duplicate profile")
            a.get_by_role("button",name="Apply safety action",exact=True).click()
            expect(a.locator("#safety-output")).to_have_text("Report filed.")
            a.close()
            def decision(page,op):
                view=page.locator("#reviews")
                if op!="APPEAL":
                    view.get_by_text("Review private statement",exact=True).click()
                    expect(view).to_contain_text("Unverified duplicate profile")
                view.locator("textarea").fill("Recorded human review for "+op)
                view.get_by_text(op,exact=True).click()
                expect(view.get_by_text(op,exact=True)).to_have_count(0)
            m=open_page(2)
            m.get_by_text("Moderator dashboard",exact=True).click()
            m.click("#queue")
            expect(m.locator("#reviews")).to_contain_text("IMPERSONATION CATFISHING")
            for op in ["TRIAGE","REVIEW","BAN"]:
                decision(m,op)
            expect(m.locator("#safety-output")).to_contain_text("ACTIONED")
            m.close()
            b=open_page(1)
            b.click("#mine")
            decision(b,"APPEAL")
            expect(b.locator("#safety-output")).to_contain_text("APPEALED")
            b.close()
            reviewer=open_page(3)
            reviewer.get_by_text("Moderator dashboard",exact=True).click()
            reviewer.click("#queue")
            decision(reviewer,"UPHOLD")
            expect(reviewer.locator("#safety-output")).to_contain_text("CLOSED")
            self.assertEqual(self.ok("/session",tokens[1])["state"],"BANNED")
            self.assertFalse(errors,errors)
            browser.close()
