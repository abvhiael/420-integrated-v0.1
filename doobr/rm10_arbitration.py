"""RM10 read-only consumer of canonical Arbitration CaseRegistry and RulingRegistry."""
import hashlib
from .auth import Denied,Permission,authorize
from .signed_authority import require,uid
from .canonical_identity_clients import hexdata,hashcode,abi,words,word_int
from .rm10_authority import now,valid_hex

class ArbitrationChain:
    def __init__(self,rpc,*,chain_id,case_registry,case_code_hash,ruling_registry,ruling_code_hash,domain_id,origin_component_id,max_age=120):
        require(type(chain_id) is int and chain_id>0 and type(max_age) is int and 1<=max_age<=300)
        self.rpc,self.chain,self.max_age=rpc,chain_id,max_age
        self.case=valid_hex(case_registry,20);self.ruling=valid_hex(ruling_registry,20)
        require(self.case!=self.ruling)
        self.case_hash=valid_hex(case_code_hash,32);self.ruling_hash=valid_hex(ruling_code_hash,32)
        self.domain=valid_hex(domain_id,32);self.component=valid_hex(origin_component_id,32)
    def read(self,case_ref,origin):
        def read(address,signature,args,count,tag):
            return words(self.rpc.call("eth_call",[{"to":address,"data":abi(signature,*args)},tag]),count)
        def hx(v):return "0x"+v.hex()
        def address(v):
            require(v[:12]==bytes(12));return valid_hex(hx(v[12:]),20)
        require(int(self.rpc.call("eth_chainId",[]),16)==self.chain)
        b=self.rpc.call("eth_getBlockByNumber",["finalized",False])
        bh=valid_hex(b["hash"],32);height=int(b["number"],16);stamp=int(b["timestamp"],16)
        require(0<height<2**63 and 0<=now().timestamp()-stamp<=self.max_age)
        tag={"blockHash":bh,"requireCanonical":True}
        for addr,code in ((self.case,self.case_hash),(self.ruling,self.ruling_hash)):
            require(hashcode(hexdata(self.rpc.call("eth_getCode",[addr,tag])))==code)
        require(address(read(self.case,"rulingRegistry()",[],1,tag)[0])==self.ruling)
        require(address(read(self.ruling,"cases()",[],1,tag)[0])==self.case)
        args=[hexdata(valid_hex(case_ref,32),32)]
        w=read(self.case,"getCase(bytes32)",args,18,tag)
        round_,state=word_int(w[15]),word_int(w[16])
        require(word_int(w[17])==1 and state in (1,2,3) and 0<=round_<=word_int(w[14])<=255)
        require(hx(w[2])==self.domain and hx(w[3])==self.component and hx(w[4])==origin)
        immutable=dict(chain_id=self.chain,case_ref=case_ref,case_registry=self.case,ruling_registry=self.ruling,
                       domain_id=self.domain,origin_component_id=self.component,origin_object_id=origin,
                       claimant_wallet=address(w[0]),respondent_wallet=address(w[1]),
                       claim_hash=valid_hex(hx(w[5]),32),requested_remedy_hash=valid_hex(hx(w[6]),32))
        require(immutable["claimant_wallet"]!=immutable["respondent_wallet"])
        result=dict(state={1:"OPEN",2:"RULED",3:"FINALIZED"}[state],round=round_,outcome_code=None,ruling_hash=None,remedy_commitment=None)
        if state in (2,3):
            v=read(self.ruling,"getRuling(bytes32,uint8)",args+[round_.to_bytes(32,"big")],7,tag)
            require(word_int(v[6])==1 and 0<word_int(v[0])<2**32 and v[4]==w[7 if round_==0 else 8]
                    and 0<word_int(v[5])<=stamp)
            if state==3:
                require(0<word_int(w[13])<=stamp)
                result.update(outcome_code=word_int(v[0]),ruling_hash=valid_hex(hx(v[1]),32),remedy_commitment=valid_hex(hx(v[2]),32))
        return immutable,result,height,bh

def observe(*,connect,tenant,case,order,case_ref,token,issuer,store,evidence,chain):
    tenant,case,order=map(uid,(tenant,case,order));valid_hex(case_ref,32)
    def session():
        return authorize(issuer=issuer,store=store,signed_token=token,tenant_id=tenant,
                         permission=Permission("OPERATOR","READ_INCIDENT","incident:"+case),now=now())
    actor=session().actor_id
    try:
        with connect() as db,db.transaction(),db.cursor() as c:
            c.execute("SET TRANSACTION ISOLATION LEVEL SERIALIZABLE")
            c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(tenant,))
            c.execute("SELECT purpose FROM doobr_private.console_cases WHERE tenant_id=%s AND case_id=%s FOR UPDATE",(tenant,case))
            require(c.fetchone() is not None)
            c.execute("SELECT consumer_id,retailer_id FROM doobr_private.delivery_orders WHERE tenant_id=%s AND order_id=%s",(tenant,order))
            parties=c.fetchone();require(parties and parties[0]!=parties[1])
            consumer,retailer=map(str,parties)
            origin="0x"+hashlib.sha256(("doobr.dispute.v1:"+tenant+":"+order).encode("ascii")).hexdigest()
            binding,observation,height,bh=chain.read(case_ref,origin)
            request=dict(tenant_id=tenant,local_case_id=case,order_id=order,consumer_id=consumer,retailer_id=retailer,
                         chain_binding=binding,observation=observation,block_height=height,block_hash=bh)
            result,proof=evidence.get("arbitration-binding",request)
            require(set(result)=={"claimant_id","respondent_id","registry_verified","identity_binding_verified","canonical_checkpoint_verified"}
                    and {result["claimant_id"],result["respondent_id"]}=={consumer,retailer}
                    and all(result[k] is True for k in ("registry_verified","identity_binding_verified","canonical_checkpoint_verified")))
            require(session().actor_id==actor)
            binding=dict(binding,claimant_id=result["claimant_id"],respondent_id=result["respondent_id"])
            from psycopg.types.json import Jsonb
            c.execute("SELECT order_id,chain_id,case_ref,binding FROM doobr_private.arbitration_links WHERE tenant_id=%s AND local_case_id=%s",(tenant,case))
            old=c.fetchone()
            if old:
                require((str(old[0]),*old[1:])==(order,chain.chain,case_ref,binding),"immutable case linkage conflict")
            else:
                c.execute("""INSERT INTO doobr_private.arbitration_links(tenant_id,local_case_id,order_id,chain_id,case_ref,binding,created_at)
                             VALUES(%s,%s,%s,%s,%s,%s,%s)""",(tenant,case,order,chain.chain,case_ref,Jsonb(binding),now()))
            c.execute("""SELECT block_height,block_hash,observation FROM doobr_private.arbitration_observations
                         WHERE tenant_id=%s AND local_case_id=%s ORDER BY block_height DESC LIMIT 1""",(tenant,case))
            old=c.fetchone()
            if old:
                require(height>=old[0] and (height!=old[0] or (bh,observation)==(old[1],old[2])),"stale or conflicting checkpoint")
                prev=old[2]
                require(observation["round"]>=prev["round"] and (prev["state"]!="FINALIZED" or observation==prev)
                        and not (prev["state"]=="RULED" and observation["state"]=="OPEN" and observation["round"]==prev["round"]))
                if height==old[0]:return dict(observation,financial_authority=False,replayed=True)
            c.execute("""INSERT INTO doobr_private.arbitration_observations
                (tenant_id,local_case_id,block_height,block_hash,observation,issuer,proof_id,proof_digest,observed_at)
                VALUES(%s,%s,%s,%s,%s,%s,%s,%s,%s)""",(tenant,case,height,bh,Jsonb(observation),*proof,now()))
            return dict(observation,financial_authority=False,replayed=False)
    except Denied:raise
    except Exception as exc:raise Denied("canonical Arbitration observation unavailable") from exc
