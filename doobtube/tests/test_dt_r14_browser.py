import json,time,unittest,mimetypes
from pathlib import Path
from urllib.parse import urlsplit,parse_qs
from playwright.sync_api import sync_playwright
ROOT=Path(__file__).resolve().parents[1]/"web/dist"
ORIGIN="https://doobtube.420integrated.org"
A="0x"+"a"*40;B="0x"+"b"*40;ID="dt-"+"a"*64;SID="dt-sub-"+"b"*64
class DeletionBrowser(unittest.TestCase):
    def test_authenticated_export_and_deletion(self):
        with sync_playwright() as pw:
            browser=pw.chromium.launch();page=browser.new_page(viewport={"width":390,"height":844},has_touch=True)
            page.on("pageerror",lambda e:print("pageerror",e,flush=True))
            page.add_init_script("""window.ethereum={request:async({method})=>{if(method==='eth_requestAccounts'||method==='eth_accounts')return ['"""+A+"""'];if(method==='eth_chainId')return '0x1a4';if(method==='eth_getCode')return '0x';if(method==='personal_sign')return '0x'+'a'.repeat(130);throw Error(method)},on:()=>{},removeListener:()=>{}}""")
            verified=False;rev=1;active=True;deleted=False;pref={"autoplay":False,"reduced_motion":True,"muted_creators":[]};calls=[]
            def route(r):
                nonlocal verified,rev,active,pref,deleted
                u=urlsplit(r.request.url);p=u.path;method=r.request.method;q=parse_qs(u.query);calls.append((method,p))
                def reply(data,status=200,raw=False):r.fulfill(status=status,content_type="application/json",body=json.dumps(data if raw else {"version":"v1","data":data}))
                def session():return {"account":"","wallet":A if verified else None,"walletVerified":verified,"financialAuthority":False,"chainId":420,"network":"testnet","expiresAt":int(time.time())+600}
                def subscription():return {"id":SID,"user_ref":A,"creator_ref":B,"revision":rev,"active":active,"channel":"in_app","promotional_consent":False}
                if p=="/runtime-config.json":
                    cfg=json.loads((ROOT/"runtime-config.json").read_text());cfg["network"]={"chainId":420,"network":"testnet"};cfg["services"]["doobtube"]["baseUrl"]=ORIGIN;cfg["services"]["media"]["baseUrl"]=ORIGIN+"/native/media";cfg["execution"]["accountGateway"]=True;cfg["features"].update({"library":True,"subscriptions":True,"preferences":True,"upload":True});return reply(cfg,raw=True)
                if p=="/420id-api/auth/session":return reply({"authenticated":False},raw=True)
                if p=="/doobtube-auth/session":return reply(session(),raw=True)
                if p=="/doobtube-auth/challenge":return reply({"message":"DoobTube application session\nOrigin: "+ORIGIN+"\nApplication: doobtube\nChain ID: 420\nNetwork: testnet\nWallet: "+A+"\nNo transaction, spending, contract execution or financial authority.","expiresAt":int(time.time())+60},raw=True)
                if p=="/doobtube-auth/verify":verified=True;return reply(session(),raw=True)
                if p=="/doobtube-auth/logout":verified=False;return reply({"signedOut":True},raw=True)
                if p=="/v1/feed":return reply({"items":[],"next_cursor":""})
                if p.endswith("/compatibility"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":420,"network":"testnet"})
                if p.endswith("/capabilities"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{"media.owner_library_v1":True,"media.publication_deletion_v1":True}})
                if p=="/v1/preferences":
                    if not verified:return reply({},401)
                    if method=="PUT":pref=json.loads(r.request.post_data)
                    return reply({"preferences":pref})
                if p.endswith("/library"):
                    if not verified:return reply({},401)
                    return reply({"items":[{"id":ID,"owner_ref":A,"status":"UNAVAILABLE" if deleted else "DRAFT","visibility":"PRIVATE","version":2 if deleted else 1,"upload":{"upload_id":"a"*64,"state":"RETIRE_PENDING" if deleted else "RECEIVING","offset":4,"size_bytes":16}}],"next_cursor":""})
                if p.endswith("/deletion"):
                    if not verified:return reply({},401)
                    if method=="POST":
                        if json.loads(r.request.post_data)!={"version":1}:return reply({},409)
                        deleted=True
                    return reply({"asset_id":ID,"owner_ref":A,"state":"RETENTION_PENDING" if deleted else "NOT_REQUESTED","immutable_records_retained":True,"legal_hold":False,"original_retired":False,"derivatives_retired":False,"local_artifacts_removed":False})
                if p.endswith("/export"):
                    if not verified:return reply({},401)
                    return reply({"schema":"420/media/publication-export/v1","publication":{"id":ID,"owner_ref":A},"derivatives":[]})
                file=ROOT/(p.lstrip("/") or "index.html")
                if file.is_file():r.fulfill(status=200,content_type=mimetypes.guess_type(file)[0] or "application/octet-stream",body=file.read_bytes())
                else:r.fulfill(status=404,body="")
            page.route(ORIGIN+"/**",route)
            page.goto(ORIGIN+"/#/library");page.wait_for_function("document.querySelector('#global-status').textContent.includes('Runtime resolved')",timeout=15000)
            page.locator("#connect-wallet").click();page.locator("#library-grid").get_by_text("Manage publication").wait_for(timeout=15000)
            self.assertIn("4 / 16",page.locator("#library-grid").inner_text())
            page.get_by_role("button",name="Check deletion status").click()
            page.get_by_text("NOT_REQUESTED · immutable records retained").wait_for()
            with page.expect_download() as download:
                page.get_by_role("button",name="Export metadata").click()
            self.assertEqual(download.value.suggested_filename,ID+"-metadata.json")
            page.once("dialog",lambda d:d.accept())
            page.get_by_role("button",name="Request deletion").click()
            page.get_by_text("Upload RETIRE_PENDING",exact=False).wait_for(timeout=15000)
            self.assertTrue(deleted)
            page.get_by_role("button",name="Check deletion status").click()
            page.get_by_text("RETENTION_PENDING · immutable records retained").wait_for()
            page.locator("#disconnect-wallet").click();page.wait_for_function("document.querySelector('#library-grid').children.length===0")
            browser.close()
