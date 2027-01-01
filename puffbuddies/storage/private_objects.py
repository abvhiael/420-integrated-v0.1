"""Transactional private object storage backed by the canonical database.

No public bucket, object URL or provider credential is exposed. Object creation,
reference update and deletion share the same repository transaction and backup fence.
"""
import re
REF=re.compile(r"^media-[0-9a-f]{48}$")
class PrivateObjects:
    def __init__(self,store):self.store=store
    def _validate(self,ref):
        if not isinstance(ref,str) or not REF.fullmatch(ref):raise ValueError("invalid object reference")
    def create(self,owner,ref,data):
        self._validate(ref)
        if not isinstance(data,bytes) or not 1<=len(data)<=5*1024*1024:raise ValueError("invalid object bytes")
        self.store.db.execute("INSERT INTO private_media VALUES(?,?,?,?)",(ref,str(owner),"image/jpeg",data))
    def read(self,owner,ref):
        self._validate(ref)
        row=self.store.db.execute("SELECT mime,data FROM private_media WHERE ref=? AND profile=?",(ref,str(owner))).fetchone()
        if row is None or row[0]!="image/jpeg":raise PermissionError("object unavailable")
        data=bytes(row[1])
        if not 1<=len(data)<=5*1024*1024:raise ValueError("invalid object bytes")
        return data
    def delete(self,owner,ref):
        self._validate(ref)
        self.store.db.execute("DELETE FROM private_media WHERE ref=? AND profile=?",(ref,str(owner)))
