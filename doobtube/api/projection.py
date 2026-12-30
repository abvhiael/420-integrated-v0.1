"""Deterministic Media event journal. All writes join the caller's transaction.

Only the pinned owner reader may supply production blocks. The legacy single
event method is retained for isolated fixtures, not a public ingestion API.
"""
from dataclasses import dataclass
import base64
import json
import re
import uuid
from .errors import APIError, CONFLICT, INVALID_REQUEST, UNAVAILABLE
from .types import ProjectionEvent,rfc3339

@dataclass(frozen=True)
class Block:
    height:int
    block_hash:str
    parent_hash:str
    finalized_height:int
    events:tuple
    observed_at:str

def bad(message):raise APIError(INVALID_REQUEST,message,400)
def conflict(message):raise APIError(CONFLICT,message,409)
def bounded(v,n=256):return isinstance(v,str) and 0<len(v)<=n
def event_payload(e):
    if not bounded(e.media_asset_id,160) or not bounded(e.media_state,32) or not bounded(e.visibility,32) or type(e.rights_authorized) is not bool or not isinstance(e.title,str) or len(e.title)>512 or not isinstance(e.creator_ref,str) or len(e.creator_ref)>160 or type(e.log_index) is not int or not 0<=e.log_index<2**63:
        bad("invalid Media event")
    visible=e.media_state=="READY" and e.visibility=="PUBLIC" and e.rights_authorized
    return {"asset":e.media_asset_id,"state":e.media_state,"visibility":e.visibility,"rights":e.rights_authorized,"title":e.title if visible else "","creator":e.creator_ref if visible else "","observed_at":rfc3339(e.observed_at)}
def jsontext(v):return json.dumps(v,sort_keys=True,separators=(",",":"),allow_nan=False)

class Projection:
    def __init__(self,store):self.s=store
    def state(self):
        return self.s.db.execute("SELECT * FROM projection_state WHERE k='main'").fetchone()
    def generation(self):
        row=self.state()
        return row["generation"] if row else "empty"
    def touch(self):
        self.s.db.execute("INSERT INTO projection_state VALUES('main',?,0) ON CONFLICT(k) DO UPDATE SET generation=excluded.generation,needs_rebuild=0",(uuid.uuid4().hex,))
    def _write_asset(self,height,block_hash,d):
        if d["state"]=="READY" and d["visibility"]=="PUBLIC" and d["rights"] is True:
            self.s.db.execute("INSERT INTO feed_items VALUES(?,?,?,?,?,?) ON CONFLICT(media_asset_id) DO UPDATE SET block_height=excluded.block_height,block_hash=excluded.block_hash,title=excluded.title,creator_ref=excluded.creator_ref,updated_at=excluded.updated_at",(d["asset"],height,block_hash,d["title"],d["creator"],d["observed_at"]))
        else:self.s.db.execute("DELETE FROM feed_items WHERE media_asset_id=?",(d["asset"],))
    def _reconstruct(self,ids):
        for asset in sorted(ids):
            self.s.db.execute("DELETE FROM feed_items WHERE media_asset_id=?",(asset,))
            row=self.s.db.execute("SELECT e.height,e.payload_json,b.block_hash FROM projection_events e JOIN projection_blocks b ON b.height=e.height WHERE e.asset_id=? ORDER BY e.height DESC,e.log_index DESC LIMIT 1",(asset,)).fetchone()
            if row:self._write_asset(row["height"],row["block_hash"],json.loads(row["payload_json"]))
    def _rollback(self,height):
        if height<self.s.finalized_height():conflict("reorg crosses finalized boundary")
        ids={r["asset_id"] for r in self.s.db.execute("SELECT DISTINCT asset_id FROM projection_events WHERE height>?",(height,))}
        self.s.rollback_after(height)
        self._reconstruct(ids)
    def apply(self,block,*,complete=True,rebuilding=False):
        if type(block.height) is not int or not 0<=block.height<2**63 or type(block.finalized_height) is not int or not -1<=block.finalized_height<=block.height or not bounded(block.block_hash) or not isinstance(block.parent_hash,str) or len(block.parent_hash)>256 or len(block.events)>2000:
            bad("invalid block")
        events={}
        for e in block.events:
            if (e.block_height,e.block_hash,e.parent_hash)!=(block.height,block.block_hash,block.parent_hash):bad("event block mismatch")
            d=event_payload(e);tx=e.transaction_hash
            if complete and not re.fullmatch(r"0x[0-9a-f]{64}",tx):bad("transaction identity required")
            if not tx:tx="isolated:"+e.media_asset_id
            row=(tx,jsontext(d))
            if e.log_index in events and (complete or events[e.log_index]!=row):conflict("duplicate log identity conflict")
            events[e.log_index]=row
        if complete and list(events)!=sorted(events):bad("unordered block events")
        with self.s.tx():
            self.s.lock_scope("doobtube:projection")
            state=self.state()
            if state and state["needs_rebuild"] and not rebuilding:raise APIError(UNAVAILABLE,"canonical rebuild required",503)
            existing=self.s.block_at(block.height)
            changed=False
            if existing and existing["block_hash"]!=block.block_hash:
                if existing["finalized"]:conflict("finalized projection history conflict")
                self._rollback(block.height-1);existing=None;changed=True
            if existing:
                if existing["parent_hash"]!=block.parent_hash:conflict("block parent conflict")
                stored={r["log_index"]:(r["tx_hash"],r["payload_json"]) for r in self.s.db.execute("SELECT * FROM projection_events WHERE height=?",(block.height,))}
                if complete and stored!=events:conflict("complete block rewrite")
                for log,value in events.items():
                    if log in stored and stored[log]!=value:conflict("event identity conflict")
                    if log not in stored and existing["finalized"]:conflict("late event in finalized block")
            else:
                tip=self.s.tip()
                if tip and (block.height!=tip["height"]+1 or block.parent_hash!=tip["block_hash"]):conflict("non-contiguous canonical block")
                if not tip and block.height!=0:conflict("projection requires genesis origin")
                self.s.db.execute("INSERT INTO projection_blocks VALUES(?,?,?,?,?)",(block.height,block.block_hash,block.parent_hash,0,block.observed_at))
                stored={};changed=True
            ids=set()
            for log,(tx,payload) in sorted(events.items()):
                if log not in stored:
                    d=json.loads(payload)
                    self.s.db.execute("INSERT INTO projection_events VALUES(?,?,?,?,?)",(block.height,log,tx,d["asset"],payload))
                    ids.add(d["asset"]);changed=True
            self._reconstruct(ids)
            if block.finalized_height>self.s.finalized_height():
                self.s.mark_finalized_through(block.finalized_height);changed=True
            if changed:self.touch()
    def rebuild(self,blocks,*,complete=True):
        blocks=list(blocks)
        if any(b.height!=i for i,b in enumerate(blocks)):bad("rebuild requires ordered complete block history")
        with self.s.tx():
            self.s.lock_scope("doobtube:projection")
            anchors=self.s.db.execute("SELECT height,block_hash FROM projection_blocks WHERE finalized=1").fetchall()
            for a in anchors:
                if a["height"]>=len(blocks) or blocks[a["height"]].block_hash!=a["block_hash"] or blocks[-1].finalized_height<a["height"]:conflict("rebuild changes finalized history")
            if complete and not (self.state() and self.state()['needs_rebuild']):
                # A finalized hash cannot be reused with substituted event content.
                for a in anchors:
                    old={r["log_index"]:(r["tx_hash"],r["payload_json"]) for r in self.s.db.execute("SELECT * FROM projection_events WHERE height=?",(a["height"],))}
                    if old!={e.log_index:(e.transaction_hash,jsontext(event_payload(e))) for e in blocks[a["height"]].events}:conflict("finalized event history conflict")
            self.s.clear_projection()
            self.s.db.execute("DELETE FROM projection_state")
            for b in blocks:self.apply(b,complete=complete,rebuilding=True)
            self.touch()
        return len(blocks)
    def legacy(self,e):
        return Block(e.block_height,e.block_hash,e.parent_hash,e.finalized_height,(e,),rfc3339(e.observed_at))
    def local_page(self,cursor,limit):
        with self.s.tx(snapshot=True):
            state=self.state()
            if state and state["needs_rebuild"]:raise APIError(UNAVAILABLE,"canonical rebuild required",503)
            generation=self.generation()
            offset=0
            if cursor:
                try:
                    if len(cursor)>256:raise ValueError()
                    d=json.loads(base64.urlsafe_b64decode(cursor+"="*(-len(cursor)%4)))
                    if set(d)!={"v","g","p"} or d["v"]!=2 or type(d["p"]) is not int or not 0<=d["p"]<=2**31:raise ValueError()
                except Exception:bad("invalid cursor")
                if d["g"]!=generation:conflict("feed snapshot changed; restart pagination")
                offset=d["p"]
            rows=self.s.feed_page(offset,limit+1)
            items=[]
            final=self.s.finalized_height()
            for row in rows[:limit]:
                d=dict(row);d.pop("block_hash",None);d["finality"]="FINALIZED" if row["block_height"]<=final else "PROVISIONAL";items.append(d)
            nxt=base64.urlsafe_b64encode(jsontext({"v":2,"g":generation,"p":offset+limit}).encode()).decode().rstrip("=") if len(rows)>limit else ""
            return {"items":items,"next_cursor":nxt,"snapshot":generation}
