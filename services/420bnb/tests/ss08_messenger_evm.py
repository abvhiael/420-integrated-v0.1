"""Exercise the canonical contracts and shared owner; existing BnB regression runs on import."""
import r15_evm as t
import base64,time,uuid,secrets,sqlite3
from pathlib import Path
from eth_account import Account
from eth_account.messages import encode_defunct
from messenger_smokesignals import authorize
from messenger_service import encode,device_mac,initialize,Journal
a,b,c=(str(uuid.uuid4()) for _ in range(3))
t.accounts.update({a:t.guest,b:t.host})
class Local(t.Local):
    context_domain="420SmokeSignals/v1"
    storage_domain="smoke-signals-storage/v1"
journal=Journal(Path(t.tmp.name)/"ss-journal"); packages=Journal(t.path);initialize(journal)
allowed=True
def run(actor,peer,context,op,p):
    for i in range(2):
        expiry=int(time.time())+90;salt=secrets.token_hex(16)
        msg=encode(["SmokeSignals Messenger v1",1,"a"*64,context,actor,peer,op,sorted(p.items()),expiry,salt])
        principal=t.accounts[actor];key=t.evm.backend.account_keys[[t.admin,t.guest,t.host,t.delegate].index(principal)]
        sig=Account.sign_message(encode_defunct(primitive=msg),key.to_bytes()).signature
        keys=t.device_keys[p["device"]]
        proofs=[] if op=="revoke" else [device_mac(k,t.public_server,msg) for k in (keys[-2:] if op=="rotate" else keys[-1:])]
        proof=base64.b64encode(encode([expiry,salt,"0x"+sig.hex(),proofs])).decode()
        request=dict(operation=op,payload=p,manifest_sha256="a"*64,scope=dict(actor=actor,peer=peer,context_id=context))
        result=authorize(Journal(journal.path),packages,Local(t.config),request,proof,lambda scope,op:allowed)
        if result["status"]=="accepted":return result
        assert i==0;t.send(principal,result["transaction"])
    raise AssertionError("not finalized")
def denied(*args):
    try:run(*args)
    except (ValueError,KeyError,sqlite3.IntegrityError):return
    raise AssertionError("unauthorized")
g,h={"device":"ss-device-a"},{"device":"ss-device-b"}
run(a,a,"device","register",t.fresh(g,1));run(b,b,"device","register",t.fresh(h,1))
assert run(a,a,"device","devices",g)["devices"]
assert run(a,b,c,"request",g)["conversation_state"]=="requested"
denied(a,b,c,"accept",g)
assert run(b,a,c,"accept",h)["conversation_state"]=="active"
envelope=dict(**g,recipient_device=h["device"],sender_revision=1,recipient_revision=1,message_id="ss-message-1",iv="A"*16,ciphertext="A"*32)
receipt=run(a,b,c,"send",envelope);assert run(a,b,c,"send",envelope)==receipt
assert run(b,a,c,"inbox",h)["messages"][0]["canonical_id"]==receipt["canonical_id"]
run(b,a,c,"ack",dict(**h,message_id=envelope["message_id"],read=True))
assert run(a,b,c,"history",g)["messages"][0]["read_at"]
allowed=False;denied(a,b,c,"keys",g);allowed=True
run(b,b,"device","rotate",t.fresh(h,2));denied(a,b,c,"send",dict(envelope,message_id="ss-message-2"))
run(b,b,"device","revoke",h);denied(b,a,c,"inbox",h)
h2={"device":"ss-device-b-recovered"};run(b,b,"device","register",t.fresh(h2,1))
assert run(b,a,c,"close",h2)["conversation_state"]=="closed"
c2=str(uuid.uuid4());assert run(a,b,c2,"request",g)["conversation_state"]=="requested";assert run(b,a,c2,"close",h2)["conversation_state"]=="closed"
with journal.tx() as db:assert db.execute("SELECT count(*) FROM notice").fetchone()[0]==0
print("SS-08 canonical Messenger request, accept, reject, commitments, receipts, device rotation/revocation/recovery and source revocation passed")
