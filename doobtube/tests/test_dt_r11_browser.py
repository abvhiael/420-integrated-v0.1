"""Real browser playback of the built watch client against a bounded local delivery fixture."""
import json, os, re, subprocess, tempfile, threading, time, unittest
from pathlib import Path
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from datetime import datetime, timezone, timedelta
from playwright.sync_api import sync_playwright

ASSET="10000000-0000-4000-8000-000000000001"
W="0x"+"a"*40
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
            cfg["features"]["live_viewing"]=True
            return self.data(cfg)
        if p==MEDIA+"/compatibility":return self.envelope({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"minimum_client_major":1,"chain_id":420,"network":"testnet"})
        if p==MEDIA+"/capabilities":return self.envelope({"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"features":{"media.browser_broadcast_v1":True}})
        if p=="/v1/feed":return self.envelope({"items":[],"next_cursor":""})
        if p==MEDIA+"/broadcast-viewers":
            v=dict(id=ASSET,controller=W,stream_ref="0x"+"b"*64,status="LIVE",protocol="webm-clip-v1",title="Fixture live",sequence=1,expires_at="2099-01-01T00:00:00Z")
            return self.envelope({"items":[] if s.revoked else [v]})
        if p==MEDIA+"/broadcast-viewers/"+ASSET+"/1":
            if s.revoked:return self.send_error(404)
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
class BroadcastBrowser(unittest.TestCase):
    def test_browser(self):
        import base64
        with tempfile.TemporaryDirectory() as tmp:
            file=Path(tmp)/"clip.mp4"
            subprocess.run(["ffmpeg","-v","error","-f","lavfi","-i","testsrc2=size=320x180:rate=15","-t","3","-an","-c:v","libx264","-pix_fmt","yuv420p","-movflags","+faststart",str(file)],check=True)
            s=ThreadingHTTPServer(("127.0.0.1",0),Handler);s.video=file.read_bytes();s.mime="video/mp4";s.revoked=False;s.ranges=[];s.slow=False
            t=threading.Thread(target=s.serve_forever,daemon=True);t.start()
            try:
                with sync_playwright() as pw:
                    browser=pw.chromium.launch(channel="chrome",args=["--use-fake-device-for-media-stream","--use-fake-ui-for-media-stream","--autoplay-policy=no-user-gesture-required"])
                    page=browser.new_page(viewport={"width":390,"height":844},has_touch=True)
                    page.on("pageerror",lambda e:print("pageerror",str(e),flush=True))
                    page.goto("http://127.0.0.1:"+str(s.server_port)+"/#/live")
                    page.locator("#live-view-list button").first.click(timeout=15000)
                    try:page.wait_for_function("document.querySelector('#live-viewer').readyState>=1",timeout=15000)
                    except Exception:
                        print("viewer diagnostics",page.evaluate("""()=>{const p=document.querySelector('#live-viewer');return {src:p.getAttribute('src'),state:p.readyState,network:p.networkState,error:p.error?.message,codec:p.canPlayType('video/mp4; codecs="avc1.42E01E"'),status:document.querySelector('#live-view-state').textContent}}"""),"ranges",s.ranges,flush=True)
                        raise
                    page.evaluate("async()=>{const p=document.querySelector('#live-viewer');p.muted=true;await p.play()}")
                    page.wait_for_function("document.querySelector('#live-viewer').currentTime>0.2",timeout=15000)
                    s.revoked=True
                    page.locator("#live-view-refresh").click()
                    page.wait_for_function("!document.querySelector('#live-viewer').getAttribute('src')",timeout=10000)
                    result=page.evaluate("""async()=>{const m=await import('/core/broadcast.js');const s=await m.openCapture(true);const c=new AbortController();try{const b=await m.recordClip(s,c.signal);return {b,tracks:s.getTracks().length}}finally{for(const t of s.getTracks())t.stop()}}""")
                    self.assertGreaterEqual(result["tracks"],2)
                    raw=base64.b64decode(result["b"]);self.assertLessEqual(len(raw),48*1024);self.assertEqual(raw[:4],bytes.fromhex("1a45dfa3"))
                    captured=Path(tmp)/"capture.webm";captured.write_bytes(raw)
                    probe=subprocess.check_output(["ffprobe","-v","error","-show_streams","-of","json",str(captured)])
                    self.assertIn("video",[x["codec_type"] for x in json.loads(probe)["streams"]])
                    browser.close()
            finally:s.shutdown();s.server_close();t.join(2)
if __name__=="__main__":unittest.main()
