"""DT-R16 real browser frontend qualification against bounded owner fixtures.
Prior DT-R04/08/10-15 qualify actual service implementations separately."""
import base64, hashlib, json, mimetypes, os, time, unittest
from pathlib import Path
from urllib.parse import urlsplit, parse_qs
from playwright.sync_api import sync_playwright

ROOT=Path(__file__).resolve().parents[1]/"web/dist"
ORIGIN="https://doobtube.420integrated.org"
A="0x"+"a"*40
B="0x"+"b"*40
ID="dt-"+"a"*64
UPLOAD="c"*64
ENGINE=os.environ.get("DT16_BROWSER","chromium")
HEADERS=json.loads((ROOT.parent/"security-headers.json").read_text())["headers"]
class OwnerFixture:
    def __init__(self):
        self.verified=False; self.offset=0; self.size=0; self.fail=True
        self.staged="RECEIVING"; self.version=1; self.deleted=False
        self.broadcast=None; self.feed_calls=0; self.library_calls=0; self.deletion_calls=0
        self.prefs={"autoplay":False,"reduced_motion":True,"muted_creators":[]}
    def asset(self,id=ID,owner=A):
        return {"id":id,"owner_ref":owner,"creator_ref":owner,"title":"Video "+id[-6:],"status":"PUBLISHED","visibility":"PUBLIC","version":self.version,"mime_type":"video/webm"}
    def route(self,r):
        u=urlsplit(r.request.url);p=u.path;q=parse_qs(u.query);method=r.request.method
        def reply(data,status=200,raw=False):
            r.fulfill(status=status,content_type="application/json",body=json.dumps(data if raw else {"version":"v1","data":data}))
        def session():
            return {"account":"","wallet":A if self.verified else None,"walletVerified":self.verified,"financialAuthority":False,"chainId":420,"network":"testnet","expiresAt":int(time.time())+600}
        def upload():
            return {"asset_id":ID,"upload_id":UPLOAD,"size_bytes":self.size,"offset":self.offset,"chunk_bytes":48*1024,"state":self.staged,"expires_at":"2099-01-01T00:00:00Z"}
        def deletion():
            return {"asset_id":ID,"owner_ref":A,"state":"RETENTION_PENDING" if self.deleted else "NOT_REQUESTED","immutable_records_retained":True,"legal_hold":False,"original_retired":False,"derivatives_retired":False,"local_artifacts_removed":False}
        if p=="/__qualification/axe.js":
            return r.fulfill(status=200,headers=HEADERS,content_type="application/javascript",body=Path(os.environ["DT16_AXE"]).read_bytes())
        if p=="/runtime-config.json":
            c=json.loads((ROOT/"runtime-config.json").read_text());c["network"]={"chainId":420,"network":"testnet"};c["services"]["doobtube"]["baseUrl"]=ORIGIN;c["services"]["media"]["baseUrl"]=ORIGIN+"/native/media";c["execution"]["accountGateway"]=True
            c["features"].update({"library":True,"preferences":True,"upload":True,"livestreaming":True,"live_viewing":True,"moderation":True,"subscriptions":True})
            return reply(c,raw=True)
        if p=="/420id-api/auth/session":return reply({"authenticated":False},raw=True)
        if p=="/doobtube-auth/session":return reply(session(),raw=True)
        if p=="/doobtube-auth/challenge":return reply({"message":"DoobTube application session\nOrigin: "+ORIGIN+"\nApplication: doobtube\nChain ID: 420\nNetwork: testnet\nWallet: "+A+"\nNo transaction, spending, contract execution or financial authority.","expiresAt":int(time.time())+60},raw=True)
        if p=="/doobtube-auth/verify":self.verified=True;return reply(session(),raw=True)
        if p=="/doobtube-auth/logout":self.verified=False;return reply({"signedOut":True},raw=True)
        if p=="/doobtube-auth/profile":
            return reply({"displayOnly":True,"profileId":q["profile_id"][0],"wallet":A,"chainId":420,"finalizedBlockHash":"0x"+"d"*64},raw=True)
        if p=="/v1/preferences":
            if not self.verified:return reply({},401)
            if method=="PUT":self.prefs=json.loads(r.request.post_data)
            return reply({"preferences":self.prefs})
        if p=="/v1/feed":
            self.feed_calls+=1;return reply({"items":[self.asset()],"next_cursor":""})
        if p.endswith("/compatibility"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":420,"network":"testnet"})
        if p.endswith("/capabilities"):return reply({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{"media.owner_library_v1":True,"media.video_publication_v1":True,"media.publication_deletion_v1":True,"media.browser_broadcast_v1":True,"media.publication_cases_v1":True}})
        if p.endswith("/search"):return reply({"items":[self.asset()],"next_cursor":""})
        if p.endswith("/creators/"+A):return reply({"creator_ref":A,"items":[self.asset()],"next_cursor":""})
        if p.endswith("/library"):
            if not self.verified:return reply({},401)
            self.library_calls+=1; start=int(q.get("cursor",["0"])[0]);end=min(start+24,1200)
            return reply({"items":[self.asset("dt-"+format(i+1,"064x")) for i in range(start,end)],"next_cursor":str(end) if end<1200 else ""})
        if p.endswith("/publications/"+ID):
            if method=="POST":
                if not self.verified:return reply({},401)
                body=json.loads(r.request.post_data)
                if body["version"]!=self.version:return reply({},409)
                self.version+=1
            return reply(self.asset())
        if p.endswith("/locator"):return reply({},403)
        if p.endswith("/deletion"):
            self.deletion_calls+=1
            if not self.verified:return reply({},401)
            if method=="POST":
                if json.loads(r.request.post_data)!={"version":self.version}:return reply({},409)
                self.deleted=True
            return reply(deletion())
        if p.endswith("/export"):
            if not self.verified:return reply({},401)
            return reply({"schema":"420/media/publication-export/v1","publication":self.asset(),"derivatives":[],"deletion":deletion()})
        if p.endswith("/uploads/admit"):
            if not self.verified:return reply({},401)
            self.size=json.loads(r.request.post_data)["size_bytes"]
            if self.staged=="ABANDONED":self.offset=0;self.staged="RECEIVING"
            return reply(upload())
        if p.endswith("/uploads/"+UPLOAD+"/chunk"):
            body=json.loads(r.request.post_data);raw=base64.b64decode(body["data"])
            assert body["offset"]==self.offset and hashlib.sha256(raw).hexdigest()==body["sha256"]
            if self.fail and self.offset>0:return reply({"error":{"message":"Fixture interruption"}},503)
            self.offset+=len(raw);return reply(upload())
        if p.endswith("/uploads/"+UPLOAD+"/finish"):
            assert self.offset==self.size;self.staged="STORED";return reply(upload())
        if p.endswith("/uploads/"+UPLOAD+"/abandon"):
            self.staged="ABANDONED";return reply(upload())
        if p.endswith("/broadcast-viewers"):return reply({"items":[]})
        if p.endswith("/broadcasts"):
            if not self.verified:return reply({},401)
            if method=="POST":
                body=json.loads(r.request.post_data)
                self.broadcast={"id":body["id"],"controller":A,"stream_ref":body["stream_ref"],"title":body["title"],"status":"CREATED","protocol":"webm-clip-v1","sequence":0,"expires_at":"2099-01-01T00:00:00Z"}
                return reply(self.broadcast)
            return reply({"items":[self.broadcast] if self.broadcast else []})
        if self.broadcast and p.endswith("/broadcasts/"+self.broadcast["id"]+"/stop"):
            self.broadcast["status"]="CLOSED";return reply(self.broadcast)
        if p.endswith("/creator-subscriptions"):return reply({"items":[],"next_cursor":""})
        file=ROOT/(p.lstrip("/") or "index.html")
        if file.is_file():
            return r.fulfill(status=200,headers=HEADERS,content_type=mimetypes.guess_type(file)[0] or "application/octet-stream",body=file.read_bytes())
        return r.fulfill(status=404,body="")
def wallet_script():
    return """window.ethereum={request:async({method})=>{if(method==='eth_requestAccounts'||method==='eth_accounts')return ['"""+A+"""'];if(method==='eth_chainId')return '0x1a4';if(method==='eth_getCode')return '0x';if(method==='personal_sign')return '0x'+'a'.repeat(130);throw Error(method)},on:()=>{},removeListener:()=>{}}"""
def wait(page, expression, arg=None, timeout=12000):
    deadline=time.monotonic()+timeout/1000
    while time.monotonic()<deadline:
        value=page.evaluate(expression,arg)
        if value:return
        page.wait_for_timeout(50)
    raise AssertionError("Timed out: "+expression+"; "+page.url)

class ResponsiveTests(unittest.TestCase):
    def exercise_data(self,page,fixture):
        page.locator('[data-route="data"]').click()
        page.locator('[data-view="data"]').wait_for(state="visible")
        field=page.locator("#data-id")
        field.scroll_into_view_if_needed()
        field.focus()
        page.keyboard.insert_text("invalid")
        before=fixture.deletion_calls
        control=page.locator("#data-check")
        def data_diagnostics():
            return page.evaluate("""()=>{const b=document.querySelector('#data-check'),i=document.querySelector('#data-id'),r=b?.getBoundingClientRect();return {href:location.href,visibility:document.visibilityState,active:document.activeElement?.id,view:document.querySelector('.view.active')?.dataset.view,wallet:document.querySelector('#wallet-state')?.textContent,status:document.querySelector('#data-state')?.textContent,id:i?.value,disabled:b?.disabled,rect:r?{x:r.x,y:r.y,w:r.width,h:r.height}:null,display:b?getComputedStyle(b).display:null,viewport:[innerWidth,innerHeight],hit:r?document.elementFromPoint(r.x+r.width/2,r.y+r.height/2)?.id:null}}""")
        print("DATA BEFORE INVALID",ENGINE,data_diagnostics(),flush=True)
        try:
            control.scroll_into_view_if_needed()
            control.click()
            wait(page,"document.querySelector('#data-id').getAttribute('aria-invalid')==='true'")
        except Exception:
            print("DATA INVALID FAILURE",ENGINE,data_diagnostics(),fixture.deletion_calls,flush=True)
            raise
        self.assertEqual(fixture.deletion_calls,before)
        field.scroll_into_view_if_needed()
        field.focus()
        page.keyboard.press("ControlOrMeta+A")
        page.keyboard.insert_text(ID)
        self.assertEqual(page.locator("#data-id").input_value(),ID)
        print("DATA BEFORE VALID",ENGINE,data_diagnostics(),flush=True)
        control.scroll_into_view_if_needed()
        try:
            control.click()
            page.get_by_text("NOT_REQUESTED · immutable records retained").wait_for()
        except Exception:
            print("DATA DIAGNOSTICS",ENGINE,page.locator("#data-state").text_content(),page.locator("#data-id").input_value(),page.locator("#data-check").is_disabled(),fixture.deletion_calls,page.url,flush=True)
            raise
        export=page.locator("#export-data")
        export.scroll_into_view_if_needed()
        export.focus()
        self.assertTrue(export.is_enabled())
        with page.expect_download() as dl:page.keyboard.press("Enter")
        self.assertEqual(dl.value.suggested_filename,ID+"-metadata.json")
        delete=page.locator("#delete-media")
        delete.scroll_into_view_if_needed()
        delete.focus()
        self.assertTrue(delete.is_enabled())
        page.once("dialog",lambda d:d.accept());page.keyboard.press("Enter")
        page.get_by_text("RETENTION_PENDING · immutable records retained").wait_for()
        self.assertTrue(fixture.deleted)
    def test_data_form(self):
        with sync_playwright() as pw:
            browser=getattr(pw,ENGINE).launch()
            page=browser.new_page(viewport={"width":390,"height":844})
            page.set_default_timeout(12000);errors=[]
            page.on("pageerror",lambda e:errors.append(str(e)))
            page.add_init_script(wallet_script())
            fixture=OwnerFixture();page.route(ORIGIN+"/**",fixture.route)
            page.goto(ORIGIN+"/#/home");page.locator("#feed-grid a").first.wait_for()
            page.locator("#connect-wallet").click()
            wait(page,"document.querySelector('#wallet-state').textContent.includes('Wallet verified')")
            self.exercise_data(page,fixture)
            page.locator("#disconnect-wallet").click()
            wait(page,"document.querySelector('#wallet-state').textContent.includes('disconnected')")
            self.assertTrue(page.locator("#delete-media").is_disabled())
            self.assertEqual(errors,[])
            browser.close()
    def test_responsive_owner_and_navigation(self):
        with sync_playwright() as pw:
            browser=getattr(pw,ENGINE).launch()
            page=browser.new_page(viewport={"width":1280,"height":800},reduced_motion="reduce")
            page.set_default_timeout(12000); errors=[]
            page.on("pageerror",lambda e:errors.append(str(e)))
            page.add_init_script(wallet_script())
            fixture=OwnerFixture();page.route(ORIGIN+"/**",fixture.route)
            page.goto(ORIGIN+"/#/home");page.locator("#feed-grid a").first.wait_for()
            page.keyboard.press("Tab");self.assertEqual(page.evaluate("document.activeElement.className"),"skip")
            page.keyboard.press("Enter");self.assertEqual(page.evaluate("document.activeElement.id"),"main");self.assertTrue(page.url.endswith("#/home"))
            page.locator('[data-route="search"]').click();wait(page,"document.activeElement.id==='search-title'")
            page.locator("#search-query").fill("video");page.locator("#search-form button").click();page.locator("#search-results a").first.wait_for()
            page.locator("#search-results a").first.click();wait(page,"document.querySelector('#watch-state').textContent==='PUBLISHED'")
            self.assertEqual(page.locator("#watch-creator").get_attribute("href"),"#/creator/"+A)
            page.locator("#watch-creator").click();page.locator("#creator-items a").first.wait_for()
            page.go_back();wait(page,"document.querySelector('#watch-state').textContent==='PUBLISHED'")
            page.reload();wait(page,"document.querySelector('#watch-state').textContent==='PUBLISHED'")
            page.locator('[data-route="home"]').click();page.locator("#feed-grid a").first.wait_for()
            before=fixture.feed_calls;page.locator("#feed-refresh").click();wait(page,"!document.querySelector('#feed-refresh').disabled")
            self.assertGreater(fixture.feed_calls,before)
            page.add_script_tag(url=ORIGIN+"/__qualification/axe.js")
            for width,height in [(1280,800),(768,1024),(390,844),(320,640)]:
                page.set_viewport_size({"width":width,"height":height})
                for route in ["home","search","library","upload","live","subscriptions","moderation","data","status"]:
                    page.locator('[data-route="'+route+'"]').click()
                    page.locator('[data-view="'+route+'"]').wait_for(state="visible")
                    self.assertTrue(page.evaluate("document.documentElement.scrollWidth<=innerWidth+1"),(ENGINE,width,route,page.evaluate("document.documentElement.scrollWidth")))
                    self.assertEqual(page.locator(".view.active").count(),1)
                print("REFLOW",ENGINE,width,height,flush=True)
            page.locator('[data-route="home"]').click();page.locator("#feed-grid a").first.wait_for()
            for route in ["home","search","upload","data","status"]:
                page.locator('[data-route="'+route+'"]').click()
                page.locator('[data-view="'+route+'"]').wait_for(state="visible")
                result=page.evaluate("""async()=>{const r=await axe.run(document,{runOnly:{type:'tag',values:['wcag2a','wcag2aa','wcag21a','wcag21aa']}});return r.violations.map(v=>({id:v.id,nodes:v.nodes.map(n=>n.target)}))}""")
                self.assertEqual(result,[],(ENGINE,route,result))
            self.assertTrue(page.evaluate("matchMedia('(prefers-reduced-motion: reduce)').matches"))
            self.assertTrue(page.get_by_role("navigation",name="Primary").get_by_role("link",name="Search",exact=True).is_visible())
            page.locator('[data-route="library"]').click();page.locator("#connect-wallet").click()
            page.locator("#library-grid>.card").first.wait_for()
            self.assertEqual(page.locator("#library-grid>.card").count(),24)
            t=time.monotonic()
            for i in range(1,13):
                page.locator("#library-more").click()
                wait(page,"(n)=>document.querySelector('#library-page-state').textContent.startsWith('Page '+n+' ·')",arg=i+1)
                self.assertEqual(page.locator("#library-grid>.card").count(),24)
            elapsed=time.monotonic()-t
            print("LIBRARY",ENGINE,"1200 logical records, 13 visited pages, 24 rendered cards, seconds",round(elapsed,3),flush=True)
            self.assertLess(elapsed,30)
            page.locator("#library-prev").click();wait(page,"document.querySelector('#library-page-state').textContent.startsWith('Page 12 ·')")
            self.assertEqual(page.evaluate("document.activeElement.id"),"library-page-state")
            page.locator('[data-route="status"]').click();page.locator("#identity-profile-id").fill("0x"+"e"*64)
            page.locator("#identity-profile-form button").click();wait(page,"document.querySelector('#identity-profile-state').textContent.includes('Verified active profile')")
            self.exercise_data(page,fixture)
            page.locator('[data-route="upload"]').click();page.locator("#publication-id").fill(ID);page.locator("#publication-refresh").click()
            wait(page,"document.querySelector('#publication-version').value==='1'")
            page.locator("#publication-action").select_option("visibility");page.locator("#publication-form button[type=submit]").click()
            wait(page,"document.querySelector('#publication-version').value==='2'")
            page.locator("#publication-id").fill("dt-"+"b"*64);self.assertEqual(page.locator("#publication-version").input_value(),"")
            page.locator("#upload-file").set_input_files({"name":"sample.webm","mimeType":"video/webm","buffer":b"x"*(48*1024+16)})
            for i,key in enumerate(["objectId","manifestId","agreementId","capacityReservationId","commitmentId","nodeId","rightsSubjectId","rightId"],1):
                page.locator('#upload-form [name="'+key+'"]').fill("0x"+str(i)*64)
            page.locator('#upload-form [name="sha256"]').fill(hashlib.sha256(b"x"*(48*1024+16)).hexdigest())
            page.locator("#prepare-upload").click();wait(page,"document.querySelector('#upload-state').textContent.includes('paused safely')")
            self.assertEqual(page.locator("#upload-progress").evaluate("(p)=>p.value"),48*1024)
            fixture.fail=False;page.locator("#retry-upload").click();wait(page,"document.querySelector('#upload-state').textContent.includes('custody verified')")
            self.assertEqual(page.locator("#upload-progress").evaluate("(p)=>p.value/p.max"),1)
            fixture.offset=0;fixture.staged="RECEIVING";fixture.fail=True
            page.locator("#prepare-upload").click();wait(page,"document.querySelector('#upload-state').textContent.includes('paused safely')")
            page.once("dialog",lambda d:d.accept());page.locator("#abandon-upload").click();wait(page,"document.querySelector('#upload-state').textContent.includes('Staging abandoned')")
            self.assertTrue(page.locator("#upload-progress-wrap").is_hidden())
            page.locator('[data-route="live"]').click();page.locator('#live-form [name="title"]').fill("Fixture broadcast")
            page.locator('#live-form [name="streamRef"]').fill("0x"+"f"*64);page.locator("#live-form button").click()
            wait(page,"document.querySelector('#live-state').textContent.includes('CREATED')")
            page.locator("#live-stop").click();wait(page,"document.querySelector('#live-state').textContent.includes('CLOSED')")
            page.locator("#disconnect-wallet").click();wait(page,"document.querySelector('#wallet-state').textContent.includes('disconnected')")
            page.locator('[data-route="data"]').click();self.assertTrue(page.locator("#delete-media").is_disabled())
            self.assertEqual(errors,[])
            browser.close()
