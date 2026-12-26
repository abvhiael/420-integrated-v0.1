# HSM-R15 — exact candidate unified qualification
Priority P0; baseline 0b3803a73eb67e8cc1eadffe29426e7c311f2585. Status: qualification reconciled; effective closure on verified authorized merge.

Historical COM-7 counts remain historical only. The R01 disposition is not a waiver of HSM-AUD-015. Re-read the R02–R14 tracked manifests and actual ZIP bytes, validate SHA256/CRC, bind accepted execution records to their actual source commit, and reuse individual positive assertions only after a selected source/dependency comparison. Preserve failures and narrowly scoped dispositions. The qualification plan lists every selected source assertion, retained execution line or required replacement group, with exact dependency path inventory. The historical assertion map separately tracks every COM-T01–T16 observed needle and leaves semantic replacements unresolved until independently reviewed. No repository-wide Foundry or unrelated SDK/Indexer tests.

| Required coverage | Exact qualification disposition |
| --- | --- |
| Foundry / local EVM | Market, Pay and directly affected Arbitration tests; retained exact import-closure PASS or missing-test isolated compiler and execution. HSMR06MarketRemedy covers order/payment/dispute/appeal and independently funded Pay remedy; R05 funded refunds and R03 reservation conservation. |
| Service and SDK | Direct service, authorization, SQLite and business logic, Commerce SDK signed requests; test-title and source-closure reuse or scoped replacement. ABI checks bind source and previously compiled results or compile only missing consumed ABI. |
| Indexer | Actual Commerce worker, projection, event envelope, replay, finality, reconstruction and recovery; directly consumed Indexer interfaces only. |
| Chromium | Actual Pages function to authenticated local HTTP backend, signed SDK and file-backed SQLite; synthetic Wallet/RPC. Merchant builder, customer interrupted checkout and merchant order lifecycle. |
| Responsive / accessibility | Desktop 1280, tablet 768, mobile 320; WCAG axe including contrast, horizontal overflow, keyboard and decoded transaction review. |
| Capacity | 24 independent buyers and 4 merchants, distinct order intents and duplicate retry/tenant rejection; authoritative inventory reservation conservation in local EVM evidence. No distributed or production throughput claim. |
| Recovery / deployment | R12 and R14 archives, current changed source checks and native-payment manifest regression. Both independently approved public/private manifests must agree on the approved asset policy; absent policy remains disabled. |
| Security | R13 actual adversarial and dependency results subject to source/lockfile applicability; scoped replacement for changed deployment validator and new proxy test. No external security signoff. |

The unified campaign runs on an exact branch and workflow path, with no pull request until accepted evidence is archived. Only necessary replacement work is selected. A nonzero test/compile result is a failure, never a historical PASS. Local fixture chain/RPC is not a live deployment claim. HSM-R16 freeze remains separate.

## Final reconciliation

Exact candidate 51c2b6a69523179495f4d602facc576b04caf59b. 62 targeted Foundry tests plus one compiled ABI test, 224 Node tests, 29 browser scenarios, 77 post-remediation Indexer tests; zero remaining dependency or secret findings. All 48 historical assertions verified (30 retained, 18 replaced). Original failed workflow conclusions are preserved. See qualification/hsm-r15/FINAL-RECONCILIATION.json and HSM-AUD-015.json. No live-chain, deployment or external-review claim.
