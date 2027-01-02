# PuffBuddies independent 420Pay merchant owner

This service is separate from the PuffBuddies application process. It owns only the dedicated merchant EOA's authorization to issue single-use native 420 invoices through canonical InvoiceRegistry420. It does not own settlement, user signing, dating data, premium grants, refunds or custody. 420Pay and Wallet remain canonical.

## Configuration and operation

Install the existing PuffBuddies runtime dependencies and the separate signer dependencies: `python -m pip install -r puffbuddies/requirements.txt -r puffbuddies/merchant_owner/requirements.txt`.

Provision an independently authorized dedicated merchant controller, merchant ID, single payout, exact Registry and Pay pins, and operator-reviewed ceilings. The owner configuration JSON requires precisely:

- `merchant_id` (32-byte hexadecimal ID), `merchant` and `payout` (canonical lower-case addresses);
- `pay_origin` (operator-approved HTTPS hosted checkout root);
- `pins` for `invoice`, `merchant`, `native_quote`, each containing `address`, `runtime_sha256`, `code_hash`;
- `refund_seconds` (explicit operator-approved bounded refund window);
- `limits` containing integer `max_native_units`, `max_gas` and `max_gas_price` (native base units / gas).

The provider configuration is the existing canonical provider composition schema with exact chain/genesis, Registry, 420Pay release, payment component and HTTPS RPC. Do not reuse fixture pins or keys. The operator holds the dedicated key in a private 0600 regular file containing the hex key, never in application configuration, source, logs, or request payloads. The independent command journal is in an absolute private 0700 directory and must be backed up consistently; do not remove it or reuse its controller elsewhere. The owner's TLS key and independent credential are provisioned separately. `PB_MERCHANT_EXECUTION_CREDENTIAL` is a confidential service credential; the application uses the corresponding `PB_SUBSCRIPTION_MERCHANT_KEY` for its outbound authorization. Never share it with clients.

Run from the repository root with:

```sh
python -m puffbuddies.merchant_owner.service --config /secure/merchant.json --provider-config /secure/providers.json --key-file /secure/merchant.key --state /secure/merchant-state --cert /secure/tls.crt --tls-key /secure/tls.key --host 127.0.0.1 --port 9443
```

Bind the app's approved private execution origin and path `/private/subscription-merchant` to the TLS owner. No browser access, public signer proxy, arbitrary RPC method, or user private key. The owner only admits the authenticated opaque invoice command with the exact canonical target, controller, zero value, method and immutable terms, bounded amount/expiry and gas. A request cannot supply a signer, chain, nonce, gas, payout, recipient split, tip, asset, arbitrary method or external endpoint. The app owns the USD quote and entitlement conclusion; the owner validates the delegated invoice against approved merchant/asset policy and ceilings.

## Durable recovery

The owner verifies current finalized Registry bindings and exact invoice terms, then serializes allocation of a dedicated merchant nonce and journals signed raw bytes and transaction hash before any broadcast. A repeated immutable command reuses those exact bytes; a changed command is denied. A lost broadcast acknowledgment is reconciled with the existing receipt or transaction hash, not a newly signed transaction. A canonical finalized invoice with identical immutable terms is acknowledged without signing. An unresolved previous command or nonce conflict blocks new issuance. Expired unresolved commands, conflicting journal restore or reverted transactions fail closed; reconcile the dedicated merchant nonce and canonical receipts under operator control rather than deleting the journal or allocating a replacement invoice. This service never executes payer payment or refund transactions.

The application independently reads the finalized canonical invoice and payment; merchant HTTP acknowledgment cannot grant access. Deployment, real merchant enrollment, reference/market pricing, operational secret management, actual chain payment qualification and backup/recovery drills remain PB-17 obligations. The scoped qualification test is opt-in and uses a disposable local EVM and a generated test-only merchant key.
