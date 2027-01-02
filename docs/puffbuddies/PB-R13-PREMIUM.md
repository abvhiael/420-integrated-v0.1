# PB-R13 — 420Pay and premium entitlement integration

Status: approved subscription catalogue and local checkout/lifecycle/Wallet qualification PASS; actual PostgreSQL 16 partition and executable runtime qualification PASS. Live deployment requirements explicitly deferred to PB-17 by owner direction on 2027-01-01. Independent merchant executor and actual local canonical Pay qualification PASS; COMPLETE (pre-testnet).

## Approved catalogue

USD-denominated, payable exclusively in equivalent native $420 (18-decimal base units). No individually sold features.

| Tier | USD per 30-day term | Paid entitlements |
|---|---:|---|
| Free | 0.00 | None; all core and safety controls remain free |
| Plus | 3.99 | ADVANCED_FILTERS, LIKED_YOU, UNDO_REWIND |
| Premium | 5.99 | All Plus features, INCOGNITO, PROFILE_CUSTOMIZATION, COSMETIC |

No boosts, paid consent, paid matching, safety bypass, paid messaging permission, or travel/passport offer is introduced. Existing PB-10 scope and policies remain authoritative.

## Executable implementation

- `domain/subscriptions.py`: immutable approved catalogue, integer USD cents and rounded-up native base units. Current Oracle observations must be positive and fresh; the displayed estimate expires no later than the canonical 42-second quote interval.
- `integrations/subscription_oracle.py`: Registry-pinned canonical 420Oracle router, approved feed ID, release revision, runtime and code-hash verification at a finalized block. Missing or stale price disables new purchase selection; an already locked quote remains recoverable.
- `domain/subscription_billing.py`: a private, versioned operation and term record; one active or pending period; exact locked invoice amount for up to 300 seconds; opaque HMAC-derived invoice ID from a stable independent operator key and random operation nonce; no stored payment, invoice, wallet, receipt, or transaction reference. The term is anchored to the durable operation start; subsequent observations cannot renew the same payment. Canonical Wallet payer binding and current SETTLED invoice evidence are required before features are persisted. Finalized, submitted, failed or wrong-payer observations cannot grant. Refunds revoke; expiry returns to Free. A submitted failed/unresolved payment retains the existing pending operation until canonical reconciliation; it cannot authorize an additional charge.
- `integrations/subscription_pay.py`: finalized Registry-pinned native-only single-use 420Pay invoice and settlement reads; exact controller, merchant ID, payout, amount, invoice, asset, tip, refund and status checks. Invoice issuance sends only a canonical descriptor and stable command ID to the independent approved merchant execution endpoint; its acknowledgment is not settlement. Recover the same invoice after a missing response. Hosted checkout requires independent finalized invoice evidence.
- `ownerhttp/handler.go`, `services/420id/puffbuddies_wallet.go`: confidential session-scoped transient payer lookup; verify active current Wallet grant and contract proof where applicable; never grant authority or persist a profile-wallet association.
- Authenticated premium GET and subscription POST select/cancel/checkout; web displays exact USD and native estimates, locked quote before approval, and explicit hosted checkout. No automatic charges, custody, client-settled grants or client-supplied price.
- Subscription persistence uses the ordinary private deletion class; PostgreSQL migration 005 adds the record partition without changing historic migration checksums.

Renewal is manual, at the new current rate after the paid term expires. Selecting a different plan while active schedules the next term; no overlapping period or proration. Cancellation disables future selection and retains an existing paid term. These conservative operating defaults do not infer approval for automatic spending or proration.

## Configuration and remaining owner gates

Provider configuration optionally takes `subscription_oracle` with `feed_id`, `revision`, and `contract` (address, runtime_sha256, code_hash). Runtime configuration optionally takes `subscription_billing` with `merchant_id`, `merchant`, `payout`, `pay_origin`, `pins` for invoice/merchant/native_quote contracts, `execution_origin`, `execution_path`, and `refund_seconds`. The existing Pay payment component remains pinned. Independent secret inputs are `PB_SUBSCRIPTION_INVOICE_KEY` (stable 32-byte hex key) and `PB_SUBSCRIPTION_MERCHANT_KEY` (merchant execution credential). No invented or fixture values are production configuration.

The approved/deployed native $420/USD feed ID and release, merchant controller/payout/ID, canonical contract pins, refund window and actual authorized idempotent merchant execution binding are not evidenced in the inspected repository. The merchant executor must independently authorize and publish the invoice transaction. Native price must be supported by actual approved Oracle sources; the local chain fixture is not an economic authority. Actual testnet payment-to-entitlement proof remains a release gate. The repository implementation fails closed until these inputs and authorities exist. Do not substitute fixture authority, alter other applications or issue real transactions to close the gate.

## Qualification and evidence

Retained [original PB-R13 policy run 53202122968](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53202122968): 22 tests PASS, [receipt](qualification/PB-R13-QUALIFICATION-RECEIPT.json).

New [focused run 53210970679](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53210970679) on 20997e0fb2f452ea06d028f7d5f096ee06188228: seven Python tests, two web tests and one actual Go TLS Wallet-owner test PASS, web JS syntax PASS. The actual Python HTTPS runtime exercised the canonical adapter against explicitly controlled chain/merchant/Wallet fixture endpoints; it did not perform a real blockchain purchase. [Receipt](qualification/PB-R13-SUBSCRIPTIONS-RECEIPT.json), [Wallet log](qualification/PB-R13-SUBSCRIPTIONS-JOB-164779481127.log), [subscription log](qualification/PB-R13-SUBSCRIPTIONS-JOB-164779481518.log). All three archives independently read back byte-for-byte.

[PostgreSQL run 53211351448](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53211351448) on 25e79e6e84eb9437efe5fbcafba62172b31f0968: PASS (one actual PostgreSQL-backed HTTPS lifecycle test). [Receipt](qualification/PB-R13-SUBSCRIPTIONS-POSTGRES-RECEIPT.json), [job log](qualification/PB-R13-SUBSCRIPTIONS-JOB-164780707557.log). Independently read back byte-for-byte.

PB-R13.02 approved and implemented. PB-R13.03–.08 repository path implemented and focused local qualification passed; actual approved live economic authorities and settlement proof remain outstanding. PB-R13.09 local integrated block/eligibility protection and existing policy passed. PB-R13.10 complete local controlled lifecycle and real Wallet owner passed; Actual canonical network payment proof remains open. Fresh PostgreSQL schema and actual persistent subscription journey PASS; migration from an existing deployed database is not represented as executed.

CI: dedicated push-only exact-branch runs; no PR opened with temporary workflows present; previous passing policy evidence reused. No Render, Neon, unrelated app, browser or ResourceProtocol qualification launched. Both temporary qualification triggers retired after capture; evidence-only commits use skip-ci.

## Live-authority preflight — 2027-01-01

The [retained preflight receipt](qualification/PB-R13-LIVE-AUTHORITY-PREFLIGHT.json) records the exact inspected repository commit and source blobs. Canonical Step 5 launch is not authorized; canary has not started; official RPC and Genesis digests remain placeholders; PAY-AUDIT-7 live qualification is blocked. At the historical preflight, no authorized deployed PuffBuddies merchant controller/payout or live invoice executor was evidenced, no approved live native/USD source had been established, and no live network payment was submitted. Testnet tokens have no monetary value: an approved reference feed used for testnet pricing must be identified as such, never presented as an actual market price. Keep checkout fail-closed. The existing PB-17 item 17 now explicitly records deployment-only acceptance; this does not excuse any remaining achievable repository executor work or close PB-R13.

## Owner-authorized testnet deferral — 2027-01-01

Live merchant registration/controller/payout provisioning, live executor deployment and credentials, live approved Oracle feed activation, deployed database migration and actual canonical testnet transactions are deferred to existing PB-17 item 17. None is a pre-testnet closure prerequisite or a claimed PASS. Retain the 33 passing tests and existing receipts. The remaining PB-R13 repository acceptance was independent merchant invoice execution, authorized/idempotent issuance and recovery, and a locally deployed canonical Pay settlement/activation/refund journey; the successful qualification below satisfies that scope. Archive exact candidate evidence, retire any focused trigger, integrate and independently verify, reconcile register/roadmap, and close. No live infrastructure, pricing source, payout address or signing secret is invented. Checkout remains fail-closed until approved deployment bindings exist.


## Independent merchant executor and local canonical Pay closure

The separate [merchant execution owner](https://github.com/abvhiael/420-integrated-v0.1/blob/de8eaf7b6569fb901d24f74c2b9d69b67a4342cd/puffbuddies/merchant_owner/README.md) implements a dedicated controller key, confidential TLS endpoint, pinned chain/Registry/component/merchant/payout validation, exact native single-use invoice calldata, operator amount/gas ceilings, and an independent private SQLite signed-command journal. A signed transaction is committed before broadcast and recovery uses the original hash/nonce/bytes. No user signing, refund signing, arbitrary calldata or entitlement authority enters this owner. Unresolved nonce/receipt conflicts fail closed for operator reconciliation. The application independently reads settlement.

The historical timestamp-dependent MerchantRegistry420.currentPayout helper reverted on finalized-hash Anvil calls despite valid registered state. The consumer now reconstructs its canonical descending active-profile selection from the payoutProfiles getter at the same pinned finalized hash and verified timestamp, searching at most 64 profiles and denying missing, conflicting or nonmatching payout. The normal canonical helper path remains available. No shared Solidity contract was changed.

[Run 53223867671](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53223867671), exact candidate `4c984fdfd9a60c45dd1ac91647ae96e231c20daf`, compiled 36 canonical Solidity source/import files and passed the actual contract-backed integration test. It exercised real merchant registration, independently signed invoice via the TLS owner, deliberate post-broadcast loss and owner restart, same-command retry, changed descriptor and unauthorized request denial, one native payout despite repeated payment, wrong Wallet payer denial, persisted Plus entitlement activation, and actual funded partial refund with entitlement revocation. Price and payer binding were controlled local inputs; ancillary Genesis policy dependencies were test helpers, not mocked Pay responses. Previous actual Wallet and PostgreSQL qualification and 33 passing tests are retained, not represented as re-executed. The new integration test passes, for 34 retained/passing test executions in scope. No live deployment or actual market price is asserted.

[Qualification receipt and local transaction hashes](qualification/PB-R13-MERCHANT-LOCAL-RECEIPT.json), [passing job log](qualification/PB-R13-MERCHANT-JOB-164820703479.log). The three failed corrective attempts (receipt timing, finalized payout lookup and diagnostic confirmation) are also archived. The exact-branch temporary qualification workflow is retired; no unrelated suites or live infrastructure were used. Pre-testnet PB-R13 acceptance is formally complete: all 16 candidate file blobs independently matched the integration commit. All live deployment-only items remain PB-17 item 17.

## Formal closure

Integration commit: [`de8eaf7b6569fb901d24f74c2b9d69b67a4342cd`](https://github.com/abvhiael/420-integrated-v0.1/commit/de8eaf7b6569fb901d24f74c2b9d69b67a4342cd). Both parent commits and all 16 candidate blob hashes independently verified. The temporary workflow is absent from the net integration diff; exactly four focused attempts were observed, three failed corrective attempts and one passing final qualification. No merge-triggered or unrelated runs observed. [Closure receipt](qualification/PB-R13-CLOSURE-RECEIPT.json). PB-R13 CLOSED for pre-testnet; PB-R14 is next. Live requirements remain explicitly deferred to PB-17.
