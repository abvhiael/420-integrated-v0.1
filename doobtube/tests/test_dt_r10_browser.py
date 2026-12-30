"""Real browser playback of the built watch client against a bounded local delivery fixture."""
import json, os, re, subprocess, tempfile, threading, time, unittest
from pathlib import Path
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from datetime import datetime, timezone, timedelta
from playwright.sync_api import sync_playwright

ASSET="dt-"+"a"*64
ROOT=Path(__file__).resolve().parents[1]/"web"/"dist"
MEDIA="/native/media/v1"
class Handler(SimpleHTTPRequestHandler):
    def __init__(self,*args,**kw):super().__init__(*args,directory=str(ROOT),**kw)
    def log_message(self,*args):pass
    def data(self,obj):
        raw=json.dumps(obj).encode();self.send_response(200);self.send_header("Content-Type","application/json");self.send_header("Cache-Control","no-store");self.send_header("Content-Length",str(len(raw)));self.end_headers();self.wfile.write(raw)
    def envelope(self,obj):self.data({"version":"v1","data":obj})
    def do_GET(self):
        s=self.server;p=self.path.split("?")[0]
        if p=="/runtime-config.json":
            cfg=json.loads((ROOT/"runtime-config.json").read_text());base="http://127.0.0.1:"+str(s.server_port)
            cfg["network"]={"chainId":420,"network":"testnet"};cfg["services"]["doobtube"]["baseUrl"]=base;cfg["services"]["media"]["baseUrl"]=base+"/native/media"
            return self.data(cfg)
        if p==MEDIA+"/compatibility":return self.envelope({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":420,"network":"testnet"})
        if p==MEDIA+"/capabilities":return self.envelope({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{"media.video_publication_v1":True}})
        if p=="/v1/feed":return self.envelope({"items":[],"next_cursor":""})
        if p==MEDIA+"/publications/"+ASSET:
            if s.revoked:return self.send_error(404)
            return self.envelope({"id":ASSET,"status":"PUBLISHED","visibility":"PUBLIC","version":1,"mime_type":s.mime})
        if p==MEDIA+"/publications/"+ASSET+"/locator":
            if s.revoked:return self.send_error(403)
            s.issued+=1
            ticket=str(s.issued)+("a"*90)+"."+("b"*43)
            return self.envelope({"path":MEDIA+"/playback/"+ASSET+"/"+ticket,"expires_at":(datetime.now(timezone.utc)+timedelta(seconds=60)).isoformat(),"version":1,"mime_type":s.mime})
        if p.startswith(MEDIA+"/playback/"+ASSET+"/"):
            if s.revoked:return self.send_error(403)
            if s.fail_once:s.fail_once=False;return self.send_error(503)
            raw=s.video;length=len(raw);start=0;end=length-1;rg=self.headers.get("Range")
            if rg:
                m=re.fullmatch(r"bytes=(\d+)-(\d*)",rg)
                if not m:return self.send_error(416)
                start=int(m[1]);end=min(end,int(m[2])) if m[2] else end
                if start>end:return self.send_error(416)
            s.ranges.append((start,end))
            self.send_response(206 if rg else 200)
            self.send_header("Content-Type",s.mime);self.send_header("Content-Length",str(end-start+1));self.send_header("Accept-Ranges","bytes");self.send_header("Cache-Control","private, no-store")
            if rg:self.send_header("Content-Range",f"bytes {start}-{end}/{length}")
            self.end_headers()
            try:
                for i in range(start,end+1,8192):
                    chunk=raw[i:min(i+8192,end+1)];self.wfile.write(chunk);self.wfile.flush()
                    if s.slow:time.sleep(len(chunk)/64000)
            except (BrokenPipeError,ConnectionResetError):pass
            return
        return super().do_GET()
class WatchTests(unittest.TestCase):
    def test_browser(self):
        engine=os.environ["DT10_BROWSER"];mime="video/mp4" if engine=="webkit" else "video/webm"
        with tempfile.TemporaryDirectory() as tmp:
            file=Path(tmp)/("clip.mp4" if engine=="webkit" else "clip.webm")
            codec=["-c:v","libx264","-pix_fmt","yuv420p","-movflags","+faststart"] if engine=="webkit" else ["-c:v","libvpx","-b:v","160k","-deadline","realtime"]
            subprocess.run(["ffmpeg","-v","error","-f","lavfi","-i","testsrc2=size=320x180:rate=15","-t","12","-an",*codec,str(file)],check=True)
            s=ThreadingHTTPServer(("127.0.0.1",0),Handler);s.video=file.read_bytes();s.mime=mime;s.revoked=False;s.fail_once=True;s.issued=0;s.ranges=[];s.slow=True
            t=threading.Thread(target=s.serve_forever,daemon=True);t.start()
            try:
                with sync_playwright() as pw:
                    browser=getattr(pw,engine).launch()
                    page=browser.new_page(viewport={"width":390,"height":844},device_scale_factor=2,has_touch=True)
                    page.on("pageerror",lambda e:print("pageerror",str(e),flush=True))
                    page.on("console",lambda msg:print("console",msg.type,msg.text,flush=True) if msg.type=="error" else None)
                    page.on("response",lambda res:print("response",res.status,res.url.split("/playback/")[0],flush=True))
                    page.goto("http://127.0.0.1:"+str(s.server_port)+"/#/watch/"+ASSET)
                    try:page.wait_for_function("document.querySelector('#player').readyState >= 1",timeout=35000)
                    except Exception:
                        print("watch diagnostics",page.evaluate("""()=>{let p=document.querySelector('#player');return {hash:location.hash,global:document.querySelector('#global-status').textContent,watch:document.querySelector('#playback-state').textContent,src:!!p.getAttribute('src'),ready:p.readyState,network:p.networkState,error:p.error?.message,codec:p.canPlayType('video/webm')}}"""),"issued",s.issued,"ranges",s.ranges,flush=True)
                        raise
                    self.assertGreaterEqual(s.issued,2,"failed initial delivery must renew locator")
                    page.evaluate("async()=>{let p=document.querySelector('#player');p.muted=true;await p.play()}")
                    page.wait_for_function("document.querySelector('#player').currentTime>0.5",timeout=20000)
                    page.evaluate("document.querySelector('#player').currentTime=7")
                    page.wait_for_function("document.querySelector('#player').currentTime>7.1&&!document.querySelector('#player').seeking",timeout=20000)
                    self.assertTrue(s.ranges)
                    page.locator("#caption-file").set_input_files({"name":"local.vtt","mimeType":"text/vtt","buffer":b"WEBVTT\n\n00:00:00.000 --> 00:00:11.900\nLocal test caption\n"})
                    page.wait_for_function("document.querySelector('#player track')?.track.cues?.length===1",timeout=10000)
                    self.assertEqual(page.locator("#player track").evaluate("(t)=>t.track.cues[0].text"),"Local test caption")
                    self.assertEqual(page.locator("#player track").evaluate("(t)=>t.track.mode"),"showing")
                    s.revoked=True
                    page.locator("#playback-refresh").click()
                    page.wait_for_function("!document.querySelector('#player').getAttribute('src')",timeout=10000)
                    self.assertEqual(page.locator("#player track").count(),0)
                    self.assertTrue(page.locator("#caption-file").is_disabled())
                    browser.close()
            finally:s.shutdown();s.server_close();t.join(2)
if __name__=="__main__":unittest.main()
