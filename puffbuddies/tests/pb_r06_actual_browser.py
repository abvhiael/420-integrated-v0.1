"""Actual owner TLS plus executable backend auth journey; synthetic chain/issuer only."""
import http.client
import json
import os
import ssl
import tempfile
import threading
from pathlib import Path
from http.cookies import SimpleCookie
from http.server import ThreadingHTTPServer
from puffbuddies.runtime import Runtime,RuntimeConfig,make_runtime_server
from puffbuddies.integrations.configuration import compose
from puffbuddies.tests.test_pb_r03_provider_composition import Fixture,Handler,NOW
from puffbuddies.tests.test_pb_r04_runtime import free_port
from puffbuddies.api.browser_auth import SESSION,CHALLENGE,BASE
from puffbuddies.tests.test_pb_r05_postgres import DatabaseFixture

def step(kind,**data):
    print(json.dumps(dict(kind=kind,**data)),flush=True)
    return json.loads(input())

class Client:
    def __init__(self,host,port):
        self.host,self.port=host,port
        self.jar={}
    def req(self,path,method="GET",body=None,extra=None,status=200):
        headers={"Host":self.host,"X-PuffBuddies-Client":"web-v1",
                 "Sec-Fetch-Site":"same-origin","Accept":"application/json"}
        if self.jar:headers["Cookie"]="; ".join(k+"="+v for k,v in self.jar.items())
        if method!="GET":
            import secrets
            headers.update({"Origin":"https://"+self.host,"Content-Type":"application/json","Idempotency-Key":secrets.token_hex(20)})
        headers.update(extra or {})
        con=http.client.HTTPSConnection("127.0.0.1",self.port,context=ssl.create_default_context(cafile=os.environ["PB_R04_TEST_CERT"]),timeout=15)
        try:
            con.request(method,BASE+path,body=json.dumps(body).encode() if body is not None else None,headers=headers)
            res=con.getresponse();data=json.loads(res.read())
            assert res.status==status,(path,res.status,status,data)
            for k,v in res.getheaders():
                if k.lower()=="set-cookie":
                    c=SimpleCookie();c.load(v)
                    for name,m in c.items():
                        assert m["httponly"] and m["secure"] and m["samesite"]=="Strict" and m["path"]=="/" and not m["domain"]
                        if m["max-age"]=="0":self.jar.pop(name,None)
                        else:self.jar[name]=m.value
            assert "token" not in data
            return data
        finally:con.close()
    def challenge(self,address):
        d=self.req("/auth/challenge","POST",{"address":address,"kind":"eoa","chainId":420})
        assert CHALLENGE in self.jar
        return step("sign",message=d["message"])["signature"]
    def login(self,address):
        sig=self.challenge(address)
        d=self.req("/auth/complete","POST",{"signature":sig})
        assert SESSION in self.jar and CHALLENGE not in self.jar
        return d

class NativeClient:
    def __init__(self,host,port):
        self.host,self.port=host,port
        self.token=None
    def req(self,path,method="GET",body=None,extra=None,status=200,authorize=True):
        import secrets
        headers={"Host":self.host,"X-PuffBuddies-Client":os.environ.get("PB_NATIVE_CLIENT","android-v1"),"Accept":"application/json"}
        if authorize and self.token:headers["Authorization"]="Bearer "+self.token
        if method!="GET":headers.update({"Content-Type":"application/json","Idempotency-Key":secrets.token_hex(20)})
        headers.update(extra or {})
        con=http.client.HTTPSConnection("127.0.0.1",self.port,context=ssl.create_default_context(cafile=os.environ["PB_R04_TEST_CERT"]),timeout=15)
        try:
            con.request(method,BASE+path,body=json.dumps(body).encode() if body is not None else None,headers=headers)
            res=con.getresponse();data=json.loads(res.read())
            expected=(status,) if isinstance(status,int) else status
            assert res.status in expected,(path,res.status,expected,data if "token" not in data else {"token":"redacted"})
            assert not any(k.lower()=="set-cookie" for k,v in res.getheaders())
            assert "no-store" in res.getheader("Cache-Control","")
            if path!="/native-auth/complete" or res.status!=200:assert "token" not in data
            return data
        finally:con.close()
    def challenge(self,address):
        d=self.req("/native-auth/challenge","POST",{"address":address,"kind":"eoa","chainId":420},authorize=False)
        assert d["challengeId"] in d["message"]
        return d,step("sign",message=d["message"])["signature"]
    def login(self,address):
        d,sig=self.challenge(address)
        grant=self.req("/native-auth/complete","POST",{"challengeId":d["challengeId"],"signature":sig},authorize=False)
        self.token=grant["token"]
        assert len(self.token)==64 and grant["expiresAt"]>NOW
        return grant

def native_journey(host,port,address):
    a,b=NativeClient(host,port),NativeClient(host,port)
    assert a.req("/native-auth/config")["adultFloor"]==18
    a.req("/session",status=401)
    for headers in ({"Origin":"https://"+host},{"Cookie":SESSION+"="+"a"*64},
                    {"Sec-Fetch-Site":"same-origin"},{"X-PuffBuddies-Client":"web-v1"}):
        a.req("/native-auth/config",extra=headers,status=403)
    a.req("/native-auth/config",extra={"Authorization":"Bearer "+"a"*64},status=403)
    a.req("/native-auth/challenge","POST",{"address":address,"kind":"eoa","chainId":421},status=403)
    a.req("/native-auth/challenge","POST",{"address":address,"kind":"eoa","chainId":420,"extra":"denied"},status=403)
    d,sig=a.challenge(address)
    a.req("/native-auth/complete","POST",{"challengeId":d["challengeId"],"signature":sig},extra={"Origin":"https://"+host},status=403)
    grant=a.req("/native-auth/complete","POST",{"challengeId":d["challengeId"],"signature":sig})
    a.token=grant["token"]
    first=grant["profileId"]
    assert a.req("/session")["profileId"]==first
    a.req("/native-auth/complete","POST",{"challengeId":d["challengeId"],"signature":sig},authorize=False,status=(403,503))
    assert a.req("/eligibility")["state"]=="UNKNOWN"
    payload={"profile":{"displayName":"Native fixture","intent":"BOTH","about":"Private test"}}
    a.req("/profile","PUT",payload,status=403)
    step("issue",profile=first,decision="ELIGIBLE",revision=1,revoked=False)
    assert a.req("/eligibility")["state"]=="ELIGIBLE"
    a.req("/profile","PUT",payload)
    assert a.req("/profile")["profile"]["displayName"]=="Native fixture"
    assert b.login(address)["profileId"]==first
    web=Client(host,port);assert web.login(address)["profileId"]==first
    a.req("/native-auth/sign-out","POST",{})
    a.req("/session",status=401)
    assert b.req("/session")["profileId"]==first
    assert web.req("/session")["profileId"]==first
    assert a.login(address)["profileId"]==first
    a.req("/native-auth/sign-out-all","POST",{})
    a.req("/session",status=401);b.req("/session",status=401);web.req("/session",status=401)
    assert a.login(address)["profileId"]==first
    assert a.req("/profile")["profile"]["displayName"]=="Native fixture"
    a.req("/native-auth/sign-out","POST",{})
    a.req("/session",status=401)
    print(json.dumps({"kind":"done"}),flush=True)

def main():
    origin=os.environ["PB_R06_OWNER_ORIGIN"]
    address=os.environ["PB_R06_ADDRESS"].lower()
    bindings={n:{"origin":origin,"path":"/private/"+n} for n in ("420Wallet","420Identity","420Notifications")}
    creds={n:os.environ["PB_R06_"+n.removeprefix("420").upper()+"_READ"] for n in bindings}
    rpc=ThreadingHTTPServer(("127.0.0.1",0),Handler);rpc.fixture=Fixture()
    t=threading.Thread(target=rpc.serve_forever,kwargs={"poll_interval":.01},daemon=True);t.start()
    database=DatabaseFixture()
    try:
        database.store(initialize=True).close()
        providers=compose(rpc.fixture.config("http://127.0.0.1:"+str(rpc.server_port)),private_bindings=bindings,private_credentials=creds,
            verifier_version="420identity-pb-v1",proof_scheme="ed25519-minimum-disclosure-v1",clock=lambda:NOW,allow_test_loopback=True)
        with tempfile.TemporaryDirectory() as d:
            state=Path(d)/"state";state.mkdir(mode=0o700)
            port=free_port();host="127.0.0.1:"+str(port)
            cfg=RuntimeConfig("127.0.0.1",port,frozenset({host}),str(state),os.environ["PB_R04_TEST_CERT"],
                os.environ["PB_R04_TEST_KEY"],str(Path(d)/"unused"),bindings,creds,"policy","premium-v1",(),
                database_url=database.dsn,database_fence_dir=str(database.fence),local_postgres_qualification=True,wallet_control_key=os.environ["PB_R06_WALLET_CONTROL"])
            runtime=Runtime(cfg,providers=providers,clock=lambda:NOW)
            server=make_runtime_server(runtime);thread=threading.Thread(target=server.serve_forever,kwargs={"poll_interval":.01},daemon=True);thread.start()
            try:
                if os.environ.get("PB_R15_NATIVE_ONLY")=="1":
                    native_journey(host,port,address)
                    return
                a,b=Client(host,port),Client(host,port)
                assert a.req("/auth/config")["adultFloor"]==18
                a.req("/session",status=401)
                a.req("/auth/challenge","POST",{"address":address,"kind":"eoa","chainId":420},extra={"Origin":"https://other.invalid"},status=403)
                a.req("/auth/challenge","POST",{"address":address,"kind":"eoa","chainId":421},status=403)
                sig=a.challenge(address);saved=a.jar[CHALLENGE]
                a.req("/auth/complete","POST",{"signature":sig})
                first=a.req("/session")["profileId"]
                old=a.jar[SESSION]
                replay=Client(host,port);replay.jar[CHALLENGE]=saved
                replay.req("/auth/complete","POST",{"signature":sig},status=503)
                assert a.req("/eligibility")["state"]=="UNKNOWN"
                payload={"profile":{"displayName":"Fixture","intent":"BOTH","about":"Private test"}}
                a.req("/profile","PUT",payload,status=403)
                step("issue",profile=first,decision="INELIGIBLE",revision=1,revoked=False)
                assert a.req("/eligibility")["state"]=="INELIGIBLE"
                assert a.req("/session")["state"]=="ELIGIBILITY_FAILED"
                a.req("/profile","PUT",payload,status=403)
                step("issue",profile=first,decision="ELIGIBLE",revision=2,revoked=False)
                assert a.req("/eligibility")["state"]=="ELIGIBLE"
                assert a.req("/session")["state"]=="PROFILE_INCOMPLETE"
                a.req("/profile","PUT",payload)
                assert a.req("/profile")["profile"]["displayName"]=="Fixture"
                runtime.gateway.policy="incompatible-policy"
                a.req("/profile","PUT",payload,status=503)
                runtime.gateway.policy="policy"
                assert b.login(address)["profileId"]==first
                assert a.login(address)["profileId"]==first
                stale=Client(host,port);stale.jar[SESSION]=old
                stale.req("/session",status=401)
                assert b.req("/session")["profileId"]==first
                a.req("/auth/sign-out","POST",{})
                a.req("/session",status=401)
                assert b.req("/session")["profileId"]==first
                assert a.login(address)["profileId"]==first
                b.req("/auth/sign-out-all","POST",{})
                a.req("/session",status=401)
                b.req("/session",status=401)
                assert a.login(address)["profileId"]==first
                assert a.req("/profile")["profile"]["displayName"]=="Fixture"
                a.req("/profile","PUT",payload,extra={"Origin":"https://other.invalid"},status=403)
                a.req("/session",extra={"Authorization":"Bearer duplicate"},status=403)
                step("issue",profile=first,decision="ELIGIBLE",revision=3,revoked=True)
                assert a.req("/eligibility")["state"]=="REVOKED"
                a.req("/profile","PUT",payload,status=403)
                a.req("/auth/sign-out","POST",{})
                print(json.dumps({"kind":"done"}),flush=True)
            finally:server.shutdown();server.server_close();thread.join();runtime.close()
    finally:rpc.shutdown();rpc.server_close();t.join();database.close()

if __name__=="__main__":main()
