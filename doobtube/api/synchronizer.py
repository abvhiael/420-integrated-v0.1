"""Canonical history synchronization and durable rebuild registration."""
from doobtube.api.errors import APIError,CONFLICT,UNAVAILABLE
from doobtube.integrations.history import MediaHistory
from doobtube.integrations.budget import checkpoint

class Synchronizer:
    def __init__(self,backend,source):self.backend,self.source=backend,source;self.s=backend.store;self.p=backend.projection
    def _verify_snapshot(self,cp):
        # Re-read pinned tip and finalized anchor, even when the owner has advanced.
        for n in {cp["height"],cp["finalized_height"]}:
            self.source.blocks(cp,n,1)
        current=self.source.checkpoint()
        if current["finalized_height"]<cp["finalized_height"]:raise APIError(CONFLICT,"owner finality regressed",409)
    def sync(self,limit=32):
        if not 1<=limit<=32:raise ValueError("bounded synchronization")
        cp=self.source.checkpoint()
        with self.s.tx(snapshot=True):
            state=self.p.state();generation=self.p.generation();tip=self.s.tip();final=self.s.finalized_height()
            if state and state["needs_rebuild"]:raise APIError(UNAVAILABLE,"canonical rebuild required",503)
            local_height=tip["height"] if tip else -1
            if final>cp["finalized_height"]:raise APIError(CONFLICT,"owner finality regressed",409)
            # Find a common ancestor with bounded work; deep reorgs require rebuild.
            ancestor=min(local_height,cp["height"])
            for _ in range(65):
                if ancestor<0:break
                block=self.source.blocks(cp,ancestor,1)[0]
                old=self.s.block_at(ancestor)
                if old and old["block_hash"]==block.block_hash:break
                if ancestor<=final:raise APIError(CONFLICT,"finalized owner anchor conflict",409)
                ancestor-=1
            else:raise APIError(UNAVAILABLE,"deep reorg requires rebuild",503)
        blocks=self.source.blocks(cp,ancestor+1,limit) if ancestor<cp["height"] else []
        self._verify_snapshot(cp)
        with self.s.tx():
            self.s.lock_scope("doobtube:projection")
            if self.p.generation()!=generation:raise APIError(CONFLICT,"concurrent projection changed; retry",409)
            if ancestor<local_height:self.p._rollback(ancestor);self.p.touch()
            for b in blocks:self.p.apply(b)
            tip=self.s.tip()
            if tip and min(tip["height"],cp["finalized_height"])>self.s.finalized_height():
                self.s.mark_finalized_through(min(tip["height"],cp["finalized_height"]));self.p.touch()
        return len(blocks)
    def rebuild(self,_payload=None):
        cp=self.source.checkpoint()
        # Atomic rebuild uses bounded memory and a single publication transaction.
        # Larger histories require an operator-planned generation migration; fail
        # without changing current state rather than truncate history.
        if cp["height"]>=8192:raise APIError(UNAVAILABLE,"rebuild history exceeds local atomic limit",503)
        generation=self.p.generation();blocks=[]
        while len(blocks)<=cp["height"]:
            checkpoint();blocks.extend(self.source.blocks(cp,len(blocks),32))
            if sum(len(b.events) for b in blocks)>100000:raise APIError(UNAVAILABLE,"rebuild event limit",503)
        self._verify_snapshot(cp)
        with self.s.tx():
            self.s.lock_scope("doobtube:projection")
            if self.p.generation()!=generation:raise APIError(CONFLICT,"concurrent projection changed; retry",409)
            return self.p.rebuild(blocks)
    def run_rebuild_jobs(self,worker_id):
        return self.backend.run_due_jobs({"projection_rebuild":self.rebuild},worker_id=worker_id,limit=1,lease_seconds=300)
