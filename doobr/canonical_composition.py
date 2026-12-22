"""RM04 configured DOOBr authority composition, fail closed by default.

The externally approved status/signing profile and chain release pins are
operator-owned. The factory does not register a 420ID client or activate
regulated routes. The lifecycle writer is intentionally outside HTTP runtime.
"""
import argparse
import os
import re
import sys
from importlib import import_module
from datetime import datetime, timezone
from .signed_authority import KeyInventory, SignedClaims, SignedStatus, CanonicalIdentity, CanonicalWallet, load_small, parse, require
from .canonical_identity_clients import HTTPSJSON, RPC, VerifyCodeEvidence, ChainCredentials, CanonicalCredentialVerifier, Account420Client
from .session_lifecycle import BoundSessionStore, SessionLifecycle, MobileIdentity, WalletNonceLedger
from .storage.persistence import runtime_connector
from .wallet_consent import authorize_wallet_action
from .runtime import Config, Dependencies
from .compliance_policy import configured_gate, bind_connector
from .financial_authority import configured_finance

PURPOSES={"identity","status:identity","wallet-consent","status:wallet-consent","credential","status:credential"}
class Composition:
    def __init__(self,tenant,settings):
        require(isinstance(settings,dict) and set(settings)=={"schema","tenant_id","issuers","keys","status","chain"}
                and settings["schema"]=="doobr-authority-composition/v1" and settings["tenant_id"]==tenant)
        require(set(settings["issuers"])==PURPOSES)
        keys=settings["keys"]
        require(set(keys)=={"envelope","pin","root_public","root_sha256"})
        self.keys=KeyInventory(**keys,issuers=settings["issuers"])
        self.claims=SignedClaims(self.keys)
        status=settings["status"]
        require(set(status)=={"endpoint","credential_file"})
        credential=load_small(status["credential_file"],4096).decode("ascii").strip()
        require(re.fullmatch(r"[!-~]{16,4096}",credential) is not None)
        transport=HTTPSJSON(status["endpoint"],authorization="Bearer "+credential,limit=32768)
        self.status=SignedStatus(self.claims,transport.request)
        self.identity=CanonicalIdentity(self.claims,self.status,tenant)
        self.wallet=CanonicalWallet(self.claims,self.status)
        chain=dict(settings["chain"])
        rpc_endpoint=chain.pop("rpc_endpoint")
        verify_endpoint=chain.pop("verify_endpoint")
        self.chain=ChainCredentials(rpc=RPC(HTTPSJSON(rpc_endpoint)),
                                    verify=VerifyCodeEvidence(HTTPSJSON(verify_endpoint)),**chain)
        self.credentials=CanonicalCredentialVerifier(self.claims,self.status,self.chain)
    def authorize_wallet(self,*,connect,signed_token,tenant_id,action,resource,signed_consent,now=None):
        return authorize_wallet_action(identity=self.identity,session_store=BoundSessionStore(connect,self.wallet),
            signed_token=signed_token,tenant_id=tenant_id,action=action,resource=resource,
            signed_consent=signed_consent,wallet=self.wallet,nonces=WalletNonceLedger(connect),now=now)

def load_composition(config):
    raw=load_small(os.environ["DOOBR_AUTHORITY_CONFIGURATION"],65536)
    return Composition(config.tenant_id,parse(raw))

def runtime_dependencies(config):
    # The ordinary runtime never receives DOOBR_IDENTITY_WRITER_DATABASE_URL.
    connect=runtime_connector(os.environ["DOOBR_DATABASE_URL"],os.environ["DOOBR_DATABASE_NAME"])
    # No default or local compliance authority. Even without configuration the
    # bound connector cannot use a synthetic-only tenant.
    policy_path=os.environ.get("DOOBR_COMPLIANCE_CONFIGURATION")
    entry={"api":"API","private":"OPERATOR","worker":"ALTERNATE_ENDPOINT"}[config.component]
    gate=configured_gate(policy_path,entry) if policy_path else None
    connect=bind_connector(connect,gate)
    key_path=os.environ.get("DOOBR_KMS_CONFIGURATION")
    if key_path:
        from .rm11_privacy import configured_kms
        connect.privacy_keys=configured_kms(key_path)
    financial_path=os.environ.get("DOOBR_FINANCIAL_CONFIGURATION")
    connect.financial_authority=configured_finance(financial_path) if financial_path else None
    if config.component=="worker":
        from .notifications_adapter import configured_notifications
        path=os.environ.get("DOOBR_NOTIFICATIONS_CONFIGURATION")
        adapter=configured_notifications(path,config.tenant_id) if path else None
        return Dependencies(connect=connect,issuer=None,readiness=lambda **_:adapter is not None,notifications=adapter)
    comp=load_composition(config)
    store=BoundSessionStore(connect,comp.wallet)
    deps=Dependencies(connect=connect,issuer=comp.identity,
                      readiness=lambda **_:comp.keys.ready(datetime.now(timezone.utc)),session_store=store)
    if config.component=="api":
        from .public_discovery import configured_publisher
        path=os.environ.get("DOOBR_DISCOVERY_CONFIGURATION")
        if path:
            deps.discovery_publisher=configured_publisher(path,connect,config.tenant_id)
    if config.component=="private":
        # Preserve existing externally authenticated origin/CSRF/device/MFA
        # transport boundary. Never trust client-supplied verification flags.
        f=os.environ["DOOBR_PRIVATE_TRANSPORT_FACTORY"]
        require(re.fullmatch(r"[A-Za-z_][A-Za-z0-9_.]*:[A-Za-z_][A-Za-z0-9_]*",f) is not None)
        module,fn=f.split(":")
        private,replay=getattr(import_module(module),fn)(config)
        deps.private_transport=private
        deps.replay_transport=replay
        deps.replay_identity=MobileIdentity(comp.identity,store)
        mobile_notifications=os.environ.get("DOOBR_NATIVE_NOTIFICATION_CONFIGURATION")
        if mobile_notifications:
            from .mobile_native import configured_mobile_notifications
            deps.mobile_notifications=configured_mobile_notifications(mobile_notifications,config.tenant_id)
        rm10=os.environ.get("DOOBR_RM10_CONFIGURATION")
        if rm10:
            from .rm10_authority import configured
            deps.case_authority,deps.arbitration_evidence,deps.arbitration_chain,deps.private_transport=configured(rm10,config.tenant_id)
    return deps

def lifecycle(config):
    comp=load_composition(config)
    connect=runtime_connector(os.environ["DOOBR_IDENTITY_WRITER_DATABASE_URL"],
                              os.environ["DOOBR_DATABASE_NAME"],identity_writer=True)
    return SessionLifecycle(connect=connect,identity=comp.identity),comp

def main():
    # Trusted operator/service only. No token in argv, environment, or logs.
    p=argparse.ArgumentParser()
    p.add_argument("operation",choices=("enroll","rotate","revoke-session","revoke-device","record-consent"))
    args=p.parse_args()
    try:
        config=Config.from_env(os.environ)
        writer,comp=lifecycle(config)
        raw=sys.stdin.buffer.read(32769)
        require(len(raw)<=32768)
        body=parse(raw)
        fields={"token","old_device_id"} if args.operation=="rotate" else (
            {"token","signed_consent"} if args.operation=="record-consent" else {"token"})
        require(isinstance(body,dict) and set(body)==fields)
        if args.operation in ("enroll","rotate"):
            writer.enroll(body["token"],replace_device=body.get("old_device_id"))
        elif args.operation=="record-consent":
            writer.record_consent(body["token"],body["signed_consent"],comp.wallet)
        else:
            writer.revoke(body["token"],device=args.operation=="revoke-device")
        print("DOOBr authority lifecycle operation completed")
    except Exception as exc:
        raise SystemExit("DOOBr authority lifecycle denied ("+type(exc).__name__+")") from None

if __name__=="__main__":
    main()
