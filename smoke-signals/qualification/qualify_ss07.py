"""Actual two-account Chromium/420ID/SmokeSignals/PostgreSQL qualification."""
import json, os, time
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
ORIGIN="https://smokesignals.420integrated.org"
AUTH="https://auth.420integrated.org"
OUT=Path(os.environ["SS07_BROWSER_EVIDENCE"]);OUT.mkdir(parents=True,exist_ok=True)
endpoint=os.environ["SS07_BROWSER_ENDPOINT"];assert endpoint.startswith("127.0.0.1:")
views=[(320,740),(360,800),(390,844),(768,1024),(1024,768),(1440,900)]
def button(p,name):return p.get_by_role("button",name=name,exact=True)
def social(p,route):p.goto(ORIGIN+"/social.html#/"+route)
def sign_in(p,suffix="",public=True):
    mailbox=Path(os.environ["SS07_BROWSER_MAILBOX"]);mailbox.unlink(missing_ok=True)
    p.goto(ORIGIN+"/account.html#/me")
    p.get_by_role("link",name="Sign in with email or passkey").click()
    p.wait_for_url(AUTH+"/sso/authorize?*")
    p.locator("#email").fill(os.environ["SS07_BROWSER_EMAIL"+suffix]);button(p,"Send verification code").click()
    expect(p.locator("#secret")).to_be_visible()
    for _ in range(100):
        if mailbox.exists() and len(mailbox.read_text())==43:break
        time.sleep(.05)
    p.locator("#secret").fill(mailbox.read_text());button(p,"Verify email").click()
    expect(p.locator("#signed-in")).to_contain_text("Signed in")
    expect(p.locator("#sso-approve")).to_be_enabled();p.locator("#sso-approve").click()
    p.wait_for_url(ORIGIN+"/");p.goto(ORIGIN+"/account.html#/me")
    p.locator("#field-handle").fill(os.environ["SS07_BROWSER_HANDLE"+suffix])
    p.locator("#field-displayName").fill("Social fixture "+(suffix or "1"))
    p.locator("#field-public").set_checked(public);button(p,"Save profile").click()
    expect(p.get_by_role("heading",name="Social fixture "+(suffix or "1"))).to_be_visible()

import subprocess,tempfile
from PIL import Image
def upload(page,file,alt):
    page.locator("#media-file").set_input_files(str(file))
    page.locator("#media-alt").fill(alt)
    button(page,"Upload or resume").click()
    expect(page.get_by_text(alt+" · Verified",exact=True)).to_be_visible(timeout=45000)
    print("PASS uploaded "+alt,flush=True)
def main():
    results=[];errors=[]
    with tempfile.TemporaryDirectory() as directory,sync_playwright() as pw:
        d=Path(directory);photo=d/"photo.png";other=d/"second.png";gif=d/"loop.gif";video=d/"short.mp4"
        Image.new("RGB",(64,32),"green").save(photo);Image.new("RGB",(32,64),"purple").save(other)
        Image.new("RGB",(32,32),"green").save(gif,save_all=True,append_images=[Image.new("RGB",(32,32),"blue")],duration=200,loop=0)
        subprocess.run(["ffmpeg","-nostdin","-v","error","-f","lavfi","-i","color=c=green:s=64x64:r=24","-t","1","-c:v","libx264","-threads","1","-pix_fmt","yuv420p","-movflags","+faststart","-y",str(video)],check=True)
        browser=pw.chromium.launch(channel="chromium",args=["--no-proxy-server",f"--host-resolver-rules=MAP smokesignals.420integrated.org {endpoint}, MAP auth.420integrated.org {endpoint}, MAP * ~NOTFOUND"])
        try:
            ca=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce",device_scale_factor=1)
            a=ca.new_page();a.on("pageerror",lambda e:errors.append(str(e)));sign_in(a)
            a.goto(ORIGIN+"/signals.html#/new")
            a.locator("#text-1").fill("🌿"*421);expect(a.locator("output").first).to_have_text("421 / 420")
            a.locator("#text-1").fill("🌿"*420);expect(a.locator("output").first).to_have_text("420 / 420")
            a.locator("#text-1").fill("Media gallery #garden");a.locator("#audience").select_option("public")
            button(a,"Save draft").click();expect(a.locator("#article-title")).to_be_visible()
            saved=a.url
            a.locator("#article-title").fill("Long-form story");a.locator("#article-body").fill("Article body "*120)
            a.locator("#content-warning").fill("Sensitive example")
            a.locator("#poll-option-0").fill("Yes");a.locator("#poll-option-1").fill("No")
            button(a,"Save article and poll").click();expect(a.locator("article.signal-card").first.locator(".signal-meta")).to_contain_text("revision 2")
            expect(button(a,"Upload or resume")).to_be_enabled();expect(a.locator("#article-title")).to_have_value("Long-form story")
            upload(a,photo,"Green photograph");upload(a,other,"Purple photograph");upload(a,gif,"Animated example");upload(a,video,"Short video")
            expect(a.get_by_role("button",name="Reveal sensitive content")).to_be_visible()
            expect(a.locator(".rich-gallery img")).to_have_count(0)
            button(a,"Publish saved draft").click()
            expect(a.locator("article.signal-card").first.locator(".signal-meta")).to_contain_text("published")
            expect(button(a,"Reveal sensitive content")).to_be_visible()
            button(a,"Reveal sensitive content").click()
            expect(a.locator(".rich-gallery img")).to_have_count(4)
            expect(a.locator(".rich-article h2")).to_have_text("Long-form story")
            expect(a.get_by_role("img",name="Green photograph")).to_be_visible()
            deadline=time.monotonic()+15
            while not a.locator(".rich-gallery img").evaluate_all("(xs)=>xs.every(x=>x.complete&&x.naturalWidth>0)"):
                assert time.monotonic()<deadline,"thumbnail decode timeout"
                time.sleep(.1)
            button(a,"Play GIF").click();expect(a.get_by_role("img",name="Animated example")).to_have_attribute("src",__import__("re").compile("/content$"))
            print("Checking full Chromium video decoding",flush=True)
            capabilities=a.evaluate("""()=>{const v=document.createElement('video');return {ua:navigator.userAgent,mp4:v.canPlayType('video/mp4; codecs="avc1.640028"'),webm:v.canPlayType('video/webm; codecs="vp9,opus"')}}""")
            print("Browser capabilities",capabilities,flush=True)
            assert capabilities["webm"],capabilities
            # Independently verify the real protected video response through
            # Chromium's host resolver, not the APIRequestContext DNS.
            video_id=a.evaluate("""async id=>{const r=await fetch('/api/v1/rich/'+id,{cache:'no-store'});if(!r.ok)throw Error('rich '+r.status);return (await r.json()).attachments.find(x=>x.mime==='video/webm').id}""",saved.split("/")[-1])
            receipt=a.evaluate("""async id=>{const r=await fetch('/api/v1/rich/uploads/'+id+'/content',{headers:{Range:'bytes=0-11'},cache:'no-store'});const b=new Uint8Array(await r.arrayBuffer());return {status:r.status,type:r.headers.get('content-type'),range:r.headers.get('content-range'),signature:Array.from(b.slice(0,4),x=>x.toString(16).padStart(2,'0')).join(''),bytes:b.length}}""",video_id)
            print("Video range response",receipt,flush=True)
            assert receipt["status"]==206 and receipt["type"]=="video/webm" and receipt["signature"]=="1a45dfa3" and receipt["bytes"]==12,receipt
            button(a,"Load video").click();expect(a.locator("video")).to_be_visible()
            deadline=time.monotonic()+15
            while True:
                state=a.locator("video").evaluate("(v)=>({ready:v.readyState,width:v.videoWidth,height:v.videoHeight,error:v.error?.code||0,network:v.networkState})")
                assert not state["error"],state
                if state["ready"]>=1 and state["width"]>0 and state["height"]>0:break
                assert time.monotonic()<deadline,("video metadata timeout",state)
                time.sleep(.1)
            print("PASS decoded video",flush=True)
            assert a.locator("video").evaluate("(v)=>v.videoWidth>0 && v.videoHeight>0")
            a.locator("video").evaluate("(v)=>{v.muted=true;v.play().catch(e=>{v.dataset.playError=e.name})}")
            deadline=time.monotonic()+10
            while True:
                playback=a.locator("video").evaluate("(v)=>({time:v.currentTime,error:v.error?.code||0,playError:v.dataset.playError||''})")
                assert not playback["error"] and not playback["playError"],playback
                if playback["time"]>0.1:break
                assert time.monotonic()<deadline,("playback did not advance",playback)
                time.sleep(.1)
            print("PASS actual playback clock advanced",playback,flush=True)
            for w,h in views:
                a.set_viewport_size({"width":w,"height":h})
                # A hash-only navigation to the current URL does not reset
                # the DOM; explicitly reload to qualify initial concealment.
                a.goto(saved);a.reload()
                expect(a.locator("#publishing-status")).not_to_contain_text("Request unavailable")
                print(f"Checking fresh viewport {w}x{h}",flush=True)
                expect(a.locator(".rich-gallery img")).to_have_count(0)
                expect(button(a,"Reveal sensitive content")).to_be_visible();button(a,"Reveal sensitive content").click()
                expect(a.locator(".rich-gallery img")).to_have_count(4)
                assert a.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),(w,h)
                print(f"PASS viewport {w}x{h}",flush=True)
                name=f"ss07-{w}x{h}.png";a.screenshot(path=str(OUT/name),full_page=True);results.append({"viewport":[w,h],"status":"PASS","screenshot":name})
            cb=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce",device_scale_factor=1)
            b=cb.new_page();b.on("pageerror",lambda e:errors.append(str(e)));sign_in(b,"2")
            b.goto(saved);expect(button(b,"Reveal sensitive content")).to_be_visible()
            expect(b.locator(".rich-gallery img")).to_have_count(0);button(b,"Reveal sensitive content").click()
            button(b,"Vote: Yes").click();expect(button(b,"Reveal sensitive content")).to_be_visible();button(b,"Reveal sensitive content").click()
            expect(b.get_by_text("Yes · 1 votes · Your vote",exact=True)).to_be_visible()
            expect(button(b,"Vote: Yes")).to_have_count(0)
            media_url=b.locator(".rich-gallery img").first.get_attribute("src")
            a.bring_to_front();a.goto(saved);a.reload();a.locator("#audience").select_option("private");button(a,"Save changes").click()
            expect(a.locator("article.signal-card").first.locator(".signal-meta")).to_contain_text("published · private")
            b.bring_to_front();response=b.goto(ORIGIN+media_url);assert response.status==404
            b.goto(saved);expect(b.locator("#publishing-status")).to_contain_text("Request unavailable (404)")
            a.bring_to_front();a.goto(saved);a.once("dialog",lambda dialog:dialog.accept());button(a,"Delete signal").click()
            expect(a.get_by_role("heading",name="Saved signals and drafts")).to_be_visible()
            response=a.goto(ORIGIN+media_url);assert response.status==404
            assert not errors,errors
            ca.close();cb.close()
        finally:browser.close()
    (OUT/"browser.json").write_text(json.dumps({"viewports":results,"actual_http":True,"character_limit":420,"multi_image":True,"gif":True,"video":True,"video_range":True,"playback_advanced":True,"browser_channel":"chromium","delivery_mime":"video/webm","article":True,"poll":True,"sensitive_reveal":True,"privacy":True,"deletion":True},indent=2)+"\n")
if __name__=="__main__":main()
