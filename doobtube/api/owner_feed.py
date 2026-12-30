"""Bounded persistent enumeration snapshots, not publication authority.

The owner ListAssets cursor does not promise a chain snapshot. Capture an
observed candidate set, check it against a second complete traversal and
revalidate each served asset with current owner GetAsset. No local historical
metadata or client-supplied offset grants visibility. If an owner page cannot
be completely enumerated within limits, fail closed, never silently truncate.
"""
import json
import re
import time
import uuid
from .errors import APIError,CONFLICT,INVALID_REQUEST,UNAVAILABLE
from doobtube.integrations.transport import NativeError
from doobtube.integrations.budget import checkpoint

ID=re.compile(r"[A-Za-z0-9._:-]{1,160}\Z")
CURSOR=re.compile(r"s2\.([0-9a-f]{32})\.([0-9]{1,5})\Z")
TTL=120
MAX_ITEMS=2000
MAX_PAGES=32
MAX_SNAPSHOTS=128
def scoped_publication_id(asset_id):return isinstance(asset_id,str) and re.fullmatch(r"dt-[0-9a-f]{64}",asset_id) is not None
def public(asset):
    if not isinstance(asset,dict):return False
    required="PUBLISHED" if scoped_publication_id(asset.get("id")) else "READY"
    return asset.get("status")==required and asset.get("visibility")=="PUBLIC" and asset.get("rights_authorized",True) is True and asset.get("revoked",False) is False
def valid_id(v):return isinstance(v,str) and bool(ID.fullmatch(v)) and v not in (".","..")
def _unavailable():raise APIError(UNAVAILABLE,"canonical Media feed unavailable",503)
def _conflict():raise APIError(CONFLICT,"feed snapshot changed; restart pagination",409)
def _invalid():raise APIError(INVALID_REQUEST,"invalid cursor",400)

class OwnerFeed:
    def __init__(self,store,native,chain,network,now=time.time):
        self.store,self.native,self.now=store,native,now
        self.source="Media:"+str(chain)+":"+network
    def _enumerate(self,client,creator=None):
        ids={};all_ids=set()
        # DT-R10 publications are enumerated through their owner endpoint,
        # never through a stale legacy projection. Legacy clients remain compatible.
        caps=client.capabilities() if hasattr(client,"capabilities") else {}
        scoped=caps.get("features",{}).get("media.video_publication_v1") is True
        self._enumerate_pages(client.assets,100,ids,all_ids,False,scoped,creator)
        if scoped:
            fetch=client.published
            if creator is not None and re.fullmatch(r"0x[0-9a-f]{40}",creator) and caps.get("features",{}).get("media.channel_publications_v1") is True:
                fetch=lambda cursor,limit:client.channel(creator,cursor,limit)
            self._enumerate_pages(fetch,24,ids,all_ids,True,True,creator)
        return ids
    def _enumerate_pages(self,fetch,limit,ids,all_ids,only_scoped,scoped,creator=None):
        cursor="";seen=set()
        for _ in range(MAX_PAGES):
            checkpoint()
            page=fetch(cursor,limit)
            for asset in page["items"]:
                asset_id=asset.get("id")
                if not valid_id(asset_id):_unavailable()
                if scoped and scoped_publication_id(asset_id)!=only_scoped:continue
                if asset_id in all_ids:_unavailable()
                all_ids.add(asset_id)
                if len(all_ids)>MAX_ITEMS:_unavailable()
                if public(asset) and (creator is None or asset.get('owner_ref')==creator):
                    # Owner ordering is not used as a trust signal. Deterministic
                    # snapshot order is by observed block height descending and ID.
                    provenance=asset.get("provenance") or {}
                    if not isinstance(provenance,dict):_unavailable()
                    height=provenance.get("block_number",0)
                    if type(height) is not int or not 0<=height<2**63:_unavailable()
                    ids[asset_id]=(height,asset.get("version"),asset.get("updated_at"))
            nxt=page.get("next_cursor","")
            if not nxt:return
            if nxt==cursor or nxt in seen or len(nxt)>512:_unavailable()
            seen.add(nxt);cursor=nxt
        _unavailable()
    def _scope(self,limit,raw,creator):
        return self.source+':'+str(limit)+':'+str(int(raw))+((':creator:'+creator) if creator is not None else '')
    def _new(self,client,limit,raw,creator=None):
        a=self._enumerate(client,creator);b=self._enumerate(client,creator)
        if a!=b:_conflict()
        ids=sorted(a,key=lambda x:(-a[x][0],x))
        snap=uuid.uuid4().hex
        stamp=int(self.now())
        with self.store.tx():
            self.store.lock_scope("doobtube:feed-snapshots")
            self.store.db.execute("DELETE FROM feed_snapshots WHERE expires_at<=?",(stamp,))
            n=self.store.db.execute("SELECT count(*) AS n FROM feed_snapshots").fetchone()["n"]
            if n>=MAX_SNAPSHOTS:
                # Evict oldest snapshots rather than admit unbounded storage.
                victim=self.store.db.execute("SELECT snapshot_id FROM feed_snapshots ORDER BY expires_at,snapshot_id LIMIT 1").fetchone()
                self.store.db.execute("DELETE FROM feed_snapshots WHERE snapshot_id=?",(victim["snapshot_id"],))
            self.store.db.execute("INSERT INTO feed_snapshots VALUES(?,?,?,?)",(snap,stamp+TTL,self._scope(limit,raw,creator),json.dumps(ids,separators=(",",":"))))
        return snap,ids,0
    def _load(self,cursor,limit,raw,creator=None):
        if not isinstance(cursor,str) or not (m:=CURSOR.fullmatch(cursor)):_invalid()
        snap,offset=m.group(1),int(m.group(2))
        row=self.store.db.execute("SELECT * FROM feed_snapshots WHERE snapshot_id=? AND source=?",(snap,self._scope(limit,raw,creator))).fetchone()
        if not row or row["expires_at"]<=int(self.now()):_conflict()
        ids=json.loads(row["payload_json"])
        if not isinstance(ids,list) or len(ids)>MAX_ITEMS or any(not valid_id(x) for x in ids) or offset>=len(ids) or offset==0 or offset%limit:_invalid()
        return snap,ids,offset
    def _current(self,client,asset_id,creator=None):
        checkpoint()
        try:asset=client.asset(asset_id)
        except NativeError as exc:
            if exc.status in (403,404,410):return None
            raise
        if asset.get("id")!=asset_id:raise NativeError("MEDIA_ASSET_SUBSTITUTION",502)
        if not public(asset) or creator is not None and asset.get('owner_ref')!=creator:return None
        return asset
    def page(self,cursor,limit,*,raw=False,creator=None):
        if creator is not None and not valid_id(creator):_invalid()
        if type(limit) is not int or not 1<=limit<=100:_invalid()
        try:
            client=self.native.media()
            snap,ids,offset=self._load(cursor,limit,raw,creator) if cursor else self._new(client,limit,raw,creator)
            # Do not silently skip a revoked item from an already issued page
            # while continuing an obsolete browser view. Restart the snapshot.
            for asset_id in ids[:offset]:
                if self._current(client,asset_id,creator) is None:_conflict()
            items=[]
            end=min(offset+limit,len(ids))
            for asset_id in ids[offset:end]:
                a=self._current(client,asset_id,creator)
                if a is None:_conflict()
                if raw:items.append(a);continue
                provenance=a.get("provenance") or {}
                if not isinstance(provenance,dict):_unavailable()
                height=provenance.get("block_number",0)
                if type(height) is not int or not 0<=height<2**63:_unavailable()
                items.append({"media_asset_id":asset_id,"title":a.get("title") or asset_id,"creator_ref":a.get("owner_ref",""),"block_height":height,"updated_at":a.get("updated_at",""),"finality":provenance.get("finality","UNKNOWN")})
            return {"items":items,"next_cursor":"s2."+snap+"."+str(end) if end<len(ids) else "","snapshot":snap,"snapshot_kind":"OBSERVED_MEDIA_MEMBERSHIP"}
        except NativeError as exc:raise APIError(UNAVAILABLE,"canonical Media feed unavailable",exc.status if exc.status>=500 else 503) from None
