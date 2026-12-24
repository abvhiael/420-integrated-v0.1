# SB-12 Creator Studio and commercial monetization

## Architecture and operating boundaries

ShutterBud owns publication metadata, Studio commercial terms and subscriber content. The canonical 420Pay contracts own merchant authorization, invoices, quotes, delivery, settlements and refunds. Existing creator and Cannaseur reward contracts own their respective entitlements. No local token balance, private key, simulated settlement, automatic debit or renewal authority is introduced.

Migration 009 adds Studio business, offers, premium content, immutable commercial orders and collaboration records; adds draft-only sponsorship disclosure to posts and visual content. Runtime grants exclude altering payment identity, price, payer/payee, expiry and immutable order terms. Existing migrations 001–008 are unchanged. The runtime readiness check verifies Studio privileges.

## API and creator controls

- `GET /api/v1/studio`: authenticated active creator's own publication performance and independent reward projections. At most 100 recent publication and review-request records; separate canonical entitlement pagination remains available in Creator rewards. Reward unavailability is explicit. Organic analytics use public unsponsored activity; exclude the owner and inaccessible audience. Counts below five are withheld. Existing Exposure view records are counted; no invented Reel-view counts, impression counts or personal demographics.
- `GET /api/v1/studio/export`: UTF-8 CSV of the same bounded publication projection, without audience identities, body/caption text or sponsorship labels. Blank numeric cells mean withheld or not applicable.
- `POST /api/v1/studio/schedule`: delegates to existing revision-checked publication commands and scheduled publication worker. Draft disclosure must be attached before publication.
- `POST /api/v1/studio/disclosure`: owner-only immutable sponsorship label on a draft post or visual; appears with the publication. Sponsored publications cannot be submitted as independently eligible organic originals.
- `GET /api/v1/studio/commerce`: visible creator offers, premium metadata, own business, canonical transaction history for up to 100 own buyer/seller orders. Totals are explicitly returned-page totals, not lifetime income. Unverified receipts are excluded.
- Merchant, offer, order and transaction-intent endpoints create business terms and unsigned plans; the app-scoped linked Wallet must match the canonical merchant/payer. 420Wallet requires user authorization, chain/genesis and runtime-code pins.
- Premium text and normalized PNG/JPEG photographs have separate authorized endpoints; subscription purchase is a fixed 30-day term, not an auto-debit agreement. Cancellation prevents further action on the local order but does not revoke a settled term; full/partial or authorized canonical refund and expiry deny further premium delivery. Previously downloaded content cannot be recalled. Third-party exported Wallet transactions cannot be cancelled by a local toggle.

## Operational requirements

`SB_COMMERCE_CONFIG` points to an operator-protected regular JSON file with RPC, chain ID/genesis, deployment block, approved manifest/configuration hashes, canonical Registry/Merchant/Invoice/Quote/Router/Payment/Settlement/Refund addresses and SHA-256 runtime bytecode pins, maximum price in kief. `SB_COMMERCE_IDENTITY_READONLY_DSN` supplies a separate read-only 420ID authority connection to account420 with TLS verify-full. Do not provide private keys or central database write access. Apply migration 009 and grants as dedicated ShutterBud database operator before runtime startup. With no commerce configuration, ordinary Studio/publishing remains available; financial operations fail closed.

The local integration uses real canonical 420Pay contracts on disposable Anvil plus the repository's existing Genesis dependency fixture, actual PostgreSQL and scoped 420ID sessions. It is not a claim of live deployment, provider provisioning, external legal clearance, production activation, real Wallet user signing or operational testnet qualification.

## Qualification

Candidate 9f38619215f9ef1a9dc65b3a26902d8b11b2a61f; [scope-limited run 51616558329](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51616558329). Three jobs: actual Studio commerce and browser, directly affected creator reward projection, directly affected Cannaseur attention projection. Existing unrelated and contract-only qualifications are not restarted. Final results and archival checks must be added before closure.
