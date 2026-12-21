"""RM07: current canonical financial observations, never transaction execution.

A signed Pay accounting snapshot binds the off-chain order and identities to
the exact finalized chain payment/invoice and (if nonzero) Vault contribution.
No local conversion, fee collection, refund, custody or compensation execution.
"""
import hashlib
import os
import secrets
from datetime import datetime,timezone
from .auth import Denied
from .signed_authority import KeyInventory,SignedClaims,canonical,require,load_small,parse,opaque,uid
from .canonical_identity_clients import HTTPSJSON,approved_url,RPC,abi,words,word_int,hexdata,hashcode
from .retailer import AuthorizedRetailOrder

ZERO="0"*64
MAX=2**63-1
STATUSES={5:"SETTLED",6:"REFUNDED",7:"PARTIALLY_REFUNDED"}
AMOUNTS=("gross_minor","retailer_minor","delivery_minor","protected_minor","cost_minor","platform_minor","dev_minor","refunded_minor")
FIELDS=set(AMOUNTS)|{"revision","previous_digest","status","correction_ref","invoice_id","payment_ref","receipt_hash","payer","merchant","merchant_id","metadata_hash","asset","units_per_minor","tip_units","policy_id","revenue_ref","contribution_id","vault_tx","source","application_id","bps","eligible_net_minor"}
POLICY=hashcode(b"420/REVENUE/POLICY/APPLICATION_REVENUE/V1")
def now():return datetime.now(timezone.utc)
def digest(x):return hashlib.sha256(canonical(x)).hexdigest()
def hx(x,n=32):
    require(isinstance(x,str) and x==x.lower())
    v=hexdata(x,n);require(any(v));return v
def address(x,zero=False):
    v=hexdata(x,20);require(x==x.lower() and (zero or any(v)));return b"\0"*12+v
def integer(x,lo=0,hi=MAX):
    require(type(x) is int and lo<=x<=hi);return x

class PayRPC(RPC):
    def call(self,method,params):
        if method!="eth_getTransactionReceipt":return super().call(method,params)
        # Read-only receipt lookup, never eth_sendTransaction or signing.
        r=self.transport.request({"jsonrpc":"2.0","id":1,"method":method,"params":params})
        require(r.get("jsonrpc")=="2.0" and type(r.get("id")) is int and r["id"]==1 and "error" not in r and "result" in r)
        return r["result"]

class ChainPay:
    """Operator-approved immutable releases and current Registry membership."""
    def __init__(self,*,rpc,chain_id,registry,registry_hash,contracts,asset_units,vault_beneficiary,vault_source,application_id,max_age=120):
        self.rpc=rpc;self.chain_id=integer(chain_id,1);self.registry=registry
        address(registry);hx(registry_hash);self.registry_hash=registry_hash
        require(set(contracts)=={"payment","invoice","vault"})
        self.contracts=contracts
        for x in contracts.values():
            require(set(x)=={"address","code_hash"});address(x["address"]);hx(x["code_hash"])
        require(len({x["address"] for x in contracts.values()}|{registry})==4)
        self.asset_units=asset_units
        for asset,terms in asset_units.items():
            address(asset,True);require(set(terms)=={"currency","units_per_minor"} and terms["currency"] in ("CAD","USD","420"))
            integer(terms["units_per_minor"],1)
        address(vault_beneficiary);address(vault_source);hx(application_id)
        self.beneficiary,self.source,self.application=vault_beneficiary,vault_source,application_id
        self.max_age=integer(max_age,1,300)
    def read(self,target,sig,args,tag,n):
        return words(self.rpc.call("eth_call",[{"to":target,"data":abi(sig,*args)},tag]),n)
    def block(self,at):
        require(int(self.rpc.call("eth_chainId",[]),16)==self.chain_id)
        b=self.rpc.call("eth_getBlockByNumber",["finalized",False])
        hx(b["hash"]);require(0<=at.timestamp()-int(b["timestamp"],16)<=self.max_age)
        tag={"blockHash":b["hash"],"requireCanonical":True}
        require(hashcode(hexdata(self.rpc.call("eth_getCode",[self.registry,tag])))==self.registry_hash)
        for name,x in self.contracts.items():
            require(hashcode(hexdata(self.rpc.call("eth_getCode",[x["address"],tag])))==x["code_hash"])
            if name!="vault":
                cid=hexdata(hashcode(("420/APP/420PAY/"+name.upper()+"_REGISTRY").encode()),32)
                comp=self.read(self.registry,"component(bytes32)",[cid],tag,7)
                require(comp[0]==cid and comp[1]==address(x["address"]) and comp[2]==hx(x["code_hash"]) and word_int(comp[6])==2)
        return b,tag
    def verify(self,s,currency,at):
        b,tag=self.block(at)
        payment=self.contracts["payment"]["address"];invoice=self.contracts["invoice"]["address"]
        pid=hx(s["payment_ref"]);iid=hx(s["invoice_id"]);asset=address(s["asset"],True)
        terms=self.asset_units.get(s["asset"])
        require(terms=={"currency":currency,"units_per_minor":s["units_per_minor"]},"unapproved settlement denomination")
        unit=s["units_per_minor"]
        p=self.read(payment,"getPayment(bytes32)",[pid],tag,13)
        require(p[0]==iid and p[1]==address(s["payer"]) and p[2]==address(s["merchant"]) and p[5]==asset and p[9]==hx(s["receipt_hash"]))
        require(word_int(p[6])+word_int(p[10])==s["gross_minor"]*unit and word_int(p[10])==s["tip_units"] and word_int(p[11])==s["refunded_minor"]*unit)
        require(STATUSES.get(word_int(p[12]))==s["status"])
        i=self.read(invoice,"getInvoice(bytes32)",[iid],tag,15)
        require(i[0]==hx(s["merchant_id"]) and i[1]==p[2] and i[2]==hx(s["metadata_hash"]) and i[3]==currency.encode()+b"\0"*29)
        require(word_int(i[4])==word_int(p[6]) and word_int(i[7])==0 and word_int(i[9])==0)
        require(self.read(payment,"checkoutPaymentForInvoice(bytes32)",[iid],tag,1)==[pid])
        require(word_int(self.read(invoice,"paidAmount(bytes32)",[iid],tag,1)[0])==word_int(p[6]))
        require(word_int(self.read(invoice,"isClosed(bytes32)",[iid],tag,1)[0])==1)
        if s["dev_minor"]:
            self.vault(s,b,tag)
        return b["hash"]
    def vault(self,s,b,tag):
        v=self.contracts["vault"]["address"]
        require(s["source"]==self.source and s["application_id"]==self.application and s["policy_id"]==POLICY)
        ref=hx(s["revenue_ref"]);cid=hx(s["contribution_id"])
        require(self.read(v,"policyId()",[],tag,1)==[hx(POLICY)])
        require(self.read(v,"beneficiary()",[],tag,1)==[address(self.beneficiary)])
        require(word_int(self.read(v,"MAX_COMPENSATION_BPS()",[],tag,1)[0])==1000)
        require(self.read(v,"contributionId(address,bytes32,bytes32)",[address(self.source),hx(self.application),ref],tag,1)==[cid])
        require(word_int(self.read(v,"consumedRevenueContribution(bytes32)",[cid],tag,1)[0])==1)
        unit=s["units_per_minor"];basis=s["eligible_net_minor"]*unit
        amount=s["dev_minor"]*unit
        require(word_int(self.read(v,"expectedCompensation(uint256,uint16)",[basis.to_bytes(32,"big"),s["bps"].to_bytes(32,"big")],tag,1)[0])==amount)
        tx=s["vault_tx"];hx(tx);r=self.rpc.call("eth_getTransactionReceipt",[tx])
        require(r["transactionHash"]==tx and int(r["status"],16)==1)
        n=int(r["blockNumber"],16);require(n<=int(b["number"],16))
        included=self.rpc.call("eth_getBlockByNumber",[r["blockNumber"],False]);require(included["hash"]==r["blockHash"])
        oldtag={"blockHash":r["blockHash"],"requireCanonical":True}
        require(hashcode(hexdata(self.rpc.call("eth_getCode",[v,oldtag])))==self.contracts["vault"]["code_hash"])
        topic=hashcode(b"DevelopmentCompensationForwarded(bytes32,bytes32,bytes32,address,address,address,uint256,uint16,uint256,bytes32)")
        wanted=[topic,s["contribution_id"],self.application,s["revenue_ref"]]
        expected=[address(self.source),address(s["asset"],True),address(self.beneficiary),basis.to_bytes(32,"big"),s["bps"].to_bytes(32,"big"),amount.to_bytes(32,"big"),hx(POLICY)]
        matches=[x for x in r["logs"] if x["address"]==v and x["topics"]==wanted and x.get("removed") is False and x["blockHash"]==r["blockHash"] and x["transactionHash"]==tx and words(x["data"],7)==expected]
        require(len(matches)==1,"canonical vault forwarding event absent or ambiguous")

def validate(s,amount):
    require(isinstance(s,dict) and set(s)==FIELDS)
    integer(s["revision"],1);require(isinstance(s["previous_digest"],str) and len(s["previous_digest"])==64 and all(c in "0123456789abcdef" for c in s["previous_digest"]))
    for k in AMOUNTS:integer(s[k])
    require(s["gross_minor"]==amount and amount>0 and amount==sum(s[k] for k in AMOUNTS[1:]))
    integer(s["units_per_minor"],1);integer(s["tip_units"],0,2**256-1)
    require(s["tip_units"]<=s["protected_minor"]*s["units_per_minor"] or s["status"]=="REFUNDED")
    net=integer(s["eligible_net_minor"])
    require(net==s["platform_minor"]+s["dev_minor"],"eligible net revenue only")
    bps=integer(s["bps"],0,1000)
    require(s["policy_id"]==POLICY and s["dev_minor"]==net*bps//10000)
    if s["dev_minor"]:
        for k in ("revenue_ref","contribution_id","vault_tx","application_id"):hx(s[k])
        address(s["source"])
    else:
        require(all(s[k] is None for k in ("revenue_ref","contribution_id","vault_tx","application_id","source")))
    require(s["status"] in STATUSES.values())
    require((s["status"]=="SETTLED" and s["refunded_minor"]==0) or
        (s["status"]=="PARTIALLY_REFUNDED" and 0<s["refunded_minor"]<amount) or
        (s["status"]=="REFUNDED" and s["refunded_minor"]==amount))
    if s["revision"]==1:require(s["previous_digest"]==ZERO and s["correction_ref"] is None)
    else:opaque(s["correction_ref"],128)

class FinancialAuthority:
    def __init__(self,*,claims,transport,chain,issuer,clock=now):
        self.claims,self.transport,self.chain,self.issuer,self.clock=claims,transport,chain,issuer,clock
    def observe(self,*,tenant,order,consumer,retailer,seller,retailer_order,payment,amount,currency):
        try:
            binding=dict(tenant_id=uid(tenant),order_id=uid(order),consumer_id=uid(consumer),retailer_id=uid(retailer),
                seller_ref=opaque(seller),retailer_order_ref=opaque(retailer_order),payment_ref=payment,
                amount_minor=integer(amount,1),currency=currency,chain_id=self.chain.chain_id)
            require(currency in ("CAD","USD","420"));hx(payment)
            req=dict(binding,challenge=secrets.token_hex(32),operation="doobr-financial-observation-v1")
            response=self.transport.request(req)
            require(set(response)=={"signed_observation"})
            at=self.clock();token=response["signed_observation"]
            p=self.claims.verify(token,"pay-observation",at)
            require(p["iss"]==self.issuer and p.get("request")==req and p["exp"]-p["iat"]<=30 and p.get("revoked") is False)
            s=p["snapshot"];validate(s,amount);require(s["payment_ref"]==payment)
            block=self.chain.verify(s,currency,at)
            require(self.clock().timestamp()<p["exp"])
            return s,digest(s),block,token
        except Denied:raise
        except Exception as exc:raise Denied("canonical financial observation unavailable") from exc

def configured_finance(path):
    s=parse(load_small(path,65536))
    require(set(s)=={"schema","issuer","keys","endpoint","credential_file","chain"} and s["schema"]=="doobr-financial-configuration/v1")
    require(approved_url(s["endpoint"]).endswith("/verify"))
    secret=load_small(s["credential_file"],4096).decode("ascii").strip();opaque(secret,4096)
    keys=KeyInventory(**s["keys"],issuers={"pay-observation":s["issuer"]})
    cfg=dict(s["chain"]);rpc=PayRPC(HTTPSJSON(cfg.pop("rpc_endpoint")))
    return FinancialAuthority(claims=SignedClaims(keys,max_lifetime=30),transport=HTTPSJSON(s["endpoint"],authorization="Bearer "+secret,limit=32768),
        chain=ChainPay(rpc=rpc,**cfg),issuer=s["issuer"])

def bound_context(c,tenant,order):
    c.execute("""SELECT o.consumer_id,o.retailer_id,a.legal_seller_ref,p.retailer_order_ref,p.canonical_payment_ref,p.amount_minor,p.currency
      FROM doobr_private.delivery_orders o JOIN doobr_private.retailer_prepaid_evidence p USING(tenant_id,order_id)
      JOIN doobr_private.retailer_authorizations a ON a.tenant_id=p.tenant_id AND a.authorization_id=p.authorization_id
      WHERE o.tenant_id=%s AND o.order_id=%s AND a.retailer_id=o.retailer_id""",(tenant,order))
    r=c.fetchone();require(r,"no admitted payment")
    return dict(tenant=tenant,order=order,consumer=str(r[0]),retailer=str(r[1]),seller=r[2],retailer_order=r[3],payment=r[4],amount=r[5],currency=r[6])

def append_observation(c,authority,context,observation):
    s,h,block,token=observation
    tenant,order=context["tenant"],context["order"]
    c.execute("""SELECT revision,snapshot_digest,status,refunded_minor,snapshot FROM doobr_private.financial_observations
      WHERE tenant_id=%s AND order_id=%s ORDER BY revision DESC LIMIT 1""",(tenant,order))
    prior=c.fetchone()
    if prior:
        if s["revision"]==prior[0] and h==prior[1]:return False
        require(s["revision"]==prior[0]+1 and s["previous_digest"]==prior[1] and s["refunded_minor"]>=prior[3],"stale or conflicting financial correction")
        old=prior[4]
        require(all(s[k]==old[k] for k in ("payment_ref","invoice_id","receipt_hash","payer","merchant","merchant_id","metadata_hash","asset","units_per_minor","gross_minor","tip_units")),"immutable payment binding")
        if old["dev_minor"]:
            require(all(s[k]==old[k] for k in ("dev_minor","contribution_id","revenue_ref","vault_tx","source","application_id")),"prior forwarded compensation requires external reconciliation")
    else:require(s["revision"]==1 and s["status"]=="SETTLED")
    from psycopg.types.json import Jsonb
    c.execute("""INSERT INTO doobr_private.financial_observations(tenant_id,order_id,chain_id,payment_ref,invoice_id,revision,snapshot_digest,previous_digest,status,gross_minor,refunded_minor,dev_minor,revenue_ref,contribution_id,block_hash,snapshot,signed_observation)
      VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s)""",
      (tenant,order,authority.chain.chain_id,s["payment_ref"],s["invoice_id"],s["revision"],h,s["previous_digest"],s["status"],s["gross_minor"],s["refunded_minor"],s["dev_minor"],s["revenue_ref"],s["contribution_id"],block,Jsonb(s),token))
    return True

def reconcile(*,connect,tenant,order):
    """Trusted operator/worker entry; no public callback, no money movement."""
    try:
        authority=getattr(connect,"financial_authority",None);require(type(authority) is FinancialAuthority)
        with connect() as db,db.transaction(),db.cursor() as c:
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(uid(tenant),))
            c.execute("SELECT order_id FROM doobr_private.delivery_orders WHERE tenant_id=%s AND order_id=%s FOR UPDATE",(tenant,uid(order)))
            require(c.fetchone())
            ctx=bound_context(c,tenant,order)
            return append_observation(c,authority,ctx,authority.observe(**ctx))
    except Denied:raise
    except Exception as exc:raise Denied("financial reconciliation denied") from exc

def projection(c,connect,tenant,order):
    authority=getattr(connect,"financial_authority",None)
    if type(authority) is not FinancialAuthority:return "NOT_VERIFIED"
    try:
        ctx=bound_context(c,tenant,order)
        s,h,_,_=authority.observe(**ctx)
        c.execute("""SELECT snapshot_digest FROM doobr_private.financial_observations
          WHERE tenant_id=%s AND order_id=%s ORDER BY revision DESC LIMIT 1""",(tenant,order))
        r=c.fetchone()
        return s["status"] if r and r[0]==h else "NOT_VERIFIED"
    except Exception:return "NOT_VERIFIED"

def require_current_settlement(c,connect,tenant,order):
    authority=getattr(connect,"financial_authority",None)
    require(type(authority) is FinancialAuthority,"canonical financial authority unavailable")
    ctx=bound_context(c,tenant,order)
    s,h,_,_=authority.observe(**ctx)
    c.execute("""SELECT snapshot_digest,status FROM doobr_private.financial_observations
      WHERE tenant_id=%s AND order_id=%s ORDER BY revision DESC LIMIT 1""",(tenant,order))
    prior=c.fetchone()
    require(prior==(h,"SETTLED") and s["status"]=="SETTLED","current unrefunded settlement not reconciled")
    return h

def require_admission(c,connect,ctx):
    authority=getattr(connect,"financial_authority",None)
    if type(authority) is FinancialAuthority:
        obs=authority.observe(**ctx)
        require(obs[0]["status"]=="SETTLED" and obs[0]["revision"]==1)
        return authority,obs
    # Preserve explicitly isolated synthetic database fixtures; a configured
    # operational connector may never substitute the legacy prepaid boolean.
    c.execute("SELECT compliance_mode,current_database(),session_user FROM doobr_private.lifecycle_control WHERE tenant_id=%s",(ctx["tenant"],))
    row=c.fetchone()
    import re
    require(not getattr(connect,"operational_connector",False) and row and row[0]=="SYNTHETIC" and re.fullmatch(r"doobr_(?:rm[0-9]+|r02_[0-9]+)",row[1]) and re.fullmatch(r"doobr_(?:ci_[A-Za-z0-9_]+|r02[0-9]+_user|r023_admit)",row[2]))
    return None

def main():
    import argparse
    from .storage.persistence import runtime_connector
    p=argparse.ArgumentParser();p.add_argument("tenant");p.add_argument("order");a=p.parse_args()
    connect=runtime_connector(os.environ["DOOBR_DATABASE_URL"],os.environ["DOOBR_DATABASE_NAME"])
    connect.financial_authority=configured_finance(os.environ["DOOBR_FINANCIAL_CONFIGURATION"])
    print("Financial observation recorded" if reconcile(connect=connect,tenant=a.tenant,order=a.order) else "Already reconciled")

if __name__=="__main__":main()
