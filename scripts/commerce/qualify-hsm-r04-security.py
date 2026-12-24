#!/usr/bin/env python3
"""Run only new callback tests and reconcile each original high severity diagnostic."""
import pathlib,re,shutil,subprocess,tempfile,json,os,collections
root=pathlib.Path.cwd()
contracts=root/'contracts'
out=root/'artifacts/hsm-r04-security'
out.mkdir(parents=True,exist_ok=True)
def stage(entries,target):
    files=set()
    def include(p):
        p=p.resolve();p.relative_to(contracts)
        if p in files:return
        files.add(p)
        for i in re.findall(r'import\s+(?:[^;]*?from\s+)?["\']([^"\']+)["\']\s*;',p.read_text()):include(p.parent/i)
    for entry in entries:include(contracts/entry)
    shutil.copy2(contracts/'foundry.toml',target/'foundry.toml')
    for p in files:
        d=target/p.relative_to(contracts);d.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(p,d)
    return files
with tempfile.TemporaryDirectory(prefix='hsm-r04-callback-') as temp:
    target=pathlib.Path(temp)
    stage(['test/HSMR04CallbackSecurity.t.sol'],target)
    r=subprocess.run(['forge','test','--match-contract','^HSMR04CallbackSecurityTest$','--match-test','^testHSMR04Callback','-vv'],cwd=target,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
    print(r.stdout,flush=True)
    assert r.returncode==0 and '3 tests passed, 0 failed, 0 skipped' in r.stdout
core=['src/market/OrderRegistry420.sol','src/market/MarketPaySettlementAdapter420.sol','src/pay/InvoiceRegistry420.sol','src/pay/PaymentRegistry420.sol','src/pay/PaymentRouter420.sol','src/pay/CanonicalPayQuote420.sol']
with tempfile.TemporaryDirectory(prefix='hsm-r04-static-') as temp:
    target=pathlib.Path(temp);stage(core,target);(target/'test').mkdir(exist_ok=True)
    subprocess.run(['slither','.','--exclude-dependencies','--json',str(out/'slither.json')],cwd=target)
    report=json.loads((out/'slither.json').read_text())
    assert report['success'] is True
    high=[x for x in report['results']['detectors'] if x['impact']=='High']
    # Pin exact diagnostic classes and function locations; no new high diagnostic
    # can enter the reviewed set. Runtime source identity is enforced by workflow.
    rationale={
      ('arbitrary-send-erc20','SettlementRouter420.executeDirectTokenSplit'):'Only bound PaymentRouter may call. Public router verifies msg.sender == payer; token allowance and exact deltas are enforced. Callback test verifies unauthorized payer and nested settlement denial.',
      ('arbitrary-send-eth','RefundManager420._deliver'):'Private delivery helper; both callers bind the original payer and authorized amount to canonical Pay accounting. Merchant caller is authenticated; governance escrow is funded, debited and checked before delivery.',
      ('reentrancy-eth','PaymentRouter420.payNativeInvoice'):'The only reported post-call storage write is clearing checkoutEntered. All three checkout paths check/set that lock before calling out. Nonce, invoice and replay effects precede payout. Callback qualification and prior reverting payout tests verify protection.',
      ('reentrancy-eth','PaymentRouter420.payNativeInvoiceWithPolicy'):'Same checkout lock covers principal and tip; previous policy checkout rollback and replay tests passed.',
      ('reentrancy-balance','RefundManager420._deliver'):'Private helper called only from refundNonReentrant entrypoints. Exact source and recipient balance delta checks are intentional. Callback test verifies nested refund rejected and accounting preserved.',
      ('reentrancy-balance','RefundManager420.cancelAuthorizedRefundFunding'):'refundNonReentrant; escrow debited before transfer, recipient and contract deltas must match. Callback test verifies unwind accounting.',
      ('reentrancy-balance','RefundManager420.fundAuthorizedRefund'):'refundNonReentrant; authorization cap and escrow recorded before transfer; exact funding delta required. Callback test verifies nested funding rejection.',
      ('reentrancy-balance','RefundManager420.payMerchantRefund'):'refundNonReentrant; merchant identity and invoice window, canonical accounting and exact transfer delta. Existing merchant refund regression proves delivery and replay rejection.',
      ('reentrancy-balance','SettlementRouter420.executeDirectTokenSplit'):'nonReentrant; canonical asset, authorized router, payment replay consumed and exact funding delta checked. Callback test verifies nested split rejection.',
      ('reentrancy-balance','SettlementRouter420._distributeToken'):'Private helper reachable only through nonReentrant direct/held split paths; exact recipient and residual deltas verified. Callback and retained split regressions prove conservation.'
    }
    expected=collections.Counter({
      ('arbitrary-send-erc20','SettlementRouter420.executeDirectTokenSplit'):1,
      ('arbitrary-send-eth','RefundManager420._deliver'):1,
      ('reentrancy-eth','PaymentRouter420.payNativeInvoice'):1,
      ('reentrancy-eth','PaymentRouter420.payNativeInvoiceWithPolicy'):1,
      ('reentrancy-balance','RefundManager420._deliver'):2,
      ('reentrancy-balance','RefundManager420.cancelAuthorizedRefundFunding'):2,
      ('reentrancy-balance','RefundManager420.fundAuthorizedRefund'):1,
      ('reentrancy-balance','RefundManager420.payMerchantRefund'):1,
      ('reentrancy-balance','SettlementRouter420.executeDirectTokenSplit'):1,
      ('reentrancy-balance','SettlementRouter420._distributeToken'):2
    })
    actual=collections.Counter()
    entries=[]
    for x in high:
        match=re.search(r'(\w+420\.\w+)\(',x['description'])
        assert match,x['description']
        key=(x['check'],match.group(1));actual[key]+=1
        entries.append({'id':x['id'],'detector':key[0],'function':key[1],'description':x['description'],'review':rationale.get(key,'UNRESOLVED')})
    print('High findings by exact detector/function:',dict(actual),flush=True)
    (out/'high-review.json').write_text(json.dumps(entries,indent=2)+'\n')
    assert actual==expected,(actual,expected)
    print('All 13 original high diagnostics explicitly classified; zero unreviewed high diagnostics. Raw findings retained.',flush=True)
