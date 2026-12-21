"""RM04 trusted session lifecycle, persistent device binding and Wallet nonce journal.

No actor or grant creation. The separate identity-writer credential is never
available to the ordinary HTTP runtime. All operations are tenant-scoped.
"""
from datetime import datetime,timezone
from hashlib import sha256
from uuid import uuid4
from .auth import Denied, Session, Grant
from .session_store import PostgresSessionStore
from .signed_authority import require, uid, opaque, utc
from .wallet_consent import authorize_wallet_action

def digest(v):
    return sha256(opaque(v).encode()).digest()

def scope(c,tenant):
    c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(uid(tenant),))

class BoundSessionStore(PostgresSessionStore):
    def __init__(self,connect,wallet=None):
        super().__init__(connect)
        self.wallet=wallet
    def resolve(self,subject,token_id,tenant_id):
        rows=self._run(tenant_id,"""
          SELECT s.actor_id,s.issuer_ref,s.expires_at,s.revoked_at,s.wallet_consent,
                 s.wallet_consent_expires_at,a.identity_ref,d.expires_at,w.issuer_ref,w.consent_ref,w.expires_at
          FROM doobr_private.identity_sessions s
          JOIN doobr_private.actors a USING(tenant_id,actor_id)
          JOIN doobr_private.identity_session_bindings b USING(tenant_id,session_id,actor_id)
          JOIN doobr_private.identity_devices d USING(tenant_id,device_id,actor_id)
          LEFT JOIN doobr_private.wallet_consent_refs w USING(tenant_id,session_id)
          WHERE s.tenant_id=%s AND s.token_jti_digest=%s AND s.audience='doobr-api'
            AND a.state='ACTIVE' AND d.revoked_at IS NULL
        """,(tenant_id,digest(token_id)))
        if len(rows)!=1:return None
        actor,issuer,expiry,revoked,consent,consent_until,identity,device_expiry,wissuer,wref,wexpiry=rows[0]
        if identity!=issuer+":"+subject:return None
        expiry=min(expiry,device_expiry)
        current=None
        if self.wallet is not None and consent and consent_until and wissuer and wref and wexpiry:
            at=datetime.now(timezone.utc)
            try:
                bound=min(consent_until,wexpiry,expiry)
                if at<bound and self.wallet.is_revoked(issuer=wissuer,consent_id=wref,at=at) is False:
                    current=bound
            except Exception:pass # wallet outage denies wallet use, not independent identity reading
        return Session(tenant_id,str(actor),subject,issuer,token_id,expiry,
                       revoked is not None,current,wissuer if current else None,wref if current else None)
    def grants(self,tenant_id,actor_id):
        rows=self._run(tenant_id,"""
          SELECT g.role,g.resource_ref,g.expires_at,g.revoked_at
          FROM doobr_private.role_grants g JOIN doobr_private.actors a USING(tenant_id,actor_id)
          WHERE g.tenant_id=%s AND g.actor_id=%s AND a.state='ACTIVE'
            AND (g.role=a.kind OR (a.kind='OPERATOR' AND g.role IN ('SAFETY','COMPLIANCE')))
        """,(tenant_id,actor_id))
        return [Grant(role,resource,expiry,revoked is not None) for role,resource,expiry,revoked in rows]
    def device_matches(self,tenant_id,token_id,device_id,key_digest):
        rows=self._run(tenant_id,"""
          SELECT d.key_digest FROM doobr_private.identity_sessions s
          JOIN doobr_private.identity_session_bindings b USING(tenant_id,session_id,actor_id)
          JOIN doobr_private.identity_devices d USING(tenant_id,device_id,actor_id)
          WHERE s.tenant_id=%s AND s.token_jti_digest=%s AND d.device_id=%s
            AND s.revoked_at IS NULL AND d.revoked_at IS NULL
        """,(tenant_id,digest(token_id),uid(device_id)))
        return len(rows)==1 and bytes(rows[0][0])==key_digest

def device_claims(c):
    device=uid(c.get("device_id"))
    require(c.get("device_attested") is True and isinstance(c.get("device_key_sha256"),str))
    key=bytes.fromhex(c["device_key_sha256"])
    require(len(key)==32 and any(key) and key.hex()==c["device_key_sha256"])
    expiry=utc(c["device_expires_at"])
    require(expiry>=utc(c["exp"]) and c["device_expires_at"]-c["iat"]<=30*86400)
    return device,key,expiry

class SessionLifecycle:
    def __init__(self,*,connect,identity):
        self.connect,self.identity=connect,identity
    def enroll(self,token,*,replace_device=None,at=None):
        at=at or datetime.now(timezone.utc)
        try:
            c=self.identity.verified_claims(token,at)
            require(self.identity.is_revoked(c["iss"],c["jti"]) is False)
            device,key,expiry=device_claims(c)
            tenant=c["tenant_id"];sid=str(uuid4())
            if replace_device is not None:
                require(uid(replace_device)!=device)
            with self.connect() as db,db.transaction(),db.cursor() as q:
                scope(q,tenant)
                q.execute("SELECT actor_id FROM doobr_private.actors WHERE tenant_id=%s AND actor_id=%s AND identity_ref=%s AND state='ACTIVE'",
                          (tenant,c["actor_id"],c["iss"]+":"+c["sub"]))
                actors=q.fetchall()
                require(len(actors)==1,"independently provisioned actor binding required")
                actor=actors[0][0]
                # One device identifier never changes key, actor or validity.
                q.execute("""INSERT INTO doobr_private.identity_devices(tenant_id,device_id,actor_id,key_digest,enrolled_at,expires_at)
                    VALUES(%s,%s,%s,%s,%s,%s) ON CONFLICT(tenant_id,device_id) DO NOTHING""",
                    (tenant,device,actor,key,at,expiry))
                q.execute("""SELECT actor_id,key_digest,expires_at,revoked_at FROM doobr_private.identity_devices
                    WHERE tenant_id=%s AND device_id=%s FOR UPDATE""",(tenant,device))
                row=q.fetchone()
                require(row and row[0]==actor and bytes(row[1])==key and row[2]>=utc(c["exp"])
                        and row[2]>at and row[3] is None,"device withdrawn or key/actor mismatch")
                q.execute("""INSERT INTO doobr_private.identity_sessions
                    (tenant_id,session_id,actor_id,issuer_ref,token_jti_digest,audience,expires_at)
                    VALUES(%s,%s,%s,%s,%s,'doobr-api',%s) ON CONFLICT(tenant_id,token_jti_digest) DO NOTHING
                    RETURNING session_id""",(tenant,sid,actor,c["iss"],digest(c["jti"]),utc(c["exp"])))
                require(q.fetchone() is not None,"session token replay")
                q.execute("""INSERT INTO doobr_private.identity_session_bindings
                    (tenant_id,session_id,device_id,actor_id) VALUES(%s,%s,%s,%s)""",(tenant,sid,device,actor))
                if replace_device:
                    q.execute("""UPDATE doobr_private.identity_devices SET revoked_at=%s
                        WHERE tenant_id=%s AND device_id=%s AND actor_id=%s AND revoked_at IS NULL""",
                        (at,tenant,replace_device,actor))
                    require(q.rowcount==1,"old device not owned or already revoked")
            return sid
        except Denied:raise
        except Exception as exc:raise Denied("session enrollment failed") from exc
    def revoke(self,token,*,device=False,at=None):
        at=at or datetime.now(timezone.utc)
        try:
            c=self.identity.verified_claims(token,at)
            require(self.identity.is_revoked(c["iss"],c["jti"]) is False)
            tenant=c["tenant_id"]
            with self.connect() as db,db.transaction(),db.cursor() as q:
                scope(q,tenant)
                q.execute("""SELECT s.session_id,b.device_id FROM doobr_private.identity_sessions s
                    JOIN doobr_private.identity_session_bindings b USING(tenant_id,session_id,actor_id)
                    JOIN doobr_private.actors a USING(tenant_id,actor_id)
                    WHERE s.tenant_id=%s AND s.token_jti_digest=%s AND a.identity_ref=%s
                    AND s.issuer_ref=%s AND s.actor_id=%s AND s.revoked_at IS NULL""",(tenant,digest(c["jti"]),c["iss"]+":"+c["sub"],c["iss"],c["actor_id"]))
                row=q.fetchone()
                require(row is not None)
                q.execute("UPDATE doobr_private.identity_sessions SET revoked_at=%s WHERE tenant_id=%s AND session_id=%s AND revoked_at IS NULL",
                          (at,tenant,row[0]))
                if device:
                    q.execute("UPDATE doobr_private.identity_devices SET revoked_at=%s WHERE tenant_id=%s AND device_id=%s AND revoked_at IS NULL",
                              (at,tenant,row[1]))
            return True
        except Denied:raise
        except Exception as exc:raise Denied("session revocation failed") from exc
    def record_consent(self,token,signed_consent,wallet,*,at=None):
        """Record a verified consent window only. Every action re-verifies the
        independently signed action/resource/nonce; this marker is not authority."""
        from .auth import authorize,Permission
        at=at or datetime.now(timezone.utc)
        c=self.identity.verified_claims(token,at)
        proof=wallet.verify_consent(signed_consent=signed_consent,at=at)
        session=authorize(issuer=self.identity,store=BoundSessionStore(self.connect),signed_token=token,
             tenant_id=c["tenant_id"],permission=Permission("CONSUMER",proof.action,proof.resource),now=at)
        require(proof.tenant_id==session.tenant_id and proof.actor_id==session.actor_id
                and proof.session_token_id==session.token_id and proof.expires_at<=session.expires_at
                and wallet.is_revoked(issuer=proof.issuer,consent_id=proof.consent_id,at=at) is False)
        try:
            with self.connect() as db,db.transaction(),db.cursor() as q:
                scope(q,session.tenant_id)
                q.execute("""UPDATE doobr_private.identity_sessions SET wallet_consent=true,wallet_consent_expires_at=%s
                    WHERE tenant_id=%s AND token_jti_digest=%s AND revoked_at IS NULL
                    RETURNING session_id""",
                    (proof.expires_at,session.tenant_id,digest(session.token_id)))
                row=q.fetchone()
                require(row is not None)
                q.execute("""INSERT INTO doobr_private.wallet_consent_refs
                    (tenant_id,session_id,issuer_ref,consent_ref,expires_at)
                    VALUES(%s,%s,%s,%s,%s) ON CONFLICT(tenant_id,session_id) DO UPDATE
                    SET issuer_ref=EXCLUDED.issuer_ref,consent_ref=EXCLUDED.consent_ref,expires_at=EXCLUDED.expires_at""",
                    (session.tenant_id,row[0],proof.issuer,proof.consent_id,proof.expires_at))
        except Denied:raise
        except Exception as exc:raise Denied("consent storage unavailable") from exc

class MobileIdentity:
    def __init__(self,identity,store):
        self.identity,self.store=identity,store
    def verify_replay(self,*,token,tenant_id,device_id,at):
        try:
            c=self.identity.verified_claims(token,at)
            device,key,_=device_claims(c)
            require(c["tenant_id"]==tenant_id and device==device_id and c.get("scope")=="doobr:mobile:replay")
            require(self.identity.is_revoked(c["iss"],c["jti"]) is False)
            s=self.store.resolve(c["sub"],c["jti"],tenant_id)
            require(s and not s.revoked and s.expires_at>at and s.issuer==c["iss"] and s.actor_id==c["actor_id"])
            return self.store.device_matches(tenant_id,c["jti"],device,key) is True
        except Exception:return False

class WalletNonceLedger:
    def __init__(self,connect):self.connect=connect
    def record_once(self,*,tenant_id,issuer,consent_id,nonce,at):
        try:
            with self.connect() as db,db.transaction(),db.cursor() as c:
                scope(c,tenant_id)
                c.execute("""INSERT INTO doobr_private.wallet_consent_nonces
                    (tenant_id,issuer_ref,consent_digest,nonce_digest,consumed_at)
                    VALUES(%s,%s,%s,%s,%s) ON CONFLICT DO NOTHING RETURNING consent_digest""",
                    (tenant_id,opaque(issuer),digest(consent_id),digest(nonce),at))
                inserted=c.fetchone() is not None
            return inserted
        except Exception as exc:raise Denied("wallet replay ledger unavailable") from exc
