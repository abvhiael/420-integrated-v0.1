"""Exact HSM-R05 evidence reuse. Reject any unqualified changes on the closeout event."""
import hashlib,json,os,pathlib,re,subprocess,zipfile
CANDIDATE='c14b7c3710b60c6f2b28584e9156bb4f6bc08314'
ALLOWED=set([".github/workflows/hsm-r05-archive.yml",".github/workflows/hsm-r05-closeout-preflight.yml",".github/workflows/hsm-r05-dependency-corrective.yml",".github/workflows/hsm-r05-refunds.yml","commerce/README.md","commerce/qualification/hsm-r05-abi.mjs","commerce/sql/007-refund-reconciliation.sql","commerce/src/authority.mjs","commerce/src/database.mjs","commerce/src/refund.mjs","commerce/src/service.mjs","commerce/test/com6-merchant-operations.test.mjs","commerce/test/hsm-r05-refund.test.mjs","commerce/test/service.test.mjs","commerce/web/README.md","commerce/web/core/wallet.js","commerce/web/merchant-refund.js","commerce/web/native-pay.js","commerce/web/operations.js","commerce/web/package-lock.json","commerce/web/package.json","commerce/web/public-core.js","commerce/web/public.css","commerce/web/public.js","commerce/web/test/browser-r05.mjs","commerce/web/test/merchant-refund.test.mjs","contracts/test/HSMR05RefundRecovery.t.sol","scripts/commerce/qualify-hsm-r05-abi.py","scripts/commerce/qualify-hsm-r05.py",".github/workflows/resource-protocol-audit.yml",".github/workflows/resource-8a8-capacity-manifest.yml",".github/workflows/420bet-dice-level1.yml",".github/workflows/420bet-poker-ws7-consolidated-adversarial.yml",".github/workflows/contracts-hardening.yml",".github/workflows/420arbitration-consumers.yml",".github/workflows/420arbitration-pre10-whole-stack.yml",".github/workflows/pay-ecosystem.yml",".github/workflows/commerce-security-readiness.yml","scripts/commerce/verify-hsm-r05-closeout.py",".github/workflows/hsm-r05-closeout-scope.yml",".github/workflows/hsm-r05-final-archive.yml","docs/commerce/HSM-ACCEPTANCE.json","docs/commerce/HIGH-STREET-PRE-TESTNET-ROADMAP.md","docs/commerce/HSM-R05-REFUNDS.md"])
OWNERS={"resource-protocol-audit.yml":["dependency-scope"],"resource-8a8-capacity-manifest.yml":["dependency-scope"],"420bet-dice-level1.yml":["content-scope"],"420bet-poker-ws7-consolidated-adversarial.yml":["content-scope"],"contracts-hardening.yml":["hardening"],"420arbitration-consumers.yml":["commerce","launchpad"],"420arbitration-pre10-whole-stack.yml":["full-browser-local-evm","indexer-api-reorg","consumer-remedy-accounting","wallet-session-privacy"],"pay-ecosystem.yml":["ecosystem"],"commerce-security-readiness.yml":["scope","repository-readiness"]}
GATE="  hsm-r05-scope:\n    if: (github.event_name == 'pull_request' && github.head_ref == 'implementation/hsm-r05-refunds') || (github.event_name == 'push' && github.ref == 'refs/heads/main' && contains(github.event.head_commit.message, 'HSM-R05'))\n    permissions:\n      contents: read\n    uses: ./.github/workflows/hsm-r05-closeout-scope.yml\n"
DOC_LINKS={"docs/BONG-GOGGLES-CLASSICS-ROADMAP.md":["qualification/mj3/FINAL-ACCEPTANCE.json"],"docs/games/classics/MJ-2-TABLETOP.md":["qualification/mj2/LOCAL.json"],"docs/games/classics/MJ-3-RULES-ENGINE.md":["qualification/mj3-1/FINAL-FREEZE.json","qualification/mj3-2/FINAL-ACCEPTANCE.json","qualification/mj3-3/FINAL-ACCEPTANCE.json","qualification/mj3-4/FINAL-ACCEPTANCE.json","qualification/mj3-5/FINAL-ACCEPTANCE.json","qualification/mj3-6/FINAL-ACCEPTANCE.json","qualification/mj3-7/FINAL-ACCEPTANCE.json","qualification/mj3-8/FINAL-ACCEPTANCE.json","qualification/mj3-9/FINAL-ACCEPTANCE.json","qualification/mj3/FINAL-ACCEPTANCE.json"],"docs/games/classics/MJ-3.1-RULESET.md":["qualification/mj3-1/FINAL-FREEZE.json"],"docs/shutterbud/SB-09-ECONOMICS.md":["shutterbud/integrations/economics/economic-specification.json","shutterbud/integrations/economics/audit.json","shutterbud/integrations/economics/contract-interfaces.json","shutterbud/integrations/economics/adversarial-matrix.json"],"docs/smoke-signals/SMOKESIGNALS-ECONOMICS.md":["smoke-signals/integrations/economics/audit.json"]}
DOC_PIN="f905cdd188c816cb21c2cf44e340cfe6a993f850"
DOC_PREFIX="https://github.com/abvhiael/420-integrated-v0.1/blob/f905cdd188c816cb21c2cf44e340cfe6a993f850/"
SB_DESCRIPTOR="contracts/src/shutterbud/ShutterBudApplication420.sol"
SB_BLOB="a66b001c44fb535bf5e914541897350cb6555b32"
DOC_LINKS.update({"docs/games/classics/SP-10-PRODUCTION.md":["qualification/sp10/corrective/PUBLIC.json"],"docs/shutterbud/SHUTTERBUD-ACCEPTANCE-REGISTER.md":["qualification/sb17/inventory.json"]})
DOC_NEW_PIN="43d55aa42f595ba743a4a8061cde0ef1ff085d76"
DOC_NEW_TARGETS=["qualification/sp10/corrective/PUBLIC.json","qualification/sb17/inventory.json"]
ALLOWED.update(DOC_LINKS)
ROOT=pathlib.Path('qualification/hsm-r05')
def git(*a):return subprocess.check_output(['git',*a],text=True).strip()
def sha(b):return hashlib.sha256(b).hexdigest()
head,base=os.environ['HEAD'],os.environ['BASE']
assert re.fullmatch(r'[0-9a-f]{40}',head) and re.fullmatch(r'[0-9a-f]{40}',base)
assert git('rev-parse','HEAD')==head
anchor=git('merge-base',base,head) if os.environ['EVENT']=='pull_request' else base
changes=set(git('diff','--name-only',anchor,head).splitlines())
assert {'commerce/sql/007-refund-reconciliation.sql','contracts/test/HSMR05RefundRecovery.t.sol'}<=changes
assert all(p in ALLOWED or p.startswith('qualification/hsm-r05/') for p in changes),sorted(changes-ALLOWED)
# The only concurrent contract addition is the already-merged immutable SB-17 descriptor.
# Assert its exact blob identity and presence in the event base; no HSM dependency changes allowed.
assert SB_DESCRIPTOR not in changes
assert git('rev-parse',anchor+':'+SB_DESCRIPTOR)==SB_BLOB
assert git('rev-parse',head+':'+SB_DESCRIPTOR)==SB_BLOB
git('diff','--exit-code',CANDIDATE,head,'--','commerce','contracts','packages/420-sdk','scripts/commerce',':(exclude)scripts/commerce/verify-hsm-r05-closeout.py',':(exclude)'+SB_DESCRIPTOR)
assert set(DOC_LINKS)<=changes
assert sum(map(len,DOC_LINKS.values()))==20
for p,targets in DOC_LINKS.items():
    expected=subprocess.check_output(['git','show',anchor+':'+p],text=True)
    relative='../'*p.count('/')
    for t in targets:
        pin=DOC_NEW_PIN if t in DOC_NEW_TARGETS else DOC_PIN
        prefix=DOC_PREFIX.replace(DOC_PIN,pin)
        assert git('cat-file','-t',pin+':'+t)=='blob',t
        old=']('+relative+t+')'
        assert expected.count(old)==1,(p,t)
        expected=expected.replace(old,']('+prefix+t+')')
    assert pathlib.Path(p).read_text()==expected,p

for name,jobs in OWNERS.items():
    p='.github/workflows/'+name
    original=subprocess.check_output(['git','show',anchor+':'+p],text=True)
    expected=original.replace('\njobs:\n','\njobs:\n'+GATE,1)
    assert expected!=original,p
    for j in jobs:
        pat=r'(\n  '+re.escape(j)+r':\n    needs: \[)([^\n]+)(\]\n    if: )([^\n]+)'
        expected,n=re.subn(pat,lambda m:m[1]+m[2]+', hsm-r05-scope'+m[3]+"always() && !failure() && !cancelled() && needs.hsm-r05-scope.outputs.isolated != 'true' && ("+m[4]+")",expected)
        assert n==1,(p,j)
    assert pathlib.Path(p).read_text()==expected,p
manifest=dict((n,h) for h,n in (line.split('  ',1) for line in (ROOT/'SHA256SUMS').read_text().splitlines()))
assert set(manifest)=={str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file() and p.name!='SHA256SUMS'}
for n,h in manifest.items():assert sha((ROOT/n).read_bytes())==h,n
records=json.loads((ROOT/'CI-ACCOUNTABILITY.json').read_text())['records']
assert len(records)==11
for r in records:
    d=ROOT/str(r['run'])/r['name']
    assert sha((d/'original.zip').read_bytes())==r['sha256']
    with zipfile.ZipFile(d/'original.zip') as z:
        assert z.testzip() is None
        assert {i.filename:sha(z.read(i.filename)) for i in z.infolist() if not i.is_dir()}==json.loads((d/'member-sha256.json').read_text())
for rid,aid,digest in [(51696662967,17813298943,'36a25b16e73682354b1e6a6c3c1e256202e718179a993b51c932196a3803d131'),(51697133011,17813182410,'12ce6e3883fc68b70529d95e2eb91946b8f32394728701ab28fdc42b0ba7bc51')]:
    r=next(r for r in records if r['run']==rid)
    assert r['artifact']==aid and r['sha256']==digest and r['conclusion']=='success'
    with zipfile.ZipFile(ROOT/str(rid)/r['name']/'original.zip') as z:
        assert z.read('qualified-candidate.txt').decode().strip()==CANDIDATE
reg=json.loads(pathlib.Path('docs/commerce/HSM-ACCEPTANCE.json').read_text())
m=next(m for m in reg['milestones'] if m['id']=='HSM-R05')
assert m['status']=='CLOSED_ON_VERIFIED_MERGE' and m['qualified_sha']==CANDIDATE
assert m['archive']=='qualification/hsm-r05/'
assert next(f for f in reg['findings'] if f['id']=='HSM-AUD-011')['status']=='CONFIRMED_SOURCE_RISK'
print('Exact HSM-R05 candidate, scheduling delta, all 11 evidence ZIPs and acceptance verified.')
with open(os.environ['GITHUB_OUTPUT'],'a') as f:f.write('isolated=true\n')
