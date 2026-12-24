"""SB-08: real scoped 420ID sessions, restricted HTTP backend and PostgreSQL in Chromium."""
import json, os, struct, zlib
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

ORIGIN="https://shutterbud.420integrated.org"
OUT=Path(os.environ["SB08_BROWSER_EVIDENCE"])
ENDPOINT=os.environ["SB08_BROWSER_ENDPOINT"]
assert ENDPOINT.startswith("127.0.0.1:")
def png(width):
    def chunk(k,v):
        return struct.pack(">I",len(v))+k+v+struct.pack(">I",zlib.crc32(k+v)&0xffffffff)
    raw=b"".join(b"\0"+b"\x9a\x71\x35"*width for _ in range(32))
    return b"\x89PNG\r\n\x1a\n"+chunk(b"IHDR",struct.pack(">IIBBBBB",width,32,8,2,0,0,0))+chunk(b"IDAT",zlib.compress(raw))+chunk(b"IEND",b"")
def ready(p):
    expect(p.locator("#publishing-panel")).to_be_visible()
    expect(p.locator("#publication-status")).to_contain_text("Loaded")
def create_profile(p,handle):
    p.goto(ORIGIN+"/account")
    expect(p.locator("#profile-panel")).to_be_visible()
    p.locator("#profile [name=handle]").fill(handle)
    p.locator("#profile [name=displayName]").fill("Browser photography")
    p.locator("#profile [name=public]").check()
    p.locator("#profile [name=discoverable]").check()
    p.get_by_role("button",name="Save profile",exact=True).click()
    ready(p)
def open_post(p,caption):
    row=p.locator("#publication-list .network-row").filter(has_text=caption)
    expect(row).to_have_count(1)
    row.get_by_role("button",name="Open",exact=True).click()
    expect(p.locator("#publication-detail")).to_contain_text(caption)
def main():
    errors=[]
    with sync_playwright() as pw:
        browser=pw.chromium.launch(args=["--no-proxy-server",f"--host-resolver-rules=MAP shutterbud.420integrated.org {ENDPOINT}, MAP * ~NOTFOUND"])
        try:
            contexts=[]
            for suffix in ("A","B"):
                c=browser.new_context(ignore_https_errors=True,viewport={"width":1440,"height":900},reduced_motion="reduce")
                c.add_cookies([{"name":os.environ["SB08_BROWSER_COOKIE_NAME"],"value":os.environ["SB08_BROWSER_COOKIE_"+suffix],"url":ORIGIN,"httpOnly":True,"secure":True,"sameSite":"Lax"}])
                p=c.new_page()
                p.on("pageerror",lambda e:errors.append(str(e)))
                create_profile(p,os.environ["SB08_BROWSER_HANDLE_"+suffix])
                contexts.append((c,p))
            ca,a=contexts[0];cb,b=contexts[1]
            a.bring_to_front();a.goto(ORIGIN+"/account");ready(a)
            a.locator("#publication-form [name=audience]").select_option("public")
            a.locator("#publication-form [name=caption]").fill("Chromium prairie carousel")
            a.locator("#publication-form [name=hashtags]").fill("#film #prairie")
            a.locator("#publication-form").get_by_role("button",name="Create draft").click()
            expect(a.locator("#publication-detail h3")).to_contain_text("draft")
            for slot in (1,2):
                a.locator("#publication-slot").fill(str(slot))
                a.locator("#publication-file").set_input_files({"name":f"photo{slot}.png","mimeType":"image/png","buffer":png(40+slot)})
                a.locator("#publication-alt").fill(f"Prairie photograph {slot}")
                a.locator("#publication-upload").click()
                expect(a.locator("#publication-detail")).to_contain_text(f"1 / {slot}")
            a.locator("#publication-detail").get_by_role("button",name="Next",exact=True).click()
            expect(a.locator("#publication-detail img")).to_have_attribute("alt","Prairie photograph 2")
            expect(a.locator("#publication-detail img")).to_be_visible()
            a.wait_for_function("document.querySelector('#publication-detail img')?.naturalWidth > 0")
            a.locator("#publication-detail").get_by_role("button",name="Publish",exact=True).click()
            expect(a.locator("#publication-detail h3")).to_contain_text("published")
            b.bring_to_front();b.goto(ORIGIN+"/account");ready(b)
            open_post(b,"Chromium prairie carousel")
            b.locator("#publication-detail").get_by_role("button",name="Like",exact=True).click()
            expect(b.locator("#publication-detail")).to_contain_text("1 likes")
            b.locator("#publication-detail").get_by_role("button",name="Save",exact=True).click()
            expect(b.locator("#publication-detail").get_by_role("button",name="Unsave",exact=True)).to_be_visible()
            b.locator("#publication-detail").get_by_role("textbox",name="Comment",exact=True).fill("Browser comment")
            b.locator("#publication-detail").get_by_role("button",name="Send comment",exact=True).click()
            expect(b.locator("#publication-detail")).to_contain_text("Browser comment")
            expect(b.locator("#experience-status")).to_contain_text("Loaded")
            expect(b.locator("#feed-items")).to_contain_text("Chromium prairie carousel")
            b.locator("#feed-mode").select_option("tag")
            b.locator("#feed-term").fill("prairie")
            b.locator("#feed-refresh").click()
            expect(b.locator("#feed-items article")).to_have_count(1)
            b.locator("#feed-items").get_by_role("button",name="Open photograph",exact=True).click()
            expect(b.locator("#experience-detail")).to_contain_text("Chromium prairie carousel")
            b.locator("#feed-account").fill(os.environ["SB08_BROWSER_HANDLE_A"])
            b.locator("#feed-accounts-search").click()
            expect(b.locator("#feed-accounts")).to_contain_text(os.environ["SB08_BROWSER_HANDLE_A"])
            b.locator("#feed-items").get_by_role("button",name="Hide photograph").click()
            expect(b.locator("#feed-items")).to_contain_text("No visible photographs")
            a.bring_to_front();a.goto(ORIGIN+"/account");ready(a)
            expect(a.locator("#experience-status")).to_contain_text("Loaded")
            a.locator("#notice-refresh").click()
            expect(a.locator("#notice-items")).to_contain_text("like")
            expect(a.locator("#notice-items")).to_contain_text("comment")
            a.locator("#notice-items").get_by_role("button",name="Mark read").first.click()
            expect(a.locator("#notice-items")).to_contain_text("read")
            layouts=[]
            for width in (390,320,768,1440):
                b.set_viewport_size({"width":width,"height":844})
                expect(b.locator("#publication-detail")).to_contain_text("Browser comment")
                metrics=b.evaluate("""() => {
                  const root=document.documentElement;
                  const controls=[...document.querySelectorAll('input:not([type=hidden]),textarea,select,button')].filter(e=>e.getClientRects().length);
                  return {width:root.clientWidth,scrollWidth:root.scrollWidth,
                    overflowControls:controls.filter(e=>{const r=e.getBoundingClientRect();return r.left<0||r.right>root.clientWidth+0.5;}).map(e=>({id:e.id,name:e.name,tag:e.tagName,type:e.type,right:e.getBoundingClientRect().right})),
                    gridOverflow:[...document.querySelectorAll('label')].filter(e=>e.getClientRects().length&&e.scrollWidth>e.clientWidth+1).map(e=>e.textContent.trim().slice(0,100))};
                }""")
                assert b.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),metrics
                assert not metrics["overflowControls"] and not metrics["gridOverflow"],metrics
                layouts.append(metrics)
            (OUT/"layout.json").write_text(json.dumps(layouts,indent=2)+"\n")
            assert not errors,errors
            ca.close();cb.close()
        finally:
            browser.close()
    (OUT/"browser.json").write_text(json.dumps({"two_actual_scoped_sessions":True,"profile_ui":True,"draft":True,"carousel_upload":2,"carousel_navigation":True,"image_alt":True,"publish":True,"second_account_read":True,"like":True,"save":True,"comment":True,"mobile_no_horizontal_overflow":True,"layout_widths":[390,320,768,1440],"page_errors":0,"tag_feed":True,"account_search":True,"hide_filter":True,"notice_read":True},indent=2)+"\n")
    print("PASS Chromium authenticated publishing, feed, search, filtering and notifications")
if __name__=="__main__":main()
