"""PB-R13 independent merchant invoice executor.

A dedicated merchant EOA signs only zero-value, canonical single-use invoice
creation. It never signs payer transactions, refunds, approvals or arbitrary
calldata. Durable signed bytes precede broadcast; retries reuse the same hash.
The key and journal belong to this owner, never to the dating application.
"""
from contextlib import contextmanager
from dataclasses import dataclass
from hashlib import sha256
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
import hmac
import json
import os
import re
import sqlite3
import ssl
import stat

from eth_account import Account
from eth_utils import keccak
from puffbuddies.integrations.chain_reader import address_arg, quantity, words
from puffbuddies.integrations.native_transport import ProviderUnavailable, hex_value, strict_object
from puffbuddies.integrations.subscription_pay import ZERO, CURRENCY_420, _word

PATH = "/private/subscription-merchant"
SELECTOR = "0219a633"
CREATE = "createMerchantInvoice(bytes32,(bytes32,address,bytes32,bytes3,uint256,uint64,uint64,uint8,uint8,bool,uint16,bytes32,bytes32,bytes32,bool))"


class Denied(ValueError):
    pass


@dataclass(frozen=True)
class Limits:
    max_native_units: int
    max_gas: int
    max_gas_price: int

    def __post_init__(self):
        if any(type(x) is not int or not 0<x<2**256 for x in
               (self.max_native_units,self.max_gas,self.max_gas_price)):
            raise ValueError("positive operator invoice and fee limits required")
        if self.max_gas>10_000_000:
            raise ValueError("excessive invoice gas ceiling")


def private_file(path):
    p=Path(path)
    fd=os.open(p,os.O_RDONLY|os.O_NOFOLLOW)
    try:
        st=os.fstat(fd)
        if not stat.S_ISREG(st.st_mode) or stat.S_IMODE(st.st_mode)!=0o600:
            raise ValueError("owner secret must be a private 0600 regular file")
        data=os.read(fd,4097)
        if len(data)>4096:raise ValueError("oversized owner key")
        return data
    finally:os.close(fd)


class MerchantExecutor:
    def __init__(self, authority, account, directory, limits):
        self.authority,self.account,self.limits=authority,account,limits
        self.chain=authority.chain
        if account.address.lower()!=authority.merchant:
            raise ValueError("merchant signer does not match approved controller")
        if keccak(text=CREATE).hex()[:8]!=SELECTOR:
            raise ValueError("canonical invoice ABI mismatch")
        p=Path(directory)
        if not p.is_absolute() or p.is_symlink() or not p.is_dir() or stat.S_IMODE(p.stat().st_mode)!=0o700:
            raise ValueError("absolute independent 0700 owner state directory required")
        dbpath=p/"merchant-commands.sqlite3"
        fd=os.open(dbpath,os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
        try:
            st=os.fstat(fd)
            if not stat.S_ISREG(st.st_mode) or stat.S_IMODE(st.st_mode)!=0o600:
                raise ValueError("owner journal must be private")
        finally:os.close(fd)
        self.db=sqlite3.connect(dbpath,isolation_level=None,timeout=5)
        self.db.execute("PRAGMA synchronous=FULL")
        self.db.execute("PRAGMA journal_mode=DELETE")
        self.db.execute("CREATE TABLE IF NOT EXISTS binding(id INTEGER PRIMARY KEY CHECK(id=1), identity TEXT NOT NULL)")
        self.db.execute("CREATE TABLE IF NOT EXISTS commands(id TEXT PRIMARY KEY, digest TEXT NOT NULL, nonce INTEGER NOT NULL UNIQUE, raw TEXT NOT NULL, txhash TEXT NOT NULL)")
        identity=json.dumps([self.chain.config.chain_id,self.chain.config.genesis_hash,
                             authority.merchant,authority.merchant_id,authority.payout,
                             authority.pins["invoice"].address],separators=(",",":"))
        with self.transaction():
            self.db.execute("INSERT OR IGNORE INTO binding VALUES(1,?)",(identity,))
            if self.db.execute("SELECT identity FROM binding WHERE id=1").fetchone()[0]!=identity:
                raise ValueError("owner journal bound to different chain or merchant")

    @contextmanager
    def transaction(self):
        self.db.execute("BEGIN IMMEDIATE")
        try:
            yield
            self.db.execute("COMMIT")
        except BaseException:
            self.db.execute("ROLLBACK")
            raise

    def close(self):
        self.db.close()

    def _validate(self,body):
        if not isinstance(body,dict) or set(body)!={"commandId","descriptor"}:
            raise Denied("exact merchant command required")
        ref=hex_value(body["commandId"],32,nonzero=True)
        d=body["descriptor"]
        if not isinstance(d,dict) or set(d)!={"target","controller","value","calldata","invoiceId"}:
            raise Denied("exact descriptor required")
        if d["invoiceId"]!=ref or d["controller"]!=self.authority.merchant or d["value"]!="0":
            raise Denied("invoice/controller/value mismatch")
        raw=d["calldata"]
        if not isinstance(raw,str) or not re.fullmatch("0x"+SELECTOR+"[0-9a-f]{1024}",raw):
            raise Denied("only canonical invoice creation allowed")
        row=words("0x"+raw[10:],16)
        if row[0]!=ref[2:]:
            raise Denied("command identifier mismatch")
        amount,expiry=int(row[5],16),int(row[6],16)
        if not 0<amount<=self.limits.max_native_units or not 0<expiry<2**64-self.authority.refund_seconds:
            raise Denied("invoice amount/time outside approved bounds")
        block,stamp,_=self.authority._snapshot()
        assets=self.authority._merchant_terms(block,stamp)
        target=self.authority._component("invoice",block)
        expected=(ref[2:],self.authority.merchant_id[2:],address_arg(self.authority.merchant),ZERO,
                  CURRENCY_420,_word(amount),_word(expiry),_word(expiry+self.authority.refund_seconds),
                  ZERO,_word(1),ZERO,ZERO,assets,ZERO,ZERO,_word(1))
        if row!=expected or d["target"]!=target:
            raise Denied("unapproved canonical invoice terms")
        digest=sha256(json.dumps(d,sort_keys=True,separators=(",",":")).encode()).hexdigest()
        existing=self.chain._view(target,"cb802c8b",ref[2:],15,block)
        if existing!=tuple(ZERO for _ in range(15)) and existing!=row[1:]:
            raise Denied("existing invoice has conflicting immutable terms")
        return ref,d,digest,expiry,stamp,existing==row[1:]

    def _receipt(self,txhash):
        receipt=self.chain._rpc("eth_getTransactionReceipt",[txhash])
        if receipt is None:return None
        if (not isinstance(receipt,dict) or hex_value(receipt.get("transactionHash"),32)!=txhash
                or quantity(receipt.get("status")) not in (0,1)):
            raise ProviderUnavailable("invalid merchant transaction receipt")
        return receipt

    def _finalized_receipt(self,txhash):
        receipt=self._receipt(txhash)
        if receipt is None:return False
        block=self.chain._rpc("eth_getBlockByNumber",["finalized",False])
        height=quantity(receipt["blockNumber"])
        if height>quantity(block["number"]):return False
        canonical=self.chain._rpc("eth_getBlockByNumber",[hex(height),False])
        if canonical["hash"].lower()!=receipt["blockHash"].lower():
            raise ProviderUnavailable("noncanonical receipt")
        return True

    def issue(self,body):
        ref,d,digest,expiry,stamp,exists=self._validate(body)
        with self.transaction():
            prior=self.db.execute("SELECT digest,nonce,raw,txhash FROM commands WHERE id=?",(ref,)).fetchone()
            if prior is not None and prior[0]!=digest:
                raise Denied("command replay with altered terms")
            if exists:
                return {"accepted":True,"state":"FINALIZED"}
            if prior is None:
                now=int(self.chain.clock())
                if not now<expiry<=now+300 or expiry<=stamp:
                    raise Denied("invoice window expired or excessive")
                # Single dedicated controller; do not allocate a new nonce while
                # an earlier signed command is unresolved, even after a restart.
                last=self.db.execute("SELECT nonce,txhash FROM commands ORDER BY nonce DESC LIMIT 1").fetchone()
                if last and not self._finalized_receipt(last[1]):
                    raise ProviderUnavailable("earlier merchant command unresolved")
                nonce=quantity(self.chain._rpc("eth_getTransactionCount",[self.authority.merchant,"latest"]))
                pending=quantity(self.chain._rpc("eth_getTransactionCount",[self.authority.merchant,"pending"]))
                if pending!=nonce or nonce>=2**63 or (last and nonce<=last[0]):
                    raise ProviderUnavailable("dedicated merchant nonce unavailable")
                tx={"from":self.authority.merchant,"to":d["target"],"value":"0x0","data":d["calldata"]}
                gas=quantity(self.chain._rpc("eth_estimateGas",[tx]))
                gas=(gas*120+99)//100
                price=quantity(self.chain._rpc("eth_gasPrice",[]))
                if not 0<gas<=self.limits.max_gas or not 0<price<=self.limits.max_gas_price:
                    raise Denied("merchant gas limit exceeded")
                from eth_utils import to_checksum_address
                signed=self.account.sign_transaction({"chainId":self.chain.config.chain_id,
                    "nonce":nonce,"to":to_checksum_address(d["target"]),"value":0,
                    "data":d["calldata"],"gas":gas,"gasPrice":price})
                raw="0x"+bytes(signed.raw_transaction).hex()
                txhash="0x"+bytes(signed.hash).hex()
                self.db.execute("INSERT INTO commands VALUES(?,?,?,?,?)",(ref,digest,nonce,raw,txhash))
            else:
                _,nonce,raw,txhash=prior
        # COMMIT before network I/O. Even if the response is lost, the same
        # signed transaction (same nonce and hash) is the only permitted retry.
        receipt=self._receipt(txhash)
        if receipt is not None:
            if quantity(receipt["status"])!=1:
                raise ProviderUnavailable("merchant invoice transaction reverted")
            return {"accepted":True,"state":"AWAITING_FINALITY"}
        if self.chain._rpc("eth_getTransactionByHash",[txhash]) is None:
            if int(self.chain.clock())>=expiry:
                raise ProviderUnavailable("expired signed command requires operator reconciliation")
            result=self.chain._rpc("eth_sendRawTransaction",[raw])
            if hex_value(result,32)!=txhash:
                raise ProviderUnavailable("merchant broadcast identity mismatch")
        return {"accepted":True,"state":"SUBMITTED"}


def handler(executor,credential):
    if not isinstance(credential,str) or not re.fullmatch(r"[!-~]{32,4096}",credential):
        raise ValueError("independent merchant service credential required")
    class Handler(BaseHTTPRequestHandler):
        def log_message(self,*args):pass
        def setup(self):
            super().setup()
            self.connection.settimeout(10)
        def reply(self,status,data):
            raw=json.dumps(data,separators=(",",":")).encode()
            self.send_response(status)
            self.send_header("Content-Type","application/json")
            self.send_header("Cache-Control","no-store")
            self.send_header("Content-Length",str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)
        def do_POST(self):
            if self.path!=PATH:
                return self.reply(404,{"error":"not_found"})
            values=self.headers.get_all("Authorization") or []
            if len(values)!=1 or not hmac.compare_digest(values[0],"Bearer "+credential):
                return self.reply(403,{"error":"denied"})
            try:
                lengths=self.headers.get_all("Content-Length") or []
                if (len(lengths)!=1 or not re.fullmatch(r"[1-9][0-9]{0,4}",lengths[0])
                        or int(lengths[0])>8192 or self.headers.get("Transfer-Encoding")
                        or self.headers.get("Content-Type")!="application/json"):
                    raise Denied("invalid request framing")
                result=executor.issue(strict_object(self.rfile.read(int(lengths[0]))))
            except (Denied,ValueError,TypeError,KeyError):
                return self.reply(400,{"error":"invalid_command"})
            except (ProviderUnavailable,sqlite3.Error, OSError):
                return self.reply(503,{"error":"authority_unavailable"})
            return self.reply(200,result)
    return Handler


def main():
    import argparse
    from puffbuddies.integrations.configuration import load_configuration
    from puffbuddies.integrations.chain_reader import ContractPin
    from puffbuddies.integrations.subscription_pay import CanonicalSubscriptionPay
    parser=argparse.ArgumentParser()
    parser.add_argument("--config",required=True)
    parser.add_argument("--provider-config",required=True)
    parser.add_argument("--key-file",required=True)
    parser.add_argument("--state",required=True)
    parser.add_argument("--cert",required=True)
    parser.add_argument("--tls-key",required=True)
    parser.add_argument("--host",default="127.0.0.1")
    parser.add_argument("--port",type=int,default=9443)
    a=parser.parse_args()
    cfg=strict_object(Path(a.config).read_bytes())
    if set(cfg)!={"merchant_id","merchant","payout","pay_origin","pins","refund_seconds","limits"}:
        raise ValueError("exact owner configuration required")
    providers=load_configuration(a.provider_config)
    authority=CanonicalSubscriptionPay(providers,cfg["merchant_id"],cfg["merchant"],cfg["payout"],
        cfg["pay_origin"],{k:ContractPin(**v) for k,v in cfg["pins"].items()},None,PATH,cfg["refund_seconds"])
    account=Account.from_key(private_file(a.key_file).strip().decode("ascii"))
    executor=MerchantExecutor(authority,account,a.state,Limits(**cfg["limits"]))
    try:
        server=HTTPServer((a.host,a.port),handler(executor,os.environ["PB_MERCHANT_EXECUTION_CREDENTIAL"]))
        tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        tls.minimum_version=ssl.TLSVersion.TLSv1_2
        tls.load_cert_chain(a.cert,a.tls_key)
        server.socket=tls.wrap_socket(server.socket,server_side=True)
        with server:server.serve_forever()
    finally:executor.close()


if __name__=="__main__":main()
