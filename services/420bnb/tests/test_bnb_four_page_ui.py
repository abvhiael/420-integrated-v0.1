"""Focused four-route frontend and immutable image registration checks."""
import ast
import importlib.util
import re
import threading
from http.client import HTTPConnection
from pathlib import Path
from http.server import ThreadingHTTPServer

ROOT = Path(__file__).resolve().parents[3]
WEB = ROOT / "web" / "bnb"
SERVER = ROOT / "services" / "420bnb" / "web_server.py"

def load_server():
    spec = importlib.util.spec_from_file_location("bnb_four_routes", SERVER)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod

def test_explicit_asset_inventory_matches_uploaded_images():
    mod = load_server()
    images = {p.name for p in (WEB / "assets").iterdir()
              if p.is_file() and p.suffix in (".png", ".webp")}
    assert len(mod.APPROVED_ASSETS) == len(set(mod.APPROVED_ASSETS))
    assert set(mod.APPROVED_ASSETS) == images
    assert all(re.fullmatch(r"[a-z0-9][a-z0-9.-]*\.(png|webp)", n) for n in mod.APPROVED_ASSETS)
    source = (WEB / "index.html").read_text()
    referenced = set(re.findall(r"/assets/([a-z0-9.-]+\.(?:png|webp))", source))
    assert referenced, "Frontend asset reference extraction must not be vacuous"
    assert referenced <= images
    assert not any(s in source for s in ("innerHTML", "outerHTML", "insertAdjacentHTML", "document.write(", "eval("))

def test_four_routes_asset_access_and_no_private_path(monkeypatch):
    mod = load_server()
    monkeypatch.chdir(WEB)
    mod.UI.html = (WEB / "index.html").read_bytes()
    mod.UI.csp = mod.policy(mod.UI.html)
    server = ThreadingHTTPServer(("127.0.0.1", 0), mod.UI)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    try:
        for path in ("/", "/index.html", "/explore", "/dashboard", "/host/dashboard"):
            for method in ("GET", "HEAD"):
                conn = HTTPConnection("127.0.0.1", server.server_port, timeout=3)
                conn.request(method, path)
                res = conn.getresponse()
                assert res.status == 200
                assert "frame-ancestors 'none'" in res.getheader("Content-Security-Policy")
                assert res.getheader("Cache-Control") == "no-store"
                assert res.read() == (mod.UI.html if method == "GET" else b"")
                conn.close()
        for path, expected in (("/assets/420bnb-category-urban.png", 200),
                               ("/assets/readme.md", 404), ("/assets/../index.html", 404),
                               ("/assets/%2e%2e/index.html", 404), ("/assets/", 404),
                               ("/unknown", 404)):
            conn = HTTPConnection("127.0.0.1", server.server_port, timeout=3)
            conn.request("GET", path)
            res = conn.getresponse()
            assert res.status == expected
            res.read()
            conn.close()
    finally:
        server.shutdown()
        server.server_close()
        thread.join(timeout=3)
