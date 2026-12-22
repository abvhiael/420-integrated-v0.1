"""RM15 actual local canonical contracts; all transaction drivers are test-only."""
import json, os, pathlib, time, unittest, urllib.request
from datetime import datetime, timezone
from unittest.mock import patch
from doobr.auth import Denied
from doobr.canonical_identity_clients import RPC, abi, words, hashcode, hexdata, word_int
from doobr.financial_authority import ChainPay, PayRPC, POLICY
from doobr.rm10_arbitration import ArbitrationChain

def h(s): return hashcode(s.encode())
def w(x):
    if isinstance(x,int):return x.to_bytes(32,"big")
    if isinstance(x,bytes):return x.ljust(32,b"\0")
    return hexdata(x).rjust(32,b"\0")
def hx(x):return "0x"+x.hex()
def addr(x):return hx(x[-20:])
ZERO="0x"+"00"*20
class Local:
    def request(self,body):
        with urllib.request.urlopen(urllib.request.Request("http://127.0.0.1:8545",json.dumps(body).encode(),{"Content-Type":"application/json"}),timeout=20) as response:
            return json.load(response)
    def call(self,method,params):
        out=self.request({"jsonrpc":"2.0","id":1,"method":method,"params":params})
        if "error" in out:raise AssertionError(out["error"])
        return out["result"]
    def send(self,from_,to,data,value=0,ok=True):
        tx={"from":from_,"data":data,"gas":hex(25_000_000),"value":hex(value)}
        if to:tx["to"]=to
        txid=self.call("eth_sendTransaction",[tx])
        for _ in range(100):
            receipt=self.call("eth_getTransactionReceipt",[txid])
            if receipt is not None:break
            time.sleep(.1)
        else:raise AssertionError("local transaction receipt unavailable: "+txid)
        assert int(receipt["status"],16)==int(ok),receipt
        return receipt
    def deploy(self,name,*args):
        found=list(pathlib.Path(os.environ["RM15_EVM_ARTIFACTS"]).rglob(name+".json"))
        assert len(found)==1,(name,found)
        code=json.loads(found[0].read_text())["bytecode"]["object"]
        return self.send(self.gov,None,code+"".join(w(a).hex() for a in args))["contractAddress"]
    def invoke(self,from_,to,sig,*args,value=0,ok=True):
        return self.send(from_,to,abi(sig,*map(w,args)),value,ok)
    def read(self,to,sig,*args,n=1):
        return words(self.call("eth_call",[{"to":to,"data":abi(sig,*map(w,args))},"latest"]),n)
    def codehash(self,a):
        return hashcode(hexdata(self.call("eth_getCode",[a,"latest"])))
    def finalized(self):
        self.call("anvil_mine",["0x40"])
        b=self.call("eth_getBlockByNumber",["finalized",False])
        return datetime.fromtimestamp(int(b["timestamp"],16)+1,timezone.utc)
    def timestamp(self):
        return int(self.call("eth_getBlockByNumber",["latest",False])["timestamp"],16)
    def __init__(self):
        assert os.environ.get("RM15_LOCAL_EVM")=="1"
        assert self.call("web3_clientVersion",[]).lower().startswith("anvil")
        assert int(self.call("eth_chainId",[]),16)==420
        self.accounts=self.call("eth_accounts",[])
        self.gov=self.accounts[0]

class ActualContracts(unittest.TestCase):
    def test_pay_registry_vault_observation(self):
        c=Local();gov,merchant,payer,beneficiary,outsider=c.accounts[:5]
        env=c.deploy("GenesisMockEnvironment420")
        registry=c.deploy("ProtocolRegistry",gov)
        def register(id_,a):
            c.invoke(gov,registry,"registerComponent(bytes32,address,(uint16,uint16,uint16),uint8)",id_,a,1,0,0,2)
        for getter,ident in (("governance","GOVERNANCE_AUTHORITY"),("pause","PAUSE_REGISTRY"),("assets","CANONICAL_ASSET_REGISTRY"),("safety","SYSTEM_SAFETY"),("chain","CHAIN_CONTEXT"),("capabilities","ASSET_CAPABILITIES"),("health","SETTLEMENT_HEALTH"),("replay","REPLAY_PROTECTION"),("metadata","METADATA_COMMITMENT")):
            register(h("420/APP/"+ident),addr(c.read(env,getter+"()")[0]))
        cfg=h("rm15 isolated configuration");policy=h("rm15 accepted asset")
        owners={}
        for name in ("InvoiceRegistry420","MerchantRegistry420","PaymentRegistry420","PaymentRouter420","SettlementRouter420","CanonicalPayQuote420"):
            a=c.deploy(name,gov,registry,cfg,*([policy] if name=="CanonicalPayQuote420" else []))
            owners[name]=a;register(hx(c.read(a,"componentId()")[0]),a)
        invoice=owners["InvoiceRegistry420"];payment=owners["PaymentRegistry420"];router=owners["PaymentRouter420"];settlement=owners["SettlementRouter420"];quote=owners["CanonicalPayQuote420"]
        c.invoke(gov,env,"setSettlementAsset(address,bytes32,bool)",ZERO,h("native asset"),1)
        c.invoke(gov,router,"setSettlementRouter(address)",settlement)
        c.invoke(gov,settlement,"setPaymentRouter(address)",router)
        merchant_id=h("rm15 merchant");iid=h("rm15 invoice");metadata=h("rm15 immutable invoice metadata")
        c.invoke(gov,addr(c.read(env,"metadata()")[0]),"set(bytes32,bytes32)",iid,metadata)
        c.invoke(merchant,owners["MerchantRegistry420"],"register(bytes32,bytes32,bytes32,address)",merchant_id,0,0,merchant)
        t=c.timestamp()
        c.invoke(merchant,invoice,"createInvoice(bytes32,(bytes32,address,bytes32,bytes3,uint256,uint64,uint64,uint8,uint8,bool,uint16,bytes32,bytes32,bytes32,bool))",iid,merchant_id,merchant,metadata,b"420",1000,t+120,t+240,0,1,0,0,policy,0,0,1)
        at=c.timestamp();qid=hx(c.read(quote,"quoteNative(bytes32,address,uint256,uint64)",iid,payer,1,at,n=5)[0])
        c.invoke(payer,router,"payNativeInvoice(bytes32,uint256,uint64,bytes32)",iid,1,at,qid,value=1000)
        pid=hx(c.read(payment,"checkoutPaymentForInvoice(bytes32)",iid)[0]);p=c.read(payment,"getPayment(bytes32)",pid,n=13)
        caps=c.deploy("MockCapabilityRegistryDevelopmentComp420")
        vault=c.deploy("DevelopmentCompensationVault420",caps,beneficiary)
        c.invoke(gov,caps,"setAllowedPrincipal(address)",gov)
        app=h("rm15 application");rev=h("rm15 eligible revenue")
        receipt=c.invoke(gov,vault,"contributeNative(bytes32,bytes32,bytes32,uint256,uint16)",app,rev,POLICY,100,1000,value=10)
        cid=hx(c.read(vault,"contributionId(address,bytes32,bytes32)",gov,app,rev)[0])
        at=c.finalized()
        chain=ChainPay(rpc=PayRPC(c),chain_id=420,registry=registry,registry_hash=c.codehash(registry),contracts={k:{"address":a,"code_hash":c.codehash(a)} for k,a in (("payment",payment),("invoice",invoice),("vault",vault))},asset_units={ZERO:{"currency":"420","units_per_minor":1}},vault_beneficiary=beneficiary,vault_source=gov,application_id=app)
        snapshot=dict(payment_ref=pid,invoice_id=iid,asset=ZERO,payer=payer,merchant=merchant,receipt_hash=hx(p[9]),units_per_minor=1,gross_minor=1000,tip_units=0,refunded_minor=0,status="SETTLED",merchant_id=merchant_id,metadata_hash=metadata,dev_minor=10,source=gov,application_id=app,policy_id=POLICY,revenue_ref=rev,contribution_id=cid,vault_tx=receipt["transactionHash"],eligible_net_minor=100,bps=1000)
        self.assertTrue(chain.verify(snapshot,"420",at))
        for changes in ({"payer":outsider},{"receipt_hash":h("wrong")},{"dev_minor":11},{"metadata_hash":h("wrong")}):
            with self.assertRaises(Denied):chain.verify(dict(snapshot,**changes),"420",at)
        with self.assertRaises(Denied):chain.rpc.call("eth_sendTransaction",[])
        c.invoke(gov,vault,"contributeNative(bytes32,bytes32,bytes32,uint256,uint16)",app,rev,POLICY,100,1000,value=10,ok=False)
        print("RM15_ACTUAL_PAY_REGISTRY_VAULT_PASS")
    def test_arbitration_observation(self):
        c=Local();gov,claimant,respondent,resolver,appeal,outsider=c.accounts[:6]
        policies=c.deploy("ArbitrationPolicyRegistry420",gov)
        cases=c.deploy("ArbitrationCaseRegistry420",gov,policies)
        ruling=c.deploy("ArbitrationRulingRegistry420",cases)
        c.invoke(gov,cases,"bindRulingRegistry(address)",ruling)
        domain=h("rm15 dispute");component=h("rm15 local doobr");origin=h("rm15 synthetic order")
        c.invoke(gov,policies,"setPolicy(bytes32,address,address,uint64,uint64,uint8,bool)",domain,resolver,appeal,10,10,1,1)
        receipt=c.invoke(claimant,cases,"openCase(bytes32,address,bytes32,bytes32,bytes32,bytes32)",domain,respondent,component,origin,h("claim"),h("remedy"))
        case=next(l["topics"][1] for l in receipt["logs"] if l["topics"][0]==h("CaseOpened(bytes32,bytes32,address,address,bytes32,bytes32)"))
        chain=ArbitrationChain(RPC(c),chain_id=420,case_registry=cases,case_code_hash=c.codehash(cases),ruling_registry=ruling,ruling_code_hash=c.codehash(ruling),domain_id=domain,origin_component_id=component)
        def observed(state):
            at=c.finalized()
            with patch("doobr.rm10_arbitration.now",return_value=at):
                binding,obs,_,_=chain.read(case,origin)
                self.assertEqual(obs["state"],state);self.assertEqual(binding["claimant_wallet"],claimant)
                with self.assertRaises(Denied):chain.read(case,h("wrong order"))
                return obs
        observed("OPEN")
        sig="submitRuling(bytes32,uint32,bytes32,bytes32,bytes32)"
        c.invoke(outsider,ruling,sig,case,1,h("ruling"),h("remedy"),0,ok=False)
        c.invoke(resolver,ruling,sig,case,1,h("ruling"),h("remedy"),0)
        observed("RULED")
        c.call("evm_increaseTime",[20])
        c.invoke(gov,ruling,"finalizeRuling(bytes32)",case)
        self.assertEqual(observed("FINALIZED")["outcome_code"],1)
        print("RM15_ACTUAL_ARBITRATION_PASS")
