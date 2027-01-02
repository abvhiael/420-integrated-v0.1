"""Actual Anvil native Pay contracts, independent TLS merchant owner, subscription state.

Only test setup uses unlocked local accounts and ancillary Genesis policy mocks.
Invoice creation uses an independently generated EOA and real signed raw
transaction, settlement and refund are actual canonical contract transfers.
"""
import json
import os
from pathlib import Path
import sqlite3
import ssl
import tempfile
import time
import threading
import unittest
from contextlib import contextmanager
from dataclasses import replace
from hashlib import sha256
from http.server import HTTPServer
from types import SimpleNamespace

if os.environ.get("PB_R13_LOCAL_EVM")=="1":
    from eth_account import Account
    from eth_utils import keccak, to_checksum_address
    from puffbuddies.merchant_owner.service import MerchantExecutor, Limits, PATH, handler
from puffbuddies.domain.premium_entitlements import PaymentAccountBinding, PremiumDenied, load_entitlement, PremiumFeature, EntitlementState
from puffbuddies.domain.subscription_billing import SubscriptionBilling, NATIVE_ASSET
from puffbuddies.domain.subscriptions import Tier, PriceObservation, PLUS
from puffbuddies.domain.types import ProfileId
from puffbuddies.integrations.chain_reader import ChainConfiguration, ChainReader, ContractPin, ServicePin, SERVICE_KEYS, words
from puffbuddies.integrations.native_transport import NativeTransport, ProviderOrigin, ProviderUnavailable
from puffbuddies.integrations.subscription_pay import CanonicalSubscriptionPay, COMPONENTS
from puffbuddies.storage.runtime import RuntimeStore

KEY="local-only-merchant-authentication-"*2
ZERO="0x"+"0"*40
def h(text):return "0x"+keccak(text=text).hex()
def word(x):
    if isinstance(x,int):return f"{x:064x}"
    if isinstance(x,bytes):return x.hex().ljust(64,"0")
    return x.removeprefix("0x").rjust(64,"0")
def data(sig,*args):return h(sig)[:10]+"".join(word(x) for x in args)
def address(w):return "0x"+w[-40:]

class DiagnosticTransport:
    def __init__(self,transport):self.transport=transport
    def request(self,method,path,body):
        result=self.transport.request(method,path,body)
        if "error" in result and body.get("method")=="eth_call":
            print("LOCAL_RPC_CALL_ERROR",body["params"][0]["data"][:10],
                  str(result["error"].get("message",""))[:300],flush=True)
        return result

class Local:
    def __init__(self):
        if os.environ.get("PB_R13_LOCAL_EVM")!="1":raise RuntimeError("explicit test-only local EVM required")
        self.transport=DiagnosticTransport(NativeTransport(ProviderOrigin("http://127.0.0.1:8545",True)))
        assert self.rpc("web3_clientVersion",[]).lower().startswith("anvil")
        assert int(self.rpc("eth_chainId",[]),16)==420
        self.gov,self.payer,self.payout,self.outsider=self.rpc("eth_accounts",[])[:4]
    def rpc(self,m,p):
        result=self.transport.request("POST","/",{"jsonrpc":"2.0","id":1,"method":m,"params":p})
        if "error" in result:raise ProviderUnavailable(str(result["error"].get("message","local RPC failure")))
        return result["result"]
    def receipt(self,txid):
        for _ in range(100):
            result=self.rpc("eth_getTransactionReceipt",[txid])
            if result is not None:return result
            time.sleep(.1)
        raise AssertionError("local transaction receipt unavailable: "+txid)
    def send(self,actor,target,calldata,value=0,ok=True):
        tx={"from":actor,"data":calldata,"gas":hex(25_000_000),"value":hex(value)}
        if target:tx["to"]=target
        txid=self.rpc("eth_sendTransaction",[tx])
        receipt=self.receipt(txid)
        assert int(receipt["status"],16)==int(ok),receipt
        return receipt
    def invoke(self,actor,target,sig,*args,value=0,ok=True):
        return self.send(actor,target,data(sig,*args),value,ok)
    def read(self,target,sig,*args,n=1):
        return words(self.rpc("eth_call",[{"to":target,"data":data(sig,*args)},"latest"]),n)
    def deploy(self,name,*args):
        p=list(Path(os.environ["PB_R13_EVM_ARTIFACTS"]).rglob(name+".json"))
        assert len(p)==1,(name,p)
        bytecode=json.loads(p[0].read_text())["bytecode"]["object"]
        return self.send(self.gov,None,bytecode+"".join(word(x) for x in args))["contractAddress"].lower()
    def pin(self,a):
        raw=bytes.fromhex(self.rpc("eth_getCode",[a,"latest"])[2:])
        return ContractPin(a.lower(),sha256(raw).hexdigest(),"0x"+keccak(raw).hex())
    def finalize(self):
        target=self.rpc("eth_getBlockByNumber",["latest",False])
        self.rpc("anvil_mine",["0x40","0x1"])
        final=self.rpc("eth_getBlockByNumber",["finalized",False])
        self.assert_finalized(target,final)
    def assert_finalized(self,target,final):
        assert int(final["number"],16)>=int(target["number"],16),(target["number"],final["number"])
        assert int(final["timestamp"],16)>=int(target["timestamp"],16),(target["timestamp"],final["timestamp"])
    def clock(self):
        return int(self.rpc("eth_getBlockByNumber",["latest",False])["timestamp"],16)
    def balance(self,a):
        return int(self.rpc("eth_getBalance",[a,"latest"]),16)
    def signed(self,account,target,calldata,value=0):
        tx=account.sign_transaction({"chainId":420,"nonce":int(self.rpc("eth_getTransactionCount",[account.address,"latest"]),16),
            "to":to_checksum_address(target),"data":calldata,"value":value,"gas":2_000_000,
            "gasPrice":int(self.rpc("eth_gasPrice",[]),16)})
        tid=self.rpc("eth_sendRawTransaction",["0x"+bytes(tx.raw_transaction).hex()])
        result=self.receipt(tid)
        assert int(result["status"],16)==1,result
        return result

class LostAck:
    def __init__(self,transport):
        self.transport=transport
        self.lose=True
        self.broadcasts=0
    def request(self,method,path,body):
        result=self.transport.request(method,path,body)
        if body["method"]=="eth_sendRawTransaction":
            self.broadcasts+=1
            if self.lose:
                self.lose=False
                raise ProviderUnavailable("deliberate post-broadcast transport interruption")
        return result

@contextmanager
def owner_server(authority,account,directory,limits):
    ready=threading.Event()
    context={}
    def run():
        try:
            executor=MerchantExecutor(authority,account,directory,limits)
            try:
                server=HTTPServer(("127.0.0.1",0),handler(executor,KEY))
                tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
                tls.load_cert_chain(os.environ["PB_R13_TLS_CERT"],os.environ["PB_R13_TLS_KEY"])
                server.socket=tls.wrap_socket(server.socket,server_side=True)
                context["server"]=server
                ready.set()
                with server:server.serve_forever(poll_interval=.05)
            finally:executor.close()
        except BaseException as exc:
            context["error"]=exc
            ready.set()
    worker=threading.Thread(target=run,daemon=True)
    worker.start()
    if not ready.wait(10):raise RuntimeError("owner startup unavailable")
    if "error" in context:raise context["error"]
    server=context["server"]
    origin="https://127.0.0.1:"+str(server.server_port)
    try:
        yield NativeTransport(ProviderOrigin(origin),private_path=PATH,service_credential=KEY,timeout=10),origin
    finally:
        server.shutdown()
        worker.join(10)
        if "error" in context:raise context["error"]

@unittest.skipUnless(os.environ.get("PB_R13_LOCAL_EVM")=="1","local canonical EVM opt-in")
class ActualMerchantChain(unittest.TestCase):
    def test_actual_signed_invoice_purchase_refund_and_recovery(self):
        c=Local()
        gov,payer,payout,outsider=c.gov,c.payer,c.payout,c.outsider
        merchant=Account.create()
        m=merchant.address.lower()
        c.send(gov,m,"0x",10**20)
        env=c.deploy("GenesisMockEnvironment420")
        registry=c.deploy("ProtocolRegistry",gov)
        def register(id_,a):
            c.invoke(gov,registry,"registerComponent(bytes32,address,(uint16,uint16,uint16),uint8)",id_,a,1,0,0,2)
        for getter,ident in (("governance","GOVERNANCE_AUTHORITY"),("pause","PAUSE_REGISTRY"),("assets","CANONICAL_ASSET_REGISTRY"),
                ("safety","SYSTEM_SAFETY"),("chain","CHAIN_CONTEXT"),("capabilities","ASSET_CAPABILITIES"),
                ("health","SETTLEMENT_HEALTH"),("replay","REPLAY_PROTECTION"),("metadata","METADATA_COMMITMENT")):
            register(h("420/APP/"+ident),address(c.read(env,getter+"()")[0]))
        cfg,assets=h("PB-R13 local-only config"),h("PB-R13 native asset policy")
        owners={}
        for name in ("InvoiceRegistry420","MerchantRegistry420","PaymentRegistry420","PaymentRouter420",
                     "SettlementRouter420","CanonicalPayQuote420","RefundManager420"):
            a=c.deploy(name,gov,registry,cfg,*([assets] if name=="CanonicalPayQuote420" else []))
            owners[name]=a
            register("0x"+c.read(a,"componentId()")[0],a)
        inv,merchants,payments,router,settlement,quote,refunds=(owners[k] for k in ("InvoiceRegistry420","MerchantRegistry420",
             "PaymentRegistry420","PaymentRouter420","SettlementRouter420","CanonicalPayQuote420","RefundManager420"))
        c.invoke(gov,env,"setSettlementAsset(address,bytes32,bool)",ZERO,h("native asset"),1)
        c.invoke(gov,router,"setSettlementRouter(address)",settlement)
        c.invoke(gov,settlement,"setPaymentRouter(address)",router)
        c.invoke(gov,refunds,"setPaymentRegistry(address)",payments)
        merchant_id=h("PB-R13 isolated merchant")
        registration=c.signed(merchant,merchants,data("registerForController(bytes32,address,address)",merchant_id,m,payout))
        self.assertEqual(address(c.read(merchants,"merchants(bytes32)",merchant_id,n=6)[0]),m)
        self.assertEqual(address(c.read(merchants,"currentPayout(bytes32)",merchant_id,n=3)[0]),payout.lower())
        print("LOCAL_MERCHANT_REGISTERED",registration["transactionHash"],flush=True)
        c.invoke(gov,registry,"publishService(bytes32,address,bytes32,bytes32,uint32,bool)",
                 "0x"+SERVICE_KEYS["420Pay"],router,c.pin(router).code_hash,h("local release"),1,1)
        c.finalize()
        pins={k:c.pin(a) for k,a in (("invoice",inv),("merchant",merchants),("native_quote",quote))}
        chain_config=ChainConfiguration(420,c.rpc("eth_getBlockByNumber",["0x0",False])["hash"],
            c.pin(registry),{"420Pay":ServicePin(1,c.pin(router))},{"payment":c.pin(payments)})
        actual=ChainReader(chain_config,c.transport,clock=c.clock)
        block,stamp=actual.finalized()
        print("LOCAL_FINALIZED_PAYOUT_CHECK",block["blockHash"],stamp,flush=True)
        self.assertEqual(address(actual._view(merchants,"20003022",merchant_id[2:],6,block)[0]),m)
        profile_row=actual._view(merchants,"8cfecbee",merchant_id[2:]+word(1),4,block)
        self.assertEqual(address(profile_row[0]),payout.lower())
        self.assertEqual(int(profile_row[3],16),1)
        self.assertLessEqual(int(profile_row[1],16),stamp)
        lost=LostAck(c.transport)
        executor_chain=ChainReader(chain_config,lost,clock=c.clock)
        profile=ProfileId("local-qualified-profile")
        def bind(session,p):
            return PaymentAccountBinding(p,payer.lower() if session=="valid" else outsider.lower())
        providers=SimpleNamespace(chain=actual,payment_account=bind)
        owner=CanonicalSubscriptionPay(SimpleNamespace(chain=executor_chain),merchant_id,m,payout.lower(),
            "https://pay.example.invalid",pins,None,PATH,30*86400)
        self.assertTrue(owner.ready())
        limits=Limits(1000*10**18,1_500_000,10**11)
        with tempfile.TemporaryDirectory() as root:
            d=Path(root)/"owner";d.mkdir(mode=0o700)
            db=Path(root)/"app";db.mkdir(mode=0o700)
            store=RuntimeStore(str(db))
            try:
                def billing(transport):
                    a=replace(owner,providers=providers,execution=transport)
                    return SubscriptionBilling(store,a,lambda:PriceObservation(100,2,c.clock()),b"k"*32,"policy",c.clock)
                def call(fn,*a):
                    with store.transaction():return fn(profile,"valid",*a)
                with owner_server(owner,merchant,str(d),limits) as (transport,origin):
                    b=billing(transport)
                    pending=call(b.select,Tier.PLUS)["pending"]
                    self.assertEqual(pending["usdCents"],399)
                    self.assertEqual(int(pending["nativeUnits"]),399*10**16)
                    with self.assertRaises(ProviderUnavailable):call(b.checkout)
                    self.assertEqual(lost.broadcasts,1)
                    with store.transaction():
                        period=store.get("subscription",str(profile)).values["pending"]
                    ref=b._invoice(profile,period)
                    with sqlite3.connect(d/"merchant-commands.sqlite3") as journal:
                        txid=journal.execute("SELECT txhash FROM commands WHERE id=?",(ref,)).fetchone()[0]
                    receipt=c.receipt(txid)
                    self.assertEqual(int(receipt["status"],16),1)
                    self.assertEqual(c.rpc("eth_getTransactionByHash",[txid])["from"].lower(),m)
                    self.assertEqual(c.rpc("eth_getTransactionByHash",[txid])["value"],"0x0")
                # Restart owner before finality, retry identical signed command.
                with owner_server(owner,merchant,str(d),limits) as (transport,origin):
                    b=billing(transport)
                    call(b.checkout)
                    self.assertEqual(lost.broadcasts,1)
                    c.finalize()
                    result=call(b.checkout)
                    self.assertIn(ref,result["checkoutUrl"])
                    self.assertEqual(call(b.checkout)["checkoutUrl"],result["checkoutUrl"])
                    self.assertEqual(lost.broadcasts,1)
                    # Direct duplicate request to actual TLS owner: no new signature.
                    a=b.authority
                    a.issue(ref,int(pending["nativeUnits"]),pending["expiresAt"])
                    with self.assertRaises(ProviderUnavailable):
                        a.issue(ref,int(pending["nativeUnits"])+1,pending["expiresAt"])
                    with self.assertRaises(ProviderUnavailable):
                        transport.request("POST",PATH,{"commandId":ref,"descriptor":{"target":inv,"controller":m,"value":"1","calldata":"0x","invoiceId":ref}})
                    bad=NativeTransport(ProviderOrigin(origin),private_path=PATH,service_credential="wrong-"*8)
                    with self.assertRaises(ProviderUnavailable):
                        bad.request("POST",PATH,{"commandId":ref})
                    self.assertEqual(lost.broadcasts,1)
                    with sqlite3.connect(d/"merchant-commands.sqlite3") as journal:
                        self.assertEqual(journal.execute("SELECT COUNT(*) FROM commands").fetchone()[0],1)
                    with store.transaction():
                        self.assertEqual(b.view(b.reconcile(profile,"valid"))["activeTier"],"FREE")
                    amount=int(pending["nativeUnits"])
                    before=c.balance(payout)
                    at=c.clock()
                    qid="0x"+c.read(quote,"quoteNative(bytes32,address,uint256,uint64)",ref,payer,1,at,n=5)[0]
                    tx=c.invoke(payer,router,"payNativeInvoice(bytes32,uint256,uint64,bytes32)",ref,1,at,qid,value=amount)
                    self.assertEqual(c.balance(payout)-before,amount)
                    c.invoke(payer,router,"payNativeInvoice(bytes32,uint256,uint64,bytes32)",ref,1,at,qid,value=amount,ok=False)
                    self.assertEqual(c.balance(payout)-before,amount)
                    c.finalize()
                    pid="0x"+c.read(payments,"checkoutPaymentForInvoice(bytes32)",ref)[0]
                    with self.assertRaises(PremiumDenied):
                        with store.transaction():b.reconcile(profile,"wrong")
                    with store.transaction():
                        self.assertEqual(b.view(b.reconcile(profile,"valid"))["activeTier"],"PLUS")
                        for feature in PLUS:self.assertEqual(load_entitlement(store,profile,feature)[0].state,EntitlementState.ACTIVE)
                    store.close();store=RuntimeStore(str(db));b=billing(transport)
                    with store.transaction():
                        self.assertEqual(b.view(b.reconcile(profile,"valid"))["activeTier"],"PLUS")
                    refund_amount=amount//2
                    payer_balance=c.balance(payer)
                    refund_id=h("PB-R13 local refund")
                    rt=c.signed(merchant,refunds,data("payMerchantRefund(bytes32,bytes32,uint256,bytes32)",refund_id,pid,refund_amount,h("local test")),refund_amount)
                    self.assertEqual(c.balance(payer)-payer_balance,refund_amount)
                    c.finalize()
                    with store.transaction():
                        self.assertEqual(b.view(b.reconcile(profile,"valid"))["activeTier"],"FREE")
                        for feature in PLUS:self.assertEqual(load_entitlement(store,profile,feature)[0].state,EntitlementState.REVOKED)
                        self.assertNotIn(ref,str(store.get("subscription",str(profile)).values))
                    print("PB_R13_ACTUAL_CANONICAL_PAY_PASS invoiceTx="+txid+" paymentTx="+tx["transactionHash"]+" refundTx="+rt["transactionHash"])
            finally:store.close()
