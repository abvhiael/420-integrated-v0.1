# Gate A security assessment (internal AI-assisted, not independent certification)

Production release remains locked. No external repository disclosure or paid audit is authorized.

## Separate review tracks (source inspection, not independent reviewer sign-off)
- Cryptographic arithmetic: Python reference performs variable-time secret scalar operations. HIGH; open pending a concrete constant-time native backend and interoperability qualification.
- Custody and recovery: stage encrypted records before witness CAS; recover only the authoritative digest. Qualification tests inject failures before/after CAS. HIGH; operational separate backup domain and key custody remain open.
- Transport and consensus: mTLS policy enforced, application signatures mandatory. HIGH; end-to-end encrypted share delivery, transcript recovery, and actual multi-host qualification remain open.
- Authorization: dual signature bundle bound to EVM digest; explicit custody request gate added. HIGH; live chain adapter, trust root provisioning and backend integration remain open.

No claim that all high findings are resolved. No testnet or production keys may be fabricated from fixtures. Gate A requires passing exact-head tests, genuine owner approval and retained evidence. Gate B remains disabled.
