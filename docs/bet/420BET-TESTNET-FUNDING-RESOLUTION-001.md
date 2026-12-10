# 420Bet Testnet Funding Authorization — Resolution 001

Status: project-owner policy approved on 2026-12-09; independent operational approval, technical qualification, and live execution remain pending.

The project owner approves a cumulative allocation of 1,000,000 native testnet $420 (18 decimals) exclusively for controlled 420Bet testnet qualification, with an initial tranche of 100,000 $420 and subsequent governed tranches within the remaining 900,000 $420 ceiling.

- Asset representation: native only; Wrapped420 is not authorized by this resolution.
- Chain: official 420Integrated testnet; candidate chain ID 420 is subject to final preflight freeze. Exact genesis identity and finalized deployment addresses are not yet established by this resolution.
- Source: dedicated testnet treasury.
- Destination: canonical testnet 420Bet BankrollVault.
- Funding beneficiary: dedicated test funding authority contract holding LP shares.
- Refund beneficiary: designated testnet treasury.
- Governance approver, funding executor and custody authority must be three distinct authorized accounts. The adapter enforces vault-scoped BET_TEST_FUNDING_APPROVE, BET_TEST_FUNDING_EXECUTE and BET_TEST_FUNDING_REFUND capabilities respectively. Refunds remain directed to the approved treasury; revocation of funding does not revoke custody refund access. Live grants and exact reserve/exposure parameters must be bound in operational approval; qualification fixture limits are not live policy.
- Cumulative funding is not replenished by refunds.
- Base-unit cap: 1000000000000000000000000.
- Base-unit initial tranche: 100000000000000000000000.
- No mainnet assets, real-world monetary funds, production wagering or Genesis capitalization authority is granted. The separate Genesis capitalization policy remains unchanged.

The owner approval is a project policy decision, not a governance transaction or independent operational sign-off. Before any live transfer, bind the exact canonical network/genesis, asset, source, vault, beneficiaries, approval reference and scoped capabilities; obtain independent operational approval; pass affected qualification; and verify actual funding/refund receipts. Unknown addresses must not be substituted with fixtures in operational records. No live funding is authorized on an unverified network.

Qualification must exercise wrong asset, precision, source, destination, beneficiary, cumulative cap and replay rejection, legitimate funding/refund, and separation from Genesis capitalization. This record does not assert that implementation or qualification has passed.
