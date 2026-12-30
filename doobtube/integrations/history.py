"""Consume only authenticated Media-owner history backed by the canonical Indexer.

The existing signed Registry descriptor pins the Media endpoint. A separate
read-only service credential is never passed through the browser relay.
"""
import re
from datetime import datetime,timezone
from urllib.parse import urlencode
from doobtube.api.projection import Block
from doobtube.api.types import ProjectionEvent,rfc3339
from .transport import NativeError

HASH=re.compile(r"0x[0-9a-f]{64}\Z")
ASSET=re.compile(r"[A-Za-z0-9._:-]{1,160}\Z")
def fail():raise NativeError("MEDIA_HISTORY_INVALID",502)
def integer(n):return type(n) is int and 0<=n<2**63
def hash_ok(h):return isinstance(h,str) and bool(HASH.fullmatch(h))
class MediaHistory:
    def __init__(self,client,token):
        if not isinstance(token,str) or not re.fullmatch(r"[A-Za-z0-9_-]{43}",token):raise ValueError("independent Media projection credential required")
        self.client,self.token=client,token
    def checkpoint(self):
        c=self.client._call("GET","/v1/projection/checkpoint",session=self.token)
        if set(c)!={"chain_id","network","height","hash","safe_height","finalized_height","finalized_hash"} or c["chain_id"]!=self.client.chain_id or c["network"]!=self.client.network or not all(integer(c[k]) for k in ("height","safe_height","finalized_height")) or not 0<=c["finalized_height"]<=c["safe_height"]<=c["height"] or not hash_ok(c["hash"]) or not hash_ok(c["finalized_hash"]):fail()
        return c
    def blocks(self,cp,start,limit=32):
        if not integer(start) or not 1<=limit<=32 or start>cp["height"]:fail()
        d=self.client._call("GET","/v1/projection/blocks?"+urlencode({"start":start,"limit":limit,"snapshot_height":cp["height"],"snapshot_hash":cp["hash"]}),session=self.token)
        if set(d)!={"snapshot_height","snapshot_hash","blocks"} or d["snapshot_height"]!=cp["height"] or d["snapshot_hash"]!=cp["hash"] or not isinstance(d["blocks"],list) or len(d["blocks"])!=min(limit,cp["height"]-start+1):fail()
        out=[]
        for n,b in enumerate(d["blocks"],start):
            if not isinstance(b,dict) or set(b)!={"height","hash","parent_hash","timestamp","events"} or b["height"]!=n or not hash_ok(b["hash"]) or not (hash_ok(b["parent_hash"]) or n==0 and b["parent_hash"]=="") or not integer(b["timestamp"]) or not isinstance(b["events"],list) or len(b["events"])>2000:fail()
            if out and b["parent_hash"]!=out[-1].block_hash:fail()
            if n==cp["height"] and b["hash"]!=cp["hash"] or n==cp["finalized_height"] and b["hash"]!=cp["finalized_hash"]:fail()
            try:stamp=datetime.fromtimestamp(b["timestamp"],timezone.utc)
            except (OverflowError,ValueError,OSError):fail()
            final=min(n,cp["finalized_height"])
            events=[];prev=-1
            for e in b["events"]:
                if not isinstance(e,dict) or set(e)!={"transaction_hash","log_index","asset_id","state","visibility","rights_authorized","title","creator_ref"} or not integer(e["log_index"]) or e["log_index"]<=prev or not hash_ok(e["transaction_hash"]) or not isinstance(e["asset_id"],str) or not ASSET.fullmatch(e["asset_id"]):fail()
                prev=e["log_index"]
                if type(e["rights_authorized"]) is not bool or any(not isinstance(e[k],str) or len(e[k])>size for k,size in (("state",32),("visibility",32),("title",512),("creator_ref",160))):fail()
                events.append(ProjectionEvent(e["asset_id"],n,b["hash"],b["parent_hash"],final,e["state"],e["visibility"],e["rights_authorized"],e["title"],e["creator_ref"],stamp,e["transaction_hash"],e["log_index"]))
            out.append(Block(n,b["hash"],b["parent_hash"],final,tuple(events),rfc3339(stamp)))
        return out
