"""Real MV3 extension qualification on disposable loopback EVM only.

No injected provider, automatic signing bridge, or simulated approval response.
Only disposable vault provisioning and browser UI gestures are automated.
"""
import json
import os
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlparse


class PackagedWallet:
    password = "disposable-r15-wallet-authority-only"

    def __init__(self, playwright, root, profile, origin, chain, controllers, keys, rpc):
        assert os.environ.get("R15_DISPOSABLE_DATABASE") == "yes"
        assert os.environ.get("BNB_ENV") != "production"
        assert urlparse(origin).hostname == "127.0.0.1"
        self.rpc = rpc
        self.chain = chain
        self.controllers = controllers
        self.origin = origin
        self.lock = threading.Lock()
        fixture = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *_):
                pass

            def do_POST(self):
                req = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                response = {"jsonrpc": "2.0", "id": req["id"]}
                try:
                    actor, _, network = self.path.strip("/").partition("/")
                    assert actor in controllers
                    with fixture.lock:
                        if network == "secondary":
                            assert req["method"] == "eth_chainId"
                            response["result"] = "0x1"
                        else:
                            response["result"] = rpc(actor, req["method"], req.get("params", []))
                            if req["method"] == "eth_sendRawTransaction" and fixture.interrupt_broadcast:
                                fixture.interrupt_broadcast = False
                                fixture.broadcast_interrupted = True
                                self.close_connection = True
                                return
                except Exception as exc:
                    response["error"] = {"code": -32000, "message": str(exc)}
                body = json.dumps(response).encode()
                self.send_response(200)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()
        self.playwright, self.root, self.profile = playwright, root, profile
        self.context = playwright.chromium.launch_persistent_context(
            str(profile), channel="chromium", headless=True,
            args=["--disable-extensions-except=" + str(root), "--load-extension=" + str(root)])
        worker = self.context.service_workers[0] if self.context.service_workers else self.context.wait_for_event("serviceworker", timeout=20000)
        self.extension = worker.url.split("/")[2]
        self.settings = self.context.new_page()
        self.settings.goto("chrome-extension://" + self.extension + "/wallet.html")
        self.settings.evaluate("""async ({accounts,keys,password,chain,base})=>{
          const {encryptVault420}=await import(chrome.runtime.getURL('core/vault.js'));
          const wallets=accounts.map((address,i)=>({id:String(i+1).padStart(32,'0'),type:'private-key',
            privateKey:keys[i],accounts:[{index:0,address,label:'Disposable R15 account'}]}));
          const vault=await encryptVault420({schema:'420-wallet-secret-payload-v1',wallets},password);
          const network=(chainId,url)=>({chainId,chainName:'Disposable EVM',rpcUrls:[url],
            blockExplorerUrls:[],enabled:true,trusted:true,smartAccountApproved:false,
            nativeCurrency:{name:'Test',symbol:'TEST',decimals:18}});
          await chrome.storage.local.set({
            '420-wallet-encrypted-vault-v1':vault,
            '420-wallet-extension-config-v1':{rpcUrl:base,chainId:chain,networkName:'Disposable EVM',
              accounts,vaultAccounts:accounts,accountMeta:Object.fromEntries(accounts.map(a=>[a,{label:'Fixture',type:'eoa',hidden:false}]))},
            '420-wallet-ui-preferences-v1':{selectedAccount:accounts[0]},
            '420-wallet-networks-v1':{version:1,epoch:1,selectedChainId:chain,
              networks:{[chain]:network(chain,base),'0x1':network('0x1',base+'/secondary')}}
          });
          await chrome.storage.session.set({'420-wallet-vault-lease-v1':{expiresAt:Date.now()+25*60*1000}});
        }""", dict(accounts=list(controllers.values()), keys=keys, password=self.password,
                   chain=chain, base=self.endpoint(next(iter(controllers)))))
        self.processed = set()
        self.interrupt_broadcast = False
        self.broadcast_interrupted = False

    def restart(self):
        """Terminate Chromium completely, then reopen the same durable profile."""
        self.context.close()
        self.processed.clear()
        self.context = self.playwright.chromium.launch_persistent_context(
            str(self.profile), channel="chromium", headless=True,
            args=["--disable-extensions-except=" + str(self.root), "--load-extension=" + str(self.root)])
        worker = self.context.service_workers[0] if self.context.service_workers else self.context.wait_for_event("serviceworker", timeout=20000)
        assert worker.url.split("/")[2] == self.extension
        self.settings = self.context.new_page()
        self.settings.goto("chrome-extension://" + self.extension + "/wallet.html")
        # Re-establish the disposable wallet lease, never recreate its vault or
        # modify the Messenger origin's IndexedDB.
        self.settings.evaluate("""async ()=>chrome.storage.session.set({'420-wallet-vault-lease-v1':{expiresAt:Date.now()+25*60*1000}})""")

    def endpoint(self, actor):
        return f"http://127.0.0.1:{self.server.server_port}/{actor}"

    def select(self, actor):
        self.settings.evaluate("""async ({account,url,chain})=>{
          const key='420-wallet-networks-v1',configKey='420-wallet-extension-config-v1';
          const data=await chrome.storage.local.get([key,configKey]);
          data[key].networks[chain].rpcUrls=[url];
          data[configKey].rpcUrl=url;
          await chrome.storage.local.set({...data,'420-wallet-ui-preferences-v1':{selectedAccount:account}});
        }""", dict(account=self.controllers[actor], url=self.endpoint(actor), chain=self.chain))

    def command(self, kind, **args):
        response = self.settings.evaluate("""async ({kind,args})=>chrome.runtime.sendMessage({source:'420-wallet-manager-ui',kind,...args})""", dict(kind=kind,args=args)) if kind == "set-account" else self.popup_command(kind, **args)
        if response.get("error"):
            raise AssertionError(response["error"])
        return response

    def popup_command(self, kind, **args):
        popup = self.context.new_page()
        try:
            popup.goto("chrome-extension://" + self.extension + "/popup.html")
            return popup.evaluate("""async ({kind,args})=>chrome.runtime.sendMessage({source:'420-wallet-popup-ui',kind,...args})""",dict(kind=kind,args=args))
        finally:
            popup.close()

    def pending(self, page, method, authority=False):
        import time
        deadline = time.monotonic()+20
        marker = "/authority.html?request=" if authority else "/popup.html?approval="
        while time.monotonic()<deadline:
            for popup in self.context.pages:
                if not popup.is_closed() and popup not in self.processed and marker in popup.url:
                    popup.locator("#kind").wait_for(state="visible",timeout=10000)
                    if popup.locator("#kind").inner_text()==method:
                        return popup
            page.wait_for_timeout(40)
        raise AssertionError("Missing real Wallet prompt: "+method)

    def approve(self, popup):
        self.processed.add(popup)
        risk=popup.locator("#approval-risk-check")
        if risk.is_visible():risk.check()
        popup.locator("#approve").click()

    def reject(self, popup):
        self.processed.add(popup)
        popup.locator("#reject").click()

    def dismiss(self, popup):
        self.processed.add(popup)
        popup.close()

    def page(self, width):
        page = self.context.new_page()
        page.set_viewport_size({"width": width, "height": 780})
        return page

    def pump(self, reject=False):
        """Drive each actual prompt once; a handled prompt may still be closing."""
        from playwright.sync_api import Error
        for popup in self.context.pages:
            if popup.is_closed() or popup in self.processed or not popup.url.startswith("chrome-extension://" + self.extension + "/"):
                continue
            try:
                if "/popup.html?approval=" in popup.url:
                    popup.locator("#kind").wait_for(state="visible", timeout=10000)
                    if reject:
                        self.reject(popup)
                    else:
                        self.approve(popup)
                    return True
                if "/authority.html?request=" in popup.url:
                    popup.locator("#eoa-password").fill(self.password, timeout=10000)
                    self.processed.add(popup)
                    popup.locator("#eoa-authorize").click()
                    return True
            except Error:
                if not popup.is_closed():
                    raise
                self.processed.add(popup)
                return True
        return False

    def close(self):
        self.context.close()
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(5)
