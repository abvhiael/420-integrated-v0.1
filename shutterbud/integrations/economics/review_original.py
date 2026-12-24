"""SB-10 noncustodial review-operator transaction planner.

Uses a live app-owned source snapshot and read-only 420ID association, not a
client-supplied author/account. Independent rights and originality adjudication
is mandatory. Never signs, sends, logs raw private evidence or claims a reward.
"""
import argparse, base64, hashlib, hmac, json, os, re, stat, time, unicodedata
from pathlib import Path
from urllib.parse import urlparse
from urllib.request import Request, build_opener, ProxyHandler, HTTPRedirectHandler

APP="0xf853af19b836ea756f48746e8dd6478f9cacfef8962e6e3f975320097cee1791"
TYPES={
    "PHOTO":"0xcb195860f35c5db7f09620793288eafb2ff0bd6b81f8f65bd99841a5abdd3a68",
    "CAROUSEL":"0x73645cdb5f80c3c69c3e16fcbc536853fe176eabf9abb2b560c2108a87845cc5",
    "REEL":"0xf297088d72a0bd46a1d32388bc42e7a63881978727b77c58dd8c95e78cc3d00f"}
HASH=re.compile(r"0x[0-9a-f]{64}")
ADDRESS=re.compile(r"0x[0-9a-f]{40}")
SHA=re.compile(r"[0-9a-f]{64}")
class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self,*args,**kw): return None
def require(ok):
    if not ok: raise ValueError("review authorization or evidence rejected")
def unique(pairs):
    out={}
    for k,v in pairs:
        require(k not in out);out[k]=v
    return out
def private_json(path):
    p=Path(path);s=p.lstat()
    require(stat.S_ISREG(s.st_mode) and not s.st_mode&0o077 and s.st_size<=65536)
    return json.loads(p.read_bytes(),object_pairs_hook=unique)
def jsonbytes(value):return json.dumps(value,separators=(",",":"),ensure_ascii=False).encode()
def secret(s):
    b=base64.b64decode(s,validate=True);require(len(b)==32);return b
def normalize(text):
    require(isinstance(text,str))
    return " ".join(unicodedata.normalize("NFC",text).split())
def opaque(key,domain,value):
    return "0x"+hmac.new(key,domain.encode()+b"\0"+value,hashlib.sha256).hexdigest()
def fingerprints(key,parts,article,media):
    """Common domain for SS/BG/Town; historical imports must use same version.
    Independent provenance review remains required for semantic/cropped copies."""
    texts=[normalize(t) for t in parts+([article] if article else [])]
    texts=[t for t in texts if t]
    require(all(SHA.fullmatch(x) for x in media))
    values=[opaque(key,"420/ORIGINAL_WORK/UNIQUENESS/V1/text",t.encode()) for t in texts]
    if texts: values.append(opaque(key,"420/ORIGINAL_WORK/UNIQUENESS/V1/text"," ".join(texts).encode()))
    values.extend(opaque(key,"420/ORIGINAL_WORK/UNIQUENESS/V1/media-sha256",bytes.fromhex(x)) for x in media)
    out=sorted(set(values));require(0<len(out)<=32);return out
def endpoint(s,path=None):
    u=urlparse(s);require(u.scheme=="https" and u.hostname and not u.username and not u.password and not u.query and not u.fragment and (path is None or u.path==path));return s
def post(url,value,credential=None):
    headers={"Content-Type":"application/json"}
    if credential:headers["Authorization"]="Bearer "+credential
    with build_opener(ProxyHandler({}),NoRedirect()).open(Request(url,jsonbytes(value),headers),timeout=8) as resp:
        raw=resp.read(262145);require(len(raw)<=262144)
        return json.loads(raw,object_pairs_hook=unique)
def rpc(cfg,method,*params):
    out=post(endpoint(cfg["RPC"]),{"jsonrpc":"2.0","id":1,"method":method,"params":params})
    require(out.get("jsonrpc")=="2.0" and out.get("id")==1 and "error" not in out and out.get("result") is not None)
    return out["result"]
def keccak(data):
    from Crypto.Hash import keccak as k
    return k.new(digest_bits=256,data=data).hexdigest()
def word(v):
    if type(v) is int:
        require(0<=v<2**256);return f"{v:064x}"
    require(isinstance(v,str) and (HASH.fullmatch(v) or ADDRESS.fullmatch(v)))
    return v[2:].zfill(64)
def call(cfg,to,signature,*args,at="latest"):
    raw=rpc(cfg,"eth_call",{"to":to,"data":"0x"+keccak(signature.encode())[:8]+"".join(map(word,args))},at)
    require(re.fullmatch(r"0x(?:[0-9a-f]{64})+",raw))
    return ["0x"+raw[i:i+64] for i in range(2,len(raw),64)]
def addr(w):return "0x"+w[-40:]
def verify_chain(cfg):
    require(rpc(cfg,"eth_chainId")==cfg["ChainID"])
    require(rpc(cfg,"eth_getBlockByNumber","0x0",False)["hash"]==cfg["GenesisHash"])
    latest=rpc(cfg,"eth_getBlockByNumber","latest",False)
    require(HASH.fullmatch(latest["hash"]))
    pin={"blockHash":latest["hash"],"requireCanonical":True}
    for address,digest in cfg["CodeSHA256"].items():
        require(ADDRESS.fullmatch(address) and SHA.fullmatch(digest))
        raw=rpc(cfg,"eth_getCode",address,pin);require(hashlib.sha256(bytes.fromhex(raw[2:])).hexdigest()==digest)
    require(set(cfg["CodeSHA256"])=={cfg[x] for x in ("Registry","Campaigns","Pool","Distributor","Admission","Adapter","Verifier","Authorization","Capabilities")})
    require(addr(call(cfg,cfg["Registry"],"originalWork()",at=pin)[0])==cfg["Admission"])
    for target,signature,want in (("Adapter","verifier()","Verifier"),("Verifier","admission()","Admission"),("Pool","distributor()","Distributor"),("Distributor","contributions()","Registry"),("Distributor","campaigns()","Campaigns"),("Distributor","pool()","Pool"),("Admission","registry()","Registry"),("Admission","distributor()","Distributor"),("Registry","authorization()","Authorization"),("Pool","authorization()","Authorization"),("Distributor","authorization()","Authorization"),("Admission","authorization()","Authorization"),("Authorization","capabilityRegistry()","Capabilities")):
        require(addr(call(cfg,cfg[target],signature,at=pin)[0])==cfg[want])
    require(addr(call(cfg,cfg["Admission"],"publisherForApp(bytes32)",APP,at=pin)[0])==cfg["Adapter"])
    require(call(cfg,cfg["Admission"],"historyManifest()",at=pin)==[cfg["HistoryManifest"]])
    require(int(call(cfg,cfg["Admission"],"ready()",at=pin)[0],16)==1)
    require(int(call(cfg,cfg["Admission"],"shutterBudConfigured()",at=pin)[0],16)==1)
    require(call(cfg,cfg["Admission"],"migrationCommitment()",at=pin)==[cfg["HistoryManifest"]])
    require(int(call(cfg,cfg["Admission"],"paused()",at=pin)[0],16)==0)
    return int(latest["timestamp"],16),pin
def identity(subject,chain,dsn):
    import psycopg
    from psycopg.conninfo import conninfo_to_dict
    require(conninfo_to_dict(dsn).get("sslmode")=="verify-full")
    with psycopg.connect(dsn,connect_timeout=5) as conn:
        conn.read_only=True
        with conn.cursor() as cur:
            cur.execute("""SELECT a.id::text,extract(epoch FROM a.created_at)::bigint,w.wallet_address,w.kind
                FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id
                JOIN account420.wallet_links w ON w.account_id=a.id
                WHERE s.app_id='shutterbud' AND s.subject_id=%s AND a.status='active'
                AND w.unlinked_at IS NULL AND w.chain_id=%s""",(subject,chain))
            rows=cur.fetchall()
    require(len(rows)==1);account,created,wallet,kind=rows[0]
    require(kind in ("eoa","contract") and ADDRESS.fullmatch(wallet) and int(wallet,16)>0)
    return account,created,wallet
def reviewed_fields(snapshot,decision,key,account,created,wallet,campaign,adapter,now):
    require(set(decision)=={"source","evidence","originalityReviewed","rightsVerified","moderationClear","substantive","provenanceComplete","reviewReference","historicalCoverageComplete"})
    require(decision["source"]==snapshot["source"] and decision["evidence"]==snapshot["evidence"])
    require(all(decision[x] is True for x in ("originalityReviewed","rightsVerified","moderationClear","substantive","provenanceComplete","historicalCoverageComplete")))
    require(isinstance(decision["reviewReference"],str) and 1<=len(decision["reviewReference"])<=128)
    require(snapshot["kind"] in TYPES and HASH.fullmatch(snapshot["source"]) and HASH.fullmatch(snapshot["evidence"]) and HASH.fullmatch(campaign))
    require(86400<=now-snapshot["publishedAt"]<=604800 and now-created>=604800)
    media=snapshot["originalMediaSHA256"];kind=snapshot["kind"]
    require(isinstance(media,list) and len(media)==len(set(media)) and all(SHA.fullmatch(x) for x in media))
    require((kind=="PHOTO" and snapshot["rootKind"]=="post" and len(media)==1) or
        (kind=="CAROUSEL" and snapshot["rootKind"]=="post" and 2<=len(media)<=10) or
        (kind=="REEL" and snapshot["rootKind"]=="visual" and len(media)==1))
    require(len(snapshot["normalizedMediaSHA256"])==len(media) and all(SHA.fullmatch(x) for x in snapshot["normalizedMediaSHA256"]))
    require(len(snapshot["canonicalCommitments"])==len(media) and all(isinstance(x,str) and x for x in snapshot["canonicalCommitments"]))
    keys=fingerprints(key,snapshot["parts"],snapshot["article"],media)
    # One common root marker in addition to every exact primary component;
    # component overlap with legacy apps is still independently rejected.
    root=opaque(key,"420/ORIGINAL_WORK/UNIQUENESS/V1/root",b"".join(bytes.fromhex(x[2:]) for x in keys))
    keys=sorted(set(keys+[root]));require(2<=len(keys)<=32)
    values=[APP,TYPES[snapshot["kind"]],snapshot["source"],opaque(key,"420/ORIGINAL_WORK/SUBJECT/V1",account.encode()),adapter,wallet,snapshot["evidence"],campaign,snapshot["publishedAt"],created]
    return values,keys
def plan(cfg,decision,campaign,operation,source_url,dsn):
    now,pin=verify_chain(cfg);key=secret(cfg["FingerprintKey"])
    source=decision["source"];require(HASH.fullmatch(source))
    snapshot=post(endpoint(source_url,"/api/v1/internal/reward-source"),{"source":source},cfg["SourceCredential"])
    account,created,wallet=identity(snapshot["subject"],int(cfg["ChainID"],16),dsn)
    values,keys=reviewed_fields(snapshot,decision,key,account,created,wallet,campaign,cfg["Adapter"],now)
    consent=call(cfg,cfg["Admission"],"consent(bytes32,address)",APP,wallet,at=pin)
    require(len(consent)==2 and int(consent[0],16)==1)
    approved=call(cfg,cfg["Admission"],"approvedCampaign(bytes32)",campaign,at=pin)
    require(len(approved)==4 and approved[1]==values[1] and approved[2]==APP and int(approved[3],16)==1)
    campaign_state=call(cfg,cfg["Campaigns"],"campaign(bytes32)",campaign,at=pin)
    require(len(campaign_state)==12 and campaign_state[1]==APP and campaign_state[2]==values[1] and int(campaign_state[10],16)==1 and int(campaign_state[11],16)==1)
    require(int(campaign_state[8],16)<=snapshot["publishedAt"] and int(campaign_state[8],16)<=now<int(campaign_state[9],16))
    if operation=="review":
        # Static tuple (11 words) followed by one dynamic bytes32 array.
        sig="recordReview((bytes32,bytes32,bytes32,bytes32,address,address,bytes32,bytes32,uint64,uint64,uint64),bytes32[])"
        data="0x"+keccak(sig.encode())[:8]+"".join(map(word,values+[now+90,12*32,len(keys)]+keys))
        target=cfg["Admission"]
    else:
        # A fresh source and wallet read is mandatory after review inclusion.
        v=call(cfg,cfg["Admission"],"review(bytes32,bytes32)",APP,source,at=pin)
        require(len(v)==11 and v[:10]==["0x"+word(x) for x in values] and now<int(v[10],16)<=now+120)
        data="0x"+keccak(b"submit(bytes32)")[:8]+word(source);target=cfg["Adapter"]
    require(rpc(cfg,"eth_getBlockByNumber",rpc(cfg,"eth_getBlockByHash",pin["blockHash"],False)["number"],False)["hash"]==pin["blockHash"])
    # Output only the reviewed unsigned transaction; do not log its calldata.
    return {"chainId":cfg["ChainID"],"to":target,"data":data,"value":"0x0","source":source,"operation":operation,"requiresReviewerWallet":True}
def main():
    parser=argparse.ArgumentParser();parser.add_argument("operation",choices=["review","submit"]);parser.add_argument("config");parser.add_argument("decision");parser.add_argument("campaign")
    args=parser.parse_args();cfg=private_json(args.config);decision=private_json(args.decision)
    result=plan(cfg,decision,args.campaign,args.operation,cfg["SourceURL"],os.environ["SB_REWARD_IDENTITY_READONLY_DSN"])
    print(json.dumps(result,separators=(",",":")))
if __name__=="__main__":main()
