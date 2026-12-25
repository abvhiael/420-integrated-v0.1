"""SB-05: real scoped 420ID sessions, restricted HTTP backend and PostgreSQL in Chromium."""
import json, os, struct, zlib, subprocess, re
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

ORIGIN="https://shutterbud.420integrated.org"
OUT=Path(os.environ["SB05_BROWSER_EVIDENCE"])
ENDPOINT=os.environ["SB05_BROWSER_ENDPOINT"]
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
                c.add_cookies([{"name":os.environ["SB05_BROWSER_COOKIE_NAME"],"value":os.environ["SB05_BROWSER_COOKIE_"+suffix],"url":ORIGIN,"httpOnly":True,"secure":True,"sameSite":"Lax"}])
                p=c.new_page()
                p.on("pageerror",lambda e:errors.append(str(e)))
                create_profile(p,os.environ["SB05_BROWSER_HANDLE_"+suffix])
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
            # Populate a real 60-photo fixture after authenticated profile creation;
            # no fake browser response or synthetic DOM is used.
            if os.getenv("SB20_GALLERY_FIXTURE")=="1":
                handle=os.environ["SB05_BROWSER_HANDLE_A"]
                assert re.fullmatch(r"[a-z0-9_]{3,30}",handle)
                dsn=os.environ["SB03_OPERATOR_DSN"]
                assert dsn=="postgres://account420_test:local_test_only@127.0.0.1:5432/shutterbud?sslmode=disable"
                raw=png(40).hex()
                sql=f"""BEGIN;
                CREATE TEMP TABLE sb20_fixture AS SELECT gen_random_uuid() id,n,subject FROM shutterbud.profiles CROSS JOIN generate_series(1,60) n WHERE handle='{handle}';
                INSERT INTO shutterbud.posts(id,owner,state,audience,caption,published_at) SELECT id,subject,'published','public','Gallery fixture',clock_timestamp() FROM sb20_fixture;
                INSERT INTO shutterbud.post_images(post_id,slot,content,alt) SELECT id,1,decode('{raw}','hex'),'Gallery fixture' FROM sb20_fixture;
                INSERT INTO shutterbud.galleries(id,owner,kind,title,audience) SELECT 'b0200000-0000-4000-8000-000000004444',subject,'contact-sheet','SB20 pagination fixture','public' FROM sb20_fixture LIMIT 1;
                INSERT INTO shutterbud.gallery_posts(gallery_id,post_id,position) SELECT 'b0200000-0000-4000-8000-000000004444',id,n FROM sb20_fixture;
                COMMIT;"""
                subprocess.run(["psql",dsn,"-v","ON_ERROR_STOP=1","-q"],input=sql,text=True,check=True)
                b.locator("#publication-mode").select_option("galleries")
                b.locator("#publication-refresh").click()
                row=b.locator("#publication-list .network-row").filter(has_text="SB20 pagination fixture")
                expect(row).to_have_count(1)
                row.get_by_role("button",name="Open",exact=True).click()
                detail=b.locator("#publication-detail")
                expect(detail.locator("img")).to_have_count(25)
                expect(detail.locator("img").first).to_have_attribute("loading","lazy")
                seen=set(detail.locator("img").evaluate_all("(xs)=>xs.map(x=>x.src)"))
                for expected in (25,10):
                    detail.get_by_role("button",name="Next photographs").click()
                    expect(detail.locator("img")).to_have_count(expected)
                    b.wait_for_function("prev=>!prev.includes(document.querySelector('#publication-detail img')?.src)",arg=list(seen))
                    page=set(detail.locator("img").evaluate_all("(xs)=>xs.map(x=>x.src)"))
                    assert not seen.intersection(page)
                    seen.update(page)
                assert len(seen)==60
                expect(detail.get_by_role("button",name="Next photographs")).to_have_count(0)
                for width in (320,390,768,1440):
                    b.set_viewport_size({"width":width,"height":844})
                    assert b.locator("html").evaluate("(e)=>e.scrollWidth<=e.clientWidth"),width
                detail.get_by_role("button",name="First page").click()
                expect(detail.locator("img")).to_have_count(25)
                (OUT/"gallery-pagination.json").write_text(json.dumps({"photos":60,"pages":[25,25,10],"widths":[320,390,768,1440],"distinct":len(seen),"lazy":True},indent=2)+"\n")
                print("SB20 actual authenticated gallery pagination PASS")
            (OUT/"layout.json").write_text(json.dumps(layouts,indent=2)+"\n")
            assert not errors,errors
            ca.close();cb.close()
        finally:
            browser.close()
    (OUT/"browser.json").write_text(json.dumps({"two_actual_scoped_sessions":True,"profile_ui":True,"draft":True,"carousel_upload":2,"carousel_navigation":True,"image_alt":True,"publish":True,"second_account_read":True,"like":True,"save":True,"comment":True,"mobile_no_horizontal_overflow":True,"layout_widths":[390,320,768,1440],"page_errors":0},indent=2)+"\n")
    print("PASS Chromium authenticated two-account publishing and carousel")
if __name__=="__main__":main()
