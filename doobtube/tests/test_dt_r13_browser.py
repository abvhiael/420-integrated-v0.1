import json,time,unittest,mimetypes
from pathlib import Path
from urllib.parse import urlsplit
from playwright.sync_api import sync_playwright
ROOT=Path(__file__).resolve().parents[1]/"web/dist"
ORIGIN="https://doobtube.420integrated.org"
A="0x"+"a"*40;ASSET="dt-"+"a"*64
class ModerationBrowser(unittest.TestCase):
    def test_report_tracking_and_authorized_review(self):
        with sync_playwright() as pw:
            browser=pw.chromium.launch();page=browser.new_page(viewport={"width":390,"height":844},has_touch=True)
            page.on("pageerror",lambda e:print("pageerror",e,flush=True))
            page.add_init_script("""window.ethereum={request:async({method})=>{if(method==='eth_requestAccounts'||method==='eth_accounts')return ['"""+A+"""'];if(method==='eth_chainId')return '0x1a4';if(method==='eth_getCode')return '0x';if(method==='personal_sign')return '0x'+'a'.repeat(130);throw Error(method)},on:()=>{},removeListener:()=>{}}""")
            verified=False;moderator=False;events=[];restricted=False
            def route(r):
                nonlocal verified,moderator,restricted
                p=urlsplit(r.request.url).path;method=r.request.method
                def reply(data,status=200,raw=False):r.fulfill(status=status,content_type="application/json",body=json.dumps(data if raw else {"version":"v1","data":data}))
                def session():return {"account":"","wallet":A if verified else None,"walletVerified":verified,"moderator":moderator and verified,"financialAuthority":False,"chainId":420,"network":"testnet","expiresAt":int(time.time())+600}
                if p=="/runtime-config.json":
                    cfg=json.loads((ROOT/"runtime-config.json").read_text());cfg["network"]={"chainId":420,"network":"testnet"};cfg["services"]["doobtube"]["baseUrl"]=ORIGIN;cfg["services"]["media"]["baseUrl"]=ORIGIN+"/native/media";cfg["execution"]["accountGateway"]=True;cfg["features"]["moderation"]=True;return reply(cfg,raw=True)
                if p=="/420id-api/auth/session":return reply({"authenticated":False},raw=True)
                if p=="/doobtube-auth/session":return reply(session(),raw=True)
                if p=="/doobtube-auth/challenge":return reply({"message":"DoobTube application session\nOrigin: "+ORIGIN+"\nApplication: doobtube\nChain ID: 420\nNetwork: testnet\nWallet: "+A+"\nNo transaction, spending, contract execution or financial authority.","expiresAt":int(time.time())+60},raw=True)
                if p=="/doobtube-auth/verify":verified=True;return reply(session(),raw=True)
                if p=="/doobtube-auth/logout":verified=False;return reply({"signedOut":True},raw=True)
                if p=="/v1/feed":return reply({"items":[],"next_cursor":""})
                if p.endswith("/compatibility"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":420,"network":"testnet"})
                if p.endswith("/capabilities"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{"media.publication_cases_v1":True}})
                if p.endswith("/moderation/queue"):
                    if not verified or not moderator:return reply({},403)
                    return reply({"items":[{"asset_id":ASSET,"revision":len(events),"restricted":restricted}],"next_cursor":""})
                if p.startswith("/native/media/v1/moderation/cases/"):
                    review=p.endswith("/review")
                    if not verified or review and not moderator:return reply({},403)
                    if method=="POST":
                        command=json.loads(r.request.post_data)
                        e={"id":command["id"],"case_id":command.get("case_id") or command["id"],"action":command["action"],"reason":command["reason"],"created_at":"2026-12-30T00:00:00Z"}
                        if e["action"]=="HIDE":restricted=True
                        events.append(e)
                    return reply({"asset_id":ASSET,"revision":len(events),"restricted":restricted,"events":events})
                file=ROOT/(p.lstrip("/") or "index.html")
                if file.is_file():r.fulfill(status=200,content_type=mimetypes.guess_type(file)[0] or "application/octet-stream",body=file.read_bytes())
                else:r.fulfill(status=404,body="")
            page.route(ORIGIN+"/**",route)
            page.goto(ORIGIN+"/#/moderation/"+ASSET);page.wait_for_function("document.querySelector('#global-status').textContent.includes('Runtime resolved')",timeout=15000)
            page.locator("#connect-wallet").click();page.wait_for_function("document.querySelector('#wallet-state').textContent.includes('Wallet verified')")
            self.assertFalse(page.locator("#moderator-panel").is_visible())
            self.assertEqual(page.locator("#case-target").input_value(),ASSET)

            page.locator("#report-form [name=reason]").fill("Content concern");page.locator("#report-form button[type=submit]").click()
            try:page.wait_for_function("document.querySelector('#moderation-state').textContent.includes('Report recorded')")
            except Exception as e:raise AssertionError(page.locator("#moderation-state").inner_text()) from e
            page.locator("#case-refresh").click();page.locator("#case-history").get_by_text("Content concern").wait_for()
            moderator=True;page.locator("#connect-wallet").click();page.locator("#moderator-panel").wait_for()
            page.locator("#moderator-queue").click();page.locator("#moderator-list button").first.click()
            page.locator("#moderator-history").get_by_text("Content concern").wait_for()
            page.locator("#moderator-form [name=caseId]").fill(events[0]["case_id"]);page.locator("#moderator-form [name=reason]").fill("Restricted after review")
            page.locator("#moderator-form button[type=submit]").click()
            page.wait_for_function("document.querySelector('#moderation-state').textContent.includes('restricted')")
            self.assertTrue(restricted)
            page.locator("#disconnect-wallet").click();page.wait_for_function("document.querySelector('#moderator-panel').hidden&&document.querySelector('#moderator-history').children.length===0")
            browser.close()
