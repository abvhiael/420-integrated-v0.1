"""Browser accessibility smoke for BnB host preview (no live Identity authority)."""
from pathlib import Path
import subprocess
from playwright.sync_api import sync_playwright, expect

PAGE = Path(__file__).resolve().parents[3] / "web" / "bnb" / "index.html"
with sync_playwright() as p:
    browser = p.chromium.launch(headless=True)

    # Capture the actual registered assets on the four direct HTTP routes.
    import importlib.util
    import os
    from http.server import ThreadingHTTPServer
    from threading import Thread
    spec = importlib.util.spec_from_file_location("bnb_visual_server", PAGE.parents[2] / "services" / "420bnb" / "web_server.py")
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    original_cwd = Path.cwd()
    output = original_cwd / "artifacts" / "bnb-four-page"
    output.mkdir(parents=True, exist_ok=True)
    mod.UI.html = PAGE.read_bytes()
    mod.UI.csp = mod.policy(mod.UI.html)
    os.chdir(PAGE.parent)
    server = ThreadingHTTPServer(("127.0.0.1", 0), mod.UI)
    worker = Thread(target=server.serve_forever, daemon=True)
    worker.start()
    visual = browser.new_page(viewport={"width": 1408, "height": 976}, device_scale_factor=1)
    visual_errors = []
    visual.on("pageerror", lambda error: visual_errors.append(str(error)))
    try:
        for name, route, heading in (
            ("home", "/", "A Cannabis-Friendly Getaway Awaits"),
            ("explore", "/explore", "Explore Stays Near You"),
            ("customer", "/dashboard", "Welcome to your dashboard"),
            ("host", "/host/dashboard", "Host Dashboard"),
        ):
            visual.goto(f"http://127.0.0.1:{server.server_port}{route}")
            expect(visual.get_by_role("heading", name=heading, level=1)).to_be_visible()
            for width, height, suffix in ((1408, 976, "desktop"), (390, 844, "mobile")):
                visual.set_viewport_size({"width": width, "height": height})
                visual.evaluate("Promise.all(Array.from(document.images).filter(i=>i.getClientRects().length).map(i=>i.decode()))")
                visual.screenshot(path=str(output / f"{name}-{suffix}.png"), full_page=True, animations="disabled")
                assert visual.evaluate("document.documentElement.scrollWidth <= innerWidth + 1"), (name, width)
                assert visual.evaluate("Array.from(document.images).filter(i=>i.getClientRects().length).every(i=>i.complete && i.naturalWidth>0)"), name
        visual.goto(f"http://127.0.0.1:{server.server_port}/host/dashboard")
        for link in visual.locator('.host-layout a[href^="#"]').all():
            box=link.bounding_box()
            assert box and box["width"]>=44 and box["height"]>=44, link.inner_text()
        assert not visual_errors, visual_errors
    finally:
        visual.close()
        server.shutdown()
        server.server_close()
        worker.join(timeout=3)
        os.chdir(original_cwd)
    page = browser.new_page(viewport={"width": 390, "height": 844})
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.goto(PAGE.as_uri())
    assert page.get_by_role("heading", name="A Cannabis-Friendly Getaway Awaits", level=1, exact=True).count() == 1
    expect(page.locator("#activation-status")).to_contain_text("Test-asset payments: disabled")
    assert page.get_by_role("navigation", name="Main").count() == 1
    assert page.locator("form").count() >= 2
    assert page.locator("#save-draft").is_disabled()
    assert page.locator("#load-drafts").is_disabled()
    assert page.get_by_label("Property title").count() == 1
    assert page.get_by_label("Public region (not street address)").count() == 1
    assert page.get_by_label("420Identity signed session token (held only in memory; never saved)").count() == 1
    page.keyboard.press("Control+Home")
    page.keyboard.press("Tab")
    assert page.evaluate("document.activeElement.classList.contains('skip-link')")
    page.keyboard.press("Enter")
    assert page.evaluate("location.hash === '#main-content'")
    for route, title, visible in (("explore", "Explore Stays Near You", "#region-panel"),
                                   ("guest", "Welcome to your dashboard", "#guest"),
                                   ("host", "Host Dashboard", "#hosting")):
        page.locator(f'[data-nav="{route}"]').click()
        expect(page.get_by_role("heading", name=title, level=1)).to_be_visible()
        expect(page.locator(visible)).to_be_visible()
    page.get_by_role("button", name="Clear session").click()
    assert page.evaluate("document.activeElement.id === 'host-token'")
    for width in (320, 390, 768, 1366):
        page.set_viewport_size({"width":width,"height":844})
        assert page.evaluate("document.documentElement.scrollWidth <= window.innerWidth + 1"), width
    page.emulate_media(reduced_motion="reduce")
    assert page.evaluate("matchMedia('(prefers-reduced-motion: reduce)').matches")
    page.get_by_role("button", name="Clear session").click()
    assert "Not signed in." in page.locator("#host-status").inner_text()
    assert not errors, errors
    page.keyboard.press("Tab")
    assert page.evaluate("document.activeElement !== document.body")
    axe = subprocess.check_output(["node","-p","require.resolve('axe-core/axe.min.js')"],text=True).strip()
    for width,height in ((390,844),(1366,768)):
        page.set_viewport_size({"width":width,"height":height})
        page.add_script_tag(content=Path(axe).read_text())
        report=page.evaluate("async () => axe.run(document,{runOnly:{type:'tag',values:['wcag2a','wcag2aa','wcag21a','wcag21aa','wcag22aa']}})")
        assert not report["violations"],[(v["id"],v["nodes"][0]["target"]) for v in report["violations"]]
    # Browser journeys with deterministic API stubs; no external Identity
    # authority or manual screen-reader acceptance is simulated as genuine.
    session=browser.new_page(viewport={"width":390,"height":844})
    listing_id="00000000-0000-0000-0000-000000000123"
    recovery={"state":"pending"}
    def stub(route):
        url=route.request.url
        if url.endswith("/"):
            route.fulfill(status=200,content_type="text/html",body=PAGE.read_text())
        elif url.endswith("/v1/bnb/activation"):
            route.fulfill(json={"schema":"420.bnb.activation-status.v1","capabilities":{
                "discovery":True,"reservation_requests":True,"booking_confirmation":False,"test_asset_payments":False}})
        elif "/v1/bnb/search?" in url or url.endswith("/v1/bnb/listings"):
            route.fulfill(json=[{"id":listing_id,"title":"Accessible cabin","public_region":"Prairies",
                                 "capacity":2,"nightly_minor":1000,"currency":"CAD"}])
        elif url.endswith("/v1/bnb/listings/"+listing_id):
            route.fulfill(json={"id":listing_id,"title":"Accessible cabin","public_region":"Prairies",
                "capacity":2,"nightly_minor":1000,"currency":"CAD","reviews":[]})
        elif url.endswith("/v1/bnb/account/saved-stays/"+listing_id):
            route.fulfill(json={"saved":True})
        elif url.endswith("/v1/bnb/account/saved-stays"):
            route.fulfill(json=[{"id":listing_id,"title":"Accessible cabin","public_region":"Prairies"}])
        elif url.endswith("/v1/bnb/account/hosting"):
            route.fulfill(json=[{"id":listing_id,"title":"Draft cabin","public_region":"Prairies",
                "status":"draft","version":1,"owner":True}])
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/host-reservations"):
            route.fulfill(json=[] if recovery["state"]=="pending" else [{"id":"00000000-0000-0000-0000-000000000126","state":"recovery_required","checkin":"2027-02-10","checkout":"2027-02-12","confirmed":False}])
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/host-requests"):
            route.fulfill(json=[])
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/calendar"):
            route.fulfill(json=[])
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/notifications"):
            if recovery["state"]=="pending":route.fulfill(status=503,json={"detail":"PROVIDER_UNAVAILABLE"})
            else:route.fulfill(json=[{"id":"notice-r11","type":"confirmation_withdrawn","created_at":"2027-01-01T00:00:00Z","delivery_status":"in_app_only"}])
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/earnings"):
            route.fulfill(json={"payment_authority":"420Pay","bnb_custody":False,"rows":[]})
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/managers"):
            route.fulfill(json=[])
        elif url.endswith("/v1/bnb/account/reservations"):
            route.fulfill(json=[{"id":"00000000-0000-0000-0000-000000000126",
                "title":"Accessible cabin","state":{"pending":"payment_pending","revoked":"recovery_required","restored":"confirmed"}[recovery["state"]],
                "recovery_notices":[] if recovery["state"]=="pending" else [{"id":"notice-r11","type":"confirmation_withdrawn","created_at":"2027-01-01T00:00:00Z"}],
                "checkin":"2027-02-10","checkout":"2027-02-12",
                "confirmed":recovery["state"]=="restored","request_id":"00000000-0000-0000-0000-000000000125"}])
        elif "/v1/bnb/reservations/" in url and url.endswith("/payment"):
            route.fulfill(json={"payment_state":"finalized" if recovery["state"]=="restored" else "recovery_required","confirmed":recovery["state"]=="restored",
                                "wallet_execution_available":False})
        elif "/v1/bnb/reservations/" in url and url.endswith("/cancel"):
            route.fulfill(json={"state":"cancelled","refund_status":"not_applicable",
                                "confirmed":False})
        elif "/v1/bnb/reservations/" in url and url.endswith("/settlement"):
            route.fulfill(json={"recovery_required":True,"payout_suspended":True,"refunded_amount":"0","asset":"native:$420"})
        elif "/v1/bnb/reservations/" in url and url.endswith("/receipt"):
            if recovery["state"]=="pending":route.fulfill(status=404,json={"detail":"NOT_FINALIZED"})
            else:route.fulfill(json={"confirmation_current":recovery["state"]=="restored","receipt_hash":"0x"+("b" if recovery["state"]=="restored" else "a")*64})
        elif "/v1/bnb/booking-requests/" in url and url.endswith("/messages"):
            route.fulfill(status=201,json={"id":"fixture-message","replayed":False})
        elif "/v1/bnb/availability/local?" in url:
            route.fulfill(json={"units":[{"label":"Suite A","available":2}],"nonbinding":True})
        elif url.endswith("/v1/bnb/quotes"):
            route.fulfill(status=201,json={"id":"sample-quote","expires_at":"2027-02-10T14:00:00Z",
                "start":"2027-02-10T21:00:00+00:00","end":"2027-02-12T17:00:00+00:00",
                "policy_snapshot_text":"{\\\"property_id\\\":\\\"demo\\\"}",
                "currency":"CAD","calculation":{"nights":2,"subtotal_minor":2000,
                "discount_minor":100,"cleaning_minor":200,"service_minor":50,
                "tax_minor":105,"total_minor":2255}})
        elif url.endswith("/v1/bnb/holds") and route.request.method=="POST":
            route.fulfill(status=201,json={"id":"00000000-0000-0000-0000-000000000124","status":"held"})
        elif url.endswith("/v1/bnb/booking-requests") and route.request.method=="POST":
            route.fulfill(status=201,json={"id":"00000000-0000-0000-0000-000000000125",
                                           "state":"requested","confirmed":False})
        elif "/v1/bnb/account/booking-requests?role=" in url:
            route.fulfill(json=[{"id":"00000000-0000-0000-0000-000000000125",
                 "state":"requested","type":"request","deadline":"2027-02-10T14:00:00Z"}])
        elif "/v1/bnb/booking-requests/" in url and route.request.method=="POST":
            route.fulfill(json={"state":"withdrawn","confirmed":False})
        elif url.endswith("/v1/bnb/account/session"):
            route.fulfill(status=201,json={"session_id":"test-session-id","subject":"fixture-host"})
        elif url.endswith("/v1/bnb/account/properties"):
            if route.request.method=="GET":
                route.fulfill(json=[{"id":listing_id,"title":"Draft cabin",
                                     "public_region":"Prairies","status":"draft","version":1}])
            else:route.fulfill(status=201,json={"id":listing_id,"status":"draft","version":1})
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/units"):
            route.fulfill(json=[] if route.request.method=="GET" else {"id":"fixture-unit","version":2})
        elif url.endswith("/v1/bnb/account/properties/"+listing_id+"/reviews"):
            route.fulfill(json=[])
        else:route.fulfill(status=404,json={"detail":"NOT_FOUND"})
    session.route("http://bnb.test/**",stub)
    session.goto("http://bnb.test/")
    expect(session.locator("#activation-status")).to_contain_text("Requests: enabled")
    session.get_by_role("button",name="Refresh public listings").click()
    expect(session.get_by_role("heading",name="Accessible cabin")).to_have_count(1)
    section=session.locator("#listings")
    section.get_by_role("button",name="View listing details").click()
    expect(section).to_contain_text("0 approved review(s)")
    section.get_by_role("button",name="Save stay").click()
    expect(section).to_contain_text("Verify your 420Identity session first.")
    section.get_by_text("Availability and booking",exact=True).click()
    section.get_by_label("Check-in date").fill("2027-02-10")
    section.get_by_label("Check-out date").fill("2027-02-12")
    section.get_by_role("button",name="Check availability").click()
    expect(section).to_contain_text("2 available")
    section.get_by_role("button",name="Request nonbinding itemized quote").click()
    expect(section).to_contain_text("Sign in with a valid 420Identity session first.")
    session.get_by_label("420Identity signed session token (held only in memory; never saved)").fill("test-fixture-only")
    session.get_by_role("button",name="Verify session").click()
    expect(session.locator("#save-draft")).to_be_enabled()
    section.get_by_role("button",name="Save stay").click()
    expect(section).to_contain_text("Stay saved privately.")
    session.locator('[data-nav="guest"]').click()
    session.get_by_role("button",name="Refresh saved stays & reservations").click()
    expect(session.locator("#saved-stays")).to_contain_text("Accessible cabin")
    expect(session.locator("#guest-reservations")).to_contain_text("payment_pending")
    expect(session.locator("#guest-reservations")).to_contain_text("Payment reconciliation required.")
    expect(session.locator("#guest-reservations").get_by_role("button",name="Review authorized invoice in 420Pay")).to_be_hidden()
    expect(session.locator("#guest-reservations").get_by_role("button",name="Cancel unpaid reservation")).to_be_visible()
    session.locator("#guest-reservations").get_by_role("button",name="View receipt").click()
    expect(session.locator("#guest-reservations")).to_contain_text("No independently authorized finalized Pay receipt available.")
    session.locator('[data-nav="home"]').click()
    section.get_by_role("button",name="Request nonbinding itemized quote").click()
    expect(section).to_contain_text("Total 2255 CAD minor units")
    expect(section).to_contain_text("No payment or booking.")
    section.get_by_role("button",name="Submit nonbinding booking request").click()
    expect(section).to_contain_text("Payment and booking confirmation remain unavailable.")
    session.locator('[data-nav="guest"]').click()
    session.get_by_role("button",name="Refresh your booking requests",exact=True).click()
    session.locator('[data-nav="host"]').click()
    session.get_by_role("button",name="Refresh booking requests",exact=True).click()
    guest_inbox=session.locator("#guest-booking-inbox")
    host_inbox=session.locator("#booking-inbox")
    expect(guest_inbox).to_contain_text("Requests you submitted")
    expect(host_inbox).to_contain_text("Requests awaiting your host action")
    expect(guest_inbox).not_to_contain_text("Requests awaiting your host action")
    expect(host_inbox).not_to_contain_text("Requests you submitted")
    expect(guest_inbox.get_by_role("button",name="Accept request (payment pending)",exact=True)).to_have_count(0)
    expect(host_inbox.get_by_role("button",name="Withdraw request",exact=True)).to_have_count(0)
    session.locator('[data-nav="host"]').click()
    session.get_by_role("button",name="Refresh host workspace").click()
    expect(session.locator("#host-workspace")).to_contain_text("Draft cabin")
    session.get_by_role("button",name="Manage property operations").click()
    expect(session.locator("#host-workspace")).to_contain_text("Pay-reported earnings")
    expect(session.locator("#host-workspace")).to_contain_text("This section is unavailable or your access has been revoked.")
    expect(session.locator("#host-workspace")).to_contain_text("Reservations")
    expect(session.locator("#host-workspace")).to_contain_text("Pay-reported earnings")
    # Dedicated R11 recovery transitions using the actual browser UI.
    recovery["state"]="revoked"
    session.locator('[data-nav="guest"]').click()
    session.get_by_role("button",name="Refresh saved stays & reservations").click()
    guest=session.locator("#guest-reservations")
    expect(guest).to_contain_text("Confirmation withdrawn. Payment capture requires reconciliation.")
    expect(guest).to_contain_text("Payouts suspended.")
    expect(guest).to_contain_text("Accounting only; available funds not verified.")
    expect(guest).to_contain_text("Payment finality withdrawn; reconciliation required")
    expect(guest.get_by_role("button",name="Cancel unpaid reservation")).to_have_count(0)
    expect(guest.get_by_role("button",name="Review authorized invoice in 420Pay")).to_have_count(0)
    guest.get_by_role("button",name="View receipt").click()
    expect(guest).to_contain_text("Historical Pay receipt; reservation is not currently confirmed:")
    session.locator('[data-nav="host"]').click()
    session.get_by_role("button",name="Refresh host workspace").click()
    session.get_by_role("button",name="Manage property operations").click()
    expect(session.locator("#host-workspace")).to_contain_text("Payment finality withdrawn; reconciliation required")
    recovery["state"]="restored"
    session.locator('[data-nav="guest"]').click()
    session.get_by_role("button",name="Refresh saved stays & reservations").click()
    expect(guest).to_contain_text("Pay-reported confirmed.")
    guest.get_by_role("button",name="View receipt").click()
    expect(guest).to_contain_text("Pay receipt reference: 0x"+"b"*64)
    expect(guest).not_to_contain_text("Payouts suspended.")
    session.locator('[data-nav="host"]').click()
    session.get_by_role("button",name="Refresh drafts").click()
    drafts=session.locator("#host-drafts")
    expect(drafts.get_by_role("heading",name="Draft cabin",exact=True)).to_have_count(1)
    expect(drafts.get_by_label("Minimum stay in nights")).to_have_count(1)
    expect(drafts.get_by_label("Cleaning fee in currency minor units")).to_have_count(1)
    # Deliberately resolve overlapping GETs in reverse order and then resolve
    # a pending private response after signing out and authenticating again.
    held=[]
    endpoint="http://bnb.test/v1/bnb/account/properties"
    def hold_drafts(route):
        assert route.request.method=="GET"
        held.append(route)
    def wait_held(n):
        for _ in range(100):
            if len(held)>=n:return
            session.wait_for_timeout(25)
        raise AssertionError("Expected held draft request")
    def answer(index,title,status=200):
        held[index].fulfill(status=status,json=[{"id":listing_id,"title":title,
            "public_region":"Prairies","status":"draft","version":1}])
    session.route(endpoint,hold_drafts)
    refresh=session.locator("#load-drafts")
    refresh.click()
    wait_held(1)
    refresh.click()
    wait_held(2)
    answer(1,"Newest private draft")
    expect(drafts.get_by_role("heading",name="Newest private draft",exact=True)).to_have_count(1)
    answer(0,"Stale private draft")
    # Await actual promise completion and paint before asserting absence.
    session.wait_for_load_state("networkidle")
    expect(drafts.get_by_role("heading")).to_have_count(1)
    expect(drafts).not_to_contain_text("Stale private draft")
    expect(drafts.get_by_label("Minimum stay in nights")).to_have_count(1)
    refresh.click()
    wait_held(3)
    session.locator("#sign-out").click()
    answer(2,"Signed out private draft")
    session.wait_for_load_state("networkidle")
    expect(drafts).to_be_empty()
    session.get_by_label("420Identity signed session token (held only in memory; never saved)").fill("test-fixture-only")
    session.get_by_role("button",name="Verify session").click()
    expect(refresh).to_be_enabled()
    refresh.click()
    wait_held(4)
    session.locator("#sign-out").click()
    session.get_by_label("420Identity signed session token (held only in memory; never saved)").fill("test-fixture-only")
    session.get_by_role("button",name="Verify session").click()
    expect(refresh).to_be_enabled()
    refresh.click()
    wait_held(5)
    answer(4,"Current session draft")
    expect(drafts.get_by_role("heading",name="Current session draft",exact=True)).to_have_count(1)
    answer(3,"Previous session draft",403)
    session.wait_for_load_state("networkidle")
    expect(drafts.get_by_role("heading",name="Current session draft",exact=True)).to_have_count(1)
    expect(drafts).not_to_contain_text("Cannot load private drafts")
    session.unroute(endpoint,hold_drafts)
    session.get_by_role("button",name="Clear session").click()
    expect(session.get_by_role("button",name="Save unpublished draft")).to_be_disabled()
    expect(session.locator("#host-workspace")).to_be_empty()
    expect(session.locator("#guest-booking-inbox")).to_be_empty()
    expect(session.locator("#booking-inbox")).to_be_empty()
    session.close()
    browser.close()
