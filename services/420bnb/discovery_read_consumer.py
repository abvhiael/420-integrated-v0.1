"""Fresh authenticated Search/Location property reads with durable revision fences.

Consumer database is private to that consumer. Cached rows are never served
without a fresh authenticated BnB response; outage fails closed.
"""
import json
import secrets
import sqlite3
from pathlib import Path
from uuid import UUID
from urllib.request import Request,build_opener,HTTPRedirectHandler
from fastapi import FastAPI,HTTPException,Response
from discovery_provenance import manifest,verify_response,require

class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):
        return None

def network_fetch(url,nonce):
    with build_opener(NoRedirect()).open(Request(url,headers={"X-Discovery-Nonce":nonce,
        "Accept":"application/json","Cache-Control":"no-store"}),timeout=4) as r:
        require(r.status==200)
        body=r.read(262145)
        require(len(body)<=262144)
        return body,r.headers

def validate(data,consumer,pid):
    require(set(data)=={"version","consumer","revision","property","nonbinding",
        "transaction_enabled","onchain_verified_by_bnb"})
    require(data["version"]=="bnb-discovery-verified/v1" and data["consumer"]==consumer)
    require(data["nonbinding"] is True and data["transaction_enabled"] is False and data["onchain_verified_by_bnb"] is False)
    require(type(data["revision"]) is int and 0<data["revision"]<2**63)
    p=data["property"]
    require(p["property_id"]==pid and type(p["visible"]) is bool and type(p["property_version"]) is int and p["property_version"]>0)
    base={"property_id","visible","property_version"}
    if not p["visible"]:
        require(set(p)==base)
    else:
        require(set(p)==base|{"title","public_region","capacity","map_marker","place_id","jurisdiction_id","nonbinding","booking_enabled"})
        require(p["nonbinding"] is True and p["booking_enabled"] is False)
        for field,limit in (("title",160),("public_region",100),("place_id",128),("jurisdiction_id",100)):
            require(isinstance(p[field],str) and 0<len(p[field])<=limit)
        require(type(p["capacity"]) is int and 1<=p["capacity"]<=1000)
        marker=p["map_marker"]
        if marker is not None:
            require(set(marker)=={"latitude","longitude","precision"} and marker["precision"]=="coarse_1_degree_grid")
            for k,bound in (("latitude",90),("longitude",180)):
                v=marker[k]
                require(type(v) in (int,float) and -bound+.5<=v<=bound-.5 and (v-.5)%1==0)
    return data

def create_read_app(consumer,state_path,*,fetch=network_fetch):
    if consumer not in ("search","location") or not Path(state_path).is_absolute():
        raise ValueError("DISCOVERY_CONSUMER_CONFIG_INVALID")
    prefix=consumer.upper()+"_BNB_DISCOVERY"
    def connect():
        return sqlite3.connect(state_path,timeout=5)
    with connect() as c:
        c.execute("""CREATE TABLE IF NOT EXISTS revisions (
            consumer TEXT NOT NULL, property_id TEXT NOT NULL, revision INTEGER NOT NULL,
            payload TEXT NOT NULL, PRIMARY KEY(consumer,property_id))""")
    app=FastAPI(title="420"+consumer.title()+" accommodation projection")
    @app.get("/v1/discovery/properties/{property_id}")
    def read(property_id:UUID,response:Response):
        response.headers["Cache-Control"]="no-store"
        pid=str(property_id)
        try:
            m,_=manifest(prefix)
            nonce=secrets.token_hex(32)
            body,headers=fetch(m["origin"].rstrip("/")+"/v1/bnb/discovery/verified/"+consumer+"/"+pid,nonce)
            data=validate(verify_response(body,headers,nonce,consumer+":"+pid,prefix=prefix),consumer,pid)
            encoded=json.dumps(data["property"],sort_keys=True,separators=(",",":"))
            with connect() as c:
                c.execute("BEGIN IMMEDIATE")
                old=c.execute("SELECT revision,payload FROM revisions WHERE consumer=? AND property_id=?",(consumer,pid)).fetchone()
                if old and (data["revision"]<old[0] or (data["revision"]==old[0] and encoded!=old[1])):
                    raise HTTPException(409,"DISCOVERY_REVISION_REGRESSION")
                c.execute("""INSERT INTO revisions VALUES(?,?,?,?) ON CONFLICT(consumer,property_id)
                    DO UPDATE SET revision=excluded.revision,payload=excluded.payload""",
                    (consumer,pid,data["revision"],encoded))
            return data
        except HTTPException:
            raise
        except Exception:
            raise HTTPException(503,"DISCOVERY_UNAVAILABLE") from None
    return app
