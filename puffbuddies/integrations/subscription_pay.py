"""Canonical finalized Pay reads, merchant invoice descriptor and hosted checkout.

The independently configured merchant execution owner must actually authorize and
publish its own transaction. An HTTP acknowledgement never establishes an invoice.
No profile, payer or dating data is sent to the merchant execution owner.
"""
from dataclasses import dataclass
from urllib.parse import urlencode
from puffbuddies.domain.subscription_billing import InvoiceObservation, NATIVE_ASSET
from puffbuddies.domain.premium_entitlements import PaymentSettlementSnapshot, PayStatus
from puffbuddies.integrations.chain_reader import (
    address, address_arg, boolean, PAYMENT_COMPONENT, ContractPin,
)
from puffbuddies.integrations.native_transport import ProviderUnavailable, hex_value, ProviderOrigin

ZERO="0"*64
COMPONENTS={
    "invoice":"f5719219e02a73e26a4612da4b909f694584d4bf7dd5f0ff94abd6e4bc7fafc8",
    "merchant":"c9132c8a09f23292d3ef957708d237a510c2ee3def51f5f14a73518235363b8b",
    "native_quote":"9cea8fb254c22449d2cc1e6ebed979f54b8d6484a0460aa9fa9e6cba7c23d476",
    "payment":PAYMENT_COMPONENT,
}
CURRENCY_420="343230"+"0"*58


def _word(n):
    if type(n) is not int or not 0<=n<2**256:raise ProviderUnavailable("invalid invoice amount/time")
    return f"{n:064x}"


@dataclass(frozen=True)
class CanonicalSubscriptionPay:
    providers: object
    merchant_id: str
    merchant: str
    payout: str
    pay_origin: str
    pins: dict
    execution: object
    execution_path: str
    refund_seconds: int

    def __post_init__(self):
        for value,size in ((self.merchant_id,32),(self.merchant,20),(self.payout,20)):
            if hex_value(value,size,nonzero=True)!=value:
                raise ValueError("canonical lower-case approved merchant identity required")
        if ProviderOrigin(self.pay_origin).url.endswith("/"):
            raise ValueError("canonical hosted checkout root origin required")
        if set(self.pins)!={"invoice","merchant","native_quote"} or any(not isinstance(v,ContractPin) for v in self.pins.values()):
            raise ValueError("approved canonical Pay component pins required")
        if type(self.refund_seconds) is not int or not 0<=self.refund_seconds<=90*86400:
            raise ValueError("explicit bounded merchant refund window required")

    @property
    def chain(self):return self.providers.chain

    def _component(self,key,block):
        c=self.chain
        pin=c.config.components.get("payment") if key=="payment" else self.pins[key]
        if pin is None:raise ProviderUnavailable("payment component unconfigured")
        target=address(c._view(c.config.registry.address,"5c23bdf5",COMPONENTS[key],1,block)[0])
        digest="0x"+c._view(c.config.registry.address,"965f13ab",COMPONENTS[key],1,block)[0]
        if target!=pin.address.lower() or digest!=pin.code_hash.lower():
            raise ProviderUnavailable("Pay component release mismatch")
        c._check_code(pin,block)
        return target

    def _snapshot(self):
        block,stamp=self.chain.finalized()
        service=self.chain._service("420Pay",block,stamp)
        return block,stamp,service

    def _merchant_terms(self,block,stamp):
        c=self.chain
        registry=self._component("merchant",block)
        row=c._view(registry,"20003022",self.merchant_id[2:],6,block)
        if address(row[0])!=self.merchant or not boolean(row[4]):
            raise ProviderUnavailable("approved active merchant required")
        version=int(row[5],16)
        if not 0<version<2**32:
            raise ProviderUnavailable("canonical payout version unavailable")
        try:
            payout=c._view(registry,"10a76eda",self.merchant_id[2:],3,block)
        except ProviderUnavailable:
            # Reproduce MerchantRegistry420.currentPayout's descending active
            # profile search at the SAME finalized hash and its verified timestamp.
            # Some historical RPC execution environments revert for the
            # timestamp-dependent helper while the canonical getters remain
            # available. Never use latest state or a local wall-clock fallback.
            payout=None
            for v in range(version,max(0,version-64),-1):
                primary,activates,plan,active=c._view(registry,"8cfecbee",
                    self.merchant_id[2:]+_word(v),4,block)
                at=int(activates,16)
                if at>=2**64:
                    raise ProviderUnavailable("invalid canonical payout activation")
                if boolean(active) and at<=stamp:
                    payout=(primary,_word(v),plan)
                    break
            if payout is None:
                raise ProviderUnavailable("no active finalized payout within approved search bound")
        if (address(payout[0])!=self.payout or not 0<int(payout[1],16)<=version
                or payout[2]!=ZERO):
            raise ProviderUnavailable("approved active merchant and single payout required")
        source=self._component("native_quote",block)
        assets=c._view(source,"e7eceeea","",1,block)[0]
        if assets==ZERO:raise ProviderUnavailable("native asset policy unavailable")
        return assets

    def ready(self):
        block,stamp,_=self._snapshot()
        self._merchant_terms(block,stamp)
        self._component("invoice",block)
        self._component("payment",block)
        return True

    def payer(self,session,profile):
        return self.providers.payment_account(session,profile)

    def read(self,invoice_ref):
        ref=hex_value(invoice_ref,32,nonzero=True)
        block,stamp,service=self._snapshot()
        c=self.chain
        target=self._component("invoice",block)
        assets=self._merchant_terms(block,stamp)
        row=c._view(target,"cb802c8b",ref[2:],15,block)
        if all(w==ZERO for w in row):
            return InvoiceObservation(stamp,None,None,False,None)
        amount,expires,refund=(int(row[i],16) for i in (4,5,6))
        if (row[0]!=self.merchant_id[2:] or address(row[1])!=self.merchant or row[2]!=ZERO
                or row[3]!=CURRENCY_420 or amount<=0 or not 0<expires<2**64
                or refund!=expires+self.refund_seconds or int(row[7],16)!=0
                or int(row[8],16)!=1 or boolean(row[9]) or int(row[10],16)!=0
                or row[11]!=assets or row[12]!=ZERO or row[13]!=ZERO or not boolean(row[14])):
            raise ProviderUnavailable("canonical subscription invoice terms mismatch")
        closed=boolean(c._view(target,"40aa1f40",ref[2:],1,block)[0])
        payment_registry=self._component("payment",block)
        payment_id=c._view(payment_registry,"4ae4f1c6",ref[2:],1,block)[0]
        payment=None
        if payment_id!=ZERO:
            p=c._view(payment_registry,"e66eefc8",payment_id,13,block)
            if (p[0]!=ref[2:] or address(p[2])!=self.merchant or address(p[3])!=NATIVE_ASSET
                    or int(p[4],16)!=amount or address(p[5])!=NATIVE_ASSET or int(p[6],16)!=amount
                    or int(p[10],16)!=0 or not closed):
                raise ProviderUnavailable("canonical native checkout payment mismatch")
            status=PayStatus.from_contract_status(int(p[12],16))
            if status is PayStatus.NONE:raise ProviderUnavailable("invalid canonical payment mapping")
            payment=PaymentSettlementSnapshot("0x"+payment_id,ref,address(p[1]),address(p[2]),
                address(p[5]),int(p[6],16),int(p[11],16),status,str(service.version),stamp)
        return InvoiceObservation(stamp,amount,expires,closed,payment)

    def issue(self,invoice_ref,amount,expires):
        ref=hex_value(invoice_ref,32,nonzero=True)
        now=int(self.chain.clock())
        if not now<expires<=now+300 or amount<=0:
            raise ProviderUnavailable("invalid locked subscription invoice deadline")
        block,stamp,_=self._snapshot()
        assets=self._merchant_terms(block,stamp)
        target=self._component("invoice",block)
        # InvoiceRegistry420.createMerchantInvoice: SINGLE_USE, FINALIZED,
        # native 420, no metadata, tips, partial payment, or split settlement.
        calldata="0x0219a633"+ref[2:]+self.merchant_id[2:]+address_arg(self.merchant)+ZERO+CURRENCY_420+_word(amount)+_word(expires)+_word(expires+self.refund_seconds)+ZERO+_word(1)+ZERO+ZERO+assets+ZERO+ZERO+_word(1)
        descriptor={"target":target,"controller":self.merchant,"value":"0","calldata":calldata,"invoiceId":ref}
        # Same command ID on interruption. Executor owns nonce/signing deduplication.
        self.execution.request("POST",self.execution_path,{"commandId":ref,"descriptor":descriptor})
        # The caller independently reads finalized canonical invoice state.

    def hosted_checkout(self,invoice_ref):
        ref=hex_value(invoice_ref,32,nonzero=True)
        return self.pay_origin+"/#pay?"+urlencode({"v":"1","chain":str(self.chain.config.chain_id),
            "kind":"invoice","id":ref})
