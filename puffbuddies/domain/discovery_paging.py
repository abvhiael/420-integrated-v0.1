"""Private coarse-area policy and bounded, opaque continuation state.

A continuation is a scan position only, never a cached authorization or result.
Every candidate is re-evaluated against current canonical state on every page.
"""
from dataclasses import dataclass
import re
import secrets
import threading
from puffbuddies.domain.discovery import CoarseDistanceBand

class AreaPolicy:
    def __init__(self,cells,links=()):
        self.cells=frozenset(cells)
        self.links={}
        if not isinstance(links,(list,tuple)) or len(links)>4096:raise ValueError("invalid coarse area policy")
        for link in links:
            if not isinstance(link,(list,tuple)) or len(link)!=3:raise ValueError("invalid area link")
            a,b,band=link
            if not isinstance(a,str) or not isinstance(b,str) or a==b or a not in self.cells or b not in self.cells or band not in ("NEARBY","REGIONAL","DISTANT"):
                raise ValueError("invalid coarse area link")
            key=tuple(sorted((a,b)))
            if key in self.links:raise ValueError("duplicate area link")
            self.links[key]=CoarseDistanceBand[band]

    def distance(self,a,b):
        if a not in self.cells or b not in self.cells:return None
        if a==b:return CoarseDistanceBand.SAME_AREA
        return self.links.get(tuple(sorted((a,b))))

@dataclass(frozen=True)
class Position:
    bucket: int=0
    after: str=""

class Continuations:
    """One live cursor per viewer; capped memory, short TTL and no result cache."""
    def __init__(self,clock,capacity=2048,ttl=180):
        self.clock,self.capacity,self.ttl=clock,capacity,ttl
        self.entries={}
        self.lock=threading.Lock()

    def take(self,owner,token,scope):
        if not isinstance(token,str) or not re.fullmatch(r"[0-9a-f]{64}",token):return None
        with self.lock:
            entry=self.entries.get(str(owner))
            if not entry or not secrets.compare_digest(entry[0],token):return None
            self.entries.pop(str(owner),None)
            return entry[3] if entry[1]>self.clock() and entry[2]==scope else None

    def clear(self,owner):
        with self.lock:self.entries.pop(str(owner),None)

    def issue(self,owner,scope,position):
        with self.lock:
            now=self.clock()
            self.entries={k:v for k,v in self.entries.items() if v[1]>now and k!=str(owner)}
            while len(self.entries)>=self.capacity:self.entries.pop(next(iter(self.entries)))
            token=secrets.token_hex(32)
            self.entries[str(owner)]=(token,now+self.ttl,scope,position)
            return token
