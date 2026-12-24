"""Actual two-account visual media playback and UI, using the restricted service."""
import json, os, struct, zlib, subprocess, tempfile, time
from pathlib import Path
from playwright.sync_api import sync_playwright, expect
ORIGIN="https://shutterbud.420integrated.org"
OUT=Path(os.environ["SB06_BROWSER_EVIDENCE"])
ENDPOINT=os.environ["SB06_BROWSER_ENDPOINT"]
assert ENDPOINT.startswith("127.0.0.1:")
def png(width):
    def chunk(k,v):
        return struct.pack(">I",len(v))+k+v+struct.pack(">I",zlib.crc32(k+v)&0xffffffff)
    raw=b"".join(b"\0"+b"\x9a\x71\x35"*width for _ in range(32))
    return b"\x89PNG\r\n\x1a\n"+chunk(b"IHDR",struct.pack(">IIBBBBB",width,32,8,2,0,0,0))+chunk(b"IDAT",zlib.compress(raw))+chunk(b"IEND",b"")
def wait_property(locator, predicate, label, timeout=20):
    # Locator.evaluate receives a function directly; no injected string eval.
    # Keep the real application's CSP enabled throughout the qualification.
    deadline=time.monotonic()+timeout
    while time.monotonic()<deadline:
        if locator.evaluate(predicate,timeout=2000):
            return
        time.sleep(0.05)
    raise AssertionError("Timed out: "+label)
def ready(p):
    expect(p.locator("#visual-panel")).to_be_visible()
    expect(p.locator("#visual-status")).to_contain_text("Loaded")
def profile(p,handle):
    p.goto(ORIGIN+"/account")
    expect(p.locator("#profile-panel")).to_be_visible()
    p.locator("#profile [name=handle]").fill(handle)
    p.locator("#profile [name=displayName]").fill("Visual photographer")
    p.locator("#profile [name=public]").check()
    p.get_by_role("button",name="Save profile",exact=True).click()
    ready(p)
def new_visual(p,kind,caption):
    f=p.locator("#visual-create")
    f.locator("[name=kind]").select_option(kind)
    f.locator("[name=audience]").select_option("public")
    f.locator("[name=caption]").fill(caption)
    f.get_by_role("button",name="Create visual draft").click()
    expect(p.locator("#visual-detail")).to_contain_text("draft")
def upload(p,slot,filename,mime,data,alt,captions=""):
    p.locator("#visual-slot").fill(str(slot))
    p.locator("#visual-file").set_input_files({"name":filename,"mimeType":mime,"buffer":data})
    p.locator("#visual-alt").fill(alt)
    p.locator("#visual-captions").fill(captions)
    p.locator("#visual-upload").click()
    expect(p.locator("#visual-status")).to_have_text("Media ready.",timeout=35000)
def publish(p):
    p.locator("#visual-detail").get_by_role("button",name="Publish visual",exact=True).click()
    expect(p.locator("#visual-detail")).to_contain_text("published")
def open_visual(p,mode,caption):
    p.locator("#visual-mode").select_option(mode)
    p.locator("#visual-refresh").click()
    row=p.locator("#visual-list .network-row").filter(has_text=caption)
    expect(row).to_have_count(1)
    row.get_by_role("button",name="Open",exact=True).click()
    expect(p.locator("#visual-detail")).to_contain_text(caption)
def main():
    errors=[]
    with tempfile.TemporaryDirectory() as d:
        path=Path(d)/"clip.webm"
        subprocess.run(["ffmpeg","-nostdin","-v","error","-f","lavfi","-i","color=c=blue:s=80x144:r=15","-t","2","-c:v","libvpx","-threads","1","-an","-f","webm",str(path)],check=True)
        clip=path.read_bytes()
    with sync_playwright() as pw:
        browser=pw.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP shutterbud.420integrated.org {ENDPOINT}, MAP * ~NOTFOUND"])
        try:
            contexts=[]
            for suffix in ("A","B"):
                c=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce")
                c.add_cookies([{"name":os.environ["SB06_BROWSER_COOKIE_NAME"],"value":os.environ["SB06_BROWSER_COOKIE_"+suffix],"url":ORIGIN,"httpOnly":True,"secure":True,"sameSite":"Lax"}])
                p=c.new_page();p.on("pageerror",lambda e:errors.append(str(e)))
                profile(p,os.environ["SB06_BROWSER_HANDLE_"+suffix]);contexts.append((c,p))
            ca,a=contexts[0];cb,b=contexts[1]
            a.bring_to_front();a.goto(ORIGIN+"/account");ready(a)
            new_visual(a,"exposure","Exposure browser fixture")
            upload(a,1,"one.png","image/png",png(40),"First story frame")
            upload(a,2,"two.png","image/png",png(41),"Second story frame")
            a.locator("#visual-detail").get_by_role("button",name="Next frame").click()
            expect(a.locator("#visual-detail img")).to_have_attribute("alt","Second story frame")
            wait_property(a.locator("#visual-detail img"),"(img)=>img.naturalWidth > 0","decoded story image")
            publish(a)
            new_visual(a,"reel","Vertical browser reel")
            upload(a,1,"clip.webm","video/webm",clip,"Vertical blue video","WEBVTT\n\n00:00.000 --> 00:01.000\n[Silent blue frame]\n")
            publish(a)
            b.bring_to_front();navigation=b.goto(ORIGIN+"/account");ready(b)
            assert navigation is not None and navigation.ok
            csp=navigation.headers["content-security-policy"]
            open_visual(b,"exposures","Exposure browser fixture")
            b.locator("#visual-detail").get_by_role("button",name="Next frame").click()
            expect(b.locator("#visual-detail img")).to_have_attribute("alt","Second story frame")
            open_visual(b,"reels","Vertical browser reel")
            video=b.locator("#visual-detail video")
            expect(video).to_be_visible()
            expect(video).to_have_attribute("aria-label","Vertical blue video")
            wait_property(video,"(v)=>v.readyState >= 2","decoded Reel frame")
            assert video.evaluate("(v)=>v.controls && v.videoHeight > v.videoWidth && v.duration>0")
            assert video.evaluate("(v)=>v.poster.includes('/preview/1')")
            wait_property(b.locator("#visual-detail track"),"(track)=>track.readyState === 2","loaded caption track")
            assert video.evaluate("(v)=>v.textTracks.length===1 && v.textTracks[0].cues.length===1")
            # Direct function invocation retains the browser security policy.
            video.evaluate("(v)=>v.play()")
            wait_property(video,"(v)=>v.currentTime > 0.2 && !v.paused","real playback advancement")
            video.evaluate("(v)=>v.pause()")
            assert video.evaluate("(v)=>v.paused")
            video.evaluate("(v)=>{v.currentTime=1.1}")
            wait_property(video,"(v)=>!v.seeking && v.currentTime >= 1 && v.paused","completed seek while paused")
            layouts=[]
            for width in (320,390,768,1440):
                b.set_viewport_size({"width":width,"height":844})
                metrics=b.evaluate("()=>({width:document.documentElement.clientWidth,scrollWidth:document.documentElement.scrollWidth})")
                assert metrics["scrollWidth"]<=metrics["width"],metrics
                layouts.append(metrics)
            assert "script-src 'self'" in csp and "unsafe-eval" not in csp,csp
            assert not errors,errors
            ca.close();cb.close()
        finally:browser.close()
    (OUT/"browser.json").write_text(json.dumps({"real_scoped_sessions":2,"story_carousel":True,"reel_upload":True,"native_playback":True,"pause_seek":True,"caption_cues":True,"vertical":True,"preview":True,"layouts":layouts,"page_errors":0,"csp_unsafe_eval_disabled":True},indent=2)+"\n")
    print("PASS Chromium authenticated story carousel and Reel playback")
if __name__=="__main__":main()
