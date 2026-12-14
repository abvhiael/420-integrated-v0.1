# BNB-R15 communication authority boundary

BnB owns booking context and current participant eligibility, not Messenger endpoint keys, consent, blocks, encrypted envelope sequencing or delivery receipts. The participant-scoped messenger authorization endpoint returns context and peer subject only; it is not a capability grant. Canonical Wallet authorization and Messenger conversation acceptance are separately required. No delegated property manager receives peer context. Current controller and active account checks apply. Production legacy plaintext endpoints fail closed.

420Notifications owns consent and private delivery; the current native API is scoped to 420Bet and must not be impersonated by BnB. 420Mail owns verified recipient routing and delivery. Neither service may receive message plaintext, private addresses, financial details, credentials or identity documents. Indexer and analytics must not receive private communication context.

This is an incremental boundary implementation, not full R15 acceptance. Actual encrypted client transport, device lifecycle, signed receipt reconciliation, Notifications and Mail adapters, retention/recovery, browser integration and integrated qualification remain open.
