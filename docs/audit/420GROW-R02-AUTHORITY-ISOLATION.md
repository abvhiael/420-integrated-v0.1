# GROW-R02 — Protocol contracts and authority isolation

**Status:** implementation in progress; qualification required. **Decision retained:** CONSUMER_ONLY / NO_NEW_PROTOCOL_SERVICE_ID and NO_GROW_AUTHORITY_BEARING_CONTRACT_REQUIRED.

Grow has no protocol ID, no deployed contract, no ABI client or chain transaction authority. The public directory reads only GEN-SVC-2 Places and presents upstream Registry references as provenance, never ownership or verification. The private HTTPS dashboard mounts only application-local SQL actions. Membership OWNER is a tenant role, not a blockchain owner, token entitlement, Wallet capability or settlement authorization. Inventory transfer and export remain private records, not asset transfers, title claims or legal certification.

## Corrective implementation

- The private HTTP adapter independently enforces the ten local operation names; rejects unsupported actions even in overbroad session grants, invalid/expired sessions, trailing JSON and unknown authority-bearing fields. Existing SQL authorization remains in force.
- Notification dispatch revalidates the event kind after persistence and before adapter invocation; queue acceptance is not public publication or payment.
- Advisory projection must match its source kind and use finite, explicitly allowed plant states or telemetry metric/unit pairs. Free-form values and mixed/private metadata are rejected before provider invocation.
- Browser-private transport rejects unsupported path, operation and payload fields before fetch; public discovery remains anonymous read-only; 420ID remains display-only.
- `scripts/grow-authority/verify.py` checks frozen Genesis inventories, Registry address and ABI/interface correspondence, Wallet marker and service IDs, actual Go dependency closure and separation of public/private executables. It does not qualify unrelated Solidity or deploy contracts.

## Qualification boundary

Run only directly affected Go interface and negative tests, private-dashboard PostgreSQL integration where needed, and targeted browser-client tests. Preserve R01 evidence and historical decision checks. No new protocol, address, payment, chain deployment or public data sharing is authorized. Live adapter and testnet acceptance remain separate milestones.
