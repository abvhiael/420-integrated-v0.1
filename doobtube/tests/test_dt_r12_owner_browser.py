import hashlib,json,time,unittest,mimetypes
from pathlib import Path
from urllib.parse import urlsplit,parse_qs
from playwright.sync_api import sync_playwright
ROOT=Path(__file__).resolve().parents[1]/"web/dist"
ORIGIN="https://doobtube.420integrated.org"
A="0x"+"a"*40;B="0x"+"b"*40;ID="dt-"+"a"*64;SID="dt-sub-"+"b"*64
class OwnerBrowser(unittest.TestCase):
    def test_authenticated_library_consent_and_preferences(self):
        with sync_playwright() as pw:
            browser=pw.chromium.launch();page=browser.new_page(viewport={"width":390,"height":844},has_touch=True)
            page.on("pageerror",lambda e:print("pageerror",e,flush=True))
            page.add_init_script("""window.ethereum={request:async({method})=>{if(method==='eth_requestAccounts'||method==='eth_accounts')return ['"""+A+"""'];if(method==='eth_chainId')return '0x1a4';if(method==='eth_getCode')return '0x';if(method==='personal_sign')return '0x'+'a'.repeat(130);throw Error(method)},on:()=>{},removeListener:()=>{}}""")
            verified=False;rev=1;active=True;pref={"autoplay":False,"reduced_motion":True,"muted_creators":[]};calls=[]
            def route(r):
                nonlocal verified,rev,active,pref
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
                if p.endswith("/capabilities"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{"media.owner_library_v1":True}})
                if p=="/v1/preferences":
                    if not verified:return reply({},401)
                    if method=="PUT":pref=json.loads(r.request.post_data)
                    return reply({"preferences":pref})
                if p.endswith("/library"):
                    if not verified:return reply({},401)
                    return reply({"items":[{"id":ID,"owner_ref":A,"status":"DRAFT","visibility":"PRIVATE","version":1,"upload":{"upload_id":"a"*64,"state":"RECEIVING","offset":4,"size_bytes":16}}],"next_cursor":""})
                if p.endswith("/creator-subscriptions"):
                    if not verified:return reply({},401)
                    if method=="POST":active=True;rev+=1;return reply(subscription())
                    return reply({"items":[subscription()],"next_cursor":""})
                if p.endswith("/creator-subscriptions/"+SID) and method=="DELETE":
                    if q.get("revision")!=[str(rev)]:return reply({},409)
                    active=False;rev+=1;return reply(subscription())
                if p.endswith("/creator-subscriptions/"+SID+"/notices"):
                    digest=hashlib.sha256(json.dumps(["420/NOTIFICATIONS/DOOBTUBE/NOTICE/V1",SID,rev,ID,1],separators=(",",":")).encode()).hexdigest()
                    return reply({"items":[{"id":"dt-notice-"+digest,"asset_id":ID,"creator_ref":B,"version":1,"updated_at":"2026-12-30T00:00:00Z"}],"more":False,"delivery_status":"available_in_app"})
                file=ROOT/(p.lstrip("/") or "index.html")
                if file.is_file():r.fulfill(status=200,content_type=mimetypes.guess_type(file)[0] or "application/octet-stream",body=file.read_bytes())
                else:r.fulfill(status=404,body="")
            page.route(ORIGIN+"/**",route)
            page.goto(ORIGIN+"/#/library");page.wait_for_function("document.querySelector('#global-status').textContent.includes('Runtime resolved')",timeout=15000)
            page.locator("#connect-wallet").click();page.locator("#library-grid").get_by_text("Manage publication").wait_for(timeout=15000)
            self.assertIn("4 / 16",page.locator("#library-grid").inner_text())
            page.evaluate("location.hash='/subscriptions'")
            page.locator("#subscription-list").get_by_text("Cancel subscription").wait_for(timeout=15000)
            page.wait_for_function("document.querySelector('#pref-reduced').checked&&document.documentElement.classList.contains('reduce-motion')")
            page.locator("#subscription-list").get_by_text("Check new videos").click()
            page.locator("#subscription-notices").get_by_text("Creator video update").wait_for()
            self.assertEqual(page.locator("#subscription-notices a").get_attribute("href"),"#/watch/"+ID)
            page.locator("#subscription-list").get_by_text("Cancel subscription").click()
            page.locator("#subscription-list").get_by_text("Resubscribe").wait_for();self.assertFalse(active);self.assertEqual(page.locator("#subscription-notices a").count(),0)
            page.locator("#subscription-list").get_by_text("Resubscribe").click()
            page.locator("#subscription-list").get_by_text("Cancel subscription").wait_for();self.assertTrue(active)
            page.locator("#pref-autoplay").check();page.locator("#preferences-form button[type=submit]").click()
            page.wait_for_function("document.querySelector('#preferences-state').textContent.includes('saved')")
            self.assertTrue(pref["autoplay"])
            page.locator("#disconnect-wallet").click();page.wait_for_function("document.querySelector('#subscription-list').children.length===0")
            browser.close()

class EcosystemShareBrowser(unittest.TestCase):
    def test_canonical_share_on_fallback_path(self):
        with sync_playwright() as pw:
            browser=pw.chromium.launch()
            page=browser.new_page()
            page.add_init_script("Object.defineProperty(navigator,'clipboard',{value:{writeText:async value=>{window.copied=value}}})")
            visibility="PUBLIC"; current_id=ID
            def route(r):
                p=urlsplit(r.request.url).path
                def reply(data,code=200,raw=False):
                    r.fulfill(status=code,content_type="application/json",body=json.dumps(data if raw else {"version":"v1","data":data}))
                if p=="/runtime-config.json":
                    cfg=json.loads((ROOT/"runtime-config.json").read_text());cfg["network"]={"chainId":420,"network":"testnet"};cfg["services"]["doobtube"]["baseUrl"]=ORIGIN;cfg["services"]["media"]["baseUrl"]=ORIGIN+"/native/media";return reply(cfg,raw=True)
                if p.endswith("/compatibility"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":420,"network":"testnet"})
                if p.endswith("/capabilities"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{"media.video_publication_v1":True}})
                if p=="/v1/feed":return reply({"items":[],"next_cursor":""})
                if p.endswith("/publications/"+ID):return reply({"id":current_id,"status":"PUBLISHED","visibility":visibility,"version":1,"mime_type":"video/mp4"})
                if p.endswith("/locator"):return reply({},403)
                file=ROOT/(p.lstrip("/") or "index.html")
                if file.is_file():return r.fulfill(status=200,content_type=mimetypes.guess_type(file)[0] or "application/octet-stream",body=file.read_bytes())
                return r.fulfill(status=404,body="")
            page.route(ORIGIN+"/**",route)
            page.goto(ORIGIN+"/404.html#/watch/"+ID)
            page.wait_for_function("document.querySelector('#watch-state').textContent==='PUBLISHED'",timeout=15000)
            page.locator("#share-media").click()
            page.wait_for_function("window.copied!==undefined")
            self.assertEqual(page.evaluate("window.copied"),ORIGIN+"/#/watch/"+ID)
            visibility="UNLISTED";page.evaluate("delete window.copied")
            page.locator("#share-media").click()
            page.wait_for_function("window.copied!==undefined")
            self.assertEqual(page.evaluate("window.copied"),ORIGIN+"/#/watch/"+ID)
            visibility="PRIVATE";page.evaluate("delete window.copied")
            page.locator("#share-media").click()
            page.wait_for_function("document.querySelector('#global-status').textContent.includes('not shareable')")
            self.assertIsNone(page.evaluate("window.copied"))
            visibility="PUBLIC";current_id="dt-"+"b"*64
            page.locator("#share-media").click()
            page.wait_for_function("document.querySelector('#global-status').textContent.includes('not shareable')")
            self.assertIsNone(page.evaluate("window.copied"))
            browser.close()
