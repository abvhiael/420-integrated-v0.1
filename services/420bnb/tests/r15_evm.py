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
from messenger_service import initialize, authorize_request, Journal, encode, Chain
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
    binary = next(Path(sys.argv[1]).glob("*_sol_"+contract+".bin")).read_text().strip()
    contracts[name] = send(admin,{"data":"0x"+binary+"".join(map(word,args))}).lower()


deploy("protocol","ProtocolRegistry",admin)
deploy("capabilities","CapabilityRegistry420")
for name,typ in zip(GRAPH,["Authorization","EndpointRegistry","BlockRegistry","ConversationRegistry",
                           "EnvelopeRegistry","ReceiptRegistry","Router"],strict=True):
    deploy(name,"Messenger"+typ+"420",*(contracts[k] for k in GRAPH[name].values()))


class Local(Chain):
    def rpc(self,method,*args):
        if method=="eth_chainId":
            return "0x1"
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
config = dict(accounts=accounts,contracts=contracts,chain_id=1,service_version=1,rpc="https://local.invalid",
              transport_hash=hexhash(b"transport"),genesis_hash=evm.get_block_by_number(0)["hash"][2:],
              checkpoint=dict(height=1,hash=evm.get_block_by_number(1)["hash"][2:]),
              code_sha256={k:hashlib.sha256(bytes.fromhex(evm.get_code(v)[2:])).hexdigest() for k,v in contracts.items()})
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
        proof = base64.b64encode(encode([expiry,salt,"0x"+sig.hex()])).decode()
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
    key=ec.generate_private_key(ec.SECP256R1()).public_key().public_bytes(Encoding.X962,PublicFormat.UncompressedPoint)
    return dict(**d,revision=rev,public_key=base64.b64encode(key).decode())


g,h={"device":"guest-001"},{"device":"host-0001"}
run("guest","register",fresh(g,1))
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
    source=(Path(__file__).resolve().parents[3]/"web/bnb/index.html").read_text()
    script=source[source.index("const bnbCrypto ="):source.index("function hostHeaders()")]
    def browser_page(browser,actor,width):
        page=browser.new_page(viewport={"width":width,"height":780})
        peer="host" if actor=="guest" else "guest"
        def wallet(req):
            method=req["method"]
            who=accounts[actor]
            if method=="eth_requestAccounts":
                return [who]
            if method=="eth_chainId":
                return "0x1"
            if method=="personal_sign":
                msg=bytes.fromhex(req["params"][0][2:])
                key=evm.backend.account_keys[[admin,guest,host].index(who)]
                return "0x"+Account.sign_message(encode_defunct(primitive=msg),key.to_bytes()).signature.hex()
            if method=="eth_sendTransaction":
                tx=req["params"][0]
                assert tx["from"]==who and tx["to"] in contracts.values()
                return evm.send_transaction(dict(to=tx["to"],data=tx["data"],gas=9500000,**{"from":who}))
            if method=="eth_getTransactionReceipt":
                r=evm.get_transaction_receipt(req["params"][0])
                return dict(status=hex(r["status"]),blockNumber=hex(r["block_number"]))
            assert method=="eth_getBlockByNumber"
            return dict(number=hex(evm.get_block_by_number("latest")["number"]))
        def request(route):
            if route.request.url.endswith("/authorization"):
                return route.fulfill(json=dict(schema="bnb-messenger-context/v1",context_id="browser",
                    actor_subject=actor,peer_subject=peer,chain_id=1,manifest_sha256="a"*64,
                    transport_authority="420Messenger",wallet_authorization_required=True))
            if route.request.url.endswith("/operation"):
                body=route.request.post_data_json
                assert "private browser message" not in route.request.post_data
                req=dict(operation=body["operation"],payload=body["payload"],manifest_sha256="a"*64,
                         scope=dict(actor=actor,peer=peer,context_id="browser"))
                result=authorize_request(Journal(path),Local(config),req,body["wallet_proof"])
                return route.fulfill(json=result)
            return route.fulfill(content_type="text/html",body="<main></main>")
        page.expose_function("walletRequest",wallet)
        page.route("**/*",request)
        page.goto("https://bnb.invalid/")
        page.add_script_tag(content="window.ethereum={request:walletRequest};let hostProof='local';function hostHeaders(){return {}};"+script+
                            'document.querySelector("main").append(messengerHandoff("browser"))')
        page.get_by_text("Open encrypted Messenger conversation").click()
        return page
    def click(page,label):
        button=page.get_by_role("button",name=label,exact=True)
        button.click()
        page.wait_for_function("()=>![...document.querySelectorAll('button')].some(x=>x.disabled&&x.textContent!=='Open encrypted Messenger conversation'&&!x.textContent.startsWith('Acknowledge'))")
        assert page.get_by_role("status").inner_text().startswith("Operation confirmed"),label
    with sync_playwright() as pw:
        browser=pw.chromium.launch(executable_path=os.getenv("CHROMIUM") or None,args=["--no-sandbox"])
        ga=browser_page(browser,"guest",1280)
        hb=browser_page(browser,"host",375)
        for page in (ga,hb):
            click(page,"Register / retry device")
        click(ga,"Request conversation")
        click(hb,"Accept conversation")
        for a,b in ((ga,hb),(hb,ga)):
            a.locator("textarea").fill("private browser message")
            click(a,"Send encrypted message / retry")
            click(b,"Refresh encrypted inbox")
            assert "private browser message" in b.locator("main").inner_text()
            b.get_by_text("Acknowledge read").click()
            b.wait_for_function("()=>[...document.querySelectorAll('button')].some(x=>x.disabled&&x.textContent==='Acknowledge read')")
            click(a,"Sent messages and receipts")
            assert "private browser message · Read" in a.locator("main").inner_text()
        hb.set_viewport_size({"width":768,"height":1024})
        click(hb,"Rotate encryption key / retry")
        click(hb,"Refresh encrypted inbox")
        assert "private browser message" in hb.locator("main").inner_text()
        browser.close()
    print("Chromium WebCrypto with local EVM and test Wallet bridge passed")
tmp.cleanup()
