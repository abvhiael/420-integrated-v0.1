"""Actual local contract owners, driven only by a test harness.
No DOOBr transaction execution interface or production credentials.
"""
import hashlib,json,time
from pathlib import Path
from datetime import datetime,timezone
from doobr.auth import Denied
from doobr.canonical_identity_clients import abi,words,hexdata
from doobr.financial_authority import ChainPay,PayRPC,POLICY
from doobr.rm10_arbitration import ArbitrationChain
from doobr.canonical_identity_clients import RPC
from doobr.storage.tests.test_rm15_chain import Local,h,w,hx,addr,ZERO
from doobr.storage.tests.financial_fixture import Fixture
from doobr.retailer import PrepaidProof

class TimedLocal(Local):
    def send(self,*args,**kw):
        # Isolated test chain uses bounded explicitly scheduled past block
        # timestamps. No production clock patch or finality bypass.
        next_=self.timestamp()+1
        assert next_<=int(time.time()),("local chain clock future",next_,int(time.time()))
        self.call("evm_setNextBlockTimestamp",[next_])
        return super().send(*args,**kw)
    def finalize(self):
        target=int(self.call("eth_getBlockByNumber",["latest",False])["number"],16)
        self.call("anvil_mine",["0x3","0x1"])
        b=self.call("eth_getBlockByNumber",["finalized",False])
        assert int(b["number"],16)>=target,(target,b)
        assert 0<=time.time()-int(b["timestamp"],16)<=300,b
        return b

def owners(c):
    gov,merchant,payer,beneficiary,outsider=c.accounts[:5]
    env=c.deploy("GenesisMockEnvironment420")
    registry=c.deploy("ProtocolRegistry",gov)
    def register(id_,a):
        c.invoke(gov,registry,"registerComponent(bytes32,address,(uint16,uint16,uint16),uint8)",id_,a,1,0,0,2)
    for getter,ident in (("governance","GOVERNANCE_AUTHORITY"),("pause","PAUSE_REGISTRY"),("assets","CANONICAL_ASSET_REGISTRY"),("safety","SYSTEM_SAFETY"),("chain","CHAIN_CONTEXT"),("capabilities","ASSET_CAPABILITIES"),("health","SETTLEMENT_HEALTH"),("replay","REPLAY_PROTECTION"),("metadata","METADATA_COMMITMENT")):
        register(h("420/APP/"+ident),addr(c.read(env,getter+"()")[0]))
    cfg=h("rm15 same-order isolated configuration");policy=h("rm15 accepted asset")
    owners={}
    for name in ("InvoiceRegistry420","MerchantRegistry420","PaymentRegistry420","PaymentRouter420","SettlementRouter420","CanonicalPayQuote420"):
        a=c.deploy(name,gov,registry,cfg,*([policy] if name=="CanonicalPayQuote420" else []))
        owners[name]=a;register(hx(c.read(a,"componentId()")[0]),a)
    invoice=owners["InvoiceRegistry420"];payment=owners["PaymentRegistry420"];router=owners["PaymentRouter420"];settlement=owners["SettlementRouter420"];quote=owners["CanonicalPayQuote420"]
    c.invoke(gov,env,"setSettlementAsset(address,bytes32,bool)",ZERO,h("native asset"),1)
    c.invoke(gov,router,"setSettlementRouter(address)",settlement)
    c.invoke(gov,settlement,"setPaymentRouter(address)",router)

    caps=c.deploy("MockCapabilityRegistryDevelopmentComp420")
    vault=c.deploy("DevelopmentCompensationVault420",caps,beneficiary)
    c.invoke(gov,caps,"setAllowedPrincipal(address)",gov)
    return dict(registry=registry,env=env,policy=policy,owners=owners,invoice=invoice,payment=payment,router=router,quote=quote,vault=vault,beneficiary=beneficiary,payer=payer,merchant=merchant,gov=gov,delivery=c.accounts[5],register=register)

def data_words(*args):return b"".join(map(w,args))
def array(xs):return data_words(len(xs),*xs)
def dynamic(signature,heads,tail):
    return abi(signature,*map(w,heads))+tail.hex()
def pay_order(c,context,tenant,order):
    v=context;gov,merchant,payer=v["gov"],v["merchant"],v["payer"]
    invoice,payment,router,quote,vault=v["invoice"],v["payment"],v["router"],v["quote"],v["vault"]
    merchant_id=h("rm15 merchant:"+tenant);iid=h("rm15 invoice:"+tenant+":"+order)
    metadata=h("rm15 metadata:"+tenant+":"+order)
    c.invoke(gov,addr(c.read(v["env"],"metadata()")[0]),"set(bytes32,bytes32)",iid,metadata)
    c.invoke(merchant,v["owners"]["MerchantRegistry420"],"register(bytes32,bytes32,bytes32,address)",merchant_id,0,0,merchant)
    recipients=[merchant,v["delivery"],gov];bps=[8000,1000,1000]
    ar,ab=array(recipients),array(bps)
    split=dynamic("splitCommitment(address[],uint16[],uint8)",[96,96+len(ar),0],ar+ab)
    splitid=hx(words(c.call("eth_call",[{"to":quote,"data":split},"latest"]),1)[0])
    c.invoke(merchant,v["owners"]["MerchantRegistry420"],"schedulePayout(bytes32,address,bytes32,uint64)",merchant_id,merchant,splitid,c.timestamp()+1)
    t=c.timestamp()
    c.invoke(merchant,invoice,"createInvoice(bytes32,(bytes32,address,bytes32,bytes3,uint256,uint64,uint64,uint8,uint8,bool,uint16,bytes32,bytes32,bytes32,bool))",iid,merchant_id,merchant,metadata,b"420",100,t+120,t+240,0,1,0,0,v["policy"],splitid,0,1)
    at=c.timestamp();tail=data_words(192,192+len(ar),0,ZERO,0,0)+ar+ab
    sig="(address[],uint16[],uint8,address,uint256,uint256)"
    q=dynamic("quoteNativePolicy(bytes32,address,uint256,uint64,"+sig+")",[iid,payer,1,at,160],tail)
    qid=hx(words(c.call("eth_call",[{"to":quote,"data":q},"latest"]),5)[0])
    def balance(a):return int(c.call("eth_getBalance",[a,"latest"]),16)
    before=[balance(a) for a in recipients]
    checkout=dynamic("payNativeInvoiceWithPolicy(bytes32,uint256,uint64,bytes32,"+sig+")",[iid,1,at,qid,160],tail)
    c.send(payer,router,checkout,value=100)
    assert [balance(a)-b for a,b in zip(recipients,before)]==[80,10,10]
    pid=hx(c.read(payment,"checkoutPaymentForInvoice(bytes32)",iid)[0]);p=c.read(payment,"getPayment(bytes32)",pid,n=13)
    app=h("rm15 application");rev=h("rm15 eligible revenue:"+tenant+":"+order)
    before=balance(v["beneficiary"])
    receipt=c.invoke(gov,vault,"contributeNative(bytes32,bytes32,bytes32,uint256,uint16)",app,rev,POLICY,10,1000,value=1)
    assert balance(v["beneficiary"])-before==1 and balance(vault)==0
    cid=hx(c.read(vault,"contributionId(address,bytes32,bytes32)",gov,app,rev)[0])
    c.finalize()
    chain=ChainPay(rpc=PayRPC(c),chain_id=420,registry=v["registry"],registry_hash=c.codehash(v["registry"]),contracts={k:{"address":a,"code_hash":c.codehash(a)} for k,a in (("payment",payment),("invoice",invoice),("vault",vault))},asset_units={ZERO:{"currency":"420","units_per_minor":1}},vault_beneficiary=v["beneficiary"],vault_source=gov,application_id=app,max_age=300)
    snapshot=dict(revision=1,previous_digest="0"*64,correction_ref=None,payment_ref=pid,invoice_id=iid,asset=ZERO,payer=payer,merchant=merchant,receipt_hash=hx(p[9]),units_per_minor=1,gross_minor=100,tip_units=0,refunded_minor=0,status="SETTLED",merchant_id=merchant_id,metadata_hash=metadata,retailer_minor=80,delivery_minor=10,protected_minor=0,cost_minor=0,platform_minor=9,dev_minor=1,source=gov,application_id=app,policy_id=POLICY,revenue_ref=rev,contribution_id=cid,vault_tx=receipt["transactionHash"],eligible_net_minor=10,bps=1000)
    assert chain.verify(snapshot,"420",datetime.now(timezone.utc))
    return chain,snapshot

class BoundPay(Fixture):
    def __init__(self,chain,snapshot,tenant,order,consumer,retailer):
        super().__init__()
        self.chain=self.authority.chain=chain
        self.snapshot=snapshot
        self.snapshots={snapshot["payment_ref"]:snapshot}
        self.binding=dict(tenant_id=tenant,order_id=order,consumer_id=consumer,retailer_id=retailer,seller_ref="seller",retailer_order_ref="synthetic-"+order,payment_ref=snapshot["payment_ref"],amount_minor=100,currency="420",chain_id=420)
    def request(self,body):
        if "jsonrpc" in body or any(body.get(k)!=v for k,v in self.binding.items()):
            raise Denied("same-order signed observation binding mismatch")
        return super().request(body)
    def verify_prepaid(self,*,seller_ref,order_ref,at):
        if (seller_ref,order_ref)!=("seller",self.binding["retailer_order_ref"]):
            raise Denied("prepaid order substitution")
        self.chain.verify(self.snapshot,"420",datetime.now(timezone.utc))
        return PrepaidProof(seller_ref,order_ref,self.snapshot["payment_ref"],100,"420",True,False,at)

def arbitration(c,v,tenant,order):
    gov,claimant,respondent,resolver,appeal=v["gov"],v["payer"],v["merchant"],c.accounts[6],c.accounts[7]
    policies=c.deploy("ArbitrationPolicyRegistry420",gov)
    cases=c.deploy("ArbitrationCaseRegistry420",gov,policies)
    ruling=c.deploy("ArbitrationRulingRegistry420",cases)
    c.invoke(gov,cases,"bindRulingRegistry(address)",ruling)
    domain=h("rm15 dispute");component=h("rm15 local doobr")
    origin="0x"+hashlib.sha256(("doobr.dispute.v1:"+tenant+":"+order).encode()).hexdigest()
    c.invoke(gov,policies,"setPolicy(bytes32,address,address,uint64,uint64,uint8,bool)",domain,resolver,appeal,10,10,1,1)
    rec=c.invoke(claimant,cases,"openCase(bytes32,address,bytes32,bytes32,bytes32,bytes32)",domain,respondent,component,origin,h("claim:"+order),h("remedy:"+order))
    case=next(l["topics"][1] for l in rec["logs"] if l["topics"][0]==h("CaseOpened(bytes32,bytes32,address,address,bytes32,bytes32)"))
    c.finalize()
    chain=ArbitrationChain(RPC(c),chain_id=420,case_registry=cases,case_code_hash=c.codehash(cases),ruling_registry=ruling,ruling_code_hash=c.codehash(ruling),domain_id=domain,origin_component_id=component,max_age=300)
    return chain,case,ruling,resolver
