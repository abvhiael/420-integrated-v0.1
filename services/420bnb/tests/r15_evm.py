"""Local EVM qualification. Compile repository contracts with solcjs --bin first.
Run with PYTHONPATH=services/420bnb and eth-tester[py-evm], passing the bin directory.
"""
import sys
import tempfile
import time
import base64
import hashlib
from pathlib import Path
from eth_tester import EthereumTester
from eth_tester.exceptions import TransactionFailed
from eth_utils import keccak
from eth_account import Account
from eth_account.messages import encode_defunct
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives.serialization import Encoding,PublicFormat
from messenger_service import device_mac, initialize, authorize_request, Journal, encode, Chain
from messenger_chain import word, GRAPH


def hexhash(raw):
    return "0x"+keccak(raw).hex()


evm = EthereumTester()
admin,guest,host,delegate = [x.lower() for x in evm.get_accounts()[:4]]
accounts = {"guest":guest,"host":host}
contracts = {}


def send(sender,tx):
    txid = evm.send_transaction({"from":sender,"gas":9500000,**tx})
    receipt = evm.get_transaction_receipt(txid)
    assert receipt["status"]==1,tx
    return receipt["contract_address"]


def deploy(name, contract, *args):
    folder=Path(sys.argv[1])
    filename=folder/(contract+".bin")
    if not filename.exists():
        filename=next(folder.glob("*_sol_"+contract+".bin"))
    binary=filename.read_text().strip()
    contracts[name] = send(admin,{"data":"0x"+binary+"".join(map(word,args))}).lower()


deploy("protocol","ProtocolRegistry",admin)
deploy("capabilities","CapabilityRegistry420")
for name,typ in zip(GRAPH,["Authorization","EndpointRegistry","BlockRegistry","ConversationRegistry",
                           "EnvelopeRegistry","ReceiptRegistry","Router"],strict=True):
    deploy(name,"Messenger"+typ+"420",*(contracts[k] for k in GRAPH[name].values()))


class Local(Chain):
    def resolve_participants(self, subjects):
        # Local EVM component fixture only; directory integration is tested separately.
        return {subject: accounts[subject] for subject in subjects}

    def controller(self,principal,account,executor):
        if "factory" not in self.config:
            return principal
        return super().controller(principal,account,executor)

    def rpc(self,method,*args):
        if method=="eth_getLogs":
            q=args[0]
            return [dict(log,address=log["address"].lower(),removed=False,topics=list(log["topics"])) for log in evm.get_logs(
                address=q["address"],topics=q["topics"],from_block=int(q["fromBlock"],16),to_block="latest")]
        if method=="eth_chainId":
            return hex(self.config["chain_id"])
        if method=="web3_sha3":
            return hexhash(bytes.fromhex(args[0][2:]))
        if method=="eth_getBlockByNumber":
            block = evm.get_block_by_number("latest" if args[0]=="finalized" else int(args[0],16))
            return dict(number=hex(block["number"]),hash=block["hash"])
        pin=args[1]
        if isinstance(pin,dict):
            pin=evm.get_block_by_hash(pin["blockHash"])["number"]
        if method=="eth_getCode":
            return evm.get_code(args[0],pin)
        assert method=="eth_call"
        try:
            return evm.call({"from":admin,**args[0]},pin)
        except TransactionFailed as exc:
            raise KeyError("rpc revert") from exc


def admin_call(name,sig,*args):
    send(admin,dict(to=contracts[name],data=hexhash(sig.encode())[:10]+"".join(map(word,args))))


admin_call("protocol","setService(bytes32,address,bytes32,bytes32,uint32,bool)",
           hexhash(b"420/service/messenger/v1"),contracts["router"],
           hexhash(bytes.fromhex(evm.get_code(contracts["router"])[2:])),1,1,1)
config = dict(contracts=contracts,chain_id=1,service_version=1,rpc="https://local.invalid",
              transport_hash=hexhash(b"transport"),genesis_hash=evm.get_block_by_number(0)["hash"][2:],
              checkpoint=dict(height=1,hash=evm.get_block_by_number(1)["hash"][2:]),
              code_sha256={k:hashlib.sha256(bytes.fromhex(evm.get_code(v)[2:])).hexdigest() for k,v in contracts.items()})
device_keys={}
proof_secret=ec.generate_private_key(ec.SECP256R1())
config["device_secret"]=base64.b64encode(proof_secret.private_numbers().private_value.to_bytes(32,"big")).decode()
public_server=base64.b64encode(proof_secret.public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint)).decode()
tmp = tempfile.TemporaryDirectory()
path = Path(tmp.name)/"db"
initialize(Journal(path))


def run(actor,op,p,signer=None):
    principal = signer or accounts[actor]
    peer = "host" if actor=="guest" else "guest"
    req = dict(operation=op,payload=p,manifest_sha256="a"*64,
               scope=dict(actor=actor,peer=peer,context_id="booking"))
    for step in range(2):
        salt = keccak(str(time.time_ns()).encode()).hex()[:32]
        expiry = int(time.time())+90
        msg = encode(["420BnB Messenger v1",1,"a"*64,"booking",actor,peer,op,sorted(p.items()),expiry,salt])
        key = evm.backend.account_keys[[admin,guest,host,delegate].index(principal)]
        sig = Account.sign_message(encode_defunct(primitive=msg),key.to_bytes()).signature
        keys=device_keys[p["device"]]
        proofs=[] if op=="revoke" else [device_mac(k,public_server,msg) for k in (keys[-2:] if op=="rotate" else keys[-1:])]
        proof = base64.b64encode(encode([expiry,salt,"0x"+sig.hex(),proofs])).decode()
        result = authorize_request(Journal(path),Local(config),req,proof)
        if result["status"]=="accepted":
            return result
        assert step==0
        send(principal,result["transaction"])
    raise AssertionError("no confirmation")


def reject(*args):
    try:
        run(*args)
    except ValueError:
        return
    raise AssertionError("operation incorrectly accepted")


def fresh(d,rev):
    private=ec.generate_private_key(ec.SECP256R1())
    device_keys.setdefault(d["device"],[]).append(private)
    key=private.public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint)
    return dict(**d,revision=rev,public_key=base64.b64encode(key).decode())


unified = "--unified" in sys.argv
if not unified and __name__=="__main__":
    g,h={"device":"guest-001"},{"device":"host-0001"}
    run("guest","register",fresh(g,1))
    stale=Local(config).transaction("endpoints","setEndpointAtRevision(address,bytes32,bytes32,uint64)",
                                    guest,1,1,0)
    try:
        Local(config).rpc("eth_call",dict(stale,**{"from":guest}),"latest")
    except KeyError:
        pass
    else:
        raise AssertionError("stale endpoint revision accepted")
    run("host","register",fresh(h,1))
    run("guest","request",g)
    run("host","accept",h)
    reject("host","inbox",h,delegate)
    component=hexhash(b"420/COMPONENT/MESSENGER/V1")
    admin_call("capabilities","registerProtocolComponent(bytes32,address)",component,admin)
    scope,=Local(config).read("authorization","scopeForAccount(address)",host)
    def grant(i,until):
        admin_call("capabilities","createGrant(bytes32,address,bytes32,bytes32,bytes32,uint256,uint256,uint64,uint64,uint64)",
                   i,delegate,component,hexhash(b"420/MESSENGER/ACTION/ACK_MESSAGE/V1"),scope,0,0,0,0,until)
    grant(1,0)
    run("host","inbox",h,delegate)
    reject("guest","inbox",g,delegate)
    admin_call("capabilities","revokeGrant(bytes32)",1)
    reject("host","inbox",h,delegate)
    grant(2,evm.get_block_by_number("latest")["timestamp"]+3)
    evm.mine_blocks(4)
    reject("host","inbox",h,delegate)
    for sender,recipient,x,y in [("guest","host",g,h),("host","guest",h,g)]:
        envelope=dict(**x,recipient_device=y["device"],sender_revision=1,recipient_revision=1,
                      message_id="message-"+sender,iv="A"*16,ciphertext="A"*32)
        sent=run(sender,"send",envelope)
        assert run(sender,"send",envelope)==sent
        reject(sender,"send",dict(envelope,ciphertext="B"*32))
        assert run(recipient,"inbox",y)["messages"][0]["canonical_id"]==sent["canonical_id"]
        for read in (False,True):
            run(recipient,"ack",dict(**y,message_id=envelope["message_id"],read=read))
            row=run(sender,"history",x)["messages"][0]
            assert row["delivered_at"] and bool(row["read_at"])==read
    run("host","rotate",fresh(h,2))
    reject("host","send",envelope)
    run("guest","block",dict(**g,blocked=True))
    reject("host","keys",h)
    run("guest","block",dict(**g,blocked=False))
    run("guest","report",dict(**g,message_id="message-host",reason="spam"))
    run("guest","delete",dict(**g,message_id="message-host"))
    assert not run("guest","inbox",g)["messages"]
    second={"device":"guest-002"}
    run("guest","register",fresh(second,1))
    run("guest","revoke",g)
    reject("guest","inbox",g)
    run("guest","close",second)
    reject("host","keys",h)
    print("Local registry and Messenger EVM assertions passed")

if "--browser" in sys.argv:
    import json
    import os
    from playwright.sync_api import sync_playwright
    import r15_http, communication_binding
    controllers={**accounts,"delegate":delegate}
    config["chain_id"]=evm.backend.chain.chain_id
    deploy("factory","SmartAccountFactory420",admin,contracts["capabilities"])
    factory=contracts["factory"]
    for name,owner in controllers.items():
        admin_call("factory","createAccount(address,address,bytes32)",owner,admin,1)
        account,=Local({**config,"contracts":{k:v for k,v in contracts.items() if k!="factory"}}).read(
            factory,"getAddress(address,address,bytes32)",owner,admin,1)
        accounts[name]="0x"+word(account)[-40:]
        send(admin,{"to":accounts[name],"value":10**18})
    contracts.pop("factory")
    config["factory"]=dict(address=factory,entry_point=admin,height=0,
        sha256=hashlib.sha256(bytes.fromhex(evm.get_code(factory)[2:])).hexdigest())
    Local(config).controller(guest,accounts["guest"],accounts["guest"])
    # Exercise both signed HTTP boundaries with a local ASGI transport.
    # Only the chain transport, secret mounts and approved test directory are local.
    from fastapi.testclient import TestClient
    from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
    from cryptography.hazmat.primitives.serialization import PrivateFormat, NoEncryption
    import communication_transport as transport
    import messenger_service as service
    from io import BytesIO
    if not unified:
        service.Chain=Local
    client=TestClient(service.app)
    os.environ["MESSENGER_DB"]=str(path)
    signing=Ed25519PrivateKey.generate()
    ingress=os.urandom(32)
    config.update(signing_key=base64.b64encode(signing.private_bytes(Encoding.Raw,PrivateFormat.Raw,NoEncryption())).decode(),
                  ingress=base64.b64encode(ingress).decode(),manifest_sha256="a"*64)
    trusted=dict(factory=config["factory"],service="420Messenger",chain_id=config["chain_id"],genesis_hash=config["genesis_hash"],
                 checkpoint=dict(**config["checkpoint"],finality="finalized"),
                 origin="https://messenger.invalid",device_proof_key=public_server,
                 manifest_sha256="a"*64,key_id="local",receipt_key=base64.b64encode(
                     signing.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw)).decode())
    if not unified:
        service.binding=transport.binding=communication_binding.binding=lambda _:trusted
    infrastructure='--infrastructure-only' in sys.argv
    subjects=dict(guest='guest-fixture',host='verified-host',other='second-host')
    process=None
    suite = None
    if unified:
        import atexit
        from r15_processes import MessengerProcess
        from r15_unified import Integrated
        assert infrastructure and "--packaged-wallet" in sys.argv
        process = MessengerProcess(config, trusted, path, Local.rpc)
        atexit.register(process.close)
        os.environ["SSL_CERT_FILE"] = str(process.cert)
        keys = {role:evm.backend.account_keys[[admin,guest,host,delegate].index(owner)].to_bytes()
                for role,owner in controllers.items()}
        suite = Integrated(process, accounts, keys)
        subjects = suite.subjects
        process.start()
    elif infrastructure:
        from r15_processes import MessengerProcess, provision_directory
        subjects=provision_directory(config['chain_id'],accounts)
        process=MessengerProcess(config,trusted,path,Local.rpc)
        trusted['origin']=process.origin
        process.start()
        os.environ['SSL_CERT_FILE']=str(process.cert)
    origin,rid,other_id,tokens,stop=r15_http.start(subjects if infrastructure else None, suite)
    accounts.update({subjects['guest']:accounts['guest'],subjects['host']:accounts['host'],
                     'delegate-fixture':accounts['delegate']})
    original_read=Path.read_bytes
    def read_fixture(self):
        if str(self)=="/run/secrets/messenger.json":
            return encode(config)
        if str(self)=="/run/secrets/bnb-messenger-ingress":
            return ingress
        return original_read(self)
    Path.read_bytes=read_fixture
    class ASGI:
        def open(self,req,timeout):
            assert req.full_url=="https://messenger.invalid/v1/bnb/communication"
            response=client.post("/v1/bnb/communication",content=req.data,headers=dict(req.header_items()))
            response.raise_for_status()
            if interruptions and json.loads(req.data)["operation"]==interruptions[0] and response.json()["claims"]["result"]["status"]=="accepted":
                interruptions.pop(0)
                raise ConnectionError("Simulated Messenger response loss")
            return BytesIO(response.content)
    if infrastructure:
        transport.build_opener=process.opener
    else:
        transport.build_opener=lambda *args:ASGI()
    provider=(Path(__file__).resolve().parents[3]/"wallet/web/core/extension-provider.js").read_text()
    # Exercise the real application document and signed session form, not an injected component.
    interruptions=[]
    import subprocess
    wallet_processes={}
    packaged="--packaged-wallet" in sys.argv
    packaged_profiles={}
    page_wallets={}
    from r15_packaged_wallet import PackagedWallet
    selected={"guest":"guest","host":"host"}
    broadcasts=[]
    def rpc_for_wallet(actor,method,params):
        who=controllers[actor]
        if method=="eth_chainId":
            return hex(config["chain_id"])
        if method in ("eth_call","eth_estimateGas"):
            tx=dict(params[0])
            assert tx.get("from",who).lower()==who
            tx["from"]=who
            for k in ("value","gas"):
                if k in tx:tx[k]=int(tx[k],16)
            if method=="eth_call":
                return evm.call(tx,"latest")
            return hex(evm.estimate_gas(tx))
        if method=="eth_getTransactionCount":
            assert params[0].lower()==who
            return hex(evm.get_nonce(who))
        if method=="eth_getBalance":
            return hex(evm.get_balance(params[0]))
        if method=="eth_maxPriorityFeePerGas":
            return hex(10**9)
        if method=="eth_getBlockByNumber":
            tag=params[0]
            b=evm.get_block_by_number("latest" if tag in ("latest","finalized","pending") else int(tag,16))
            return dict(number=hex(b["number"]),hash=b["hash"],baseFeePerGas=hex(b["base_fee_per_gas"]))
        if method=="eth_getTransactionReceipt":
            from eth_tester.exceptions import TransactionNotFound
            try:r=evm.get_transaction_receipt(params[0])
            except TransactionNotFound:return None
            return dict(status=hex(r["status"]),blockNumber=hex(r["block_number"]),blockHash=r["block_hash"],transactionHash=r["transaction_hash"])
        if method=="eth_blockNumber":return hex(evm.get_block_by_number("latest")["number"])
        if method=="eth_getCode":return evm.get_code(params[0])
        if method=="eth_sendRawTransaction":
            assert Account.recover_transaction(params[0]).lower()==who
            txid=evm.send_raw_transaction(params[0])
            receipt=evm.get_transaction_receipt(txid)
            assert receipt["status"]==1
            tx=evm.get_transaction_by_hash(txid)
            assert tx["to"].lower()==accounts[actor]
            assert tx["data"].startswith(hexhash(b"execute(address,uint256,bytes)")[:10])
            broadcasts.append((actor,txid))
            return txid
        raise ValueError("Unapproved local Wallet RPC "+method)
    def process_for(actor):
        if actor not in wallet_processes:
            who=controllers[actor]
            key=evm.backend.account_keys[[admin,guest,host,delegate].index(who)]
            process=subprocess.Popen(["node",str(Path(__file__).with_name("r15_wallet_authority.mjs"))],
                stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True,bufsize=1)
            wallet_processes[actor]=process
            process.stdin.write(json.dumps(dict(account=who,key="0x"+key.to_bytes().hex(),
                origin=origin,chainId=hex(config["chain_id"])))+"\n")
            process.stdin.flush()
            assert json.loads(process.stdout.readline())=={"ready":True}
        return wallet_processes[actor]
    def request_wallet(actor,req):
        process=process_for(actor)
        def write(value):
            process.stdin.write(json.dumps(value)+"\n")
            process.stdin.flush()
        write(dict(method=req["method"],params=req.get("params",[])))
        while True:
            response=json.loads(process.stdout.readline())
            if "rpc" not in response:
                return response
            rpc=response["rpc"]
            try:
                value=rpc_for_wallet(actor,rpc["method"],rpc["params"])
                write({"result":value})
            except Exception as exc:
                write({"error":str(exc)})
    def browser_page(browser,actor,width):
        if packaged:
            identities={actor:controllers[actor]}
            if actor=="host":identities["delegate"]=controllers["delegate"]
            keys=["0x"+evm.backend.account_keys[[admin,guest,host,delegate].index(who)].to_bytes().hex() for who in identities.values()]
            profile=Path(tmp.name)/("wallet-profile-"+str(len(packaged_profiles)))
            driver=PackagedWallet(pw,Path(__file__).resolve().parents[3]/"wallet/extension/dist",profile,origin,hex(config["chain_id"]),identities,keys,rpc_for_wallet)
            packaged_profiles[str(profile)]=driver
            page=driver.page(width)
            page_wallets[page]=driver
        else:
            page=browser.new_page(viewport={"width":width,"height":780})
            page.expose_function("walletRequest",lambda req:request_wallet(selected[actor],req))
        page.on("response",lambda r: print("BnB HTTP",r.status,r.url.split("/")[-1]))
        return open_panel(page,actor)
    def conversation(page):
        return page.locator(f'.encrypted-conversation[data-request-id="{rid}"]')
    def open_panel(page,actor):
        page.goto(origin+"/")
        page.emulate_media(reduced_motion="reduce")
        assert page.title().startswith("420BnB")
        assert page.locator(".site-header").is_visible()
        if packaged:
            page.wait_for_function("""()=>{let wallet;const listener=e=>{if(e.detail?.info?.name==="420 Wallet")wallet=e.detail.provider;};window.addEventListener("eip6963:announceProvider",listener);window.dispatchEvent(new Event("eip6963:requestProvider"));window.removeEventListener("eip6963:announceProvider",listener);return wallet?.is420Wallet===true;}""")
        else:page.add_script_tag(content=provider.replace("export ","")+"""
            installExtensionProvider420();
            window.addEventListener("message",async event=>{
              const m=event.data;
              if(m.source!=="420-wallet-inpage")return;
              const outcome=await walletRequest(m);
              window.postMessage({source:"420-wallet-extension",channel:m.channel,kind:"response",id:m.id,...outcome},location.origin);
            });
        """)
        page.locator("#host-token").fill(tokens[actor])
        with page.expect_response(lambda r:r.url.endswith("/account/session") and r.request.method=="POST") as session:
            page.get_by_role("button",name="Verify session",exact=True).click()
        assert session.value.status==201
        page.wait_for_function("document.querySelector('#host-status').textContent.startsWith('Authenticated.')")
        assert page.locator("#host-token").input_value()==""
        page.locator('[data-nav="guest"]' if actor=="guest" else '[data-nav="host"]').click()
        page.locator("#guest-requests-refresh" if actor=="guest" else "#refresh-bookings").click()
        panel=conversation(page)
        panel.wait_for(state="visible")
        panel.get_by_role("button",name="Open encrypted Messenger conversation").click()
        panel.get_by_label("Encrypted message",exact=True).wait_for(state="visible")
        assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
        return page
    def finish_action(page,button,maximum=150,checkpoint=None):
        if packaged:
            # The boundary transfer has 43 chunks per device and three
            # destinations. Each requires genuine Wallet prompts. Bound both
            # total execution and idle time, not just the whole UI action.
            deadline=time.monotonic()+maximum
            idle=time.monotonic()+45
            count=0
            driver=page_wallets[page]
            start_broadcasts=len(broadcasts)
            armed=False
            while time.monotonic()<min(deadline,idle):
                if button.is_enabled():return
                if checkpoint is not None and not armed and len(broadcasts)-start_broadcasts>=checkpoint-1:
                    driver.broadcast_interrupted=False
                    driver.interrupt_broadcast=True
                    armed=True
                if page_wallets[page].pump():
                    count+=1
                    idle=time.monotonic()+45
                    if count%25==0:print("Wallet transfer progress: handled",count,"prompts",flush=True)
                page.wait_for_timeout(50)
            raise AssertionError(f"Packaged Wallet action timed out after {count} prompts; status={conversation(page).locator('[data-messenger-status]').inner_text()}")
        else:
            button.wait_for(state="visible")
            from playwright.sync_api import expect
            expect(button).to_be_enabled(timeout=maximum*1000)
    def click(page,label,success=True,maximum=150,checkpoint=None):
        button=conversation(page).get_by_role("button",name=label,exact=True)
        status=conversation(page).locator("[data-messenger-status]")
        # Full-page smooth scrolling may move the button between Playwright's
        # actionability check and pointer dispatch. Wait for actual handler
        # entry, never mistake an initially enabled button for completion.
        button.scroll_into_view_if_needed()
        button.focus()
        button.press("Enter")
        finish_action(page,button,maximum,checkpoint)
        actual=status.inner_text()
        assert actual.startswith("Operation confirmed" if success else "Operation not confirmed"),(label,actual)
        if checkpoint is not None:
            assert packaged and page_wallets[page].broadcast_interrupted, "No real committed Wallet transaction was interrupted"
    def acknowledge(page,label):
        button=conversation(page).get_by_role("button",name=label,exact=True)
        button.click()
        if packaged:
            deadline=time.monotonic()+150
            while time.monotonic()<deadline:
                page_wallets[page].pump()
                if button.is_disabled():return
                page.wait_for_timeout(50)
            raise AssertionError("Receipt acknowledgement did not finish")
        else:page.wait_for_function("(label)=>[...document.querySelectorAll('button')].some(x=>x.disabled&&x.textContent===label)",arg=label)
    with sync_playwright() as pw:
        browser=None if packaged else pw.chromium.launch(executable_path=os.getenv("CHROMIUM") or None,args=["--no-sandbox"])
        ga=browser_page(browser,"guest",1280)
        hb=browser_page(browser,"host",375)
        for actor,booking,allowed in (("host",other_id,False),("other",rid,False),("other",other_id,True)):
            url=origin+"/v1/bnb/booking-requests/"+booking+"/messenger/"
            auth={"authorization":"Bearer "+tokens[actor]}
            res=hb.request.get(url+"authorization",headers=auth)
            if allowed:
                assert res.status==200 and res.json()["actor_subject"]==subjects["other"]
            else:
                assert res.status in (403,404),res.status
                denied=hb.request.post(url+"operation",headers=auth,data={
                    "operation":"inbox","payload":{"device":"fixture-device"},"wallet_proof":"x"*64})
                assert denied.status in (403,404),denied.status
        print("Signed hosts isolated across two bookings for context and operations")
        for page in (ga,hb):
            click(page,"Register / retry device")
        def assert_identity_revocation():
            # Prove the same device and real Wallet can complete an operation
            # immediately before the server-side session revocation.
            if packaged:
                # The disposable extension lease may expire after long transfers.
                # Restart the same durable profile without changing its vault.
                driver=page_wallets.pop(ga)
                driver.restart()
                page=driver.page(1280)
                page_wallets[page]=driver
                open_panel(page,"guest")
            else:page=ga
            click(page,"List registered devices")
            before=len(broadcasts)
            import psycopg
            with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
                changed=db.execute("UPDATE bnb_identity_session SET revoked_at=now() WHERE subject='guest-fixture' AND revoked_at IS NULL")
                assert changed.rowcount>0
            observed=[]
            page.on("response",lambda response: observed.append(response.status) if response.url.endswith("/operation") else None)
            click(page,"List registered devices",success=False)
            assert observed==[401],observed
            assert len(broadcasts)==before
            print("R15.2 PASS: revoked identity session rejected by authenticated browser operation without broadcast")
        if "--revocation-only" in sys.argv:
            assert_identity_revocation()
            if packaged:
                for driver in packaged_profiles.values():driver.close()
            else:browser.close()
            stop()
            for process in wallet_processes.values():
                process.stdin.close()
                assert process.wait(timeout=10)==0
            tmp.cleanup()
            sys.exit(0)
        click(ga,"Request conversation")
        click(hb,"Accept conversation")
        def closure_and_signout():
            # The long attachment scenario can outlive the disposable 25-minute
            # Wallet vault lease. Restart the same host profile, retaining keys,
            # and authenticate through the actual application again.
            page=hb
            if packaged:
                driver=page_wallets.pop(hb)
                driver.restart()
                page=driver.page(375)
                page_wallets[page]=driver
                open_panel(page,"host")
            click(page,"Close conversation")
            conversation(page).get_by_label("Encrypted message",exact=True).fill("closed conversation must reject")
            click(page,"Send encrypted message / retry",success=False)
            page.locator("#sign-out").click()
            assert page.locator(".encrypted-conversation").count()==0
            assert page.locator("#host-status").inner_text()=="Not signed in."
            assert page.locator("#guest-booking-inbox").inner_text()==""
            assert page.locator("#booking-inbox").inner_text()==""
            page.locator("#refresh-bookings").click()
            assert "Sign in" in page.locator("#booking-inbox").inner_text()
            print("R15.5 PASS: packaged Wallet closure, closed conversation rejection and full-page sign-out")
        if "--closure-only" in sys.argv:
            closure_and_signout()
            if packaged:
                for driver in packaged_profiles.values():driver.close()
            else:browser.close()
            stop()
            for process in wallet_processes.values():
                process.stdin.close()
                assert process.wait(timeout=10)==0
            tmp.cleanup()
            sys.exit(0)
        for page in (ga,hb):
            conversation(page).get_by_label("Enable private notifications").check()
            conversation(page).get_by_label("Enable private mail notices").check()
            click(page,"Save notification preferences")
        with Journal(path).tx() as db:
            for subject in (subjects["guest"],subjects["host"]):
                assert tuple(db.execute("SELECT notifications,mail FROM preference WHERE subject=?",(subject,)).fetchone())==(1,1)
        print("R15.5 PASS: full-page guest and host Wallet-authorized preferences persisted")
        if "--infrastructure-only" in sys.argv:
            # Independent service restart: stop the actual HTTP listener while
            # retaining PostgreSQL, the local chain and both Wallet profiles.
            if "--security-only" in sys.argv:
                assert unified
                from r15_security import exercise
            elif unified:
                from r15_unified import exercise
            else:
                from r15_infrastructure import exercise
            try:
                exercise(ga,hb,conversation,click,path,origin,rid,tokens,stop,process,subjects, *([suite] if unified else []))
            finally:
                # Preserve the original assertion while releasing every process.
                import contextlib
                with contextlib.suppress(Exception):
                    stop()
                with contextlib.suppress(Exception):
                    process.close()
                if packaged:
                    for driver in packaged_profiles.values():
                        with contextlib.suppress(Exception):
                            driver.close()
                else:
                    with contextlib.suppress(Exception):
                        browser.close()
                for wallet_child in wallet_processes.values():
                    with contextlib.suppress(Exception):
                        wallet_child.stdin.close()
                        try:
                            wallet_child.wait(timeout=5)
                        except subprocess.TimeoutExpired:
                            wallet_child.kill()
                            wallet_child.wait(timeout=5)
                tmp.cleanup()
            sys.exit(0)
        def concurrent_actions(actions, maximum=300):
            buttons=[(page,conversation(page).get_by_role("button",name=label,exact=True)) for page,label in actions]
            for page,button in buttons:button.click()
            deadline=time.monotonic()+maximum
            while time.monotonic()<deadline:
                if all(button.is_enabled() for _,button in buttons):break
                for page,button in buttons:
                    if not button.is_enabled():page_wallets[page].pump()
                buttons[0][0].wait_for_timeout(50)
            else:raise AssertionError("Concurrent device actions timed out")
            return [conversation(page).locator("[data-messenger-status]").inner_text().startswith("Operation confirmed") for page,_ in buttons]

        def cold_restart(page,actor):
            driver=page_wallets.pop(page)
            driver.restart()
            reopened=driver.page(768)
            page_wallets[reopened]=driver
            return open_panel(reopened,actor)

        if "--remaining-frontend" in sys.argv:
            assert packaged and not infrastructure
            # Real independent-device preconditions for the outstanding scenarios.
            conversation(ga).get_by_label("Encrypted message",exact=True).fill("private browser message")
            click(ga,"Send encrypted message / retry")
            click(hb,"Refresh encrypted inbox")
            assert "private browser message" in conversation(hb).inner_text()
            extra=browser_page(browser,"host",768)
            click(extra,"Register / retry device")
            guest_extra=browser_page(browser,"guest",768)
            click(guest_extra,"Register / retry device")
            conversation(ga).get_by_label("Encrypted message",exact=True).fill("private browser message after outage")
            click(ga,"Send encrypted message / retry")
            for receiver in (hb,extra):
                click(receiver,"Refresh encrypted inbox")
                assert conversation(receiver).inner_text().count("private browser message after outage")==1
            print("R15 focused: independent device preconditions established")
        else:
            if packaged:
                wallet=page_wallets[hb]
                label="Refresh encrypted inbox"
                posts=[]
                hb.on("request",lambda req:posts.append(req.url) if req.method=="POST" and req.url.endswith("/operation") else None)
                def interrupted_signature(change,stage="approval"):
                    before=len(posts),len(broadcasts)
                    button=conversation(hb).get_by_role("button",name=label,exact=True)
                    button.click()
                    prompt=wallet.pending(hb,"personal_sign")
                    if stage=="authority":
                        wallet.approve(prompt)
                        prompt=wallet.pending(hb,"personal_sign",authority=True)
                    wallet.processed.add(prompt)
                    change(prompt)
                    finish_action(hb,button)
                    assert conversation(hb).locator("[data-messenger-status]").inner_text().startswith("Operation not confirmed")
                    assert (len(posts),len(broadcasts))==before
                def account_switch(prompt):
                    wallet.command("set-account",account=controllers["delegate"])
                    wallet.approve(prompt)
                    wallet.command("set-account",account=controllers["host"])
                interrupted_signature(account_switch)
                click(hb,label)
                print("R15.1 PASS: interrupted account selection and explicit reconnection")
                def network_switch(prompt):
                    wallet.command("switch-network",chainId="0x1")
                    wallet.approve(prompt)
                    wallet.command("switch-network",chainId=hex(config["chain_id"]))
                interrupted_signature(network_switch)
                click(hb,label)
                print("R15.1 PASS: interrupted network switch and original-chain recovery")
                def revoke(prompt):
                    hb.evaluate("""()=>window.ethereum.request({method:'wallet_revokePermissions',params:[{eth_accounts:{}}]})""")
                    prompt.close()
                interrupted_signature(revoke,stage="authority")
                click(hb,label)
                print("R15.1 PASS: pending signing authority revoked and recovered")
                interrupted_signature(wallet.reject)
                click(hb,label)
                interrupted_signature(wallet.dismiss)
                click(hb,label)
                interrupted_signature(wallet.dismiss,stage="authority")
                click(hb,label)
                print("R15.1 PASS: rejection and interrupted approval/authority windows")
                # Rotate a real endpoint: reject the transaction after the signed service
                # request, then retry. The pending local rotation must survive.
                rotate="Rotate encryption key / retry"
                button=conversation(hb).get_by_role("button",name=rotate,exact=True)
                before=len(broadcasts)
                button.click()
                wallet.approve(wallet.pending(hb,"personal_sign"))
                authority=wallet.pending(hb,"personal_sign",authority=True)
                authority.locator("#eoa-password").fill(wallet.password)
                authority.locator("#eoa-authorize").click()
                wallet.processed.add(authority)
                tx=wallet.pending(hb,"eth_sendTransaction")
                wallet.command("set-account",account=controllers["delegate"])
                wallet.approve(tx)
                finish_action(hb,button)
                assert len(broadcasts)==before
                assert conversation(hb).locator("[data-messenger-status]").inner_text().startswith("Operation not confirmed")
                wallet.command("set-account",account=controllers["host"])
                # Loss after the real local EVM accepts the signed raw transaction.
                wallet.interrupt_broadcast=True
                click(hb,rotate,success=False)
                assert wallet.broadcast_interrupted and len(broadcasts)==before+1
                open_panel(hb,"host")
                click(hb,rotate)
                assert len(broadcasts)==before+1,"Recovery rebroadcast a committed rotation"
                print("R15.1 PASS: pending transaction authorization change, response loss and exactly-once recovery")
            for a,b in ((ga,hb),(hb,ga)):
                conversation(a).get_by_label("Encrypted message",exact=True).fill("private browser message")
                click(a,"Send encrypted message / retry")
                click(b,"Refresh encrypted inbox")
                assert "private browser message" in conversation(b).inner_text()
                if b==hb:
                    # Authenticated booking participant and device, separate delegated Wallet.
                    delegated=conversation(hb).get_by_label("Delegated Wallet subject (optional)")
                    delegated.fill("delegate-fixture")
                    selected["host"]="delegate"
                    if packaged:page_wallets[hb].select("delegate")
                    def denied(label,operation):
                        before=len(broadcasts)
                        button=conversation(hb).get_by_role("button",name=label,exact=True)
                        # A previous denial leaves the same status text visible. Wait for
                        # this exact POST and its handler to finish, not that stale text.
                        with hb.expect_response(lambda r: r.url.endswith("/operation")
                                and r.request.method=="POST"
                                and r.request.post_data_json.get("operation")==operation) as response:
                            button.click()
                            if packaged:finish_action(hb,button)
                        assert response.value.status in (403,503), (operation,response.value.status)
                        from playwright.sync_api import expect
                        expect(button).to_be_enabled()
                        expect(conversation(hb).locator("[data-messenger-status]")).to_have_text(
                            "Operation not confirmed. Verify authorization, service availability and device state before retrying.")
                        assert len(broadcasts)==before
                    denied("Refresh encrypted inbox","inbox")
                    browser_scope,=Local(config).read("authorization","scopeForAccount(address)",accounts["host"])
                    def browser_grant(i,until):
                        admin_call("capabilities","createGrant(bytes32,address,bytes32,bytes32,bytes32,uint256,uint256,uint64,uint64,uint64)",
                           i,accounts["delegate"],component,hexhash(b"420/MESSENGER/ACTION/ACK_MESSAGE/V1"),browser_scope,0,0,0,0,until)
                    def assert_capability(active):
                        chain=Local(config)
                        action=hexhash(b"420/MESSENGER/ACTION/ACK_MESSAGE/V1")
                        chain.controller(delegate,accounts["host"],accounts["delegate"])
                        for at in (chain.pin,"latest"):
                            assert chain.read("authorization","isAuthorized(address,address,bytes32)",
                                accounts["delegate"],accounts["host"],action,at=at)==[int(active)]
                    assert_capability(False)
                    browser_grant(101,0)
                    assert_capability(True)
                    denied("Save notification preferences","preferences")
                    denied("List registered devices","devices")
                    click(hb,"Refresh encrypted inbox")
                    before=len(broadcasts)
                    acknowledge(hb,"Acknowledge delivery")
                    assert len(broadcasts)==before+1 and broadcasts[-1][0]=="delegate"
                    # Confirm the delegate, not the host controller, produced the
                    # successful transaction and the authoritative receipt changed.
                    click(ga,"Sent messages and receipts")
                    assert "private browser message" in conversation(ga).inner_text()
                    assert "Delivered" in conversation(ga).inner_text()
                    admin_call("capabilities","revokeGrant(bytes32)",101)
                    assert_capability(False)
                    denied("Refresh encrypted inbox","inbox")
                    browser_grant(102,evm.get_block_by_number("latest")["timestamp"]+60)
                    assert_capability(True)
                    click(hb,"Refresh encrypted inbox")
                    evm.time_travel(evm.get_block_by_number("latest")["timestamp"]+61)
                    evm.mine_blocks(1)
                    assert_capability(False)
                    denied("Refresh encrypted inbox","inbox")
                    selected["host"]="host"
                    if packaged:page_wallets[hb].select("host")
                    delegated.fill("")
                    click(hb,"Refresh encrypted inbox")
                    print("Delegated SmartAccount browser execution, missing/wrong capability, revocation and expiry passed")
                acknowledge(b,"Acknowledge read")
                click(a,"Sent messages and receipts")
                assert "private browser message · Read" in conversation(a).inner_text()
            attachment=os.urandom(196608)
            conversation(ga).get_by_label("Encrypted attachment (up to 1 MiB)",exact=True).set_input_files(dict(name="integrity.bin",
                mimeType="application/octet-stream",buffer=attachment))
            interruptions.append("send")
            click(ga,"Send encrypted message / retry",success=False)
            assert not interruptions
            from messenger_backup import snapshot
            backup=Path(tmp.name)/"backup.db"
            restored=Path(tmp.name)/"restored.db"
            checksum=snapshot(path,backup)
            assert hashlib.sha256(backup.read_bytes()).hexdigest()==checksum
            snapshot(backup,restored)
            with Journal(restored).tx() as db:
                assert db.execute("PRAGMA integrity_check").fetchall()[0][0]=="ok"
                assert db.execute("SELECT count(*) FROM envelope WHERE context=? AND canonical_id IS NOT NULL",(rid,)).fetchone()[0]==3
            os.environ["MESSENGER_DB"]=str(restored)
            print("Switched Messenger to independently checked restored journal")
            open_panel(ga,"guest")
            click(ga,"Send encrypted message / retry")
            click(hb,"Refresh encrypted inbox")
            with hb.expect_download() as download:
                conversation(hb).get_by_role("button",name="Save attachment").click()
            assert download.value.path().read_bytes()==attachment
            print("Recovered 192 KiB chunked attachment after reload, byte comparison passed")
            hb.set_viewport_size({"width":768,"height":1024})
            interruptions.append("rotate")
            click(hb,"Rotate encryption key / retry",success=False)
            assert not interruptions
            open_panel(hb,"host")
            click(hb,"Rotate encryption key / retry")
            click(hb,"Refresh encrypted inbox")
            assert "private browser message" in conversation(hb).inner_text()
            extra=browser_page(browser,"host",768)
            click(extra,"Register / retry device")
            conversation(ga).get_by_label("Encrypted message",exact=True).fill("private browser message after outage")
            interruptions.append("send")
            click(ga,"Send encrypted message / retry",success=False)
            assert not interruptions
            click(ga,"Send encrypted message / retry")
            for receiver in (hb,extra):
                click(receiver,"Refresh encrypted inbox")
                assert conversation(receiver).inner_text().count("private browser message after outage")==1
                assert receiver.evaluate("document.documentElement.scrollWidth<=innerWidth")
            # Independent sender profiles must decrypt one another's sent history
            # without sharing private keys or exposing pre-enrollment ciphertext.
            if packaged:
                guest_extra=browser_page(browser,"guest",768)
                click(guest_extra,"Register / retry device")
                conversation(ga).get_by_label("Encrypted message",exact=True).fill("independent sender history after enrollment")
                click(ga,"Send encrypted message / retry")
                click(guest_extra,"Sent messages and receipts")
                assert conversation(guest_extra).inner_text().count("independent sender history after enrollment")==1
                assert "private browser message after outage" not in conversation(guest_extra).inner_text()
                conversation(guest_extra).get_by_label("Encrypted message",exact=True).fill("independent second writer history")
                click(guest_extra,"Send encrypted message / retry")
                click(ga,"Sent messages and receipts")
                assert conversation(ga).inner_text().count("independent second writer history")==1
                print("R15.2 PASS: independently encrypted bidirectional sent history")

                # Start both independent Wallet-authorized actions before servicing
                # either approval queue. Alternate real approvals across profiles.
                conversation(ga).get_by_label("Encrypted message",exact=True).fill("simultaneous writer alpha")
                conversation(guest_extra).get_by_label("Encrypted message",exact=True).fill("simultaneous writer beta")
                writers=[(ga,"Send encrypted message / retry"),(guest_extra,"Send encrypted message / retry")]
                results=concurrent_actions(writers)
                for (page,label),accepted in zip(writers,results):
                    if not accepted:click(page,label)
                for receiver in (hb,extra):
                    click(receiver,"Refresh encrypted inbox")
                    for message in ("simultaneous writer alpha","simultaneous writer beta"):
                        assert conversation(receiver).inner_text().count(message)==1
                print("R15.2 PASS: concurrent independent writers with exactly-once recovery")


                conversation(guest_extra).get_by_label("Encrypted message",exact=True).fill("cold restart pending ciphertext")
                interruptions.append("send")
                click(guest_extra,"Send encrypted message / retry",success=False)
                assert not interruptions
                guest_extra=cold_restart(guest_extra,"guest")
                click(guest_extra,"Send encrypted message / retry")
                for receiver in (hb,extra):
                    click(receiver,"Refresh encrypted inbox")
                    assert conversation(receiver).inner_text().count("cold restart pending ciphertext")==1
                print("R15.2 PASS: pending ciphertext recovered after complete Chromium shutdown")
        if packaged:
            # Boundary-sized transfer, interrupted after a committed chunk and
            # resumed from the actual persistent encrypted device queue.
            boundary=os.urandom(1024*1024)
            conversation(guest_extra).get_by_label("Encrypted attachment (up to 1 MiB)",exact=True).set_input_files(dict(
                name="r15-boundary.bin",mimeType="application/octet-stream",buffer=boundary))
            interruptions.append("send")
            click(guest_extra,"Send encrypted message / retry",success=False)
            assert not interruptions
            # Directory ordering is not a delivery contract: the first committed
            # chunk may target either independent host device. Verify both
            # recipients, requiring exactly one incomplete transfer and no
            # prematurely downloadable boundary attachment.
            incomplete=0
            for receiver in (hb,extra):
                click(receiver,"Refresh encrypted inbox")
                panel=conversation(receiver)
                incomplete+=panel.get_by_text("Encrypted attachment incomplete; refresh to resume.",exact=True).count()
                assert panel.locator("p").filter(has_text="r15-boundary.bin").count()==0
            assert incomplete==1,("Expected one committed partial attachment across host devices",incomplete)
            guest_extra=cold_restart(guest_extra,"guest")
            # Interrupt real committed transaction responses at bounded checkpoints.
            # Reopen the durable profile without replacing its queue or keys.
            for _ in range(2):
                click(guest_extra,"Send encrypted message / retry",success=False,maximum=720,checkpoint=40)
                guest_extra=cold_restart(guest_extra,"guest")
            click(guest_extra,"Send encrypted message / retry",maximum=900)
            hb=cold_restart(hb,"host")
            extra=cold_restart(extra,"host")
            ga=cold_restart(ga,"guest")
            for receiver in (hb,extra):
                click(receiver,"Refresh encrypted inbox",maximum=300)
                entry=receiver.locator("p").filter(has_text="r15-boundary.bin")
                assert entry.count()==1
                with receiver.expect_download() as downloaded:
                    entry.get_by_role("button",name="Save attachment").click()
                assert downloaded.value.path().read_bytes()==boundary
            print("R15.2 PASS: full 1 MiB cold-restart transfer to independent recipients")

            # Two distinct profiles start competing mutations of the same
            # account package. Reconcile stale authorizations via fresh consent.
            lifecycle_a=browser_page(browser,"guest",768)
            lifecycle_b=browser_page(browser,"guest",768)
            def reconcile_pair(label):
                actions=[(lifecycle_a,label),(lifecycle_b,label)]
                results=concurrent_actions(actions)
                for (page,operation),accepted in zip(actions,results):
                    if not accepted:click(page,operation)
            def local_device(page):
                return page.evaluate("""async ()=>{const db=await new Promise((ok,no)=>{
                    const r=indexedDB.open('420bnb-encrypted-device-v1');r.onsuccess=()=>ok(r.result);r.onerror=no;});
                    try{return await new Promise((ok,no)=>{const r=db.transaction('devices').objectStore('devices').getAll();
                    r.onsuccess=()=>{const d=r.result.find(x=>x&&x.registered);ok(d?{id:d.id,revision:d.revision}:null);};r.onerror=no;});}finally{db.close();}}""")
            def verify_devices(expected):
                click(ga,"List registered devices")
                rendered=conversation(ga).inner_text()
                for identifier,revision,revoked in expected:
                    assert f"{identifier} · revision {revision} · {'revoked' if revoked else 'registered'}" in rendered
            original_device=local_device(ga)
            reconcile_pair("Register / retry device")
            da,db=local_device(lifecycle_a),local_device(lifecycle_b)
            assert da and db and da["id"]!=db["id"]
            verify_devices([(da["id"],1,False),(db["id"],1,False),(original_device["id"],original_device["revision"],False)])
            reconcile_pair("Rotate encryption key / retry")
            verify_devices([(da["id"],2,False),(db["id"],2,False),(original_device["id"],original_device["revision"],False)])
            reconcile_pair("Revoke device")
            verify_devices([(da["id"],2,True),(db["id"],2,True),(original_device["id"],original_device["revision"],False)])
            print("R15.2 PASS: simultaneous registration rotation revocation preserved independent endpoint packages")

            # Send adversarial but genuinely encrypted, Wallet-authorized
            # attachment chunks through the same production browser action.
            # Set the DOM value directly to model a modified sender, not a
            # forged server response or bypassed recipient validation.
            def malicious_parts(name, conflict):
                return guest_extra.evaluate("""async ({name,conflict})=>{
                    const raw=new Uint8Array(24577);raw.fill(7);
                    const parts=await bnbCrypto.attachmentParts(name,raw);
                    const prefix='420bnb:attachment:v2:';
                    const chunk=JSON.parse(parts[1].slice(prefix.length));
                    if(conflict)chunk.sha256='0'.repeat(64);
                    else chunk.data=btoa(String.fromCharCode(8));
                    parts[1]=prefix+JSON.stringify(chunk);
                    return parts;
                }""",dict(name=name,conflict=conflict))
            for name,conflict in (("r15-corrupt.bin",False),("r15-conflicting.bin",True)):
                for plain in malicious_parts(name,conflict):
                    conversation(guest_extra).get_by_label("Encrypted message",exact=True).evaluate("(el,value)=>{el.value=value;}",plain)
                    click(guest_extra,"Send encrypted message / retry",maximum=300)
            for receiver in (hb,extra):
                click(receiver,"Refresh encrypted inbox",maximum=300)
                for name in ("r15-corrupt.bin","r15-conflicting.bin"):
                    rejected=receiver.locator("p").filter(has_text="Encrypted attachment rejected: "+name)
                    assert rejected.count()==1
                    assert rejected.get_by_role("button",name="Save attachment").count()==0
                    assert receiver.locator("p").filter(has_text="Encrypted attachment: "+name).count()==0
                assert receiver.locator("p").filter(has_text="r15-boundary.bin").get_by_role("button",name="Save attachment").count()==1
            print("R15.2 PASS: corrupt and conflicting encrypted attachments rejected without suppressing valid transfers")


        click(extra,"Revoke device")
        click(extra,"Register / retry device")
        click(extra,"Refresh encrypted inbox")
        assert "private browser message" not in conversation(extra).inner_text()
        assert_identity_revocation()
        closure_and_signout()
        print("R15.5 PASS: full application guest/host authentication, lifecycle, Wallet, receipts, attachment recovery and device management")
        if packaged:
            for driver in packaged_profiles.values():driver.close()
        else:browser.close()
        stop()
    for process in wallet_processes.values():
        process.stdin.close()
        assert process.wait(timeout=10)==0
    print("Chromium WebCrypto with local EVM and "+("packaged MV3 extension" if packaged else "local signing harness")+" passed")
if __name__=="__main__":
    tmp.cleanup()
